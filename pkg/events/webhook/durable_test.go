package webhook_producer

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const fixtureID = "10000000-0000-0000-0000-000000000001"
const fixtureEvent = `{"instanceId":"` + fixtureID + `","instanceToken":"fixture","event":"Message","data":"synthetic"}`

func fixtureKey(b byte) string { return base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{b}, 32)) }

func TestDurableGuards(t *testing.T) {
	for _, key := range []string{"", "bad", fixtureKey(1)[4:]} {
		if _, err := openQueue(t.Context(), nil, "", key); err == nil || errors.Is(err, errQueue) {
			t.Error("expected invalid key")
		}
	}
	for _, s := range []string{"x.QRCode", "x.qrtimeout", "x.PasskeyRequest", "x.passkeyconfirmation"} {
		if !ephemeral(s) {
			t.Errorf("must stay volatile: %s", s)
		}
	}
	q := &deliveryQueue{}
	if err := q.enqueue(t.Context(), "x", "http://local", "", []byte(fixtureEvent)); !errors.Is(err, errQueue) {
		t.Fatal("wrong instance")
	}
	if err := q.enqueue(t.Context(), fixtureID, "http://local", "", make([]byte, maxBody+1)); !errors.Is(err, ErrCapacity) {
		t.Fatal("oversize")
	}
}

func queueDB(t *testing.T, hook string) *sql.DB {
	t.Helper()
	dsn := os.Getenv("WEBHOOK_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("requires isolated WEBHOOK_TEST_POSTGRES_DSN")
	}
	u, err := url.Parse(dsn)
	if err != nil || u.Scheme != "postgres" {
		t.Fatal("test database requires postgres:// URL")
	}
	schema := "queue_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	pool := func(d string) *sql.DB {
		db, err := gorm.Open(postgres.Open(d), &gorm.Config{})
		if err != nil {
			t.Fatal("open test database")
		}
		p, err := db.DB()
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { p.Close() })
		return p
	}
	admin := pool(dsn)
	if _, err = admin.ExecContext(t.Context(), "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := admin.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	args := u.Query()
	args.Set("search_path", schema)
	u.RawQuery = args.Encode()
	db := pool(u.String())
	execute(t, db, `CREATE TABLE instances (id uuid PRIMARY KEY, token text,webhook text,events text,client_name text)`)
	execute(t, db, `INSERT INTO instances VALUES($1,'fixture',$2,'MESSAGE','test')`, fixtureID, hook)
	return db
}

func execute(t *testing.T, db *sql.DB, stmt string, args ...any) {
	t.Helper()
	if _, err := db.ExecContext(t.Context(), stmt, args...); err != nil {
		t.Fatal(err)
	}
}

func checkJobs(t *testing.T, db *sql.DB, want int) {
	t.Helper()
	var n int
	if err := db.QueryRowContext(t.Context(), "SELECT count(*) FROM evo_webhook_jobs").Scan(&n); err != nil || n != want {
		t.Fatalf("jobs=%d want=%d error=%v", n, want, err)
	}
}

func queueForTest(t *testing.T, db *sql.DB) *deliveryQueue {
	t.Helper()
	q, err := openQueue(t.Context(), db, "test", fixtureKey(1))
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func TestDurableRestartAndDelivery(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil || string(body) != fixtureEvent || r.Header.Get("Content-Type") != "application/json" {
			t.Error("changed event")
		}
		if calls.Add(1) == 1 {
			w.WriteHeader(503)
		} else {
			w.WriteHeader(204)
		}
	}))
	defer srv.Close()
	db := queueDB(t, srv.URL)
	q := queueForTest(t, db)
	p := testProducer(t)
	p.durable = q
	p.url = srv.URL
	if err := p.Produce(fixtureID+".message", []byte(fixtureEvent), srv.URL, fixtureID); err != nil {
		t.Fatal(err)
	}
	p.Close()
	checkJobs(t, db, 2)
	var stored []byte
	if err := db.QueryRowContext(t.Context(), "SELECT body FROM evo_webhook_jobs LIMIT 1").Scan(&stored); err != nil || bytes.Contains(stored, []byte("synthetic")) || bytes.Contains(stored, []byte("fixture")) {
		t.Fatal("expected encrypted body")
	}
	if _, err := openQueue(t.Context(), db, "test", fixtureKey(2)); err == nil {
		t.Fatal("wrong key accepted")
	}
	next := testProducer(t)
	next.url = srv.URL
	q = queueForTest(t, db)
	for range 2 {
		if err := next.processOne(q); err != nil {
			t.Fatal(err)
		}
	}
	checkJobs(t, db, 1)
	if err := next.processOne(q); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("backoff ignored: %v", err)
	}
	execute(t, db, "UPDATE evo_webhook_jobs SET ready_at=now()")
	if err := next.processOne(q); err != nil {
		t.Fatal(err)
	}
	checkJobs(t, db, 0)
	if calls.Load() != 3 {
		t.Fatal("unexpected delivery count")
	}
}

