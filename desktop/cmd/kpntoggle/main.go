// Command kpntoggle runs one live round trip of a v1 switch: read the current
// state, write a test value, poll until the box reports it, hold it so a
// person can see it, restore the original, and poll until the state matches
// what was read at the start. It uses the password the desktop app saved in
// Credential Manager. Nothing runs unless a toggle is named; the state before
// the change is written to -snapshot first.
//
//	kpntoggle -snapshot before.json led
//	kpntoggle -snapshot before.json forward webui_Plex
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"reflect"
	"strings"
	"time"

	"kpnbox-desktop/internal/kpnbox"
	"kpnbox-desktop/internal/secrets"
	"kpnbox-desktop/internal/sysbus"
)

// toggle is one switch under test. before is whatever read returned first.
type toggle struct {
	settle   time.Duration // how long a change may take to show in reads
	hold     time.Duration // how long the test value stays
	read     func(ctx context.Context, c kpnbox.SessionCaller) (any, error)
	apply    func(ctx context.Context, c kpnbox.SessionCaller, before any) (what string, err error)
	applied  func(now, before any) bool
	restore  func(ctx context.Context, c kpnbox.SessionCaller, before any) error
	restored func(now, before any) bool
}

func main() {
	host := flag.String("host", sysbus.DefaultHost, "box address")
	snapshot := flag.String("snapshot", "", "file to save the state before the change (required)")
	hold := flag.Duration("hold", 0, "override how long the test value is held")
	flag.Parse()
	if flag.NArg() < 1 || *snapshot == "" {
		fmt.Fprintln(os.Stderr, "usage: kpntoggle -snapshot file.json {led|extled|ping|upnp|forward <id>|guest|mainwifi}")
		os.Exit(2)
	}
	if err := run(*host, *snapshot, *hold, flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, "kpntoggle:", err)
		os.Exit(1)
	}
}

func same(a, b any) bool { return reflect.DeepEqual(a, b) }

func ledToggle(on func(kpnbox.SessionCaller) kpnbox.Caller, key string,
	set func(context.Context, kpnbox.SessionCaller, int) error) toggle {
	const test = 25
	return toggle{settle: 8 * time.Second, hold: 10 * time.Second,
		read: func(ctx context.Context, c kpnbox.SessionCaller) (any, error) {
			leds, err := kpnbox.GetLEDs(ctx, on(c))
			if err != nil {
				return nil, err
			}
			m := map[string]int{}
			for k, v := range leds {
				m[k] = v.Brightness
			}
			if _, ok := m[key]; !ok {
				return nil, fmt.Errorf("no %s LED", key)
			}
			return m, nil
		},
		apply: func(ctx context.Context, c kpnbox.SessionCaller, _ any) (string, error) {
			return fmt.Sprintf("%s brightness %d", key, test), set(ctx, c, test)
		},
		applied: func(now, _ any) bool { return now.(map[string]int)[key] == test },
		restore: func(ctx context.Context, c kpnbox.SessionCaller, before any) error {
			return set(ctx, c, before.(map[string]int)[key])
		},
		restored: same, // every LED's brightness as before, not just the one written
	}
}

type upnpState struct {
	Enable bool
	Status bool
	Rules  []kpnbox.PortForward
}

type wifiState struct {
	Up          map[string]bool // VAPStatus == "Up", per network
	PEnable     map[string]bool // penable MIB
	NMCEnable   bool            // NMC.Guest / NMC.Wifi Enable
	NMCStatus   string          // NMC.Guest Status / NMC.Wifi Status
	WLanManager map[string]string
}

func (s wifiState) on() bool {
	for _, up := range s.Up {
		if up {
			return true
		}
	}
	return false
}

func (s wifiState) all(up bool) bool {
	for _, u := range s.Up {
		if u != up {
			return false
		}
	}
	return len(s.Up) > 0
}

