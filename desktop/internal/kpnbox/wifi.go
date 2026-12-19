package kpnbox

import (
	"context"
	"slices"
	"strings"

	"kpnbox-desktop/internal/sysbus"
)

// WifiStatus is NMC.Wifi:get. PINCode and other WPS material are not decoded.
type WifiStatus struct {
	Enable            bool
	Status            bool
	CurrentState      string
	CurrentBackhaul   string
	SchedulingEnabled bool
	DisableLocalWiFi  bool
}

// GuestStatus is NMC.Guest:get. Its Enable can read true while the guest
// networks are off; VAP status is the source of truth (see VAP.Up).
type GuestStatus struct {
	Enable              bool
	Status              string
	Address             string
	Netmask             string
	DHCPEnable          bool
	DHCPMinAddress      string
	DHCPMaxAddress      string
	LeaseTime           int64
	BandwidthLimitation int64
}

// VAP is one wireless network (virtual access point) from the wlanvap MIB.
// Only display fields are decoded: the passphrase, PSK, SAE, WEP, RADIUS and
// WPS fields of the same object are never held in memory.
type VAP struct {
	Name                                  string `json:"-"`
	SSID                                  string
	BSSID                                 string
	VAPStatus                             string
	SSIDAdvertisementEnabled              bool
	ActiveAssociatedDeviceNumberOfEntries int
	MaxAssociatedDevices                  int
	BridgeInterface                       string
	Security                              struct {
		ModeEnabled string
	}
}

// Up reports whether the network is broadcasting.
func (v VAP) Up() bool { return strings.EqualFold(v.VAPStatus, "Up") }

// Band is "2.4 GHz", "5 GHz" or "6 GHz", from the interface name (vap2g0priv).
func (v VAP) Band() string { return bandOf(v.Name) }

// Kind is "main", "guest", "extra" or "backhaul", from the interface name.
func (v VAP) Kind() string {
	switch {
	case strings.HasSuffix(v.Name, "priv"):
		return "main"
	case strings.HasSuffix(v.Name, "guest"):
		return "guest"
	case strings.HasSuffix(v.Name, "ext"):
		return "extra"
	case strings.Contains(v.Name, "backhaul"):
		return "backhaul"
	}
	return "other"
}

// Radio is one radio from the wlanradio MIB.
type Radio struct {
	Name                             string `json:"-"`
	OperatingFrequencyBand           string
	Channel                          int
	AutoChannelEnable                bool
	OperatingChannelBandwidth        string
	CurrentOperatingChannelBandwidth string
	OperatingStandards               string
	RadioStatus                      string
	Noise                            int
	ChannelLoad                      int
	Interference                     int
	ChannelsInUse                    string
}

// Band is the radio's band as "2.4 GHz", "5 GHz" or "6 GHz".
func (r Radio) Band() string { return bandOf(r.Name) }

func bandOf(name string) string {
	switch {
	case strings.Contains(name, "2g"):
		return "2.4 GHz"
	case strings.Contains(name, "5g"):
		return "5 GHz"
	case strings.Contains(name, "6g"):
		return "6 GHz"
	}
	return ""
}

// GetWifiStatus reads NMC.Wifi:get.
func GetWifiStatus(ctx context.Context, c Caller) (WifiStatus, error) {
	return call[WifiStatus](ctx, c, "NMC.Wifi", "get", map[string]any{})
}

// GetGuestStatus reads NMC.Guest:get.
func GetGuestStatus(ctx context.Context, c Caller) (GuestStatus, error) {
	return call[GuestStatus](ctx, c, "NMC.Guest", "get", map[string]any{})
}

// GetVAPs reads the wireless networks below intf ("lan" for the main and
// extra networks, "brguest" for the guest ones). The "!backhaul" flag the
// WebUI sends does not exclude backhaul networks on this firmware, so they
// are dropped here by name.
func GetVAPs(ctx context.Context, c Caller, intf string) ([]VAP, error) {
	params := map[string]any{"mibs": "wlanvap", "flag": "!backhaul"}
	if intf == "brguest" {
		params["traverse"] = "one level down"
	}
	out, err := call[struct {
		WLANVAP map[string]VAP `json:"wlanvap"`
	}](ctx, c, "NeMo.Intf."+intf, "getMIBs", params)
	if err != nil {
		return nil, err
	}
	vaps := make([]VAP, 0, len(out.WLANVAP))
	for name, v := range out.WLANVAP {
		v.Name = name
		if v.Kind() == "backhaul" {
			continue
		}
		vaps = append(vaps, v)
	}
	slices.SortFunc(vaps, func(a, b VAP) int { return strings.Compare(a.Name, b.Name) })
	return vaps, nil
}

