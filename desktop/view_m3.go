package main

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"kpnbox-desktop/internal/kpnbox"
)

// ---- Wi-Fi & mesh ----

// WifiView is the Wi-Fi & mesh page.
type WifiView struct {
	UpdatedAt  string               `json:"updatedAt"`
	Error      string               `json:"error"`
	Warnings   []string             `json:"warnings"`
	Main       NetworkView          `json:"main"`
	Guest      NetworkView          `json:"guest"`
	Extra      []BandView           `json:"extra"` // the optional extra networks
	Radios     []RadioView          `json:"radios"`
	GatewayLED int                  `json:"gatewayLed"` // WifiGreen brightness 0..255, -1 unknown
	Extenders  []ExtenderDetailView `json:"extenders"`
}

// NetworkView is the main or guest network across bands.
type NetworkView struct {
	On        bool       `json:"on"`        // at least one band is broadcasting
	Enabled   bool       `json:"enabled"`   // the box's switch for this network
	SSID      string     `json:"ssid"`      // "" if the bands differ
	Security  string     `json:"security"`  // e.g. WPA2-WPA3-Personal
	Hidden    bool       `json:"hidden"`    // SSID not advertised
	Clients   int        `json:"clients"`   // active clients on the gateway's radios
	Bands     []BandView `json:"bands"`     // one per band
	Address   string     `json:"address"`   // guest only: gateway address
	DHCPRange string     `json:"dhcpRange"` // guest only
}

// BandView is one network on one band.
type BandView struct {
	Name     string `json:"name"` // interface, e.g. vap5g0priv
	Band     string `json:"band"`
	SSID     string `json:"ssid"`
	BSSID    string `json:"bssid"`
	Up       bool   `json:"up"`
	Clients  int    `json:"clients"`
	Max      int    `json:"max"`
	Security string `json:"security"`
}

// RadioView is one radio.
type RadioView struct {
	Band          string `json:"band"`
	Up            bool   `json:"up"`
	Channel       int    `json:"channel"`
	AutoChannel   bool   `json:"autoChannel"`
	Width         string `json:"width"`         // current, e.g. "160 MHz"
	WidthSetting  string `json:"widthSetting"`  // configured, e.g. "Auto"
	Standards     string `json:"standards"`     // e.g. "802.11a/n/ac/ax"
	WifiGen       string `json:"wifiGen"`       // e.g. "Wi-Fi 6"
	Noise         int    `json:"noise"`         // dBm
	ChannelLoad   int    `json:"channelLoad"`   // percent
	Interference  int    `json:"interference"`  // percent
	ChannelsInUse string `json:"channelsInUse"` // e.g. "100-128"
}

// ExtenderDetailView is one SuperWifi on the Wi-Fi & mesh page.
type ExtenderDetailView struct {
	MAC         string      `json:"mac"`
	Name        string      `json:"name"`
	Model       string      `json:"model"`
	Firmware    string      `json:"firmware"`
	Serial      string      `json:"serial"`
	IP          string      `json:"ip"`
	Uptime      int64       `json:"uptime"` // seconds as of UpdatedAt, 0 unknown
	MemoryUsed  float64     `json:"memoryUsed"`
	MemoryTotal int64       `json:"memoryTotal"` // kB, 0 unknown
	LED         int         `json:"led"`         // DimPin brightness 0..255, -1 unknown
	LEDColor    string      `json:"ledColor"`    // CurrentColor of the Root LED
	Clients     int         `json:"clients"`
	Networks    []BandView  `json:"networks"`
	Radios      []RadioView `json:"radios"`
	Errors      []string    `json:"errors"`
}

