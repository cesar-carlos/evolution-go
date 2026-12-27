package whatsmeow_service

import (
	"context"
	"errors"
)

const socketClosedReason = "Disconnected emitted because the websocket is closed by the server."

// A stored device alone does not mean that the user wants it online.
func (r *sessionRun) rememberStartupJID(jid string) {
	if r != nil && jid != "" {
		r.startupJID.Store(&jid)
	}
}

// connected also selects the rows loaded by ConnectOnStartup. Keep the last
// persisted state when a paired socket closes during the HTTP drain.
func (m *MyClient) drainingSession() bool {
	svc, ok := m.service.(*whatsmeowService)
	if !ok || svc.sessions == nil || m.run == nil || !m.run.paired.Load() || m.run.retryBlocked() {
		return false
	}
	svc.sessions.mu.Lock()
	defer svc.sessions.mu.Unlock()
	return svc.sessions.closed
}

// A drop can be persisted just before admission closes, or its retry can be
// cancelled during backoff. Remember only those interrupted automatic runs.
// No database access under the registry or slot locks.
func (s *sessionRegistry) interruptedReconnect(id string, run *sessionRun) {
	if run == nil || !run.disconnected.Load() || !run.paired.Load() || run.retryBlocked() {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.closed || run.slot == nil || s.slots[id] != run.slot {
		return
	}
	if s.interrupted == nil {
		s.interrupted = make(map[string]*sessionRun)
	}
	s.interrupted[id] = run
}

// Called after both the event workers and reconnect operations have drained.
// A later manual stop, device revocation or replacement must win.
func (w whatsmeowService) restoreInterruptedSessions(ctx context.Context) error {
	s := w.sessions
	s.mu.Lock()
	pending := s.interrupted
	s.interrupted = nil
	s.mu.Unlock()
	if len(pending) == 0 || w.config == nil || !w.config.ConnectOnStartup {
		return nil
	}
	var failures []error
	for id, run := range pending {
		if ctx.Err() != nil {
			return errors.Join(ctx.Err(), errors.Join(failures...))
		}
		slot := run.slot
		slot.mu.RLock()
		stopped := slot.stopRequests > 0 || slot.pairingExpired || slot.deletedToken != "" || slot.run != nil
		slot.mu.RUnlock()
		if stopped || run.retryBlocked() || !run.paired.Load() {
			continue
		}
		inst := run.data.Instance
		jid := run.startupJID.Load()
		if inst.Id != id || inst.Token == "" || jid == nil {
			continue
		}
		if err := w.instanceRepository.ResumeInterruptedSession(ctx, id, inst.Token, *jid, socketClosedReason); err != nil {
			w.loggerWrapper.GetLogger(id).LogError("[%s] Failed to preserve session for startup: %T", id, err)
			failures = append(failures, errors.New("failed to preserve interrupted session for startup"))
		}
	}
	return errors.Join(failures...)
}
