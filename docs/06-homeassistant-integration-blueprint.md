# 06 - Home Assistant Custom Integration Blueprint (`custom_components/kpn_box`)

**Target Platform**: Home Assistant OS (`192.168.2.50` on `ha-host`) -> KPN Box 12 (`192.168.2.254`) & KPN SuperWifi Extender (`02:00:00:00:02:00`)

---

## 1. Architectural Design & Session Concurrency Strategy

### 1.1 Solving the Single-Session WebUI Lockout Problem
On Sagemcom firmware `V12.C.26.04.02`, holding an open authenticated `webui` context indefinitely can conflict with interactive browser logins at `http://192.168.2.254`. Based on our protocol analysis, we can eliminate this problem completely using a **Two-Tier Hybrid Polling Architecture**:

1. **Tier 1 - Fast Unauthenticated Polling (Every `10s - 15s`, Zero Session Lock)**:
   - Because `NMC:getWANStatus`, `DeviceInfo:get`, `LEDs.LED:get`, `NMC.Devices:findSSW`, and `NMC.Devices:getDevice` work **completely unauthenticated**, Home Assistant can poll WAN link status, external IPv4/IPv6 addresses, SuperWifi mesh extender status, and LED states every 10 seconds with **zero login overhead and zero impact on the WebUI**.
2. **Tier 2 - Ephemeral Authenticated Batch Polling (Every `60s`, `< 250ms` Session Lifetime)**:
   - For authenticated telemetry (memory usage `DeviceInfo.MemoryStatus`, interface byte/packet counters `NeMo.Intf.*:getNetDevStats`, connected LAN/Wi-Fi host table `Devices:get`, DHCP leases, Wi-Fi/Guest state, Firewall/DMZ/UPnP state, and SuperWifi extender `SSW:execAPI` stats), the `DataUpdateCoordinator` opens a context (`createContext`), pipelines the 6-8 JSON-RPC requests over a single HTTP keep-alive connection (`~180ms` total), and **immediately calls `releaseContext` (`Authorization: X-Sah-Logout <ctx>`) in a `finally` block**.
   - Because the session is open for less than `0.25s` once per minute, interactive WebUI logins are never blocked.

---

## 2. Home Assistant Device Registry Hierarchy

The integration automatically registers **2 (or more) linked devices** in Home Assistant's Device Registry:

1. **Primary Gateway Device (`KPN Box 12 - F5359s`)**:
   - `identifiers`: `{("kpn_box", "SN0000000000001")}`
   - `connections`: `{("mac", "02:00:00:00:01:00")}`
   - `manufacturer`: `"Sagemcom"`
   - `model`: `"F5359s (SagemcomFast5359_KPN)"`
   - `sw_version`: `"V12.C.26.04.02"`
   - `hw_version`: `"1.0 (Bootloader 0.96.42-sec)"`
   - `configuration_url`: `"http://192.168.2.254"`
2. **Child Mesh Extender Device (`KPN SuperWifi 1 - SW1-000200`)**:
   - `identifiers`: `{("kpn_box", "SN00000002")}`
   - `connections`: `{("mac", "02:00:00:00:02:00")}`
   - `via_device`: `("kpn_box", "SN0000000000001")`
   - `manufacturer`: `"Arcadyan"`
   - `model`: `"WE410443B-99s (SuperWifi 1)"`
   - `sw_version`: `"SW1.C.24.05.03"`

---

## 3. Complete Entity Mapping Matrix

### 3.1 Sensors (`sensor` platform)

| Entity Name | Device | `sysbus` Service & Method | JSON Field Path | Unit / Device Class | Auth Tier |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **WAN IPv4 Address** | KPN Box 12 | `NMC:getWANStatus` | `data.IPAddress` (`203.0.113.250`) | IP string | Unauth (Tier 1) |
| **WAN Remote Gateway** | KPN Box 12 | `NMC:getWANStatus` | `data.RemoteGateway` (`198.51.100.1`) | IP string | Unauth (Tier 1) |
| **WAN IPv6 Address** | KPN Box 12 | `NMC:getWANStatus` | `data.IPv6Address` | IPv6 string | Unauth (Tier 1) |
| **WAN IPv6 Delegated Prefix** | KPN Box 12 | `NMC:getWANStatus` | `data.IPv6DelegatedPrefix` (`2001:db8:1234::/48`) | Prefix string | Unauth (Tier 1) |
| **System Uptime** | KPN Box 12 | `DeviceInfo:get` | `status.UpTime` (seconds) | `s` / `duration` | Auth (Tier 2) |
| **Memory Free** | KPN Box 12 | `GET /ws/DeviceInfo` (`MemoryStatus`) | `MemoryStatus.Free` (`587592`) | `kB` / `data_size` | Auth (Tier 2) |
| **Memory Usage %** | KPN Box 12 | `GET /ws/DeviceInfo` (`MemoryStatus`) | `(Total - Free - Buffered - Cached) / Total * 100` | `%` | Auth (Tier 2) |
| **WAN RX / TX Bytes** | KPN Box 12 | `NeMo.Intf.ppp_vdata:getNetDevStats` | `status.RxBytes` / `status.TxBytes` | `B` (`total_increasing`) | Auth (Tier 2) |
| **WAN RX / TX Throughput** | KPN Box 12 | Derived delta of `ppp_vdata:getNetDevStats` | `d(RxBytes)/dt`, `d(TxBytes)/dt` | `B/s` / `data_rate` | Auth (Tier 2) |
| **LAN Port 1 (`ETH0` - GT-AX6000) RX/TX** | KPN Box 12 | `NeMo.Intf.ETH0:getNetDevStats` | `status.RxBytes` / `status.TxBytes` | `B` (`total_increasing`) | Auth (Tier 2) |
| **LAN Port 2 (`ETH1` - SuperWifi) RX/TX** | KPN Box 12 | `NeMo.Intf.ETH1:getNetDevStats` | `status.RxBytes` / `status.TxBytes` | `B` (`total_increasing`) | Auth (Tier 2) |
| **2.4 GHz Radio Channel & Bandwidth** | KPN Box 12 | `NeMo.Intf.lan:getMIBs` | `status.wlanradio.rad2g0.Channel` / `CurrentOperatingChannelBandwidth` | Channel | Auth (Tier 2) |
| **5 GHz Radio Channel & Bandwidth** | KPN Box 12 | `NeMo.Intf.lan:getMIBs` | `status.wlanradio.rad5g0.Channel` / `CurrentOperatingChannelBandwidth` | Channel | Auth (Tier 2) |
| **Active LAN/Wi-Fi Devices Count** | KPN Box 12 | `Devices:get` | Count where `Active == true and 'lan' in Tags` | `devices` | Auth (Tier 2) |
| **VoIP Missed Calls** | KPN Box 12 | `VoiceService.VoiceApplication:getCallList` | Count where `callType == 'missed'` | `calls` | Auth (Tier 2) |
| **Extender Uptime** | SuperWifi 1 | `SSW:execAPI` -> `DeviceInfo:get` | `status.UpTime` | `s` / `duration` | Auth (Tier 2) |

