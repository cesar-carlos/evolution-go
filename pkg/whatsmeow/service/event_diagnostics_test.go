package whatsmeow_service

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/patrickmn/go-cache"
	"go.mau.fi/libsignal/signalerror"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/proto/waSyncAction"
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
		{&events.MarkChatAsRead{
			JID:    types.NewJID("fake-private", types.DefaultUserServer),
			Action: &waSyncAction.MarkChatAsReadAction{Read: new(true)},
		}, "DEBUG", "MarkChatAsRead reason=chat_read_sync"},
		{&events.MarkChatAsRead{
			JID:          types.NewJID("fake-private", types.GroupServer),
			Action:       &waSyncAction.MarkChatAsReadAction{Read: new(false)},
			FromFullSync: true,
		}, "DEBUG", "MarkChatAsRead reason=chat_read_sync"},
		{&events.IdentityChange{}, "DEBUG", "IdentityChange reason=internal_identity"},
		{&events.BusinessName{NewBusinessName: "fake-private"}, "DEBUG", "BusinessName reason=internal_business_name"},
		{&events.Message{Info: types.MessageInfo{StanzaTag: "status", ID: "fake-private"}}, "DEBUG", "Message reason=personal_status"},
		{&events.UndecryptableMessage{Info: types.MessageInfo{StanzaTag: "status", ID: "66fake-private"}, UnavailableType: "view_once"}, "DEBUG", "UndecryptableMessage reason=personal_status"},
		{&events.UndecryptableMessage{Info: types.MessageInfo{ID: "fake-private"}}, "WARN", "UndecryptableMessage reason=undecryptable"},
		{&events.OfflineSyncPreview{Total: 12345, Messages: 12345}, "DEBUG", "OfflineSyncPreview reason=offline_sync_preview"},
		{&events.UnknownCallEvent{}, "WARN", "UnknownCallEvent reason=unhandled"},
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
			if json.Unmarshal(b, &entry) != nil || entry.Level != tc.level || !strings.HasSuffix(entry.Message, fmt.Sprintf("WEBHOOK SKIPPED event=%s process_total=%d", tc.detail, before+1)) || strings.Contains(string(b), "fake-private") {
				t.Fatal("unsafe or incorrect skip diagnostic")
			}
		})
	}
}

