# 02 - Unauthenticated (`anonymous`) API Capabilities & Security Analysis

**Target Device**: KPN Box 12 (`Sagemcom F5359s`, Firmware `V12.C.26.04.02`)
**Caller Context**: Unauthenticated (`user = "anonymous"`, `groups = []`, no `X-Context` or `Authorization` header required)
**Raw Dumps**: [`dumps/unauthenticated/`](../dumps/unauthenticated)

---

## 1. Executive Summary of Unauthenticated Capabilities

On SoftAtHome `prplOS` (`V12.C.26.04.02`), the PCB (`sysbus`) broker assigns every HTTP request without a valid `X-Context` token to the **`anonymous` ACL role**. Rather than blocking `/ws` at the HTTP layer, `mod_sah_ws` evaluates object-level, parameter-level, and function-level ACLs inside the PCB data model.

Our programmatic sweep across all **56 registered root objects** and **89 read-only RPC methods** revealed that **an unauthenticated user on the LAN (`192.168.2.0/24` or routed `192.168.50.0/24`) can access**:
- **27 PCB Data-Model Objects** via `GET /ws/<ObjectPath>` (exposing **89 parameters** and **24 function signatures**).
- **16 JSON-RPC Methods** via `POST /ws` (`Content-Type: application/x-sah-ws-4-call+json`).
- **Live WAN IPv4/IPv6 Status (`NMC:getWANStatus`)**: Public IPv4 address (`203.0.113.250`), PPP remote gateway (`198.51.100.1`), DNS servers, WAN MAC address (`02:00:00:00:01:00`), IPv6 address, and delegated IPv6 prefix (`2001:db8:1234::/48`) are all readable **without authentication**.
- **Paired SuperWifi Mesh Extender Inventory (`NMC.Devices:findSSW` & `NMC.Devices:getDevice`)**: Any unauthenticated caller can enumerate all paired KPN SuperWifi extenders (`02:00:00:00:02:00`) and pull their full device record (`IPAddress: 192.168.2.23`, `SerialNumber: SN00000002`, `ProductClass: WE410443B-99s`, `SoftwareVersion: SW1.C.24.05.03`, Wi-Fi signal telemetry, and link rates) **without logging in**.
- **Hardware Identity (`DeviceInfo:get` & `DeviceInfo:getPairingInfo`)**: Model (`SagemcomFast5359_KPN`), `ProductClass` (`F5359s`), `SerialNumber` (`SN0000000000001`), `SoftwareVersion` (`V12.C.26.04.02`), and `BaseMAC` (`02:00:00:00:01:00`).
- **Physical LED States (`LEDs:getRootLEDs` & `LEDs.LED:get`)**: Live color, brightness (`0..255`), blink period, and `/var/dev/led/*` device paths for all 7 chassis LEDs (`PowerGreen`, `PowerRed`, `WifiGreen`, `WifiRed`, `InternetGreen`, `PhoneGreen`, `TvGreen`).
- **Mesh Master/Slave & Certificate Paths (`MSS`, `MSS.Config`, `MSS.Certificates`, `MSS.Debug.ErrorLog`)**: Exposes `/var/run/pass/cpe_client.crt`, `/perm/certs/cpe_client.key`, and historical pairing logs.

---

## 2. Complete Catalog of Unauthenticated JSON-RPC Methods (`POST /ws`)

All methods below succeed when sent via `POST http://192.168.2.254/ws` with header `Content-Type: application/x-sah-ws-4-call+json` and **no authentication headers**:

