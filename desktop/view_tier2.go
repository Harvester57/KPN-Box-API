package main

import (
	"cmp"
	"net/netip"
	"slices"
	"strings"
	"time"

	"kpnbox-desktop/internal/kpnbox"
	"kpnbox-desktop/internal/poller"
)

// LiveView carries WAN throughput and memory.
type LiveView struct {
	UpdatedAt string     `json:"updatedAt"`
	Error     string     `json:"error"`
	HasRate   bool       `json:"hasRate"`
	RxBps     float64    `json:"rxBps"`
	TxBps     float64    `json:"txBps"`
	RxTotal   uint64     `json:"rxTotal"` // bytes since the WAN interface came up
	TxTotal   uint64     `json:"txTotal"`
	Series    SeriesView `json:"series"`
	Memory    MemoryView `json:"memory"`
}

// SeriesView is columnar chart data: times in Unix seconds, rates in bit/s,
// null where polling paused.
type SeriesView struct {
	T  []float64  `json:"t"`
	Rx []*float64 `json:"rx"`
	Tx []*float64 `json:"tx"`
}

// MemoryView is the gateway RAM reading in kB.
type MemoryView struct {
	Available   bool    `json:"available"`
	TotalKB     int64   `json:"totalKB"`
	UsedKB      int64   `json:"usedKB"`
	CacheKB     int64   `json:"cacheKB"`
	FreeKB      int64   `json:"freeKB"`
	UsedPercent float64 `json:"usedPercent"`
	Error       string  `json:"error"`
}

func newLiveView(l kpnbox.Live, errMsg string, points []poller.RatePoint, cur poller.RatePoint, hasCur bool, rx, tx uint64) LiveView {
	at := l.At
	if at.IsZero() {
		at = time.Now()
	}
	v := LiveView{
		UpdatedAt: at.UTC().Format(time.RFC3339),
		Error:     errMsg,
		HasRate:   hasCur && errMsg == "",
		RxBps:     cur.Rx,
		TxBps:     cur.Tx,
		RxTotal:   rx,
		TxTotal:   tx,
		Series:    SeriesView{T: []float64{}, Rx: []*float64{}, Tx: []*float64{}},
	}
	for _, p := range points {
		v.Series.T = append(v.Series.T, float64(p.At.UnixMilli())/1000)
		if p.Gap {
			v.Series.Rx = append(v.Series.Rx, nil)
			v.Series.Tx = append(v.Series.Tx, nil)
			continue
		}
		rxv, txv := p.Rx, p.Tx
		v.Series.Rx = append(v.Series.Rx, &rxv)
		v.Series.Tx = append(v.Series.Tx, &txv)
	}
	if errMsg == "" {
		if l.MemoryErr != nil {
			v.Memory.Error = errorText(l.MemoryErr)
		} else if m := l.Memory; m.Total > 0 {
			used := m.Total - m.Free - m.Buffered - m.Cached
			v.Memory = MemoryView{
				Available:   true,
				TotalKB:     m.Total,
				UsedKB:      max(used, 0),
				CacheKB:     m.Buffered + m.Cached,
				FreeKB:      m.Free,
				UsedPercent: m.UsedPercent(),
			}
		}
	}
	return v
}

// InventoryView carries clients, DHCP and uptime.
type InventoryView struct {
	UpdatedAt string            `json:"updatedAt"`
	Error     string            `json:"error"`
	Warnings  []string          `json:"warnings"`
	Uptime    int64             `json:"uptime"` // seconds, as of UpdatedAt; 0 if unknown
	Summary   DeviceSummary     `json:"summary"`
	Devices   []DeviceView      `json:"devices"`
	Leases    []LeaseView       `json:"leases"`
	Static    []StaticLeaseView `json:"static"`
}

// DeviceSummary counts clients for the dashboard.
type DeviceSummary struct {
	Total       int `json:"total"`
	Active      int `json:"active"`
	Wireless    int `json:"wireless"`
	Wired       int `json:"wired"`
	ViaExtender int `json:"viaExtender"`
}

// DeviceView is one client. Wireless metrics are filled only while it is active,
// because the box keeps the last values of disconnected devices.
type DeviceView struct {
	MAC       string   `json:"mac"`
	Name      string   `json:"name"`
	Type      string   `json:"type"`
	Vendor    string   `json:"vendor"`
	Active    bool     `json:"active"`
	Medium    string   `json:"medium"` // wifi, ethernet or unknown
	Via       string   `json:"via"`    // gateway or extender
	ViaName   string   `json:"viaName"`
	Port      string   `json:"port"` // "LAN 1".."LAN 4" for wired clients on the gateway
	Band      string   `json:"band"`
	Standard  string   `json:"standard"`
	Signal    int      `json:"signal"`   // dBm, 0 when unknown
	DownKbps  float64  `json:"downKbps"` // negotiated link rate, box to device
	UpKbps    float64  `json:"upKbps"`
	IPv4      string   `json:"ipv4"`
	IPv4From  string   `json:"ipv4From"`
	IPv6      []string `json:"ipv6"`
	Reserved  bool     `json:"reserved"`
	FirstSeen string   `json:"firstSeen"`
	LastSeen  string   `json:"lastSeen"`
}

// LeaseView is one DHCP lease.
type LeaseView struct {
	MAC       string `json:"mac"`
	IP        string `json:"ip"`
	Name      string `json:"name"`
	Pool      string `json:"pool"` // Home or Guest
	Active    bool   `json:"active"`
	Reserved  bool   `json:"reserved"`
	Remaining int64  `json:"remaining"` // seconds as of UpdatedAt
	LeaseTime int64  `json:"leaseTime"`
}

// StaticLeaseView is one reserved address.
type StaticLeaseView struct {
	MAC  string `json:"mac"`
	IP   string `json:"ip"`
	Name string `json:"name"`
}

