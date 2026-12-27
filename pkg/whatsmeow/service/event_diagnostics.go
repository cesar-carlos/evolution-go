package whatsmeow_service

import (
	"reflect"
	"sync/atomic"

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
	appStateSkip     = skipDiagnostic{reason: "internal_state", expected: true}
	syncSkip         = skipDiagnostic{reason: "sync_complete", expected: true}
	identitySkip     = skipDiagnostic{reason: "internal_identity", expected: true}
	businessNameSkip = skipDiagnostic{reason: "internal_business_name", expected: true}
	statusSkip       = skipDiagnostic{reason: "personal_status", expected: true}
	connectedSkip    = skipDiagnostic{reason: "missing_push_name", expected: true}
	pushNameSkip     = skipDiagnostic{reason: "missing_push_name", expected: true}
	decryptSkip      = skipDiagnostic{reason: "undecryptable"}
	unhandledSkip    = skipDiagnostic{reason: "unhandled"}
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
		return &appStateSkip
	case *events.AppStateSyncComplete:
		return &syncSkip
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

// Only the root client emits this warning. Subloggers retain native behavior.
type clientStatusLogger struct {
	waLog.Logger
	debug func(string, ...any)
}

var nilStatusTotal atomic.Uint64

func (l clientStatusLogger) Warnf(format string, args ...any) {
	if format == statusContentWarning && len(args) == 1 && args[0] == nil {
		l.debug("UserAbout ignored reason=nil_content process_total=%d", nilStatusTotal.Add(1))
		return
	}
	l.Logger.Warnf(format, args...)
}
