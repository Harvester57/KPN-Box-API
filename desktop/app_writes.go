package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"kpnbox-desktop/internal/kpnbox"
	"kpnbox-desktop/internal/sysbus"
)

// WriteResult reports a change: whether the box shows the new value, and a
// sentence for the UI.
type WriteResult struct {
	OK      bool   `json:"ok"`
	Sent    bool   `json:"sent"` // the write reached the box (false: nothing was changed)
	Message string `json:"message"`
	Seconds int    `json:"seconds"` // until the box reported the new value
}

// change reads the current value, writes, then polls the box until check
// reports the new value or settle passes. The first read runs in the same
// session as the write: an expired session fails there, where the session
// manager may log in again, so the write itself is never repeated. The open
// page is refreshed before returning, so the switch shows the box's state.
func (a *App) change(name string, settle time.Duration,
	write func(ctx context.Context, s *sysbus.Session) error,
	check func(ctx context.Context, s *sysbus.Session) (bool, error)) WriteResult {
	return a.changeWithRead(name, settle,
		func(ctx context.Context, s *sysbus.Session) error { _, err := check(ctx, s); return err },
		write, check)
}

func (a *App) changeWithRead(name string, settle time.Duration,
	read func(ctx context.Context, s *sysbus.Session) error,
	write func(ctx context.Context, s *sysbus.Session) error,
	check func(ctx context.Context, s *sysbus.Session) (bool, error)) WriteResult {
	if !a.canPoll() {
		return WriteResult{Message: "Sign in first."}
	}
	defer a.refreshPageNow()

	start := time.Now()
	ctx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
	wrote, err := writeOnce(ctx, a.sessions.WithSession, read, write)
	cancel()
	if err != nil {
		a.log.Info("change failed", "change", name, "wrote", wrote, "err", err.Error())
		return WriteResult{Sent: wrote, Message: writeError(err, wrote)}
	}

	ok := false
	var cerr error
	deadline := time.Now().Add(settle)
	for {
		cctx, cancel := context.WithTimeout(a.ctx, 15*time.Second)
		cerr = a.sessions.WithSession(cctx, func(ctx context.Context, s *sysbus.Session) error {
			var err error
			ok, err = check(ctx, s)
			return err
		})
		cancel()
		if ok || cerr != nil || time.Now().After(deadline) || a.ctx.Err() != nil {
			break
		}
		time.Sleep(1500 * time.Millisecond)
	}
	secs := int(time.Since(start).Round(time.Second).Seconds())
	a.log.Info("change", "change", name, "confirmed", ok, "seconds", secs)
	switch {
	case ok:
		return WriteResult{OK: true, Sent: true, Seconds: secs, Message: "The box confirmed the change."}
	case cerr != nil:
		return WriteResult{Sent: true, Seconds: secs, Message: "Sent, but the box could not be read back: " + errorText(cerr)}
	}
	return WriteResult{Sent: true, Seconds: secs, Message: fmt.Sprintf("Sent, but after %d s the box does not show the new value yet.", secs)}
}

type sessionRunner func(ctx context.Context, fn func(ctx context.Context, s *sysbus.Session) error) error

// writeOnce runs read, then write, in one session. An error from read is
// returned to the session manager, which may log in again and run fn again;
// once write has been sent, fn always succeeds, so write runs at most once.
func writeOnce(ctx context.Context, run sessionRunner,
	read, write func(ctx context.Context, s *sysbus.Session) error) (wrote bool, err error) {
	var werr error
	err = run(ctx, func(ctx context.Context, s *sysbus.Session) error {
		if wrote {
			return nil
		}
		if err := read(ctx, s); err != nil {
			return err
		}
		wrote = true
		werr = write(ctx, s)
		return nil
	})
	if err == nil {
		err = werr
	}
	return wrote, err
}

func writeError(err error, wrote bool) string {
	switch {
	case errors.Is(err, kpnbox.ErrDenied):
		return "The box refused this change."
	case errors.Is(err, sysbus.ErrAuth), errors.Is(err, sysbus.ErrAuthRequired):
		return "Sign in again first."
	case !wrote:
		return "Nothing was changed: the box could not be read first (" + errorText(err) + ")."
	}
	return "The change failed: " + errorText(err)
}

