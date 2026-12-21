package whatsmeow_service

import (
	"time"

	logger_wrapper "github.com/evolution-foundation/evolution-go/pkg/logger"
)

// The slot retains only the last automatic drop and a count, never event
// payloads, connection errors or credential-bearing instance snapshots.
type reconnectReport struct {
	log            *logger_wrapper.Logger
	id, trigger    string
	started        time.Time
	attempt, drops int
}

// Caller holds slot.mu. A gap of ten minutes starts a new series.
func (slot *sessionSlot) newReconnectReport(id string, expected *sessionRun, now time.Time) reconnectReport {
	report := reconnectReport{id: id, trigger: "requested", started: now}
	if expected == nil {
		return report
	}
	if !expected.disconnected.Load() {
		report.trigger = "undecryptable"
		return report
	}
	report.trigger = "disconnected"
	if now.Sub(slot.lastDrop) >= 10*time.Minute {
		slot.consecutiveDrops = 0
	}
	slot.lastDrop = now
	slot.consecutiveDrops++
	report.drops = slot.consecutiveDrops
	return report
}

func (r reconnectReport) record(result string) {
	if r.log == nil {
		return
	}
	write := r.log.LogInfo
	switch result {
	case "started":
		if r.drops > 1 {
			write = r.log.LogWarn
		}
	case "retry", "permanent", "session_changed":
		write = r.log.LogWarn
	case "failed", "exhausted", "load_failed", "start_failed":
		write = r.log.LogError
	}
	write("[%s] reconnect trigger=%s result=%s attempt=%d duration_ms=%d consecutive_drops=%d", r.id, r.trigger, result, r.attempt, time.Since(r.started).Milliseconds(), r.drops)
}
