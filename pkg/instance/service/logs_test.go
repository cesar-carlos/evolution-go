package instance_service

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/evolution-foundation/evolution-go/pkg/config"
	"github.com/evolution-foundation/evolution-go/pkg/logger"
)

func TestGetLogsRedactsLegacyCredentialsWithoutRewritingHistory(t *testing.T) {
	dir := t.TempDir()
	svc := instances{config: &config.Config{LogDirectory: dir}}
	if err := os.Mkdir(filepath.Join(dir, "owner"), 0700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "owner", "instance.log")
	messages := []string{
		"[owner] UserInfo cache cleared for token: fake-secret, second part\nsuffix",
		"[owner] Attempting to update instance in DB: &{Id:owner Token:fake-secret Webhook:private Proxy:private}",
		"[owner] Passkey required. Open this URL in a browser with the Evolution Passkey Helper extension:\nhttps://web.whatsapp.com/#wapk=private\n(ceremony token=fake-secret, base=private)",
		"[owner] Passkey confirmation code=private (skipHandoffUX from server=false, forced to manual)",
		"[owner] webhook ?token=fake-secret",
		"[owner] normal entry",
	}
	var data bytes.Buffer
	now := time.Now().UTC()
	for i, msg := range messages {
		if err := json.NewEncoder(&data).Encode(logger.LogEntry{InstanceId: "owner", Timestamp: now.Add(time.Duration(i) * time.Nanosecond), Level: "INFO", Message: msg}); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(file, data.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	entries, err := svc.GetLogs("owner", now, now.Add(time.Minute), "info", 100)
	if err != nil || len(entries) != len(messages) || entries[0].Message != "[owner] normal entry" {
		t.Fatal("log filtering or order changed", err)
	}
	result, err := json.Marshal(entries)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"fake-secret", "second part", "suffix", "private"} {
		if bytes.Contains(result, []byte(value)) {
			t.Fatal("credential in administrative log response")
		}
	}
	raw, err := os.ReadFile(file)
	if err != nil || !bytes.Equal(raw, data.Bytes()) {
		t.Fatal("history modified", err)
	}
}
