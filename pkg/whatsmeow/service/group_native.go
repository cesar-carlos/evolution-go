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
	sender, alt types.JID
	reason      string
	expires     time.Time
	done        chan struct{}
}

func (g *groupRecovery) observeNative(info types.MessageInfo, reason string) {
	m := g.owner
	key := groupMessageKey{info.Chat, info.ID}
	now := time.Now()
	g.mu.Lock()
	a := g.attempts[key]
	if g.native[key] != nil || (a != nil && now.Before(a.expires)) {
		g.mu.Unlock()
		return
	}
	if len(g.native) >= groupMaxActive {
		g.mu.Unlock()
		m.loggerWrapper.GetLogger(m.userID).LogWarn("[%s] Group sender key unavailable, native retry only reason=%s observation=capacity", m.userID, reason)
		return
	}
	w := &nativeObservation{
		sender: info.Sender.ToNonAD(), alt: info.SenderAlt.ToNonAD(),
		reason: reason, expires: now.Add(nativeObservationWindow), done: make(chan struct{}),
	}
	g.native[key] = w
	g.mu.Unlock()

	m.loggerWrapper.GetLogger(m.userID).LogWarn("[%s] Group sender key unavailable, native retry only reason=%s observation=started", m.userID, reason)
	m.async(func() {
		select {
		case <-w.done:
			return
		case <-m.runtimeContext().Done():
		case <-time.After(time.Until(w.expires)):
		}
		g.mu.Lock()
		if g.native[key] != w {
			g.mu.Unlock()
			return
		}
		g.stopNativeLocked(key)
		g.mu.Unlock()
		g.logNativeOutcome(reason, false)
	})
}

func (g *groupRecovery) stopNativeLocked(key groupMessageKey) {
	if w := g.native[key]; w != nil {
		delete(g.native, key)
		close(w.done)
	}
}

func (g *groupRecovery) matchNativeLocked(key groupMessageKey, evt *events.Message) string {
	w := g.native[key]
	if w == nil || !time.Now().Before(w.expires) || evt.UnavailableRequestID != "" ||
		!evt.Info.IsGroup || evt.Info.StanzaTag != "message" || evt.IsViewOnce || evt.IsViewOnceV2 || evt.IsViewOnceV2Extension ||
		!sameGroupSender(evt.Info, w.sender, w.alt) || !hasGroupContent(evt.Message) {
		return ""
	}
	g.stopNativeLocked(key)
	return w.reason
}

func (g *groupRecovery) logNativeOutcome(reason string, observed bool) {
	m := g.owner
	if !m.run.current() || g.ignored() {
		return
	}
	log := m.loggerWrapper.GetLogger(m.userID)
	if observed {
		log.LogInfo("[%s] Group message recovered source=sender mode=native_only reason=%s result=readable", m.userID, reason)
	} else {
		log.LogWarn("[%s] Group recovery mode=native_only reason=%s result=not_observed window=%s", m.userID, reason, nativeObservationWindow)
	}
}
