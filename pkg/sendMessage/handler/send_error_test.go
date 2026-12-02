package send_handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	instance_model "github.com/evolution-foundation/evolution-go/pkg/instance/model"
	send_service "github.com/evolution-foundation/evolution-go/pkg/sendMessage/service"
	"github.com/gin-gonic/gin"
)

func TestWriteSendError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantError  string
	}{
		{
			name:       "unregistered number",
			err:        fmt.Errorf("check: %w", send_service.ErrNumberNotRegistered),
			wantStatus: http.StatusBadRequest,
			wantError:  "number is not registered on WhatsApp",
		},
		{
			name:       "unpaired session",
			err:        fmt.Errorf("send: %w", send_service.ErrNoActiveSession),
			wantStatus: http.StatusConflict,
			wantError:  "no active WhatsApp session",
		},
		{
			name:       "other error keeps message",
			err:        errors.New("invalid file format"),
			wantStatus: http.StatusInternalServerError,
			wantError:  "invalid file format",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			writeSendError(c, tt.err)
			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			var body map[string]string
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body["error"] != tt.wantError {
				t.Fatalf("error = %q, want %q", body["error"], tt.wantError)
			}
		})
	}
}

type sendTextStub struct {
	err error
}

func (s sendTextStub) SendText(*send_service.TextStruct, *instance_model.Instance) (*send_service.MessageSendStruct, error) {
	return nil, s.err
}
func (sendTextStub) SendLink(context.Context, *send_service.LinkStruct, *instance_model.Instance) (*send_service.MessageSendStruct, error) {
	return nil, errors.New("unused")
}
func (sendTextStub) SendMediaUrl(*send_service.MediaStruct, *instance_model.Instance) (*send_service.MessageSendStruct, error) {
	return nil, errors.New("unused")
}
func (sendTextStub) SendMediaFile(*send_service.MediaStruct, []byte, *instance_model.Instance) (*send_service.MessageSendStruct, error) {
	return nil, errors.New("unused")
}
func (sendTextStub) SendPoll(*send_service.PollStruct, *instance_model.Instance) (*send_service.MessageSendStruct, error) {
	return nil, errors.New("unused")
}
func (sendTextStub) SendSticker(*send_service.StickerStruct, *instance_model.Instance) (*send_service.MessageSendStruct, error) {
	return nil, errors.New("unused")
}
func (sendTextStub) SendLocation(*send_service.LocationStruct, *instance_model.Instance) (*send_service.MessageSendStruct, error) {
	return nil, errors.New("unused")
}
func (sendTextStub) SendContact(*send_service.ContactStruct, *instance_model.Instance) (*send_service.MessageSendStruct, error) {
	return nil, errors.New("unused")
}
func (sendTextStub) SendButton(*send_service.ButtonStruct, *instance_model.Instance) (*send_service.MessageSendStruct, error) {
	return nil, errors.New("unused")
}
func (sendTextStub) SendList(*send_service.ListStruct, *instance_model.Instance) (*send_service.MessageSendStruct, error) {
	return nil, errors.New("unused")
}
func (sendTextStub) SendCarousel(context.Context, *send_service.CarouselStruct, *instance_model.Instance) (*send_service.MessageSendStruct, error) {
	return nil, errors.New("unused")
}
func (sendTextStub) SendStatusText(*send_service.StatusTextStruct, *instance_model.Instance) (*send_service.MessageSendStruct, error) {
	return nil, errors.New("unused")
}
func (sendTextStub) SendStatusMediaUrl(*send_service.StatusMediaStruct, *instance_model.Instance) (*send_service.MessageSendStruct, error) {
	return nil, errors.New("unused")
}
func (sendTextStub) SendStatusMediaFile(*send_service.StatusMediaStruct, []byte, *instance_model.Instance) (*send_service.MessageSendStruct, error) {
	return nil, errors.New("unused")
}

func TestSendTextMapsDomainErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tt := range []struct {
		name string
		err  error
		want int
	}{
		{"unregistered", send_service.ErrNumberNotRegistered, http.StatusBadRequest},
		{"unpaired", send_service.ErrNoActiveSession, http.StatusConflict},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := &sendHandler{sendMessageService: sendTextStub{err: tt.err}}
			r := gin.New()
			r.Use(func(c *gin.Context) {
				c.Set("instance", &instance_model.Instance{Id: "authenticated", Jid: "1@s.whatsapp.net"})
			})
			r.POST("/send/text", h.SendText)
			req := httptest.NewRequest(http.MethodPost, "/send/text", strings.NewReader(`{"number":"5511999999999","text":"hi"}`))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tt.want {
				t.Fatalf("got %d: %s", w.Code, w.Body.String())
			}
		})
	}
}
