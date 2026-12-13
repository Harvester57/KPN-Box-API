package kpnbox

import (
	"context"
	"encoding/json"
	"fmt"
)

// Lease is one DHCPv4 lease.
type Lease struct {
	ClientID           string
	IPAddress          string
	MACAddress         string
	LeaseTimeRemaining int64 // seconds; negative once expired
	LeaseTime          int64 // seconds
	Active             bool
	Reserved           bool
	FriendlyName       string
}

// StaticLease is a reserved address.
type StaticLease struct {
	IPAddress  string
	MACAddress string
}

// GetLeases calls DHCPv4.Server.Pool.<pool>:getLeases. The answer is keyed by
// rule name and then client ID (the guest pool also answers under "default"),
// so every rule is flattened into one list.
func GetLeases(ctx context.Context, c Caller, pool string) ([]Lease, error) {
	service := "DHCPv4.Server.Pool." + pool
	res, err := c.Call(ctx, service, "getLeases", nil)
	if err != nil {
		return nil, err
	}
	var rules map[string]map[string]json.RawMessage
	if err := res.Decode(&rules); err != nil {
		return nil, fmt.Errorf("%s:getLeases: %w", service, err)
	}
	var out []Lease
	for _, rule := range rules {
		for _, raw := range rule {
			var l Lease
			if json.Unmarshal(raw, &l) == nil && l.MACAddress != "" {
				out = append(out, l)
			}
		}
	}
	return out, nil
}

// GetStaticLeases calls DHCPv4.Server.Pool.<pool>:getStaticLeases.
func GetStaticLeases(ctx context.Context, c Caller, pool string) ([]StaticLease, error) {
	return call[[]StaticLease](ctx, c, "DHCPv4.Server.Pool."+pool, "getStaticLeases", nil)
}