| `service` | `method` | `parameters` | Live Unauthenticated Response Summary |
| :--- | :--- | :--- | :--- |
| `DeviceInfo` | `get` | `{}` | `{"status": {"ProductClass": "F5359s", "SerialNumber": "SN0000000000001", "SoftwareVersion": "V12.C.26.04.02", "AdditionalSoftwareVersion": "", "BaseMAC": "02:00:00:00:01:00"}}` |
| `DeviceInfo` | `getPairingInfo` | `{}` | `{"status": {"Manufacturer": "Sagemcom", "ModelName": "SagemcomFast5359_KPN", "SerialNumber": "SN0000000000001", "ClientCertificate": "", "SoftwareVersion": "V12.C.26.04.02"}}` |
| `NMC` | `getWANStatus` | `{}` | `{"status": true, "data": {"LinkType": "ethernet", "LinkState": "up", "MACAddress": "02:00:00:00:01:00", "Protocol": "ppp", "ConnectionState": "Connected", "IPAddress": "203.0.113.250", "RemoteGateway": "198.51.100.1", "DNSServers": "195.121.1.34,195.121.1.66,2a02:a47f:e000::53,2a02:a47f:e000::54", "IPv6Address": "2001:db8:1234::b", "IPv6DelegatedPrefix": "2001:db8:1234::/48"}}` |
| `NMC` | `getWanModeList` | `{}` | `{"status": "Ethernet_PPP;VDSL_PPP;ADSL_PPPOA;Ethernet_DHCP"}` |
| `NMC.Devices` | `findSSW` | `{}` | `{"status": ["02:00:00:00:02:00"]}` |
| `NMC.Devices` | `getDevice` | `{"macaddress": "02:00:00:00:02:00"}` | `{"status": {"Key": "02:00:00:00:02:00", "Name": "SW1-000200", "DeviceType": "SAH AP", "Active": true, "IPAddress": "192.168.2.23", "Layer2Interface": "ETH1", "SerialNumber": "SN00000002", "ProductClass": "WE410443B-99s", ...}}` |
| `MSS` | `get` | `{}` | `{"status": {"Enable": true, "Mode": "Master", "PreviousMode": "None", "Status": "Master", "NetworkId": "kpn", "BlacklistExpression": "", "WhitelistExpression": ".*"}}` |
| `MSS.Config` | `get` | `{}` | `{"status": {"AdvertisedName": "instellen", "MasterElectionTimeout": 10, "SlaveElectionTimeout": 180, "DefaultElectionTimeout": 60, "ConnectionTimeout": 20, "AllowMasterNoUplink": true, ...}}` |
| `MSS.Certificates` | `get` | `{}` | `{"status": {"RootCACert": "", "ClientCert": "cpe_client.crt", "ClientKey": "cpe_client.key", "CAPath": "/var/run/pass/ca-certificates", "ClientCertPath": "/var/run/pass", "ClientKeyPath": "/perm/certs", "TlsEngine": true}}` |
| `MSS.Debug` | `get` | `{}` | `{"status": {"LastEvent": "master pairing completed successfully", "ErrorLogMaxNumberOfEntries": 20, "ErrorLogNumberOfEntries": 3}}` |
| `HTTPService` | `getCurrentUser` | `{}` | `{"status": {"user": "anonymous", "groups": []}}` |
| `HTTPService` | `getAuthenticationModes` | `{}` | `{"status": {"PasswordAuthentication": true, "OneTimePasswordAuthentication": false}}` |
| `UserInterface` | `get` | `{}` | `{"status": {"SessionTimeout": "600"}}` |
| `PasswordRecovery` | `getStatus` | `{}` | `{"status": [true, "Enabled"]}` |
| `LEDs` | `getRootLEDs` | `{}` | `{"status": {"PowerGreen": {"CurrentColor": "PlainGreen", "Brightness": 255, ...}, "InternetGreen": {...}, "WifiGreen": {...}}}` |
| `LEDs.LED` | `get` | `{}` | `{"status": {"PowerGreen": {...}, "PowerRed": {...}, "WifiGreen": {...}, "WifiRed": {...}, "InternetGreen": {...}, "PhoneGreen": {...}, "TvGreen": {...}}}` |
| `eventmanager` | `get` | `{}` | `{"status": {"longpolling_timeout": 30000, "channelinactivity_timeout": 10000, "dosprotection_timeout": 5000, "dosprotection_maxchannels": 15, "max_subscriptions": 1000, "message_servers": "default"}}` |

---

## 3. All 27 Unauthenticated PCB Objects & Field-by-Field Dictionary (`GET /ws/<ObjectPath>`)

Below is every PCB object and parameter visible to an unauthenticated (`anonymous`) caller via `GET /ws/<ObjectPath>`:

### 3.1 `DeviceInfo`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/DeviceInfo`
- **Object Attributes**: read-write | **State**: `ready`
- **Exposed Functions (2)**: `get() -> variant`, `getPairingInfo() -> variant`

| Parameter Name | Type | Access / Attributes | Validator | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ProductClass` | `string` | `read_only` | range/len: `0..64` | `"F5359s"` |
| `SerialNumber` | `string` | `read_only` | range/len: `0..64` | `"SN0000000000001"` |
| `SoftwareVersion` | `string` | `read_only` | range/len: `0..64` | `"V12.C.26.04.02"` |
| `AdditionalSoftwareVersion` | `string` | `read_only` | range/len: `0..64` | `""` |
| `BaseMAC` | `string` | `read_only` | - | `"02:00:00:00:01:00"` |

### 3.2 `DeviceInfo.GatewayInfo`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/DeviceInfo/GatewayInfo`
- **Object Attributes**: `read_only` | **State**: `ready`
- *No parameters exposed to `anonymous` on this container node.*

