package kpnbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"slices"
	"testing"

	"kpnbox-desktop/internal/sysbus"
)

// fixtureCaller answers from testdata/fixtures.json, which holds real box
// envelopes taken from dumps/ (keys are "Service:method", with an optional
// "#variant" suffix selected by the caller's variant).
type fixtureCaller struct {
	t        *testing.T
	fx       map[string]json.RawMessage
	variant  string
	failWith error
	calls    []string
}

func newFixtureCaller(t *testing.T, variant string) *fixtureCaller {
	t.Helper()
	raw, err := os.ReadFile("testdata/fixtures.json")
	if err != nil {
		t.Fatal(err)
	}
	fc := &fixtureCaller{t: t, variant: variant}
	if err := json.Unmarshal(raw, &fc.fx); err != nil {
		t.Fatal(err)
	}
	return fc
}

func (f *fixtureCaller) Call(_ context.Context, service, method string, _ any) (sysbus.Result, error) {
	key := service + ":" + method
	f.calls = append(f.calls, key)
	if f.failWith != nil {
		return sysbus.Result{}, f.failWith
	}
	body, ok := f.fx[key+"#"+f.variant]
	if !ok {
		body, ok = f.fx[key]
	}
	if !ok {
		return sysbus.Result{}, &sysbus.RPCError{Service: service, Method: method, Code: sysbus.CodeNotFound}
	}
	return sysbus.ParseEnvelope(service, method, body)
}

func TestFetchTier1FromAnonymousFixtures(t *testing.T) {
	fc := newFixtureCaller(t, "anonymous")
	t1 := FetchTier1(context.Background(), fc)

	for name, err := range map[string]error{"wan": t1.WANErr, "device": t1.DeviceErr, "leds": t1.LEDsErr, "extenders": t1.ExtendersErr} {
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if !t1.Reachable() || !t1.WAN.Connected() {
		t.Fatalf("want reachable and connected, got %+v", t1.WAN)
	}
	if t1.WAN.IPAddress != "203.0.113.250" || t1.WAN.IPv6DelegatedPrefix != "2001:db8:1234::/48" {
		t.Errorf("WAN = %+v", t1.WAN)
	}
	v4, v6 := t1.WAN.DNS()
	if len(v4) != 2 || len(v6) != 2 {
		t.Errorf("DNS split = %v / %v", v4, v6)
	}
	if t1.Device.SoftwareVersion != "V12.C.26.04.02" || t1.Device.ProductClass != "F5359s" {
		t.Errorf("Device = %+v", t1.Device)
	}
	if t1.Device.UpTime != 0 {
		t.Errorf("anonymous DeviceInfo must not carry UpTime, got %d", t1.Device.UpTime)
	}
	if len(t1.LEDs) != 7 || t1.LEDs["InternetGreen"].CurrentColor != "PlainGreen" {
		t.Errorf("LEDs = %+v", t1.LEDs)
	}
	if len(t1.Extenders) != 1 {
		t.Fatalf("extenders = %+v", t1.Extenders)
	}
	ext := t1.Extenders[0]
	if !ext.Online() || ext.SSW.UplinkType != "Ethernet" || ext.Layer2Interface != "ETH1" || ext.SSW.SoftwareVersion == "" {
		t.Errorf("extender = %+v", ext)
	}
	want := []string{"NMC:getWANStatus", "DeviceInfo:get", "LEDs.LED:get", "NMC.Devices:findSSW", "NMC.Devices:getDevice"}
	if !slices.Equal(fc.calls, want) {
		t.Errorf("calls = %v", fc.calls)
	}
}

func TestFetchTier1StopsWhenUnreachable(t *testing.T) {
	fc := newFixtureCaller(t, "anonymous")
	fc.failWith = fmt.Errorf("%w: dial tcp: refused", sysbus.ErrConnection)
	t1 := FetchTier1(context.Background(), fc)
	if t1.Reachable() {
		t.Fatal("want unreachable")
	}
	if len(fc.calls) != 1 {
		t.Fatalf("kept calling an unreachable box: %v", fc.calls)
	}
	if !errors.Is(t1.LEDsErr, sysbus.ErrConnection) {
		t.Fatalf("LEDsErr = %v", t1.LEDsErr)
	}
}

func TestAuthenticatedModels(t *testing.T) {
	fc := newFixtureCaller(t, "")
	ctx := context.Background()

	di, err := GetDeviceInfo(ctx, fc)
	if err != nil || di.UpTime == 0 || di.ModelName == "" {
		t.Fatalf("DeviceInfo = %+v, %v", di, err)
	}
	mem, err := GetMemoryStatus(ctx, fc)
	if err != nil {
		t.Fatal(err)
	}
	// (1028856 - 582392 - 30348 - 102176) / 1028856 = 313940 / 1028856
	if got := mem.UsedPercent(); math.Abs(got-30.513) > 0.001 {
		t.Errorf("UsedPercent = %.2f", got)
	}
	st, err := GetNetDevStats(ctx, fc, "ppp_vdata")
	if err != nil || st.RxBytes != 2155850788368 || st.TxBytes != 1504237087568 {
		t.Fatalf("NetDevStats = %+v, %v", st, err)
	}
}

func TestPermissionDeniedSurfacesAsSentinel(t *testing.T) {
	fc := newFixtureCaller(t, "anonymous")
	_, err := call[map[string]any](context.Background(), fc, "NMC.Wifi", "get", nil)
	if !errors.Is(err, sysbus.ErrPermission) {
		t.Fatalf("err = %v, want ErrPermission", err)
	}
}
