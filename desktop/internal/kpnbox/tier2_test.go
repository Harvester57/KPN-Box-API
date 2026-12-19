package kpnbox

import (
	"context"
	"errors"
	"testing"

	"kpnbox-desktop/internal/sysbus"
)

func byName(devs []Device) map[string]Device {
	m := map[string]Device{}
	for _, d := range devs {
		m[d.Name] = d
	}
	return m
}

func TestDevicesClassification(t *testing.T) {
	fc := newFixtureCaller(t, "")
	devs, skipped, err := GetDevices(context.Background(), fc)
	if err != nil || skipped != 0 {
		t.Fatalf("GetDevices: %v (skipped %d)", err, skipped)
	}
	if len(devs) != 7 {
		t.Fatalf("fixture holds 7 entries, decoded %d", len(devs))
	}
	m := byName(devs)

	clients := 0
	for _, d := range devs {
		if d.IsClient() {
			clients++
		}
	}
	if clients != 5 {
		t.Errorf("IsClient kept %d entries, want 5 (extender and UPnP root dropped)", clients)
	}
	if m["SW1-000200"].IsClient() {
		t.Error("the SuperWifi extender is not a client")
	}
	if m["50NANO886PB"].IsClient() {
		t.Error("UPnP root entries are not clients")
	}

	ps5 := m["PS5-000302"]
	if !ps5.Wireless() || ps5.Layer2Interface != "ETH1" {
		t.Errorf("extender Wi-Fi client must be wireless despite L2 %q", ps5.Layer2Interface)
	}
	if !ps5.Active || ps5.SignalStrength != -56 || ps5.OperatingFrequencyBand != "2.4GHz" || ps5.LastDataDownlinkRate != 130000 {
		t.Errorf("PS5 = %+v", ps5)
	}
	if m["Asus 133B"].Wireless() || !m["Asus 133B"].HasTag("eth") {
		t.Error("Asus 133B is wired")
	}
	if len(m["Asus 133B"].GlobalIPv6()) == 0 {
		t.Error("expected a global IPv6 address for Asus 133B")
	}
	if !m["VIP5202_000303"].HasTag("stb") {
		t.Error("set-top box tag lost")
	}
	if iphone := m["iPhone"]; iphone.Active || iphone.SignalStrength == 0 {
		t.Errorf("fixture should hold an inactive device with a stale signal: %+v", iphone)
	}
}

func TestAddrListTolerance(t *testing.T) {
	var a addrList
	for _, in := range []string{`""`, `null`, `"10.0.0.1"`, `{"x":1}`, `[{"Address":1}]`} {
		if err := a.UnmarshalJSON([]byte(in)); err != nil || a != nil {
			t.Errorf("UnmarshalJSON(%s) = %v, %v; want nil, nil", in, a, err)
		}
	}
	if err := a.UnmarshalJSON([]byte(`[{"Address":"fe80::1","Scope":"link"}]`)); err != nil || len(a) != 1 {
		t.Fatalf("array: %v %v", a, err)
	}
}

func TestLeasesFlattenRules(t *testing.T) {
	fc := newFixtureCaller(t, "")
	home, err := GetLeases(context.Background(), fc, "default")
	if err != nil || len(home) != 10 {
		t.Fatalf("home leases = %d, %v", len(home), err)
	}
	guest, err := GetLeases(context.Background(), fc, "guest")
	if err != nil || len(guest) != 0 {
		t.Fatalf("guest leases = %d, %v", len(guest), err)
	}
	var ext Lease
	for _, l := range home {
		if NormalizeMAC(l.MACAddress) == "02:00:00:00:02:00" {
			ext = l
		}
	}
	if ext.IPAddress != "192.168.2.23" || !ext.Active || ext.LeaseTime != 14400 {
		t.Fatalf("extender lease = %+v", ext)
	}
	static, err := GetStaticLeases(context.Background(), fc, "default")
	if err != nil || len(static) != 1 || static[0].IPAddress != "192.168.2.1" {
		t.Fatalf("static = %+v, %v", static, err)
	}
}