### 3.3 `LEDs`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/LEDs`
- **Object Attributes**: `writable`, `persistent` | **State**: `ready`
- **Exposed Functions (1)**: `getRootLEDs() -> variant`

| Parameter Name | Type | Access / Attributes | Validator | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `LEDNumberOfEntries` | `uint32` | `read_only` | - | `7` |
| `ScenarioNumberOfEntries` | `uint32` | `read_only` | - | `16` |
| `FSMNumberOfEntries` | `uint32` | `read_only` | - | `6` |
| `QueryNumberOfEntries` | `uint32` | `read_only` | - | `28` |

### 3.4 `LEDs.LED`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/LEDs/LED`
- **Object Attributes**: `read_only`, `template`, `persistent` | **State**: `ready`

| Parameter Name | Type | Access / Attributes | Validator | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CurrentColor` | `string` | `read_only` | - | `"Off"` |
| `Brightness` | `uint8` | `writable`, `persistent` | range/len: `0..255` | `255` |
| `BlinkPeriod` | `uint32` | `read_only` | - | `0` |
| `Path` | `string` | `read_only` | - | `""` |
| `CalibrationTable` | `string` | `read_only` | - | `"0:0,128:128,255:255"` |

### 3.5 `LEDs.LED.InternetGreen`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/LEDs/LED/InternetGreen`
- **Object Attributes**: `writable`, `instance`, `persistent` | **State**: `ready`

| Parameter Name | Type | Access / Attributes | Validator | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CurrentColor` | `string` | `read_only` | - | `"PlainGreen"` |
| `Brightness` | `uint8` | `writable`, `persistent` | range/len: `0..255` | `255` |
| `BlinkPeriod` | `uint32` | `read_only` | - | `0` |
| `Path` | `string` | `read_only` | - | `"/var/dev/led/InternetGreen"` |
| `CalibrationTable` | `string` | `read_only` | - | `"0:0,128:128,255:255"` |

### 3.6 `LEDs.LED.PhoneGreen`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/LEDs/LED/PhoneGreen`
- **Object Attributes**: `writable`, `instance`, `persistent` | **State**: `ready`

| Parameter Name | Type | Access / Attributes | Validator | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CurrentColor` | `string` | `read_only` | - | `"Off"` |
| `Brightness` | `uint8` | `writable`, `persistent` | range/len: `0..255` | `255` |
| `BlinkPeriod` | `uint32` | `read_only` | - | `0` |
| `Path` | `string` | `read_only` | - | `"/var/dev/led/PhoneGreen"` |
| `CalibrationTable` | `string` | `read_only` | - | `"0:0,128:128,255:255"` |

### 3.7 `LEDs.LED.PowerGreen`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/LEDs/LED/PowerGreen`
- **Object Attributes**: `writable`, `instance`, `persistent` | **State**: `ready`

| Parameter Name | Type | Access / Attributes | Validator | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CurrentColor` | `string` | `read_only` | - | `"PlainGreen"` |
| `Brightness` | `uint8` | `writable`, `persistent` | range/len: `0..255` | `255` |
| `BlinkPeriod` | `uint32` | `read_only` | - | `0` |
| `Path` | `string` | `read_only` | - | `"/var/dev/led/PowerGreen"` |
| `CalibrationTable` | `string` | `read_only` | - | `"0:0,128:128,255:255"` |

### 3.8 `LEDs.LED.PowerRed`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/LEDs/LED/PowerRed`
- **Object Attributes**: `writable`, `instance`, `persistent` | **State**: `ready`

| Parameter Name | Type | Access / Attributes | Validator | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CurrentColor` | `string` | `read_only` | - | `"Off"` |
| `Brightness` | `uint8` | `writable`, `persistent` | range/len: `0..255` | `255` |
| `BlinkPeriod` | `uint32` | `read_only` | - | `0` |
| `Path` | `string` | `read_only` | - | `"/var/dev/led/PowerRed"` |
| `CalibrationTable` | `string` | `read_only` | - | `"0:0,128:128,255:255"` |

### 3.9 `LEDs.LED.TvGreen`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/LEDs/LED/TvGreen`
- **Object Attributes**: `writable`, `instance`, `persistent` | **State**: `ready`

