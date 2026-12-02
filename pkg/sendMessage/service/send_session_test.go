package send_service

import (
	"context"
	"errors"
	"testing"

	instance_model "github.com/evolution-foundation/evolution-go/pkg/instance/model"
	whatsmeow_service "github.com/evolution-foundation/evolution-go/pkg/whatsmeow/service"
	"go.mau.fi/whatsmeow"
)

type sessionStartFake struct {
	whatsmeow_service.WhatsmeowService
	starts     int
	instanceID string
	cancel     context.CancelFunc
}

func (*sessionStartFake) GetClient(string) *whatsmeow.Client { return nil }

func (s *sessionStartFake) StartInstanceContext(ctx context.Context, id string) error {
	s.starts++
	s.instanceID = id
	if s.cancel != nil {
		s.cancel()
	}
	return ctx.Err()
}

func (s *sessionStartFake) StartInstance(id string) error {
	s.starts++
	s.instanceID = id
	return nil
}

func TestEnsureSendClientSkipsStartWithoutJID(t *testing.T) {
	sessions := &sessionStartFake{}
	service := &sendService{whatsmeowService: sessions}
	client, err := service.ensureSendClient(context.Background(), &instance_model.Instance{Id: "unpaired"})
	if client != nil || !errors.Is(err, ErrNoActiveSession) || sessions.starts != 0 {
		t.Fatalf("unpaired send started a session: client=%v err=%v starts=%d", client, err, sessions.starts)
	}
}

func TestEnsureSendClientStartsPairedSession(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sessions := &sessionStartFake{cancel: cancel}
	service := &sendService{whatsmeowService: sessions}
	client, err := service.ensureSendClient(ctx, &instance_model.Instance{Id: "paired", Jid: "5511999999999:12@s.whatsapp.net"})
	if client != nil || !errors.Is(err, context.Canceled) || sessions.starts != 1 || sessions.instanceID != "paired" {
		t.Fatalf("paired send lost start/cancel: client=%v err=%v starts=%d id=%q", client, err, sessions.starts, sessions.instanceID)
	}
}

func TestEnsureClientConnectedSkipsStartWithoutJID(t *testing.T) {
	sessions := &sessionStartFake{}
	service := &sendService{whatsmeowService: sessions}
	client, err := service.ensureClientConnected(&instance_model.Instance{Id: "unpaired"})
	if client != nil || !errors.Is(err, ErrNoActiveSession) || sessions.starts != 0 {
		t.Fatalf("unpaired ensure started a session: client=%v err=%v starts=%d", client, err, sessions.starts)
	}
}
