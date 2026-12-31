package whatsmeow_service

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

func TestGroupRecoveryNativeReasons(t *testing.T) {
	runGroupTest(t, func(t *testing.T, m *MyClient, e *events.UndecryptableMessage, _ *editWebhookCapture) {
		if groupNativeReason(e) != "" {
			t.Fatal("eligible event blocked")
		}
		e.Info.Timestamp = time.Now().Add(-groupMaxAge)
		if groupNativeReason(e) != "" {
			t.Fatal("age boundary changed")
		}
		e.IsUnavailable = true
		for want, change := range map[string]func(*events.UndecryptableMessage){
			"invalid_group":       func(v *events.UndecryptableMessage) { v.Info.IsGroup = false },
			"invalid_sender":      func(v *events.UndecryptableMessage) { v.Info.Sender = types.EmptyJID },
			"invalid_id":          func(v *events.UndecryptableMessage) { v.Info.ID = strings.Repeat("x", 129) },
			"outgoing":            func(v *events.UndecryptableMessage) { v.Info.IsFromMe = true },
			"edit":                func(v *events.UndecryptableMessage) { v.Info.Edit = types.EditAttributeMessageEdit },
			"unsupported_stanza":  func(v *events.UndecryptableMessage) { v.Info.StanzaTag = "private-stanza" },
			"unknown_mode":        func(v *events.UndecryptableMessage) { v.DecryptFailMode = "private-mode" },
			"view_once":           func(v *events.UndecryptableMessage) { v.UnavailableType = events.UnavailableTypeViewOnce },
			"special_unavailable": func(v *events.UndecryptableMessage) { v.UnavailableType = "private-type" },
		} {
			v := *e
			change(&v)
			m.groupRecovery.schedule(&v)
			if groupNativeReason(&v) != want || !strings.Contains(groupLogs(t, m), "reason="+want+" observation=skipped") {
				t.Errorf("missing %s exclusion", want)
			}
		}
		if len(m.groupRecovery.native) != 0 || m.groupRecovery.active != 0 || strings.Contains(groupLogs(t, m), "private") {
			t.Fatal("unexpected observation or identifying log")
		}
	})
}

func TestGroupRecoveryHiddenPassiveOnly(t *testing.T) {
	runGroupTest(t, func(t *testing.T, m *MyClient, e *events.UndecryptableMessage, c *editWebhookCapture) {
		g := m.groupRecovery
		g.send = func(context.Context, types.JID, *waE2E.Message, ...whatsmeow.SendRequestExtra) (whatsmeow.SendResponse, error) {
			t.Error("hidden message triggered phone request")
			return whatsmeow.SendResponse{}, nil
		}
		e.DecryptFailMode = events.DecryptFailHide
		special := *e
		special.UnavailableType = events.UnavailableTypeViewOnce
		g.schedule(&special)
		if len(g.native) != 0 || groupNativeReason(&special) != "view_once" {
			t.Fatal("hidden mode overrode view-once exclusion")
		}
		m.myEventHandler(e)
		synctest.Wait()
		if len(g.native) != 1 || len(g.attempts) != 0 {
			t.Fatal("expected only a passive observation")
		}
		msg := &events.Message{Info: e.Info, Message: &waE2E.Message{Conversation: new("private")}, IsViewOnce: true}
		if !g.accept(msg) || len(g.native) != 1 {
			t.Fatal("view once completed observation or changed routing")
		}
		msg.IsViewOnce = false
		if !g.accept(msg) {
			t.Fatal("blocked sender copy")
		}
		e.Info.ID = "another"
		g.schedule(e)
		time.Sleep(nativeObservationWindow + time.Second)
		synctest.Wait()
		logs := groupLogs(t, m)
		if !strings.Contains(logs, "reason=hidden result=readable") || !strings.Contains(logs, "reason=hidden result=not_observed") || strings.Contains(logs, "private") || len(g.native) != 0 || len(c.data) != 0 || m.run.retryRequested.Load() {
			t.Fatal("incorrect outcome or side effects")
		}
	})
}