| Parameter Name | Type | Access / Attributes | Validator | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CurrentColor` | `string` | `read_only` | - | `"PlainGreen"` |
| `Brightness` | `uint8` | `writable`, `persistent` | range/len: `0..255` | `255` |
| `BlinkPeriod` | `uint32` | `read_only` | - | `0` |
| `Path` | `string` | `read_only` | - | `"/var/dev/led/TvGreen"` |
| `CalibrationTable` | `string` | `read_only` | - | `"0:0,128:128,255:255"` |

### 3.10 `LEDs.LED.WifiGreen`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/LEDs/LED/WifiGreen`
- **Object Attributes**: `writable`, `instance`, `persistent` | **State**: `ready`

| Parameter Name | Type | Access / Attributes | Validator | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CurrentColor` | `string` | `read_only` | - | `"PlainGreen"` |
| `Brightness` | `uint8` | `writable`, `persistent` | range/len: `0..255` | `255` |
| `BlinkPeriod` | `uint32` | `read_only` | - | `0` |
| `Path` | `string` | `read_only` | - | `"/var/dev/led/WifiGreen"` |
| `CalibrationTable` | `string` | `read_only` | - | `"0:0,128:128,255:255"` |

### 3.11 `LEDs.LED.WifiRed`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/LEDs/LED/WifiRed`
- **Object Attributes**: `writable`, `instance`, `persistent` | **State**: `ready`

| Parameter Name | Type | Access / Attributes | Validator | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CurrentColor` | `string` | `read_only` | - | `"Off"` |
| `Brightness` | `uint8` | `writable`, `persistent` | range/len: `0..255` | `255` |
| `BlinkPeriod` | `uint32` | `read_only` | - | `0` |
| `Path` | `string` | `read_only` | - | `"/var/dev/led/WifiRed"` |
| `CalibrationTable` | `string` | `read_only` | - | `"0:0,128:128,255:255"` |

### 3.12 `MSS`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/MSS`
- **Object Attributes**: `writable`, `persistent` | **State**: `ready`

| Parameter Name | Type | Access / Attributes | Validator | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `Mode` | `string` | `writable`, `persistent` | - | `"Master"` |
| `PreviousMode` | `string` | `read_only`, `persistent` | - | `"None"` |
| `Status` | `string` | `read_only` | - | `"Master"` |
| `NetworkId` | `string` | `read_only`, `persistent` | - | `"kpn"` |
| `BlacklistExpression` | `string` | `writable`, `persistent` | - | `""` |
| `WhitelistExpression` | `string` | `writable`, `persistent` | - | `""` |

### 3.13 `MSS.Certificates`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/MSS/Certificates`
- **Object Attributes**: `read_only` | **State**: `ready`

| Parameter Name | Type | Access / Attributes | Validator | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `RootCACert` | `string` | `read_only` | - | `""` |
| `ClientCert` | `string` | `read_only` | - | `"cpe_client.crt"` |
| `ClientKey` | `string` | `read_only` | - | `"cpe_client.key"` |
| `CAPath` | `string` | `read_only` | - | `"/var/run/pass/ca-certificates"` |
| `ClientCertPath` | `string` | `read_only` | - | `"/var/run/pass"` |
| `ClientKeyPath` | `string` | `read_only` | - | `"/perm/certs"` |
| `TlsEngine` | `bool` | `read_only` | - | `true` |

### 3.14 `MSS.Config`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/MSS/Config`
- **Object Attributes**: `writable`, `persistent` | **State**: `ready`

| Parameter Name | Type | Access / Attributes | Validator | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AdvertisedName` | `string` | `read_only`, `persistent` | - | `"instellen"` |
| `MasterElectionTimeout` | `uint32` | `read_only`, `persistent` | range/len: `5..1000` | `10` |
| `SlaveElectionTimeout` | `uint32` | `read_only`, `persistent` | range/len: `5..1000` | `180` |
| `DefaultElectionTimeout` | `uint32` | `read_only`, `persistent` | range/len: `5..1000` | `60` |
| `ConnectionTimeout` | `uint32` | `read_only`, `persistent` | range/len: `5..1000` | `20` |
| `AllowMasterNoUplink` | `bool` | `read_only`, `persistent` | - | `true` |
| `AllowMasterOnWiFi` | `bool` | `read_only`, `persistent` | - | `false` |
| `StartPairingImmediately` | `bool` | `read_only`, `persistent` | - | `false` |
| `AutoPairingEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `EnableReelection` | `bool` | `read_only`, `persistent` | - | `false` |
| `MasterIPAddress` | `string` | `read_only` | - | `"127.0.0.1"` |
| `MasterDNSSDName` | `string` | `read_only` | - | `""` |
| `ConnectPort` | `uint16` | `read_only` | - | `8883` |
| `Interface` | `string` | `read_only` | - | `"bridge"` |
| `EnableNetworkIdCheck` | `bool` | `writable`, `persistent` | - | `true` |