func newWifiView(d kpnbox.WifiData, ext []ExtenderView, errMsg string) WifiView {
	v := WifiView{
		UpdatedAt:  d.At.UTC().Format(time.RFC3339),
		Error:      errMsg,
		Warnings:   []string{},
		Extra:      []BandView{},
		Radios:     []RadioView{},
		GatewayLED: -1,
		Extenders:  []ExtenderDetailView{},
	}
	warn := func(what string, err error) {
		if err != nil {
			v.Warnings = append(v.Warnings, what+": "+errorText(err))
		}
	}
	warn("Wi-Fi status", d.WifiErr)
	warn("Guest network", errors1(d.GuestErr, d.GuestVAPsErr))
	warn("Radios", d.RadiosErr)
	warn("Persistent switches", d.PEnableErr)

	var main, guest []kpnbox.VAP
	for _, x := range d.VAPs {
		switch x.Kind() {
		case "main":
			main = append(main, x)
		case "extra":
			v.Extra = append(v.Extra, bandView(x))
		}
	}
	for _, x := range d.GuestVAPs {
		if x.Kind() == "guest" {
			guest = append(guest, x)
		}
	}
	v.Main = networkView(main)
	v.Main.Enabled = d.WifiErr == nil && d.Wifi.Enable
	v.Guest = networkView(guest)
	for _, x := range guest {
		if d.PEnable[x.Name] {
			v.Guest.Enabled = true
		}
	}
	if d.GuestErr == nil {
		v.Guest.Address = d.Guest.Address
		if d.Guest.DHCPMinAddress != "" {
			v.Guest.DHCPRange = d.Guest.DHCPMinAddress + " - " + d.Guest.DHCPMaxAddress
		}
	}
	for _, r := range d.Radios {
		v.Radios = append(v.Radios, radioView(r))
	}
	if d.LEDsErr == nil {
		if l, ok := d.LEDs["WifiGreen"]; ok {
			v.GatewayLED = l.Brightness
		}
	}

	names := map[string]ExtenderView{}
	for _, e := range ext {
		names[strings.ToUpper(e.MAC)] = e
	}
	for _, x := range d.Extenders {
		v.Extenders = append(v.Extenders, extenderDetailView(x, names[strings.ToUpper(x.MAC)], d.At))
	}
	return v
}

func errors1(errs ...error) error {
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return nil
}

func bandView(x kpnbox.VAP) BandView {
	return BandView{
		Name: x.Name, Band: x.Band(), SSID: x.SSID, BSSID: strings.ToUpper(x.BSSID), Up: x.Up(),
		Clients: x.ActiveAssociatedDeviceNumberOfEntries, Max: x.MaxAssociatedDevices, Security: x.Security.ModeEnabled,
	}
}

func networkView(vaps []kpnbox.VAP) NetworkView {
	n := NetworkView{Bands: []BandView{}}
	ssids := map[string]bool{}
	for _, x := range vaps {
		b := bandView(x)
		n.Bands = append(n.Bands, b)
		n.On = n.On || b.Up
		n.Clients += b.Clients
		n.Hidden = n.Hidden || !x.SSIDAdvertisementEnabled
		ssids[x.SSID] = true
		if n.Security == "" {
			n.Security = x.Security.ModeEnabled
		}
	}
	if len(ssids) == 1 {
		for s := range ssids {
			n.SSID = s
		}
	}
	slices.SortFunc(n.Bands, func(a, b BandView) int { return cmp.Compare(a.Name, b.Name) })
	return n
}

func radioView(r kpnbox.Radio) RadioView {
	return RadioView{
		Band:          r.Band(),
		Up:            strings.EqualFold(r.RadioStatus, "Up"),
		Channel:       r.Channel,
		AutoChannel:   r.AutoChannelEnable,
		Width:         mhz(r.CurrentOperatingChannelBandwidth),
		WidthSetting:  mhz(r.OperatingChannelBandwidth),
		Standards:     standards(r.OperatingStandards),
		WifiGen:       wifiGeneration(r.OperatingStandards),
		Noise:         r.Noise,
		ChannelLoad:   r.ChannelLoad,
		Interference:  r.Interference,
		ChannelsInUse: channelSpan(r.ChannelsInUse),
	}
}

func mhz(s string) string {
	if strings.HasSuffix(s, "MHz") && !strings.HasSuffix(s, " MHz") {
		return strings.TrimSuffix(s, "MHz") + " MHz"
	}
	return s
}

// standards turns "a,n,ac,ax" into "802.11a/n/ac/ax".
func standards(s string) string {
	if s == "" {
		return ""
	}
	return "802.11" + strings.ReplaceAll(s, ",", "/")
}

