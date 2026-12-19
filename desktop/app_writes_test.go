package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"kpnbox-desktop/internal/kpnbox"
	"kpnbox-desktop/internal/poller"
	"kpnbox-desktop/internal/sysbus"
)

// retrying behaves like SessionManager.WithSession: one new login and a
// second run when fn fails with ErrPermission.
func retrying(logins *int) sessionRunner {
	return func(ctx context.Context, fn func(ctx context.Context, s *sysbus.Session) error) error {
		*logins++
		err := fn(ctx, nil)
		if errors.Is(err, sysbus.ErrPermission) {
			*logins++
			err = fn(ctx, nil)
		}
		return err
	}
}

var errExpired = fmt.Errorf("context expired: %w", sysbus.ErrPermission)

func TestWriteOnceRelogsBeforeTheWrite(t *testing.T) {
	logins, reads, writes := 0, 0, 0
	wrote, err := writeOnce(context.Background(), retrying(&logins),
		func(context.Context, *sysbus.Session) error {
			reads++
			if reads == 1 {
				return errExpired // stale session: caught by the read
			}
			return nil
		},
		func(context.Context, *sysbus.Session) error { writes++; return nil })
	if err != nil || !wrote || logins != 2 || reads != 2 || writes != 1 {
		t.Fatalf("err %v wrote %v logins %d reads %d writes %d", err, wrote, logins, reads, writes)
	}
}

func TestWriteOnceNeverRepeatsADeniedWrite(t *testing.T) {
	logins, writes := 0, 0
	denied := fmt.Errorf("Firewall:set: %w", kpnbox.ErrDenied)
	wrote, err := writeOnce(context.Background(), retrying(&logins),
		func(context.Context, *sysbus.Session) error { return nil },
		func(context.Context, *sysbus.Session) error { writes++; return denied })
	if !errors.Is(err, kpnbox.ErrDenied) || !wrote || logins != 1 || writes != 1 {
		t.Fatalf("err %v wrote %v logins %d writes %d", err, wrote, logins, writes)
	}
	if got := writeError(err, wrote); got != "The box refused this change." {
		t.Fatalf("message %q", got)
	}
}

func TestWriteOnceSkipsTheWriteWhenTheReadFails(t *testing.T) {
	logins, writes := 0, 0
	wrote, err := writeOnce(context.Background(), retrying(&logins),
		func(context.Context, *sysbus.Session) error { return errExpired },
		func(context.Context, *sysbus.Session) error { writes++; return nil })
	if err == nil || wrote || writes != 0 {
		t.Fatalf("err %v wrote %v writes %d", err, wrote, writes)
	}
}

type writeTestBox struct {
	mu      sync.Mutex
	calls   []string
	handler func(service, method string, params json.RawMessage) string
}

func newWriteTestApp(t *testing.T, gatewayPC string, extenders []kpnbox.ExtenderDevice, handler func(service, method string, params json.RawMessage) string) (*App, *writeTestBox) {
	t.Helper()
	box := &writeTestBox{handler: handler}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req struct {
			Service    string          `json:"service"`
			Method     string          `json:"method"`
			Parameters json.RawMessage `json:"parameters"`
		}
		_ = json.Unmarshal(body, &req)
		auth := r.Header.Get("Authorization")
		if auth == "X-Sah-Login" {
			w.Header().Add("Set-Cookie", "sess/id=tok; path=/")
			_, _ = io.WriteString(w, `{"status":0,"data":{"contextID":"CTX1","username":"admin","groups":"admin"}}`)
			return
		}
		if strings.HasPrefix(auth, "X-Sah-Logout ") {
			_, _ = io.WriteString(w, `{"status":0}`)
			return
		}
		box.mu.Lock()
		box.calls = append(box.calls, fmt.Sprintf("%s:%s %s", req.Service, req.Method, string(req.Parameters)))
		box.mu.Unlock()
		if box.handler != nil {
			if reply := box.handler(req.Service, req.Method, req.Parameters); reply != "" {
				_, _ = io.WriteString(w, reply)
				return
			}
		}
		_, _ = io.WriteString(w, `{"status":true}`)
	}))
	t.Cleanup(srv.Close)

	client, err := sysbus.NewClient(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	a := &App{
		ctx:       context.Background(),
		host:      client.BaseURL(),
		client:    client,
		log:       slog.New(slog.NewTextHandler(io.Discard, nil)),
		rates:     poller.NewRateTracker(time.Minute, time.Minute),
		kick:      make(chan struct{}, 1),
		password:  "test-password",
		authState: AuthSignedIn,
		visible:   true,
	}
	a.sessions = sysbus.NewSessionManager(client, a.credentials, sysbus.WithLogger(a.log))

	// Seed Tier1 snapshot without touching the network or Credential Manager.
	done := make(chan struct{}, 1)
	loop := poller.NewLoop(time.Hour, time.Second,
		func(context.Context) Tier1View {
			return newTier1View(srv.URL, kpnbox.Tier1{
				At:        time.Now(),
				Device:    kpnbox.DeviceInfo{ProductClass: gatewayPC},
				Extenders: extenders,
			})
		},
		func(Tier1View) {
			select {
			case done <- struct{}{}:
			default:
			}
		},
	)
	lctx, cancel := context.WithCancel(context.Background())
	exited := make(chan struct{})
	go func() {
		defer close(exited)
		loop.Run(lctx)
	}()
	<-done
	cancel()
	<-exited
	a.tier1 = loop
	return a, box
}

