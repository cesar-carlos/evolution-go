package whatsmeow_service

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	instance_model "github.com/evolution-foundation/evolution-go/pkg/instance/model"
	"github.com/lib/pq"
	"go.mau.fi/whatsmeow/store/sqlstore"
)

func TestAuthStartupPolicy(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, tc := range []struct {
			name     string
			failure  error
			attempts int
		}{
			{"exhausted", context.DeadlineExceeded, 4},
			{"closed", errAuthStoreClosed, 1},
			{"bad credentials", &pq.Error{Code: "28P01"}, 1},
		} {
			calls := 0
			start := time.Now()
			err := RetryAuthStartup(t.Context(), func(context.Context) error { calls++; return tc.failure }, func(time.Duration) {})
			if !errors.Is(err, tc.failure) || calls != tc.attempts || calls == 4 && time.Since(start) != 14*time.Second {
				t.Errorf("%s calls=%d duration=%s", tc.name, calls, time.Since(start))
			}
		}
	})
}

func TestSessionAuthStartup(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		automatic, qr, cancel bool
		want                  int
	}{
		{"paired", false, false, false, 2},
		{"automatic", true, false, false, 1},
		{"qr", false, true, false, 1},
		{"stop", false, false, true, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				s := newAuthStore(t.Context(), nil, "", "", "")
				defer s.close(t.Context())
				inst := &instance_model.Instance{Connected: true, Jid: "123@s.whatsapp.net"}
				if tc.qr {
					inst.Jid = ""
				}
				run := &sessionRun{ctx: ctx, data: &ClientData{Instance: inst, automatic: tc.automatic}}
				calls := 0
				db, mock, err := sqlmock.New()
				if err != nil {
					t.Fatal(err)
				}
				defer db.Close()
				want := sqlstore.NewWithDB(db, "postgres", nil)
				if tc.want == 2 {
					mock.ExpectQuery("SELECT").WillReturnRows(sqlmock.NewRows([]string{"jid"}))
				}
				s.initialize = func(context.Context) (*sqlstore.Container, *sql.DB, error) {
					calls++
					if calls == 1 {
						return nil, nil, errors.New("transient")
					}
					return want, nil, nil
				}
				start := time.Now()
				got, _, err := s.forSession(run, func(time.Duration) {
					if tc.cancel {
						cancel()
					}
				})
				if err := mock.ExpectationsWereMet(); err != nil {
					t.Fatal(err)
				}
				if tc.want == 2 && (err != nil || got != want || time.Since(start) != 2*time.Second) {
					t.Fatal("expected recovery after first backoff", err)
				}
				if tc.cancel && !errors.Is(err, context.Canceled) {
					t.Fatal("cancellation lost", err)
				}
				if calls != tc.want || tc.want == 1 && err == nil {
					t.Fatalf("calls=%d err=%v", calls, err)
				}
			})
		})
	}
}

func TestAuthStartupDeviceReadRetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		mock.ExpectQuery("SELECT").WillReturnError(errors.New("lost connection"))
		mock.ExpectQuery("SELECT").WillReturnRows(sqlmock.NewRows([]string{"jid"}))
		s := newAuthStore(t.Context(), nil, "", "", "")
		defer s.close(t.Context())
		s.container = sqlstore.NewWithDB(db, "postgres", nil)
		run := &sessionRun{ctx: t.Context(), data: &ClientData{Instance: &instance_model.Instance{Connected: true, Jid: "123@s.whatsapp.net"}}}
		calls := 0
		got, d, err := s.forSession(run, func(time.Duration) { calls++ })
		if err != nil || got != s.container || d != nil || calls != 1 {
			t.Fatalf("calls=%d err=%v", calls, err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
	})
}