func wifiToggle(intf, kind string, set func(context.Context, kpnbox.Caller, bool) error) toggle {
	return toggle{settle: 45 * time.Second, hold: 5 * time.Second,
		read: func(ctx context.Context, c kpnbox.SessionCaller) (any, error) {
			st := wifiState{Up: map[string]bool{}, PEnable: map[string]bool{}, WLanManager: map[string]string{}}
			vaps, err := kpnbox.GetVAPs(ctx, c, intf)
			if err != nil {
				return nil, err
			}
			for _, v := range vaps {
				if v.Kind() == kind {
					st.Up[v.Name] = v.Up()
				}
			}
			pe, err := kpnbox.GetPersistentEnable(ctx, c, intf)
			if err != nil {
				return nil, err
			}
			for k := range st.Up {
				st.PEnable[k] = pe[k]
			}
			if kind == "guest" {
				g, err := kpnbox.GetGuestStatus(ctx, c)
				if err != nil {
					return nil, err
				}
				st.NMCEnable, st.NMCStatus = g.Enable, g.Status
			} else {
				w, err := kpnbox.GetWifiStatus(ctx, c)
				if err != nil {
					return nil, err
				}
				st.NMCEnable, st.NMCStatus = w.Enable, fmt.Sprint(w.Status)
			}
			if res, err := c.Call(ctx, "WLanManager.AccessPoint", "get", map[string]any{}); err == nil {
				var m map[string]struct{ PersistentEnabled, Status, TargetEnabled bool }
				if res.Decode(&m) == nil {
					for k := range st.Up {
						e := m[k]
						st.WLanManager[k] = fmt.Sprintf("persistent=%v status=%v target=%v", e.PersistentEnabled, e.Status, e.TargetEnabled)
					}
				}
			}
			return st, nil
		},
		apply: func(ctx context.Context, c kpnbox.SessionCaller, before any) (string, error) {
			to := !before.(wifiState).on()
			return fmt.Sprintf("%s Wi-Fi on=%v", kind, to), set(ctx, c, to)
		},
		applied: func(now, before any) bool { return now.(wifiState).all(!before.(wifiState).on()) },
		restore: func(ctx context.Context, c kpnbox.SessionCaller, before any) error {
			return set(ctx, c, before.(wifiState).on())
		},
		restored: func(now, before any) bool { return same(now.(wifiState).Up, before.(wifiState).Up) },
	}
}

