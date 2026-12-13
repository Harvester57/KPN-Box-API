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
