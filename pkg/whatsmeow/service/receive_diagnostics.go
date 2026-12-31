package whatsmeow_service

import (
	"sync"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/appstate"
	waLog "go.mau.fi/whatsmeow/util/log"

	logger_wrapper "github.com/evolution-foundation/evolution-go/pkg/logger"
)

var _ whatsmeow.NewsletterIssueLogger = sessionLogger{}
var _ appstate.ProgressLogger = (*appStateLogger)(nil)

func (l sessionLogger) LogNewsletterIssue(stanza, edit, reason string) {
	switch stanza {
	case "message", "status":
	default:
		stanza = "unknown"
	}
	switch edit {
	case "none", "edit", "revoke":
	default:
		edit = "unknown"
	}
	switch reason {
	case "missing_content", "nested_content", "unexpected_type", "invalid_protobuf":
	default:
		reason = "unknown"
	}
	write := l.log.LogWarn
	if stanza == "message" && edit == "revoke" && reason == "missing_content" {
		write = l.log.LogDebug
	}
	write("[%s] Newsletter skipped stanza=%s edit=%s reason=%s client_total=%d", l.id, stanza, edit, reason, l.newsletterTotal.Add(1))
}

// Each client constructs one AppState processor. Keep unrelated subloggers
// unchanged and never retain contact, channel or mutation identifiers.
func (l sessionLogger) Sub(module string) waLog.Logger {
	base := l.Logger.Sub(module)
	if module != "AppState" {
		return base
	}
	return &appStateLogger{Logger: base, id: l.id, log: l.log, collections: make(map[appstate.WAPatchName]collectionProgress)}
}

type appStateLogger struct {
	waLog.Logger
	id          string
	log         *logger_wrapper.Logger
	mu          sync.Mutex
	collections map[appstate.WAPatchName]collectionProgress
}

type collectionProgress struct {
	version              uint64
	mismatches, failures uint64
}

// Three consecutive failed requests at the same checkpoint warrant review.
// Do not reset local state from a callback inside the client's sync lock.
const appStateReviewThreshold = 3

func (l *appStateLogger) LogAppStateProgress(name appstate.WAPatchName, version uint64, result appstate.ProgressResult) {
	switch name {
	case appstate.WAPatchCriticalBlock, appstate.WAPatchCriticalUnblockLow, appstate.WAPatchRegular, appstate.WAPatchRegularLow, appstate.WAPatchRegularHigh:
	default:
		l.log.LogWarn("[%s] AppState collection=unknown", l.id)
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	prev := l.collections[name]
	next := collectionProgress{version: version}
	write := l.log.LogWarn
	action := "monitor"
	switch result {
	case appstate.ProgressFetchFailed, appstate.ProgressFailed:
		next.failures = 1
		if version == prev.version {
			next.failures += prev.failures
		}
		if next.failures >= appStateReviewThreshold {
			action = "review_resync"
		}
	case appstate.ProgressMismatch:
		next.mismatches = 1
		if version <= prev.version && prev.version != 0 {
			action = "check_version"
		} else if version > prev.version && version-prev.version == 1 {
			next.mismatches += prev.mismatches
			if next.mismatches >= appStateReviewThreshold {
				action = "check_consistency"
			}
		}
	case appstate.ProgressStored, appstate.ProgressSnapshot:
		if result == appstate.ProgressStored && version <= prev.version && prev.version != 0 {
			action = "check_version"
		} else if prev.failures == 0 && prev.mismatches == 0 {
			l.collections[name] = next
			return
		} else {
			write = l.log.LogInfo
			action = "progress"
		}
	default:
		l.log.LogWarn("[%s] AppState collection=%s result=unknown", l.id, name)
		return
	}
	l.collections[name] = next
	write("[%s] AppState collection=%s version=%d result=%s consecutive_mismatches=%d failures_at_version=%d action=%s", l.id, name, version, result, next.mismatches, next.failures, action)
}
