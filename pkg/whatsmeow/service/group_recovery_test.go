package whatsmeow_service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"go.mau.fi/libsignal/signalerror"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
)

func runGroupTest(t *testing.T, test func(*testing.T, *MyClient, *events.UndecryptableMessage, *editWebhookCapture)) {
	t.Helper()
	own := types.NewJID("111", types.DefaultUserServer)
	own.Device = 4
	m, c := editHandlerFixture(t, &whatsmeow.Client{Store: &store.Device{ID: &own}})
	// Start the rotating writer outside the virtual clock. Its background
	// maintenance goroutine outlives the client.
	m.loggerWrapper.GetLogger(m.userID).LogInfo("start fixture")
	synctest.Test(t, func(t *testing.T) {
		m.settingsMu = &sync.RWMutex{}
		ctx, cancel := context.WithCancel(t.Context())
		m.run = &sessionRun{ctx: ctx, cancel: cancel, slot: &sessionSlot{}}
		m.run.slot.run = m.run
		t.Cleanup(func() { cancel(); m.run.workers.Wait() })
		m.initGroupRecovery()
		info := types.MessageInfo{ID: "66-private-fixture", StanzaTag: "message", MessageSource: types.MessageSource{
			Chat: types.NewJID("1234", types.GroupServer), IsGroup: true, Sender: types.NewJID("456", types.HiddenUserServer), SenderAlt: types.NewJID("789", types.DefaultUserServer)}}
		test(t, m, &events.UndecryptableMessage{Info: info, MissingGroupSenderKey: true}, c)
	})
}

