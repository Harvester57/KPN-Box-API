package kpnbox

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// ClientExpression is the Devices:get filter the WebUI uses for its device
// list. It still lets extenders and UPnP root entries through; use
// Device.IsClient to keep only end devices.
const ClientExpression = "not interface and not self and not voice"

// IPAddr is one entry of a device's IPv4Address or IPv6Address list.
type IPAddr struct {
	Address       string
	Status        string
	Scope         string
	AddressSource string
}

// addrList decodes an address array and tolerates the box sending a string or
// null instead, so one odd entry cannot fail the whole device list.
type addrList []IPAddr

func (a *addrList) UnmarshalJSON(b []byte) error {
	if t := bytes.TrimSpace(b); len(t) == 0 || t[0] != '[' {
		*a = nil
		return nil
	}
	var v []IPAddr
	if err := json.Unmarshal(b, &v); err != nil {
		*a = nil
		//nolint:nilerr // one malformed address entry falls back to nil.
		return nil
	}
	*a = v
	return nil
}

// Device is one entry of Devices:get. Wireless fields (signal, rates, band)
// keep their last values after a device disconnects; only trust them while
// Active is true.
type Device struct {
	Key                    string
	Name                   string
	DeviceType             string
	Tags                   string
	Active                 bool
	PhysAddress            string
	Layer2Interface        string
	InterfaceName          string
	IPAddress              string
	IPAddressSource        string
	IPv4Address            addrList
	IPv6Address            addrList
	MACVendor              string
	FirstSeen              string
	LastConnection         string
	SignalStrength         float64 // dBm
	LastDataDownlinkRate   float64 // kbit/s, box to device
	LastDataUplinkRate     float64 // kbit/s, device to box
	OperatingFrequencyBand string
	OperatingStandard      string
}

// HasTag reports whether the space-separated Tags contain tag.
func (d Device) HasTag(tag string) bool {
	for _, t := range strings.Fields(d.Tags) {
		if t == tag {
			return true
		}
	}
	return false
}

// IsClient keeps end devices and drops extenders, home-network nodes and
// logical entries such as UPnP roots.
func (d Device) IsClient() bool {
	return d.HasTag("edev") && !d.HasTag("ssw") && !d.HasTag("hnid")
}

// Wireless reports a Wi-Fi client. Clients behind a SuperWifi extender show
// the extender's wired backhaul port as Layer2Interface, so the tag decides.
func (d Device) Wireless() bool { return d.HasTag("wifi") }

// GlobalIPv6 returns the device's reachable global IPv6 addresses.
func (d Device) GlobalIPv6() []string {
	var out []string
	for _, a := range d.IPv6Address {
		if a.Scope == "global" && a.Address != "" {
			out = append(out, a.Address)
		}
	}
	return out
}

// GetDevices calls Devices:get with ClientExpression. Entries that fail to
// decode are skipped and counted in skipped.
func GetDevices(ctx context.Context, c Caller) (devices []Device, skipped int, err error) {
	res, err := c.Call(ctx, "Devices", "get", map[string]string{"expression": ClientExpression})
	if err != nil {
		return nil, 0, err
	}
	var raws []json.RawMessage
	if err := res.Decode(&raws); err != nil {
		//nolint:staticcheck // ST1005: Devices is the exact sysbus service name.
		return nil, 0, fmt.Errorf("Devices:get: %w", err)
	}
	for _, r := range raws {
		var d Device
		if json.Unmarshal(r, &d) != nil {
			skipped++
			continue
		}
		devices = append(devices, d)
	}
	return devices, skipped, nil
}

// NormalizeMAC upper-cases a MAC address so lease and device keys compare equal.
func NormalizeMAC(mac string) string {
	return strings.ToUpper(strings.TrimSpace(mac))
}
