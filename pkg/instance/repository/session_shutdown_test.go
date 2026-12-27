package instance_repository

import (
	"os"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestResumeInterruptedSessionPostgres(t *testing.T) {
	dsn := os.Getenv("AUTH_STORE_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("requires isolated AUTH_STORE_TEST_POSTGRES_DSN")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	tx := db.WithContext(t.Context()).Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()
	if err := tx.Exec("CREATE TEMP TABLE instances (id text primary key, token text, jid text, connected boolean, disconnect_reason text, client_name text, events text) ON COMMIT DROP").Error; err != nil {
		t.Fatal(err)
	}
	repo := NewInstanceRepository(tx)
	for _, tc := range []struct{ id, token, jid, reason string }{
		{"interrupted", "same", "device", "socket closed"},
		{"manual", "same", "device", "Disconnected"},
		{"revoked", "same", "", "socket closed"},
		{"replaced", "new", "device", "socket closed"},
		{"changed", "same", "other", "socket closed"},
		{"logout", "same", "device", "Logged out"},
		{"failure", "same", "device", "permanent"},
	} {
		if err := tx.Exec("INSERT INTO instances VALUES (?,?,?,true,'','client','MESSAGE')", tc.id, tc.token, tc.jid).Error; err != nil {
			t.Fatal(err)
		}
		if err := repo.UpdateConnected(tc.id, false, tc.reason); err != nil {
			t.Fatal(err)
		}
		if err := repo.ResumeInterruptedSession(t.Context(), tc.id, "same", "device", "socket closed"); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.ResumeInterruptedSession(t.Context(), "deleted", "same", "device", "socket closed"); err != nil {
		t.Fatal(err)
	}
	rows, err := repo.GetAllConnectedInstancesByClientName("client")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Id != "interrupted" || rows[0].DisconnectReason != "" || rows[0].Events != "MESSAGE" {
		t.Fatal("unexpected restart selection")
	}
	var count int64
	if err := tx.Table("instances").Count(&count).Error; err != nil || count != 7 {
		t.Fatal("changed row count")
	}
}