// GetRadios reads the wlanradio MIB below lan.
func GetRadios(ctx context.Context, c Caller) ([]Radio, error) {
	out, err := call[struct {
		WLANRadio map[string]Radio `json:"wlanradio"`
	}](ctx, c, "NeMo.Intf.lan", "getMIBs", map[string]any{"mibs": "wlanradio"})
	if err != nil {
		return nil, err
	}
	radios := make([]Radio, 0, len(out.WLANRadio))
	for name, r := range out.WLANRadio {
		r.Name = name
		radios = append(radios, r)
	}
	slices.SortFunc(radios, func(a, b Radio) int { return strings.Compare(a.Name, b.Name) })
	return radios, nil
}

// GetPersistentEnable reads the penable MIB (interface name -> PersistentEnable)
// below intf; for "brguest" it descends to the guest networks.
func GetPersistentEnable(ctx context.Context, c Caller, intf string) (map[string]bool, error) {
	params := map[string]any{"mibs": "penable"}
	if intf == "brguest" {
		params["traverse"] = "one level down"
	}
	out, err := call[struct {
		PEnable map[string]struct{ PersistentEnable bool } `json:"penable"`
	}](ctx, c, "NeMo.Intf."+intf, "getMIBs", params)
	if err != nil {
		return nil, err
	}
	m := make(map[string]bool, len(out.PEnable))
	for k, v := range out.PEnable {
		m[k] = v.PersistentEnable
	}
	return m, nil
}

// extenderCaller is satisfied by *sysbus.Session.
type extenderCaller interface {
	CallExtender(ctx context.Context, mac, service, method string, params any) (sysbus.Result, error)
}

type onExtender struct {
	s   extenderCaller
	mac string
}

func (e onExtender) Call(ctx context.Context, service, method string, params any) (sysbus.Result, error) {
	return e.s.CallExtender(ctx, e.mac, service, method, params)
}

// OnExtender returns a Caller whose calls run on the SuperWifi extender with
// the given MAC, through Devices.Device.<mac>.SSW:execAPI on the gateway.
func OnExtender(s extenderCaller, mac string) Caller { return onExtender{s: s, mac: mac} }

// WifiTargets lists discovered wireless interface names for write chains.
type WifiTargets struct {
	Radios    []string
	MainVAPs  []string
	GuestVAPs []string
}

// ExtractWifiTargets collects, deduplicates, and sorts radio, main VAP, and
// guest VAP interface names deterministically.
func ExtractWifiTargets(radios []Radio, mainVAPs, guestVAPs []VAP) WifiTargets {
	var t WifiTargets
	for _, r := range radios {
		if name := strings.TrimSpace(r.Name); name != "" {
			t.Radios = append(t.Radios, name)
		}
	}
	for _, v := range mainVAPs {
		if v.Kind() == "main" {
			if name := strings.TrimSpace(v.Name); name != "" {
				t.MainVAPs = append(t.MainVAPs, name)
			}
		}
	}
	for _, v := range guestVAPs {
		if v.Kind() == "guest" {
			if name := strings.TrimSpace(v.Name); name != "" {
				t.GuestVAPs = append(t.GuestVAPs, name)
			}
		}
	}
	t.Radios = dedupSorted(t.Radios)
	t.MainVAPs = dedupSorted(t.MainVAPs)
	t.GuestVAPs = dedupSorted(t.GuestVAPs)
	return t
}

func dedupSorted(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	slices.Sort(in)
	return slices.Compact(in)
}

// DefaultWifiTargets returns the standard Box 12 dual-band wireless target names.
func DefaultWifiTargets() WifiTargets {
	return WifiTargets{
		Radios:    []string{"rad2g0", "rad5g0"},
		MainVAPs:  []string{"vap2g0priv", "vap5g0priv"},
		GuestVAPs: []string{"vap2g0guest", "vap5g0guest"},
	}
}
