// Package kpnbox provides typed access to the KPN Box 12 sysbus objects the
// desktop app uses. Functions take a Caller, so the same code runs
// unauthenticated (a *sysbus.Client, Tier 1) or inside an authenticated batch
// (a *sysbus.Session, Tier 2). Models keep the box's own field names; the
// presentation layer reshapes them for the UI.
package kpnbox

import (
	"context"
	"fmt"

	"kpnbox-desktop/internal/sysbus"
)

// Caller is satisfied by *sysbus.Client and *sysbus.Session.
type Caller interface {
	Call(ctx context.Context, service, method string, params any) (sysbus.Result, error)
}

func call[T any](ctx context.Context, c Caller, service, method string, params any) (T, error) {
	var out T
	res, err := c.Call(ctx, service, method, params)
	if err != nil {
		return out, err
	}
	if err := res.Decode(&out); err != nil {
		return out, fmt.Errorf("%s:%s: %w", service, method, err)
	}
	return out, nil
}
