package main

import (
	"cmp"
	"errors"
	"maps"
	"slices"
	"strings"
	"time"

	"kpnbox-desktop/internal/kpnbox"
	"kpnbox-desktop/internal/sysbus"
)

// Tier1View is the dashboard data available without signing in.
type Tier1View struct {
	UpdatedAt string         `json:"updatedAt"`
	Reachable bool           `json:"reachable"`
	Error     string         `json:"error"`
	Host      string         `json:"host"`
	WAN       WANView        `json:"wan"`
	Gateway   GatewayView    `json:"gateway"`
	LEDs      []LEDView      `json:"leds"`
	Extenders []ExtenderView `json:"extenders"`
	// Per-section problems that do not make the box unreachable.
	Warnings []string `json:"warnings"`
}

// WANView describes the internet connection.
type WANView struct {
	Connected       bool     `json:"connected"`
	LinkState       string   `json:"linkState"`
	ConnectionState string   `json:"connectionState"`
	LinkType        string   `json:"linkType"`
	Protocol        string   `json:"protocol"`
	IPv4            string   `json:"ipv4"`
	Gateway         string   `json:"gateway"`
	IPv6            string   `json:"ipv6"`
	Prefix          string   `json:"prefix"`
	DNSv4           []string `json:"dnsv4"`
	DNSv6           []string `json:"dnsv6"`
	MAC             string   `json:"mac"`
	LastError       string   `json:"lastError"`
}

// GatewayView describes the KPN Box itself.
type GatewayView struct {
	Name         string `json:"name"`
	Vendor       string `json:"vendor"`
	ProductClass string `json:"productClass"`
	Serial       string `json:"serial"`
	Firmware     string `json:"firmware"`
	MAC          string `json:"mac"`
}

// LEDView is one front-panel indicator, with its color pair merged.
type LEDView struct {
	Name       string `json:"name"`
	Color      string `json:"color"` // green, red, amber, blue, white or off
	Blinking   bool   `json:"blinking"`
	Brightness int    `json:"brightness"`
}

// ExtenderView describes one paired SuperWifi extender.
type ExtenderView struct {
	MAC          string `json:"mac"`
	Name         string `json:"name"`
	Model        string `json:"model"`
	Vendor       string `json:"vendor"`
	Serial       string `json:"serial"`
	Firmware     string `json:"firmware"`
	IP           string `json:"ip"`
	Online       bool   `json:"online"`
	State        string `json:"state"`
	Uplink       string `json:"uplink"`
	Interface    string `json:"interface"`
	Bands        string `json:"bands"`
	PairedSince  string `json:"pairedSince"`
	LastCheck    string `json:"lastCheck"`
	productClass string
}

func newTier1View(host string, t kpnbox.Tier1) Tier1View {
	v := Tier1View{
		UpdatedAt: t.At.UTC().Format(time.RFC3339),
		Reachable: t.Reachable(),
		Host:      host,
		LEDs:      []LEDView{},
		Extenders: []ExtenderView{},
		Warnings:  []string{},
	}
	if !v.Reachable {
		v.Error = errorText(t.WANErr)
		return v
	}

	if t.WANErr != nil {
		v.Warnings = append(v.Warnings, "Internet status: "+errorText(t.WANErr))
	} else {
		v4, v6 := t.WAN.DNS()
		v.WAN = WANView{
			Connected:       t.WAN.Connected(),
			LinkState:       t.WAN.LinkState,
			ConnectionState: t.WAN.ConnectionState,
			LinkType:        t.WAN.LinkType,
			Protocol:        t.WAN.Protocol,
			IPv4:            t.WAN.IPAddress,
			Gateway:         t.WAN.RemoteGateway,
			IPv6:            t.WAN.IPv6Address,
			Prefix:          t.WAN.IPv6DelegatedPrefix,
			DNSv4:           nonNil(v4),
			DNSv6:           nonNil(v6),
			MAC:             t.WAN.MACAddress,
			LastError:       t.WAN.LastConnectionError,
		}
	}

	if t.DeviceErr != nil {
		v.Warnings = append(v.Warnings, "Gateway details: "+errorText(t.DeviceErr))
	} else {
		name, vendor := gatewayName(t.Device.ProductClass)
		v.Gateway = GatewayView{
			Name:         name,
			Vendor:       vendor,
			ProductClass: t.Device.ProductClass,
			Serial:       t.Device.SerialNumber,
			Firmware:     t.Device.SoftwareVersion,
			MAC:          strings.ToUpper(t.Device.BaseMAC),
		}
	}

	if t.LEDsErr != nil {
		v.Warnings = append(v.Warnings, "Front-panel LEDs: "+errorText(t.LEDsErr))
	} else {
		v.LEDs = ledViews(t.LEDs)
	}

	if t.ExtendersErr != nil {
		v.Warnings = append(v.Warnings, "Mesh extenders: "+errorText(t.ExtendersErr))
	}
	for _, e := range t.Extenders {
		v.Extenders = append(v.Extenders, ExtenderView{
			MAC:          e.Key,
			Name:         e.Name,
			Model:        extenderModel(e),
			Vendor:       e.SSW.Manufacturer,
			Serial:       e.SerialNumber,
			Firmware:     e.SSW.SoftwareVersion,
			IP:           e.IPAddress,
			Online:       e.Online(),
			State:        e.SSW.State,
			Uplink:       e.SSW.UplinkType,
			Interface:    e.Layer2Interface,
			Bands:        e.SSW.SupportedAPBands,
			PairedSince:  e.SSW.PairingTime,
			LastCheck:    e.SSW.LastCheckTime,
			productClass: cmp.Or(e.ProductClass, e.SSW.ModelName),
		})
	}
	return v
}

