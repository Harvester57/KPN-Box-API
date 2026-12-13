package kpnbox

import (
	"context"
	"slices"
	"strings"
)

// Firewall is Firewall:get.
type Firewall struct {
	Status                   string
	AdvancedLevel            string
	AdvancedIPv6Level        string
	UpnpPortForwardingEnable bool
	UpnpPortForwardingStatus bool
}

// PortForward is one entry of Firewall:getPortForwarding.
type PortForward struct {
	ID                    string `json:"Id"`
	Origin                string
	Description           string
	Status                string
	SourceInterface       string
	Protocol              string // "6" TCP, "17" UDP, "6,17" both
	ExternalPort          string
	InternalPort          string
	SourcePrefix          string
	DestinationIPAddress  string
	DestinationMACAddress string
	LeaseDuration         int64
	HairpinNAT            bool
	SymmetricSNAT         bool
	UPnPV1Compat          bool
	Enable                bool
}

// Pinhole is one entry of Firewall:getPinhole (IPv6 inbound rule).
type Pinhole struct {
	ID                    string `json:"Id"`
	Origin                string
	Description           string
	Status                string
	SourceInterface       string
	Protocol              string
	IPVersion             int
	SourcePort            string
	DestinationPort       string
	SourcePrefix          string
	DestinationIPAddress  string
	DestinationMACAddress string
	Enable                bool
}

// DMZ is one entry of Firewall:getDMZ, keyed by origin (usually "webui").
type DMZ struct {
	ID                   string `json:"-"`
	SourceInterface      string
	DestinationIPAddress string
	SourcePrefix         string
	Status               string
	Enable               bool
}

// RespondToPing is Firewall:getRespondToPing for one source interface.
type RespondToPing struct {
	EnableIPv4 bool `json:"enableIPv4"`
	EnableIPv6 bool `json:"enableIPv6"`
}

// ProtocolLabel names a protocol list the way the WebUI does.
func ProtocolLabel(p string) string {
	switch p {
	case "6":
		return "TCP"
	case "17":
		return "UDP"
	case "6,17", "17,6":
		return "TCP/UDP"
	}
	return p
}

// GetFirewall reads Firewall:get.
func GetFirewall(ctx context.Context, c Caller) (Firewall, error) {
	return call[Firewall](ctx, c, "Firewall", "get", map[string]any{})
}

// GetPortForwards reads the IPv4 port forwards created by origin ("webui" or "upnp").
func GetPortForwards(ctx context.Context, c Caller, origin string) ([]PortForward, error) {
	m, err := call[map[string]PortForward](ctx, c, "Firewall", "getPortForwarding", map[string]any{"origin": origin})
	if err != nil {
		return nil, err
	}
	out := make([]PortForward, 0, len(m))
	for id, r := range m {
		if r.ID == "" {
			r.ID = id
		}
		out = append(out, r)
	}
	slices.SortFunc(out, func(a, b PortForward) int { return strings.Compare(a.ID, b.ID) })
	return out, nil
}

// GetPinholes reads the IPv6 inbound rules.
func GetPinholes(ctx context.Context, c Caller) ([]Pinhole, error) {
	m, err := call[map[string]Pinhole](ctx, c, "Firewall", "getPinhole", map[string]any{})
	if err != nil {
		return nil, err
	}
	out := make([]Pinhole, 0, len(m))
	for id, r := range m {
		if r.ID == "" {
			r.ID = id
		}
		out = append(out, r)
	}
	slices.SortFunc(out, func(a, b Pinhole) int { return strings.Compare(a.ID, b.ID) })
	return out, nil
}

// GetDMZ reads the DMZ entries.
func GetDMZ(ctx context.Context, c Caller) ([]DMZ, error) {
	m, err := call[map[string]DMZ](ctx, c, "Firewall", "getDMZ", map[string]any{})
	if err != nil {
		return nil, err
	}
	out := make([]DMZ, 0, len(m))
	for id, d := range m {
		d.ID = id
		out = append(out, d)
	}
	slices.SortFunc(out, func(a, b DMZ) int { return strings.Compare(a.ID, b.ID) })
	return out, nil
}

// GetRespondToPing reads whether the box answers pings on the WAN ("data").
func GetRespondToPing(ctx context.Context, c Caller) (RespondToPing, error) {
	return call[RespondToPing](ctx, c, "Firewall", "getRespondToPing", map[string]any{"sourceInterface": "data"})
}
