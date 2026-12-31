package whatsmeow_service

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

var _ whatsmeow.GroupRetryLogger = sessionLogger{}

// Submission is a local transport result. Only a matched, readable event
// may report recovery. Never copy arbitrary values from the dependency.
func (l sessionLogger) LogGroupRetry(cause, result string, attempt int, prekeyFailed bool) {
	switch cause {
	case "missing_sender_key", "missing_key_state":
	default:
		cause = "unknown"
	}
	switch result {
	case "handler_failed", "identity_failed", "limit", "send_failed", "submitted", "skipped":
	default:
		result = "unknown"
	}
	write := l.log.LogWarn
	if result == "skipped" && attempt == 0 && !prekeyFailed && cause != "unknown" {
		write = l.log.LogDebug
	} else if result == "submitted" && !prekeyFailed && cause != "unknown" {
		write = l.log.LogInfo
	}
	write("[%s] Group retry receipt cause=%s result=%s attempt=%d prekey_failed=%t", l.id, cause, result, min(5, max(0, attempt)), prekeyFailed)
}

type groupBucket struct {
	until  time.Time
	events uint64
}

// Each client owns an independent secret. A sender reference is scoped to a
// group, even within one client. Only aliases are retained by the counters.
type groupRecurrence struct {
	secret          [32]byte
	groups, senders map[string]groupBucket
}

func newGroupRecurrence() groupRecurrence {
	r := groupRecurrence{groups: make(map[string]groupBucket), senders: make(map[string]groupBucket)}
	rand.Read(r.secret[:])
	return r
}

func (r *groupRecurrence) alias(scope string, jid types.JID) string {
	h := hmac.New(sha256.New, r.secret[:])
	h.Write([]byte(scope))
	h.Write([]byte{0})
	h.Write([]byte(jid.ToNonAD().String()))
	return hex.EncodeToString(h.Sum(nil)[:12])
}

func recordGroupEvent(buckets map[string]groupBucket, ref string, now time.Time) uint64 {
	b, exists := buckets[ref]
	if !exists && len(buckets) >= groupMaxTracked {
		var oldest string
		for k, v := range buckets {
			if oldest == "" || v.until.Before(buckets[oldest].until) {
				oldest = k
			}
		}
		delete(buckets, oldest)
	}
	if !now.Before(b.until) {
		b = groupBucket{until: now.Add(groupRetention)}
	}
	b.events++
	buckets[ref] = b
	return b.events
}

func (g *groupRecovery) logRecurrence(info types.MessageInfo) {
	r := &g.recurrence
	sender := info.Sender
	if sender.Server == types.DefaultUserServer && info.SenderAlt.Server == types.HiddenUserServer && info.SenderAlt.User != "" {
		sender = info.SenderAlt
	}
	groupRef := r.alias("group", info.Chat)
	senderRef := r.alias(groupRef, sender)
	g.mu.Lock()
	now := time.Now()
	groups := recordGroupEvent(r.groups, groupRef, now)
	senders := recordGroupEvent(r.senders, senderRef, now)
	g.mu.Unlock()
	m := g.owner
	m.loggerWrapper.GetLogger(m.userID).LogInfo("[%s] Group key failure group_ref=%s sender_ref=%s group_events=%d sender_events=%d window=%s", m.userID, groupRef, senderRef, groups, senders, groupRetention)
}
