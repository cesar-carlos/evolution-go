package whatsmeow_service

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
)

func TestStatusFilterPreservesChatAndNewsletterWebhooks(t *testing.T) {
	for _, tag := range []string{"message", "status"} {
		t.Run(tag, func(t *testing.T) {
			handler, capture := editHandlerFixture(t, nil)
			info := editTestInfo()
			info.Edit = ""
			info.StanzaTag = tag
			if tag == "status" {
				info.IsNewsletterStatus = true
				info.Chat = types.NewJID("channel", types.NewsletterServer)
				info.Sender = info.Chat
				info.SenderAlt = types.EmptyJID
			}
			message := &waE2E.Message{}
			handler.myEventHandler(&events.Message{Info: info, Message: message, RawMessage: message})
			actual := capturedEditWebhook(t, capture)["Info"].(map[string]interface{})
			if actual["StanzaTag"] != tag || actual["IsNewsletterStatus"] != info.IsNewsletterStatus {
				t.Fatal("message classification changed")
			}
		})
	}
}

func TestWebhookSkipDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		event         any
		level, detail string
	}{
		{&events.AppState{Index: []string{"fake-private"}}, "DEBUG", "AppState reason=internal_state"},
		{&events.AppStateSyncComplete{}, "DEBUG", "AppStateSyncComplete reason=sync_complete"},
		{&events.IdentityChange{}, "DEBUG", "IdentityChange reason=internal_identity"},
		{&events.BusinessName{NewBusinessName: "fake-private"}, "DEBUG", "BusinessName reason=internal_business_name"},
		{&events.Message{Info: types.MessageInfo{StanzaTag: "status", ID: "fake-private"}}, "DEBUG", "Message reason=personal_status"},
		{&events.UndecryptableMessage{Info: types.MessageInfo{StanzaTag: "status", ID: "66fake-private"}, UnavailableType: "view_once"}, "DEBUG", "UndecryptableMessage reason=personal_status"},
		{&events.UndecryptableMessage{Info: types.MessageInfo{ID: "fake-private"}}, "WARN", "UndecryptableMessage reason=undecryptable"},
		{&events.OfflineSyncPreview{}, "WARN", "OfflineSyncPreview reason=unhandled"},
		{struct{ Value string }{"fake-private"}, "WARN", "unknown reason=unhandled"},
	} {
		t.Run(tc.detail, func(t *testing.T) {
			m, c := editHandlerFixture(t, &whatsmeow.Client{Store: &store.Device{}})
			m.run = &sessionRun{ctx: t.Context()}
			before := webhookSkip(tc.event).total.Load()
			m.handleEvent(tc.event)
			m.run.workers.Wait()
			if len(c.data) != 0 {
				t.Fatal("unexpected webhook")
			}
			b, err := os.ReadFile(filepath.Join(m.config.LogDirectory, m.userID, "instance.log"))
			if err != nil {
				t.Fatal(err)
			}
			var entry struct{ Level, Message string }
			if json.Unmarshal(b, &entry) != nil || entry.Level != tc.level || !strings.Contains(entry.Message, fmt.Sprintf("WEBHOOK SKIPPED event=%s process_total=%d", tc.detail, before+1)) || strings.Contains(string(b), "fake-private") {
				t.Fatal("unsafe or incorrect skip diagnostic")
			}
		})
	}
}

type warningRecorder struct {
	waLog.Logger
	warnings []string
}

func (r *warningRecorder) Warnf(format string, args ...any) {
	r.warnings = append(r.warnings, fmt.Sprintf(format, args...))
}

func TestStatusLoggerOnlyDowngradesExactNil(t *testing.T) {
	r := &warningRecorder{Logger: waLog.Noop}
	var debug []string
	l := clientStatusLogger{Logger: r, debug: func(f string, a ...any) { debug = append(debug, fmt.Sprintf(f, a...)) }}
	const format = "Set status notification has unexpected content (%T)"
	l.Warnf(format, nil)
	l.Warnf(format, []byte(nil))
	l.Warnf(format, "fake-private")
	for _, args := range [][]any{nil, {nil, nil}} {
		l.Warnf(format, args...)
	}
	l.Warnf("Set status notification has unexpected content (<nil>)")
	l.Warnf("other %T", nil)
	if len(debug) != 1 || !strings.HasPrefix(debug[0], "UserAbout ignored reason=nil_content process_total=") || len(r.warnings) != 6 || r.warnings[0] != fmt.Sprintf(format, []byte(nil)) || r.warnings[5] != "other <nil>" {
		t.Fatal("warning scope changed")
	}
}

func TestUserAboutAndReceiptStillForwarded(t *testing.T) {
	for name, event := range map[string]any{
		"UserAbout": &events.UserAbout{Status: "fixture"},
		"Receipt":   &events.Receipt{Type: types.ReceiptTypeReadSelf, MessageIDs: []types.MessageID{"test"}},
	} {
		m, c := editHandlerFixture(t, nil)
		m.handleEvent(event)
		select {
		case <-c.done:
		case <-time.After(3 * time.Second):
			t.Fatal("missing webhook")
		}
		var post struct {
			Event, State, InstanceToken string
			Data                        struct{ Status string }
		}
		if json.Unmarshal(<-c.data, &post) != nil || post.Event != name || post.InstanceToken != m.token || (name == "Receipt" && post.State != "ReadSelf") || (name == "UserAbout" && post.Data.Status != "fixture") {
			t.Fatal("webhook contract changed")
		}
	}
}
