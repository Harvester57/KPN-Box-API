package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"kpnbox-desktop/internal/kpnbox"
	"kpnbox-desktop/internal/sysbus"
)

func TestLEDViewsMergeColorPairsInPanelOrder(t *testing.T) {
	leds := map[string]kpnbox.LED{
		"PowerGreen":    {CurrentColor: "PlainGreen", Brightness: 255},
		"PowerRed":      {CurrentColor: "Off", Brightness: 255},
		"WifiGreen":     {CurrentColor: "Off", Brightness: 255},
		"WifiRed":       {CurrentColor: "BlinkRed", Brightness: 128},
		"InternetGreen": {CurrentColor: "PlainGreen", Brightness: 255},
		"PhoneGreen":    {CurrentColor: "Off"},
		"TvGreen":       {CurrentColor: "PlainGreen", Brightness: 255},
	}
	got := ledViews(leds)
	var names []string
	for _, l := range got {
		names = append(names, l.Name)
	}
	if strings.Join(names, ",") != "Power,Internet,Wi-Fi,TV,Phone" {
		t.Fatalf("order = %v", names)
	}
	wifi := got[2]
	if wifi.Color != "red" || !wifi.Blinking || wifi.Brightness != 128 {
		t.Errorf("Wi-Fi LED = %+v", wifi)
	}
	if got[4].Color != "off" {
		t.Errorf("Phone LED = %+v", got[4])
	}
}

func TestTier1ViewUnreachable(t *testing.T) {
	err := fmt.Errorf("%w: dial tcp 192.168.2.254:80: connectex", sysbus.ErrConnection)
	v := newTier1View("http://192.168.2.254", kpnbox.Tier1{At: time.Now(), WANErr: err})
	if v.Reachable || v.Error != "the box cannot be reached" {
		t.Fatalf("view = %+v", v)
	}
	if v.LEDs == nil || v.Extenders == nil || v.Warnings == nil {
		t.Fatal("slices must be non-nil so the UI never sees null")
	}
}

func TestTier1ViewNames(t *testing.T) {
	v := newTier1View("h", kpnbox.Tier1{
		At:     time.Now(),
		WAN:    kpnbox.WANStatus{LinkState: "up", ConnectionState: "Connected", DNSServers: "195.121.1.34,2a02:a47f:e000::53"},
		Device: kpnbox.DeviceInfo{ProductClass: "F5359s", BaseMAC: "02:00:00:00:01:00"},
		Extenders: []kpnbox.ExtenderDevice{{
			Key: "02:00:00:00:02:00", Name: "SW1-000200", Active: true,
			SSW: kpnbox.SSWInfo{State: "Synced", UplinkType: "Ethernet"},
		}},
	})
	if !v.WAN.Connected || len(v.WAN.DNSv4) != 1 || len(v.WAN.DNSv6) != 1 {
		t.Errorf("WAN = %+v", v.WAN)
	}
	if v.Gateway.Name != "KPN Box 12" || v.Gateway.MAC != "02:00:00:00:01:00" {
		t.Errorf("Gateway = %+v", v.Gateway)
	}
	if v.Extenders[0].Model != "SuperWifi 1" || !v.Extenders[0].Online {
		t.Errorf("Extender = %+v", v.Extenders[0])
	}
}

