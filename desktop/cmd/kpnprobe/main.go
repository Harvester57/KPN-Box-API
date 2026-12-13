// Command kpnprobe measures how one admin login changes the box's persistent
// login counters. It reads the password the desktop app saved in Windows
// Credential Manager (it never prints it), opens two short sessions one after
// the other, reads UserManagement:getLoginCounters in each, and prints the
// counters and their difference. Close the app (or sign out) first so that
// its own polling does not add logins in between.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"slices"
	"time"

	"kpnbox-desktop/internal/secrets"
	"kpnbox-desktop/internal/sysbus"
)

func main() {
	host := flag.String("host", sysbus.DefaultHost, "box address")
	flag.Parse()
	if err := run(*host); err != nil {
		fmt.Fprintln(os.Stderr, "kpnprobe:", err)
		os.Exit(1)
	}
}

func run(host string) error {
	client, err := sysbus.NewClient(host)
	if err != nil {
		return err
	}
	store := secrets.NewKeyring(sysbus.DefaultUsername, client.BaseURL())
	pw, err := store.Get()
	if errors.Is(err, secrets.ErrNotFound) {
		return fmt.Errorf("no saved password for %s: sign in once in the app with \"Remember on this PC\" ticked", store.Account())
	} else if err != nil {
		return err
	}
	creds := func(context.Context) (sysbus.Credentials, error) {
		return sysbus.Credentials{Username: sysbus.DefaultUsername, Password: pw}, nil
	}
	// Ephemeral sessions: every WithSession logs in and out.
	m := sysbus.NewSessionManager(client, creds, sysbus.WithApplicationName("KPNBoxDesktop-probe"))

	read := func() (map[string]float64, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var out map[string]float64
		err := m.WithSession(ctx, func(ctx context.Context, s *sysbus.Session) error {
			res, err := s.Call(ctx, "UserManagement", "getLoginCounters", map[string]any{})
			if err != nil {
				return err
			}
			var raw map[string]any
			if err := json.Unmarshal(res.Payload(), &raw); err != nil {
				return fmt.Errorf("decode counters: %w", err)
			}
			out = map[string]float64{}
			for k, v := range raw {
				if n, ok := v.(float64); ok { // numbers only: nothing else is printed
					out[k] = n
				}
			}
			// Uptime tells whether the counters survive reboots.
			if di, err := s.Call(ctx, "DeviceInfo", "get", nil); err == nil {
				var d struct{ UpTime float64 }
				if json.Unmarshal(di.Payload(), &d) == nil {
					out["(box uptime, s)"] = d.UpTime
				}
			}
			return nil
		})
		return out, err
	}

	first, err := read()
	if err != nil {
		return fmt.Errorf("first session: %w", err)
	}
	second, err := read()
	if err != nil {
		return fmt.Errorf("second session: %w", err)
	}

	keys := make([]string, 0, len(second))
	for k := range second {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	fmt.Printf("%-32s %12s %12s %8s\n", "counter", "session 1", "session 2", "delta")
	for _, k := range keys {
		fmt.Printf("%-32s %12.0f %12.0f %+8.0f\n", k, first[k], second[k], second[k]-first[k])
	}
	st := m.Stats()
	fmt.Printf("\nprobe sessions: %d logins, %d logouts, context still open: %v\n", st.Logins, st.Logouts, st.Open)
	return nil
}
