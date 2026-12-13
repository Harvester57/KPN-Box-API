package kpnbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"testing"

	"kpnbox-desktop/internal/sysbus"
)

// m3Caller answers from testdata/m3.json, built from a redacted live
// snapshot. Keys carry the parameters ("Service:method(<json>)"), with an
// "ext:" prefix for calls run on the extender through execAPI.
type m3Caller struct {
	fx       map[string]json.RawMessage
	override map[string]string
	calls    []string
}

func newM3Caller(t *testing.T) *m3Caller {
	t.Helper()
	raw, err := os.ReadFile("testdata/m3.json")
	if err != nil {
		t.Fatal(err)
	}
	c := &m3Caller{override: map[string]string{}}
	if err := json.Unmarshal(raw, &c.fx); err != nil {
		t.Fatal(err)
	}
	return c
}

func m3Key(prefix, service, method string, params any) string {
	if params == nil {
		params = map[string]any{}
	}
	p, _ := json.Marshal(params)
	return fmt.Sprintf("%s%s:%s(%s)", prefix, service, method, p)
}

func (c *m3Caller) answer(key, service, method string) (sysbus.Result, error) {
	c.calls = append(c.calls, key)
	if o, ok := c.override[key]; ok {
		return sysbus.ParseEnvelope(service, method, []byte(o))
	}
	body, ok := c.fx[key]
	if !ok {
		return sysbus.Result{}, &sysbus.RPCError{Service: service, Method: method, Code: sysbus.CodeNotFound, Info: key}
	}
	return sysbus.ParseEnvelope(service, method, body)
}

func (c *m3Caller) Call(_ context.Context, service, method string, params any) (sysbus.Result, error) {
	return c.answer(m3Key("", service, method, params), service, method)
}

func (c *m3Caller) CallExtender(_ context.Context, _ string, service, method string, params any) (sysbus.Result, error) {
	return c.answer(m3Key("ext:", service, method, params), service, method)
}

const denied = `{"status":null,"errors":[{"error":13,"description":"Permission denied","info":"x"}]}`

func TestFetchWifi(t *testing.T) {
	c := newM3Caller(t)
	d, err := FetchWifi(context.Background(), c, []string{"02:00:00:00:02:00"})
	if err != nil {
		t.Fatal(err)
	}
	for name, e := range map[string]error{"wifi": d.WifiErr, "guest": d.GuestErr, "guestVAPs": d.GuestVAPsErr,
		"radios": d.RadiosErr, "penable": d.PEnableErr, "leds": d.LEDsErr} {
		if e != nil {
			t.Errorf("%s: %v (calls %v)", name, e, c.calls)
		}
	}

	var names []string
	for _, v := range d.VAPs {
		names = append(names, v.Name)
		if v.Kind() == "backhaul" {
			t.Errorf("backhaul network %s must be dropped", v.Name)
		}
	}
	if !slices.Equal(names, []string{"vap2g0ext", "vap2g0priv", "vap5g0ext", "vap5g0priv"}) {
		t.Fatalf("main/extra networks = %v", names)
	}
	main24 := d.VAPs[1]
	if !main24.Up() || main24.Band() != "2.4 GHz" || main24.Kind() != "main" || main24.SSID == "" ||
		main24.Security.ModeEnabled != "WPA2-WPA3-Personal" || main24.ActiveAssociatedDeviceNumberOfEntries != 4 {
		t.Errorf("main 2.4 GHz = %+v", main24)
	}
	if len(d.GuestVAPs) != 2 || d.GuestVAPs[0].Up() || d.GuestVAPs[0].Kind() != "guest" {
		t.Errorf("guest networks = %+v", d.GuestVAPs)
	}
	if d.PEnable["vap2g0priv"] != true || d.PEnable["vap2g0guest"] != false || len(d.PEnable) != 10 {
		t.Errorf("penable = %v", d.PEnable)
	}
	if !d.Wifi.Enable || !d.Wifi.Status || !d.Guest.Enable || d.Guest.Status != "Disabled" {
		t.Errorf("wifi %+v guest %+v", d.Wifi, d.Guest)
	}
	if len(d.Radios) != 2 || d.Radios[1].Band() != "5 GHz" || d.Radios[1].Channel != 100 || d.Radios[1].CurrentOperatingChannelBandwidth != "160MHz" {
		t.Errorf("radios = %+v", d.Radios)
	}
	if d.LEDs["WifiGreen"].Brightness != 255 {
		t.Errorf("leds = %+v", d.LEDs)
	}

	if len(d.Extenders) != 1 {
		t.Fatalf("extenders = %d", len(d.Extenders))
	}
	x := d.Extenders[0]
	if x.InfoErr != nil || x.Info.SoftwareVersion != "SW1.C.25.14.02" || x.Info.UpTime == 0 {
		t.Errorf("extender info = %+v, %v", x.Info, x.InfoErr)
	}
	if x.MemoryErr != nil || x.Memory.Total != 123256 || x.LEDs["DimPin"].Brightness != 255 || len(x.Radios) != 2 {
		t.Errorf("extender = %+v", x)
	}
	if x.VAPsErr != nil || len(x.VAPs) != 4 {
		t.Errorf("extender networks = %+v, %v", x.VAPs, x.VAPsErr)
	}
}

