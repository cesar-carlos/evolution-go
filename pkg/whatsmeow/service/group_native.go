package whatsmeow_service

import (
	"time"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

// Check all exclusions before considering a passive observation. An empty
// reason means the existing, limited request to our primary device is allowed.
func groupNativeReason(evt *events.UndecryptableMessage) string {
	info := evt.Info
	switch {
	case !info.IsGroup || info.Chat.User == "" || info.Chat.Server != types.GroupServer:
		return "invalid_group"
	case info.IsFromMe:
		return "outgoing"
	case info.ID == "" || len(info.ID) > 128:
		return "invalid_id"
	case info.Sender.User == "" || (info.Sender.Server != types.HiddenUserServer && info.Sender.Server != types.DefaultUserServer):
		return "invalid_sender"
	case info.Edit != "":
		return "edit"
	case info.StanzaTag != "message":
		return "unsupported_stanza"
	case evt.UnavailableType == events.UnavailableTypeViewOnce:
		return "view_once"
	case evt.UnavailableType != events.UnavailableTypeUnknown:
		return "special_unavailable"
	case evt.DecryptFailMode == events.DecryptFailHide:
		return "hidden"
	case evt.DecryptFailMode != events.DecryptFailShow:
		return "unknown_mode"
	case evt.IsUnavailable:
		return "unavailable"
	case !info.Timestamp.IsZero() && time.Since(info.Timestamp) > groupMaxAge:
		return "too_old"
	default:
		return ""
	}
}

// Use a separate per-client budget so observing a native retry never delays
// or displaces a primary-device request. Never request, deduplicate or publish
// a message on behalf of this observer.
const nativeObservationWindow = groupRetryDelay + groupResponseWait

type nativeObservation struct {
	sender, alt         types.JID
	reason              string
	checkpoint, expires time.Time
	done                chan struct{}
}

func (g *groupRecovery) observeNative(info types.MessageInfo, reason string) {
	m := g.owner
	key := groupMessageKey{info.Chat, info.ID}
	now := time.Now()
	g.mu.Lock()
	a := g.attempts[key]
	if old := g.nativeLocked(key); old != nil && !now.Before(old.expires) {
		g.stopNativeLocked(key)
	}
	if g.nativeLocked(key) != nil || (a != nil && now.Before(a.expires)) {
		g.mu.Unlock()
		return
	}
	if len(g.native) >= groupMaxActive {
		g.mu.Unlock()
		m.loggerWrapper.GetLogger(m.userID).LogWarn("[%s] Group sender key unavailable, native retry only reason=%s observation=capacity", m.userID, reason)
		return
	}
	// Reserve the worker before publishing its slot. Shutdown can reject
	// new work even after the event handler has already started.
	run := m.run
	if run != nil && !run.beginWork() {
		g.mu.Unlock()
		return
	}
	w := &nativeObservation{
		sender: info.Sender.ToNonAD(), alt: info.SenderAlt.ToNonAD(),
		reason: reason, checkpoint: now.Add(nativeObservationWindow), expires: now.Add(groupRetention), done: make(chan struct{}),
	}
	g.native[key] = w
	g.mu.Unlock()

	m.loggerWrapper.GetLogger(m.userID).LogWarn("[%s] Group sender key unavailable, native retry only reason=%s observation=started", m.userID, reason)
	go func() {
		if run != nil {
			defer run.workers.Done()
		}
		g.waitNative(key, w)
	}()
}

// Release the short-window slot after 35s. A late observation only retains
// routing metadata and its cancelable worker, never a phone request slot.
func (g *groupRecovery) waitNative(key groupMessageKey, w *nativeObservation) {
	m := g.owner
	select {
	case <-w.done:
		return
	case <-m.runtimeContext().Done():
	case <-time.After(time.Until(w.checkpoint)):
	}
	current := m.run.current() && !g.ignored()
	g.mu.Lock()
	if g.native[key] != w {
		g.mu.Unlock()
		return
	}
	if !current || len(g.late) >= groupMaxTracked {
		g.stopNativeLocked(key)
		g.mu.Unlock()
		if current {
			g.logNativeOutcome(w.reason, "capacity")
		}
		return
	}
	delete(g.native, key)
	g.late[key] = w
	g.mu.Unlock()
	g.logNativeOutcome(w.reason, "pending")
	select {
	case <-w.done:
		return
	case <-m.runtimeContext().Done():
	case <-time.After(time.Until(w.expires)):
	}
	g.mu.Lock()
	if g.late[key] != w {
		g.mu.Unlock()
		return
	}
	g.stopNativeLocked(key)
	g.mu.Unlock()
	g.logNativeOutcome(w.reason, "expired")
}

func (g *groupRecovery) nativeLocked(key groupMessageKey) *nativeObservation {
	if w := g.native[key]; w != nil {
		return w
	}
	return g.late[key]
}

func (g *groupRecovery) stopNativeLocked(key groupMessageKey) {
	if w := g.nativeLocked(key); w != nil {
		delete(g.native, key)
		delete(g.late, key)
		close(w.done)
	}
}

func (g *groupRecovery) matchNativeLocked(key groupMessageKey, evt *events.Message) (string, string) {
	w := g.nativeLocked(key)
	now := time.Now()
	if w == nil || !now.Before(w.expires) || evt.UnavailableRequestID != "" ||
		!evt.Info.IsGroup || evt.Info.StanzaTag != "message" || evt.IsViewOnce || evt.IsViewOnceV2 || evt.IsViewOnceV2Extension ||
		!sameGroupSender(evt.Info, w.sender, w.alt) || !hasGroupContent(evt.Message) {
		return "", ""
	}
	g.stopNativeLocked(key)
	if !now.Before(w.checkpoint) {
		return w.reason, "late"
	}
	return w.reason, "early"
}

func (g *groupRecovery) logNativeOutcome(reason, outcome string) {
	m := g.owner
	if !m.run.current() || g.ignored() {
		return
	}
	log := m.loggerWrapper.GetLogger(m.userID)
	switch outcome {
	case "early", "late":
		log.LogInfo("[%s] Group message recovered source=sender mode=native_only reason=%s result=readable timing=%s", m.userID, reason, outcome)
	case "pending":
		log.LogInfo("[%s] Group recovery mode=native_only reason=%s result=not_observed window=%s observation=continued", m.userID, reason, nativeObservationWindow)
	case "capacity":
		log.LogWarn("[%s] Group recovery mode=native_only reason=%s result=not_observed window=%s observation=capacity", m.userID, reason, nativeObservationWindow)
	case "expired":
		log.LogWarn("[%s] Group recovery mode=native_only reason=%s result=not_observed window=%s observation=expired", m.userID, reason, groupRetention)
	}
}
