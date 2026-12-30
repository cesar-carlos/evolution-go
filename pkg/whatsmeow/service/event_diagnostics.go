package whatsmeow_service

import (
	"errors"
	"reflect"
	"strings"
	"sync/atomic"

	"go.mau.fi/libsignal/signalerror"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
)

// One process-wide counter per decision, never indexed by payload or session.
type skipDiagnostic struct {
	reason   string
	expected bool
	total    atomic.Uint64
}

var (
	appStateSkips = struct {
		state, syncComplete, markChatAsRead skipDiagnostic
	}{
		state:          skipDiagnostic{reason: "internal_state", expected: true},
		syncComplete:   skipDiagnostic{reason: "sync_complete", expected: true},
		markChatAsRead: skipDiagnostic{reason: "chat_read_sync", expected: true},
	}
	offlinePreviewSkip = skipDiagnostic{reason: "offline_sync_preview", expected: true}
	identitySkip       = skipDiagnostic{reason: "internal_identity", expected: true}
	businessNameSkip   = skipDiagnostic{reason: "internal_business_name", expected: true}
	statusSkip         = skipDiagnostic{reason: "personal_status", expected: true}
	connectedSkip      = skipDiagnostic{reason: "missing_push_name", expected: true}
	pushNameSkip       = skipDiagnostic{reason: "missing_push_name", expected: true}
	decryptSkip        = skipDiagnostic{reason: "undecryptable"}
	unhandledSkip      = skipDiagnostic{reason: "unhandled"}
)

// WhatsMeow now delivers encrypted status stanzas through the message handler.
func personalStatus(event any) bool {
	var info *types.MessageInfo
	switch evt := event.(type) {
	case *events.Message:
		if evt != nil {
			info = &evt.Info
		}
	case *events.UndecryptableMessage:
		if evt != nil {
			info = &evt.Info
		}
	}
	return info != nil && info.StanzaTag == "status" && !info.IsNewsletterStatus && info.Chat.Server != types.NewsletterServer
}

func webhookSkip(event any) *skipDiagnostic {
	if personalStatus(event) {
		return &statusSkip
	}
	switch event.(type) {
	case *events.AppState:
		return &appStateSkips.state
	case *events.AppStateSyncComplete:
		return &appStateSkips.syncComplete
	case *events.MarkChatAsRead:
		return &appStateSkips.markChatAsRead
	case *events.OfflineSyncPreview:
		return &offlinePreviewSkip
	case *events.IdentityChange:
		return &identitySkip
	case *events.BusinessName:
		return &businessNameSkip
	case *events.Connected:
		return &connectedSkip
	case *events.PushNameSetting:
		return &pushNameSkip
	case *events.UndecryptableMessage:
		return &decryptSkip
	default:
		return &unhandledSkip
	}
}

func (m *MyClient) logWebhookSkip(event any) {
	d := webhookSkip(event)
	name := "unknown"
	// Avoid rendering arbitrary types, struct tags or event fields.
	if t := reflect.TypeOf(event); t != nil && t.Kind() == reflect.Pointer && t.Elem().PkgPath() == reflect.TypeFor[events.Message]().PkgPath() {
		name = t.Elem().Name()
	}
	log := m.loggerWrapper.GetLogger(m.userID)
	write := log.LogWarn
	if d.expected {
		write = log.LogDebug
	}
	write("[%s] WEBHOOK SKIPPED event=%s reason=%s process_total=%d", m.userID, name, d.reason, d.total.Add(1))
}

const statusContentWarning = "Set status notification has unexpected content (%T)"

// Subloggers retain native behavior.
type clientStatusLogger struct {
	waLog.Logger
	debug         func(string, ...any)
	groupRecovery bool
}

var nilStatusTotal atomic.Uint64
var missingStatusKeyTotal atomic.Uint64

// WhatsMeow logs before dispatching UndecryptableMessage. Match the pinned
// MessageSource.SourceString destination and the wrapped error, never its text.
func missingPersonalStatusKey(format string, args []any) bool {
	return missingSenderKeyDestination(format, args) == types.StatusBroadcastJID
}

func missingSenderKeyDestination(format string, args []any) types.JID {
	if format != "Error decrypting message %s from %s: %v" || len(args) != 3 {
		return types.EmptyJID
	}
	_, hasID := args[0].(types.MessageID)
	source, ok := args[1].(string)
	if !hasID || !ok {
		return types.EmptyJID
	}
	sender, chat, found := strings.Cut(source, " in ")
	if !found || sender == "" || strings.Contains(chat, " ") {
		return types.EmptyJID
	}
	err, ok := args[2].(error)
	if !ok || !(errors.Is(err, signalerror.ErrNoSenderKeyForUser) || errors.Is(err, signalerror.ErrNoSenderKeyStateForID)) {
		return types.EmptyJID
	}
	jid, parseErr := types.ParseJID(chat)
	if parseErr != nil || jid.User == "" || jid.String() != chat {
		return types.EmptyJID
	}
	return jid
}

func (l clientStatusLogger) Warnf(format string, args ...any) {
	dest := missingSenderKeyDestination(format, args)
	if dest == types.StatusBroadcastJID {
		l.debug("Personal status unavailable reason=missing_sender_key process_total=%d", missingStatusKeyTotal.Add(1))
		return
	}
	if l.groupRecovery && dest.Server == types.GroupServer {
		// The typed event, never this diagnostic, drives recovery and final warnings.
		l.debug("Group message unavailable reason=missing_sender_key")
		return
	}
	if format == statusContentWarning && len(args) == 1 && args[0] == nil {
		l.debug("UserAbout ignored reason=nil_content process_total=%d", nilStatusTotal.Add(1))
		return
	}
	l.Logger.Warnf(format, args...)
}