### 3.15 `MSS.Debug`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/MSS/Debug`
- **Object Attributes**: read-write | **State**: `ready`

| Parameter Name | Type | Access / Attributes | Validator | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `LastEvent` | `string` | `read_only` | - | `"master pairing completed successfully"` |
| `ErrorLogMaxNumberOfEntries` | `uint32` | `writable`, `persistent` | - | `20` |
| `ErrorLogNumberOfEntries` | `uint32` | `read_only` | - | `3` |

### 3.16 `MSS.Debug.ErrorLog`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/MSS/Debug/ErrorLog`
- **Object Attributes**: `read_only`, `template`, `persistent` | **State**: `ready`

| Parameter Name | Type | Access / Attributes | Validator | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Name` | `string` | `read_only`, `persistent` | - | `""` |
| `ErrorMessage` | `string` | `read_only`, `persistent` | - | `""` |
| `State` | `string` | `read_only`, `persistent` | - | `""` |
| `LastEvent` | `string` | `read_only`, `persistent` | - | `""` |
| `TimeOccurred` | `date_time` | `read_only`, `persistent` | - | `"0001-01-01T00:00:00Z"` |
| `MACAddress` | `string` | `read_only`, `persistent` | - | `""` |

### 3.17 `MSS.Debug.ErrorLog.1`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/MSS/Debug/ErrorLog/1`
- **Object Attributes**: `writable`, `instance`, `persistent` | **State**: `ready`

| Parameter Name | Type | Access / Attributes | Validator | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Name` | `string` | `read_only`, `persistent` | - | `"NO_ERROR"` |
| `ErrorMessage` | `string` | `read_only`, `persistent` | - | `"Slave was paired successfully"` |
| `State` | `string` | `read_only`, `persistent` | - | `"Master"` |
| `LastEvent` | `string` | `read_only`, `persistent` | - | `"master pairing completed successfully"` |
| `TimeOccurred` | `date_time` | `read_only`, `persistent` | - | `"2026-10-12T10:19:15Z"` |
| `MACAddress` | `string` | `read_only`, `persistent` | - | `"02:00:00:00:02:00"` |

### 3.18 `MSS.Debug.ErrorLog.2`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/MSS/Debug/ErrorLog/2`
- **Object Attributes**: `writable`, `instance`, `persistent` | **State**: `ready`

| Parameter Name | Type | Access / Attributes | Validator | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Name` | `string` | `read_only`, `persistent` | - | `"SAHPAIRING_MASTER_PAIRING_TIMEOUT"` |
| `ErrorMessage` | `string` | `read_only`, `persistent` | - | `"No pairing request received from a slave within the master pairing window"` |
| `State` | `string` | `read_only`, `persistent` | - | `"Master"` |
| `LastEvent` | `string` | `read_only`, `persistent` | - | `"master pairing timeout"` |
| `TimeOccurred` | `date_time` | `read_only`, `persistent` | - | `"2026-10-12T10:20:16Z"` |
| `MACAddress` | `string` | `read_only`, `persistent` | - | `""` |

### 3.19 `MSS.Debug.ErrorLog.3`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/MSS/Debug/ErrorLog/3`
- **Object Attributes**: `writable`, `instance`, `persistent` | **State**: `ready`

| Parameter Name | Type | Access / Attributes | Validator | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Name` | `string` | `read_only`, `persistent` | - | `"NO_ERROR"` |
| `ErrorMessage` | `string` | `read_only`, `persistent` | - | `"Slave was paired successfully"` |
| `State` | `string` | `read_only`, `persistent` | - | `"Master"` |
| `LastEvent` | `string` | `read_only`, `persistent` | - | `"master pairing completed successfully"` |
| `TimeOccurred` | `date_time` | `read_only`, `persistent` | - | `"2026-10-14T13:18:17Z"` |
| `MACAddress` | `string` | `read_only`, `persistent` | - | `"02:00:00:00:02:00"` |

### 3.20 `NMC`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/NMC`
- **Object Attributes**: `writable`, `persistent` | **State**: `ready`
- **Exposed Functions (1)**: `getWANStatus(LinkType: string, LinkState: string, MACAddress: string, Protocol: string, ConnectionState: string, LastConnectionError: string, IPAddress: string, RemoteGateway: string, DNSServers: string, IPv6Address: string, IPv6DelegatedPrefix: string) -> bool`