func TestGroupRecoveryNativeReadable(t *testing.T) {
	runGroupTest(t, func(t *testing.T, m *MyClient, e *events.UndecryptableMessage, c *editWebhookCapture) {
		g := m.groupRecovery
		g.send = func(context.Context, types.JID, *waE2E.Message, ...whatsmeow.SendRequestExtra) (whatsmeow.SendResponse, error) {
			t.Error("unexpected phone request")
			return whatsmeow.SendResponse{}, nil
		}
		e.IsUnavailable = true
		m.myEventHandler(e)
		m.myEventHandler(e)
		synctest.Wait()
		copyEvent := events.Message{Info: e.Info, Message: &waE2E.Message{Conversation: new("private-text")}}
		for _, change := range []func(*events.Message){
			func(v *events.Message) { v.Info.ID = "other" },
			func(v *events.Message) { v.Info.Chat.User = "other" },
			func(v *events.Message) { v.Info.Sender.User = "other"; v.Info.SenderAlt = types.EmptyJID },
			func(v *events.Message) { v.Info.IsFromMe = true },
			func(v *events.Message) { v.Info.StanzaTag = "status" },
			func(v *events.Message) { v.IsEdit = true },
			func(v *events.Message) { v.IsViewOnce = true },
			func(v *events.Message) { v.UnavailableRequestID = "private-request" },
			func(v *events.Message) { v.Message = nil },
			func(v *events.Message) { v.Message = &waE2E.Message{} },
			func(v *events.Message) { v.Message = &waE2E.Message{MessageContextInfo: &waE2E.MessageContextInfo{}} },
			func(v *events.Message) {
				v.Message = &waE2E.Message{SenderKeyDistributionMessage: &waE2E.SenderKeyDistributionMessage{}}
			},
		} {
			v := copyEvent
			change(&v)
			if g.accept(&v) != (v.UnavailableRequestID == "") {
				t.Fatal("observer changed routing")
			}
		}
		if len(g.native) != 1 || g.active != 0 || len(g.attempts) != 0 {
			t.Fatal("false recovery or retry")
		}
		copyEvent.Info.Sender = e.Info.SenderAlt
		copyEvent.Info.SenderAlt = types.EmptyJID
		var delivered atomic.Int32
		for range 12 {
			go func() {
				if g.accept(&copyEvent) {
					delivered.Add(1)
				}
			}()
		}
		synctest.Wait()
		time.Sleep(nativeObservationWindow + time.Second)
		synctest.Wait()
		logs := groupLogs(t, m)
		if strings.Count(logs, "reason=unavailable observation=started") != 1 || strings.Count(logs, "source=sender mode=native_only reason=unavailable result=readable") != 1 ||
			strings.Contains(logs, "not_observed") || strings.Contains(logs, "private") || strings.Contains(logs, "@g.us") || strings.Contains(logs, "@lid") {
			t.Fatal("missing, duplicate or unsafe outcome")
		}
		if delivered.Load() != 12 || len(g.native) != 0 || len(c.data) != 0 || m.run.retryRequested.Load() {
			t.Fatal("unexpected routing, reconnect, or leaked entry")
		}
	})
}

func TestGroupRecoveryNativeLifetime(t *testing.T) {
	for _, mode := range []string{"timeout", "canceled", "replaced", "ignored", "upgrade"} {
		t.Run(mode, func(t *testing.T) {
			runGroupTest(t, func(t *testing.T, m *MyClient, e *events.UndecryptableMessage, _ *editWebhookCapture) {
				g := m.groupRecovery
				var sent atomic.Int32
				g.send = func(context.Context, types.JID, *waE2E.Message, ...whatsmeow.SendRequestExtra) (whatsmeow.SendResponse, error) {
					sent.Add(1)
					return whatsmeow.SendResponse{}, nil
				}
				e.Info.Timestamp = time.Now().Add(-groupMaxAge - time.Second)
				g.schedule(e)
				synctest.Wait()
				var wantSent int32
				switch mode {
				case "canceled":
					m.run.cancel()
				case "replaced":
					m.run.slot.mu.Lock()
					m.run.slot.run = nil
					m.run.slot.mu.Unlock()
				case "ignored":
					m.settingsMu.Lock()
					m.Instance.IgnoreGroups = true
					m.settingsMu.Unlock()
				case "upgrade":
					e.Info.Timestamp = time.Now()
					g.schedule(e)
					wantSent = 1
				}
				time.Sleep(nativeObservationWindow + time.Second)
				synctest.Wait()
				logs := groupLogs(t, m)
				if strings.Contains(logs, "mode=native_only reason=too_old result=not_observed window=35s") != (mode == "timeout") || len(g.native) != 0 || sent.Load() != wantSent {
					t.Fatal("unexpected outcome or leaked observation")
				}
				if mode == "timeout" && !g.accept(&events.Message{Info: e.Info, Message: &waE2E.Message{Conversation: new("late")}}) {
					t.Fatal("late copy blocked")
				}
			})
		})
	}
}

func TestGroupRecoveryNativeBudget(t *testing.T) {
	runGroupTest(t, func(t *testing.T, m *MyClient, e *events.UndecryptableMessage, _ *editWebhookCapture) {
		g := m.groupRecovery
		e.IsUnavailable = true
		for i := range groupMaxActive + 1 {
			e.Info.ID = fmt.Sprintf("private-%d", i)
			g.schedule(e)
		}
		synctest.Wait()
		if len(g.native) != groupMaxActive || g.active != 0 || !strings.Contains(groupLogs(t, m), "observation=capacity") {
			t.Fatal("unbounded observer or shared budget")
		}
		e.IsUnavailable = false
		g.schedule(e)
		synctest.Wait()
		if g.active != 1 || len(g.attempts) != 1 {
			t.Fatal("native observations blocked recovery")
		}
		m.run.cancel()
		synctest.Wait()
		if len(g.native) != 0 || g.active != 0 {
			t.Fatal("worker survived cancellation")
		}
	})
}