func TestTier1ViewModels(t *testing.T) {
	cases := []struct {
		pc         string
		wantName   string
		wantVendor string
	}{
		{"BoxV14", "KPN Box 14", "Arcadyan"},
		{"H369As", "Experia Box V10", "ZTE"},
		{"VRV9517s", "Experia Box V10A", "Arcadyan"},
		{"Unknown99", "KPN Box", ""},
	}
	for _, tc := range cases {
		v := newTier1View("h", kpnbox.Tier1{
			At:     time.Now(),
			Device: kpnbox.DeviceInfo{ProductClass: tc.pc},
		})
		if v.Gateway.Name != tc.wantName || v.Gateway.Vendor != tc.wantVendor {
			t.Errorf("ProductClass %q -> Gateway (%q, %q), want (%q, %q)",
				tc.pc, v.Gateway.Name, v.Gateway.Vendor, tc.wantName, tc.wantVendor)
		}
	}

	extCases := []struct {
		pc        string
		name      string
		modelName string
		wantModel string
	}{
		{"WE620242s", "SW2-112233", "WE620242", "SuperWifi 2"},
		{"WE420223-99s", "EW-112233", "WE420223-99", "Experia Wifi"},
		{"", "SW2-445566", "", "SuperWifi 2"},
		{"CustomExt", "AP-1", "Custom AP", "Custom AP"},
	}
	for _, tc := range extCases {
		v := newTier1View("h", kpnbox.Tier1{
			At: time.Now(),
			Extenders: []kpnbox.ExtenderDevice{{
				Key:          "02:00:00:00:04:01",
				Name:         tc.name,
				ProductClass: tc.pc,
				SSW:          kpnbox.SSWInfo{ModelName: tc.modelName},
			}},
		})
		if len(v.Extenders) != 1 || v.Extenders[0].Model != tc.wantModel {
			t.Errorf("Extender (%q, %q) -> %+v, want model %q", tc.pc, tc.name, v.Extenders, tc.wantModel)
		}
		if tc.pc != "" && v.Extenders[0].productClass != tc.pc {
			t.Errorf("productClass = %q, want %q", v.Extenders[0].productClass, tc.pc)
		}
	}
}

func TestLEDViewsUnderscorePurpleAndDeterminism(t *testing.T) {
	// Experia Box V10 underscore-delimited LEDs + unknown extra key.
	v10 := map[string]kpnbox.LED{
		"Power_Red":      {CurrentColor: "BlinkRed", Brightness: 200},
		"Power_Green":    {CurrentColor: "Off", Brightness: 0},
		"Internet_Red":   {CurrentColor: "Off"},
		"Wireless_Blue":  {CurrentColor: "PlainBlue", Brightness: 255},
		"Service_Yellow": {CurrentColor: "PlainYellow", Brightness: 180},
		"DSL_L1":         {CurrentColor: "PlainGreen", Brightness: 255},
	}
	got := ledViews(v10)
	var names []string
	for _, l := range got {
		names = append(names, l.Name)
	}
	if strings.Join(names, ",") != "Power,Internet,Wi-Fi,Services,DSL_L1" {
		t.Fatalf("V10 order = %v", names)
	}
	if got[0].Color != "red" || !got[0].Blinking {
		t.Errorf("Power = %+v", got[0])
	}
	if got[2].Color != "blue" {
		t.Errorf("Wi-Fi = %+v", got[2])
	}
	if got[3].Color != "amber" {
		t.Errorf("Services yellow should map to amber: %+v", got[3])
	}
	if got[4].Color != "green" {
		t.Errorf("DSL_L1 = %+v", got[4])
	}

	// Box 14 purple/2-LED style set and deterministic ordering across runs.
	b14 := map[string]kpnbox.LED{
		"StatusPurple": {CurrentColor: "PlainPurple", Brightness: 255},
		"InternetBlue": {CurrentColor: "PlainBlue", Brightness: 255},
		"PowerGreen":   {CurrentColor: "PlainGreen", Brightness: 255},
	}
	first := ledViews(b14)
	if len(first) != 3 || first[0].Name != "Power" || first[1].Name != "Internet" || first[2].Name != "Status" || first[2].Color != "purple" {
		t.Fatalf("Box14 LEDs = %+v", first)
	}
	for range 20 {
		again := ledViews(b14)
		if fmt.Sprint(again) != fmt.Sprint(first) {
			t.Fatalf("non-deterministic LED order: %+v vs %+v", again, first)
		}
	}
}
