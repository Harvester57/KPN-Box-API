package main

import (
	"context"
	"encoding/json"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"kpnbox-desktop/internal/kpnbox"
	"kpnbox-desktop/internal/sysbus"
)

// stateBox is a tiny stateful box: LEDs, ping, UPnP and port forwards.
type stateBox struct {
	led      map[string]int
	extLED   map[string]int
	ping     kpnbox.RespondToPing
	upnp     bool
	forwards map[string]kpnbox.PortForward
	failSet  string // "Service:method" that answers an error
	writes   []string
}

func newStateBox() *stateBox {
	return &stateBox{
		led:    map[string]int{"WifiGreen": 255, "PowerGreen": 255},
		extLED: map[string]int{"DimPin": 255, "Root": 255},
		ping:   kpnbox.RespondToPing{EnableIPv4: true, EnableIPv6: true},
		upnp:   true,
		forwards: map[string]kpnbox.PortForward{
			"webui_Plex":    {ID: "webui_Plex", Origin: "webui", ExternalPort: "32402", Status: "Enabled", Enable: true},
			"webui_Traccar": {ID: "webui_Traccar", Origin: "webui", ExternalPort: "5171", Status: "Enabled", Enable: true},
		},
	}
}

func (b *stateBox) answer(v any) (sysbus.Result, error) {
	raw, _ := json.Marshal(map[string]any{"status": v})
	return sysbus.ParseEnvelope("x", "y", raw)
}

func ledsOf(m map[string]int) map[string]kpnbox.LED {
	out := map[string]kpnbox.LED{}
	for k, v := range m {
		out[k] = kpnbox.LED{Brightness: v}
	}
	return out
}

func (b *stateBox) Call(_ context.Context, service, method string, params any) (sysbus.Result, error) {
	key := service + ":" + method
	p, _ := params.(map[string]any)
	if method != "get" && method[:3] != "get" {
		b.writes = append(b.writes, key)
		if key == b.failSet {
			return sysbus.ParseEnvelope(service, method,
				[]byte(`{"status":null,"errors":[{"error":196630,"description":"Function execution failed","info":"x"}]}`))
		}
	}
	switch key {
	case "LEDs.LED:get":
		return b.answer(ledsOf(b.led))
	case "LEDs.LED.WifiGreen:set":
		b.led["WifiGreen"] = p["Brightness"].(int)
	case "Firewall:getRespondToPing":
		return b.answer(b.ping)
	case "Firewall:setRespondToPing":
		se := p["service_enable"].(map[string]any)
		b.ping = kpnbox.RespondToPing{EnableIPv4: se["enableIPv4"].(bool), EnableIPv6: se["enableIPv6"].(bool)}
	case "Firewall:get":
		return b.answer(map[string]any{"UpnpPortForwardingEnable": b.upnp, "UpnpPortForwardingStatus": b.upnp})
	case "Firewall:set":
		b.upnp = p["UpnpPortForwardingEnable"].(bool)
	case "Firewall:getPortForwarding":
		if p["origin"] == "upnp" {
			return b.answer(map[string]any{})
		}
		return b.answer(b.forwards)
	case "Firewall:enablePortForwarding":
		r := b.forwards[p["id"].(string)]
		r.Enable = p["enable"].(bool)
		r.Status = map[bool]string{true: "Enabled", false: "Disabled"}[r.Enable]
		b.forwards[r.ID] = r
	default:
		return sysbus.Result{}, &sysbus.RPCError{Service: service, Method: method, Code: sysbus.CodeNotFound}
	}
	return b.answer(true)
}

func (b *stateBox) CallExtender(_ context.Context, _ string, service, method string, params any) (sysbus.Result, error) {
	p, _ := params.(map[string]any)
	switch service + ":" + method {
	case "LEDs.LED:get":
		return b.answer(ledsOf(b.extLED))
	case "LEDs.LED.DimPin:set":
		b.writes = append(b.writes, "ext:LEDs.LED.DimPin:set")
		b.extLED["DimPin"] = p["Brightness"].(int)
		return b.answer(true)
	}
	return sysbus.Result{}, &sysbus.RPCError{Service: service, Method: method, Code: sysbus.CodeNotFound}
}

func fast(tg toggle) toggle {
	tg.settle, tg.hold = 200*time.Millisecond, 0
	return tg
}

func TestCyclesRestoreEverything(t *testing.T) {
	for _, args := range [][]string{{"led"}, {"extled"}, {"ping"}, {"upnp"}, {"forward", "webui_Traccar"}} {
		t.Run(args[0], func(t *testing.T) {
			b := newStateBox()
			initial := newStateBox()
			tg, err := toggleFor(args, "02:00:00:00:02:00")
			if err != nil {
				t.Fatal(err)
			}
			if err := cycle(context.Background(), b, fast(tg), filepath.Join(t.TempDir(), "s.json")); err != nil {
				t.Fatal(err)
			}
			if len(b.writes) != 2 {
				t.Errorf("want one test write and one restore, got %v", b.writes)
			}
			b.writes, initial.writes = nil, nil
			if !reflect.DeepEqual(b, initial) {
				t.Errorf("box not restored:\n%+v\nwant\n%+v", b, initial)
			}
		})
	}
}

func TestRestoreRunsWhenTestWriteFails(t *testing.T) {
	b := newStateBox()
	b.failSet = "Firewall:enablePortForwarding"
	tg, _ := toggleFor([]string{"forward", "webui_Plex"}, "")
	err := cycle(context.Background(), b, fast(tg), filepath.Join(t.TempDir(), "s.json"))
	if err == nil {
		t.Fatal("a failed write must be reported")
	}
	if len(b.writes) != 2 || b.writes[1] != "Firewall:enablePortForwarding" {
		t.Fatalf("restore must still be attempted: %v", b.writes)
	}
}

func TestUnknownForwardRefused(t *testing.T) {
	b := newStateBox()
	tg, _ := toggleFor([]string{"forward", "webui_Nope"}, "")
	if err := cycle(context.Background(), b, fast(tg), filepath.Join(t.TempDir(), "s.json")); err == nil || len(b.writes) != 0 {
		t.Fatalf("err %v writes %v: nothing may be written for an unknown rule", err, b.writes)
	}
}
