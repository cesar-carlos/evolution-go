package whatsmeow_service

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"go.mau.fi/whatsmeow/appstate"
	waLog "go.mau.fi/whatsmeow/util/log"

	"github.com/evolution-foundation/evolution-go/pkg/config"
	logger_wrapper "github.com/evolution-foundation/evolution-go/pkg/logger"
)

func receiveFixture(t *testing.T, id string) (sessionLogger, func() string) {
	t.Helper()
	dir := t.TempDir()
	log := logger_wrapper.NewLoggerManager(&config.Config{LogDirectory: dir}).GetLogger(id)
	t.Cleanup(func() { _ = log.Close() })
	return newSessionLogger(id, log, waLog.Noop), func() string {
		data, err := os.ReadFile(filepath.Join(dir, id, "instance.log"))
		if err != nil {
			t.Fatal(err)
		}
		var out strings.Builder
		for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
			var entry logger_wrapper.LogEntry
			if json.Unmarshal([]byte(line), &entry) != nil || entry.InstanceId != id || strings.Contains(line, "private") {
				t.Fatal("invalid or unsafe log")
			}
			out.WriteString(entry.Level + " " + entry.Message + "\n")
		}
		return out.String()
	}
}

func TestReceiveNewsletterDiagnostic(t *testing.T) {
	l, logs := receiveFixture(t, "one")
	l.LogNewsletterIssue("message", "revoke", "missing_content")
	l.LogNewsletterIssue("status", "revoke", "missing_content")
	l.LogNewsletterIssue("message", "edit", "nested_content")
	l.LogNewsletterIssue("private", "private", "private")
	got := logs()
	for _, want := range []string{
		"DEBUG [one] Newsletter skipped stanza=message edit=revoke reason=missing_content client_total=1",
		"WARN [one] Newsletter skipped stanza=status edit=revoke reason=missing_content client_total=2",
		"WARN [one] Newsletter skipped stanza=message edit=edit reason=nested_content client_total=3",
		"WARN [one] Newsletter skipped stanza=unknown edit=unknown reason=unknown client_total=4",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestReceiveAppStateProgress(t *testing.T) {
	l, logs := receiveFixture(t, "one")
	if _, ok := l.Sub("Other").(appstate.ProgressLogger); ok {
		t.Fatal("intercepted unrelated log")
	}
	proc := l.Sub("AppState").(*appStateLogger)
	const low = appstate.WAPatchRegularLow
	const high = appstate.WAPatchRegularHigh
	for v := uint64(4); v <= 6; v++ {
		proc.LogAppStateProgress(low, v, appstate.ProgressMismatch)
		proc.LogAppStateProgress(high, 9, appstate.ProgressFailed)
	}
	got := logs()
	if !strings.Contains(got, "collection=regular_low version=6 result=stored_mismatch consecutive_mismatches=3 failures_at_version=0 action=check_consistency") ||
		!strings.Contains(got, "collection=regular_high version=9 result=apply_failed consecutive_mismatches=0 failures_at_version=3 action=review_resync") ||
		strings.Count(got, "action=review_resync") != 1 {
		t.Fatal("incorrect counters")
	}
	proc.LogAppStateProgress(low, 7, appstate.ProgressStored)
	proc.LogAppStateProgress(low, 8, appstate.ProgressStored)
	proc.LogAppStateProgress(high, 12, appstate.ProgressSnapshot)
	proc.LogAppStateProgress(high, 12, appstate.ProgressFetchFailed)
	proc.LogAppStateProgress(high, 13, appstate.ProgressFailed)
	proc.LogAppStateProgress(low, 10, appstate.ProgressMismatch)
	proc.LogAppStateProgress(low, 15, appstate.ProgressMismatch)
	proc.LogAppStateProgress(low, 15, appstate.ProgressMismatch)
	if !strings.Contains(logs(), "action=check_version") {
		t.Fatal("duplicate version reported as progress")
	}
	proc.LogAppStateProgress("private", 1, "private")
	proc.LogAppStateProgress(low, 15, "private")
	if len(proc.collections) != 2 || proc.collections[low].mismatches != 1 || proc.collections[high].failures != 1 || strings.Count(logs(), "action=progress") != 2 {
		t.Fatal("gap, snapshot or label handling")
	}
}

func TestReceiveAppStateIsolation(t *testing.T) {
	var wg sync.WaitGroup
	for _, id := range []string{"one", "two"} {
		l, logs := receiveFixture(t, id)
		sub := l.Sub("AppState").(appstate.ProgressLogger)
		for range 3 {
			wg.Go(func() {
				sub.LogAppStateProgress(appstate.WAPatchRegular, 7, appstate.ProgressFailed)
				l.LogNewsletterIssue("message", "none", "invalid_protobuf")
			})
		}
		wg.Wait()
		if got := logs(); strings.Count(got, "review_resync") != 1 || strings.Count(got, "client_total=3") != 1 {
			t.Fatal("client state was shared or lost")
		}
	}
}