// wifiGeneration names the newest standard: be 7, ax 6, ac 5, n 4.
func wifiGeneration(s string) string {
	parts := strings.Split(s, ",")
	for _, g := range []struct{ std, name string }{{"be", "Wi-Fi 7"}, {"ax", "Wi-Fi 6"}, {"ac", "Wi-Fi 5"}, {"n", "Wi-Fi 4"}} {
		if slices.Contains(parts, g.std) {
			return g.name
		}
	}
	return ""
}

// channelSpan turns "100,104,108,112" into "100-112"; a single channel stays as is.
func channelSpan(s string) string {
	parts := strings.Split(s, ",")
	if len(parts) < 2 {
		return s
	}
	return parts[0] + "-" + parts[len(parts)-1]
}

func extenderDetailView(x kpnbox.ExtenderDetail, t1 ExtenderView, at time.Time) ExtenderDetailView {
	v := ExtenderDetailView{
		MAC: strings.ToUpper(x.MAC), Name: t1.Name, Model: t1.Model, IP: t1.IP,
		LED: -1, Networks: []BandView{}, Radios: []RadioView{}, Errors: []string{},
	}
	add := func(what string, err error) {
		if err != nil {
			v.Errors = append(v.Errors, what+": "+errorText(err))
		}
	}
	if x.InfoErr == nil {
		v.Firmware, v.Serial, v.Uptime = x.Info.SoftwareVersion, x.Info.SerialNumber, x.Info.UpTime
		if v.IP == "" {
			v.IP = x.Info.ExternalIPAddress
		}
		if v.Model == "" {
			v.Model = x.Info.ModelName
		}
	}
	add("Identity", x.InfoErr)
	if x.MemoryErr == nil && x.Memory.Total > 0 {
		v.MemoryUsed, v.MemoryTotal = x.Memory.UsedPercent(), x.Memory.Total
	}
	add("Memory", x.MemoryErr)
	if x.LEDsErr == nil {
		if l, ok := x.LEDs["DimPin"]; ok {
			v.LED = l.Brightness
		}
		if l, ok := x.LEDs["Root"]; ok {
			v.LEDColor = l.CurrentColor
		}
	}
	add("LEDs", x.LEDsErr)
	if x.RadiosErr == nil {
		for _, r := range x.Radios {
			v.Radios = append(v.Radios, radioView(r))
		}
	}
	add("Radios", x.RadiosErr)
	if x.VAPsErr == nil {
		for _, n := range x.VAPs {
			if n.Kind() == "main" {
				b := bandView(n)
				v.Networks = append(v.Networks, b)
				v.Clients += b.Clients
			}
		}
	}
	add("Networks", x.VAPsErr)
	_ = at
	return v
}

// ---- Security ----

// SecurityView is the Security page.
type SecurityView struct {
	UpdatedAt  string        `json:"updatedAt"`
	Error      string        `json:"error"`
	Warnings   []string      `json:"warnings"`
	Firewall   string        `json:"firewall"`  // Enabled / Disabled
	Level      string        `json:"level"`     // IPv4 level: Low, Medium, High, Custom
	IPv6Level  string        `json:"ipv6Level"` //
	UPnP       bool          `json:"upnp"`      // devices may open ports
	PingKnown  bool          `json:"pingKnown"`
	PingIPv4   bool          `json:"pingIPv4"`
	PingIPv6   bool          `json:"pingIPv6"`
	Forwards   []RuleView    `json:"forwards"`
	UPnPRules  []RuleView    `json:"upnpRules"`
	Pinholes   []PinholeView `json:"pinholes"`
	DMZ        []DMZView     `json:"dmz"`
	DMZEnabled bool          `json:"dmzEnabled"`
}

// RuleView is one IPv4 port forward.
type RuleView struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Protocol     string `json:"protocol"`
	ExternalPort string `json:"externalPort"`
	InternalPort string `json:"internalPort"`
	Destination  string `json:"destination"`
	DeviceName   string `json:"deviceName"`
	Enabled      bool   `json:"enabled"`
	Active       bool   `json:"active"` // Status Enabled
	SourcePrefix string `json:"sourcePrefix"`
	LeaseSeconds int64  `json:"leaseSeconds"` // UPnP rules expire
}

