package whatsmeow_service

import (
	"context"
	"errors"
	"time"

	"github.com/evolution-foundation/evolution-go/pkg/utils"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"
)

// RetryAuthStartup runs inside the caller's lifetime. Only use for idempotent
// store initialization and connectivity checks, never for a WhatsApp connect.
func RetryAuthStartup(ctx context.Context, try func(context.Context) error, warn func(time.Duration)) error {
	for delay := 2 * time.Second; ; delay *= 2 {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := try(ctx)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err == nil || delay > 8*time.Second || errors.Is(err, errAuthStoreClosed) || errors.Is(err, context.Canceled) {
			return err
		}
		var pg interface{ SQLState() string }
		if errors.As(err, &pg) {
			switch pg.SQLState() {
			case "28P01", "28000", "42501", "3D000":
				return err
			}
		}
		warn(delay)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
	}
}

// The reconnect loop already owns its own retry budget. QR-only runs must
// not outlive pairing deadlines or restart after an expired code.
func (s *authStore) forSession(run *sessionRun, warn func(time.Duration)) (*sqlstore.Container, *store.Device, error) {
	instance := run.data.Instance
	var container *sqlstore.Container
	var device *store.Device
	load := func(ctx context.Context) error {
		var err error
		container, err = s.get(ctx)
		if err != nil || instance.Jid == "" {
			return err
		}
		jid, _ := utils.ParseJID(instance.Jid)
		readCtx, cancel := context.WithTimeout(ctx, authStoreInitTimeout)
		defer cancel()
		device, err = container.GetDevice(readCtx, jid)
		return err
	}
	var err error
	if run.data.automatic || instance.Jid == "" || !instance.Connected {
		err = load(run.ctx)
	} else {
		err = RetryAuthStartup(run.ctx, load, warn)
	}
	if err != nil {
		return nil, nil, err
	}
	return container, device, nil
}
