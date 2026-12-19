// Command kpnsnap takes a read-only snapshot of the unauthenticated and
// authenticated calls the app uses, in one admin session, with the password
// saved in Windows Credential Manager (or an environment variable fallback).
// Every value under a secret-looking key (Wi-Fi passphrases, PSKs, WPS, PINs,
// RADIUS) is replaced before anything is written, optionally anonymized with
// -anonymize, and the tool refuses to write if any removed value still appears
// in the output. Only get* and findSSW methods are allowed, including inside
// execAPI.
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
	"sort"
	"strings"
	"time"

	"kpnbox-desktop/internal/secrets"
	"kpnbox-desktop/internal/sysbus"
)

type call struct {
	Service, Method string
	Params          any
	Extender        bool // run through Devices.Device.<mac>.SSW:execAPI
	Unauth          bool // run unauthenticated via client.Call
}

func (c call) key() string {
	p, _ := json.Marshal(c.Params)
	prefix := ""
	if c.Unauth {
		prefix = "unauth:"
	} else if c.Extender {
		prefix = "ext:"
	}
	return fmt.Sprintf("%s%s:%s(%s)", prefix, c.Service, c.Method, p)
}

func isReadOnlyMethod(method string) bool {
	return strings.HasPrefix(method, "get") || method == "findSSW"
}

var unauthCalls = []call{
	{Service: "DeviceInfo", Method: "get", Params: map[string]any{}, Unauth: true},
	{Service: "NMC", Method: "getWANStatus", Params: map[string]any{}, Unauth: true},
	{Service: "LEDs.LED", Method: "get", Params: map[string]any{}, Unauth: true},
	{Service: "NMC.Devices", Method: "findSSW", Params: map[string]any{}, Unauth: true},
}

var calls = []call{
	{Service: "DeviceInfo", Method: "get", Params: map[string]any{}},
	{Service: "DeviceInfo.MemoryStatus", Method: "get", Params: map[string]any{}},
	{Service: "NeMo.Intf.ppp_vdata", Method: "getNetDevStats", Params: map[string]any{}},
	{Service: "NeMo.Intf.ppp_vvdata", Method: "getNetDevStats", Params: map[string]any{}},
	{Service: "NeMo.Intf.lan", Method: "getMIBs", Params: map[string]any{"mibs": "base"}},
	{Service: "DHCPv4.Server.Pool.default", Method: "getLeases", Params: map[string]any{}},
	{Service: "DHCPv4.Server.Pool.guest", Method: "getLeases", Params: map[string]any{}},
	{Service: "DHCPv4.Server.Pool.default", Method: "getStaticLeases", Params: map[string]any{}},
	{Service: "Devices", Method: "get", Params: map[string]any{"expression": "not interface and not self and not voice"}},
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
	anonymize := flag.Bool("anonymize", false, "anonymize MACs, public IPs, and identifying labels")
	passwordEnv := flag.String("password-env", "KPNBOX_PASSWORD", "env var fallback when no password is in keyring")
	flag.Parse()
	if err := run(*host, *out, *anonymize, *passwordEnv); err != nil {
		fmt.Fprintln(os.Stderr, "kpnsnap:", err)
		os.Exit(1)
	}
}

