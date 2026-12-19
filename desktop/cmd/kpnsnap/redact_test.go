package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRedact(t *testing.T) {
	in := `{"status":{"wlanvap":{"vap5g0priv":{"SSID":"Home","Security":{"ModeEnabled":"WPA2-WPA3-Personal",
		"KeyPassPhrase":"hunter2hunter2","PreSharedKey":"abcdef0123","SAEPassphrase":"hunter2hunter2",
		"RadiusSecret":"rs-secret","WEPKey":""},"WPS":{"SelfPIN":"12345670","Enable":true}}},
		"list":[{"PINCode":"9999","Key":"vap5g0priv"}],"DimPin":{"Brightness":255},"WPSMode":"Enrollee"}}`
	out, removed, err := redact(json.RawMessage(in))
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, secret := range []string{"hunter2", "abcdef0123", "rs-secret", "12345670", "9999"} {
		if strings.Contains(s, secret) {
			t.Errorf("%q survived: %s", secret, s)
		}
	}
	for _, keep := range []string{`"SSID":"Home"`, `"ModeEnabled":"WPA2-WPA3-Personal"`, `"Key":"vap5g0priv"`,
		`"DimPin":{"Brightness":255}`, `"WPSMode":"Enrollee"`} {
		if !strings.Contains(s, keep) {
			t.Errorf("%s was lost: %s", keep, s)
		}
	}
	if len(removed) < 4 || removed[0].Key == "" {
		t.Errorf("removed = %v", removed)
	}
}

func TestIsReadOnlyMethod(t *testing.T) {
	allow := []string{"get", "getWANStatus", "getMIBs", "getDevice", "getLeases", "findSSW"}
	for _, m := range allow {
		if !isReadOnlyMethod(m) {
			t.Errorf("isReadOnlyMethod(%q) = false, want true", m)
		}
	}
	deny := []string{"", "set", "setWifi", "reboot", "execAPI", "delete", "add", "findDevice", "Get"}
	for _, m := range deny {
		if isReadOnlyMethod(m) {
			t.Errorf("isReadOnlyMethod(%q) = true, want false", m)
		}
	}
	for _, c := range unauthCalls {
		if !isReadOnlyMethod(c.Method) {
			t.Errorf("unauth call %s has non-read-only method", c.key())
		}
	}
	for _, c := range calls {
		if !isReadOnlyMethod(c.Method) {
			t.Errorf("call %s has non-read-only method", c.key())
		}
	}
}

func TestCallKey(t *testing.T) {
	c1 := call{Service: "DeviceInfo", Method: "get", Params: map[string]any{}, Unauth: true}
	if got := c1.key(); got != `unauth:DeviceInfo:get({})` {
		t.Errorf("unauth key = %q", got)
	}
	c2 := call{Service: "DeviceInfo", Method: "get", Params: map[string]any{}, Extender: true}
	if got := c2.key(); got != `ext:DeviceInfo:get({})` {
		t.Errorf("ext key = %q", got)
	}
	c3 := call{Service: "DeviceInfo", Method: "get", Params: map[string]any{}}
	if got := c3.key(); got != `DeviceInfo:get({})` {
		t.Errorf("auth key = %q", got)
	}
}

