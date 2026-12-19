package kpnbox

import (
	"context"
	"errors"
	"slices"
	"testing"

	"kpnbox-desktop/internal/sysbus"
)

func TestLookupModel(t *testing.T) {
	want := []DeviceModel{
		{ProductClass: "F5359s", Name: "KPN Box 12", Vendor: "Sagemcom", Role: "gateway", DimLED: "WifiGreen"},
		{ProductClass: "BoxV14", Name: "KPN Box 14", Vendor: "Arcadyan", Role: "gateway", DimLED: ""},
		{ProductClass: "H369As", Name: "Experia Box V10", Vendor: "ZTE", Role: "gateway", DimLED: ""},
		{ProductClass: "VRV9517s", Name: "Experia Box V10A", Vendor: "Arcadyan", Role: "gateway", DimLED: ""},
		{ProductClass: "WE410443B-99s", Name: "SuperWifi 1", Vendor: "Arcadyan", Role: "extender", DimLED: "DimPin"},
		{ProductClass: "WE620242s", Name: "SuperWifi 2", Vendor: "Arcadyan", Role: "extender", DimLED: ""},
		{ProductClass: "WE420223-99s", Name: "Experia Wifi", Vendor: "Arcadyan", Role: "extender", DimLED: ""},
	}
	for _, w := range want {
		got, ok := LookupModel(w.ProductClass)
		if !ok {
			t.Fatalf("LookupModel(%q) returned ok=false", w.ProductClass)
		}
		if got != w {
			t.Errorf("LookupModel(%q) = %+v, want %+v", w.ProductClass, got, w)
		}
	}

	// Case-insensitive and whitespace-trimmed lookup.
	for _, pc := range []string{"f5359s", " boxv14 ", "we410443b-99s", "h369as"} {
		if _, ok := LookupModel(pc); !ok {
			t.Errorf("LookupModel(%q) should succeed case-insensitively", pc)
		}
	}

	// Unverified models must keep DimLED empty.
	for _, pc := range []string{"BoxV14", "H369As", "VRV9517s", "WE620242s", "WE420223-99s"} {
		m, ok := LookupModel(pc)
		if !ok || m.DimLED != "" {
			t.Errorf("unverified model %q must have DimLED == \"\", got %+v", pc, m)
		}
	}

	if m, ok := LookupModel("UnknownBox99"); ok || m != (DeviceModel{}) {
		t.Errorf("LookupModel(unknown) = %+v, %v; want zero, false", m, ok)
	}
	if _, ok := LookupModel(""); ok {
		t.Error("LookupModel(\"\") must return false")
	}
}

func TestWANInterfaceFor(t *testing.T) {
	cases := []struct {
		linkType string
		want     string
	}{
		{"", WANInterface},
		{"   ", WANInterface},
		{"ethernet", WANInterface},
		{"Ethernet", WANInterface},
		{" ETHERNET ", WANInterface},
		{"dsl", WANInterfaceDSL},
		{"vdsl", WANInterfaceDSL},
		{"adsl", WANInterfaceDSL},
		{"G.fast", WANInterfaceDSL},
	}
	for _, tc := range cases {
		if got := WANInterfaceFor(tc.linkType); got != tc.want {
			t.Errorf("WANInterfaceFor(%q) = %q, want %q", tc.linkType, got, tc.want)
		}
	}
}

