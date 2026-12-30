package main

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/lib/pq"
)

func TestMissingAuthDatabaseAfterOutage(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		pings, setup := 0, 0
		created := false
		start := time.Now()
		err := waitAuthDatabase(t.Context(), func(ctx context.Context) error {
			pings++
			if pings == 1 {
				return errors.New("offline")
			}
			if !created {
				return &pq.Error{Code: "3D000"}
			}
			return nil
		}, "fixture", func(ctx context.Context, dsn string) error {
			if _, ok := ctx.Deadline(); !ok || dsn != "fixture" {
				t.Fatal("missing setup scope")
			}
			setup++
			if setup == 1 {
				return errors.New("maintenance connection lost")
			}
			created = true
			return nil
		})
		if err != nil || pings != 4 || setup != 2 || time.Since(start) != 6*time.Second {
			t.Fatalf("pings=%d setup=%d err=%v", pings, setup, err)
		}
	})
}

func TestExistingAuthDatabaseSkipsMaintenance(t *testing.T) {
	for _, want := range []error{nil, &pq.Error{Code: "28P01"}} {
		err := waitAuthDatabase(t.Context(), func(context.Context) error { return want }, "", func(context.Context, string) error { t.Fatal("unexpected setup"); return nil })
		if !errors.Is(err, want) {
			t.Fatal(err)
		}
	}
}
