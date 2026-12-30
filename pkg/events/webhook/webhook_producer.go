package webhook_producer

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	producer_interfaces "github.com/evolution-foundation/evolution-go/pkg/events/interfaces"
	logger_wrapper "github.com/evolution-foundation/evolution-go/pkg/logger"
)

const (
	requestTimeout   = 10 * time.Second
	deliveryTimeout  = 3 * time.Minute
	retryInterval    = 30 * time.Second
	maxAttempts      = 5
	maxDeliveries    = 64
	maxResponseBytes = 64 << 10
)

// ErrClosed means no delivery was accepted because shutdown has begun.
var ErrClosed = errors.New("webhook producer closed")

// ErrCapacity means neither destination was accepted; callers must not infer delivery.
var ErrCapacity = errors.New("webhook delivery capacity exhausted")

type webhookProducer struct {
	url           string
	loggerWrapper *logger_wrapper.LoggerManager
	client        *http.Client
	ctx           context.Context
	cancel        context.CancelFunc
	mu            sync.Mutex
	closed        bool
	active        int
	wg            sync.WaitGroup
	closeOnce     sync.Once
	retryDelay    time.Duration
	deliveryLimit time.Duration
	durable       *deliveryQueue
}

var _ producer_interfaces.Producer = (*webhookProducer)(nil)

// NewWebhookProducer owns asynchronous deliveries independently of HTTP request
// lifetimes. The owner must call Close to cancel requests/backoff and join workers.
func NewWebhookProducer(url string, loggerWrapper *logger_wrapper.LoggerManager) *webhookProducer {
	ctx, cancel := context.WithCancel(context.Background())
	return &webhookProducer{
		url: url, loggerWrapper: loggerWrapper,
		client: &http.Client{Timeout: requestTimeout, Transport: http.DefaultTransport.(*http.Transport).Clone()},
		ctx:    ctx, cancel: cancel, retryDelay: retryInterval, deliveryLimit: deliveryTimeout,
	}
}

// Produce admits both configured destinations atomically and copies the payload.
// A nil error confirms admission only, not delivery or consumer acknowledgement.
func (p *webhookProducer) Produce(queueName string, payload []byte, webhookURL string, userID string) error {
	if !strings.Contains(queueName, ".") {
		return nil
	}
	var destinations []string
	for _, destination := range []string{p.url, webhookURL} {
		if destination == "" {
			continue
		}
		u, err := url.Parse(destination)
		if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
			return errors.New("invalid webhook URL") // Do not expose credential-bearing URLs.
		}
		destinations = append(destinations, destination)
	}
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return ErrClosed
	}
	// Pairing codes and passkey challenges must stay volatile.
	if p.durable != nil && len(destinations) > 0 && !ephemeral(queueName) {
		if p.active >= maxDeliveries {
			p.mu.Unlock()
			return ErrCapacity
		}
		p.active++
		p.wg.Add(1)
		p.mu.Unlock()
		defer p.wg.Done()
		defer func() { p.mu.Lock(); p.active--; p.mu.Unlock() }()
		return p.durable.enqueue(p.ctx, userID, webhookURL, p.url, payload)
	}
	defer p.mu.Unlock()
	if p.active+len(destinations) > maxDeliveries {
		return ErrCapacity
	}
	if len(destinations) == 0 {
		return nil
	}
	body := bytes.Clone(payload)
	p.active += len(destinations)
	p.wg.Add(len(destinations))
	for _, destination := range destinations {
		go func() {
			defer p.wg.Done()
			defer func() { p.mu.Lock(); p.active--; p.mu.Unlock() }()
			ctx, cancel := context.WithTimeout(p.ctx, p.deliveryLimit)
			defer cancel()
			p.sendWebhookWithRetry(ctx, destination, body, userID)
		}()
	}
	return nil
}

func (p *webhookProducer) sendWebhookWithRetry(ctx context.Context, destination string, body []byte, userID string) {
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if ctx.Err() != nil {
			return
		}
		status, retry, err := p.sendWebhook(ctx, destination, body)
		if p.loggerWrapper != nil {
			// Neither the URL, raw error nor response body is safe to log.
			if err == nil {
				p.loggerWrapper.GetLogger(userID).LogInfo("webhook delivered: status=%d attempt=%d", status, attempt)
			} else {
				p.loggerWrapper.GetLogger(userID).LogWarn("webhook attempt failed: status=%d attempt=%d retryable=%t", status, attempt, retry)
			}
		}
		if err == nil || !retry || attempt == maxAttempts || ctx.Err() != nil {
			return
		}
		timer := time.NewTimer(p.retryDelay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func (p *webhookProducer) sendWebhook(ctx context.Context, destination string, body []byte) (int, bool, error) {
	return sendRequest(ctx, p.client, destination, body)
}

func sendRequest(ctx context.Context, client *http.Client, destination string, body []byte) (int, bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, destination, bytes.NewReader(body))
	if err != nil {
		return 0, false, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		var certificateError *tls.CertificateVerificationError
		// A rejected redirect (non-nil response) or invalid TLS certificate is
		// configuration/validation failure, not a transient delivery failure.
		return 0, ctx.Err() == nil && resp == nil && !errors.As(err, &certificateError), err
	}
	defer resp.Body.Close()
	// Drain only a bounded amount for connection reuse. The body is not an ACK
	// payload and is never retained or logged. Client.Timeout also bounds this read.
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxResponseBytes))
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return resp.StatusCode, false, nil
	}
	retry := resp.StatusCode == http.StatusRequestTimeout || resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500
	return resp.StatusCode, retry, errors.New("webhook returned non-2xx status")
}

// Close is concurrent-safe and idempotent. Pending deliveries are canceled, not
// drained. Committed durable jobs survive. Admission stops before waiting.
func (p *webhookProducer) Close() {
	p.closeOnce.Do(func() {
		p.mu.Lock()
		p.closed = true
		p.cancel()
		p.mu.Unlock()
		p.wg.Wait()
		p.client.CloseIdleConnections()
	})
}

// CreateGlobalQueues is a no-op for webhook delivery.
func (p *webhookProducer) CreateGlobalQueues() error { return nil }
