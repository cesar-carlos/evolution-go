package webhook_producer

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func testProducer(t *testing.T) *webhookProducer {
	t.Helper()
	p := NewWebhookProducer("", nil)
	t.Cleanup(p.Close)
	p.retryDelay = time.Millisecond
	return p
}

func await(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("operation did not terminate")
	}
}

func TestRequestTimeoutIncludesHeadersAndBody(t *testing.T) {
	for _, flush := range []bool{false, true} {
		t.Run(map[bool]string{false: "headers", true: "body"}[flush], func(t *testing.T) {
			canceled := make(chan struct{})
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.Copy(io.Discard, r.Body)
				if flush {
					w.WriteHeader(http.StatusOK)
					w.(http.Flusher).Flush()
				}
				<-r.Context().Done()
				close(canceled)
			}))
			defer srv.Close()
			p := testProducer(t)
			p.client.Timeout = 50 * time.Millisecond
			done := make(chan struct{})
			go func() {
				defer close(done)
				status, retry, err := p.sendWebhook(context.Background(), srv.URL, []byte("event"))
				if flush {
					if status != http.StatusOK || retry || err != nil {
						t.Errorf("2xx must not be retried after body timeout: status=%d retry=%t err=%v", status, retry, err)
					}
				} else if status != 0 || !retry || err == nil {
					t.Errorf("header timeout must be retryable: status=%d retry=%t err=%v", status, retry, err)
				}
			}()
			await(t, done)
			await(t, canceled)
		})
	}
}

func TestRetryPolicy(t *testing.T) {
	for _, tc := range []struct {
		name         string
		status, want int
	}{
		{"success", 204, 1}, {"bad request", 400, 1}, {"unauthorized", 401, 1}, {"forbidden", 403, 1},
		{"request timeout", 408, 5}, {"rate limit", 429, 5}, {"server error", 503, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				b, _ := io.ReadAll(r.Body)
				if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" || string(b) != "event" {
					t.Error("request contract changed")
				}
				w.WriteHeader(tc.status)
			}))
			defer srv.Close()
			p := testProducer(t)
			p.sendWebhookWithRetry(context.Background(), srv.URL, []byte("event"), "instance")
			if int(calls.Load()) != tc.want {
				t.Fatalf("calls=%d want=%d", calls.Load(), tc.want)
			}
		})
	}
}

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCloseCancelsRequestsAndRejectsAdmission(t *testing.T) {
	p := testProducer(t)
	started := make(chan struct{})
	p.client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		close(started)
		<-r.Context().Done()
		return nil, r.Context().Err()
	})
	if err := p.Produce("i.message", []byte("event"), "http://example.test", "i"); err != nil {
		t.Fatal(err)
	}
	await(t, started)
	done := make(chan struct{})
	go func() { p.Close(); p.Close(); close(done) }()
	await(t, done)
	if err := p.Produce("i.message", nil, "http://example.test", "i"); !errors.Is(err, ErrClosed) {
		t.Fatalf("got %v", err)
	}
}

func TestCancellationDuringRetryAndTotalDeadline(t *testing.T) {
	for _, deadline := range []bool{false, true} {
		t.Run(map[bool]string{false: "cancel", true: "deadline"}[deadline], func(t *testing.T) {
			p := testProducer(t)
			p.retryDelay = time.Hour
			attempted := make(chan struct{})
			var calls atomic.Int32
			p.client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
				if calls.Add(1) == 1 {
					close(attempted)
				}
				return &http.Response{StatusCode: 503, Body: io.NopCloser(strings.NewReader("")), Header: make(http.Header)}, nil
			})
			ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
			defer cancel()
			done := make(chan struct{})
			go func() { defer close(done); p.sendWebhookWithRetry(ctx, "http://example.test", nil, "i") }()
			await(t, attempted)
			if !deadline {
				cancel()
			}
			await(t, done)
			if calls.Load() != 1 {
				t.Fatal("retried after cancellation")
			}
		})
	}
}

func TestCapacityPayloadSnapshotAndConcurrentClose(t *testing.T) {
	p := testProducer(t)
	gate := make(chan struct{})
	var calls atomic.Int32
	p.client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		<-gate
		body, _ := io.ReadAll(r.Body)
		if string(body) != "original" {
			t.Error("payload mutated after admission")
		}
		calls.Add(1)
		return &http.Response{StatusCode: 204, Body: io.NopCloser(strings.NewReader("")), Header: make(http.Header)}, nil
	})
	payload := []byte("original")
	for i := 0; i < maxDeliveries; i++ {
		if err := p.Produce("i.message", payload, "http://example.test", "i"); err != nil {
			t.Fatal(err)
		}
	}
	if err := p.Produce("i.message", payload, "http://example.test", "i"); !errors.Is(err, ErrCapacity) {
		t.Fatalf("got %v", err)
	}
	copy(payload, []byte("modified"))
	close(gate)
	p.wg.Wait()
	if calls.Load() != maxDeliveries {
		t.Fatalf("calls=%d", calls.Load())
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = p.Produce("i.message", []byte("original"), "http://example.test", "i")
			p.Close()
		}()
	}
	wg.Wait()
}