func TestAnonymizerMACs(t *testing.T) {
	a := newAnonymizer()
	in := json.RawMessage(`{
		"BaseMAC": "de:ad:be:ef:00:01",
		"UpperMAC": "DE:AD:BE:EF:00:01",
		"ClientID": "01:AA:BB:CC:DD:EE:FF",
		"ClientMAC": "aa:bb:cc:dd:ee:ff",
		"DE:AD:BE:EF:00:01": {"IPAddress": "192.168.2.23"},
		"Devices.Device.AA:BB:CC:DD:EE:FF.SSW": {"Active": true},
		"01:de:ad:be:ef:00:01": {"Lease": 3600}
	}`)
	out, err := a.anonymizeJSON(in)
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, leak := range []string{"de:ad:be:ef:00:01", "DE:AD:BE:EF:00:01", "AA:BB:CC:DD:EE:FF", "aa:bb:cc:dd:ee:ff", ":FF"} {
		if strings.Contains(s, leak) {
			t.Errorf("MAC fragment %q survived in %s", leak, s)
		}
	}
	var got map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if got["BaseMAC"] != got["UpperMAC"] {
		t.Errorf("case-insensitive MACs did not match: %v vs %v", got["BaseMAC"], got["UpperMAC"])
	}
	if got["ClientID"] != "01:"+got["ClientMAC"].(string) {
		t.Errorf("ClientID = %v, ClientMAC = %v", got["ClientID"], got["ClientMAC"])
	}
	if _, ok := got[got["BaseMAC"].(string)]; !ok {
		t.Errorf("object key MAC was not anonymized consistently: %s", s)
	}
	if _, ok := got["01:"+got["BaseMAC"].(string)]; !ok {
		t.Errorf("object key 01:<MAC> was not anonymized consistently: %s", s)
	}
	if _, ok := got["Devices.Device."+got["ClientMAC"].(string)+".SSW"]; !ok {
		t.Errorf("embedded object key MAC was not anonymized: %s", s)
	}
}

func TestAnonymizerMACRollover(t *testing.T) {
	a := newAnonymizer()
	var last string
	for i := 1; i <= 256; i++ {
		mac := strings.ToUpper(
			string([]byte{
				"0123456789ABCDEF"[(i>>12)&0xf], "0123456789ABCDEF"[(i>>8)&0xf], ':',
				"0123456789ABCDEF"[(i>>4)&0xf], "0123456789ABCDEF"[i&0xf], ':',
				'1', '1', ':', '2', '2', ':', '3', '3', ':', '4', '4',
			}),
		)
		last = a.anonymizeString(mac)
	}
	if last != "02:00:00:00:01:00" {
		t.Errorf("256th MAC = %q, want 02:00:00:00:01:00", last)
	}
}

func TestAnonymizerIPv4(t *testing.T) {
	a := newAnonymizer()
	in := json.RawMessage(`{
		"ExternalIPAddress": "93.184.216.34",
		"RemoteGateway": "93.184.216.1",
		"Subnet": "93.184.216.34/24",
		"DNSServers": "1.1.1.1,8.8.8.8",
		"LAN": "192.168.2.254",
		"Corp": "10.0.0.1",
		"Private172": "172.16.5.4",
		"Private172End": "172.31.255.1",
		"NotPrivate172": "172.32.0.1",
		"Loopback": "127.0.0.1",
		"LinkLocal": "169.254.10.20",
		"CGNAT": "100.64.12.34",
		"Multicast": "239.255.255.250",
		"Unspecified": "0.0.0.0",
		"Broadcast": "255.255.255.255",
		"Timestamp": "2026-08-22T09:17:56Z",
		"Firmware": "V12.C.26.04.02",
		"SWFirmware": "SW1.C.24.05.03",
		"OID": "1.2.3.4.5"
	}`)
	out, err := a.anonymizeJSON(in)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]string
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if got["DNSServers"] != "203.0.113.1,203.0.113.2" {
		t.Errorf("DNSServers = %q", got["DNSServers"])
	}
	if got["ExternalIPAddress"] != "203.0.113.3" {
		t.Errorf("ExternalIPAddress = %q", got["ExternalIPAddress"])
	}
	if got["Subnet"] != "203.0.113.3/24" {
		t.Errorf("Subnet = %q", got["Subnet"])
	}
	if got["NotPrivate172"] != "203.0.113.4" {
		t.Errorf("NotPrivate172 = %q", got["NotPrivate172"])
	}
	if got["RemoteGateway"] != "203.0.113.5" {
		t.Errorf("RemoteGateway = %q", got["RemoteGateway"])
	}
	preserved := map[string]string{
		"LAN":           "192.168.2.254",
		"Corp":          "10.0.0.1",
		"Private172":    "172.16.5.4",
		"Private172End": "172.31.255.1",
		"Loopback":      "127.0.0.1",
		"LinkLocal":     "169.254.10.20",
		"CGNAT":         "100.64.12.34",
		"Multicast":     "239.255.255.250",
		"Unspecified":   "0.0.0.0",
		"Broadcast":     "255.255.255.255",
		"Timestamp":     "2026-08-22T09:17:56Z",
		"Firmware":      "V12.C.26.04.02",
		"SWFirmware":    "SW1.C.24.05.03",
		"OID":           "1.2.3.4.5",
	}
	for k, want := range preserved {
		if got[k] != want {
			t.Errorf("%s = %q, want %q", k, got[k], want)
		}
	}
}