| Parameter Name | Type | Access / Attributes | Validator | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `WanMode` | `string` | `writable`, `persistent` | - | `""` |
| `FactoryState` | `bool` | `read_only`, `persistent` | - | `false` |
| `OnBoardingStatus` | `string` | `read_only`, `persistent` | - | `"Done"` |
| `MQTTUSPClientStatus` | `string` | `read_only`, `persistent` | - | `"Connected"` |
| `NumberOfParam` | `uint32` | `read_only` | - | `10` |

### 3.21 `NMC.Autodetect`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/NMC/Autodetect`
- **Object Attributes**: `writable`, `persistent` | **State**: `ready`
- *No parameters exposed to `anonymous` on this container node.*

### 3.22 `NMC.Devices`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/NMC/Devices`
- **Object Attributes**: read-write | **State**: `ready`
- **Exposed Functions (7)**: `findSSW() -> list`, `getDevice(macaddress: string, flags: string) -> void`, `setQoSPriority(MACAddress: string, Priority: string) -> void`, `getQoSPriority(MACAddress: string) -> void`, `resetQoSPriority() -> void`, `startZTP(MACAddress: string) -> void`, `stopZTP(MACAddress: string) -> void`

| Parameter Name | Type | Access / Attributes | Validator | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Status` | `bool` | `read_only` | - | `true` |
| `NewDeviceDetected` | `bool` | `read_only` | - | `false` |

### 3.23 `NMC.GroupFunction`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/NMC/GroupFunction`
- **Object Attributes**: `writable`, `persistent` | **State**: `ready`
- **Exposed Functions (4)**: `ResetAdminPassword() -> void`, `wififactoryReset() -> void`, `factoryReset() -> void`, `reboot() -> void`
- *No parameters exposed to `anonymous` on this container node.*

### 3.24 `NMC.RestoreInfo`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/NMC/RestoreInfo`
- **Object Attributes**: `read_only`, `persistent` | **State**: `ready`

| Parameter Name | Type | Access / Attributes | Validator | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BackupVersion` | `string` | `read_only`, `persistent` | - | `""` |
| `BackupTimestamp` | `string` | `read_only`, `persistent` | - | `""` |
| `RestoreTimestamp` | `string` | `read_only`, `persistent` | - | `""` |

### 3.25 `PasswordRecovery`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/PasswordRecovery`
- **Object Attributes**: `writable`, `persistent` | **State**: `ready`
- **Exposed Functions (5)**: `start() -> void`, `stop() -> void`, `resetAdminPassword() -> int`, `setPassword(password: string) -> int`, `getStatus() -> list`

| Parameter Name | Type | Access / Attributes | Validator | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Status` | `string` | `read_only` | - | `"Enabled"` |

### 3.26 `UserInterface`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/UserInterface`
- **Object Attributes**: `writable`, `persistent` | **State**: `ready`

| Parameter Name | Type | Access / Attributes | Validator | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `SessionTimeout` | `string` | `writable`, `persistent` | - | `"600"` |

### 3.27 `eventmanager`
- **REST Introspection URL**: `GET http://192.168.2.254/ws/eventmanager`
- **Object Attributes**: read-write | **State**: `ready`
- **Exposed Functions (4)**: `get_events(channelid: uint32, events: list) -> notification`, `open_channel(events: list) -> notification`, `subscribe(channelid: uint32, events: list) -> void`, `unsubscribe(channelid: uint32, events: list) -> void`

| Parameter Name | Type | Access / Attributes | Validator | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `longpolling_timeout` | `uint32` | `read_only` | - | `30000` |
| `channelinactivity_timeout` | `uint32` | `read_only` | - | `10000` |
| `dosprotection_timeout` | `uint32` | `read_only` | - | `5000` |
| `dosprotection_maxchannels` | `uint32` | `read_only` | - | `15` |
| `max_subscriptions` | `uint32` | `read_only` | - | `1000` |
| `message_servers` | `string` | `writable`, `persistent` | - | `"default"` |

---

## 4. Root Service Access Matrix: Unauthenticated (`anonymous`) vs. Authenticated (`admin,httpd`)

