package kpnbox

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"kpnbox-desktop/internal/sysbus"
)

// recorder records calls and answers {"status":true}, or an error for listed keys.
type recorder struct {
	calls []string
	fail  map[string]string // "Service:method" -> envelope
}

func (r *recorder) Call(_ context.Context, service, method string, params any) (sysbus.Result, error) {
	p, _ := json.Marshal(params)
	r.calls = append(r.calls, service+":"+method+" "+string(p))
	if env, ok := r.fail[service+":"+method]; ok {
		return sysbus.ParseEnvelope(service, method, []byte(env))
	}
	return sysbus.ParseEnvelope(service, method, []byte(`{"status":true}`))
}

func (r *recorder) CallExtender(ctx context.Context, mac, service, method string, params any) (sysbus.Result, error) {
	return r.Call(ctx, "ext("+mac+")."+service, method, params)
}

func TestWritePayloadsMatchWebUI(t *testing.T) {
	ctx := context.Background()
	r := &recorder{}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(SetWifiLED(ctx, r, 128))
	must(SetExtenderLED(ctx, r, "02:00:00:00:02:00", 0))
	must(SetRespondToPing(ctx, r, RespondToPing{EnableIPv4: false, EnableIPv6: true}))
	must(SetUPnP(ctx, r, false))
	must(EnablePortForward(ctx, r, "webui_Plex", false))
	must(SetGuestWifi(ctx, r, true))
	must(Reboot(ctx, r))
	want := []string{
		`LEDs.LED.WifiGreen:set {"Brightness":128}`,
		`ext(02:00:00:00:02:00).LEDs.LED.DimPin:set {"Brightness":0}`,
		`Firewall:setRespondToPing {"service_enable":{"enableIPv4":false,"enableIPv6":true},"sourceInterface":"data"}`,
		`Firewall:set {"UpnpPortForwardingEnable":false}`,
		`Firewall:enablePortForwarding {"enable":false,"id":"webui_Plex","origin":"webui"}`,
		`NeMo.Intf.lan:setWLANConfig {"mibs":{"penable":{"vap2g0guest":{"Enable":true,"PersistentEnable":true,"Status":true},"vap5g0guest":{"Enable":true,"PersistentEnable":true,"Status":true}}}}`,
		`NMC:reboot {"reason":"KPN Box Desktop"}`,
	}
	if !slices.Equal(r.calls, want) {
		t.Fatalf("calls:\n%v\nwant:\n%v", r.calls, want)
	}
	if err := SetWifiLED(ctx, r, 256); err == nil {
		t.Fatal("brightness 256 accepted")
	}
}

func TestMainWifiSequence(t *testing.T) {
	ctx := context.Background()
	off := &recorder{}
	if err := SetMainWifi(ctx, off, false); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(off.calls, []string{
		`NMC.Wifi:set {"Enable":false}`, `NeMo.Intf.rad2g0:set {"Enable":false}`, `NeMo.Intf.rad5g0:set {"Enable":false}`,
	}) {
		t.Fatalf("off = %v", off.calls)
	}
	on := &recorder{}
	if err := SetMainWifi(ctx, on, true); err != nil {
		t.Fatal(err)
	}
	if len(on.calls) != 5 || on.calls[3] != `NeMo.Intf.vap2g0priv:set {"PersistentEnable":true}` {
		t.Fatalf("on = %v", on.calls)
	}

	// A failed step stops the chain and says which step it was.
	half := &recorder{fail: map[string]string{"NeMo.Intf.rad5g0:set": `{"status":null,"errors":[{"error":196630,"description":"Function execution failed","info":"set"}]}`}}
	err := SetMainWifi(ctx, half, true)
	if err == nil || len(half.calls) != 3 || !errors.Is(err, sysbus.ErrExecFailed) {
		t.Fatalf("err = %v, calls = %v", err, half.calls)
	}
}

func TestDeniedWriteIsNotASessionError(t *testing.T) {
	r := &recorder{fail: map[string]string{"Firewall:set": `{"status":null,"errors":[{"error":13,"description":"Permission denied","info":"set"}]}`}}
	err := SetUPnP(context.Background(), r, false)
	if !errors.Is(err, ErrDenied) || errors.Is(err, sysbus.ErrPermission) {
		t.Fatalf("err = %v: must be ErrDenied and not ErrPermission", err)
	}
}

func TestWaitFor(t *testing.T) {
	n := 0
	done, state, err := WaitFor(context.Background(), time.Second, 10*time.Millisecond, func(context.Context) (bool, string, error) {
		n++
		return n == 3, "n", nil
	})
	if !done || state != "n" || err != nil || n != 3 {
		t.Fatalf("done %v state %q err %v n %d", done, state, err, n)
	}
	done, _, _ = WaitFor(context.Background(), 30*time.Millisecond, 10*time.Millisecond, func(context.Context) (bool, string, error) {
		return false, "", nil
	})
	if done {
		t.Fatal("must time out")
	}
}