func TestMarkChatAsReadPreservesReceipts(t *testing.T) {
	for _, tc := range []struct {
		kind  types.ReceiptType
		state string
	}{
		{types.ReceiptTypeRead, "Read"},
		{types.ReceiptTypeReadSelf, "ReadSelf"},
	} {
		t.Run(tc.state, func(t *testing.T) {
			m, capture := editHandlerFixture(t, nil)
			m.run = &sessionRun{ctx: t.Context()}
			m.processedMessages = cache.New(cache.NoExpiration, 0)
			chat := types.NewJID("10001", types.DefaultUserServer)
			unknown, internal := webhookSkip(struct{}{}), webhookSkip(&events.AppState{})
			beforeUnknown, beforeInternal := unknown.total.Load(), internal.total.Load()
			m.handleEvent(&events.MarkChatAsRead{
				JID: chat, Action: &waSyncAction.MarkChatAsReadAction{Read: new(true)},
			})
			m.run.workers.Wait()
			if len(capture.data) != 0 {
				t.Fatal("chat sync published a webhook")
			}
			if unknown.total.Load() != beforeUnknown || internal.total.Load() != beforeInternal {
				t.Fatal("chat sync incremented another diagnostic")
			}

			m.handleEvent(&events.Receipt{
				MessageSource: types.MessageSource{Chat: chat},
				MessageIDs:    []types.MessageID{"fixture"},
				Type:          tc.kind,
			})
			m.run.workers.Wait()
			if len(capture.data) != 1 || capture.queue != m.userID+".receipt" {
				t.Fatal("expected a single message receipt on the instance queue")
			}
			var post struct {
				Event, State, InstanceID string
				Data                     events.Receipt
			}
			if err := json.Unmarshal(<-capture.data, &post); err != nil {
				t.Fatal(err)
			}
			if post.Event != "Receipt" || post.State != tc.state || post.InstanceID != m.userID ||
				post.Data.Type != tc.kind || len(post.Data.MessageIDs) != 1 || post.Data.MessageIDs[0] != "fixture" {
				t.Fatal("message receipt changed after chat sync")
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

func TestPersonalStatusKeyDiagnostics(t *testing.T) {
	const format = "Error decrypting message %s from %s: %v"
	src := types.MessageSource{Sender: types.NewJID("123", types.HiddenUserServer), Chat: types.StatusBroadcastJID}
	status := src.SourceString()
	safe := regexp.MustCompile(`^Personal status unavailable reason=missing_sender_key process_total=[1-9][0-9]*$`)
	missing := fmt.Errorf("failed to decrypt group message: %w", fmt.Errorf("%w for private-fixture", signalerror.ErrNoSenderKeyForUser))
	state := fmt.Errorf("failed to decrypt group message: %w", fmt.Errorf("%w 12345", signalerror.ErrNoSenderKeyStateForID))
	for _, tc := range []struct {
		name, source string
		err          error
		debug        bool
	}{
		{"sender", status, missing, true},
		{"sender state", status, state, true},
		{"group", "123@lid in 456@g.us", missing, false},
		{"direct", "123@s.whatsapp.net", state, false},
		{"newsletter", "123@newsletter", missing, false},
		{"other broadcast", "123@lid in 456@broadcast", state, false},
		{"lookalike", status + ".invalid", missing, false},
		{"wrong destination", "status@broadcast in 456@g.us", missing, false},
		{"same text", status, errors.New(missing.Error()), false},
		{"different failure", status, errors.New("unexpected failure"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &warningRecorder{Logger: waLog.Noop}
			var debug []string
			l := clientStatusLogger{Logger: r, debug: func(f string, a ...any) { debug = append(debug, fmt.Sprintf(f, a...)) }}
			l.Warnf(format, "private-id", tc.source, tc.err)
			if tc.debug {
				if len(r.warnings) != 0 || len(debug) != 1 || !safe.MatchString(debug[0]) {
					t.Fatal("expected a sanitized diagnostic for a personal status")
				}
			} else if len(debug) != 0 || len(r.warnings) != 1 || r.warnings[0] != fmt.Sprintf(format, "private-id", tc.source, tc.err) {
				t.Fatal("unrelated warning changed")
			}
		})
	}
}

func TestOfflineSyncCompletedStillForwarded(t *testing.T) {
	m, capture := editHandlerFixture(t, nil)
	m.handleEvent(&events.OfflineSyncCompleted{Count: 7})
	select {
	case <-capture.done:
	case <-time.After(3 * time.Second):
		t.Fatal("missing completion webhook")
	}
	var post struct {
		Event string
		Data  events.OfflineSyncCompleted
	}
	if json.Unmarshal(<-capture.data, &post) != nil || post.Event != "OfflineSyncCompleted" || post.Data.Count != 7 {
		t.Fatal("offline completion webhook changed")
	}
}

func TestUnrecognizedStatusWarningKeepsNativeLevel(t *testing.T) {
	const format = "Error decrypting message %s from %s: %v"
	const status = "123@lid in status@broadcast"
	err := signalerror.ErrNoSenderKeyForUser
	r := &warningRecorder{Logger: waLog.Noop}
	l := clientStatusLogger{Logger: r, debug: func(string, ...any) { t.Fatal("unexpected debug log") }}
	l.Warnf("Other warning %s from %s: %v", "id", status, err)
	for _, args := range [][]any{{"id", status}, {nil, status, err}, {"id", nil, err}} {
		if missingPersonalStatusKey(format, args) {
			t.Fatal("malformed diagnostic classified as missing sender key")
		}
	}
	l.Warnf(format, "id", status, err.Error())
	if len(r.warnings) != 2 {
		t.Fatal("warning lost")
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