func TestExtractWifiTargets(t *testing.T) {
	// Dual-band with unsorted, duplicate, and non-main/non-guest VAPs.
	radios := []Radio{{Name: "rad5g0"}, {Name: "rad2g0"}, {Name: "rad2g0"}, {Name: ""}}
	mainVAPs := []VAP{
		{Name: "vap5g0priv"},
		{Name: "vap2g0ext"},
		{Name: "vap2g0priv"},
		{Name: "vap5g0priv"},
		{Name: "vap5g0backhaul"},
	}
	guestVAPs := []VAP{{Name: "vap5g0guest"}, {Name: "vap2g0guest"}, {Name: "vap2g0priv"}}

	got := ExtractWifiTargets(radios, mainVAPs, guestVAPs)
	if !slices.Equal(got.Radios, []string{"rad2g0", "rad5g0"}) {
		t.Errorf("Radios = %v", got.Radios)
	}
	if !slices.Equal(got.MainVAPs, []string{"vap2g0priv", "vap5g0priv"}) {
		t.Errorf("MainVAPs = %v", got.MainVAPs)
	}
	if !slices.Equal(got.GuestVAPs, []string{"vap2g0guest", "vap5g0guest"}) {
		t.Errorf("GuestVAPs = %v", got.GuestVAPs)
	}

	// Tri-band 6 GHz gateway (e.g., Box 14).
	triRadios := []Radio{{Name: "rad6g0"}, {Name: "rad5g0"}, {Name: "rad2g0"}}
	triMain := []VAP{{Name: "vap6g0priv"}, {Name: "vap5g0priv"}, {Name: "vap2g0priv"}}
	triGuest := []VAP{{Name: "vap6g0guest"}, {Name: "vap5g0guest"}, {Name: "vap2g0guest"}}
	tri := ExtractWifiTargets(triRadios, triMain, triGuest)
	if !slices.Equal(tri.Radios, []string{"rad2g0", "rad5g0", "rad6g0"}) {
		t.Errorf("tri Radios = %v", tri.Radios)
	}
	if !slices.Equal(tri.MainVAPs, []string{"vap2g0priv", "vap5g0priv", "vap6g0priv"}) {
		t.Errorf("tri MainVAPs = %v", tri.MainVAPs)
	}
	if !slices.Equal(tri.GuestVAPs, []string{"vap2g0guest", "vap5g0guest", "vap6g0guest"}) {
		t.Errorf("tri GuestVAPs = %v", tri.GuestVAPs)
	}

	// Empty inputs return nil slices.
	empty := ExtractWifiTargets(nil, nil, nil)
	if len(empty.Radios) != 0 || len(empty.MainVAPs) != 0 || len(empty.GuestVAPs) != 0 {
		t.Errorf("empty = %+v", empty)
	}
}

func TestSetMainWifiTargetsAndParity(t *testing.T) {
	ctx := context.Background()

	// 2-band parity with SetMainWifi (on=true and on=false).
	for _, on := range []bool{true, false} {
		recDefault := &recorder{}
		recTargets := &recorder{}
		dt := DefaultWifiTargets()
		if err := SetMainWifi(ctx, recDefault, on); err != nil {
			t.Fatal(err)
		}
		if err := SetMainWifiTargets(ctx, recTargets, on, dt.Radios, dt.MainVAPs); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(recDefault.calls, recTargets.calls) {
			t.Errorf("on=%v parity mismatch:\ndefault: %v\ntargets: %v", on, recDefault.calls, recTargets.calls)
		}
	}

	// Tri-band 6 GHz target chain.
	tri := &recorder{}
	err := SetMainWifiTargets(ctx, tri, true,
		[]string{"rad2g0", "rad5g0", "rad6g0"},
		[]string{"vap2g0priv", "vap5g0priv", "vap6g0priv"},
	)
	if err != nil {
		t.Fatal(err)
	}
	wantTri := []string{
		`NMC.Wifi:set {"Enable":true}`,
		`NeMo.Intf.rad2g0:set {"Enable":true}`,
		`NeMo.Intf.rad5g0:set {"Enable":true}`,
		`NeMo.Intf.rad6g0:set {"Enable":true}`,
		`NeMo.Intf.vap2g0priv:set {"PersistentEnable":true}`,
		`NeMo.Intf.vap5g0priv:set {"PersistentEnable":true}`,
		`NeMo.Intf.vap6g0priv:set {"PersistentEnable":true}`,
	}
	if !slices.Equal(tri.calls, wantTri) {
		t.Fatalf("tri calls:\n%v\nwant:\n%v", tri.calls, wantTri)
	}

	// Fail closed when radios are empty or on=true without mainVAPs.
	rFail := &recorder{}
	if err := SetMainWifiTargets(ctx, rFail, true, nil, []string{"vap2g0priv"}); err == nil || len(rFail.calls) != 0 {
		t.Errorf("expected fail-closed with no radios, got err=%v calls=%v", err, rFail.calls)
	}
	if err := SetMainWifiTargets(ctx, rFail, true, []string{"rad2g0"}, nil); err == nil || len(rFail.calls) != 0 {
		t.Errorf("expected fail-closed with no mainVAPs when on=true, got err=%v calls=%v", err, rFail.calls)
	}
	if err := SetMainWifiTargets(ctx, rFail, true, []string{"rad 2g0"}, []string{"vap2g0priv"}); err == nil || len(rFail.calls) != 0 {
		t.Errorf("expected fail-closed on invalid radio name, got err=%v calls=%v", err, rFail.calls)
	}

	// Turning off does not require mainVAPs.
	rOff := &recorder{}
	if err := SetMainWifiTargets(ctx, rOff, false, []string{"rad2g0"}, nil); err != nil {
		t.Errorf("turning off with empty mainVAPs failed: %v", err)
	}

	// Mid-chain error stops execution and reports step index.
	half := &recorder{fail: map[string]string{
		"NeMo.Intf.rad6g0:set": `{"status":null,"errors":[{"error":196630,"description":"Function execution failed","info":"set"}]}`,
	}}
	err = SetMainWifiTargets(ctx, half, true, []string{"rad2g0", "rad5g0", "rad6g0"}, []string{"vap2g0priv", "vap5g0priv", "vap6g0priv"})
	if err == nil || !errors.Is(err, sysbus.ErrExecFailed) || len(half.calls) != 4 {
		t.Errorf("mid-chain error = %v, calls = %v", err, half.calls)
	}
}