func (b *writeTestBox) recorded() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return slices.Clone(b.calls)
}

func TestSetWifiLEDModelGating(t *testing.T) {
	// Unverified/unknown models must be rejected locally without hitting the box.
	for _, pc := range []string{"BoxV14", "H369As", "VRV9517s", ""} {
		a, box := newWriteTestApp(t, pc, nil, nil)
		res := a.SetWifiLED(128)
		if res.OK || res.Sent || res.Message != "Dimming the gateway light is not supported on this model yet." {
			t.Errorf("pc=%q res = %+v", pc, res)
		}
		if len(box.recorded()) != 0 {
			t.Errorf("pc=%q made unexpected RPCs: %v", pc, box.recorded())
		}
	}

	// Verified Box 12 must fail before writing if WifiGreen is missing from LEDs.LED:get.
	aMissing, boxMissing := newWriteTestApp(t, "F5359s", nil, func(service, method string, _ json.RawMessage) string {
		if service == "LEDs.LED" && method == "get" {
			return `{"status":{"PowerGreen":{"Brightness":255}}}`
		}
		return `{"status":true}`
	})
	resMissing := aMissing.SetWifiLED(128)
	if resMissing.OK || resMissing.Sent {
		t.Fatalf("missing LED should fail before writing: %+v", resMissing)
	}
	for _, c := range boxMissing.recorded() {
		if strings.Contains(c, ":set") {
			t.Fatalf("unexpected write when LED is missing: %v", boxMissing.recorded())
		}
	}

	// Verified Box 12 writes LEDs.LED.WifiGreen:set and reads back the new brightness.
	brightness := 255
	aOK, boxOK := newWriteTestApp(t, "F5359s", nil, func(service, method string, params json.RawMessage) string {
		if service == "LEDs.LED" && method == "get" {
			return fmt.Sprintf(`{"status":{"WifiGreen":{"Brightness":%d}}}`, brightness)
		}
		if service == "LEDs.LED.WifiGreen" && method == "set" {
			var p struct{ Brightness int }
			_ = json.Unmarshal(params, &p)
			brightness = p.Brightness
			return `{"status":true}`
		}
		return `{"status":true}`
	})
	resOK := aOK.SetWifiLED(128)
	if !resOK.OK || !resOK.Sent {
		t.Fatalf("Box 12 SetWifiLED failed: %+v (calls: %v)", resOK, boxOK.recorded())
	}
	if !slices.Contains(boxOK.recorded(), `LEDs.LED.WifiGreen:set {"Brightness":128}`) {
		t.Errorf("expected WifiGreen:set call, got %v", boxOK.recorded())
	}
}

