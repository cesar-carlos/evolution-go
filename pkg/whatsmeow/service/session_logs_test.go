package whatsmeow_service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/evolution-foundation/evolution-go/pkg/config"
	instance_model "github.com/evolution-foundation/evolution-go/pkg/instance/model"
	"github.com/evolution-foundation/evolution-go/pkg/logger"
	"github.com/evolution-foundation/evolution-go/pkg/passkey/ceremony"
	"github.com/patrickmn/go-cache"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

type pairingLogRepo struct{ logoutRepository }

func (*pairingLogRepo) GetInstanceByID(id string) (*instance_model.Instance, error) {
	return &instance_model.Instance{Id: id, Token: "fake-private", Proxy: "fake-private-proxy"}, nil
}
func (*pairingLogRepo) Update(*instance_model.Instance) error { return nil }

func TestSessionCredentialsStayOutOfLogs(t *testing.T) {
	for name, event := range map[string]any{
		"LoggedOut":           &events.LoggedOut{Reason: events.ConnectFailureLoggedOut},
		"Disconnected":        &events.Disconnected{},
		"ConnectFailure":      &events.ConnectFailure{Reason: events.ConnectFailureGeneric, Message: "fake-private"},
		"PairSuccess":         &events.PairSuccess{},
		"PasskeyRequest":      &events.PairPasskeyRequest{},
		"PasskeyError":        &events.PairPasskeyError{Error: errors.New("fake-private")},
		"PasskeyConfirmation": &events.PairPasskeyConfirmation{Code: "fake-private-code"},
	} {
		t.Run(name, func(t *testing.T) {
			jid := types.NewJID("123", types.DefaultUserServer)
			m, capture := editHandlerFixture(t, &whatsmeow.Client{Store: &store.Device{ID: &jid}})
			m.Instance.Token = "fake-private"
			m.token = m.Instance.Token
			m.instanceRepository = &pairingLogRepo{}
			m.passkeyCeremony = ceremony.NewStore()
			m.userInfoCache = cache.New(cache.NoExpiration, 0)
			m.userInfoCache.Set("other", true, cache.NoExpiration)
			clearCache := name == "LoggedOut" || name == "Disconnected" || name == "ConnectFailure"
			if clearCache {
				m.userInfoCache.Set(m.token, true, cache.NoExpiration)
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			m.run = &sessionRun{ctx: ctx, cancel: cancel, pairingReady: make(chan struct{})}
			m.handleEvent(event)
			var post map[string]any
			select {
			case <-capture.done:
				if err := json.Unmarshal(<-capture.data, &post); err != nil {
					t.Fatal(err)
				}
			case <-time.After(time.Second):
				t.Fatal("event was lost")
			}
			cancel()
			m.run.workers.Wait()
			if post["event"] != name || post["instanceToken"] != m.token {
				t.Fatal("event contract changed")
			}
			if _, found := m.userInfoCache.Get(m.token); clearCache && found {
				t.Fatal("cache was not cleared")
			}
			if _, found := m.userInfoCache.Get("other"); !found {
				t.Fatal("cleared another instance")
			}
			raw, err := os.ReadFile(filepath.Join(m.config.LogDirectory, m.userID, "instance.log"))
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Contains(raw, []byte("fake-private")) || bytes.Contains(raw, []byte("#wapk=")) || bytes.Contains(raw, []byte("for token:")) {
				t.Fatal("session credentials logged")
			}
			if name == "PasskeyRequest" {
				data := post["data"].(map[string]any)
				tok := data["ceremonyToken"].(string)
				if tok == "" || data["openUrl"] == "" || bytes.Contains(raw, []byte(tok)) {
					t.Fatal("passkey missing from event or logged")
				}
			}
		})
	}
}

func TestPushNameDoesNotAuthenticateReconnect(t *testing.T) {
	m, _ := editHandlerFixture(t, &whatsmeow.Client{Store: &store.Device{}})
	m.run = &sessionRun{ctx: t.Context(), ready: make(chan struct{})}
	m.handleEvent(&events.PushNameSetting{})
	select {
	case <-m.run.ready:
		t.Fatal("profile update signalled successful authentication")
	default:
	}
	m.instanceRepository = &logoutRepository{}
	m.handleEvent(&events.Connected{})
	if !m.Instance.Connected {
		t.Fatal("authenticated client without a profile name stayed disconnected")
	}
	select {
	case <-m.run.ready:
	default:
		t.Fatal("Connected did not signal success")
	}
}

func TestReconnectLogsByInstance(t *testing.T) {
	dir := t.TempDir()
	logs := logger.NewLoggerManager(&config.Config{LogDirectory: dir})
	for _, id := range []string{"one", "two"} {
		t.Cleanup(func() {
			if err := logs.GetLogger(id).Close(); err != nil {
				t.Error(err)
			}
		})
	}
	s, ctx := testSessions(t)
	s.logs = logs
	s.wait = func(context.Context, time.Duration) error { return nil }
	for _, id := range []string{"one", "one", "two"} {
		old, err := s.start(ctx, sessionData(id), liveSession)
		if err != nil {
			t.Fatal(err)
		}
		<-old.ready
		old.disconnected.Store(true)
		load := func(context.Context) (*ClientData, error) { return sessionData(id), nil }
		execute := func(r *sessionRun) {
			r.paired.Store(true)
			liveSession(r)
		}
		if id == "two" {
			execute = func(r *sessionRun) { r.signalReady(errors.New("fake-private")) }
		}
		if err := s.reconnect(id, old, load, execute); err != nil {
			t.Fatal(err)
		}
		s.operations.Wait()
	}
	for _, id := range []string{"one", "two"} {
		data, err := os.ReadFile(filepath.Join(dir, id, "instance.log"))
		if err != nil {
			t.Fatal(err)
		}
		var outcomes []string
		for _, line := range bytes.Split(bytes.TrimSpace(data), []byte("\n")) {
			var entry logger.LogEntry
			if err := json.Unmarshal(line, &entry); err != nil {
				t.Fatal(err)
			}
			if entry.InstanceId != id || !strings.Contains(entry.Message, "duration_ms=") || !strings.Contains(entry.Message, "trigger=disconnected") ||
				strings.Contains(entry.Message, "token-") || strings.Contains(entry.Message, "fake-private") || strings.Contains(entry.Message, "code=503") {
				t.Fatal("unsafe or misattributed diagnostic")
			}
			outcomes = append(outcomes, entry.Level+" "+entry.Message)
		}
		joined := strings.Join(outcomes, "\n")
		if id == "one" {
			if len(outcomes) != 4 || !strings.Contains(outcomes[2], "WARN ") || !strings.Contains(outcomes[2], "consecutive_drops=2") || !strings.Contains(outcomes[3], "result=connected attempt=1") {
				t.Fatal("missing recurrence or recovery")
			}
		} else if len(outcomes) != 6 || strings.Contains(joined, "consecutive_drops=2") || !strings.HasPrefix(outcomes[5], "ERROR ") || !strings.Contains(outcomes[5], "result=exhausted attempt=5") {
			t.Fatal("missing exhaustion or shared counter")
		}
	}
}

func TestReconnectSeriesResetsAfterGap(t *testing.T) {
	slot := &sessionSlot{}
	r := &sessionRun{}
	r.disconnected.Store(true)
	now := time.Now()
	for i, d := range []time.Duration{0, 9 * time.Minute, 19 * time.Minute} {
		if got := slot.newReconnectReport("one", r, now.Add(d)).drops; got != []int{1, 2, 1}[i] {
			t.Fatalf("unexpected drop count %d", got)
		}
	}
}

func TestStreamDiagnosticOnlyLogsNumericCodes(t *testing.T) {
	m, _ := editHandlerFixture(t, &whatsmeow.Client{})
	m.handleEvent(&events.StreamError{Code: "502"})
	m.handleEvent(&events.StreamError{Code: "fake-private"})
	data, err := os.ReadFile(filepath.Join(m.config.LogDirectory, m.userID, "instance.log"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte("fake-private")) || !bytes.Contains(data, []byte("code=502")) || !bytes.Contains(data, []byte("code=unknown")) {
		t.Fatal("untrusted stream error code")
	}
}

func TestUndecryptableReconnectUsesCancellableSessionGate(t *testing.T) {
	s, ctx := testSessions(t)
	m, _ := editHandlerFixture(t, nil)
	repo := &logoutRepository{}
	m.service = &whatsmeowService{sessions: s, config: m.config, instanceRepository: repo}
	entered := make(chan struct{})
	s.wait = func(ctx context.Context, _ time.Duration) error { close(entered); <-ctx.Done(); return ctx.Err() }
	r, err := s.start(ctx, sessionData(m.userID), liveSession)
	if err != nil {
		t.Fatal(err)
	}
	<-r.ready
	r.paired.Store(true)
	m.run = r
	for _, id := range []string{"66fake-private", "67fake-private"} {
		m.myEventHandler(&events.UndecryptableMessage{Info: types.MessageInfo{ID: id}})
	}
	select {
	case <-entered:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if err := s.stop(ctx, m.userID, StopManual, "", nil); err != nil {
		t.Fatal(err)
	}
	s.operations.Wait()
	if repo.loaded.Load() {
		t.Fatal("manual stop did not cancel legacy reconnect")
	}
}

func TestTerminalStreamEventStopsRunWithoutRevokingPairing(t *testing.T) {
	m, _ := editHandlerFixture(t, nil)
	m.instanceRepository = &logoutRepository{}
	m.userInfoCache = cache.New(cache.NoExpiration, 0)
	m.Instance.Connected = true
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	m.run = &sessionRun{ctx: ctx, cancel: cancel}
	m.run.paired.Store(true)
	m.handleEvent(&events.StreamReplaced{})
	if ctx.Err() == nil || !m.run.retryBlocked() || !m.run.paired.Load() || m.run.loggedOut.Load() || m.Instance.Connected {
		t.Fatal("stream replacement must stop retries without logging out the device")
	}
}

func TestExplicitReconnectWithoutDeviceDoesNotReportAuthentication(t *testing.T) {
	dir := t.TempDir()
	logs := logger.NewLoggerManager(&config.Config{LogDirectory: dir})
	t.Cleanup(func() {
		if err := logs.GetLogger("one").Close(); err != nil {
			t.Error(err)
		}
	})
	s, _ := testSessions(t)
	s.logs = logs
	// Stored JID, but the store did not find its device. Transport is ready for QR.
	load := func(context.Context) (*ClientData, error) { return sessionData("one"), nil }
	if err := s.reconnect("one", nil, load, liveSession); err != nil {
		t.Fatal(err)
	}
	s.operations.Wait()
	raw, err := os.ReadFile(filepath.Join(dir, "one", "instance.log"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(raw, []byte("result=pairing")) || bytes.Contains(raw, []byte("result=connected")) {
		t.Fatal("transport incorrectly reported as authenticated")
	}
}