var ethPorts = map[string]string{"ETH0": "LAN 1", "ETH1": "LAN 2", "ETH2": "LAN 3", "ETH3": "LAN 4"}

// newInventoryView reshapes an inventory. extenderPorts maps the gateway port
// each extender hangs off (e.g. ETH1) to its model name.
func newInventoryView(inv kpnbox.Inventory, extenderPorts map[string]string, errMsg string) InventoryView {
	v := InventoryView{
		UpdatedAt: inv.At.UTC().Format(time.RFC3339),
		Error:     errMsg,
		Warnings:  []string{},
		Devices:   []DeviceView{},
		Leases:    []LeaseView{},
		Static:    []StaticLeaseView{},
	}
	if inv.DeviceErr == nil {
		v.Uptime = inv.Device.UpTime
	} else if inv.Device.ProductClass != "" || inv.Devices != nil {
		v.Warnings = append(v.Warnings, "Uptime: "+errorText(inv.DeviceErr))
	}
	if inv.SkippedDevices > 0 {
		v.Warnings = append(v.Warnings, "Some device entries could not be read.")
	}

	static := map[string]string{}
	for _, s := range inv.Static {
		static[kpnbox.NormalizeMAC(s.MACAddress)] = s.IPAddress
	}
	names := map[string]string{}

	for _, d := range inv.Devices {
		if !d.IsClient() {
			continue
		}
		mac := kpnbox.NormalizeMAC(cmp.Or(d.PhysAddress, d.Key))
		names[mac] = d.Name
		dv := DeviceView{
			MAC:       mac,
			Name:      cmp.Or(d.Name, mac),
			Type:      d.DeviceType,
			Vendor:    d.MACVendor,
			Active:    d.Active,
			Medium:    "unknown",
			Via:       "gateway",
			IPv4:      d.IPAddress,
			IPv4From:  d.IPAddressSource,
			IPv6:      nonNil(d.GlobalIPv6()),
			FirstSeen: d.FirstSeen,
			LastSeen:  d.LastConnection,
		}
		if dv.IPv4 != "" && strings.Contains(dv.IPv4, ":") {
			// The box sometimes reports an IPv6 address in IPAddress.
			dv.IPv4 = ""
		}
		_, dv.Reserved = static[mac]
		switch {
		case d.Wireless():
			dv.Medium = "wifi"
		case d.HasTag("eth"):
			dv.Medium = "ethernet"
		}
		if model, ok := extenderPorts[d.Layer2Interface]; ok {
			dv.Via, dv.ViaName = "extender", model
		} else if dv.Medium == "ethernet" {
			dv.Port = ethPorts[d.Layer2Interface]
		}
		if d.Active && dv.Medium == "wifi" {
			dv.Band = bandLabel(d.OperatingFrequencyBand)
			dv.Standard = d.OperatingStandard
			dv.Signal = int(d.SignalStrength)
			dv.DownKbps = d.LastDataDownlinkRate
			dv.UpKbps = d.LastDataUplinkRate
		}
		v.Devices = append(v.Devices, dv)

		v.Summary.Total++
		if d.Active {
			v.Summary.Active++
			switch dv.Medium {
			case "wifi":
				v.Summary.Wireless++
			case "ethernet":
				v.Summary.Wired++
			}
			if dv.Via == "extender" {
				v.Summary.ViaExtender++
			}
		}
	}
	slices.SortStableFunc(v.Devices, func(x, y DeviceView) int {
		if x.Active != y.Active {
			if x.Active {
				return -1
			}
			return 1
		}
		return cmp.Compare(strings.ToLower(x.Name), strings.ToLower(y.Name))
	})

	if inv.LeasesErr != nil {
		v.Warnings = append(v.Warnings, "DHCP leases: "+errorText(inv.LeasesErr))
	}
	addLeases := func(pool string, leases []kpnbox.Lease) {
		for _, l := range leases {
			mac := kpnbox.NormalizeMAC(l.MACAddress)
			v.Leases = append(v.Leases, LeaseView{
				MAC:       mac,
				IP:        l.IPAddress,
				Name:      cmp.Or(names[mac], l.FriendlyName),
				Pool:      pool,
				Active:    l.Active,
				Reserved:  l.Reserved,
				Remaining: l.LeaseTimeRemaining,
				LeaseTime: l.LeaseTime,
			})
		}
	}
	addLeases("Home", inv.HomeLeases)
	addLeases("Guest", inv.GuestLeases)
	slices.SortStableFunc(v.Leases, func(x, y LeaseView) int { return compareIP(x.IP, y.IP) })

	if inv.StaticErr != nil {
		v.Warnings = append(v.Warnings, "Reserved addresses: "+errorText(inv.StaticErr))
	}
	for _, s := range inv.Static {
		mac := kpnbox.NormalizeMAC(s.MACAddress)
		v.Static = append(v.Static, StaticLeaseView{MAC: mac, IP: s.IPAddress, Name: names[mac]})
	}
	slices.SortStableFunc(v.Static, func(x, y StaticLeaseView) int { return compareIP(x.IP, y.IP) })
	return v
}

func bandLabel(b string) string {
	b = strings.TrimSpace(b)
	if strings.HasSuffix(b, "GHz") && !strings.HasSuffix(b, " GHz") {
		return strings.TrimSuffix(b, "GHz") + " GHz"
	}
	return b
}

func compareIP(a, b string) int {
	pa, ea := netip.ParseAddr(a)
	pb, eb := netip.ParseAddr(b)
	switch {
	case ea == nil && eb == nil:
		return pa.Compare(pb)
	case ea == nil:
		return -1
	case eb == nil:
		return 1
	}
	return cmp.Compare(a, b)
}
