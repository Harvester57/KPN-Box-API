package kpnbox

import (
	"context"
	"errors"
	"fmt"
	"time"

	"kpnbox-desktop/internal/sysbus"
)

// GetWANStatus calls NMC:getWANStatus.
func GetWANStatus(ctx context.Context, c Caller) (WANStatus, error) {
	return call[WANStatus](ctx, c, "NMC", "getWANStatus", nil)
}

// GetDeviceInfo calls DeviceInfo:get.
func GetDeviceInfo(ctx context.Context, c Caller) (DeviceInfo, error) {
	return call[DeviceInfo](ctx, c, "DeviceInfo", "get", nil)
}

// GetLEDs calls LEDs.LED:get.
func GetLEDs(ctx context.Context, c Caller) (map[string]LED, error) {
	return call[map[string]LED](ctx, c, "LEDs.LED", "get", nil)
}

// FindExtenders calls NMC.Devices:findSSW and returns extender MAC addresses.
func FindExtenders(ctx context.Context, c Caller) ([]string, error) {
	return call[[]string](ctx, c, "NMC.Devices", "findSSW", nil)
}

// GetExtenderDevice calls NMC.Devices:getDevice for one extender MAC.
func GetExtenderDevice(ctx context.Context, c Caller, mac string) (ExtenderDevice, error) {
	return call[ExtenderDevice](ctx, c, "NMC.Devices", "getDevice", map[string]string{"macaddress": mac})
}

// GetMemoryStatus calls DeviceInfo.MemoryStatus:get (authenticated only).
func GetMemoryStatus(ctx context.Context, c Caller) (MemoryStatus, error) {
	return call[MemoryStatus](ctx, c, "DeviceInfo.MemoryStatus", "get", nil)
}

// GetNetDevStats calls NeMo.Intf.<intf>:getNetDevStats (authenticated only).
func GetNetDevStats(ctx context.Context, c Caller, intf string) (NetDevStats, error) {
	return call[NetDevStats](ctx, c, "NeMo.Intf."+intf, "getNetDevStats", nil)
}

// Tier1 is everything the box tells an anonymous caller, fetched in one pass.
// Each part carries its own error so one failing object does not blank the
// whole dashboard.
type Tier1 struct {
	At           time.Time
	WAN          WANStatus
	WANErr       error
	Device       DeviceInfo
	DeviceErr    error
	Extenders    []ExtenderDevice
	ExtendersErr error
	LEDs         map[string]LED
	LEDsErr      error
}

// Reachable reports whether the box answered at all.
func (t Tier1) Reachable() bool {
	return !isTransportError(t.WANErr)
}

func isTransportError(err error) bool {
	return errors.Is(err, sysbus.ErrConnection) || errors.Is(err, sysbus.ErrTimeout)
}

// FetchTier1 runs the unauthenticated poll: WAN status, gateway identity,
// LEDs and paired extenders. When the box is unreachable it stops after the
// first call instead of waiting for every timeout.
func FetchTier1(ctx context.Context, c Caller) Tier1 {
	t := Tier1{At: time.Now()}
	t.WAN, t.WANErr = GetWANStatus(ctx, c)
	if isTransportError(t.WANErr) {
		t.DeviceErr, t.LEDsErr, t.ExtendersErr = t.WANErr, t.WANErr, t.WANErr
		return t
	}
	t.Device, t.DeviceErr = GetDeviceInfo(ctx, c)
	t.LEDs, t.LEDsErr = GetLEDs(ctx, c)

	macs, err := FindExtenders(ctx, c)
	if err != nil {
		t.ExtendersErr = err
		return t
	}
	for _, mac := range macs {
		d, err := GetExtenderDevice(ctx, c, mac)
		if err != nil {
			t.ExtendersErr = errors.Join(t.ExtendersErr, fmt.Errorf("extender %s: %w", mac, err))
			continue
		}
		t.Extenders = append(t.Extenders, d)
	}
	return t
}