| Root Service | Unauthenticated `GET /ws/<Root>` | Unauthenticated `POST .get` | Authenticated `GET /ws/<Root>` | Authenticated `POST .get` | Notes |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `BulkData` | Denied (`error 13` / empty) | Denied (`error 13`) | Daemon-only (`error 13`) | Daemon-only (`error 13`) | Internal PCB daemon (exposed via `NeMo`/`NMC`) |
| `CaptivePortal` | Denied (`error 13` / empty) | Denied (`error 13`) | Daemon-only (`error 13`) | Daemon-only (`error 13`) | Internal PCB daemon (exposed via `NeMo`/`NMC`) |
| `Conntrack` | Denied (`error 13` / empty) | Denied (`error 13`) | Daemon-only (`error 13`) | Daemon-only (`error 13`) | Internal PCB daemon (exposed via `NeMo`/`NMC`) |
| `DHCPv4` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`0` params, `0` funcs, `1` children) | Allowed | Requires `admin,httpd` session |
| `DHCPv6` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`0` params, `0` funcs, `1` children) | Allowed | Requires `admin,httpd` session |
| `DHCPv6Client` | Denied (`error 13` / empty) | Denied (`error 13`) | Daemon-only (`error 13`) | Daemon-only (`error 13`) | Internal PCB daemon (exposed via `NeMo`/`NMC`) |
| `DNS` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`1` params, `1` funcs, `1` children) | Allowed | Requires `admin,httpd` session |
| `DNSSD` | Denied (`error 13` / empty) | Denied (`error 13`) | Daemon-only (`error 13`) | Daemon-only (`error 13`) | Internal PCB daemon (exposed via `NeMo`/`NMC`) |
| `Debug` | Denied (`error 13` / empty) | Denied (`error 13`) | Daemon-only (`error 13`) | Daemon-only (`error 13`) | Internal PCB daemon (exposed via `NeMo`/`NMC`) |
| `Device` | Denied (`error 13` / empty) | Denied (`error 13`) | Daemon-only (`error 13`) | Daemon-only (`error 13`) | Internal PCB daemon (exposed via `NeMo`/`NMC`) |
| `DeviceInfo` | Allowed (5 params, 2 funcs) | Allowed | Full (`30` params, `4` funcs, `4` children) | Allowed | Publicly readable subset |
| `Devices` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`0` params, `5` funcs, `1` children) | Allowed | Requires `admin,httpd` session |
| `DynDNS` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`3` params, `8` funcs, `0` children) | Allowed | Requires `admin,httpd` session |
| `Ethernet` | Denied (`error 13` / empty) | Denied (`error 13`) | Daemon-only (`error 13`) | Daemon-only (`error 13`) | Internal PCB daemon (exposed via `NeMo`/`NMC`) |
| `FaultMonitor` | Denied (`error 13` / empty) | Denied (`error 13`) | Daemon-only (`error 13`) | Daemon-only (`error 13`) | Internal PCB daemon (exposed via `NeMo`/`NMC`) |
| `Firewall` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`10` params, `42` funcs, `10` children) | Allowed | Requires `admin,httpd` session |
| `HTTPService` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`2` params, `5` funcs, `0` children) | Allowed | Requires `admin,httpd` session |
| `IPPingDiagnostics` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`14` params, `2` funcs, `0` children) | Allowed | Requires `admin,httpd` session |
| `IPsec` | Denied (`error 13` / empty) | Denied (`error 13`) | Daemon-only (`error 13`) | Daemon-only (`error 13`) | Internal PCB daemon (exposed via `NeMo`/`NMC`) |
| `LEDs` | Allowed (4 params, 1 funcs) | Allowed | Daemon-only (`error 13`) | Allowed (`LEDs.LED`) | Sub-objects accessible to `admin,httpd` |
| `LocalAgent` | Denied (`error 13` / empty) | Denied (`error 13`) | Daemon-only (`error 13`) | Daemon-only (`error 13`) | Internal PCB daemon (exposed via `NeMo`/`NMC`) |
| `MQTT` | Denied (`error 13` / empty) | Denied (`error 13`) | Daemon-only (`error 13`) | Daemon-only (`error 13`) | Internal PCB daemon (exposed via `NeMo`/`NMC`) |
| `MSS` | Allowed (7 params, 0 funcs) | Allowed | Full (`7` params, `6` funcs, `3` children) | Allowed | Publicly readable subset |
| `ManagementServer` | Denied (`error 13` / empty) | Denied (`error 13`) | Daemon-only (`error 13`) | Daemon-only (`error 13`) | Internal PCB daemon (exposed via `NeMo`/`NMC`) |
| `NMC` | Allowed (5 params, 1 funcs) | Denied (`error 13`) | Full (`13` params, `17` funcs, `22` children) | Allowed | Publicly readable subset |
| `NeMo` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`0` params, `4` funcs, `3` children) | Allowed | Requires `admin,httpd` session |
| `NetDev` | Denied (`error 13` / empty) | Denied (`error 13`) | Daemon-only (`error 13`) | Daemon-only (`error 13`) | Internal PCB daemon (exposed via `NeMo`/`NMC`) |
| `NetMaster` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`5` params, `11` funcs, `7` children) | Allowed | Requires `admin,httpd` session |
| `PPP` | Denied (`error 13` / empty) | Denied (`error 13`) | Daemon-only (`error 13`) | Daemon-only (`error 13`) | Internal PCB daemon (exposed via `NeMo`/`NMC`) |
| `PasswordRecovery` | Allowed (1 params, 5 funcs) | Allowed | Full (`2` params, `8` funcs, `0` children) | Allowed | Publicly readable subset |
| `Phonebook` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`0` params, `23` funcs, `0` children) | Allowed | Requires `admin,httpd` session |
| `Probe` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`8` params, `6` funcs, `1` children) | Allowed | Requires `admin,httpd` session |
| `Process` | Denied (`error 13` / empty) | Denied (`error 13`) | Daemon-only (`error 13`) | Daemon-only (`error 13`) | Internal PCB daemon (exposed via `NeMo`/`NMC`) |
| `ProcessMonitor` | Denied (`error 13` / empty) | Denied (`error 13`) | Daemon-only (`error 13`) | Daemon-only (`error 13`) | Internal PCB daemon (exposed via `NeMo`/`NMC`) |
| `RouterAdvertisement` | Denied (`error 13` / empty) | Denied (`error 13`) | Daemon-only (`error 13`) | Daemon-only (`error 13`) | Internal PCB daemon (exposed via `NeMo`/`NMC`) |
| `SAHPairing` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`8` params, `11` funcs, `3` children) | Allowed | Requires `admin,httpd` session |
| `SSW` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`0` params, `2` funcs, `5` children) | Allowed | Requires `admin,httpd` session |
| `Scheduler` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`1` params, `11` funcs, `0` children) | Allowed | Requires `admin,httpd` session |
| `StorageService` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`6` params, `24` funcs, `4` children) | Allowed | Requires `admin,httpd` session |
| `Syslog` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`1` params, `1` funcs, `0` children) | Allowed | Requires `admin,httpd` session |
| `Tessares` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`2` params, `0` funcs, `1` children) | Allowed | Requires `admin,httpd` session |
| `Time` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`34` params, `8` funcs, `0` children) | Allowed | Requires `admin,httpd` session |
| `ToD` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`6` params, `13` funcs, `1` children) | Allowed | Requires `admin,httpd` session |
| `Traceroute` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`12` params, `2` funcs, `1` children) | Allowed | Requires `admin,httpd` session |
| `UPnP` | Denied (`error 13` / empty) | Denied (`error 13`) | Daemon-only (`error 13`) | Daemon-only (`error 13`) | Internal PCB daemon (exposed via `NeMo`/`NMC`) |
| `UPnP-IGD` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`8` params, `2` funcs, `2` children) | Allowed | Requires `admin,httpd` session |
| `USBHosts` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`3` params, `8` funcs, `2` children) | Allowed | Requires `admin,httpd` session |
| `Upgrade` | Denied (`error 13` / empty) | Denied (`error 13`) | Daemon-only (`error 13`) | Daemon-only (`error 13`) | Internal PCB daemon (exposed via `NeMo`/`NMC`) |
| `UserInterface` | Allowed (1 params, 0 funcs) | Allowed | Full (`4` params, `7` funcs, `0` children) | Allowed | Publicly readable subset |
| `UserManagement` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`4` params, `34` funcs, `5` children) | Allowed | Requires `admin,httpd` session |
| `VPN` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`6` params, `28` funcs, `4` children) | Allowed | Requires `admin,httpd` session |
| `VoiceService` | Denied (`error 13` / empty) | Denied (`error 13`) | Daemon-only (`error 13`) | Allowed (`VoiceApplication`) | Sub-objects accessible to `admin,httpd` |
| `WLanManager` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`0` params, `3` funcs, `7` children) | Allowed | Requires `admin,httpd` session |
| `WWAN` | Denied (`error 13` / empty) | Denied (`error 13`) | Daemon-only (`error 13`) | Daemon-only (`error 13`) | Internal PCB daemon (exposed via `NeMo`/`NMC`) |
| `WebuiupgradeService` | Denied (`error 13` / empty) | Denied (`error 13`) | Full (`12` params, `6` funcs, `3` children) | Allowed | Requires `admin,httpd` session |
| `eventmanager` | Allowed (6 params, 4 funcs) | Allowed | Full (`6` params, `4` funcs, `0` children) | Allowed | Publicly readable subset |