func TestAnonymizerIPv6(t *testing.T) {
	a := newAnonymizer()
	in := json.RawMessage(`{
		"IPv6DelegatedPrefix": "2606:2800:220::/48",
		"IPv6Address": "2606:2800:220::1",
		"IPv6Full": "2606:2800:220:0000:0000:0000:0000:0001",
		"DNSServers": "2606:4700:4700::53,2606:4700:4700::54",
		"LinkLocal": "fe80::200:ff:fe00:1",
		"LinkLocalTwoDigit": "fe80::12:34:56:78:9a:bc",
		"ULA1": "fc00::1",
		"ULA2": "fd12:3456:789a::1",
		"Loopback": "::1",
		"Unspecified": "::",
		"Multicast": "ff02::1",
		"Mapped": "::ffff:192.168.1.1",
		"Timestamp": "2026-08-22T09:17:56Z"
	}`)
	out, err := a.anonymizeJSON(in)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]string
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if got["DNSServers"] != "2001:db8::1,2001:db8::2" {
		t.Errorf("DNSServers = %q", got["DNSServers"])
	}
	if got["IPv6Address"] != "2001:db8::3" {
		t.Errorf("IPv6Address = %q", got["IPv6Address"])
	}
	if got["IPv6DelegatedPrefix"] != "2001:db8::4/48" {
		t.Errorf("IPv6DelegatedPrefix = %q", got["IPv6DelegatedPrefix"])
	}
	if got["IPv6Full"] != "2001:db8::3" {
		t.Errorf("IPv6Full = %q, want canonical match 2001:db8::3", got["IPv6Full"])
	}
	preserved := map[string]string{
		"LinkLocal":         "fe80::200:ff:fe00:1",
		"LinkLocalTwoDigit": "fe80::12:34:56:78:9a:bc",
		"ULA1":              "fc00::1",
		"ULA2":              "fd12:3456:789a::1",
		"Loopback":          "::1",
		"Unspecified":       "::",
		"Multicast":         "ff02::1",
		"Mapped":            "::ffff:192.168.1.1",
		"Timestamp":         "2026-08-22T09:17:56Z",
	}
	for k, want := range preserved {
		if got[k] != want {
			t.Errorf("%s = %q, want %q", k, got[k], want)
		}
	}
}

