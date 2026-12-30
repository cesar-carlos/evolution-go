package webhook_producer

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"
)

// EnableDurable must be called once at startup before the producer is shared.
// The pool belongs to the users database and is not closed by the workers.
func (p *webhookProducer) EnableDurable(db *sql.DB, scope, key string) error {
	q, err := openQueue(p.ctx, db, scope, key)
	if err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return ErrClosed
	}
	if p.durable != nil {
		return errors.New("webhook queue already enabled")
	}
	p.durable = q
	for range cap(q.wake) {
		p.wg.Add(1)
		go p.work(q)
	}
	return nil
}

func ephemeral(queue string) bool {
	_, evt, _ := strings.Cut(strings.ToLower(queue), ".")
	return strings.HasPrefix(evt, "qr") || strings.HasPrefix(evt, "passkey")
}

func (p *webhookProducer) work(q *deliveryQueue) {
	defer p.wg.Done()
	for p.ctx.Err() == nil {
		err := p.processOne(q)
		if err == nil {
			continue
		}
		if p.ctx.Err() != nil {
			return
		}
		if !errors.Is(err, sql.ErrNoRows) {
			if p.loggerWrapper != nil {
				p.loggerWrapper.GetLogger("webhook").LogWarn("Webhook queue database operation failed")
			}
			select {
			case <-p.ctx.Done():
				return
			case <-time.After(10 * time.Second):
			}
			continue
		}
		select {
		case <-p.ctx.Done():
			return
		case <-q.wake:
		case <-time.After(2 * time.Second):
		}
	}
}

func (p *webhookProducer) processOne(q *deliveryQueue) error {
	j, err := q.claim(p.ctx)
	if err != nil {
		return err
	}
	status, retry, result := p.dispatchJob(q, j)
	if p.ctx.Err() != nil {
		return p.ctx.Err() // leave lease recoverable
	}
	if p.loggerWrapper != nil {
		log := p.loggerWrapper.GetLogger(j.id)
		if result == "delivered" {
			log.LogInfo("Durable webhook delivered status=%d attempt=%d", status, j.attempt)
		} else {
			log.LogWarn("Durable webhook result=%s status=%d attempt=%d retry=%t", result, status, j.attempt, retry && j.attempt < maxTries)
		}
	}
	return q.finish(p.ctx, j, retry)
}

func (p *webhookProducer) dispatchJob(q *deliveryQueue, j job) (int, bool, string) {
	if j.expired || j.attempt > maxTries {
		return 0, false, "expired"
	}
	destination := j.hook
	if j.global {
		destination = p.url
	}
	body, err := q.box.Open(nil, nil, j.body, j.binding(q.scope, p.url, j.global))
	if err != nil || destination == "" {
		return 0, false, "invalid_route_or_body"
	}
	// A 307/308 could otherwise forward an old event to a different recipient.
	client := *p.client
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	status, retry, err := sendRequest(p.ctx, &client, destination, body)
	if err != nil {
		return status, retry, "failed"
	}
	return status, false, "delivered"
}
