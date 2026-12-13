// Command kpnsnap takes a read-only snapshot of the calls the Wi-Fi, mesh and
// Security pages use, in one admin session, with the password the desktop app
// saved in Windows Credential Manager. Every value under a secret-looking key
// (Wi-Fi passphrases, PSKs, WPS, PINs, RADIUS) is replaced before anything is
// written, and the tool refuses to write if any removed value still appears
// in the output. Only get* methods are allowed, including inside execAPI.
//
//	go run ./cmd/kpnsnap -out snapshot.json
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"kpnbox-desktop/internal/kpnbox"
	"kpnbox-desktop/internal/secrets"
	"kpnbox-desktop/internal/sysbus"
)

type call struct {
	Service, Method string
	Params          any
	Extender        bool // run through Devices.Device.<mac>.SSW:execAPI
}

func (c call) key() string {
	p, _ := json.Marshal(c.Params)
	prefix := ""
	if c.Extender {
		prefix = "ext:"
	}
	return fmt.Sprintf("%s%s:%s(%s)", prefix, c.Service, c.Method, p)
}

var calls = []call{
	{Service: "NMC.Wifi", Method: "get", Params: map[string]any{}},
	{Service: "NMC.Guest", Method: "get", Params: map[string]any{}},
	{Service: "WLanManager.AccessPoint", Method: "get", Params: map[string]any{}},
	{Service: "NeMo.Intf.lan", Method: "getMIBs", Params: map[string]any{"mibs": "wlanvap", "flag": "!backhaul"}},
	{Service: "NeMo.Intf.lan", Method: "getMIBs", Params: map[string]any{"mibs": "wlanradio"}},
	{Service: "NeMo.Intf.lan", Method: "getMIBs", Params: map[string]any{"mibs": "penable"}},
	{Service: "NeMo.Intf.brguest", Method: "getMIBs", Params: map[string]any{"mibs": "wlanvap", "flag": "!backhaul", "traverse": "one level down"}},
	{Service: "NeMo.Intf.brguest", Method: "getMIBs", Params: map[string]any{"mibs": "penable", "traverse": "one level down"}},
	{Service: "Firewall", Method: "get", Params: map[string]any{}},
	{Service: "Firewall", Method: "getFirewallLevel", Params: map[string]any{}},
	{Service: "Firewall", Method: "getPortForwarding", Params: map[string]any{"origin": "webui"}},
	{Service: "Firewall", Method: "getPortForwarding", Params: map[string]any{"origin": "upnp"}},
	{Service: "Firewall", Method: "getPinhole", Params: map[string]any{}},
	{Service: "Firewall", Method: "getDMZ", Params: map[string]any{}},
	{Service: "Firewall", Method: "getRespondToPing", Params: map[string]any{"sourceInterface": "data"}},
	{Service: "UPnP-IGD", Method: "get", Params: map[string]any{}},
	{Service: "LEDs.LED", Method: "get", Params: map[string]any{}},
	{Service: "DeviceInfo", Method: "get", Params: map[string]any{}, Extender: true},
	{Service: "DeviceInfo.MemoryStatus", Method: "get", Params: map[string]any{}, Extender: true},
	{Service: "LEDs.LED", Method: "get", Params: map[string]any{}, Extender: true},
	{Service: "NMC.Wifi", Method: "get", Params: map[string]any{}, Extender: true},
	{Service: "NeMo.Intf.lan", Method: "getMIBs", Params: map[string]any{"mibs": "wlanradio"}, Extender: true},
	{Service: "NeMo.Intf.lan", Method: "getMIBs", Params: map[string]any{"mibs": "wlanvap", "flag": "!backhaul"}, Extender: true},
	// Fails on the gateway (error 1245185); shows how an extender-side error comes back.
	{Service: "NMC.WlanTimer", Method: "getActivationTimer", Params: map[string]any{"InterfaceName": "Wifi"}, Extender: true},
}

type entry struct {
	Status json.RawMessage `json:"status,omitempty"`
	Data   json.RawMessage `json:"data,omitempty"`
	Error  string          `json:"error,omitempty"`
	Code   int             `json:"code,omitempty"`
	Millis int64           `json:"ms"`
}

func main() {
	host := flag.String("host", sysbus.DefaultHost, "box address")
	out := flag.String("out", "kpnsnap.json", "output file")
	flag.Parse()
	if err := run(*host, *out); err != nil {
		fmt.Fprintln(os.Stderr, "kpnsnap:", err)
		os.Exit(1)
	}
}

func run(host, out string) error {
	for _, c := range calls {
		if !strings.HasPrefix(c.Method, "get") {
			return fmt.Errorf("refusing non-read call %s", c.key())
		}
	}
	client, err := sysbus.NewClient(host)
	if err != nil {
		return err
	}
	store := secrets.NewKeyring(sysbus.DefaultUsername, client.BaseURL())
	pw, err := store.Get()
	if errors.Is(err, secrets.ErrNotFound) {
		return fmt.Errorf("no saved password for %s", store.Account())
	} else if err != nil {
		return err
	}
	creds := func(context.Context) (sysbus.Credentials, error) {
		return sysbus.Credentials{Username: sysbus.DefaultUsername, Password: pw}, nil
	}
	m := sysbus.NewSessionManager(client, creds, sysbus.WithApplicationName("KPNBoxDesktop-snap"))

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	exts, err := kpnbox.FindExtenders(ctx, client)
	if err != nil {
		return fmt.Errorf("findSSW: %w", err)
	}
	snap := map[string]entry{}
	var removed []removedValue
	err = m.WithSession(ctx, func(ctx context.Context, s *sysbus.Session) error {
		for _, c := range calls {
			if c.Extender && len(exts) == 0 {
				continue
			}
			start := time.Now()
			var res sysbus.Result
			var err error
			if c.Extender {
				res, err = s.CallExtender(ctx, exts[0], c.Service, c.Method, c.Params)
			} else {
				res, err = s.Call(ctx, c.Service, c.Method, c.Params)
			}
			e := entry{Millis: time.Since(start).Milliseconds()}
			if err != nil {
				e.Error = err.Error()
				var rpc *sysbus.RPCError
				if errors.As(err, &rpc) {
					e.Code = rpc.Code
				}
			}
			for _, f := range []*json.RawMessage{&res.Status, &res.Data} {
				if len(*f) == 0 {
					continue
				}
				clean, gone, rerr := redact(*f)
				if rerr != nil {
					*f = nil // not JSON we understand: drop rather than risk a leak
					continue
				}
				*f, removed = clean, append(removed, gone...)
			}
			e.Status, e.Data = res.Status, res.Data
			snap[c.key()] = e
		}
		return nil // per-call errors are recorded, never retried
	})
	if err != nil {
		return err
	}

	b, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	var leaks []string
	for _, r := range removed {
		if strings.Contains(string(b), r.Value) {
			// Name the key and the value's length, never the value.
			leaks = append(leaks, fmt.Sprintf("%s (%d chars)", r.Key, len(r.Value)))
		}
	}
	if len(leaks) > 0 {
		return fmt.Errorf("values redacted under these keys still appear elsewhere; nothing written: %s",
			strings.Join(leaks, ", "))
	}
	if err := os.WriteFile(out, b, 0o600); err != nil {
		return err
	}
	st := m.Stats()
	fmt.Printf("wrote %d calls to %s (%d values redacted); session: %d login, %d logout, open %v\n",
		len(snap), out, len(removed), st.Logins, st.Logouts, st.Open)
	return nil
}