func gatewayName(productClass string) (name, vendor string) {
	if m, ok := kpnbox.LookupModel(productClass); ok {
		return m.Name, m.Vendor
	}
	return "KPN Box", ""
}

func extenderModel(e kpnbox.ExtenderDevice) string {
	if m, ok := kpnbox.LookupModel(cmp.Or(e.ProductClass, e.SSW.ModelName)); ok {
		return m.Name
	}
	switch {
	case strings.HasPrefix(e.Name, "SW1-"):
		return "SuperWifi 1"
	case strings.HasPrefix(e.Name, "SW2-"):
		return "SuperWifi 2"
	case e.SSW.ModelName != "":
		return e.SSW.ModelName
	}
	return "Mesh extender"
}

// ledOrder follows the box's front panel, left to right.
var ledOrder = []struct{ key, label string }{
	{"Power", "Power"},
	{"Internet", "Internet"},
	{"Wifi", "Wi-Fi"},
	{"Wireless", "Wi-Fi"},
	{"Tv", "TV"},
	{"Phone", "Phone"},
	{"Service", "Services"},
}

var ledColorSuffixes = []string{"Green", "Red", "Orange", "Amber", "Yellow", "Blue", "White", "Purple"}

func ledViews(leds map[string]kpnbox.LED) []LEDView {
	groups := map[string][]kpnbox.LED{}
	for _, name := range slices.Sorted(maps.Keys(leds)) {
		base := name
		for _, s := range ledColorSuffixes {
			if trimmed, ok := strings.CutSuffix(name, "_"+s); ok && trimmed != "" {
				base = trimmed
				break
			}
			if trimmed, ok := strings.CutSuffix(name, s); ok && trimmed != "" {
				base = trimmed
				break
			}
		}
		groups[base] = append(groups[base], leds[name])
	}
	out := []LEDView{}
	seen := map[string]bool{}
	emit := func(key, label string) {
		members, ok := groups[key]
		if !ok {
			return
		}
		seen[key] = true
		v := LEDView{Name: label, Color: "off"}
		for _, m := range members {
			c := strings.ToLower(m.CurrentColor)
			if c == "" || c == "off" {
				continue
			}
			v.Color = ledColor(c)
			v.Blinking = strings.Contains(c, "blink") || m.BlinkPeriod > 0
			v.Brightness = m.Brightness
			break
		}
		out = append(out, v)
	}
	for _, o := range ledOrder {
		emit(o.key, o.label)
	}
	for _, key := range slices.Sorted(maps.Keys(groups)) {
		if !seen[key] {
			emit(key, key)
		}
	}
	return out
}

func ledColor(c string) string {
	for _, name := range []string{"green", "red", "orange", "amber", "yellow", "blue", "white", "purple"} {
		if strings.Contains(c, name) {
			if name == "orange" || name == "yellow" {
				return "amber"
			}
			return name
		}
	}
	return "green"
}

func errorText(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, sysbus.ErrConnection):
		return "the box cannot be reached"
	case errors.Is(err, sysbus.ErrTimeout):
		return "the box did not answer in time"
	case errors.Is(err, sysbus.ErrPermission):
		return "needs an admin session"
	case errors.Is(err, sysbus.ErrAuth):
		return "the password was rejected"
	case errors.Is(err, sysbus.ErrAuthRequired):
		return "sign in required"
	}
	return err.Error()
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
