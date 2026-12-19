package kpnbox

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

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
		//nolint:errorlint // intentionally breaks the sysbus.ErrPermission chain.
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

func checkLEDKey(ledKey string) error {
	if ledKey == "" || strings.Contains(ledKey, ".") || strings.IndexFunc(ledKey, unicode.IsSpace) >= 0 {
		return fmt.Errorf("invalid LED key %q", ledKey)
	}
	return nil
}

// SetLED sets the brightness of a named LED object (LEDs.LED.<ledKey>:set).
func SetLED(ctx context.Context, c Caller, ledKey string, brightness int) error {
	if err := checkLEDKey(ledKey); err != nil {
		return err
	}
	if err := checkBrightness(brightness); err != nil {
		return err
	}
	return write(ctx, c, "LEDs.LED."+ledKey, "set", map[string]any{"Brightness": brightness})
}

// SetExtenderLEDKey sets a named LED's brightness on an extender through execAPI.
func SetExtenderLEDKey(ctx context.Context, s SessionCaller, mac, ledKey string, brightness int) error {
	return SetLED(ctx, OnExtender(s, mac), ledKey, brightness)
}

// SetWifiLED sets the gateway's Wi-Fi LED brightness, as the WebUI's
// setLedBrightness does (LEDs.LED.WifiGreen).
func SetWifiLED(ctx context.Context, c Caller, brightness int) error {
	return SetLED(ctx, c, "WifiGreen", brightness)
}

// SetExtenderLED sets a SuperWifi 1's LED brightness through execAPI, as the
// WebUI's setSw1SswLed does (LEDs.LED.DimPin).
func SetExtenderLED(ctx context.Context, s SessionCaller, mac string, brightness int) error {
	return SetExtenderLEDKey(ctx, s, mac, "DimPin", brightness)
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

// SetGuestWifi switches both default guest networks, as the WebUI's setGuestWiFiStatus does.
func SetGuestWifi(ctx context.Context, c Caller, on bool) error {
	return SetGuestWifiTargets(ctx, c, on, DefaultWifiTargets().GuestVAPs)
}

// SetGuestWifiTargets switches the given guest VAPs in a single setWLANConfig call.
// It fails closed when guestVAPs is empty or contains invalid names.
func SetGuestWifiTargets(ctx context.Context, c Caller, on bool, guestVAPs []string) error {
	if len(guestVAPs) == 0 {
		return errors.New("no guest Wi-Fi VAP targets provided")
	}
	vap := map[string]any{"Enable": on, "PersistentEnable": on, "Status": on}
	penable := make(map[string]any, len(guestVAPs))
	for _, v := range guestVAPs {
		if err := checkTargetName("guest VAP", v); err != nil {
			return err
		}
		penable[v] = vap
	}
	return write(ctx, c, "NeMo.Intf.lan", "setWLANConfig", map[string]any{
		"mibs": map[string]any{"penable": penable},
	})
}

func checkTargetName(kind, name string) error {
	if name == "" || strings.Contains(name, ".") || strings.IndexFunc(name, unicode.IsSpace) >= 0 {
		return fmt.Errorf("invalid %s target %q", kind, name)
	}
	return nil
}

// SetMainWifi follows the WebUI's setOverAllWifiStatus chain on the default
// Box 12 dual-band targets: NMC.Wifi, then both radios, then (when switching on)
// the main networks' persistent enable.
func SetMainWifi(ctx context.Context, c Caller, on bool) error {
	t := DefaultWifiTargets()
	return SetMainWifiTargets(ctx, c, on, t.Radios, t.MainVAPs)
}

// SetMainWifiTargets runs the setOverAllWifiStatus chain across the provided
// radio and main VAP interface names. It fails closed when radios is empty or
// when switching on without any mainVAPs, and stops at the first failed step.
func SetMainWifiTargets(ctx context.Context, c Caller, on bool, radios, mainVAPs []string) error {
	if len(radios) == 0 {
		return errors.New("no Wi-Fi radio targets provided")
	}
	if on && len(mainVAPs) == 0 {
		return errors.New("no main Wi-Fi VAP targets provided")
	}
	for _, r := range radios {
		if err := checkTargetName("radio", r); err != nil {
			return err
		}
	}
	if on {
		for _, v := range mainVAPs {
			if err := checkTargetName("main VAP", v); err != nil {
				return err
			}
		}
	}

	type step struct {
		service string
		params  map[string]any
	}
	steps := make([]step, 0, 1+len(radios)+len(mainVAPs))
	steps = append(steps, step{"NMC.Wifi", map[string]any{"Enable": on}})
	for _, r := range radios {
		steps = append(steps, step{"NeMo.Intf." + r, map[string]any{"Enable": on}})
	}
	if on {
		for _, v := range mainVAPs {
			steps = append(steps, step{"NeMo.Intf." + v, map[string]any{"PersistentEnable": true}})
		}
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