func toggleFor(args []string, ext string) (toggle, error) {
	switch args[0] {
	case "led":
		return ledToggle(func(c kpnbox.SessionCaller) kpnbox.Caller { return c }, "WifiGreen",
			func(ctx context.Context, c kpnbox.SessionCaller, b int) error { return kpnbox.SetWifiLED(ctx, c, b) }), nil
	case "extled":
		if ext == "" {
			return toggle{}, errors.New("no extender found")
		}
		return ledToggle(func(c kpnbox.SessionCaller) kpnbox.Caller { return kpnbox.OnExtender(c, ext) }, "DimPin",
			func(ctx context.Context, c kpnbox.SessionCaller, b int) error { return kpnbox.SetExtenderLED(ctx, c, ext, b) }), nil
	case "ping":
		return toggle{settle: 6 * time.Second, hold: 3 * time.Second,
			read: func(ctx context.Context, c kpnbox.SessionCaller) (any, error) { return kpnbox.GetRespondToPing(ctx, c) },
			apply: func(ctx context.Context, c kpnbox.SessionCaller, before any) (string, error) {
				b := before.(kpnbox.RespondToPing)
				t := kpnbox.RespondToPing{EnableIPv4: !b.EnableIPv4, EnableIPv6: !b.EnableIPv6}
				return fmt.Sprintf("ping %+v", t), kpnbox.SetRespondToPing(ctx, c, t)
			},
			applied: func(now, before any) bool {
				n, b := now.(kpnbox.RespondToPing), before.(kpnbox.RespondToPing)
				return n.EnableIPv4 != b.EnableIPv4 && n.EnableIPv6 != b.EnableIPv6
			},
			restore: func(ctx context.Context, c kpnbox.SessionCaller, before any) error {
				return kpnbox.SetRespondToPing(ctx, c, before.(kpnbox.RespondToPing))
			},
			restored: same,
		}, nil
	case "upnp":
		return toggle{settle: 8 * time.Second, hold: 3 * time.Second,
			read: func(ctx context.Context, c kpnbox.SessionCaller) (any, error) {
				fw, err := kpnbox.GetFirewall(ctx, c)
				if err != nil {
					return nil, err
				}
				rules, err := kpnbox.GetPortForwards(ctx, c, "upnp")
				return upnpState{fw.UpnpPortForwardingEnable, fw.UpnpPortForwardingStatus, rules}, err
			},
			apply: func(ctx context.Context, c kpnbox.SessionCaller, before any) (string, error) {
				to := !before.(upnpState).Enable
				return fmt.Sprintf("UPnP on=%v", to), kpnbox.SetUPnP(ctx, c, to)
			},
			applied: func(now, before any) bool { return now.(upnpState).Enable != before.(upnpState).Enable },
			restore: func(ctx context.Context, c kpnbox.SessionCaller, before any) error {
				return kpnbox.SetUPnP(ctx, c, before.(upnpState).Enable)
			},
			// The switch must be back; rules opened by devices are reported if they did not survive.
			restored: func(now, before any) bool {
				n, b := now.(upnpState), before.(upnpState)
				return n.Enable == b.Enable && n.Status == b.Status
			},
		}, nil
	case "forward":
		if len(args) < 2 {
			return toggle{}, errors.New("forward needs a rule id, for example webui_Plex")
		}
		id := args[1]
		find := func(rules []kpnbox.PortForward) (kpnbox.PortForward, bool) {
			for _, r := range rules {
				if r.ID == id {
					return r, true
				}
			}
			return kpnbox.PortForward{}, false
		}
		return toggle{settle: 6 * time.Second, hold: 3 * time.Second,
			read: func(ctx context.Context, c kpnbox.SessionCaller) (any, error) {
				rules, err := kpnbox.GetPortForwards(ctx, c, "webui")
				if err == nil {
					if _, ok := find(rules); !ok {
						err = fmt.Errorf("no rule %q", id)
					}
				}
				return rules, err
			},
			apply: func(ctx context.Context, c kpnbox.SessionCaller, before any) (string, error) {
				r, _ := find(before.([]kpnbox.PortForward))
				return fmt.Sprintf("%s enable=%v", id, !r.Enable), kpnbox.EnablePortForward(ctx, c, id, !r.Enable)
			},
			// Same rules, same count; only this rule's Enable (and Status) flipped.
			applied: func(now, before any) bool {
				n, b := now.([]kpnbox.PortForward), before.([]kpnbox.PortForward)
				if len(n) != len(b) {
					return false
				}
				for i := range n {
					if n[i].ID != id {
						if !same(n[i], b[i]) {
							return false
						}
						continue
					}
					x, y := n[i], b[i]
					if x.Enable == y.Enable {
						return false
					}
					x.Enable, x.Status = y.Enable, y.Status
					if !same(x, y) {
						return false
					}
				}
				return true
			},
			restore: func(ctx context.Context, c kpnbox.SessionCaller, before any) error {
				r, _ := find(before.([]kpnbox.PortForward))
				return kpnbox.EnablePortForward(ctx, c, id, r.Enable)
			},
			restored: same, // the whole list identical to before
		}, nil
	case "guest":
		return wifiToggle("brguest", "guest", kpnbox.SetGuestWifi), nil
	case "mainwifi":
		return wifiToggle("lan", "main", kpnbox.SetMainWifi), nil
	}
	return toggle{}, fmt.Errorf("unknown toggle %q", args[0])
}

// logged prints every write with its parameters and answer. Reads are not
// printed: some (wlanvap) carry Wi-Fi secrets.
type logged struct{ s *sysbus.Session }

func (l logged) Call(ctx context.Context, service, method string, params any) (sysbus.Result, error) {
	return trace("", service, method, params, func() (sysbus.Result, error) { return l.s.Call(ctx, service, method, params) })
}

func (l logged) CallExtender(ctx context.Context, mac, service, method string, params any) (sysbus.Result, error) {
	return trace("ext ", service, method, params, func() (sysbus.Result, error) {
		return l.s.CallExtender(ctx, mac, service, method, params)
	})
}

