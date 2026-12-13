package kpnbox

import (
	"context"
	"errors"
	"fmt"
	"time"

	"kpnbox-desktop/internal/sysbus"
)

// The v1 writes: a few reversible switches, each with the payload the box's
// own WebUI sends (schemas/webui-api-catalog.json). Callers read the value
// first, write, then read it back (WaitFor) before reporting success.

// ErrDenied means the box refused a change although the session works. It
// deliberately does not match sysbus.ErrPermission: a denied write must not
// make the session manager log in again and repeat it.
var ErrDenied = errors.New("the box refused this change")

func write(ctx context.Context, c Caller, service, method string, params any) error {
	_, err := c.Call(ctx, service, method, params)
	if errors.Is(err, sysbus.ErrPermission) {
		return fmt.Errorf("%s:%s: %w (%v)", service, method, ErrDenied, err)
	}
	return err
}

func checkBrightness(b int) error {
	if b < 0 || b > 255 {
		return fmt.Errorf("brightness %d outside 0..255", b)
	}
	return nil
}

// SetWifiLED sets the gateway's Wi-Fi LED brightness, as the WebUI's
// setLedBrightness does (LEDs.LED.WifiGreen).
func SetWifiLED(ctx context.Context, c Caller, brightness int) error {
	if err := checkBrightness(brightness); err != nil {
		return err
	}
	return write(ctx, c, "LEDs.LED.WifiGreen", "set", map[string]any{"Brightness": brightness})
}

// SetExtenderLED sets a SuperWifi 1's LED brightness through execAPI, as the
// WebUI's setSw1SswLed does (LEDs.LED.DimPin).
func SetExtenderLED(ctx context.Context, s SessionCaller, mac string, brightness int) error {
	if err := checkBrightness(brightness); err != nil {
		return err
	}
	return write(ctx, OnExtender(s, mac), "LEDs.LED.DimPin", "set", map[string]any{"Brightness": brightness})
}

// SetRespondToPing sets whether the box answers pings from the internet.
func SetRespondToPing(ctx context.Context, c Caller, p RespondToPing) error {
	return write(ctx, c, "Firewall", "setRespondToPing", map[string]any{
		"sourceInterface": "data",
		"service_enable":  map[string]any{"enableIPv4": p.EnableIPv4, "enableIPv6": p.EnableIPv6},
	})
}

// SetUPnP sets whether devices may open ports through UPnP (the WebUI's
// setUpnp, Firewall:set; not UPnP-IGD:set).
func SetUPnP(ctx context.Context, c Caller, on bool) error {
	return write(ctx, c, "Firewall", "set", map[string]any{"UpnpPortForwardingEnable": on})
}

// EnablePortForward switches one of the user's own (origin webui) IPv4 port
// forwards on or off, by its full id (for example "webui_Plex").
func EnablePortForward(ctx context.Context, c Caller, id string, on bool) error {
	return write(ctx, c, "Firewall", "enablePortForwarding", map[string]any{"id": id, "origin": "webui", "enable": on})
}

// SetGuestWifi switches both guest networks, as the WebUI's setGuestWiFiStatus does.
func SetGuestWifi(ctx context.Context, c Caller, on bool) error {
	vap := map[string]any{"Enable": on, "PersistentEnable": on, "Status": on}
	return write(ctx, c, "NeMo.Intf.lan", "setWLANConfig", map[string]any{
		"mibs": map[string]any{"penable": map[string]any{"vap5g0guest": vap, "vap2g0guest": vap}},
	})
}

// SetMainWifi follows the WebUI's setOverAllWifiStatus chain: NMC.Wifi, then
// both radios, then (when switching on) the main networks' persistent enable.
// It stops at the first failed step, so a half-applied change is reported.
func SetMainWifi(ctx context.Context, c Caller, on bool) error {
	steps := []struct {
		service string
		params  map[string]any
	}{
		{"NMC.Wifi", map[string]any{"Enable": on}},
		{"NeMo.Intf.rad2g0", map[string]any{"Enable": on}},
		{"NeMo.Intf.rad5g0", map[string]any{"Enable": on}},
	}
	if on {
		steps = append(steps,
			struct {
				service string
				params  map[string]any
			}{"NeMo.Intf.vap2g0priv", map[string]any{"PersistentEnable": true}},
			struct {
				service string
				params  map[string]any
			}{"NeMo.Intf.vap5g0priv", map[string]any{"PersistentEnable": true}},
		)
	}
	for i, s := range steps {
		if err := write(ctx, c, s.service, "set", s.params); err != nil {
			return fmt.Errorf("step %d of %d: %w", i+1, len(steps), err)
		}
	}
	return nil
}

// Reboot restarts the gateway only (NMC:reboot, as the WebUI's rebootGateway;
// not NMC.GroupFunction:reboot, which restarts the extenders too).
func Reboot(ctx context.Context, c Caller) error {
	return write(ctx, c, "NMC", "reboot", map[string]any{"reason": "KPN Box Desktop"})
}

// WaitFor polls check every interval until it reports done, the timeout
// passes, or ctx ends. It returns the last state check described.
func WaitFor(ctx context.Context, timeout, interval time.Duration, check func(ctx context.Context) (done bool, state string, err error)) (bool, string, error) {
	deadline := time.Now().Add(timeout)
	for {
		done, state, err := check(ctx)
		if done || err != nil || time.Now().Add(interval).After(deadline) {
			return done, state, err
		}
		select {
		case <-ctx.Done():
			return false, state, ctx.Err()
		case <-time.After(interval):
		}
	}
}
