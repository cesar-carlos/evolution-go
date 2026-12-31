package whatsmeow_service

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

func TestGroupRecoveryLateReadable(t *testing.T) {
	runGroupTest(t, func(t *testing.T, m *MyClient, e *events.UndecryptableMessage, c *editWebhookCapture) {
		g := m.groupRecovery
		g.send = func(context.Context, types.JID, *waE2E.Message, ...whatsmeow.SendRequestExtra) (whatsmeow.SendResponse, error) {
			t.Error("passive observation requested a copy")
			return whatsmeow.SendResponse{}, nil
		}
		e.DecryptFailMode = events.DecryptFailHide
		m.myEventHandler(e)
		time.Sleep(4*time.Minute + 59*time.Second)
		synctest.Wait()
		g.schedule(e)
		copyEvent := events.Message{Info: e.Info, Message: &waE2E.Message{Conversation: new("private-content")}}
		for _, change := range []func(*events.Message){
			func(v *events.Message) { v.Info.Chat.User = "other" },
			func(v *events.Message) { v.Info.Sender.User = "other"; v.Info.SenderAlt = types.EmptyJID },
			func(v *events.Message) { v.Info.ID = "other" },
			func(v *events.Message) { v.IsEdit = true },
			func(v *events.Message) { v.IsViewOnceV2 = true },
			func(v *events.Message) { v.Info.IsFromMe = true },
			func(v *events.Message) { v.UnavailableRequestID = "private-phone" },
			func(v *events.Message) {
				v.Message = &waE2E.Message{SenderKeyDistributionMessage: &waE2E.SenderKeyDistributionMessage{}}
			},
		} {
			v := copyEvent
			change(&v)
			if g.accept(&v) != (v.UnavailableRequestID == "") {
				t.Fatal("routing changed")
			}
		}
		g.mu.Lock()
		onlyLate := len(g.late) == 1 && len(g.native) == 0 && len(g.attempts) == 0
		g.mu.Unlock()
		if !onlyLate {
			t.Fatal("false match, duplicate observation or active request")
		}
		copyEvent.Info.Sender = e.Info.SenderAlt
		copyEvent.Info.SenderAlt = types.EmptyJID
		var wg sync.WaitGroup
		for range 12 {
			wg.Go(func() {
				if !g.accept(&copyEvent) {
					t.Error("observer blocked a sender copy")
				}
			})
		}
		wg.Wait()
		time.Sleep(time.Minute)
		synctest.Wait()
		logs := groupLogs(t, m)
		if strings.Count(logs, "result=readable timing=late") != 1 || strings.Count(logs, "observation=continued") != 1 ||
			strings.Contains(logs, "observation=expired") || strings.Contains(logs, "private") ||
			len(g.late) != 0 || len(c.data) != 0 || m.run.retryRequested.Load() {
			t.Fatal("late observation lifecycle or privacy regression")
		}
	})
}

func TestGroupRecoveryNativeAlreadyStopped(t *testing.T) {
	runGroupTest(t, func(t *testing.T, m *MyClient, e *events.UndecryptableMessage, _ *editWebhookCapture) {
		m.run.cancel()
		e.DecryptFailMode = events.DecryptFailHide
		m.groupRecovery.schedule(e)
		if len(m.groupRecovery.native) != 0 || strings.Contains(groupLogs(t, m), "observation=started") {
			t.Fatal("session shutdown left an observation without a worker")
		}
	})
}

func TestGroupRecoveryLateLifetime(t *testing.T) {
	for _, mode := range []string{"expired", "canceled", "replaced", "ignored", "upgrade", "full"} {
		t.Run(mode, func(t *testing.T) {
			runGroupTest(t, func(t *testing.T, m *MyClient, e *events.UndecryptableMessage, _ *editWebhookCapture) {
				g := m.groupRecovery
				var sent atomic.Int32
				g.send = func(context.Context, types.JID, *waE2E.Message, ...whatsmeow.SendRequestExtra) (whatsmeow.SendResponse, error) {
					sent.Add(1)
					return whatsmeow.SendResponse{}, nil
				}
				if mode == "full" {
					for i := range groupMaxTracked {
						g.late[groupMessageKey{e.Info.Chat, fmt.Sprint(i)}] = &nativeObservation{}
					}
				}
				e.IsUnavailable = true
				g.schedule(e)
				time.Sleep(nativeObservationWindow + time.Second)
				synctest.Wait()
				g.mu.Lock()
				late, active := len(g.late), len(g.native)
				g.mu.Unlock()
				if mode == "full" {
					if late != groupMaxTracked || active != 0 || !strings.Contains(groupLogs(t, m), "window=35s observation=capacity") {
						t.Fatal("late budget exceeded or capacity not reported")
					}
					return
				}
				if late != 1 || active != 0 {
					t.Fatal("short window budget not released")
				}
				var expected int32
				switch mode {
				case "canceled":
					m.run.cancel()
					synctest.Wait()
					if len(g.late) != 0 {
						t.Fatal("observation survived cancellation")
					}
				case "replaced":
					m.run.slot.mu.Lock()
					m.run.slot.run = nil
					m.run.slot.mu.Unlock()
				case "ignored":
					m.settingsMu.Lock()
					m.Instance.IgnoreGroups = true
					m.settingsMu.Unlock()
				case "upgrade":
					e.IsUnavailable = false
					g.schedule(e)
					expected = 1
				}
				time.Sleep(5*time.Minute - nativeObservationWindow - time.Second)
				synctest.Wait()
				if len(g.late) != 0 || sent.Load() != expected {
					t.Fatal("late budget or request policy changed")
				}
				if mode == "expired" && !g.accept(&events.Message{Info: e.Info, Message: &waE2E.Message{Conversation: new("late")}}) {
					t.Fatal("copy blocked at expiry")
				}
				logs := groupLogs(t, m)
				if strings.Contains(logs, "window=5m0s observation=expired") != (mode == "expired") || strings.Contains(logs, "result=readable") {
					t.Fatal("stale or incorrect terminal result")
				}
			})
		})
	}
}