func trace(prefix, service, method string, params any, do func() (sysbus.Result, error)) (sysbus.Result, error) {
	start := time.Now()
	res, err := do()
	if !strings.HasPrefix(method, "get") {
		p, _ := json.Marshal(params)
		answer := string(res.Payload())
		if err != nil {
			answer = "error: " + err.Error()
		}
		fmt.Printf("  WRITE %s%s:%s %s -> %s (%d ms)\n", prefix, service, method, p, answer, time.Since(start).Milliseconds())
	}
	return res, err
}

func show(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func run(host, snapshot string, holdOverride time.Duration, args []string) error {
	client, err := sysbus.NewClient(host)
	if err != nil {
		return err
	}
	store := secrets.NewKeyring(sysbus.DefaultUsername, client.BaseURL())
	pw, err := store.Get()
	if err != nil {
		return fmt.Errorf("saved password: %w", err)
	}
	creds := func(context.Context) (sysbus.Credentials, error) {
		return sysbus.Credentials{Username: sysbus.DefaultUsername, Password: pw}, nil
	}
	m := sysbus.NewSessionManager(client, creds, sysbus.WithApplicationName("KPNBoxDesktop-toggle"))

	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	ext := ""
	if macs, err := kpnbox.FindExtenders(ctx, client); err == nil && len(macs) > 0 {
		ext = macs[0]
	}
	tg, err := toggleFor(args, ext)
	if err != nil {
		return err
	}
	if holdOverride > 0 {
		tg.hold = holdOverride
	}

	var cycleErr error
	err = m.WithSession(ctx, func(ctx context.Context, s *sysbus.Session) error {
		cycleErr = cycle(ctx, logged{s}, tg, snapshot)
		return nil // never let the session manager log in again and repeat a write
	})
	st := m.Stats()
	fmt.Printf("session: %d login, %d logout confirmed, %d unconfirmed, open %v\n", st.Logins, st.Logouts, st.Unreleased, st.Open)
	return errors.Join(err, cycleErr)
}

func cycle(ctx context.Context, c kpnbox.SessionCaller, tg toggle, snapshot string) error {
	before, err := tg.read(ctx, c)
	if err != nil {
		return fmt.Errorf("read before: %w", err)
	}
	if err := os.WriteFile(snapshot, []byte(show(before)), 0o600); err != nil {
		return fmt.Errorf("save snapshot: %w", err)
	}
	fmt.Printf("BEFORE   %s\n", show(before))

	start := time.Now()
	what, werr := tg.apply(ctx, c, before)
	fmt.Printf("SET      %s\n", what)
	if werr == nil {
		ok, state := wait(ctx, c, tg.settle, func(now any) bool { return tg.applied(now, before) }, tg.read)
		fmt.Printf("APPLIED  %v after %s: %s\n", ok, time.Since(start).Round(100*time.Millisecond), state)
		if ok && tg.hold > 0 {
			fmt.Printf("HOLD     %s\n", tg.hold)
			time.Sleep(tg.hold)
		}
	} else {
		fmt.Println("write failed; restoring anyway:", werr)
	}

	// Restore always runs, whatever happened above.
	start = time.Now()
	if err := tg.restore(ctx, c, before); err != nil {
		return errors.Join(werr, fmt.Errorf("RESTORE WRITE FAILED: %w; state before was %s", err, show(before)))
	}
	ok, state := wait(ctx, c, tg.settle, func(now any) bool { return tg.restored(now, before) }, tg.read)
	fmt.Printf("RESTORED %v after %s: %s\n", ok, time.Since(start).Round(100*time.Millisecond), state)
	if !ok {
		return errors.Join(werr, fmt.Errorf("STATE AFTER RESTORE DIFFERS from before: %s", show(before)))
	}
	return werr
}

func wait(ctx context.Context, c kpnbox.SessionCaller, timeout time.Duration, cond func(any) bool,
	read func(context.Context, kpnbox.SessionCaller) (any, error)) (bool, string) {
	done, state, err := kpnbox.WaitFor(ctx, timeout, 1500*time.Millisecond, func(ctx context.Context) (bool, string, error) {
		v, err := read(ctx, c)
		if err != nil {
			return false, "", err
		}
		return cond(v), show(v), nil
	})
	if err != nil {
		state += " (read error: " + err.Error() + ")"
	}
	return done, state
}