### 3.2 Binary Sensors (`binary_sensor` platform)

| Entity Name | Device | `sysbus` Service & Method | Condition for `ON` | Device Class | Auth Tier |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **WAN Connectivity** | KPN Box 12 | `NMC:getWANStatus` | `data.ConnectionState == 'Connected' and data.LinkState == 'up'` | `connectivity` | Unauth (Tier 1) |
| **Cloud USP / MQTT Agent** | KPN Box 12 | `GET /ws/NMC` | `MQTTUSPClientStatus == 'Connected'` | `connectivity` | Unauth (Tier 1) |
| **SuperWifi Mesh Extender Online** | SuperWifi 1 | `NMC.Devices:getDevice` | `status.Active == true and status.SSW.State == 'Synced'` | `connectivity` | Unauth (Tier 1) |
| **Main Wi-Fi Active** | KPN Box 12 | `NMC.Wifi:get` | `status.Status == true` | `connectivity` | Auth (Tier 2) |
| **Guest Wi-Fi Active** | KPN Box 12 | `NMC.Guest:get` | `status.Status == 'Enabled'` | `connectivity` | Auth (Tier 2) |
| **DMZ Enabled** | KPN Box 12 | `Firewall:getDMZ` | `status.webui_dmz.Enable == true` | `safety` | Auth (Tier 2) |
| **UPnP-IGD Enabled** | KPN Box 12 | `UPnP-IGD:get` | `status.Enable == true` | `safety` | Auth (Tier 2) |
| **WAN Ping Response** | KPN Box 12 | `Firewall:getRespondToPing` | `status.enable == true` | `connectivity` | Auth (Tier 2) |

### 3.3 Switches, Selects & Buttons (`switch`, `select`, `button` platforms)

| Entity Name | Platform | Read Service / Method | Write Service / Method & Payload |
| :--- | :--- | :--- | :--- |
| **Main Wi-Fi** | `switch` | `NMC.Wifi:get` (`Enable`) | `NMC.Wifi:set` (`{"Enable": true/false, "TempEnable": true/false}`) |
| **Guest Wi-Fi** | `switch` | `NMC.Guest:get` (`Enable`) | `NMC.Guest:set` (`{"Enable": true/false}`) |
| **UPnP-IGD** | `switch` | `UPnP-IGD:get` (`Enable`) | `UPnP-IGD:set` (`{"Enable": true/false}`) |
| **WAN Respond to Ping** | `switch` | `Firewall:getRespondToPing` | `Firewall:setRespondToPing` (`{"sourceInterface": "data", "service_enable": true/false}`) |
| **Status LEDs** | `switch` | `LEDs.LED.Root:get` | `LEDs.LED.Root:set` (`{"Enable": true/false}`) |
| **Port Forwarding Rule (`<id>`)** | `switch` | `Firewall:getPortForwarding` | `Firewall:setPortForwarding` (`{"id": "<id>", "enable": true/false, ...}`) |
| **Firewall Security Level** | `select` | `Firewall:getFirewallLevel` | `Firewall:setFirewallLevel` (`{"level": "Low" \| "Medium" \| "High" \| "Custom"}`) |
| **Reboot KPN Box 12** | `button` | - | `NMC:reboot` (`{}`) |
| **Ring VoIP Handset** | `button` | - | `VoiceService.VoiceApplication:ring` (`{}`) |

### 3.4 Device Tracker (`device_tracker` platform - Airbnb & Transit Subnet Monitoring)
- Queries `Devices:get` (`parameters: {"expression": "lan and physical"}`) to track connected clients on the `192.168.2.0/24` subnet (including ground-floor Airbnb guest Wi-Fi clients and the SuperWifi extender), exposing `ip_address`, `mac_address`, `hostname`, `interface` (`ETH0..ETH3`, `vap2g0priv`, `vap5g0priv`), `rssi` (`SignalStrength`), and `rx_tx_rate` (`LastDataDownlinkRate` / `LastDataUplinkRate`).