// refreshPageNow fetches and publishes the open Wi-Fi or Security page.
func (a *App) refreshPageNow() {
	a.mu.Lock()
	route := a.route
	a.mu.Unlock()
	if a.ctx.Err() != nil || (route != "wifi" && route != "security") {
		return
	}
	ctx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
	defer cancel()
	switch route {
	case "wifi":
		var d kpnbox.WifiData
		macs := a.extenderMACs()
		err := a.sessions.WithSession(ctx, func(ctx context.Context, s *sysbus.Session) error {
			var err error
			d, err = kpnbox.FetchWifi(ctx, s, macs)
			return err
		})
		a.publishWifi(d, err)
	case "security":
		var d kpnbox.SecurityData
		err := a.sessions.WithSession(ctx, func(ctx context.Context, s *sysbus.Session) error {
			var err error
			d, err = kpnbox.FetchSecurity(ctx, s)
			return err
		})
		a.publishSecurity(d, err)
	}
}

// SetWifiLED sets the gateway's Wi-Fi light brightness (0..255).
func (a *App) SetWifiLED(brightness int) WriteResult {
	m, ok := kpnbox.LookupModel(a.gatewayProductClass())
	if !ok || m.DimLED == "" {
		return WriteResult{Message: "Dimming the gateway light is not supported on this model yet."}
	}
	dimKey := m.DimLED
	return a.change("wifi-led", 8*time.Second,
		func(ctx context.Context, s *sysbus.Session) error { return kpnbox.SetLED(ctx, s, dimKey, brightness) },
		func(ctx context.Context, s *sysbus.Session) (bool, error) {
			leds, err := kpnbox.GetLEDs(ctx, s)
			if err != nil {
				return false, err
			}
			l, ok := leds[dimKey]
			if !ok {
				return false, fmt.Errorf("no %s LED on this box", dimKey)
			}
			return l.Brightness == brightness, nil
		})
}

// SetExtenderLED sets a SuperWifi's light brightness (0..255).
func (a *App) SetExtenderLED(mac string, brightness int) WriteResult {
	m, ok := kpnbox.LookupModel(a.extenderProductClass(mac))
	if !ok || m.DimLED == "" {
		return WriteResult{Message: "Dimming this extender's light is not supported on this model yet."}
	}
	dimKey := m.DimLED
	return a.change("extender-led", 10*time.Second,
		func(ctx context.Context, s *sysbus.Session) error {
			return kpnbox.SetExtenderLEDKey(ctx, s, mac, dimKey, brightness)
		},
		func(ctx context.Context, s *sysbus.Session) (bool, error) {
			leds, err := kpnbox.GetLEDs(ctx, kpnbox.OnExtender(s, mac))
			if err != nil {
				return false, err
			}
			l, ok := leds[dimKey]
			if !ok {
				return false, fmt.Errorf("no %s LED on this extender", dimKey)
			}
			return l.Brightness == brightness, nil
		})
}

// SetPing sets whether the box answers pings from the internet, IPv4 and IPv6 together.
func (a *App) SetPing(on bool) WriteResult {
	want := kpnbox.RespondToPing{EnableIPv4: on, EnableIPv6: on}
	return a.change("ping", 8*time.Second,
		func(ctx context.Context, s *sysbus.Session) error { return kpnbox.SetRespondToPing(ctx, s, want) },
		func(ctx context.Context, s *sysbus.Session) (bool, error) {
			p, err := kpnbox.GetRespondToPing(ctx, s)
			return err == nil && p == want, err
		})
}

// SetUPnP sets whether devices may open ports. Turning it off deletes the
// ports devices opened; they come back only when a device asks again.
func (a *App) SetUPnP(on bool) WriteResult {
	return a.change("upnp", 10*time.Second,
		func(ctx context.Context, s *sysbus.Session) error { return kpnbox.SetUPnP(ctx, s, on) },
		func(ctx context.Context, s *sysbus.Session) (bool, error) {
			fw, err := kpnbox.GetFirewall(ctx, s)
			return err == nil && fw.UpnpPortForwardingEnable == on, err
		})
}

