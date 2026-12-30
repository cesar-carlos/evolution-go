package whatsmeow_service

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	waLog "go.mau.fi/whatsmeow/util/log"

	"github.com/evolution-foundation/evolution-go/pkg/config"
	logger_wrapper "github.com/evolution-foundation/evolution-go/pkg/logger"
)

func TestSessionDiagnosticsInstanceIsolation(t *testing.T) {
	dir := t.TempDir()
	manager := logger_wrapper.NewLoggerManager(&config.Config{LogDirectory: dir})
	var wg sync.WaitGroup
	for _, id := range []string{"one", "two"} {
		log := manager.GetLogger(id)
		t.Cleanup(func() { _ = log.Close() })
		client := newSessionLogger(id, log, waLog.Noop)
		wg.Go(func() {
			if id == "one" {
				client.LogSessionDecryption("personal_status", "previous_session", true)
				client.LogSessionDecryption("direct", "previous_session", true)
			} else {
				client.LogSessionDecryption("personal_status", "no_valid_session", false)
				client.LogSessionDecryption("newsletter", "missing_session", false)
				client.LogSessionDecryption("group", "verification_failed", false)
				client.LogSessionDecryption("broadcast", "recovery_failed", false)
				client.LogSessionDecryption("private-scope", "private-value", false)
				client.LogSessionDecryption("direct", "previous_session", false)
			}
		})
	}
	wg.Wait()
	for id, want := range map[string][]string{
		"one": {
			"DEBUG scope=personal_status result=recovered reason=previous_session",
			"INFO scope=direct result=recovered reason=previous_session",
		},
		"two": {
			"WARN scope=personal_status result=failed reason=no_valid_session",
			"WARN scope=newsletter result=failed reason=missing_session",
			"WARN scope=group result=failed reason=verification_failed",
			"WARN scope=broadcast result=failed reason=recovery_failed",
			"WARN scope=unknown result=unknown reason=unknown",
			"WARN scope=direct result=unknown reason=unknown",
		},
	} {
		data, err := os.ReadFile(filepath.Join(dir, id, "instance.log"))
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(string(data)), "\n")
		if len(lines) != len(want) || strings.Contains(string(data), "private") {
			t.Fatal("unexpected log count or private value")
		}
		for i, line := range lines {
			var entry logger_wrapper.LogEntry
			if err := json.Unmarshal([]byte(line), &entry); err != nil {
				t.Fatal(err)
			}
			prefix := "[" + id + "] Session decryption "
			if entry.InstanceId != id || !strings.HasPrefix(entry.Message, prefix) || entry.Level+" "+strings.TrimPrefix(entry.Message, prefix) != want[i] {
				t.Fatalf("wrong instance, level or classification at %s entry %d", id, i)
			}
		}
	}
}
