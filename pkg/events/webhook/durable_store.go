package webhook_producer

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"time"
)

const (
	queueTimeout = 3 * time.Second
	maxBody      = 8 << 20
	maxRows      = 10000
	maxBytes     = 512 << 20
	maxTries     = 16
)

var errQueue = errors.New("webhook queue unavailable or destination changed")

type deliveryQueue struct {
	db    *sql.DB
	scope string
	box   cipher.AEAD
	wake  chan struct{}
}

// Only encrypted bodies and routing identifiers live in the users database.
// A scope row serializes capacity checks across producers and verifies the key.
func openQueue(ctx context.Context, db *sql.DB, scope, encoded string) (*deliveryQueue, error) {
	key, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(key) != 32 {
		return nil, errors.New("WEBHOOK_QUEUE_KEY must contain 32 base64-encoded bytes")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, errQueue
	}
	box, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil || db == nil {
		return nil, errQueue
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, errQueue
	}
	defer tx.Rollback()
	// IF NOT EXISTS alone can race on the system catalogs during the first
	// start. All scopes share these tables, so lock before the first DDL.
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(1702260591, 1044)"); err != nil {
		return nil, errQueue
	}
	for _, stmt := range []string{
		`CREATE TABLE IF NOT EXISTS evo_webhook_scopes (scope text PRIMARY KEY, key_check bytea NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS evo_webhook_jobs (
 id bigserial PRIMARY KEY, scope text NOT NULL REFERENCES evo_webhook_scopes(scope),
 instance_id uuid NOT NULL REFERENCES instances(id) ON DELETE CASCADE,
 is_global boolean NOT NULL, body bytea NOT NULL, attempts integer NOT NULL DEFAULT 0,
 ready_at timestamptz NOT NULL DEFAULT now(), expires_at timestamptz NOT NULL DEFAULT now()+interval '24 hours')`,
		`CREATE INDEX IF NOT EXISTS evo_webhook_due ON evo_webhook_jobs(scope,ready_at,id)`,
		`CREATE INDEX IF NOT EXISTS evo_webhook_instance ON evo_webhook_jobs(instance_id)`,
	} {
		if _, err = tx.ExecContext(ctx, stmt); err != nil {
			return nil, errQueue
		}
	}
	aad := []byte("webhook-queue-v1:" + scope)
	if _, err = tx.ExecContext(ctx, `INSERT INTO evo_webhook_scopes VALUES($1,$2) ON CONFLICT DO NOTHING`, scope, box.Seal(nil, nil, nil, aad)); err != nil {
		return nil, errQueue
	}
	var check []byte
	if err = tx.QueryRowContext(ctx, `SELECT key_check FROM evo_webhook_scopes WHERE scope=$1`, scope).Scan(&check); err != nil {
		return nil, errQueue
	}
	if _, err = box.Open(nil, nil, check, aad); err != nil {
		return nil, errors.New("WEBHOOK_QUEUE_KEY does not match queue")
	}
	if tx.Commit() != nil {
		return nil, errQueue
	}
	return &deliveryQueue{db: db, scope: scope, box: box, wake: make(chan struct{}, 4)}, nil
}

type routing struct {
	id, token, hook, events, client string
}

// Bind ciphertext to the authorized subscription and destination. No token
// or URL needs to be copied to the job table.
func (r routing) binding(scope, global string, isGlobal bool) []byte {
	if !isGlobal {
		global = ""
	}
	b, _ := json.Marshal([]any{scope, r.id, r.token, r.hook, r.events, r.client, isGlobal, global})
	return b
}