func TestAnonymizerIdentifiersAndMetadata(t *testing.T) {
	a := newAnonymizer()
	in := json.RawMessage(`{
		"SerialNumber": "LK234567890",
		"EmptySerial": "",
		"RedactedPass": "<redacted>",
		"SSID": "MyHomeWiFi",
		"FriendlyName": "Living Room TV",
		"HostName": "Example-Laptop",
		"Description": "Plex port forward",
		"ProductClass": "F5359s",
		"ModelName": "KPN Box 12",
		"SoftwareVersion": "V12.C.26.04.02",
		"AdditionalSoftwareVersion": "V12.C.26.04.02",
		"HardwareVersion": "1.0",
		"LinkType": "Ethernet",
		"Protocol": "PPPoE",
		"LinkState": "up",
		"ConnectionState": "Connected",
		"LEDs": {"PowerGreen": {"CurrentColor": "PlainGreen", "Brightness": 255}},
		"rad2g0": {"RadioStatus": "Up", "OperatingStandards": "b,g,n,ax", "OperatingFrequencyBand": "2.4GHz"},
		"vap5g0priv": {"VAPStatus": "Up", "ModeEnabled": "WPA2-WPA3-Personal"},
		"Items": [
			{"Name": "Example-Laptop"},
			{"Name": "SW1-000200"},
			{"Name": "eth0"},
			{"Name": "ETH1"},
			{"Name": "ppp_vdata"},
			{"Name": "vap5g0priv"},
			{"Name": "rad2g0"},
			{"Name": "lan"},
			{"Name": "brguest"},
			{"Name": "guest"},
			{"Name": "data"},
			{"Name": "voip"},
			{"Name": "iptv"},
			{"Name": "lo"},
			{"Name": "default"},
			{"Name": "wl0"},
			{"Name": "ath0"},
			{"Name": "wifi0"},
			{"Name": "bridge0"},
			{"Name": "Edit Name"},
			{"Name": "Edit Type"},
			{"Name": ""}
		]
	}`)
	out, err := a.anonymizeJSON(in)
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, secret := range []string{"LK234567890", "MyHomeWiFi", "Living Room TV", "Example-Laptop", "Plex port forward", "SW1-000200"} {
		if strings.Contains(s, secret) {
			t.Errorf("identifier %q survived: %s", secret, s)
		}
	}
	var got map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if got["SerialNumber"] != "serial-1" {
		t.Errorf("SerialNumber = %v", got["SerialNumber"])
	}
	if got["SSID"] != "ssid-1" {
		t.Errorf("SSID = %v", got["SSID"])
	}
	if got["FriendlyName"] != "name-1" || got["HostName"] != "name-2" {
		t.Errorf("FriendlyName=%v HostName=%v", got["FriendlyName"], got["HostName"])
	}
	if got["Description"] != "desc-1" {
		t.Errorf("Description = %v", got["Description"])
	}
	if got["RedactedPass"] != redacted {
		t.Errorf("RedactedPass = %v", got["RedactedPass"])
	}
	for _, k := range []string{
		"ProductClass", "ModelName", "SoftwareVersion", "AdditionalSoftwareVersion",
		"HardwareVersion", "LinkType", "Protocol", "LinkState", "ConnectionState",
	} {
		if got[k] == "" {
			t.Errorf("metadata %s was cleared", k)
		}
	}
	if got["ModelName"] != "KPN Box 12" || got["SoftwareVersion"] != "V12.C.26.04.02" {
		t.Errorf("metadata changed: %v / %v", got["ModelName"], got["SoftwareVersion"])
	}
	items := got["Items"].([]any)
	// First item ("Example-Laptop") shares name-2 with HostName!
	if items[0].(map[string]any)["Name"] != "name-2" {
		t.Errorf("Items[0].Name = %v, want name-2", items[0])
	}
	if items[1].(map[string]any)["Name"] != "name-3" {
		t.Errorf("Items[1].Name = %v, want name-3", items[1])
	}
	preservedNames := []string{
		"eth0", "ETH1", "ppp_vdata", "vap5g0priv", "rad2g0",
		"lan", "brguest", "guest", "data", "voip", "iptv", "lo", "default",
		"wl0", "ath0", "wifi0", "bridge0", "Edit Name", "Edit Type", "",
	}
	for i, want := range preservedNames {
		gotName := items[i+2].(map[string]any)["Name"]
		if gotName != want {
			t.Errorf("Items[%d].Name = %q, want %q", i+2, gotName, want)
		}
	}
}