// PinholeView is one IPv6 inbound rule.
type PinholeView struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Protocol    string `json:"protocol"`
	Port        string `json:"port"`
	Destination string `json:"destination"`
	DeviceName  string `json:"deviceName"`
	Enabled     bool   `json:"enabled"`
}

// DMZView is one DMZ host.
type DMZView struct {
	Destination string `json:"destination"`
	DeviceName  string `json:"deviceName"`
	Enabled     bool   `json:"enabled"`
	Active      bool   `json:"active"`
}

// newSecurityView reshapes the batch; names maps device IPs (v4 and v6) to names.
func newSecurityView(d kpnbox.SecurityData, names map[string]string, errMsg string) SecurityView {
	v := SecurityView{
		UpdatedAt: d.At.UTC().Format(time.RFC3339),
		Error:     errMsg,
		Warnings:  []string{},
		Firewall:  d.Firewall.Status,
		Level:     d.Firewall.AdvancedLevel,
		IPv6Level: d.Firewall.AdvancedIPv6Level,
		UPnP:      d.Firewall.UpnpPortForwardingEnable,
		Forwards:  []RuleView{},
		UPnPRules: []RuleView{},
		Pinholes:  []PinholeView{},
		DMZ:       []DMZView{},
	}
	warn := func(what string, err error) {
		if err != nil {
			v.Warnings = append(v.Warnings, what+": "+errorText(err))
		}
	}
	rule := func(r kpnbox.PortForward) RuleView {
		return RuleView{
			ID: r.ID, Name: cmp.Or(r.Description, r.ID), Protocol: kpnbox.ProtocolLabel(r.Protocol),
			ExternalPort: r.ExternalPort, InternalPort: r.InternalPort, Destination: r.DestinationIPAddress,
			DeviceName: names[r.DestinationIPAddress], Enabled: r.Enable, Active: strings.EqualFold(r.Status, "Enabled"),
			SourcePrefix: r.SourcePrefix, LeaseSeconds: r.LeaseDuration,
		}
	}
	for _, r := range d.Forwards {
		v.Forwards = append(v.Forwards, rule(r))
	}
	warn("Port forwards", d.ForwardsErr)
	for _, r := range d.UPnPRules {
		v.UPnPRules = append(v.UPnPRules, rule(r))
	}
	warn("UPnP rules", d.UPnPErr)
	for _, p := range d.Pinholes {
		v.Pinholes = append(v.Pinholes, PinholeView{
			ID: p.ID, Name: cmp.Or(p.Description, p.ID), Protocol: kpnbox.ProtocolLabel(p.Protocol),
			Port: p.DestinationPort, Destination: p.DestinationIPAddress, DeviceName: names[p.DestinationIPAddress],
			Enabled: p.Enable,
		})
	}
	warn("IPv6 rules", d.PinholesErr)
	for _, z := range d.DMZ {
		v.DMZ = append(v.DMZ, DMZView{
			Destination: z.DestinationIPAddress, DeviceName: names[z.DestinationIPAddress],
			Enabled: z.Enable, Active: strings.EqualFold(z.Status, "Enabled"),
		})
		v.DMZEnabled = v.DMZEnabled || z.Enable
	}
	warn("DMZ", d.DMZErr)
	if d.PingErr == nil {
		v.PingKnown, v.PingIPv4, v.PingIPv6 = true, d.Ping.EnableIPv4, d.Ping.EnableIPv6
	}
	warn("Ping response", d.PingErr)
	return v
}

// deviceNames maps every known IPv4 and global IPv6 address to a device name.
func deviceNames(inv kpnbox.Inventory) map[string]string {
	m := map[string]string{}
	for _, d := range inv.Devices {
		if d.Name == "" {
			continue
		}
		if d.IPAddress != "" {
			m[d.IPAddress] = d.Name
		}
		for _, a := range d.GlobalIPv6() {
			m[a] = d.Name
		}
	}
	return m
}