func TestDestinationsAndBoundedResponse(t *testing.T) {
	p := testProducer(t)
	p.url = "http://global.test"
	var mu sync.Mutex
	seen := map[string]int{}
	p.client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		mu.Lock()
		seen[r.URL.Host]++
		mu.Unlock()
		return &http.Response{StatusCode: 200, Body: &limitedBody{t: t}, Header: make(http.Header)}, nil
	})
	if err := p.Produce("i.message", nil, "http://instance.test", "i"); err != nil {
		t.Fatal(err)
	}
	p.wg.Wait()
	if seen["global.test"] != 1 || seen["instance.test"] != 1 {
		t.Fatalf("destinations: %v", seen)
	}
	if err := p.Produce("i.message", nil, "http://%invalid/secret", "i"); err == nil || strings.Contains(err.Error(), "secret") {
		t.Fatalf("invalid URL error: %v", err)
	}
}

func TestDeliveryBudgetAndCloseDuringBackoff(t *testing.T) {
	for _, shutdown := range []bool{false, true} {
		t.Run(map[bool]string{false: "budget", true: "shutdown"}[shutdown], func(t *testing.T) {
			p := testProducer(t)
			p.deliveryLimit = 100 * time.Millisecond
			p.retryDelay = time.Hour
			attempted := make(chan struct{})
			var calls atomic.Int32
			p.client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
				if calls.Add(1) == 1 {
					close(attempted)
				}
				return &http.Response{StatusCode: 503, Body: io.NopCloser(strings.NewReader("")), Header: make(http.Header)}, nil
			})
			if err := p.Produce("i.message", nil, "http://example.test", "i"); err != nil {
				t.Fatal(err)
			}
			await(t, attempted)
			done := make(chan struct{})
			go func() {
				if shutdown {
					p.Close()
				} else {
					p.wg.Wait()
				}
				close(done)
			}()
			await(t, done)
			if calls.Load() != 1 {
				t.Fatal("delivery retried beyond budget/shutdown")
			}
		})
	}
}

func TestTransportRetryAndCertificateFailure(t *testing.T) {
	for _, permanent := range []bool{false, true} {
		t.Run(map[bool]string{false: "transient", true: "certificate"}[permanent], func(t *testing.T) {
			p := testProducer(t)
			var calls int
			p.client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				if permanent {
					return nil, &tls.CertificateVerificationError{Err: errors.New("invalid certificate")}
				}
				if calls == 1 {
					return nil, io.ErrUnexpectedEOF
				}
				return &http.Response{StatusCode: 204, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(""))}, nil
			})
			p.sendWebhookWithRetry(context.Background(), "http://example.test", nil, "i")
			want := 2
			if permanent {
				want = 1
			}
			if calls != want {
				t.Fatalf("calls=%d want=%d", calls, want)
			}
		})
	}
}

func TestCapacityRejectsBothDestinationsWithoutPartialDelivery(t *testing.T) {
	p := testProducer(t)
	var calls atomic.Int32
	p.client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		calls.Add(1)
		<-r.Context().Done()
		return nil, r.Context().Err()
	})
	for i := 0; i < maxDeliveries-1; i++ {
		if err := p.Produce("i.message", nil, "http://instance.test", "i"); err != nil {
			t.Fatal(err)
		}
	}
	p.url = "http://global.test"
	if err := p.Produce("i.message", nil, "http://instance.test", "i"); !errors.Is(err, ErrCapacity) {
		t.Fatalf("two destinations accepted with one free slot: %v", err)
	}
	p.mu.Lock()
	active := p.active
	p.mu.Unlock()
	if active != maxDeliveries-1 {
		t.Fatalf("partial admission: active=%d", active)
	}
	p.Close()
	if calls.Load() > maxDeliveries-1 {
		t.Fatal("rejected destination was delivered")
	}
}

type limitedBody struct {
	t    *testing.T
	read int
}

func (b *limitedBody) Read(p []byte) (int, error) {
	b.read += len(p)
	if b.read > maxResponseBytes {
		b.t.Error("unbounded response read")
	}
	return len(p), nil
}
func (b *limitedBody) Close() error {
	if b.read != maxResponseBytes {
		b.t.Errorf("read=%d", b.read)
	}
	return nil
}
