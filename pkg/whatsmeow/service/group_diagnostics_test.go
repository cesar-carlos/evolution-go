package whatsmeow_service

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

func TestGroupRetryDiagnostics(t *testing.T) {
	l, logs := receiveFixture(t, "one")
	other, otherLogs := receiveFixture(t, "two")
	l.LogGroupRetry("missing_sender_key", "submitted", 1, false)
	l.LogGroupRetry("missing_key_state", "skipped", 0, false)
	l.LogGroupRetry("missing_sender_key", "skipped", 1, true)
	l.LogGroupRetry("missing_key_state", "submitted", 2, true)
	l.LogGroupRetry("missing_sender_key", "send_failed", 4, false)
	l.LogGroupRetry("private-cause", "private-error", 123456, false)
	other.LogGroupRetry("missing_sender_key", "limit", 5, false)
	got := logs()
	for _, want := range []string{
		"INFO [one] Group retry receipt cause=missing_sender_key result=submitted attempt=1 prekey_failed=false",
		"DEBUG [one] Group retry receipt cause=missing_key_state result=skipped attempt=0 prekey_failed=false",
		"WARN [one] Group retry receipt cause=missing_sender_key result=skipped attempt=1 prekey_failed=true",
		"WARN [one] Group retry receipt cause=missing_key_state result=submitted attempt=2 prekey_failed=true",
		"WARN [one] Group retry receipt cause=missing_sender_key result=send_failed attempt=4",
		"cause=unknown result=unknown attempt=5",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(got, "recovered") || strings.Contains(got, "limit") || strings.Contains(otherLogs(), "submitted") {
		t.Fatal("submission mistaken for recovery or cross-client diagnostic")
	}
}

func TestGroupRecoveryRecurrence(t *testing.T) {
	runGroupTest(t, func(t *testing.T, m *MyClient, e *events.UndecryptableMessage, _ *editWebhookCapture) {
		g := m.groupRecovery
		e.DecryptFailMode = events.DecryptFailHide
		g.schedule(e)
		e.Info.Sender, e.Info.SenderAlt = e.Info.SenderAlt, e.Info.Sender
		e.Info.ID = "private-other"
		g.schedule(e)
		first := e.Info
		e.Info.SenderAlt = types.NewJID("another-private", types.HiddenUserServer)
		g.schedule(e)
		e.Info = first
		e.Info.Chat = types.NewJID("private-group", types.GroupServer)
		g.schedule(e)
		synctest.Wait()
		re := regexp.MustCompile(`group_ref=([a-f0-9]{24}) sender_ref=([a-f0-9]{24}) group_events=(\d+) sender_events=(\d+)`)
		logs := groupLogs(t, m)
		got := re.FindAllStringSubmatch(logs, -1)
		if len(got) != 4 || got[0][1] != got[1][1] || got[0][2] != got[1][2] || got[1][3] != "2" || got[1][4] != "2" ||
			got[2][3] != "3" || got[2][4] != "1" || got[2][2] == got[0][2] || got[3][1] == got[0][1] || got[3][2] == got[0][2] {
			t.Fatal("unexpected recurrence scopes")
		}
		for _, raw := range []string{"private", "@lid", "@g.us", "@s.whatsapp.net"} {
			if strings.Contains(logs, raw) {
				t.Fatal("raw routing metadata in diagnostics")
			}
		}
		other := newGroupRecovery(m)
		other.logRecurrence(first)
		time.Sleep(groupRetention)
		synctest.Wait()
		g.logRecurrence(first)
		got = re.FindAllStringSubmatch(groupLogs(t, m), -1)
		if len(got) != 6 || got[4][1] == got[0][1] || got[4][2] == got[0][2] || got[5][3] != "1" || got[5][4] != "1" {
			t.Fatal("session isolation or counter expiry failed")
		}
	})
}

func TestGroupRecoveryRecurrenceBound(t *testing.T) {
	runGroupTest(t, func(t *testing.T, m *MyClient, e *events.UndecryptableMessage, _ *editWebhookCapture) {
		g := m.groupRecovery
		var wg sync.WaitGroup
		for i := range groupMaxTracked + 10 {
			wg.Go(func() {
				info := e.Info
				info.Chat = types.NewJID(fmt.Sprint(i), types.GroupServer)
				g.logRecurrence(info)
			})
		}
		wg.Wait()
		if len(g.recurrence.groups) != groupMaxTracked || len(g.recurrence.senders) != groupMaxTracked {
			t.Fatal("recurrence budget not enforced")
		}
	})
}
