package kpnbox

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// WANInterface is the NeMo interface carrying the Ethernet PPPoE WAN session.
const WANInterface = "ppp_vdata"

// WANInterfaceDSL is the NeMo interface carrying the DSL/VDSL PPP WAN session.
const WANInterfaceDSL = "ppp_vvdata"

// Live is the fast authenticated poll: WAN byte counters and memory.
type Live struct {
	At        time.Time
	WAN       NetDevStats
	Memory    MemoryStatus
	MemoryErr error
}

// FetchLive runs the fast batch on the default Ethernet WAN interface.
func FetchLive(ctx context.Context, c Caller) (Live, error) {
	return FetchLiveFor(ctx, c, WANInterface)
}

// FetchLiveFor runs the fast batch against wanIntf (defaulting empty to WANInterface).
// The WAN counter call is authenticated-only, so it doubles as the session check:
// its error, including ErrPermission for a dead context, is returned. Memory is
// optional and reported separately.
func FetchLiveFor(ctx context.Context, c Caller, wanIntf string) (Live, error) {
	if strings.TrimSpace(wanIntf) == "" {
		wanIntf = WANInterface
	}
	stats, err := GetNetDevStats(ctx, c, wanIntf)
	if err != nil {
		return Live{}, err
	}
	l := Live{At: time.Now(), WAN: stats}
	l.Memory, l.MemoryErr = GetMemoryStatus(ctx, c)
	return l, nil
}

// Inventory is the slow authenticated poll: uptime, clients and DHCP.
type Inventory struct {
	At             time.Time
	Device         DeviceInfo
	DeviceErr      error
	Devices        []Device
	SkippedDevices int
	HomeLeases     []Lease
	GuestLeases    []Lease
	LeasesErr      error
	Static         []StaticLease
	StaticErr      error
}

// FetchInventory runs the slow batch. Devices:get is authenticated-only and
// serves as the session check; DeviceInfo:get is not (an expired context
// silently gets the anonymous subset), so it must not be relied on for that.
func FetchInventory(ctx context.Context, c Caller) (Inventory, error) {
	devices, skipped, err := GetDevices(ctx, c)
	if err != nil {
		return Inventory{}, err
	}
	inv := Inventory{At: time.Now(), Devices: devices, SkippedDevices: skipped}

	inv.Device, inv.DeviceErr = GetDeviceInfo(ctx, c)
	if inv.DeviceErr == nil && inv.Device.UpTime == 0 {
		inv.DeviceErr = fmt.Errorf("DeviceInfo:get returned no uptime")
	}

	home, herr := GetLeases(ctx, c, "default")
	guest, gerr := GetLeases(ctx, c, "guest")
	inv.HomeLeases, inv.GuestLeases = home, guest
	switch {
	case herr != nil:
		inv.LeasesErr = herr
	case gerr != nil:
		inv.LeasesErr = gerr
	}
	inv.Static, inv.StaticErr = GetStaticLeases(ctx, c, "default")
	return inv, nil
}
