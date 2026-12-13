package main

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"kpnbox-desktop/internal/kpnbox"
	"kpnbox-desktop/internal/sysbus"
)

// retrying behaves like SessionManager.WithSession: one new login and a
// second run when fn fails with ErrPermission.
func retrying(logins *int) sessionRunner {
	return func(ctx context.Context, fn func(ctx context.Context, s *sysbus.Session) error) error {
		*logins++
		err := fn(ctx, nil)
		if errors.Is(err, sysbus.ErrPermission) {
			*logins++
			err = fn(ctx, nil)
		}
		return err
	}
}

var errExpired = fmt.Errorf("context expired: %w", sysbus.ErrPermission)

func TestWriteOnceRelogsBeforeTheWrite(t *testing.T) {
	logins, reads, writes := 0, 0, 0
	wrote, err := writeOnce(context.Background(), retrying(&logins),
		func(context.Context, *sysbus.Session) error {
			reads++
			if reads == 1 {
				return errExpired // stale session: caught by the read
			}
			return nil
		},
		func(context.Context, *sysbus.Session) error { writes++; return nil })
	if err != nil || !wrote || logins != 2 || reads != 2 || writes != 1 {
		t.Fatalf("err %v wrote %v logins %d reads %d writes %d", err, wrote, logins, reads, writes)
	}
}

func TestWriteOnceNeverRepeatsADeniedWrite(t *testing.T) {
	logins, writes := 0, 0
	denied := fmt.Errorf("Firewall:set: %w", kpnbox.ErrDenied)
	wrote, err := writeOnce(context.Background(), retrying(&logins),
		func(context.Context, *sysbus.Session) error { return nil },
		func(context.Context, *sysbus.Session) error { writes++; return denied })
	if !errors.Is(err, kpnbox.ErrDenied) || !wrote || logins != 1 || writes != 1 {
		t.Fatalf("err %v wrote %v logins %d writes %d", err, wrote, logins, writes)
	}
	if got := writeError(err, wrote); got != "The box refused this change." {
		t.Fatalf("message %q", got)
	}
}

func TestWriteOnceSkipsTheWriteWhenTheReadFails(t *testing.T) {
	logins, writes := 0, 0
	wrote, err := writeOnce(context.Background(), retrying(&logins),
		func(context.Context, *sysbus.Session) error { return errExpired },
		func(context.Context, *sysbus.Session) error { writes++; return nil })
	if err == nil || wrote || writes != 0 {
		t.Fatalf("err %v wrote %v writes %d", err, wrote, writes)
	}
}
