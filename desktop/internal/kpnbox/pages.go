package kpnbox

import (
	"context"
	"errors"
	"time"

	"kpnbox-desktop/internal/sysbus"
)

// SessionCaller can call the gateway and, through execAPI, its extenders.
// *sysbus.Session satisfies it.
type SessionCaller interface {
	Caller
	CallExtender(ctx context.Context, mac, service, method string, params any) (sysbus.Result, error)
}

// ExtenderDetail is what the Wi-Fi & mesh page shows for one SuperWifi.
// Each part fails on its own: an extender that does not answer must not
// blank the page.
type ExtenderDetail struct {
	MAC       string
	Info      DeviceInfo
	InfoErr   error
	Memory    MemoryStatus
	MemoryErr error
	LEDs      map[string]LED
	LEDsErr   error
	Radios    []Radio
	RadiosErr error
	VAPs      []VAP
	VAPsErr   error
}

// WifiData is the Wi-Fi & mesh page batch.
type WifiData struct {
	At           time.Time
	VAPs         []VAP // main and extra networks; the session check
	Wifi         WifiStatus
	WifiErr      error
	Guest        GuestStatus
	GuestErr     error
	GuestVAPs    []VAP
	GuestVAPsErr error
	Radios       []Radio
	RadiosErr    error
	PEnable      map[string]bool // lan and guest networks merged
	PEnableErr   error
	LEDs         map[string]LED
	LEDsErr      error
	Extenders    []ExtenderDetail
}

// FetchWifi reads the gateway's networks and radios and, for each extender
// MAC, its identity, memory, LEDs, radios and networks. Only the first call
// (the main networks) decides whether the session is usable.
func FetchWifi(ctx context.Context, s SessionCaller, extenders []string) (WifiData, error) {
	d := WifiData{At: time.Now()}
	var err error
	if d.VAPs, err = GetVAPs(ctx, s, "lan"); err != nil {
		return d, err
	}
	d.Wifi, d.WifiErr = GetWifiStatus(ctx, s)
	d.Guest, d.GuestErr = GetGuestStatus(ctx, s)
	d.GuestVAPs, d.GuestVAPsErr = GetVAPs(ctx, s, "brguest")
	d.Radios, d.RadiosErr = GetRadios(ctx, s)
	d.LEDs, d.LEDsErr = GetLEDs(ctx, s)

	lan, err1 := GetPersistentEnable(ctx, s, "lan")
	guest, err2 := GetPersistentEnable(ctx, s, "brguest")
	d.PEnable, d.PEnableErr = map[string]bool{}, errors.Join(err1, err2)
	for _, m := range []map[string]bool{lan, guest} {
		for k, v := range m {
			d.PEnable[k] = v
		}
	}

	for _, mac := range extenders {
		if ctx.Err() != nil {
			break
		}
		d.Extenders = append(d.Extenders, fetchExtender(ctx, s, mac))
	}
	return d, nil
}

func fetchExtender(ctx context.Context, s SessionCaller, mac string) ExtenderDetail {
	ec := OnExtender(s, mac)
	x := ExtenderDetail{MAC: mac}
	x.Info, x.InfoErr = GetDeviceInfo(ctx, ec)
	if isTransportError(x.InfoErr) {
		// The gateway itself stopped answering; do not wait out four more timeouts.
		x.MemoryErr, x.LEDsErr, x.RadiosErr, x.VAPsErr = x.InfoErr, x.InfoErr, x.InfoErr, x.InfoErr
		return x
	}
	x.Memory, x.MemoryErr = GetMemoryStatus(ctx, ec)
	x.LEDs, x.LEDsErr = GetLEDs(ctx, ec)
	x.Radios, x.RadiosErr = GetRadios(ctx, ec)
	x.VAPs, x.VAPsErr = GetVAPs(ctx, ec, "lan")
	return x
}

// SecurityData is the Security page batch.
type SecurityData struct {
	At          time.Time
	Firewall    Firewall // the session check
	Forwards    []PortForward
	ForwardsErr error
	UPnPRules   []PortForward
	UPnPErr     error
	Pinholes    []Pinhole
	PinholesErr error
	DMZ         []DMZ
	DMZErr      error
	Ping        RespondToPing
	PingErr     error
}

// FetchSecurity reads the firewall state, port forwards (own and UPnP), IPv6
// pinholes, DMZ and WAN ping setting.
func FetchSecurity(ctx context.Context, c Caller) (SecurityData, error) {
	d := SecurityData{At: time.Now()}
	var err error
	if d.Firewall, err = GetFirewall(ctx, c); err != nil {
		return d, err
	}
	d.Forwards, d.ForwardsErr = GetPortForwards(ctx, c, "webui")
	d.UPnPRules, d.UPnPErr = GetPortForwards(ctx, c, "upnp")
	d.Pinholes, d.PinholesErr = GetPinholes(ctx, c)
	d.DMZ, d.DMZErr = GetDMZ(ctx, c)
	d.Ping, d.PingErr = GetRespondToPing(ctx, c)
	return d, nil
}
