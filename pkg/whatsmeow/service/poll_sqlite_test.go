package whatsmeow_service

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/evolution-foundation/evolution-go/pkg/config"
	instance_model "github.com/evolution-foundation/evolution-go/pkg/instance/model"
	instance_repository "github.com/evolution-foundation/evolution-go/pkg/instance/repository"
	logger_wrapper "github.com/evolution-foundation/evolution-go/pkg/logger"
	poll_model "github.com/evolution-foundation/evolution-go/pkg/poll/model"
)

func TestSQLiteStartupPersistsPollVotesOutsideSessionStore(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "dbdata"), 0700); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{LogDirectory: filepath.Join(dir, "logs")}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	db, err := sql.Open("sqlite", filepath.Join(dir, "dbdata", "users.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	logger := logger_wrapper.NewLoggerManager(cfg)
	t.Cleanup(func() {
		if err := logger.GetLogger("poll-service").Close(); err != nil {
			t.Error(err)
		}
	})
	start := func() WhatsmeowService {
		return NewWhatsmeowService(nil, nil, nil, nil, cfg, nil, nil,
			nil, nil, nil, db, dir, nil, nil, logger)
	}
	service := start()
	now := time.Now().UTC()
	for _, test := range []struct{ instance, option string }{
		{"first", "old"}, {"second", "other"}, {"first", "new"},
	} {
		vote := &poll_model.PollVote{
			InstanceID: test.instance, PollMessageID: "poll", VoterJid: "123@s.whatsapp.net",
			SelectedOptions: []string{test.option}, VotedAt: now, ReceivedAt: now,
		}
		if err := service.GetPollService().SavePollVote(ctx, vote); err != nil {
			t.Fatal(err)
		}
	}
	if err := service.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("shutdown closed the borrowed users database: %v", err)
	}
	// Drop the idle connection to verify the votes survive reopening the file.
	db.SetMaxIdleConns(0)
	db.SetMaxIdleConns(1)
	service = start()
	defer func() {
		if err := service.Shutdown(ctx); err != nil {
			t.Error(err)
		}
	}()
	for instance, option := range map[string]string{"first": "new", "second": "other"} {
		result, err := service.GetPollService().GetPollResults(ctx, "poll", instance)
		if err != nil {
			t.Fatal(err)
		}
		if result.TotalVotes != 1 || len(result.OptionCounts) != 1 || result.OptionCounts[option] != 1 || !result.Votes[0].VotedAt.Equal(now) {
			t.Fatalf("unexpected result for %s: %+v", instance, result)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "dbdata", "main.db")); !os.IsNotExist(err) {
		t.Fatalf("polls must not open the session store: %v", err)
	}
}

type unpairedSQLiteRepository struct {
	instance_repository.InstanceRepository
}

func (unpairedSQLiteRepository) GetInstanceByID(id string) (*instance_model.Instance, error) {
	return &instance_model.Instance{Id: id}, nil
}

func TestSQLiteForceUpdateJidWithoutPostgres(t *testing.T) {
	service := whatsmeowService{instanceRepository: unpairedSQLiteRepository{}}
	if err := service.ForceUpdateJid("first", "123"); err == nil {
		t.Fatal("cannot recover a missing JID from a nil PostgreSQL pool")
	}
	if err := service.ForceUpdateJid("first", ""); err != nil {
		t.Fatalf("empty number must skip lookup: %v", err)
	}
}
