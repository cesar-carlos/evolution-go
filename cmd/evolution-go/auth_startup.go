package main

import (
	"context"
	"errors"
	"time"

	whatsmeow_service "github.com/evolution-foundation/evolution-go/pkg/whatsmeow/service"
	"github.com/gomessguii/logger"
)

// Keep the maintenance database optional when the target already exists.
func waitAuthDatabase(ctx context.Context, ping func(context.Context) error, dsn string, ensure func(context.Context, string) error) error {
	return whatsmeow_service.RetryAuthStartup(ctx, func(ctx context.Context) error {
		attempt, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		err := ping(attempt)
		var pg interface{ SQLState() string }
		if !errors.As(err, &pg) || pg.SQLState() != "3D000" {
			return err
		}
		// PostgreSQL may have been offline before the first database creation.
		if err = ensure(attempt, dsn); err != nil {
			// A concurrent replica may have created the database first.
			if !errors.As(err, &pg) || pg.SQLState() != "42P04" {
				return err
			}
		}
		return ping(attempt)
	}, func(delay time.Duration) { logger.LogWarn("PostgreSQL AUTH unavailable, retry in %s", delay) })
}
