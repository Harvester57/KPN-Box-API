package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"kpnbox-desktop/internal/kpnbox"
	"kpnbox-desktop/internal/sysbus"
)

type m3Fixtures map[string]json.RawMessage

func loadM3(t *testing.T) m3Fixtures {
	t.Helper()
	raw, err := os.ReadFile("internal/kpnbox/testdata/m3.json")
	if err != nil {
		t.Fatal(err)
	}
	var f m3Fixtures
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f m3Fixtures) answer(prefix, service, method string, params any) (sysbus.Result, error) {
	if params == nil {
		params = map[string]any{}
	}
	p, _ := json.Marshal(params)
	body, ok := f[fmt.Sprintf("%s%s:%s(%s)", prefix, service, method, p)]
	if !ok {
		return sysbus.Result{}, &sysbus.RPCError{Service: service, Method: method, Code: sysbus.CodeNotFound}
	}
	return sysbus.ParseEnvelope(service, method, body)
}

func (f m3Fixtures) Call(_ context.Context, service, method string, params any) (sysbus.Result, error) {
	return f.answer("", service, method, params)
}

func (f m3Fixtures) CallExtender(_ context.Context, _ string, service, method string, params any) (sysbus.Result, error) {
	return f.answer("ext:", service, method, params)
}

func TestWifiView(t *testing.T) {
	d, err := kpnbox.FetchWifi(context.Background(), loadM3(t), []string{"02:00:00:00:02:00"})
	if err != nil {
		t.Fatal(err)
	}
	ext := []ExtenderView{{MAC: "02:00:00:00:02:00", Name: "SW1-000200", Model: "SuperWifi 1", IP: "192.168.2.23", productClass: "WE410443B-99s"}}
	v := newWifiView(d, "F5359s", ext, "")

	if len(v.Warnings) != 0 {
		t.Fatalf("warnings %v", v.Warnings)
	}
	m := v.Main
	if !m.On || !m.Enabled || m.SSID == "" || m.Security != "WPA2-WPA3-Personal" || m.Clients != 4 || len(m.Bands) != 2 {
		t.Errorf("main = %+v", m)
	}
	if m.Bands[0].Band != "2.4 GHz" || m.Bands[1].Band != "5 GHz" {
		t.Errorf("main bands = %+v", m.Bands)
	}
	g := v.Guest
	if g.On || g.Enabled || len(g.Bands) != 2 || g.Address != "192.168.3.254" || g.DHCPRange != "192.168.3.1 - 192.168.3.32" {
		t.Errorf("guest = %+v", g)
	}
	if len(v.Extra) != 2 || v.Extra[0].Up {
		t.Errorf("extra = %+v", v.Extra)
	}
	if len(v.Radios) != 2 {
		t.Fatalf("radios = %+v", v.Radios)
	}
	r5 := v.Radios[1]
	if r5.Band != "5 GHz" || r5.Width != "160 MHz" || r5.WidthSetting != "Auto" || r5.Standards != "802.11a/n/ac/ax" ||
		r5.WifiGen != "Wi-Fi 6" || r5.ChannelsInUse != "100-128" || !r5.Up {
		t.Errorf("5 GHz radio = %+v", r5)
	}
	if v.GatewayLED != 255 {
		t.Errorf("gateway LED = %d", v.GatewayLED)
	}
	if len(v.Extenders) != 1 {
		t.Fatalf("extenders = %d", len(v.Extenders))
	}
	x := v.Extenders[0]
	if x.Name != "SW1-000200" || x.Firmware != "SW1.C.25.14.02" || x.Uptime == 0 || x.LED != 255 || x.LEDColor != "PlainGreen" ||
		x.MemoryTotal != 123256 || x.Clients != 2 || len(x.Networks) != 2 || len(x.Radios) != 2 || len(x.Errors) != 0 {
		t.Errorf("extender = %+v", x)
	}
	if x.Radios[0].WifiGen != "Wi-Fi 4" {
		t.Errorf("extender 2.4 GHz is g,n: %+v", x.Radios[0])
	}
}

func TestSecurityView(t *testing.T) {
	d, err := kpnbox.FetchSecurity(context.Background(), loadM3(t))
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{"192.168.2.1": "Asus 133B", "192.168.2.22": "PS5-000302"}
	v := newSecurityView(d, names, "")
	if v.Level != "Medium" || v.IPv6Level != "Medium" || !v.UPnP || !v.PingKnown || !v.PingIPv4 || !v.PingIPv6 {
		t.Errorf("summary = %+v", v)
	}
	if len(v.Forwards) != 5 || v.Forwards[0].Name != "HTTP" || v.Forwards[0].DeviceName != "Asus 133B" || !v.Forwards[0].Enabled {
		t.Errorf("forwards = %+v", v.Forwards)
	}
	if len(v.UPnPRules) != 1 || v.UPnPRules[0].DeviceName != "PS5-000302" || v.UPnPRules[0].Protocol != "UDP" {
		t.Errorf("upnp = %+v", v.UPnPRules)
	}
	if !v.DMZEnabled || len(v.DMZ) != 1 || v.DMZ[0].DeviceName != "Asus 133B" {
		t.Errorf("dmz = %+v", v.DMZ)
	}
	if len(v.Pinholes) != 1 {
		t.Errorf("pinholes = %+v", v.Pinholes)
	}
}

func TestWifiViewLEDCapabilityGating(t *testing.T) {
	d, err := kpnbox.FetchWifi(context.Background(), loadM3(t), []string{"02:00:00:00:02:00"})
	if err != nil {
		t.Fatal(err)
	}
	ext := []ExtenderView{{MAC: "02:00:00:00:02:00", Name: "SW1-000200", Model: "SuperWifi 1", productClass: "WE410443B-99s"}}

	// Box 12 exposes GatewayLED when WifiGreen is present.
	v12 := newWifiView(d, "F5359s", ext, "")
	if v12.GatewayLED != 255 {
		t.Errorf("Box 12 GatewayLED = %d, want 255", v12.GatewayLED)
	}

	// Box 14 and unknown models keep GatewayLED == -1 even if WifiGreen is present.
	for _, pc := range []string{"BoxV14", "H369As", ""} {
		v := newWifiView(d, pc, ext, "")
		if v.GatewayLED != -1 {
			t.Errorf("ProductClass %q GatewayLED = %d, want -1", pc, v.GatewayLED)
		}
	}

	// Extender with verified ProductClass (WE410443B-99s) via x.Info.ProductClass and via t1.productClass fallback.
	x := d.Extenders[0]
	ev1 := extenderDetailView(x, ext[0], d.At)
	if ev1.LED != 255 {
		t.Errorf("WE410443B-99s LED = %d, want 255", ev1.LED)
	}
	xFallback := x
	xFallback.Info.ProductClass = ""
	evFallback := extenderDetailView(xFallback, ext[0], d.At)
	if evFallback.LED != 255 {
		t.Errorf("fallback WE410443B-99s LED = %d, want 255", evFallback.LED)
	}

	// Unverified extender (SuperWifi 2) keeps LED == -1 even when DimPin key is present.
	xSW2 := x
	xSW2.Info.ProductClass = "WE620242s"
	evSW2 := extenderDetailView(xSW2, ExtenderView{MAC: x.MAC, productClass: "WE620242s"}, d.At)
	if evSW2.LED != -1 {
		t.Errorf("WE620242s LED = %d, want -1", evSW2.LED)
	}
}
