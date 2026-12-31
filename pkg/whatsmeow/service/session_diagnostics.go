package whatsmeow_service

import (
	"sync/atomic"

	"go.mau.fi/whatsmeow"
	waLog "go.mau.fi/whatsmeow/util/log"

	logger_wrapper "github.com/evolution-foundation/evolution-go/pkg/logger"
)

// Attach the result to the client that actually processed the encrypted
// element. Never infer the instance from adjacent process-wide log entries.
type sessionLogger struct {
	clientStatusLogger
	id              string
	log             *logger_wrapper.Logger
	newsletterTotal *atomic.Uint64
}

var _ whatsmeow.SessionDecryptionLogger = sessionLogger{}

func newSessionLogger(id string, log *logger_wrapper.Logger, base waLog.Logger) sessionLogger {
	return sessionLogger{
		clientStatusLogger: clientStatusLogger{Logger: base, groupRecovery: true, debug: log.LogDebug},
		id:                 id,
		log:                log,
		newsletterTotal:    new(atomic.Uint64),
	}
}

func (l sessionLogger) LogSessionDecryption(scope, reason string, recovered bool) {
	switch scope {
	case "personal_status", "newsletter", "direct", "group", "broadcast":
	default:
		scope = "unknown"
	}
	if recovered && reason == "previous_session" {
		write := l.log.LogInfo
		if scope == "personal_status" {
			write = l.log.LogDebug
		}
		write("[%s] Session decryption scope=%s result=recovered reason=previous_session", l.id, scope)
		return
	}
	switch reason {
	case "no_valid_session", "missing_session", "verification_failed", "recovery_failed":
		if !recovered {
			l.log.LogWarn("[%s] Session decryption scope=%s result=failed reason=%s", l.id, scope, reason)
			return
		}
	}
	l.log.LogWarn("[%s] Session decryption scope=%s result=unknown reason=unknown", l.id, scope)
}