func TestDurableLeaseAndIsolation(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1); w.WriteHeader(403) }))
	defer srv.Close()
	db := queueDB(t, srv.URL)
	q := queueForTest(t, db)
	p := testProducer(t)
	admit := func() {
		t.Helper()
		if err := q.enqueue(t.Context(), fixtureID, srv.URL, "", []byte(fixtureEvent)); err != nil {
			t.Fatal(err)
		}
	}
	admit()
	j, err := q.claim(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = q.claim(t.Context()); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("active lease reclaimed")
	}
	execute(t, db, "UPDATE evo_webhook_jobs SET ready_at=now()")
	newer, err := q.claim(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err = q.finish(t.Context(), j, false); err != nil {
		t.Fatal(err)
	}
	checkJobs(t, db, 1)
	if err = q.finish(t.Context(), newer, false); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		"UPDATE evo_webhook_jobs SET expires_at=now()",
		"UPDATE evo_webhook_jobs SET attempts=16",
		"UPDATE evo_webhook_jobs SET body='invalid'",
		"UPDATE instances SET events='CONTACT'",
		"UPDATE instances SET token='new'",
		"UPDATE instances SET webhook=webhook||'/changed'",
	} {
		admit()
		execute(t, db, stmt)
		if err = p.processOne(q); err != nil {
			t.Fatal(err)
		}
		checkJobs(t, db, 0)
		execute(t, db, "UPDATE instances SET events='MESSAGE',token='fixture',webhook=$1", srv.URL)
	}
	if calls.Load() != 0 {
		t.Fatal("invalid delivery escaped")
	}
	admit()
	if err = p.processOne(q); err != nil {
		t.Fatal(err)
	}
	checkJobs(t, db, 0)
	if calls.Load() != 1 {
		t.Fatal("permanent failure not processed")
	}
	admit()
	execute(t, db, "DELETE FROM instances")
	checkJobs(t, db, 0)
}

func TestDurableWorkersAndAtomicAdmission(t *testing.T) {
	received := make(chan struct{}, 2)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { received <- struct{}{}; w.WriteHeader(200) }))
	defer srv.Close()
	db := queueDB(t, srv.URL)
	q := queueForTest(t, db)
	execute(t, db, `ALTER TABLE evo_webhook_jobs ADD CONSTRAINT reject_global CHECK (NOT is_global)`)
	if err := q.enqueue(t.Context(), fixtureID, srv.URL, srv.URL, []byte(fixtureEvent)); !errors.Is(err, errQueue) {
		t.Fatal("expected rollback")
	}
	checkJobs(t, db, 0)
	execute(t, db, "ALTER TABLE evo_webhook_jobs DROP CONSTRAINT reject_global")
	execute(t, db, `INSERT INTO evo_webhook_jobs (scope,instance_id,is_global,body)
 SELECT 'test',$1,false,'x' FROM generate_series(1,9999)`, fixtureID)
	if err := q.enqueue(t.Context(), fixtureID, srv.URL, srv.URL, []byte(fixtureEvent)); !errors.Is(err, ErrCapacity) {
		t.Fatal("expected capacity rejection")
	}
	checkJobs(t, db, 9999)
	execute(t, db, "TRUNCATE evo_webhook_jobs")
	p := testProducer(t)
	defer p.Close()
	if err := p.EnableDurable(db, "test", fixtureKey(1)); err != nil {
		t.Fatal(err)
	}
	if err := p.Produce(fixtureID+".message", []byte(fixtureEvent), srv.URL, fixtureID); err != nil {
		t.Fatal(err)
	}
	await(t, received)
	p.Close()
	if err := p.Produce(fixtureID+".message", []byte(fixtureEvent), srv.URL, fixtureID); !errors.Is(err, ErrClosed) {
		t.Fatal("accepted after close")
	}
}

func TestDurableRejectsRedirectAndStaleGlobal(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/other", http.StatusTemporaryRedirect)
		}
	}))
	defer srv.Close()
	db := queueDB(t, srv.URL)
	q := queueForTest(t, db)
	p := testProducer(t)
	if err := q.enqueue(t.Context(), fixtureID, srv.URL, srv.URL, []byte(fixtureEvent)); err != nil {
		t.Fatal(err)
	}
	p.url = srv.URL + "/other"
	for range 2 {
		if err := p.processOne(q); err != nil {
			t.Fatal(err)
		}
	}
	checkJobs(t, db, 0)
	if calls.Load() != 1 {
		t.Fatal("changed global destination or redirect received the event")
	}
}

func TestDurableConcurrentFirstStart(t *testing.T) {
	db := queueDB(t, "https://example.test")
	start := make(chan struct{})
	const replicas = 8
	results := make(chan error, replicas)
	for range replicas {
		go func() {
			<-start
			_, err := openQueue(t.Context(), db, "test", fixtureKey(1))
			results <- err
		}()
	}
	close(start)
	for range replicas {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	checkJobs(t, db, 0)
}