func TestSetExtenderLEDModelGating(t *testing.T) {
	mac := "02:00:00:00:02:00"
	// SuperWifi 2 (unverified) must be rejected without hitting the box.
	aSW2, boxSW2 := newWriteTestApp(t, "F5359s", []kpnbox.ExtenderDevice{{
		Key: mac, Name: "SW2-000200", ProductClass: "WE620242s",
	}}, nil)
	resSW2 := aSW2.SetExtenderLED(mac, 64)
	if resSW2.OK || resSW2.Sent || resSW2.Message != "Dimming this extender's light is not supported on this model yet." {
		t.Fatalf("SW2 res = %+v", resSW2)
	}
	if len(boxSW2.recorded()) != 0 {
		t.Fatalf("SW2 made unexpected RPCs: %v", boxSW2.recorded())
	}

	// SuperWifi 1 (verified) writes LEDs.LED.DimPin:set through execAPI and confirms.
	brightness := 255
	aSW1, boxSW1 := newWriteTestApp(t, "F5359s", []kpnbox.ExtenderDevice{{
		Key: mac, Name: "SW1-000200", ProductClass: "WE410443B-99s",
	}}, func(service, method string, params json.RawMessage) string {
		if service == "Devices.Device."+mac+".SSW" && method == "execAPI" {
			var req struct {
				Service    string          `json:"service"`
				Method     string          `json:"method"`
				Parameters json.RawMessage `json:"parameters"`
			}
			_ = json.Unmarshal(params, &req)
			switch req.Service + ":" + req.Method {
			case "LEDs.LED:get":
				return fmt.Sprintf(`{"status":{"DimPin":{"Brightness":%d}}}`, brightness)
			case "LEDs.LED.DimPin:set":
				var p struct{ Brightness int }
				_ = json.Unmarshal(req.Parameters, &p)
				brightness = p.Brightness
				return `{"status":true}`
			}
		}
		return `{"status":true}`
	})
	resSW1 := aSW1.SetExtenderLED(mac, 64)
	if !resSW1.OK || !resSW1.Sent {
		t.Fatalf("SW1 SetExtenderLED failed: %+v (calls: %v)", resSW1, boxSW1.recorded())
	}
}

func TestSetMainWifiDynamicTargets(t *testing.T) {
	// Tri-band discovery (including 6 GHz) sends all 3 radios and 3 main VAPs, ignoring vap2g0ext.
	vapUp := "Down"
	aTri, boxTri := newWriteTestApp(t, "BoxV14", nil, func(service, method string, params json.RawMessage) string {
		if service == "NeMo.Intf.lan" && method == "getMIBs" {
			var p struct{ Mibs string }
			_ = json.Unmarshal(params, &p)
			if p.Mibs == "wlanradio" {
				return `{"status":{"wlanradio":{"rad6g0":{},"rad5g0":{},"rad2g0":{}}}}`
			}
			return fmt.Sprintf(`{"status":{"wlanvap":{
				"vap2g0priv":{"VAPStatus":%q},
				"vap5g0priv":{"VAPStatus":%q},
				"vap6g0priv":{"VAPStatus":%q},
				"vap2g0ext":{"VAPStatus":"Down"}
			}}}`, vapUp, vapUp, vapUp)
		}
		if service == "NeMo.Intf.vap6g0priv" && method == "set" {
			vapUp = "Up"
		}
		return `{"status":true}`
	})
	resTri := aTri.SetMainWifi(true)
	if !resTri.OK || !resTri.Sent {
		t.Fatalf("SetMainWifi tri-band failed: %+v (calls: %v)", resTri, boxTri.recorded())
	}
	calls := boxTri.recorded()
	for _, want := range []string{
		`NMC.Wifi:set {"Enable":true}`,
		`NeMo.Intf.rad2g0:set {"Enable":true}`,
		`NeMo.Intf.rad5g0:set {"Enable":true}`,
		`NeMo.Intf.rad6g0:set {"Enable":true}`,
		`NeMo.Intf.vap2g0priv:set {"PersistentEnable":true}`,
		`NeMo.Intf.vap5g0priv:set {"PersistentEnable":true}`,
		`NeMo.Intf.vap6g0priv:set {"PersistentEnable":true}`,
	} {
		if !slices.Contains(calls, want) {
			t.Errorf("missing expected call %q in %v", want, calls)
		}
	}

	// Empty radios fail closed before any write.
	aEmpty, boxEmpty := newWriteTestApp(t, "BoxV14", nil, func(service, method string, params json.RawMessage) string {
		if service == "NeMo.Intf.lan" && method == "getMIBs" {
			return `{"status":{"wlanradio":{},"wlanvap":{}}}`
		}
		return `{"status":true}`
	})
	resEmpty := aEmpty.SetMainWifi(true)
	if resEmpty.OK || resEmpty.Sent {
		t.Fatalf("empty radios must fail closed: %+v", resEmpty)
	}
	for _, c := range boxEmpty.recorded() {
		if strings.Contains(c, ":set") {
			t.Fatalf("unexpected write when radios are empty: %v", boxEmpty.recorded())
		}
	}
}