func TestSetGuestWifiTargets(t *testing.T) {
	ctx := context.Background()
	recDefault, recTargets := &recorder{}, &recorder{}
	if err := SetGuestWifi(ctx, recDefault, false); err != nil {
		t.Fatal(err)
	}
	if err := SetGuestWifiTargets(ctx, recTargets, false, DefaultWifiTargets().GuestVAPs); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(recDefault.calls, recTargets.calls) {
		t.Errorf("guest parity mismatch:\ndefault: %v\ntargets: %v", recDefault.calls, recTargets.calls)
	}

	tri := &recorder{}
	if err := SetGuestWifiTargets(ctx, tri, true, []string{"vap2g0guest", "vap5g0guest", "vap6g0guest"}); err != nil {
		t.Fatal(err)
	}
	want := `NeMo.Intf.lan:setWLANConfig {"mibs":{"penable":{"vap2g0guest":{"Enable":true,"PersistentEnable":true,"Status":true},"vap5g0guest":{"Enable":true,"PersistentEnable":true,"Status":true},"vap6g0guest":{"Enable":true,"PersistentEnable":true,"Status":true}}}}`
	if !slices.Equal(tri.calls, []string{want}) {
		t.Errorf("tri guest = %v, want %v", tri.calls, want)
	}

	rFail := &recorder{}
	if err := SetGuestWifiTargets(ctx, rFail, true, nil); err == nil || len(rFail.calls) != 0 {
		t.Errorf("expected fail-closed on empty guestVAPs, got err=%v calls=%v", err, rFail.calls)
	}
}

func TestSetLEDValidation(t *testing.T) {
	ctx := context.Background()
	r := &recorder{}

	for _, badKey := range []string{"", "Wifi.Green", "Wifi Green", "Wifi\tGreen"} {
		if err := SetLED(ctx, r, badKey, 100); err == nil {
			t.Errorf("SetLED(%q, 100) should fail", badKey)
		}
	}
	for _, badB := range []int{-1, 256} {
		if err := SetLED(ctx, r, "WifiGreen", badB); err == nil {
			t.Errorf("SetLED(WifiGreen, %d) should fail", badB)
		}
	}
	if len(r.calls) != 0 {
		t.Fatalf("invalid SetLED calls must not send RPCs, got %v", r.calls)
	}

	if err := SetLED(ctx, r, "WifiGreen", 128); err != nil {
		t.Fatal(err)
	}
	if err := SetExtenderLEDKey(ctx, r, "02:00:00:00:02:00", "DimPin", 64); err != nil {
		t.Fatal(err)
	}
	want := []string{
		`LEDs.LED.WifiGreen:set {"Brightness":128}`,
		`ext(02:00:00:00:02:00).LEDs.LED.DimPin:set {"Brightness":64}`,
	}
	if !slices.Equal(r.calls, want) {
		t.Errorf("calls = %v, want %v", r.calls, want)
	}
}
