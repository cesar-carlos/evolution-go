package whatsmeow_service

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/patrickmn/go-cache"
	"go.mau.fi/whatsmeow/types/events"
)

type shutdownRepository struct {
	logoutRepository
	connected atomic.Bool
	writes    atomic.Int32
	resumes   atomic.Int32
	onWrite   func()
	fail      error
}

func (r *shutdownRepository) UpdateConnected(_ string, connected bool, _ string) error {
	r.writes.Add(1)
	if r.onWrite != nil {
		r.onWrite()
	}
	r.connected.Store(connected)
	return nil
}

func (r *shutdownRepository) ResumeInterruptedSession(ctx context.Context, id, token, jid, reason string) error {
	if ctx.Err() != nil || id != editTestInstanceID || token != "token-"+id || jid != sessionData(id).Instance.Jid || reason != "Disconnected emitted because the websocket is closed by the server." {
		return errors.New("wrong restart identity or cause")
	}
	r.resumes.Add(1)
	if r.fail != nil {
		return r.fail
	}
	r.connected.Store(true)
	return nil
}

func shutdownFixture(t *testing.T) (*whatsmeowService, *MyClient, *shutdownRepository, context.Context) {
	t.Helper()
	s, ctx := testSessions(t)
	m, _ := editHandlerFixture(t, nil)
	repo := &shutdownRepository{}
	repo.connected.Store(true)
	svc := &whatsmeowService{sessions: s, config: m.config, loggerWrapper: m.loggerWrapper, instanceRepository: repo, authStore: newAuthStore(ctx, nil, "", t.TempDir(), "")}
	m.config.ConnectOnStartup = true
	m.service = svc
	m.instanceRepository = repo
	m.userInfoCache = cache.New(cache.NoExpiration, 0)
	data := sessionData(m.userID)
	data.Instance.Connected = true
	data.Instance.Events = "MESSAGE"
	m.Instance = data.Instance
	m.token = data.Instance.Token
	run, err := s.start(ctx, data, liveSession)
	if err != nil {
		t.Fatal(err)
	}
	<-run.ready
	run.paired.Store(true)
	m.run = run
	return svc, m, repo, ctx
}

func TestShutdownPreservesConnectedSession(t *testing.T) {
	for _, when := range []string{"draining", "writing", "backoff"} {
		t.Run(when, func(t *testing.T) {
			svc, m, repo, ctx := shutdownFixture(t)
			entered := make(chan struct{})
			svc.sessions.wait = func(ctx context.Context, _ time.Duration) error { close(entered); <-ctx.Done(); return ctx.Err() }
			switch when {
			case "draining":
				svc.BeginShutdown()
			case "writing":
				repo.onWrite = svc.BeginShutdown
			}
			m.myEventHandler(&events.Disconnected{})
			if when == "backoff" {
				select {
				case <-entered:
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				}
				if repo.connected.Load() {
					t.Fatal("normal drop did not update connection state")
				}
			}
			if err := svc.Shutdown(ctx); err != nil {
				t.Fatal(err)
			}
			if !repo.connected.Load() || repo.loaded.Load() {
				t.Fatal("paired instance lost startup eligibility or dialed during shutdown")
			}
			if when == "draining" {
				if repo.writes.Load() != 0 || repo.resumes.Load() != 0 {
					t.Fatal("shutdown callback changed persisted intent")
				}
			} else if repo.resumes.Load() != 1 {
				t.Fatal("interrupted disconnect not recovered exactly once")
			}
		})
	}
}

func TestShutdownDoesNotResumeBlockedSession(t *testing.T) {
	for _, why := range []string{"unpaired", "permanent", "logged out", "disabled", "manual", "never online", "deleted", "late revocation"} {
		t.Run(why, func(t *testing.T) {
			svc, m, repo, ctx := shutdownFixture(t)
			switch why {
			case "unpaired":
				m.run.paired.Store(false)
			case "permanent":
				m.run.permanent.Store(true)
			case "logged out":
				m.run.loggedOut.Store(true)
			case "never online":
				m.run.startupJID.Store(nil)
			case "deleted":
				m.run.slot.mu.Lock()
				m.run.slot.deletedToken = m.token
				m.run.slot.mu.Unlock()
			case "disabled":
				svc.config.ConnectOnStartup = false
			case "manual":
				m.run.slot.mu.Lock()
				m.run.slot.stopRequests++
				m.run.slot.mu.Unlock()
			}
			repo.onWrite = svc.BeginShutdown
			m.myEventHandler(&events.Disconnected{})
			if why == "late revocation" {
				m.run.loggedOut.Store(true)
			}
			if err := svc.Shutdown(ctx); err != nil {
				t.Fatal(err)
			}
			if repo.resumes.Load() != 0 || repo.loaded.Load() || repo.connected.Load() {
				t.Fatal("unexpected restart")
			}
		})
	}
}

func TestShutdownReportsResumeFailureAndClosesStore(t *testing.T) {
	svc, m, repo, ctx := shutdownFixture(t)
	repo.onWrite = svc.BeginShutdown
	repo.fail = errors.New("private database error")
	m.myEventHandler(&events.Disconnected{})
	err := svc.Shutdown(ctx)
	if err == nil || err.Error() != "failed to preserve interrupted session for startup" || !svc.authStore.closed {
		t.Fatal("shutdown lost persistence failure, leaked its details or left the auth store open")
	}
}

func TestShutdownConcurrentDrop(t *testing.T) {
	svc, m, repo, ctx := shutdownFixture(t)
	start := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		<-start
		m.myEventHandler(&events.Disconnected{})
	}()
	close(start)
	svc.BeginShutdown()
	if err := svc.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	<-done
	if !repo.connected.Load() || repo.loaded.Load() {
		t.Fatal("concurrent shutdown left an authenticated session offline")
	}
}
