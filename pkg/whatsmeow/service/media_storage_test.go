package whatsmeow_service

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/evolution-foundation/evolution-go/pkg/config"
	logger_wrapper "github.com/evolution-foundation/evolution-go/pkg/logger"
	storage_interfaces "github.com/evolution-foundation/evolution-go/pkg/storage/interfaces"
)

type eventMediaStorage struct {
	storage_interfaces.MediaStorage
	url string
	err error
}

func (s eventMediaStorage) Store(context.Context, []byte, string, string) (string, error) {
	return s.url, s.err
}

func TestEventMediaSignedURLStaysOutOfLogs(t *testing.T) {
	const signed = "https://storage.example.test/photo.png?X-Amz-Signature=private-value"
	dir := t.TempDir()
	logs := logger_wrapper.NewLoggerManager(&config.Config{LogDirectory: dir})
	client := &MyClient{userID: "owner", loggerWrapper: logs, mediaStorage: eventMediaStorage{url: signed}}
	t.Cleanup(func() {
		if err := logs.GetLogger("owner").Close(); err != nil {
			t.Error(err)
		}
	})

	message := make(map[string]interface{})
	client.storeEventMedia(message, "success-id", ".png", "image/png", []byte("image"))
	if message["mediaUrl"] != signed || message["mimetype"] != "image/png" {
		t.Fatal("missing signed URL or MIME type on success")
	}
	client.mediaStorage = eventMediaStorage{err: errors.New("upload failed at " + signed)}
	message = make(map[string]interface{})
	client.storeEventMedia(message, "failure-id", ".png", "image/png", []byte("image"))
	if len(message) != 0 {
		t.Fatal("failed upload must leave the event unchanged")
	}

	data, err := os.ReadFile(filepath.Join(dir, "owner", "instance.log"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte("success-id")) || !bytes.Contains(data, []byte("failure-id")) {
		t.Fatal("expected both upload results in the instance log")
	}
	if bytes.Contains(data, []byte("storage.example.test")) || bytes.Contains(data, []byte("private-value")) {
		t.Fatal("signed URL leaked into the instance log")
	}
}