func TestFetchWifiPartialFailures(t *testing.T) {
	c := newM3Caller(t)
	// The extender does not answer and the guest MIB is denied: the page still loads.
	c.override[m3Key("ext:", "DeviceInfo", "get", nil)] = denied
	c.override[m3Key("ext:", "LEDs.LED", "get", nil)] = denied
	c.override[`NeMo.Intf.brguest:getMIBs({"flag":"!backhaul","mibs":"wlanvap","traverse":"one level down"})`] = denied
	d, err := FetchWifi(context.Background(), c, []string{"02:00:00:00:02:00"})
	if err != nil {
		t.Fatalf("optional failures must not fail the batch: %v", err)
	}
	if !errors.Is(d.GuestVAPsErr, sysbus.ErrPermission) || !errors.Is(d.Extenders[0].InfoErr, sysbus.ErrPermission) {
		t.Errorf("errors not recorded: %v / %v", d.GuestVAPsErr, d.Extenders[0].InfoErr)
	}
	if d.Extenders[0].MemoryErr != nil || len(d.VAPs) != 4 {
		t.Errorf("other parts must still load: %+v", d.Extenders[0])
	}

	// A denied main-network read means the session is dead.
	c2 := newM3Caller(t)
	c2.override[`NeMo.Intf.lan:getMIBs({"flag":"!backhaul","mibs":"wlanvap"})`] = denied
	if _, err := FetchWifi(context.Background(), c2, nil); !errors.Is(err, sysbus.ErrPermission) {
		t.Fatalf("err = %v, want ErrPermission", err)
	}
}

func TestExtenderErrorEnvelope(t *testing.T) {
	c := newM3Caller(t)
	_, err := OnExtender(c, "02:00:00:00:02:00").Call(context.Background(),
		"NMC.WlanTimer", "getActivationTimer", map[string]any{"InterfaceName": "Wifi"})
	var rpc *sysbus.RPCError
	if !errors.As(err, &rpc) || rpc.Code != 1245185 {
		t.Fatalf("err = %v", err)
	}
}

func TestFetchSecurity(t *testing.T) {
	c := newM3Caller(t)
	d, err := FetchSecurity(context.Background(), c)
	if err != nil {
		t.Fatal(err)
	}
	if d.Firewall.AdvancedLevel != "Medium" || !d.Firewall.UpnpPortForwardingEnable {
		t.Errorf("firewall = %+v", d.Firewall)
	}
	if d.ForwardsErr != nil || len(d.Forwards) != 5 || d.Forwards[0].ID != "webui_HTTP" {
		t.Fatalf("forwards = %+v, %v", d.Forwards, d.ForwardsErr)
	}
	plex := d.Forwards[2]
	if plex.ID != "webui_Plex" || plex.ExternalPort != "32402" || ProtocolLabel(plex.Protocol) != "TCP/UDP" ||
		plex.DestinationIPAddress != "192.168.2.1" || !plex.Enable {
		t.Errorf("plex = %+v", plex)
	}
	if len(d.UPnPRules) != 1 || d.UPnPRules[0].Origin != "upnp" || ProtocolLabel(d.UPnPRules[0].Protocol) != "UDP" ||
		d.UPnPRules[0].LeaseDuration != 604800 {
		t.Errorf("upnp = %+v", d.UPnPRules)
	}
	if len(d.Pinholes) != 1 || d.Pinholes[0].IPVersion != 6 {
		t.Errorf("pinholes = %+v", d.Pinholes)
	}
	if len(d.DMZ) != 1 || d.DMZ[0].ID != "webui" || !d.DMZ[0].Enable || d.DMZ[0].DestinationIPAddress != "192.168.2.1" {
		t.Errorf("dmz = %+v", d.DMZ)
	}
	if !d.Ping.EnableIPv4 || !d.Ping.EnableIPv6 {
		t.Errorf("ping = %+v", d.Ping)
	}

	c2 := newM3Caller(t)
	c2.override["Firewall:get({})"] = denied
	if _, err := FetchSecurity(context.Background(), c2); !errors.Is(err, sysbus.ErrPermission) {
		t.Fatalf("err = %v", err)
	}
}
