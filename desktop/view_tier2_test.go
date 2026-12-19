package main

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"kpnbox-desktop/internal/kpnbox"
	"kpnbox-desktop/internal/poller"
	"kpnbox-desktop/internal/sysbus"
)

type fixtureCaller map[string]json.RawMessage

func loadFixtures(t *testing.T) fixtureCaller {
	t.Helper()
	raw, err := os.ReadFile("internal/kpnbox/testdata/fixtures.json")
	if err != nil {
		t.Fatal(err)
	}
	var fc fixtureCaller
	if err := json.Unmarshal(raw, &fc); err != nil {
		t.Fatal(err)
	}
	return fc
}

func (f fixtureCaller) Call(_ context.Context, service, method string, _ any) (sysbus.Result, error) {
	body, ok := f[service+":"+method]
	if !ok {
		return sysbus.Result{}, &sysbus.RPCError{Service: service, Method: method, Code: sysbus.CodeNotFound}
	}
	return sysbus.ParseEnvelope(service, method, body)
}

func TestInventoryView(t *testing.T) {
	inv, err := kpnbox.FetchInventory(context.Background(), loadFixtures(t))
	if err != nil {
		t.Fatal(err)
	}
	v := newInventoryView(inv, map[string]string{"ETH1": "SuperWifi 1"}, "")

	if v.Uptime == 0 || len(v.Warnings) != 0 {
		t.Fatalf("uptime %d warnings %v", v.Uptime, v.Warnings)
	}
	want := DeviceSummary{Total: 5, Active: 4, Wireless: 2, Wired: 2, ViaExtender: 1}
	if v.Summary != want {
		t.Fatalf("summary = %+v, want %+v", v.Summary, want)
	}
	dev := map[string]DeviceView{}
	for _, d := range v.Devices {
		dev[d.Name] = d
	}
	if _, ok := dev["SW1-000200"]; ok {
		t.Error("extender listed as a client")
	}
	if ps5 := dev["PS5-000302"]; ps5.Medium != "wifi" || ps5.Via != "extender" || ps5.ViaName != "SuperWifi 1" ||
		ps5.Band != "2.4 GHz" || ps5.Signal != -56 || ps5.DownKbps != 130000 || ps5.Port != "" {
		t.Errorf("PS5 = %+v", ps5)
	}
	if gw := dev["Device-427"]; gw.Medium != "wifi" || gw.Via != "gateway" || gw.Signal != -92 {
		t.Errorf("Device-427 = %+v", gw)
	}
	if asus := dev["Asus 133B"]; asus.Medium != "ethernet" || asus.Port != "LAN 1" || !asus.Reserved || asus.MAC != "02:00:00:00:03:01" {
		t.Errorf("Asus = %+v", asus)
	}
	if ip := dev["iPhone"]; ip.Active || ip.Signal != 0 || ip.Band != "" || ip.DownKbps != 0 {
		t.Errorf("inactive device must not show stale radio values: %+v", ip)
	}
	if !v.Devices[0].Active || v.Devices[len(v.Devices)-1].Active {
		t.Error("active devices must sort first")
	}

	if len(v.Leases) != 10 || v.Leases[0].IP != "192.168.2.1" {
		t.Fatalf("leases = %d, first %+v", len(v.Leases), v.Leases[0])
	}
	for i := 1; i < len(v.Leases); i++ {
		if compareIP(v.Leases[i-1].IP, v.Leases[i].IP) > 0 {
			t.Fatalf("leases not sorted by IP at %d", i)
		}
	}
	var extLease LeaseView
	for _, l := range v.Leases {
		if l.MAC == "02:00:00:00:02:00" {
			extLease = l
		}
	}
	if extLease.Name != "SW1-000200" || extLease.Pool != "Home" {
		t.Errorf("extender lease = %+v", extLease)
	}
	if len(v.Static) != 1 || v.Static[0].Name != "Asus 133B" {
		t.Errorf("static = %+v", v.Static)
	}
}

func TestLiveView(t *testing.T) {
	r := poller.NewRateTracker(10*time.Minute, 15*time.Second)
	t0 := time.Unix(1_800_000_000, 0)
	r.Add(t0, 0, 0)
	r.Add(t0.Add(5*time.Second), 1250, 625)
	r.MarkGap(t0.Add(6 * time.Second))
	r.Add(t0.Add(60*time.Second), 5000, 5000)
	r.Add(t0.Add(65*time.Second), 5000+12500, 5000)
	pts, cur, has, rx, tx := r.Snapshot()

	l := kpnbox.Live{At: t0.Add(65 * time.Second), Memory: kpnbox.MemoryStatus{Total: 1000, Free: 500, Buffered: 100, Cached: 100}}
	v := newLiveView(l, "", pts, cur, has, rx, tx)
	if !v.HasRate || v.RxBps != 20000 || v.TxBps != 0 {
		t.Fatalf("rate = %+v", v)
	}
	if len(v.Series.T) != 3 || v.Series.Rx[1] != nil || *v.Series.Rx[0] != 2000 {
		t.Fatalf("series = %+v", v.Series)
	}
	if !v.Memory.Available || v.Memory.UsedKB != 300 || v.Memory.CacheKB != 200 || v.Memory.UsedPercent != 30 {
		t.Fatalf("memory = %+v", v.Memory)
	}

	e := newLiveView(kpnbox.Live{}, "boom", pts, cur, has, rx, tx)
	if e.HasRate || e.Error != "boom" || e.Memory.Available {
		t.Fatalf("error view = %+v", e)
	}
}

func TestBackoff(t *testing.T) {
	var b time.Duration
	var seen []time.Duration
	for range 8 {
		b = nextBackoff(b)
		seen = append(seen, b)
	}
	if seen[0] != 15*time.Second || seen[len(seen)-1] != maxBackoff {
		t.Fatalf("backoff = %v", seen)
	}
}

func TestLanPortLabel(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"ETH0", "LAN 1"},
		{"ETH1", "LAN 2"},
		{"ETH2", "LAN 3"},
		{"ETH3", "LAN 4"},
		{"ETH4", "LAN 5"},
		{"ETH5", "LAN 6"},
		{"", ""},
		{"ETH", ""},
		{"ETH-1", ""},
		{"ETH+1", ""},
		{"eth0", ""},
		{"LAN1", ""},
		{"ETH0a", ""},
	}
	for _, tc := range cases {
		if got := lanPortLabel(tc.in); got != tc.want {
			t.Errorf("lanPortLabel(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