// SetPortForward switches one of the user's own port forwards on or off.
func (a *App) SetPortForward(id string, on bool) WriteResult {
	return a.change("port-forward", 8*time.Second,
		func(ctx context.Context, s *sysbus.Session) error { return kpnbox.EnablePortForward(ctx, s, id, on) },
		func(ctx context.Context, s *sysbus.Session) (bool, error) {
			rules, err := kpnbox.GetPortForwards(ctx, s, "webui")
			if err != nil {
				return false, err
			}
			for _, r := range rules {
				if r.ID == id {
					return r.Enable == on, nil
				}
			}
			return false, fmt.Errorf("no port forward %s", id)
		})
}

// SetMainWifi switches the main Wi-Fi on or off. Coming back on took 32 s on
// this box (measured), so read-back waits up to a minute.
func (a *App) SetMainWifi(on bool) WriteResult {
	var targets kpnbox.WifiTargets
	return a.changeWithRead("main-wifi", 60*time.Second,
		func(ctx context.Context, s *sysbus.Session) error {
			radios, err := kpnbox.GetRadios(ctx, s)
			if err != nil {
				return err
			}
			vaps, err := kpnbox.GetVAPs(ctx, s, "lan")
			if err != nil {
				return err
			}
			t := kpnbox.ExtractWifiTargets(radios, vaps, nil)
			if len(t.Radios) == 0 {
				return errors.New("no Wi-Fi radios discovered")
			}
			if on && len(t.MainVAPs) == 0 {
				return errors.New("no main Wi-Fi networks discovered")
			}
			targets = t
			return nil
		},
		func(ctx context.Context, s *sysbus.Session) error {
			return kpnbox.SetMainWifiTargets(ctx, s, on, targets.Radios, targets.MainVAPs)
		},
		func(ctx context.Context, s *sysbus.Session) (bool, error) {
			vaps, err := kpnbox.GetVAPs(ctx, s, "lan")
			if err != nil {
				return false, err
			}
			n := 0
			for _, v := range vaps {
				if v.Kind() == "main" {
					n++
					if v.Up() != on {
						return false, nil
					}
				}
			}
			return n > 0, nil
		})
}

// RebootBox restarts the gateway. confirm must be the word REBOOT, typed by
// the user. There is no read-back: the box goes away for a few minutes.
func (a *App) RebootBox(confirm string) WriteResult {
	if confirm != "REBOOT" {
		return WriteResult{Message: "Type REBOOT to restart the box."}
	}
	if !a.canPoll() {
		return WriteResult{Message: "Sign in first."}
	}
	ctx, cancel := context.WithTimeout(a.ctx, 20*time.Second)
	defer cancel()
	wrote, err := writeOnce(ctx, a.sessions.WithSession,
		func(ctx context.Context, s *sysbus.Session) error {
			_, err := kpnbox.GetMemoryStatus(ctx, s)
			return err
		},
		func(ctx context.Context, s *sysbus.Session) error { return kpnbox.Reboot(ctx, s) })
	// The box may go down before it answers: once the request was sent, a
	// lost connection most likely means it is restarting.
	if wrote && (errors.Is(err, sysbus.ErrConnection) || errors.Is(err, sysbus.ErrTimeout)) {
		a.log.Info("reboot sent; box stopped answering", "err", err.Error())
		return WriteResult{Sent: true, Message: "Sent. The box stopped answering, which usually means it is restarting."}
	}
	if err != nil {
		a.log.Info("reboot failed", "wrote", wrote, "err", err.Error())
		return WriteResult{Sent: wrote, Message: writeError(err, wrote)}
	}
	a.log.Info("reboot requested")
	return WriteResult{OK: true, Sent: true, Message: "The box is restarting. Internet and Wi-Fi return in a few minutes."}
}