func (q *deliveryQueue) enqueue(parent context.Context, id, hook, global string, body []byte) error {
	if len(body) > maxBody {
		return ErrCapacity
	}
	var envelope struct {
		ID    string `json:"instanceId"`
		Token string `json:"instanceToken"`
	}
	if json.Unmarshal(body, &envelope) != nil || envelope.ID != id || envelope.Token == "" || hook == "" || hook == "disabled" {
		return errQueue
	}
	ctx, cancel := context.WithTimeout(parent, queueTimeout)
	defer cancel()
	tx, err := q.db.BeginTx(ctx, nil)
	if err != nil {
		return errQueue
	}
	defer tx.Rollback()
	var r routing
	err = tx.QueryRowContext(ctx, `SELECT id::text,token,webhook,COALESCE(events,''),COALESCE(client_name,'')
 FROM instances WHERE id=$1 FOR SHARE`, id).Scan(&r.id, &r.token, &r.hook, &r.events, &r.client)
	if err != nil || r.hook != hook || r.token != envelope.Token || (q.scope != "" && q.scope != r.client) {
		return errQueue
	}
	jobs := 1
	if global != "" {
		jobs++
	}
	// Serialize just admission, not dispatch or the HTTP request.
	var locked int
	if tx.QueryRowContext(ctx, `SELECT 1 FROM evo_webhook_scopes WHERE scope=$1 FOR UPDATE`, q.scope).Scan(&locked) != nil {
		return errQueue
	}
	var rows, size int64
	if tx.QueryRowContext(ctx, `SELECT count(*),coalesce(sum(octet_length(body)),0) FROM evo_webhook_jobs WHERE scope=$1`, q.scope).Scan(&rows, &size) != nil {
		return errQueue
	}
	if rows+int64(jobs) > maxRows || size+int64(jobs*(len(body)+q.box.Overhead())) > maxBytes {
		return ErrCapacity
	}
	for n := 0; n < jobs; n++ {
		isGlobal := n == 1
		sealed := q.box.Seal(nil, nil, body, r.binding(q.scope, global, isGlobal))
		if _, err = tx.ExecContext(ctx, `INSERT INTO evo_webhook_jobs(scope,instance_id,is_global,body) VALUES($1,$2,$3,$4)`, q.scope, id, isGlobal, sealed); err != nil {
			return errQueue
		}
	}
	if tx.Commit() != nil {
		return errQueue
	}
	for range jobs {
		select {
		case q.wake <- struct{}{}:
		default:
		}
	}
	return nil
}

type job struct {
	routing
	number          int64
	attempt         int
	global, expired bool
	body            []byte
}

// A lease survives a crash. Its attempt number fences stale completions.
// A single statement claims a job without holding a transaction across HTTP.
func (q *deliveryQueue) claim(parent context.Context) (job, error) {
	ctx, cancel := context.WithTimeout(parent, queueTimeout)
	defer cancel()
	var j job
	err := q.db.QueryRowContext(ctx, `WITH candidate AS (
 SELECT id FROM evo_webhook_jobs WHERE scope=$1 AND ready_at<=now()
 ORDER BY ready_at,id LIMIT 1 FOR UPDATE SKIP LOCKED
 )
 UPDATE evo_webhook_jobs j SET attempts=j.attempts+1,ready_at=now()+interval '1 minute'
 FROM candidate c, instances i WHERE j.id=c.id AND i.id=j.instance_id
 RETURNING j.id,j.attempts,j.is_global,j.expires_at<=now(),j.body,i.id::text,
 i.token,COALESCE(i.webhook,''),COALESCE(i.events,''),COALESCE(i.client_name,'')`, q.scope).Scan(&j.number, &j.attempt, &j.global, &j.expired, &j.body, &j.id, &j.token, &j.hook, &j.events, &j.client)
	return j, err
}

func (q *deliveryQueue) finish(parent context.Context, j job, retry bool) error {
	ctx, cancel := context.WithTimeout(parent, queueTimeout)
	defer cancel()
	if retry && j.attempt < maxTries {
		delay := min(30<<min(j.attempt-1, 7), 3600)
		_, err := q.db.ExecContext(ctx, `UPDATE evo_webhook_jobs SET ready_at=least(expires_at,now()+$4 * interval '1 second') WHERE scope=$1 AND id=$2 AND attempts=$3`, q.scope, j.number, j.attempt, delay)
		return err
	}
	_, err := q.db.ExecContext(ctx, `DELETE FROM evo_webhook_jobs WHERE scope=$1 AND id=$2 AND attempts=$3`, q.scope, j.number, j.attempt)
	return err
}