func TestFinalizeSnapshotPipelineAndLeakCheck(t *testing.T) {
	snap := map[string]entry{
		`unauth:NMC.Devices:getDevice({"macaddress":"DE:AD:BE:EF:00:01"})`: {
			Status: json.RawMessage(`{"Key":"DE:AD:BE:EF:00:01","Name":"SW1-000200","SerialNumber":"EX00000002","IPAddress":"192.168.2.23"}`),
			Millis: 12,
		},
		`NMC.Wifi:get({})`: {
			Status: json.RawMessage(`{"KeyPassPhrase":"supersecretpass","SSID":"HomeNet"}`),
			Millis: 15,
		},
		`unauth:NMC:getWANStatus({})`: {
			Data:   json.RawMessage(`{"IPAddress":"93.184.216.34","IPv6DelegatedPrefix":"2606:2800:220::/48","DNSServers":"1.1.1.1,2606:4700:4700::53"}`),
			Error:  "peer DE:AD:BE:EF:00:01 at 93.184.216.34 failed",
			Code:   1245185,
			Millis: 8,
		},
		`bad:json`: {
			Status: json.RawMessage(`not-json`),
			Millis: 1,
		},
	}

	b, count, err := finalizeSnapshot(snap, true)
	if err != nil {
		t.Fatalf("finalizeSnapshot failed: %v", err)
	}
	if count != 1 {
		t.Errorf("redactedCount = %d, want 1", count)
	}
	out := string(b)
	for _, secret := range []string{"supersecretpass", "DE:AD:BE:EF:00:01", "EX00000002", "HomeNet", "SW1-000200", "93.184.216.34", "2606:2800:220::/48", "1.1.1.1", "2606:4700:4700::53"} {
		if strings.Contains(out, secret) {
			t.Errorf("%q leaked into finalized output:\n%s", secret, out)
		}
	}
	if !strings.Contains(out, `unauth:NMC.Devices:getDevice({\"macaddress\":\"02:00:00:00:00:01\"})`) {
		t.Errorf("top-level map key was not anonymized:\n%s", out)
	}
	if !strings.Contains(out, `"192.168.2.23"`) {
		t.Errorf("private LAN IP should be preserved:\n%s", out)
	}
	if !strings.Contains(out, `"code": 1245185`) {
		t.Errorf("error code should be preserved:\n%s", out)
	}

	// Verify bad JSON entry dropped Status safely.
	var parsed map[string]entry
	if err := json.Unmarshal(b, &parsed); err != nil {
		t.Fatal(err)
	}
	if len(parsed["bad:json"].Status) != 0 {
		t.Errorf("invalid JSON Status was not dropped: %s", parsed["bad:json"].Status)
	}

	// Verify leak check catches a secret appearing in another field (even with anonymize=true).
	leakingSnap := map[string]entry{
		`NMC.Wifi:get({})`: {
			Status: json.RawMessage(`{"KeyPassPhrase":"supersecretpass","OtherField":"contains supersecretpass here"}`),
		},
	}
	_, _, err = finalizeSnapshot(leakingSnap, true)
	if err == nil {
		t.Fatal("expected leak check to fail, got nil")
	}
	if strings.Contains(err.Error(), "supersecretpass") {
		t.Errorf("leak error must never print the secret value: %v", err)
	}
	if !strings.Contains(err.Error(), "KeyPassPhrase (15 chars)") {
		t.Errorf("leak error should report key and length, got: %v", err)
	}
}

func TestAnonymizerIPv4Rollover(t *testing.T) {
	a := newAnonymizer()
	var at255, at509 string
	for i := 1; i <= 509; i++ {
		ip := "81." + string(rune('0'+(i/250))) + "." +
			func(n int) string {
				b := []byte{}
				if n >= 100 {
					b = append(b, byte('0'+n/100))
				}
				if n >= 10 {
					b = append(b, byte('0'+(n/10)%10))
				}
				b = append(b, byte('0'+n%10))
				return string(b)
			}(i%250) + ".1"
		got := a.anonymizeString(ip)
		if i == 255 {
			at255 = got
		}
		if i == 509 {
			at509 = got
		}
	}
	if at255 != "198.51.100.1" {
		t.Errorf("255th IPv4 = %q, want 198.51.100.1", at255)
	}
	if at509 != "192.0.2.1" {
		t.Errorf("509th IPv4 = %q, want 192.0.2.1", at509)
	}
}
