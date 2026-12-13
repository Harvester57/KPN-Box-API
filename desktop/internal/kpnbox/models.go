package kpnbox

import "strings"

// WANStatus is the data payload of NMC:getWANStatus (readable anonymously).
type WANStatus struct {
	LinkType            string
	LinkState           string
	MACAddress          string
	Protocol            string
	ConnectionState     string
	LastConnectionError string
	IPAddress           string
	RemoteGateway       string
	DNSServers          string
	IPv6Address         string
	IPv6DelegatedPrefix string
}

// Connected reports an established WAN session on an up link.
func (w WANStatus) Connected() bool {
	return strings.EqualFold(w.ConnectionState, "Connected") && strings.EqualFold(w.LinkState, "up")
}

// DNS splits DNSServers into IPv4 and IPv6 lists.
func (w WANStatus) DNS() (v4, v6 []string) {
	for _, s := range strings.Split(w.DNSServers, ",") {
		s = strings.TrimSpace(s)
		switch {
		case s == "":
		case strings.Contains(s, ":"):
			v6 = append(v6, s)
		default:
			v4 = append(v4, s)
		}
	}
	return v4, v6
}

// DeviceInfo is DeviceInfo:get. Anonymous callers only receive ProductClass,
// SerialNumber, SoftwareVersion, AdditionalSoftwareVersion and BaseMAC; the
// other fields stay zero until the call is made inside a session.
type DeviceInfo struct {
	Manufacturer      string
	ModelName         string
	Description       string
	ProductClass      string
	SerialNumber      string
	HardwareVersion   string
	SoftwareVersion   string
	RescueVersion     string
	UpTime            int64
	ExternalIPAddress string
	DeviceStatus      string
	NumberOfReboots   int
	BaseMAC           string
}

// LED is one entry of LEDs.LED:get.
type LED struct {
	CurrentColor string
	Brightness   int
	BlinkPeriod  int
}

// SSWInfo is the mesh-synchronization block of an extender record.
type SSWInfo struct {
	State            string
	Protocol         string
	CurrentMode      string
	SoftwareVersion  string
	Manufacturer     string
	SerialNumber     string
	ModelName        string
	UplinkType       string
	SupportedAPBands string
	LastCheckTime    string
	PairingTime      string
}

// ExtenderDevice is NMC.Devices:getDevice for a paired SuperWifi extender
// (readable anonymously).
type ExtenderDevice struct {
	Key             string
	Name            string
	DeviceType      string
	Active          bool
	IPAddress       string
	Layer2Interface string
	InterfaceName   string
	SerialNumber    string
	ProductClass    string
	FirstSeen       string
	LastConnection  string
	SSW             SSWInfo
}

// Online reports an active extender that is synchronized with the gateway.
func (e ExtenderDevice) Online() bool {
	return e.Active && strings.EqualFold(e.SSW.State, "Synced")
}

// MemoryStatus is DeviceInfo.MemoryStatus:get, in kB.
type MemoryStatus struct {
	Total    int64
	Free     int64
	Buffered int64
	Cached   int64
}

// UsedPercent excludes buffers and page cache, like `free` does.
func (m MemoryStatus) UsedPercent() float64 {
	if m.Total <= 0 {
		return 0
	}
	used := m.Total - m.Free - m.Buffered - m.Cached
	if used < 0 {
		used = 0
	}
	return float64(used) * 100 / float64(m.Total)
}

// NetDevStats is NeMo.Intf.<name>:getNetDevStats (64-bit Linux counters).
type NetDevStats struct {
	RxBytes   uint64
	TxBytes   uint64
	RxPackets uint64
	TxPackets uint64
	RxErrors  uint64
	TxErrors  uint64
	RxDropped uint64
	TxDropped uint64
}
