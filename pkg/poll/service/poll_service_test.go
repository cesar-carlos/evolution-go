package poll_service

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/evolution-foundation/evolution-go/pkg/config"
	logger_wrapper "github.com/evolution-foundation/evolution-go/pkg/logger"
	"github.com/evolution-foundation/evolution-go/pkg/poll/model"
	_ "modernc.org/sqlite"
)

func pollTestLogger(t *testing.T) *logger_wrapper.LoggerManager {
	t.Helper()
	logger := logger_wrapper.NewLoggerManager(&config.Config{LogDirectory: t.TempDir()})
	t.Cleanup(func() {
		if err := logger.GetLogger("poll-service").Close(); err != nil {
			t.Error(err)
		}
	})
	return logger
}

func TestPollDatabaseUnavailable(t *testing.T) {
	logger := pollTestLogger(t)
	closed, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	if err := closed.Close(); err != nil {
		t.Fatal(err)
	}
	for name, service := range map[string]PollService{
		"missing PostgreSQL": NewPollService(nil, logger),
		"missing SQLite":     NewSQLitePollService(nil, logger),
		"migration failure":  NewSQLitePollService(closed, logger),
	} {
		t.Run(name, func(t *testing.T) {
			if err := service.SavePollVote(t.Context(), &model.PollVote{}); err == nil {
				t.Fatal("save should report unavailable storage")
			}
			if result, err := service.GetPollResults(t.Context(), "poll", "one"); err == nil || result != nil {
				t.Fatal("storage failure must not look like an empty poll")
			}
		})
	}
}

func TestSQLitePollCancellation(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	s := NewSQLitePollService(db, pollTestLogger(t))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := s.SavePollVote(ctx, &model.PollVote{InstanceID: "one", PollMessageID: "poll"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("save: %v", err)
	}
	if _, err := s.GetPollResults(ctx, "poll", "one"); !errors.Is(err, context.Canceled) {
		t.Fatalf("query: %v", err)
	}
	result, err := s.GetPollResults(t.Context(), "poll", "one")
	if err != nil || result.TotalVotes != 0 {
		t.Fatalf("unexpected votes after cancellation: %+v, %v", result, err)
	}
}

func TestPostgresPollLegacyKeyProtectsOtherInstances(t *testing.T) {
	dsn := os.Getenv("AUTH_STORE_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("requires isolated AUTH_STORE_TEST_POSTGRES_DSN")
	}
	// Confine DDL and test data to one connection's temporary schema.
	u, err := url.Parse(dsn)
	if err != nil || u.Scheme == "" {
		t.Fatal("expected a PostgreSQL test URL")
	}
	params := u.Query()
	params.Set("search_path", "pg_temp")
	u.RawQuery = params.Encode()
	db, err := sql.Open("postgres", u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	logger := pollTestLogger(t)
	s := NewPollService(db, logger)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	save := func(instance, option string) error {
		return s.SavePollVote(ctx, &model.PollVote{
			PollMessageID: "poll", InstanceID: instance, VoterJid: "123@s.whatsapp.net",
			SelectedOptions: []string{option}, VotedAt: time.Now(), ReceivedAt: time.Now(),
		})
	}
	if err := save("one", "old"); err != nil {
		t.Fatal(err)
	}
	if err := save("one", "updated"); err != nil {
		t.Fatal(err)
	}
	if err := save("two", "unrelated"); err == nil {
		t.Fatal("expected a conflict with the legacy PostgreSQL key")
	}
	result, err := s.GetPollResults(ctx, "poll", "one")
	if err != nil || result.TotalVotes != 1 || result.OptionCounts["updated"] != 1 {
		t.Fatalf("vote not preserved: %+v, %v", result, err)
	}
	result, err = s.GetPollResults(ctx, "poll", "two")
	if err != nil || result.TotalVotes != 0 {
		t.Fatalf("unexpected cross-instance result: %+v, %v", result, err)
	}
}