func run(host, out string, anonymize bool, passwordEnv string) error {
	for _, c := range unauthCalls {
		if !isReadOnlyMethod(c.Method) {
			return fmt.Errorf("refusing non-read call %s", c.key())
		}
	}
	for _, c := range calls {
		if !isReadOnlyMethod(c.Method) {
			return fmt.Errorf("refusing non-read call %s", c.key())
		}
	}
	client, err := sysbus.NewClient(host)
	if err != nil {
		return err
	}
	store := secrets.NewKeyring(sysbus.DefaultUsername, client.BaseURL())
	pw, err := store.Get()
	if err != nil && passwordEnv != "" {
		if envPW := os.Getenv(passwordEnv); envPW != "" {
			pw = envPW
			err = nil
		}
	}
	if err != nil {
		if errors.Is(err, secrets.ErrNotFound) {
			if passwordEnv != "" {
				return fmt.Errorf("no saved password for %s (and %s is unset)", store.Account(), passwordEnv)
			}
			return fmt.Errorf("no saved password for %s", store.Account())
		}
		return err
	}
	creds := func(context.Context) (sysbus.Credentials, error) {
		return sysbus.Credentials{Username: sysbus.DefaultUsername, Password: pw}, nil
	}
	m := sysbus.NewSessionManager(client, creds, sysbus.WithApplicationName("KPNBoxDesktop-snap"))

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	snap := map[string]entry{}
	var exts []string
	for _, c := range unauthCalls {
		if err := execCall(snap, c, func() (sysbus.Result, error) {
			res, err := client.Call(ctx, c.Service, c.Method, c.Params)
			if err == nil && c.Service == "NMC.Devices" && c.Method == "findSSW" {
				_ = res.Decode(&exts)
			}
			return res, err
		}); err != nil {
			return err
		}
	}
	if len(exts) > 0 {
		devCall := call{
			Service: "NMC.Devices",
			Method:  "getDevice",
			Params:  map[string]any{"macaddress": exts[0]},
			Unauth:  true,
		}
		if err := execCall(snap, devCall, func() (sysbus.Result, error) {
			return client.Call(ctx, devCall.Service, devCall.Method, devCall.Params)
		}); err != nil {
			return err
		}
	}

	err = m.WithSession(ctx, func(ctx context.Context, s *sysbus.Session) error {
		for _, c := range calls {
			if c.Extender && len(exts) == 0 {
				continue
			}
			if err := execCall(snap, c, func() (sysbus.Result, error) {
				if c.Extender {
					return s.CallExtender(ctx, exts[0], c.Service, c.Method, c.Params)
				}
				return s.Call(ctx, c.Service, c.Method, c.Params)
			}); err != nil {
				return err
			}
		}
		return nil // per-call errors are recorded, never retried
	})
	if err != nil {
		return err
	}

	b, redactedCount, err := finalizeSnapshot(snap, anonymize)
	if err != nil {
		return err
	}
	if err := os.WriteFile(out, b, 0o600); err != nil {
		return err
	}
	st := m.Stats()
	fmt.Printf("wrote %d calls to %s (%d values redacted, anonymized=%v); session: %d login, %d logout, open %v\n",
		len(snap), out, redactedCount, anonymize, st.Logins, st.Logouts, st.Open)
	return nil
}

func execCall(snap map[string]entry, c call, fn func() (sysbus.Result, error)) error {
	if !isReadOnlyMethod(c.Method) {
		return fmt.Errorf("refusing non-read call %s", c.key())
	}
	start := time.Now()
	res, err := fn()
	e := entry{
		Status: res.Status,
		Data:   res.Data,
		Millis: time.Since(start).Milliseconds(),
	}
	if err != nil {
		e.Error = err.Error()
		var rpc *sysbus.RPCError
		if errors.As(err, &rpc) {
			e.Code = rpc.Code
		}
	}
	snap[c.key()] = e
	return nil
}

func finalizeSnapshot(snap map[string]entry, anonymize bool) ([]byte, int, error) {
	keys := make([]string, 0, len(snap))
	for k := range snap {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var removed []removedValue
	cleaned := make(map[string]entry, len(snap))
	for _, k := range keys {
		e := snap[k]
		for _, f := range []*json.RawMessage{&e.Status, &e.Data} {
			if len(*f) == 0 {
				continue
			}
			clean, gone, err := redact(*f)
			if err != nil {
				*f = nil // not JSON we understand: drop rather than risk a leak
				continue
			}
			*f = clean
			removed = append(removed, gone...)
		}
		cleaned[k] = e
	}

	if anonymize {
		anon := newAnonymizer()
		anonSnap := make(map[string]entry, len(cleaned))
		for _, k := range keys {
			e := cleaned[k]
			for _, f := range []*json.RawMessage{&e.Status, &e.Data} {
				if len(*f) == 0 {
					continue
				}
				out, err := anon.anonymizeJSON(*f)
				if err != nil {
					*f = nil
					continue
				}
				*f = out
			}
			if e.Error != "" {
				e.Error = anon.anonymizeString(e.Error)
			}
			anonSnap[anon.anonymizeString(k)] = e
		}
		cleaned = anonSnap
	}

	b, err := json.MarshalIndent(cleaned, "", "  ")
	if err != nil {
		return nil, 0, err
	}

	var leaks []string
	outStr := string(b)
	for _, r := range removed {
		if strings.Contains(outStr, r.Value) {
			// Name the key and the value's length, never the value.
			leaks = append(leaks, fmt.Sprintf("%s (%d chars)", r.Key, len(r.Value)))
		}
	}
	if len(leaks) > 0 {
		return nil, 0, fmt.Errorf("values redacted under these keys still appear elsewhere; nothing written: %s",
			strings.Join(leaks, ", "))
	}
	return b, len(removed), nil
}