func TestFetchInventoryAndLive(t *testing.T) {
	fc := newFixtureCaller(t, "")
	inv, err := FetchInventory(context.Background(), fc)
	if err != nil {
		t.Fatal(err)
	}
	if inv.DeviceErr != nil || inv.Device.UpTime == 0 || inv.LeasesErr != nil || inv.StaticErr != nil {
		t.Fatalf("inventory = %+v", inv)
	}
	if fc.calls[0] != "Devices:get" {
		t.Fatalf("Devices:get must run first as the session check, calls = %v", fc.calls)
	}

	live, err := FetchLive(context.Background(), fc)
	if err != nil || live.WAN.RxBytes == 0 || live.MemoryErr != nil || live.Memory.Total == 0 {
		t.Fatalf("live = %+v, %v", live, err)
	}
}

func TestBatchesSurfaceDeadSessionOnly(t *testing.T) {
	fc := newFixtureCaller(t, "anonymous") // anonymous fixtures: auth-only calls answer error 13
	fc.fx["Devices:get#anonymous"] = []byte(`{"status":null,"errors":[{"error":13,"description":"Permission denied","info":"Devices"}]}`)
	fc.fx["NeMo.Intf.ppp_vdata:getNetDevStats#anonymous"] = fc.fx["Devices:get#anonymous"]
	if _, err := FetchInventory(context.Background(), fc); !errors.Is(err, sysbus.ErrPermission) {
		t.Fatalf("inventory err = %v, want ErrPermission", err)
	}
	if _, err := FetchLive(context.Background(), fc); !errors.Is(err, sysbus.ErrPermission) {
		t.Fatalf("live err = %v, want ErrPermission", err)
	}

	// An optional call failing must not be reported as a dead session.
	fc2 := newFixtureCaller(t, "")
	fc2.fx["DeviceInfo.MemoryStatus:get"] = fc.fx["Devices:get#anonymous"]
	live, err := FetchLive(context.Background(), fc2)
	if err != nil || !errors.Is(live.MemoryErr, sysbus.ErrPermission) {
		t.Fatalf("live = %+v, err %v", live, err)
	}
}

func TestFetchLiveForDSLAndDefault(t *testing.T) {
	fc := newFixtureCaller(t, "")
	fc.fx["NeMo.Intf.ppp_vvdata:getNetDevStats"] = fc.fx["NeMo.Intf.ppp_vdata:getNetDevStats"]

	liveDSL, err := FetchLiveFor(context.Background(), fc, WANInterfaceDSL)
	if err != nil || liveDSL.WAN.RxBytes == 0 || liveDSL.MemoryErr != nil || liveDSL.Memory.Total == 0 {
		t.Fatalf("FetchLiveFor(ppp_vvdata) = %+v, err %v", liveDSL, err)
	}
	if fc.calls[0] != "NeMo.Intf.ppp_vvdata:getNetDevStats" {
		t.Fatalf("first call = %q, want NeMo.Intf.ppp_vvdata:getNetDevStats", fc.calls[0])
	}

	// Empty wanIntf defaults to ppp_vdata.
	fc.calls = nil
	liveDefault, err := FetchLiveFor(context.Background(), fc, "")
	if err != nil || liveDefault.WAN.RxBytes == 0 {
		t.Fatalf("FetchLiveFor(\"\") = %+v, err %v", liveDefault, err)
	}
	if fc.calls[0] != "NeMo.Intf.ppp_vdata:getNetDevStats" {
		t.Fatalf("default first call = %q, want NeMo.Intf.ppp_vdata:getNetDevStats", fc.calls[0])
	}

	// Permission error on ppp_vvdata propagates as ErrPermission.
	fcErr := newFixtureCaller(t, "anonymous")
	fcErr.fx["NeMo.Intf.ppp_vvdata:getNetDevStats#anonymous"] = []byte(`{"status":null,"errors":[{"error":13,"description":"Permission denied","info":"NeMo"}]}`)
	if _, err := FetchLiveFor(context.Background(), fcErr, WANInterfaceDSL); !errors.Is(err, sysbus.ErrPermission) {
		t.Fatalf("err = %v, want ErrPermission", err)
	}
}
