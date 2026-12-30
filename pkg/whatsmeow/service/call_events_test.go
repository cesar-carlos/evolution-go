package whatsmeow_service

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
)

func TestCallRejectDelivery(t *testing.T) {
	creator := types.NewJID("10001", types.DefaultUserServer)
	event := &events.CallReject{
		BasicCallMeta: types.BasicCallMeta{CallID: "fixture-call-id", CallCreator: creator},
		Data:          &waBinary.Node{Tag: "reject", Attrs: waBinary.Attrs{"call-id": "fixture-call-id"}},
	}
	for _, tc := range []struct {
		subscription string
		autoReject   bool
		want         int
	}{
		{"CALL", false, 1},
		{"ALL", false, 1},
		{"MESSAGE,CALL,CALL", true, 1},
		{"MESSAGE", false, 0},
	} {
		t.Run(tc.subscription, func(t *testing.T) {
			m, _ := editHandlerFixture(t, nil)
			m.run = &sessionRun{ctx: t.Context()}
			m.Instance.Events, m.Instance.RejectCall = tc.subscription, tc.autoReject
			m.Instance.Webhook, m.Instance.Token = "https://example.invalid/events", m.token
			m.Instance.RabbitmqEnable, m.Instance.NatsEnable, m.Instance.WebSocketEnable = "enabled", "enabled", "enabled"
			var webhook, ws, rabbit, nats recordingEventProducer
			m.service = &whatsmeowService{
				config: m.config, loggerWrapper: m.loggerWrapper,
				webhookProducer: &webhook, websocketProducer: &ws, rabbitmqProducer: &rabbit, natsProducer: &nats,
			}
			m.handleEvent(event)
			m.run.workers.Wait()

			logs, err := os.ReadFile(filepath.Join(m.config.LogDirectory, m.userID, "instance.log"))
			if err != nil {
				t.Fatal(err)
			}
			for _, forbidden := range []string{"WEBHOOK SKIPPED", event.CallID, creator.String(), m.token} {
				if bytes.Contains(logs, []byte(forbidden)) {
					t.Fatal("unexpected skip or private call data in logs")
				}
			}
			for _, p := range []*recordingEventProducer{&webhook, &ws, &rabbit, &nats} {
				if len(p.deliveries) != tc.want {
					t.Fatalf("got %d deliveries, want %d", len(p.deliveries), tc.want)
				}
			}
			if tc.want == 0 {
				return
			}

			queue, payload := m.userID+".callreject", webhook.deliveries[0].payload
			if webhook.deliveries[0] != (recordedEventDelivery{queue, payload, m.Instance.Webhook, m.userID}) ||
				ws.deliveries[0] != (recordedEventDelivery{queue, payload, m.userID, m.token}) ||
				rabbit.deliveries[0] != (recordedEventDelivery{queue, payload, "enabled", m.userID}) ||
				nats.deliveries[0] != rabbit.deliveries[0] {
				t.Fatal("wrong queue, payload or instance routing")
			}
			var post struct {
				Event, InstanceID, InstanceName, InstanceToken string
				Data                                           struct {
					CallID, CallCreator string
					Data                struct {
						Tag   string
						Attrs map[string]string
					}
				}
			}
			if err := json.Unmarshal([]byte(payload), &post); err != nil {
				t.Fatal(err)
			}
			if post.Event != "CallReject" || post.InstanceID != m.userID || post.InstanceName != m.Instance.Name ||
				post.InstanceToken != m.token || post.Data.CallID != event.CallID || post.Data.CallCreator != creator.String() ||
				post.Data.Data.Tag != "reject" || post.Data.Data.Attrs["call-id"] != event.CallID {
				t.Fatal("CallReject envelope or metadata changed")
			}
		})
	}
}

func TestCallRejectGlobalFilters(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		amqp, nats, specific []string
		wantAMQP, wantNATS   int
	}{
		{"category", []string{"CALL"}, []string{"CALL"}, nil, 1, 1},
		{"unsubscribed", []string{"MESSAGE"}, []string{"MESSAGE"}, nil, 0, 0},
		{"specific only", nil, nil, []string{"CallReject"}, 1, 0},
		{"specific overrides category", []string{"CALL"}, []string{"CALL"}, []string{"CallOffer"}, 0, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, _ := editHandlerFixture(t, nil)
			m.run = &sessionRun{ctx: t.Context()}
			m.Instance.Events = "MESSAGE"
			m.config.AmqpGlobalEnabled, m.config.NatsGlobalEnabled = true, true
			m.config.AmqpGlobalEvents, m.config.NatsGlobalEvents = tc.amqp, tc.nats
			m.config.AmqpSpecificEvents = tc.specific
			var rabbit, nats recordingEventProducer
			m.service = &whatsmeowService{
				config: m.config, loggerWrapper: m.loggerWrapper,
				rabbitmqProducer: &rabbit, natsProducer: &nats,
			}
			m.handleEvent(&events.CallReject{BasicCallMeta: types.BasicCallMeta{CallID: "fixture"}})
			m.run.workers.Wait()

			if len(rabbit.deliveries) != tc.wantAMQP || len(nats.deliveries) != tc.wantNATS {
				t.Fatalf("global deliveries: AMQP=%d NATS=%d", len(rabbit.deliveries), len(nats.deliveries))
			}
			for _, got := range append(rabbit.deliveries, nats.deliveries...) {
				var post struct {
					Event, InstanceID string
					Data              events.CallReject
				}
				if got.queue != "callreject" || got.destination != "global" || got.owner != m.userID ||
					json.Unmarshal([]byte(got.payload), &post) != nil || post.Event != "CallReject" ||
					post.InstanceID != m.userID || post.Data.CallID != "fixture" {
					t.Fatal("wrong global CallReject routing or payload")
				}
			}
		})
	}
}