func groupLogs(t *testing.T, m *MyClient) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(m.config.LogDirectory, m.userID, "instance.log"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestGroupRetryLiveSettings(t *testing.T) {
	newSession := func() *MyClient {
		m, _ := editHandlerFixture(t, &whatsmeow.Client{})
		m.settingsMu = &sync.RWMutex{}
		m.initGroupRecovery()
		return m
	}
	first, second := newSession(), newSession()
	update := func(ignore bool) {
		first.settingsMu.Lock()
		defer first.settingsMu.Unlock()
		instance := *first.Instance
		instance.IgnoreGroups = ignore
		first.Instance = &instance
	}
	skip := first.WAClient.SkipGroupKeyRetry
	if skip == nil || second.WAClient.SkipGroupKeyRetry == nil || skip() {
		t.Fatal("expected native retries by default")
	}
	update(true)
	if !skip() || second.WAClient.SkipGroupKeyRetry() {
		t.Fatal("ignoring groups must be isolated to the updated instance")
	}
	update(false)
	if skip() {
		t.Fatal("re-enabling groups required a new client")
	}
	second.config.EventIgnoreGroup = true
	if !second.WAClient.SkipGroupKeyRetry() {
		t.Fatal("global group filter did not apply to native retries")
	}

	var wg sync.WaitGroup
	wg.Go(func() {
		for i := range 500 {
			update(i%2 == 0)
		}
	})
	for range 500 {
		skip()
	}
	wg.Wait()
	if skip() {
		t.Fatal("callback retained stale settings")
	}
}

func TestGroupRecoveryPhone(t *testing.T) {
	runGroupTest(t, func(t *testing.T, m *MyClient, e *events.UndecryptableMessage, c *editWebhookCapture) {
		var calls atomic.Int32
		var id string
		m.groupRecovery.send = func(ctx context.Context, to types.JID, req *waE2E.Message, extra ...whatsmeow.SendRequestExtra) (whatsmeow.SendResponse, error) {
			calls.Add(1)
			if to != m.WAClient.Store.ID.ToNonAD() || len(extra) != 1 || !extra[0].Peer || extra[0].ID == "" {
				t.Error("not peer-only")
				return whatsmeow.SendResponse{}, errors.New("bad route")
			}
			id = extra[0].ID
			op := req.GetProtocolMessage().GetPeerDataOperationRequestMessage()
			if op.GetPeerDataOperationRequestType() != waE2E.PeerDataOperationRequestType_PLACEHOLDER_MESSAGE_RESEND || len(op.GetPlaceholderMessageResendRequest()) != 1 {
				t.Error("bad request")
			} else {
				k := op.GetPlaceholderMessageResendRequest()[0].GetMessageKey()
				if k.GetRemoteJID() != e.Info.Chat.String() || k.GetParticipant() != e.Info.Sender.String() || k.GetID() != e.Info.ID || k.GetFromMe() {
					t.Error("wrong message")
				}
			}
			return whatsmeow.SendResponse{}, nil
		}
		m.myEventHandler(e)
		m.myEventHandler(e)
		synctest.Wait()
		if calls.Load() != 0 {
			t.Fatal("no grace period")
		}
		time.Sleep(groupRetryDelay + time.Millisecond)
		synctest.Wait()
		if calls.Load() != 1 || id == "" {
			t.Fatal("expected one request")
		}
		phone := &events.Message{Info: e.Info, Message: &waE2E.Message{Conversation: new("synthetic")}, UnavailableRequestID: id}
		phone.Info.Sender = e.Info.SenderAlt
		phone.Info.SenderAlt = types.EmptyJID
		for _, mutate := range []func(*events.Message){
			func(v *events.Message) { v.Info.Sender.User = "other" },
			func(v *events.Message) { v.Info.Chat.User = "other" },
			func(v *events.Message) { v.Info.ID = "other" },
			func(v *events.Message) { v.Info.Chat.Server = types.DefaultUserServer },
			func(v *events.Message) { v.IsViewOnce = true },
			func(v *events.Message) { v.UnavailableRequestID = "other" },
		} {
			copy := *phone
			mutate(&copy)
			if m.groupRecovery.accept(&copy) {
				t.Fatal("mismatched response accepted")
			}
		}
		control := &events.Message{Info: types.MessageInfo{MessageSource: types.MessageSource{IsFromMe: true}}, Message: &waE2E.Message{ProtocolMessage: &waE2E.ProtocolMessage{PeerDataOperationRequestResponseMessage: &waE2E.PeerDataOperationRequestResponseMessage{StanzaID: &id, PeerDataOperationRequestType: waE2E.PeerDataOperationRequestType_PLACEHOLDER_MESSAGE_RESEND.Enum()}}}}
		if m.groupRecovery.accept(control) {
			t.Fatal("peer envelope escaped")
		}
		// Avoid optional group metadata I/O in this offline webhook fixture.
		snapshot := m.snapshot()
		snapshot.WAClient = nil
		snapshot.handleEvent(phone)
		synctest.Wait()
		if len(c.data) != 1 || strings.Contains(string(<-c.data), id) || phone.UnavailableRequestID != id {
			t.Fatal("missing recovered webhook")
		}
		if m.groupRecovery.accept(phone) || m.groupRecovery.accept(&events.Message{Info: e.Info, Message: phone.Message}) {
			t.Fatal("duplicate")
		}
		m.myEventHandler(e)
		time.Sleep(groupResponseWait + time.Second)
		synctest.Wait()
		logs := groupLogs(t, m)
		if calls.Load() != 1 || strings.Contains(logs, "timed out") || !strings.Contains(logs, "source=primary_device") {
			t.Fatal("wrong recovery result")
		}
	})
}

func TestGroupRecoveryNativeAndConcurrent(t *testing.T) {
	runGroupTest(t, func(t *testing.T, m *MyClient, e *events.UndecryptableMessage, _ *editWebhookCapture) {
		m.groupRecovery.send = func(context.Context, types.JID, *waE2E.Message, ...whatsmeow.SendRequestExtra) (whatsmeow.SendResponse, error) {
			t.Error("unexpected phone request")
			return whatsmeow.SendResponse{}, nil
		}
		m.myEventHandler(e)
		synctest.Wait()
		for _, envelope := range []*waE2E.Message{
			{},
			{MessageContextInfo: &waE2E.MessageContextInfo{}},
			{SenderKeyDistributionMessage: &waE2E.SenderKeyDistributionMessage{}},
		} {
			if m.groupRecovery.accept(&events.Message{Info: e.Info, Message: envelope}) {
				t.Error("empty, metadata or key-only envelope counted as content")
			}
		}
		var n atomic.Int32
		for i := 0; i < 20; i++ {
			go func() {
				if m.groupRecovery.accept(&events.Message{Info: e.Info, Message: &waE2E.Message{Conversation: new("fixture")}}) {
					n.Add(1)
				}
			}()
		}
		synctest.Wait()
		time.Sleep(groupRetryDelay + time.Second)
		if n.Load() != 1 || !strings.Contains(groupLogs(t, m), "source=sender") {
			t.Fatal("expected one native copy")
		}
		late := &events.Message{Info: e.Info, Message: &waE2E.Message{}}
		late.Info.Edit = types.EditAttributeMessageEdit
		if !m.groupRecovery.accept(late) {
			t.Fatal("edit swallowed")
		}
	})
}

func TestGroupRecoveryRestrictions(t *testing.T) {
	for _, mode := range []string{"ignored", "global", "hidden", "stop", "updated", "replaced", "view_once", "outgoing", "broadcast", "direct", "status", "empty", "non_key"} {
		t.Run(mode, func(t *testing.T) {
			runGroupTest(t, func(t *testing.T, m *MyClient, e *events.UndecryptableMessage, c *editWebhookCapture) {
				m.groupRecovery.send = func(context.Context, types.JID, *waE2E.Message, ...whatsmeow.SendRequestExtra) (whatsmeow.SendResponse, error) {
					t.Error("unexpected phone request")
					return whatsmeow.SendResponse{}, nil
				}
				switch mode {
				case "ignored":
					m.Instance.IgnoreGroups = true
				case "global":
					m.config.EventIgnoreGroup = true
				case "hidden":
					e.DecryptFailMode = events.DecryptFailHide
				case "view_once":
					e.UnavailableType = events.UnavailableTypeViewOnce
				case "outgoing":
					e.Info.IsFromMe = true
				case "broadcast":
					e.Info.Chat = types.StatusBroadcastJID
					e.Info.ID = "test"
				case "direct":
					e.Info.Chat = e.Info.Sender
					e.Info.ID = "test"
				case "status":
					e.Info.StanzaTag = "status"
				case "empty":
					e.Info.ID = ""
				case "non_key":
					e.MissingGroupSenderKey = false
					e.Info.ID = "test"
				}
				m.myEventHandler(e)
				synctest.Wait()
				switch mode {
				case "stop":
					m.run.cancel()
				case "updated":
					m.settingsMu.Lock()
					m.Instance.IgnoreGroups = true
					m.settingsMu.Unlock()
				case "replaced":
					m.run.slot.mu.Lock()
					m.run.slot.run = nil
					m.run.slot.mu.Unlock()
				}
				time.Sleep(groupRetryDelay + time.Second)
				synctest.Wait()
				if len(c.data) != 0 || m.run.retryRequested.Load() {
					t.Fatal("unexpected event or reconnect")
				}
				if (mode == "ignored" || mode == "global") && !strings.Contains(groupLogs(t, m), "reason=ignored_group") {
					t.Error("missing skip reason")
				}
			})
		})
	}
}

func TestGroupRecoveryFailure(t *testing.T) {
	for _, fail := range []bool{true, false} {
		t.Run(fmt.Sprint(fail), func(t *testing.T) {
			runGroupTest(t, func(t *testing.T, m *MyClient, e *events.UndecryptableMessage, c *editWebhookCapture) {
				var calls atomic.Int32
				m.groupRecovery.send = func(context.Context, types.JID, *waE2E.Message, ...whatsmeow.SendRequestExtra) (whatsmeow.SendResponse, error) {
					calls.Add(1)
					if fail {
						return whatsmeow.SendResponse{}, errors.New("private error")
					}
					return whatsmeow.SendResponse{}, nil
				}
				for i := 0; i < groupMaxActive+2; i++ {
					e.Info.ID = fmt.Sprint("private-fixture", i)
					m.myEventHandler(e)
				}
				synctest.Wait()
				time.Sleep(groupRetryDelay + groupResponseWait + time.Second)
				synctest.Wait()
				text := groupLogs(t, m)
				want := "timed out"
				if fail {
					want = "request failed"
				}
				if len(c.data) != 0 || calls.Load() != groupMaxActive || !strings.Contains(text, want) || !strings.Contains(text, "limit reached") || strings.Contains(text, "private") || strings.Contains(text, "@g.us") || m.groupRecovery.active != 0 {
					t.Error("limits, warning or privacy regression")
				}
			})
		})
	}
}

func TestGroupRecoveryStopInFlight(t *testing.T) {
	runGroupTest(t, func(t *testing.T, m *MyClient, e *events.UndecryptableMessage, _ *editWebhookCapture) {
		var started, stopped bool
		m.groupRecovery.send = func(ctx context.Context, _ types.JID, _ *waE2E.Message, _ ...whatsmeow.SendRequestExtra) (whatsmeow.SendResponse, error) {
			started = true
			<-ctx.Done()
			stopped = true
			return whatsmeow.SendResponse{}, ctx.Err()
		}
		m.myEventHandler(e)
		synctest.Wait()
		time.Sleep(groupRetryDelay + time.Millisecond)
		synctest.Wait()
		if !started || stopped {
			t.Fatal("request was not pending")
		}
		m.run.cancel()
		synctest.Wait()
		if !stopped || m.groupRecovery.active != 0 {
			t.Fatal("request survived shutdown")
		}
	})
}

func TestGroupRecoveryLogger(t *testing.T) {
	r := &warningRecorder{Logger: waLog.Noop}
	var debug []string
	l := clientStatusLogger{Logger: r, groupRecovery: true, debug: func(s string, v ...any) { debug = append(debug, fmt.Sprintf(s, v...)) }}
	for _, err := range []error{signalerror.ErrNoSenderKeyForUser, signalerror.ErrNoSenderKeyStateForID, errors.New("unrelated")} {
		l.Warnf("Error decrypting message %s from %s: %v", "private", "123@lid in 456@g.us", fmt.Errorf("wrapped: %w", err))
	}
	if len(r.warnings) != 1 || len(debug) != 2 || debug[0] != "Group message unavailable reason=missing_sender_key" || debug[1] != debug[0] {
		t.Fatal("diagnostic classification failed")
	}
}

func TestGroupRecoveryAgeAndUnavailable(t *testing.T) {
	runGroupTest(t, func(t *testing.T, m *MyClient, e *events.UndecryptableMessage, _ *editWebhookCapture) {
		var sent atomic.Int32
		m.groupRecovery.send = func(context.Context, types.JID, *waE2E.Message, ...whatsmeow.SendRequestExtra) (whatsmeow.SendResponse, error) {
			sent.Add(1)
			return whatsmeow.SendResponse{}, nil
		}
		e.Info.Timestamp = time.Now().Add(-14*24*time.Hour - time.Second)
		m.groupRecovery.schedule(e)
		e.Info.ID = "hosted"
		e.Info.Timestamp = time.Now()
		e.IsUnavailable = true
		m.groupRecovery.schedule(e)
		time.Sleep(groupRetryDelay + time.Second)
		synctest.Wait()
		if sent.Load() != 0 {
			t.Fatal("requested unavailable or expired message")
		}
		e.IsUnavailable = false
		e.Info.Timestamp = time.Now().Add(-13 * 24 * time.Hour)
		m.groupRecovery.schedule(e)
		time.Sleep(groupRetryDelay + time.Second)
		synctest.Wait()
		if sent.Load() != 1 {
			t.Fatal("eligible message not requested")
		}
	})
}

func TestOutgoingRetryLimit(t *testing.T) {
	for count, want := range map[int]bool{-1: false, 0: true, 1: true, 4: true, 5: false, 99: false} {
		if allowMessageRetry(nil, "", count, nil) != want {
			t.Errorf("count=%d", count)
		}
	}
}
