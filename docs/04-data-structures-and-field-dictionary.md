# 04 - Data Structures, `NeMo` MIBs & Field-by-Field Dictionary

**Target Device**: KPN Box 12 (`Sagemcom F5359s`, Firmware `V12.C.26.04.02`)

This document provides the complete field-by-field and value-by-value reference for the data structures returned by the KPN Box 12 `prplOS` JSON-RPC API (`POST /ws` and `GET /ws/<ObjectPath>`), including:
1. **All 45 `NeMo` (`Network Modularity`) MIB Data Models** and the **130 `NeMo.Intf` interface instances**.
2. **Core System, WAN, LAN, Wi-Fi, Mesh, Firewall, DHCP, DNS, Time, User, and Device Data Models** with exact data types, mutability (`read_only` vs `writable`), validators (`min`/`max`/enums), and live values.

---

## 1. `NeMo` (`Network Modularity`) Architecture & MIB Dictionary

In SoftAtHome `prplOS`, every physical port (`ETH0..ETH3`, `eth0..eth4`, `dsl0`, `rad2g0`, `rad5g0`, `usb0`), virtual access point (`vap2g0priv`, `vap5g0priv`, `vap2g0guest`, `vap5g0guest`, `vap2g0ext`, `vap5g0ext`), bridge (`lan`, `bridge`, `brguest`), VLAN (`vlan_data`, `vlan_iptv`), PPP session (`ppp_vdata`), and logical interface (`data`, `iptv`, `voip`, `wwan`, `dhcpv6_pdata`) is represented as an instance under **`NeMo.Intf.<IntfKey>`** (`130` instances total).

Each `NeMo.Intf.<IntfKey>` instance attaches one or more **MIBs (`Management Information Bases`)** depending on its layer and role. Calling:
```json
{"service": "NeMo.Intf.data", "method": "getMIBs", "parameters": {}}
```
returns a dictionary keyed by MIB name (`base`, `ppp`, `dhcp`, `dhcpv6`, `nat`, `netdev`, `statmon`, `wan`, `wlanradio`, `wlanvap`, etc.).

### 1.1 Key Logical & Physical `NeMo.Intf` Interfaces on KPN Box 12

| `NeMo.Intf` Key | Interface Role | Active MIBs Attached | Live `getNetDevStats` Counter Support |
| :--- | :--- | :--- | :--- |
| **`NeMo.Intf.lan`** | Top-Level Trusted Home LAN Logical Interface (`192.168.2.254/24`) | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | No (Logical container) |
| **`NeMo.Intf.data`** | Logical Upstream WAN Interface (PPPoE over Fiber VLAN) | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | No (Logical container) |
| **`NeMo.Intf.primdata`** | Primary WAN Logical Container | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | No (Logical container) |
| **`NeMo.Intf.brguest`** | Guest Network Linux Bridge (`br-guest`, `192.168.178.x`) | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | Yes (`RxBytes=2432404`, `TxBytes=28987845`) |
| **`NeMo.Intf.bridge`** | Primary LAN Linux Bridge (`br-lan`, MAC `02:00:00:00:01:00`) | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | Yes (`RxBytes=1508312509776`, `TxBytes=2216434991698`) |
| **`NeMo.Intf.ETH0`** | Physical Gigabit LAN Port 1 (`eth0` -> ASUS GT-AX6000 `192.168.2.1`) | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | Yes (`RxBytes=1493424316027`, `TxBytes=1926870611145`) |
| **`NeMo.Intf.ETH1`** | Physical Gigabit LAN Port 2 (`eth1` -> SuperWifi Extender `192.168.2.23`) | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | Yes (`RxBytes=8996598944`, `TxBytes=179621827051`) |
| **`NeMo.Intf.ETH2`** | Physical Gigabit LAN Port 3 (`eth2`) | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | Yes (`RxBytes=0`, `TxBytes=0`) |
| **`NeMo.Intf.ETH3`** | Physical 2.5GbE LAN Port 4 (`eth3`) | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | Yes (`RxBytes=247969552`, `TxBytes=25746169290`) |
| **`NeMo.Intf.eth0`** | Physical/Virtual Interface | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | Yes (`RxBytes=1536004212529`, `TxBytes=1934521076501`) |
| **`NeMo.Intf.eth1`** | Physical/Virtual Interface | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | Yes (`RxBytes=198816051`, `TxBytes=312238855`) |
| **`NeMo.Intf.eth2`** | Physical/Virtual Interface | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | Yes (`RxBytes=0`, `TxBytes=0`) |
| **`NeMo.Intf.eth3`** | Physical/Virtual Interface | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | Yes (`RxBytes=273820295`, `TxBytes=25777403682`) |
| **`NeMo.Intf.eth4`** | Physical 1GbE/2.5GbE WAN Port (`WAN` RJ45 to Fiber ONT) | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | Yes (`RxBytes=2248393263198`, `TxBytes=1577367974180`) |
| **`NeMo.Intf.rad2g0`** | Broadcom 2.4 GHz 802.11ax Physical Radio (`wl0`) | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | No (Logical container) |
| **`NeMo.Intf.rad5g0`** | Broadcom 5 GHz 802.11ax Physical Radio (`wl1`) | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | No (Logical container) |
| **`NeMo.Intf.vap2g0priv`** | 2.4 GHz Main Private Wi-Fi VAP (`SSID: KPN_EXAMPLE`) | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | Yes (`RxBytes=543381947`, `TxBytes=36811404642`) |
| **`NeMo.Intf.vap5g0priv`** | 5 GHz Main Private Wi-Fi VAP (`SSID: KPN_EXAMPLE`) | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | Yes (`RxBytes=4823866145`, `TxBytes=47133628547`) |
| **`NeMo.Intf.vap2g0guest`** | 2.4 GHz Guest Wi-Fi VAP (`SSID: KPN_EXAMPLE-gast`) | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | Yes (`RxBytes=0`, `TxBytes=0`) |
| **`NeMo.Intf.vap5g0guest`** | 5 GHz Guest Wi-Fi VAP (`SSID: KPN_EXAMPLE-gast`) | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | Yes (`RxBytes=0`, `TxBytes=0`) |
| **`NeMo.Intf.vap2g0ext`** | 2.4 GHz Extra Wi-Fi VAP | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | Yes (`RxBytes=0`, `TxBytes=0`) |
| **`NeMo.Intf.vap5g0ext`** | 5 GHz Extra Wi-Fi VAP | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | Yes (`RxBytes=0`, `TxBytes=1018`) |
| **`NeMo.Intf.vap2g0backhaul`** | 2.4 GHz Hidden SuperWifi Mesh Backhaul VAP | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | Yes (`RxBytes=0`, `TxBytes=0`) |
| **`NeMo.Intf.vap5g0backhaul`** | 5 GHz Hidden SuperWifi Mesh Backhaul VAP | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | Yes (`RxBytes=0`, `TxBytes=1018`) |
| **`NeMo.Intf.dhcpv6_pdata`** | WAN DHCPv6 Client & Prefix Delegation (`2001:db8:1234::/48`) | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | No (Logical container) |
| **`NeMo.Intf.ppp_vdata`** | Active WAN PPPoE Session (`ppp0`, IP `203.0.113.250`) | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | Yes (`RxBytes=2155850788368`, `TxBytes=1504237087568`) |
| **`NeMo.Intf.vlan_data`** | WAN VLAN 6 (`eth4.6`) Fiber ONT Tagging Interface | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | Yes (`RxBytes=2173984922804`, `TxBytes=1567914608467`) |
| **`NeMo.Intf.iptv`** | KPN Interactive TV (`iTV` VLAN 4) Interface | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | No (Logical container) |
| **`NeMo.Intf.voip`** | SIP VoIP Logical Interface | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | No (Logical container) |
| **`NeMo.Intf.wwan`** | 4G/LTE USB Dongle Backup WAN Interface | `6rd`, `alias`, `atm`, `base`, `bcmvlan`, `bridge`, `copy`, `dhcp`, `dhcp-api`, `dhcpv6` | No (Logical container) |

### 1.2 `getNetDevStats` Counter Structure (`NeMo.Intf.<Intf>:getNetDevStats`)

Calling `{"service": "NeMo.Intf.<Intf>", "method": "getNetDevStats", "parameters": {}}` on any netdev-bound interface (`bridge`, `ETH0..ETH3`, `eth0..eth4`, `ppp_vdata`, `vlan_data`, `rad2g0`, `rad5g0`, `vap2g0priv`, `vap5g0priv`, `brguest`) returns 23 real-time Linux kernel `/proc/net/dev` 64-bit counters:

| Field Name | Type | Unit | Description | Example (`NeMo.Intf.ppp_vdata`) |
| :--- | :--- | :--- | :--- | :--- |
| `RxBytes` | `uint64` | bytes | Total bytes received on interface | `2155850788368` |
| `RxPackets` | `uint64` | packets | Total packets received on interface | `2265376074` |
| `RxErrors` | `uint64` | packets | Bad packets received | `0` |
| `RxDropped` | `uint64` | packets | Received packets dropped (no buffer space) | `0` |
| `RxFifo` | `uint64` | errors | FIFO overrun errors on receive | `0` |
| `RxFrame` | `uint64` | errors | Frame alignment errors on receive | `0` |
| `RxCompressed` | `uint64` | packets | Compressed packets received | `0` |
| `RxMulticast` | `uint64` | packets | Multicast packets received | `0` |
| `TxBytes` | `uint64` | bytes | Total bytes transmitted on interface | `1504237087568` |
| `TxPackets` | `uint64` | packets | Total packets transmitted on interface | `2449103480` |
| `TxErrors` | `uint64` | packets | Packet transmit problems | `0` |
| `TxDropped` | `uint64` | packets | Transmit packets dropped | `0` |
| `TxFifo` | `uint64` | errors | FIFO underrun errors on transmit | `0` |
| `TxCollisions` | `uint64` | events | Ethernet collisions detected | `0` |
| `TxCarrier` | `uint64` | errors | Carrier loss errors on transmit | `0` |
| `TxCompressed` | `uint64` | packets | Compressed packets transmitted | `0` |

---

## 2. Core PCB Data Models: Field-by-Field Reference

Below are the complete parameter dictionaries (including data types, read/write attributes, validators, and live values from `192.168.2.254`) for the primary PCB objects.

### 2.1 `DeviceInfo` Data Model Objects

#### `DeviceInfo` (Instances seen: `1`, Example: `DeviceInfo`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AdditionalHardwareVersion` | `string` | `read_only` | range/len: `0..64` | `""` |
| `AdditionalSoftwareVersion` | `string` | `read_only` | range/len: `0..64` | `""` |
| `BaseMAC` | `string` | `read_only` | - | `"02:00:00:00:01:00"` |
| `Country` | `string` | `writable`, `persistent` | range/len: `0..8` | `"NL"` |
| `Description` | `string` | `read_only` | range/len: `0..256` | `"SagemcomFast5359_KPN Sagemcom NL"` |
| `DeviceLog` | `string` | `read_only` | range/len: `0..32768` | `""` |
| `DeviceStatus` | `string` | read-write | - | `"Up"` |
| `EnabledOptions` | `string` | `read_only` | range/len: `0..1024` | `""` |
| `ExternalIPAddress` | `string` | `read_only` | - | `"203.0.113.250"` |
| `FirstUseDate` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `HardwareVersion` | `string` | `read_only` | range/len: `0..64` | `"1.0"` |
| `Manufacturer` | `string` | `read_only` | range/len: `0..64` | `"Sagemcom"` |
| `ManufacturerOUI` | `string` | `read_only` | range/len: `0..6` | `"34495B"` |
| `ManufacturerURL` | `string` | `read_only` | - | `"http://www.sagemcom.com/"` |
| `ModelName` | `string` | `read_only` | range/len: `0..64` | `"SagemcomFast5359_KPN"` |
| `ModemFirmwareVersion` | `string` | `read_only` | range/len: `0..64` | `""` |
| `NumberOfReboots` | `uint32` | `read_only`, `persistent` | - | `3` |
| `ProductClass` | `string` | `read_only` | range/len: `0..64` | `"F5359s"` |
| `ProvisioningCode` | `string` | `writable`, `persistent` | range/len: `0..256` | `""` |
| `RescueVersion` | `string` | `read_only` | range/len: `0..64` | `"V12.C.25.08.16"` |
| `ResetOccurred` | `bool` | `read_only` | - | `false` |
| `RestoreOccurred` | `bool` | `read_only` | - | `false` |
| `SerialNumber` | `string` | `read_only` | range/len: `0..64` | `"SN0000000000001"` |
| `SoftwareVersion` | `string` | `read_only` | range/len: `0..64` | `"V12.C.26.04.02"` |
| `SpecVersion` | `string` | `read_only` | range/len: `0..16` | `"1.1"` |
| `StandbyOccurred` | `bool` | `read_only` | - | `false` |
| `UpTime` | `uint32` | `read_only` | - | `1349573` |
| `UpgradeOccurred` | `bool` | `read_only` | - | `false` |
| `VendorConfigFileNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `X_SOFTATHOME-COM_AdditionalSoftwareVersions` | `string` | `read_only`, `persistent` | range/len: `0..4096` | `"Bootloader=0.96.42-sec,RescueBootloader=0.96.30-sec"` |

#### `DeviceInfo.GatewayInfo` (Instances seen: `1`, Example: `DeviceInfo.GatewayInfo`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ManufacturerOUI` | `string` | `read_only` | range/len: `0..6` | `""` |
| `ProductClass` | `string` | `read_only` | range/len: `0..64` | `""` |
| `SerialNumber` | `string` | `read_only` | range/len: `0..64` | `""` |

#### `DeviceInfo.MemoryStatus` (Instances seen: `1`, Example: `DeviceInfo.MemoryStatus`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Buffered` | `uint32` | `read_only` | - | `30348` |
| `Cached` | `uint32` | `read_only` | - | `101584` |
| `Free` | `uint32` | `read_only` | - | `584744` |
| `Total` | `uint32` | `read_only` | - | `1028856` |

#### `DeviceInfo.MessageServer` (Instances seen: `1`, Example: `DeviceInfo.MessageServer`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ClientCertificate` | `string` | `read_only` | range/len: `0..2048` | `""` |

#### `DeviceInfo.MessageServer.<MessageServerKey>` (Instances seen: `1`, Example: `DeviceInfo.MessageServer.vernemq`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ClientCertificate` | `string` | `read_only` | range/len: `0..2048` | `""` |

#### `DeviceInfo.VendorConfigFile` (Instances seen: `1`, Example: `DeviceInfo.VendorConfigFile`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Affected` | `string` | `writable`, `persistent` | range/len: `0..256` | `""` |
| `Alias` | `string` | `read_only`, `persistent` | range/len: `0..64` | `""` |
| `Date` | `date_time` | `read_only`, `persistent` | - | `"0001-01-01T00:00:00Z"` |
| `Description` | `string` | `read_only`, `persistent` | range/len: `0..256` | `""` |
| `Name` | `string` | `read_only`, `persistent` | range/len: `0..64` | `""` |
| `UseForBackupRestore` | `bool` | `read_only`, `persistent` | - | `false` |
| `Version` | `string` | `read_only`, `persistent` | range/len: `0..16` | `""` |

### 2.2 `NMC` Data Model Objects

#### `NMC` (Instances seen: `1`, Example: `NMC`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `FactoryResetScheduled` | `bool` | `read_only` | - | `false` |
| `FactoryState` | `bool` | `read_only`, `persistent` | - | `false` |
| `MQTTUSPClientStatus` | `string` | `read_only`, `persistent` | - | `"Connected"` |
| `NumberOfParam` | `uint32` | `read_only` | - | `10` |
| `OnBoardingStatus` | `string` | `read_only`, `persistent` | - | `"Done"` |
| `Password` | `string` | `writable`, `persistent` | - | `"ppp"` |
| `Username` | `string` | `writable`, `persistent` | - | `"58-2F-F7-34-59-80@internet"` |
| `VoiceLineToMonitor` | `string` | `writable`, `persistent` | - | `"VoiceService.VoiceApplication.VoiceProfile.SIP-Trunk1.Line.LINE11"` |
| `WANIPv4Address` | `string` | `read_only`, `persistent` | - | `"203.0.113.250"` |
| `WANIPv6Address` | `string` | `read_only`, `persistent` | - | `"2001:db8:1234::b"` |
| `WanMode` | `string` | `writable`, `persistent` | - | `"Ethernet_PPP"` |
| `WanModeList` | `string` | `read_only` | - | `"Ethernet_PPP;VDSL_PPP;ADSL_PPPOA;Ethernet_DHCP"` |
| `WiFiFactoryState` | `bool` | `read_only`, `persistent` | - | `true` |

#### `NMC.CaptivePortal` (Instances seen: `1`, Example: `NMC.CaptivePortal`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BlockEventsEnable` | `bool` | `writable`, `persistent` | - | `false` |
| `BlockListSize` | `uint32` | `writable`, `persistent` | - | `300` |
| `Enabled` | `bool` | `writable`, `persistent` | - | `true` |
| `EventsDeviceExpression` | `string` | `writable`, `persistent` | - | `"lan and physical and not self"` |
| `EventsEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `URLWhitelistEnable` | `bool` | `writable`, `persistent` | - | `false` |

#### `NMC.CaptivePortal.Counter` (Instances seen: `1`, Example: `NMC.CaptivePortal.Counter`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Day` | `uint32` | `read_only`, `persistent` | - | `0` |
| `LastLog` | `date_time` | `read_only`, `persistent` | - | `"0001-01-01T00:00:00Z"` |
| `Total` | `uint32` | `read_only`, `persistent` | - | `0` |

#### `NMC.Debug.DebugFile` (Instances seen: `1`, Example: `NMC.Debug.DebugFile`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `GenerateFile` | `bool` | `writable`, `persistent` | - | `false` |
| `Status` | `string` | `writable`, `persistent` | - | `"Idle"` |

#### `NMC.Devices` (Instances seen: `1`, Example: `NMC.Devices`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `NewDeviceDetected` | `bool` | `read_only` | - | `false` |
| `Status` | `bool` | `read_only` | - | `true` |

#### `NMC.Error` (Instances seen: `1`, Example: `NMC.Error`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ErrorID` | `string` | read-write | - | `""` |
| `Redirect` | `bool` | `writable`, `persistent` | - | `false` |

#### `NMC.FactoryStateMonitor` (Instances seen: `1`, Example: `NMC.FactoryStateMonitor`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Default_value` | `string` | `read_only` | - | `""` |
| `Param` | `string` | `read_only` | - | `""` |
| `Path` | `string` | `read_only` | - | `""` |

#### `NMC.FactoryStateMonitor.<FactoryStateMonitorKey>` (Instances seen: `10`, Example: `NMC.FactoryStateMonitor.PortForwarding`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Default_value` | `string` | `read_only` | - | `"Dynamic"` |
| `Param` | `string` | `read_only` | - | `"Mode"` |
| `Path` | `string` | `read_only` | - | `"Firewall.PortForwarding"` |

#### `NMC.GlobalBlock` (Instances seen: `1`, Example: `NMC.GlobalBlock`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Redirect` | `bool` | `writable`, `persistent` | - | `true` |
| `RedirectionURL` | `string` | `writable`, `persistent` | - | `"/captivePortal.html?mac=$M$&errorcode=Error_14"` |

#### `NMC.Guest` (Instances seen: `1`, Example: `NMC.Guest`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Address` | `string` | read-write | - | `"192.168.3.254"` |
| `BandwidthLimitation` | `uint32` | `writable`, `persistent` | - | `0` |
| `DHCPEnable` | `bool` | read-write | - | `true` |
| `DHCPMaxAddress` | `string` | read-write | - | `"192.168.3.32"` |
| `DHCPMinAddress` | `string` | read-write | - | `"192.168.3.1"` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `LeaseTime` | `uint32` | read-write | - | `14400` |
| `Netmask` | `string` | read-write | - | `"255.255.255.0"` |
| `Status` | `string` | `read_only` | - | `"Disabled"` |

#### `NMC.LAN.IPv4Route` (Instances seen: `1`, Example: `NMC.LAN.IPv4Route`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Dst` | `string` | `writable`, `persistent` | - | `""` |
| `DstLen` | `uint32` | `writable`, `persistent` | range/len: `8..32` | `24` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `Gateway` | `string` | `writable`, `persistent` | - | `""` |
| `MTU` | `uint32` | `writable`, `persistent` | range/len: `1..` | `1500` |
| `Priority` | `int32` | `writable`, `persistent` | - | `0` |
| `Status` | `string` | read-write | - | `"Disabled"` |

#### `NMC.Led` (Instances seen: `1`, Example: `NMC.Led`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `LedOff` | `bool` | `read_only` | - | `false` |
| `Toggel` | `bool` | read-write | - | `false` |

#### `NMC.MST` (Instances seen: `1`, Example: `NMC.MST`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Redirect` | `bool` | `writable`, `persistent` | - | `true` |
| `RedirectionURL` | `string` | `writable`, `persistent` | - | `"/captivePortal.html?mac=$M$&errorcode=Error_13"` |

#### `NMC.Migration` (Instances seen: `1`, Example: `NMC.Migration`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Migrated` | `bool` | `writable`, `persistent` | - | `true` |
| `MigratedDuringThisBoot` | `bool` | `writable`, `persistent` | - | `false` |
| `NumberOfMigratedParameters` | `uint32` | `writable`, `persistent` | - | `141` |
| `SWVersion` | `string` | `writable`, `persistent` | - | `"V12.C.23.04.38"` |

#### `NMC.QoS` (Instances seen: `1`, Example: `NMC.QoS`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `GlobalUpstream` | `int32` | `writable`, `persistent` | - | `0` |

#### `NMC.Reboot` (Instances seen: `1`, Example: `NMC.Reboot`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BootCounter` | `uint32` | `read_only`, `persistent` | - | `3` |
| `Flush` | `bool` | read-write | - | `false` |
| `ForceRebootDuration` | `uint16` | `writable`, `persistent` | - | `300` |
| `RebootMaxDuration` | `uint32` | `writable`, `persistent` | - | `0` |
| `RebootSinceLastUpgrade` | `uint32` | `read_only`, `persistent` | - | `2` |
| `WatchdogRebootCounter` | `uint32` | `read_only`, `persistent` | - | `1` |

#### `NMC.Reboot.Reboot` (Instances seen: `1`, Example: `NMC.Reboot.Reboot`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BootDate` | `date_time` | `read_only`, `persistent` | - | `"0001-01-01T00:00:00Z"` |
| `BootReason` | `string` | `read_only`, `persistent` | - | `"POR"` |
| `ShutdownDate` | `date_time` | `read_only`, `persistent` | - | `"0001-01-01T00:00:00Z"` |
| `ShutdownReason` | `string` | `read_only`, `persistent` | range/len: `0..19` | `""` |

#### `NMC.Reboot.Reboot.<RebootKey>` (Instances seen: `3`, Example: `NMC.Reboot.Reboot.1`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BootDate` | `date_time` | `read_only`, `persistent` | - | `"2026-08-22T09:13:41Z"` |
| `BootReason` | `string` | `read_only`, `persistent` | - | `"Watchdog"` |
| `ShutdownDate` | `date_time` | `read_only`, `persistent` | - | `"0001-01-01T00:00:00Z"` |
| `ShutdownReason` | `string` | `read_only`, `persistent` | range/len: `0..19` | `"WebUI reboot"` |

#### `NMC.RestoreInfo` (Instances seen: `1`, Example: `NMC.RestoreInfo`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BackupTimestamp` | `string` | `read_only`, `persistent` | - | `""` |
| `BackupVersion` | `string` | `read_only`, `persistent` | - | `""` |
| `RestoreTimestamp` | `string` | `read_only`, `persistent` | - | `"2026-08-22T09:14:23Z"` |

#### `NMC.SecgwBlockDevices` (Instances seen: `1`, Example: `NMC.SecgwBlockDevices`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Redirect` | `bool` | `writable`, `persistent` | - | `true` |
| `RedirectionURL` | `string` | `writable`, `persistent` | - | `"/captivePortal.html?mac=$M$&errorcode=Error_15"` |

#### `NMC.ToD` (Instances seen: `1`, Example: `NMC.ToD`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Redirect` | `bool` | `writable`, `persistent` | - | `true` |
| `RedirectionURL` | `string` | `writable`, `persistent` | - | `"/captivePortal.html?mac=$M$&errorcode=Error_11"` |

#### `NMC.VPN.FWServices` (Instances seen: `1`, Example: `NMC.VPN.FWServices`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Name` | `string` | `read_only` | - | `""` |

#### `NMC.VPN.FWServices.<FWServicesKey>` (Instances seen: `1`, Example: `NMC.VPN.FWServices.samba`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Name` | `string` | `read_only` | - | `"samba"` |

#### `NMC.WWAN` (Instances seen: `1`, Example: `NMC.WWAN`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Backup` | `bool` | `writable`, `persistent` | - | `true` |
| `BackupPrimary` | `bool` | `writable`, `persistent` | - | `false` |
| `BackupStatus` | `string` | read-write | - | `"Idle"` |
| `BackupTimer` | `uint32` | `writable`, `persistent` | - | `30` |
| `BackupTimerAfterBoot` | `uint32` | `writable`, `persistent` | - | `180` |
| `BackupType` | `string` | read-write | - | `""` |
| `BondingImmediateStart` | `bool` | `writable`, `persistent` | - | `false` |
| `CurrentMode` | `string` | read-write | - | `"Disable"` |
| `EnableTethering` | `bool` | `writable`, `persistent` | - | `false` |
| `EthernetBackupInterface` | `string` | `writable`, `persistent` | range/len: `0..16` | `""` |
| `Mode` | `string` | `writable`, `persistent` | - | `"Enable"` |
| `NumberOfFailovers` | `uint32` | read-write | - | `0` |
| `NumberOfToolkits` | `uint32` | `read_only` | - | `0` |

#### `NMC.WWAN.AccessPoint` (Instances seen: `1`, Example: `NMC.WWAN.AccessPoint`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `APN` | `string` | `writable`, `persistent` | - | `"basicinternet"` |
| `Duration` | `uint32` | `writable`, `persistent` | range/len: `0..180000` | `0` |
| `Password` | `string` | `writable`, `persistent` | - | `""` |
| `Username` | `string` | `writable`, `persistent` | - | `""` |

#### `NMC.WWAN.FallbackAccessPoint` (Instances seen: `1`, Example: `NMC.WWAN.FallbackAccessPoint`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `APN` | `string` | `writable`, `persistent` | - | `""` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `Password` | `string` | `writable`, `persistent` | - | `""` |
| `TriggersList` | `string` | `writable`, `persistent` | - | `""` |
| `Username` | `string` | `writable`, `persistent` | - | `""` |

#### `NMC.WWAN.Gateway` (Instances seen: `1`, Example: `NMC.WWAN.Gateway`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ConnectionType` | `string` | read-write | - | `""` |
| `DetectedIPAddress` | `string` | read-write | - | `""` |
| `DeviceType` | `string` | read-write | - | `""` |
| `IPAddress` | `string` | `read_only` | - | `""` |
| `Interface` | `string` | `writable`, `persistent` | range/len: `0..16` | `"wwan"` |
| `LastModified` | `date_time` | `writable`, `persistent` | - | `"0001-01-01T00:00:00Z"` |
| `Layer2Interface` | `string` | read-write | - | `""` |
| `OUI` | `string` | `writable`, `persistent` | - | `""` |
| `PhysAddress` | `string` | read-write | - | `""` |
| `ProductClass` | `string` | `writable`, `persistent` | - | `""` |
| `SerialNumber` | `string` | `writable`, `persistent` | - | `""` |
| `SignalStrength` | `int32` | read-write | - | `0` |
| `ToolkitType` | `string` | `writable`, `persistent` | - | `""` |

#### `NMC.WWAN.Gobi` (Instances seen: `1`, Example: `NMC.WWAN.Gobi`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `VLANID` | `uint32` | `writable`, `persistent` | - | `699` |

#### `NMC.WWAN.MPTCP.Exception` (Instances seen: `1`, Example: `NMC.WWAN.MPTCP.Exception`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Tag` | `string` | `writable`, `persistent` | - | `""` |

#### `NMC.WWAN.Toolkits` (Instances seen: `1`, Example: `NMC.WWAN.Toolkits`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DeviceType` | `string` | `read_only` | - | `""` |
| `IPAddress` | `string` | `read_only` | - | `""` |
| `Key` | `string` | `read_only` | - | `""` |
| `PhysAddress` | `string` | `read_only` | - | `""` |
| `ProductClass` | `string` | `read_only` | - | `""` |
| `SerialNumber` | `string` | `read_only` | - | `""` |

#### `NMC.Wifi` (Instances seen: `1`, Example: `NMC.Wifi`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AddOnModeState` | `string` | read-write | - | `"Disabled"` |
| `AllowButtonDisable` | `bool` | `writable`, `persistent` | - | `false` |
| `ConfigurationMode` | `bool` | `writable`, `persistent` | - | `true` |
| `CurrentBackhaul` | `string` | `read_only` | - | `"None"` |
| `CurrentState` | `string` | `read_only` | - | `"NoBackhaul"` |
| `DisableLocalWiFi` | `bool` | `writable`, `persistent` | - | `false` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `EnableRadioWhenCombined` | `bool` | `writable`, `persistent` | - | `false` |
| `EnableTarget` | `string` | `read_only` | - | `"Radio"` |
| `PINCode` | `string` | read-write | - | `""` |
| `PairingStatus` | `string` | read-write | - | `"Idle"` |
| `ReadOnlyStatus` | `bool` | `writable`, `persistent` | - | `true` |
| `Scheduler` | `bool` | `read_only` | - | `false` |
| `SchedulingActivationTimeSlots` | `string` | read-write | - | `""` |
| `SchedulingEnabled` | `bool` | read-write | - | `false` |
| `SchedulingOverride` | `bool` | `writable`, `persistent` | - | `false` |
| `Status` | `bool` | `read_only` | - | `true` |
| `TargetStatus` | `bool` | `read_only` | - | `true` |
| `TempEnable` | `bool` | read-write | - | `true` |
| `TriggerAutoChannelSelection` | `bool` | read-write | - | `false` |
| `VAPsEnabled` | `bool` | `read_only` | - | `false` |
| `WPSEnable` | `bool` | `read_only` | - | `true` |
| `WPSMode` | `string` | `read_only` | - | `"Enrollee"` |

#### `NMC.Wifi.Config` (Instances seen: `1`, Example: `NMC.Wifi.Config`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CallSSWOnWPS` | `string` | `writable`, `persistent` | - | `"Never"` |
| `CredentialsSet` | `bool` | `writable`, `persistent` | - | `false` |
| `DelayApDownTime` | `uint32` | `writable`, `persistent` | - | `5000` |
| `DelayEpUpTime` | `uint32` | `writable`, `persistent` | - | `2000` |
| `EnableGlobalOnEnableGuest` | `bool` | `writable`, `persistent` | - | `false` |
| `EnableStateChange` | `bool` | `writable`, `persistent` | - | `true` |
| `EnableVapStateChange` | `bool` | `writable`, `persistent` | - | `true` |
| `EpEnableStateChange` | `bool` | `writable`, `persistent` | - | `true` |
| `EpWpsScanForSecMode` | `bool` | `writable`, `persistent` | - | `false` |
| `EpWpsUseBackhaulCredentials` | `bool` | `writable`, `persistent` | - | `false` |
| `ForwardWPSCredentials` | `bool` | `writable`, `persistent` | - | `true` |
| `MasterEnableVapOn` | `string` | `writable`, `persistent` | - | `"NoBackhaul"` |
| `SlaveEnableRegistrarOn` | `string` | `writable`, `persistent` | - | `"SswSync"` |
| `SlaveEnableVapOn` | `string` | `writable`, `persistent` | - | `"BackhaulUp"` |
| `SlaveRadiosOnWhenCredentialsSet` | `bool` | `writable`, `persistent` | - | `false` |
| `SlaveWifiClientModeEnable` | `bool` | `writable`, `persistent` | - | `false` |
| `ToggleEpOnBackhaulLostEnable` | `bool` | `writable`, `persistent` | - | `false` |
| `ToggleEpOnBackhaulLostMaxNrToggle` | `uint32` | `writable`, `persistent` | - | `0` |
| `ToggleEpOnBackhaulLostTimeout` | `uint32` | `writable`, `persistent` | - | `60` |

#### `NMC.Wifi.Config.EnableConfig` (Instances seen: `1`, Example: `NMC.Wifi.Config.EnableConfig`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DefaultTarget` | `string` | `writable`, `persistent` | - | `"Auto"` |

#### `NMC.Wifi.Config.EnableConfig.Custom` (Instances seen: `1`, Example: `NMC.Wifi.Config.EnableConfig.Custom`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Source` | `string` | `writable`, `persistent` | - | `""` |
| `Target` | `string` | `writable`, `persistent` | - | `"Auto"` |

#### `NMC.Wifi.Stats` (Instances seen: `1`, Example: `NMC.Wifi.Stats`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `TogglesOnBackhaulLost` | `uint32` | `read_only` | - | `0` |

#### `NMC.Wifi.Vendor.BCM` (Instances seen: `1`, Example: `NMC.Wifi.Vendor.BCM`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DebugModeEnable` | `bool` | `writable`, `persistent` | - | `false` |
| `DebugModeStatus` | `bool` | `read_only` | - | `false` |
| `DisableMLO` | `bool` | `writable`, `persistent` | - | `false` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |

#### `NMC.Wifi.WPS` (Instances seen: `1`, Example: `NMC.Wifi.WPS`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CurrentPinCode` | `string` | read-write | - | `""` |
| `PersistentPin` | `string` | `writable`, `persistent` | - | `""` |
| `UsePersistentPin` | `bool` | `writable`, `persistent` | - | `false` |

### 2.3 `Devices` Data Model Objects

#### `Devices.Device` (Instances seen: `1`, Example: `Devices.Device`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Active` | `bool` | `read_only` | - | `false` |
| `DeviceType` | `string` | `read_only`, `persistent` | - | `""` |
| `DiscoverySource` | `string` | `read_only`, `persistent` | - | `""` |
| `FirstSeen` | `date_time` | `read_only`, `persistent` | - | `"0001-01-01T00:00:00Z"` |
| `Key` | `string` | `read_only`, `persistent` | - | `""` |
| `LastChanged` | `date_time` | `writable`, `persistent`, `volatile` | - | `"0001-01-01T00:00:00Z"` |
| `LastConnection` | `date_time` | `writable`, `persistent`, `volatile` | - | `"0001-01-01T00:00:00Z"` |
| `Master` | `string` | `read_only`, `persistent` | - | `""` |
| `Name` | `string` | `read_only`, `persistent` | - | `""` |
| `Tags` | `string` | `writable`, `persistent` | - | `""` |

#### `Devices.Device.<DeviceKey>` (Instances seen: `74`, Example: `Devices.Device.02:00:00:00:01:00`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Active` | `bool` | `read_only` | - | `true` |
| `AuthenticationState` | `bool` | `read_only`, `volatile` | - | `true` |
| `AveragePhyRx` | `uint32` | `read_only`, `volatile` | - | `136` |
| `AveragePhyTx` | `uint32` | `read_only`, `volatile` | - | `144` |
| `AvgSignalStrengthByChain` | `int32` | `read_only`, `volatile` | - | `-72` |
| `BSSID` | `string` | `read_only` | - | `"02:00:00:00:04:0d"` |
| `BootLoaderVersion` | `string` | `read_only` | - | `"0.96.42-sec"` |
| `BusName` | `string` | read-write | - | `"sysbus"` |
| `CatalogID` | `string` | `read_only`, `persistent` | - | `""` |
| `Channel` | `uint32` | `read_only` | - | `11` |
| `ClientID` | `string` | `read_only`, `persistent` | - | `"02:00:00:00:04:06:01"` |
| `ConnectionIPv4Address` | `string` | `read_only` | - | `"203.0.113.250"` |
| `ConnectionIPv6Address` | `string` | `read_only` | - | `"2001:db8:1234::b"` |
| `ConnectionProtocol` | `string` | `read_only` | - | `"ppp"` |
| `ConnectionState` | `string` | `read_only` | - | `"Connected"` |
| `CurrentBitRate` | `uint32` | `read_only` | - | `1000` |
| `CurrentDuplexMode` | `string` | `read_only` | - | `"Full"` |
| `CurrentOperatingChannelBandwidth` | `string` | `read_only` | - | `"20MHz"` |
| `DHCPOption55` | `string` | `read_only`, `persistent` | - | `"[1,3,6,12,15,28,42,66,67,125]"` |
| `DHCPv4DomainName` | `string` | `read_only` | - | `"home"` |
| `DHCPv4ServerEnable` | `bool` | `read_only` | - | `true` |
| `DHCPv4ServerMaxAddress` | `string` | `read_only` | - | `"192.168.2.200"` |
| `DHCPv4ServerMinAddress` | `string` | `read_only` | - | `"192.168.2.1"` |
| `DHCPv4ServerNetmask` | `string` | `read_only` | - | `"255.255.255.0"` |
| `DHCPv4ServerPool` | `string` | `read_only` | - | `"default"` |
| `DNSServers` | `string` | `read_only` | - | `"195.121.1.34,195.121.1.66,2a02:a47f:e000::53,2a02:a47f:e000::54"` |
| `Description` | `string` | `read_only` | - | `"SagemcomFast5359_KPN Sagemcom NL"` |
| `DeviceCategory` | `string` | `read_only`, `persistent` | - | `"unknown"` |
| `DeviceDomain` | `string` | `read_only`, `persistent` | - | `"unknown"` |
| `DeviceId` | `uint8` | `read_only` | - | `48` |
| `DeviceType` | `string` | `read_only`, `persistent` | - | `"SAH HGW"` |
| `DirectoryNumber` | `string` | read-write | - | `"**2"` |
| `DiscoverySource` | `string` | `read_only`, `persistent` | - | `"selfhgw"` |
| `DownlinkBandwidth` | `uint32` | `read_only`, `volatile` | - | `4` |
| `DownlinkMCS` | `uint32` | `read_only`, `volatile` | - | `10` |
| `DownlinkShortGuard` | `bool` | `read_only`, `volatile` | - | `false` |
| `Enable` | `bool` | `read_only` | - | `true` |
| `Enabled` | `bool` | `read_only` | - | `true` |
| `EncryptionMode` | `string` | `read_only`, `volatile` | - | `"AES"` |
| `EndpointType` | `string` | read-write | - | `"SIP"` |
| `EssIdentifier` | `string` | `read_only` | - | `"Primary"` |
| `FirewallLevel` | `string` | `read_only` | - | `"Medium"` |
| `FirstSeen` | `date_time` | `read_only`, `persistent` | - | `"2026-08-22T09:17:58Z"` |
| `HardwareVersion` | `string` | `read_only` | - | `"1.0"` |
| `HeCapabilities` | `string` | `read_only`, `volatile` | - | `"SU-BFR,SU&MU-BFE,TWT_REQ,TWT_RESP"` |
| `HtCapabilities` | `string` | `read_only`, `volatile` | - | `"40MHz,SGI20,SGI40"` |
| `IPAddress` | `string` | read-write | - | `"192.168.2.1"` |
| `IPAddressSource` | `string` | read-write | - | `"DHCP"` |
| `IPTV` | `bool` | `read_only` | - | `true` |
| `InterfaceName` | `string` | `read_only`, `persistent` | - | `"ETH0"` |
| `Internet` | `bool` | `read_only` | - | `true` |
| `IpAddress` | `string` | read-write | - | `""` |
| `Key` | `string` | `read_only`, `persistent` | - | `"02:00:00:00:01:00"` |
| `LastChanged` | `date_time` | `writable`, `persistent`, `volatile` | - | `"2026-10-12T10:19:17Z"` |
| `LastConnection` | `date_time` | `writable`, `persistent`, `volatile` | - | `"2026-08-22T09:17:58Z"` |
| `LastConnectionError` | `string` | `read_only` | - | `"None"` |
| `LastDataDownlinkRate` | `uint32` | `read_only`, `volatile` | - | `2041660` |
| `LastDataUplinkRate` | `uint32` | `read_only`, `volatile` | - | `6000` |
| `Layer2Interface` | `string` | `read_only`, `persistent` | - | `"ETH0"` |
| `LinkBandwidth` | `string` | `read_only`, `volatile` | - | `"160MHz"` |
| `LinkState` | `string` | `read_only` | - | `"up"` |
| `LinkType` | `string` | `read_only` | - | `"ethernet"` |
| `LocalWiFiEnable` | `int8` | `read_only` | range/len: `-1..1` | `1` |
| `LocalWiFiStatus` | `int8` | `read_only` | range/len: `-1..1` | `1` |
| `LocalWiFiTempEnable` | `int8` | `read_only` | range/len: `-1..1` | `1` |
| `Location` | `string` | `read_only`, `persistent` | - | `""` |
| `MACVendor` | `string` | `writable`, `persistent` | - | `""` |
| `Manufacturer` | `string` | `read_only` | - | `"Sagemcom"` |
| `ManufacturerURL` | `string` | read-write | - | `"http://www.lge.com"` |
| `Master` | `string` | `read_only`, `persistent` | - | `"02:00:00:00:01:00"` |
| `MaxBandwidthSupported` | `string` | `read_only`, `volatile` | - | `"160MHz"` |
| `MaxBitRateSupported` | `uint32` | `read_only` | - | `1000` |
| `MaxDownlinkRateReached` | `uint32` | `read_only`, `volatile` | - | `2041660` |
| `MaxDownlinkRateSupported` | `uint32` | `read_only`, `volatile` | - | `1733333` |
| `MaxRxSpatialStreamsSupported` | `uint16` | `read_only`, `volatile` | - | `2` |
| `MaxTxSpatialStreamsSupported` | `uint16` | `read_only`, `volatile` | - | `2` |
| `MaxUplinkRateReached` | `uint32` | `read_only`, `volatile` | - | `97500` |
| `MaxUplinkRateSupported` | `uint32` | `read_only`, `volatile` | - | `1733333` |
| `ModelDescription` | `string` | read-write | - | `"LG WebOSTV DMRplus"` |
| `ModelName` | `string` | `read_only` | - | `"SagemcomFast5359_KPN"` |
| `ModelNumber` | `string` | read-write | - | `"1.0"` |
| `ModelURL` | `string` | read-write | - | `"http://www.lge.com"` |
| `Name` | `string` | `read_only`, `persistent` | - | `"mijnmodem"` |
| `NetDevIndex` | `uint32` | `read_only` | - | `17` |
| `NetDevName` | `string` | `read_only` | - | `"bridge"` |
| `NetDevState` | `string` | `read_only` | - | `"up"` |
| `OUI` | `string` | `read_only`, `persistent` | range/len: `0..6` | `"00029B"` |
| `OperatingClass` | `uint32` | `read_only` | - | `4` |
| `OperatingFrequencyBand` | `string` | `read_only`, `volatile` | - | `"5GHz"` |
| `OperatingStandard` | `string` | `read_only`, `volatile` | - | `"ax"` |
| `OperatingStandards` | `string` | `read_only` | - | `"g,n,ax"` |
| `OperatingSystem` | `string` | `read_only`, `persistent` | - | `"unknown"` |
| `OutgoingTrunkLine` | `string` | read-write | - | `"LINE11"` |
| `Owner` | `string` | `writable`, `persistent` | - | `""` |
| `PairwiseAKM` | `string` | `read_only`, `volatile` | - | `"000FAC00"` |
| `PhysAddress` | `string` | `writable`, `persistent` | - | `"02:00:00:00:03:01"` |
| `Port` | `uint8` | `read_only` | - | `0` |
| `PortState` | `string` | `read_only` | - | `"forwarding"` |
| `PresentationURL` | `string` | read-write | - | `""` |
| `ProductClass` | `string` | `read_only` | - | `"F5359s"` |
| `RemoteGateway` | `string` | `read_only` | - | `"198.51.100.1"` |
| `SSID` | `string` | `read_only` | - | `"KPN_EXAMPLE"` |
| `SecurityModeEnabled` | `string` | `read_only`, `volatile` | - | `"WPA3-Personal"` |
| `SerialNumber` | `string` | `read_only` | - | `"SN0000000000001"` |
| `Server` | `string` | read-write | - | `"WebOS/4.0.0 UPnP/1.0"` |
| `SignalNoiseRatio` | `int32` | `read_only`, `volatile` | - | `21` |
| `SignalStrength` | `int32` | `read_only`, `volatile` | - | `-69` |
| `SoftwareVersion` | `string` | `read_only` | - | `"V12.C.26.04.02"` |
| `SupportedMCS` | `string` | `read_only`, `volatile` | - | `""` |
| `Tags` | `string` | `writable`, `persistent` | - | `"self physical hgw wan sswLocal events"` |
| `Telephony` | `bool` | `read_only` | - | `false` |
| `Type` | `string` | read-write | - | `"urn:lge:device:tv:1"` |
| `UDN` | `string` | read-write | - | `"uuid:caaab97d-3b4f-4e97-b117-fafcf402d7fe"` |
| `UPC` | `string` | read-write | - | `"DEVICE_1"` |
| `USBHost` | `string` | `read_only` | - | `"sysbus.USBHosts.Host.1"` |
| `UniqueID` | `string` | `read_only`, `persistent` | - | `"urn:uuid:53ddd5a6-dbe2-4749-97d6-3bb1707e2408"` |
| `UplinkBandwidth` | `uint32` | `read_only`, `volatile` | - | `1` |
| `UplinkMCS` | `uint32` | `read_only`, `volatile` | - | `3` |
| `UplinkShortGuard` | `bool` | `read_only`, `volatile` | - | `true` |
| `User` | `string` | `read_only` | - | `""` |
| `UserClassID` | `string` | `read_only`, `persistent` | - | `""` |
| `VendorCapabilities` | `string` | `read_only`, `volatile` | - | `""` |
| `VendorClassID` | `string` | `read_only`, `persistent` | - | `"IPTV_STB_ARRIS_VIP5202"` |
| `Version` | `string` | `read_only` | - | `"MAC-QCA7500-2.7.0.44-02-20190123-CS"` |
| `VhtCapabilities` | `string` | `read_only`, `volatile` | - | `"SGI80,SGI160,SU-BFR,SU-BFE,MU-BFE"` |

#### `Devices.Device.<DeviceKey>.BDD` (Instances seen: `35`, Example: `Devices.Device.02:00:00:00:03:01.BDD`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BDDLastSyncTimestamp` | `date_time` | `read_only`, `persistent` | - | `"0001-01-01T00:00:00Z"` |
| `BDDRequestsAnswered` | `uint64` | `read_only`, `persistent` | - | `0` |
| `BDDRequestsFailed` | `uint64` | `read_only`, `persistent` | - | `0` |
| `BDDRequestsSent` | `uint64` | `read_only`, `persistent` | - | `0` |
| `CloudVersion` | `string` | `read_only`, `persistent` | - | `""` |
| `DeviceCategory` | `string` | `read_only`, `persistent` | - | `""` |
| `DeviceName` | `string` | `read_only`, `persistent` | - | `""` |
| `DeviceType` | `string` | `read_only`, `persistent` | - | `""` |
| `MACVendor` | `string` | `read_only`, `persistent` | - | `""` |
| `Manufacturer` | `string` | `read_only`, `persistent` | - | `""` |
| `ModelName` | `string` | `read_only`, `persistent` | - | `""` |
| `OperatingSystem` | `string` | `read_only`, `persistent` | - | `""` |
| `PerformManualLookup` | `bool` | read-write | - | `false` |
| `SoftwareVersion` | `string` | `read_only`, `persistent` | - | `""` |

#### `Devices.Device.<DeviceKey>.CatalogIDs` (Instances seen: `2`, Example: `Devices.Device.02:00:00:00:04:01.CatalogIDs`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Priority` | `uint32` | `read_only`, `persistent` | range/len: `0..100` | `100` |
| `Source` | `string` | `read_only`, `persistent` | - | `""` |
| `Value` | `string` | `read_only`, `persistent` | - | `""` |

#### `Devices.Device.<DeviceKey>.Config` (Instances seen: `6`, Example: `Devices.Device._02:00:00:00:02:00_vap2g0priv.Config`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `int8` | read-write | range/len: `-1..1` | `-1` |

#### `Devices.Device.<DeviceKey>.DeviceCategories` (Instances seen: `2`, Example: `Devices.Device.02:00:00:00:04:01.DeviceCategories`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Priority` | `uint32` | `read_only`, `persistent` | range/len: `0..100` | `100` |
| `Source` | `string` | `read_only`, `persistent` | - | `""` |
| `Value` | `string` | `read_only`, `persistent` | - | `""` |

#### `Devices.Device.<DeviceKey>.DeviceDomains` (Instances seen: `2`, Example: `Devices.Device.02:00:00:00:04:01.DeviceDomains`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Priority` | `uint32` | `read_only`, `persistent` | range/len: `0..100` | `100` |
| `Source` | `string` | `read_only`, `persistent` | - | `""` |
| `Value` | `string` | `read_only`, `persistent` | - | `""` |

#### `Devices.Device.<DeviceKey>.DeviceTypes` (Instances seen: `74`, Example: `Devices.Device.02:00:00:00:01:00.DeviceTypes`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Source` | `string` | `read_only`, `persistent` | - | `""` |
| `Type` | `string` | `read_only`, `persistent` | - | `""` |

#### `Devices.Device.<DeviceKey>.DeviceTypes.<DeviceTypesKey>` (Instances seen: `66`, Example: `Devices.Device.02:00:00:00:01:00.DeviceTypes.default`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Source` | `string` | `read_only`, `persistent` | - | `"default"` |
| `Type` | `string` | `read_only`, `persistent` | - | `"SAH HGW"` |

#### `Devices.Device.<DeviceKey>.Groups` (Instances seen: `40`, Example: `Devices.Device.02:00:00:00:01:00.Groups`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Group` | `string` | read-write | - | `""` |

#### `Devices.Device.<DeviceKey>.IPv4Address` (Instances seen: `36`, Example: `Devices.Device.02:00:00:00:03:01.IPv4Address`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Address` | `string` | read-write | - | `""` |
| `AddressSource` | `string` | read-write | - | `""` |
| `Reserved` | `bool` | read-write | - | `false` |
| `Scope` | `string` | read-write | - | `""` |
| `Status` | `string` | read-write | - | `""` |

#### `Devices.Device.<DeviceKey>.IPv4Address.<IPv4AddressKey>` (Instances seen: `14`, Example: `Devices.Device.02:00:00:00:03:01.IPv4Address.192_168_2_1`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Address` | `string` | read-write | - | `"192.168.2.1"` |
| `AddressSource` | `string` | read-write | - | `"DHCP"` |
| `Reserved` | `bool` | read-write | - | `true` |
| `Scope` | `string` | read-write | - | `"global"` |
| `Status` | `string` | read-write | - | `"reachable"` |

#### `Devices.Device.<DeviceKey>.IPv6Address` (Instances seen: `36`, Example: `Devices.Device.02:00:00:00:03:01.IPv6Address`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Address` | `string` | read-write | - | `""` |
| `AddressSource` | `string` | read-write | - | `""` |
| `Scope` | `string` | read-write | - | `""` |
| `Status` | `string` | read-write | - | `""` |

#### `Devices.Device.<DeviceKey>.IPv6Address.<IPv6AddressKey>` (Instances seen: `27`, Example: `Devices.Device.02:00:00:00:03:01.IPv6Address.fe80::200:ff:fe00:3`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Address` | `string` | read-write | - | `"fe80::200:ff:fe00:3"` |
| `AddressSource` | `string` | read-write | - | `"Static"` |
| `Scope` | `string` | read-write | - | `"link"` |
| `Status` | `string` | read-write | - | `"reachable"` |

#### `Devices.Device.<DeviceKey>.LDevice` (Instances seen: `74`, Example: `Devices.Device.02:00:00:00:01:00.LDevice`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Type` | `string` | `read_only` | - | `""` |

#### `Devices.Device.<DeviceKey>.LDevice.<LDeviceKey>` (Instances seen: `61`, Example: `Devices.Device.02:00:00:00:01:00.LDevice.sysbus_USBHost`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Type` | `string` | `read_only` | - | `"default"` |

#### `Devices.Device.<DeviceKey>.Locations` (Instances seen: `40`, Example: `Devices.Device.02:00:00:00:01:00.Locations`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Location` | `string` | read-write | - | `""` |

#### `Devices.Device.<DeviceKey>.Manufacturers` (Instances seen: `2`, Example: `Devices.Device.02:00:00:00:04:01.Manufacturers`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Priority` | `uint32` | `read_only`, `persistent` | range/len: `0..100` | `100` |
| `Source` | `string` | `read_only`, `persistent` | - | `""` |
| `Value` | `string` | `read_only`, `persistent` | - | `""` |

#### `Devices.Device.<DeviceKey>.Manufacturers.<ManufacturersKey>` (Instances seen: `2`, Example: `Devices.Device.02:00:00:00:04:01.Manufacturers.homeplug_av`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Priority` | `uint32` | `read_only`, `persistent` | range/len: `0..100` | `1` |
| `Source` | `string` | `read_only`, `persistent` | - | `"homeplug_av"` |
| `Value` | `string` | `read_only`, `persistent` | - | `"KPN DVS 1200 [MT2791]"` |

#### `Devices.Device.<DeviceKey>.ModelNames` (Instances seen: `2`, Example: `Devices.Device.02:00:00:00:04:01.ModelNames`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Priority` | `uint32` | `read_only`, `persistent` | range/len: `0..100` | `100` |
| `Source` | `string` | `read_only`, `persistent` | - | `""` |
| `Value` | `string` | `read_only`, `persistent` | - | `""` |

#### `Devices.Device.<DeviceKey>.Names` (Instances seen: `74`, Example: `Devices.Device.02:00:00:00:01:00.Names`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Name` | `string` | `read_only`, `persistent` | - | `""` |
| `Source` | `string` | `read_only`, `persistent` | - | `""` |
| `Suffix` | `string` | `read_only`, `persistent` | - | `""` |

#### `Devices.Device.<DeviceKey>.Names.<NamesKey>` (Instances seen: `121`, Example: `Devices.Device.02:00:00:00:01:00.Names.default`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Name` | `string` | `read_only`, `persistent` | - | `"mijnmodem"` |
| `Source` | `string` | `read_only`, `persistent` | - | `"default"` |
| `Suffix` | `string` | `read_only`, `persistent` | - | `"24"` |

#### `Devices.Device.<DeviceKey>.OperatingSystems` (Instances seen: `2`, Example: `Devices.Device.02:00:00:00:04:01.OperatingSystems`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Priority` | `uint32` | `read_only`, `persistent` | range/len: `0..100` | `100` |
| `Source` | `string` | `read_only`, `persistent` | - | `""` |
| `Value` | `string` | `read_only`, `persistent` | - | `""` |

#### `Devices.Device.<DeviceKey>.Priority` (Instances seen: `35`, Example: `Devices.Device.02:00:00:00:03:01.Priority`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Configuration` | `string` | `read_only`, `persistent` | - | `"Automatic"` |
| `Type` | `string` | `read_only`, `persistent` | - | `"BestEffort"` |

#### `Devices.Device.<DeviceKey>.SSW` (Instances seen: `2`, Example: `Devices.Device.02:00:00:00:01:00.SSW`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Capabilities` | `string` | `read_only` | - | `"Master"` |
| `CommonName` | `string` | `read_only` | - | `"02:00:00:00:02:00"` |
| `CurrentMode` | `string` | `read_only` | - | `"Master"` |
| `FirmwareImageStatus` | `string` | `read_only` | - | `""` |
| `LastCheckTime` | `date_time` | `read_only`, `volatile` | - | `"2026-10-28T01:10:04Z"` |
| `LocalUplinkInterface` | `string` | `read_only` | - | `"_02:00:00:00:02:00_eth0"` |
| `Manufacturer` | `string` | `read_only` | - | `"Arcadyan"` |
| `ModelName` | `string` | `read_only` | - | `"WE410443B-99s"` |
| `PairingTime` | `date_time` | `read_only` | - | `"2026-10-27T01:13:18Z"` |
| `Protocol` | `string` | `read_only` | - | `"MQTT"` |
| `SerialNumber` | `string` | `read_only` | - | `"SN00000002"` |
| `SoftwareVersion` | `string` | `read_only` | - | `"SW1.C.25.14.02"` |
| `State` | `string` | `read_only` | - | `"Synced"` |
| `SupportedAPBands` | `string` | `read_only` | - | `"2.4GHz,5GHz"` |
| `SupportedEndpointBands` | `string` | `read_only` | - | `"5GHz"` |
| `UplinkType` | `string` | `read_only` | - | `"Ethernet"` |

#### `Devices.Device.<DeviceKey>.SSW.LED` (Instances seen: `1`, Example: `Devices.Device.02:00:00:00:02:00.SSW.LED`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Brightness` | `uint8` | read-write | - | `255` |

#### `Devices.Device.<DeviceKey>.SSWSta` (Instances seen: `27`, Example: `Devices.Device.02:00:00:00:04:05.SSWSta`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AssociationMACAddress` | `string` | `read_only` | - | `"02:00:00:00:03:05"` |
| `AvgSteeringTime` | `uint16` | `read_only` | - | `22595` |
| `FailedSteerCount` | `uint16` | `read_only` | - | `1` |
| `MaxNumberOfAffiliatedSta` | `uint16` | `read_only` | - | `0` |
| `ReconnectClass` | `string` | `read_only` | - | `""` |
| `SuccessSteerCount` | `uint16` | `read_only` | - | `11` |
| `SupportedMLOModes` | `string` | `read_only` | - | `""` |
| `SupportedRadioStandards` | `string` | `read_only` | - | `"a,n,ac"` |
| `SupportedStandards` | `string` | `read_only` | - | `"80211k,80211v,80211u,80211w"` |
| `SupportedUNIIBands` | `string` | `read_only` | - | `"U-NII-1,U-NII-2C"` |
| `Supports24GHz` | `bool` | `read_only` | - | `true` |
| `Supports5GHz` | `bool` | `read_only` | - | `true` |
| `Supports6GHz` | `bool` | `read_only` | - | `true` |
| `VendorSpecificElementOUIList` | `string` | `read_only` | - | `"00:0C:43,00:0C:E7,00:50:F2,50:6F:9A"` |

#### `Devices.Device.<DeviceKey>.Security` (Instances seen: `34`, Example: `Devices.Device.02:00:00:00:03:01.Security`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Algorithm` | `string` | `read_only`, `persistent` | - | `"Weight"` |
| `Score` | `uint32` | `writable`, `persistent` | - | `100` |

#### `Devices.Device.<DeviceKey>.Security.Scores` (Instances seen: `34`, Example: `Devices.Device.02:00:00:00:03:01.Security.Scores`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Priority` | `uint32` | read-write | - | `0` |
| `Score` | `uint32` | read-write | - | `0` |
| `Source` | `string` | read-write | - | `""` |
| `Weight` | `uint32` | read-write | - | `1` |

#### `Devices.Device.<DeviceKey>.Service` (Instances seen: `6`, Example: `Devices.Device.uuid:caaab97d-3b4f-4e97-b117-fafcf402d7fe.Service`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ControlURL` | `string` | read-write | - | `""` |
| `EventSubURL` | `string` | read-write | - | `""` |
| `SCPDURL` | `string` | read-write | - | `""` |
| `ServiceId` | `string` | read-write | - | `""` |
| `ServiceType` | `string` | read-write | - | `""` |

#### `Devices.Device.<DeviceKey>.Service.<ServiceKey>` (Instances seen: `7`, Example: `Devices.Device.uuid:caaab97d-3b4f-4e97-b117-fafcf402d7fe.Service.1`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ControlURL` | `string` | read-write | - | `"/virtualService/caaab97d-3b4f-4e97-b117-fafcf402d7fe/control.xml"` |
| `EventSubURL` | `string` | read-write | - | `"/virtualService/caaab97d-3b4f-4e97-b117-fafcf402d7fe/event.xml"` |
| `SCPDURL` | `string` | read-write | - | `"/virtualService/caaab97d-3b4f-4e97-b117-fafcf402d7fe/scpd.xml"` |
| `ServiceId` | `string` | read-write | - | `"urn:lge:serviceId:virtualSvc-0000-0001"` |
| `ServiceType` | `string` | read-write | - | `"urn:lge:service:virtualSvc:1"` |

#### `Devices.Device.<DeviceKey>.SoftwareVersions` (Instances seen: `2`, Example: `Devices.Device.02:00:00:00:04:01.SoftwareVersions`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Priority` | `uint32` | `read_only`, `persistent` | range/len: `0..100` | `100` |
| `Source` | `string` | `read_only`, `persistent` | - | `""` |
| `Value` | `string` | `read_only`, `persistent` | - | `""` |

#### `Devices.Device.<DeviceKey>.UDevice` (Instances seen: `74`, Example: `Devices.Device.02:00:00:00:01:00.UDevice`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Type` | `string` | `read_only` | - | `""` |

#### `Devices.Device.<DeviceKey>.UDevice.<UDeviceKey>` (Instances seen: `61`, Example: `Devices.Device.02:00:00:00:03:01.UDevice.ETH0`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Type` | `string` | `read_only` | - | `"ethernet"` |

#### `Devices.Device.<DeviceKey>.UserAgents` (Instances seen: `35`, Example: `Devices.Device.02:00:00:00:03:01.UserAgents`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `LastSeen` | `date_time` | `read_only`, `persistent`, `volatile` | - | `"0001-01-01T00:00:00Z"` |
| `Source` | `string` | `read_only`, `persistent` | range/len: `0..64` | `""` |
| `Type` | `string` | `writable`, `persistent` | range/len: `0..64` | `""` |
| `UserAgent` | `string` | `writable`, `persistent` | range/len: `0..256` | `""` |

#### `Devices.Device.<DeviceKey>.WANAccess` (Instances seen: `35`, Example: `Devices.Device.02:00:00:00:03:01.WANAccess`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BlockedReasons` | `string` | `read_only` | - | `""` |

#### `Devices.Device.<DeviceKey>.WPS` (Instances seen: `14`, Example: `Devices.Device.vap2g0priv.WPS`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `read_only` | - | `true` |
| `PairingInProgress` | `bool` | `read_only` | - | `false` |

#### `Devices.Device.<DeviceKey>.WiFiStaStats` (Instances seen: `26`, Example: `Devices.Device.02:00:00:00:04:15.WiFiStaStats`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `EhtCapabilities` | `string` | `read_only`, `volatile` | - | `""` |
| `MLOMode` | `string` | `read_only`, `volatile` | - | `"Unknown"` |
| `OperatingFrequencyBandList` | `string` | `read_only`, `volatile` | - | `""` |

#### `Devices.Device.<DeviceKey>.WiFiStaStats.AffiliatedSta` (Instances seen: `26`, Example: `Devices.Device.02:00:00:00:04:15.WiFiStaStats.AffiliatedSta`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `APName` | `string` | `read_only`, `volatile` | - | `""` |
| `FrequencyBand` | `string` | `read_only`, `volatile` | - | `""` |
| `MACAddress` | `string` | `read_only`, `volatile` | - | `""` |
| `MaxBandwidthSupported` | `string` | `read_only`, `volatile` | - | `""` |
| `SignalStrength` | `int32` | `read_only`, `volatile` | - | `0` |
| `SignalStrengthByChain` | `int32` | `read_only`, `volatile` | - | `0` |

#### `Devices.Device.<DeviceKey>.mDNSRecord` (Instances seen: `2`, Example: `Devices.Device.02:00:00:00:03:07.mDNSRecord`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Entry` | `string` | `writable`, `persistent` | - | `""` |
| `Type` | `string` | `writable`, `persistent` | - | `""` |
| `Value` | `string` | `writable`, `persistent` | - | `""` |

#### `Devices.Device.<DeviceKey>.mDNSService` (Instances seen: `2`, Example: `Devices.Device.02:00:00:00:03:07.mDNSService`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Domain` | `string` | `writable`, `persistent` | - | `""` |
| `Name` | `string` | `writable`, `persistent` | - | `""` |
| `Port` | `string` | `writable`, `persistent` | - | `""` |
| `ServiceName` | `string` | `writable`, `persistent` | - | `""` |
| `Text` | `string` | `writable`, `persistent` | - | `""` |

#### `Devices.Device.<DeviceKey>.mDNSService.<mDNSServiceKey>` (Instances seen: `1`, Example: `Devices.Device.02:00:00:00:02:00.mDNSService._http__tcp`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Domain` | `string` | `writable`, `persistent` | - | `"local"` |
| `Name` | `string` | `writable`, `persistent` | - | `"SW1"` |
| `Port` | `string` | `writable`, `persistent` | - | `"80"` |
| `ServiceName` | `string` | `writable`, `persistent` | - | `"_http._tcp"` |
| `Text` | `string` | `writable`, `persistent` | - | `""` |

#### `Devices.Device.DeviceTypes` (Instances seen: `1`, Example: `Devices.Device.DeviceTypes`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Source` | `string` | `read_only`, `persistent` | - | `""` |
| `Type` | `string` | `read_only`, `persistent` | - | `""` |

#### `Devices.Device.LDevice` (Instances seen: `1`, Example: `Devices.Device.LDevice`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Type` | `string` | `read_only` | - | `""` |

#### `Devices.Device.Names` (Instances seen: `1`, Example: `Devices.Device.Names`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Name` | `string` | `read_only`, `persistent` | - | `""` |
| `Source` | `string` | `read_only`, `persistent` | - | `""` |
| `Suffix` | `string` | `read_only`, `persistent` | - | `""` |

#### `Devices.Device.UDevice` (Instances seen: `1`, Example: `Devices.Device.UDevice`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Type` | `string` | `read_only` | - | `""` |

### 2.4 `Firewall` Data Model Objects

#### `Firewall` (Instances seen: `1`, Example: `Firewall`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AdvancedIPv6Level` | `string` | `writable`, `persistent` | - | `"Medium"` |
| `AdvancedLevel` | `string` | `writable`, `persistent` | - | `"Medium"` |
| `ChainNumberOfEntries` | `uint32` | `read_only` | - | `20` |
| `ExcludedOriginsPCP` | `string` | `writable`, `persistent` | - | `""` |
| `ListNumberOfEntries` | `uint32` | `read_only` | - | `5` |
| `PinholeNumberOfEntries` | `uint32` | `read_only` | - | `1` |
| `ProtocolForwardingNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `Status` | `string` | `read_only` | - | `"Enabled"` |
| `UpnpPortForwardingEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `UpnpPortForwardingStatus` | `bool` | `read_only` | - | `true` |

#### `Firewall.ConnectionTracking.SIP` (Instances seen: `1`, Example: `Firewall.ConnectionTracking.SIP`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DirectMedia` | `bool` | `writable`, `persistent` | - | `false` |
| `DirectSignaling` | `bool` | `writable`, `persistent` | - | `false` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `Ports` | `string` | `writable`, `persistent` | range/len: `0..65535` | `"5060,5061"` |
| `TimeOut` | `uint32` | `writable`, `persistent` | - | `0` |

#### `Firewall.DMZ` (Instances seen: `1`, Example: `Firewall.DMZ`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DestinationIPAddress` | `string` | `writable`, `persistent` | - | `""` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `SourceInterface` | `string` | `writable`, `persistent` | - | `""` |
| `SourcePrefix` | `string` | `writable`, `persistent` | - | `""` |
| `Status` | `string` | `read_only` | - | `"Disabled"` |

#### `Firewall.DMZ.<DMZKey>` (Instances seen: `1`, Example: `Firewall.DMZ.webui`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DestinationIPAddress` | `string` | `writable`, `persistent` | - | `"192.168.2.1"` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `SourceInterface` | `string` | `writable`, `persistent` | - | `"data"` |
| `SourcePrefix` | `string` | `writable`, `persistent` | - | `""` |
| `Status` | `string` | `read_only` | - | `"Enabled"` |

#### `Firewall.Level` (Instances seen: `1`, Example: `Firewall.Level`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Chain` | `string` | `read_only` | range/len: `0..64` | `""` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `Name` | `string` | `read_only` | range/len: `0..28` | `""` |
| `ReverseChain` | `string` | `read_only` | range/len: `0..64` | `""` |

#### `Firewall.Level.<LevelKey>` (Instances seen: `5`, Example: `Firewall.Level.High`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Chain` | `string` | `read_only` | range/len: `0..64` | `"Firewall.Chain.Medium_In"` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `Name` | `string` | `read_only` | range/len: `0..28` | `"High"` |
| `ReverseChain` | `string` | `read_only` | range/len: `0..64` | `"Firewall.Chain.High"` |

#### `Firewall.LevelIPv6` (Instances seen: `1`, Example: `Firewall.LevelIPv6`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Chain` | `string` | `read_only` | range/len: `0..64` | `""` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `Name` | `string` | `read_only` | range/len: `0..28` | `""` |
| `ReverseChain` | `string` | `read_only` | range/len: `0..64` | `""` |

#### `Firewall.LevelIPv6.<LevelIPv6Key>` (Instances seen: `5`, Example: `Firewall.LevelIPv6.High`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Chain` | `string` | `read_only` | range/len: `0..64` | `"Firewall.Chain.High_In"` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `Name` | `string` | `read_only` | range/len: `0..28` | `"High"` |
| `ReverseChain` | `string` | `read_only` | range/len: `0..64` | `"Firewall.Chain.High_Out"` |

#### `Firewall.List` (Instances seen: `1`, Example: `Firewall.List`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ChainName` | `string` | `writable`, `persistent` | range/len: `0..64` | `""` |
| `DefaultPolicy` | `string` | `writable`, `persistent` | - | `"Drop"` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `ListEntryNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `Name` | `string` | `writable`, `persistent` | range/len: `0..28` | `""` |
| `TableName` | `string` | `writable`, `persistent` | - | `"filter"` |
| `TargetChain` | `string` | `writable`, `persistent` | range/len: `0..64` | `""` |

#### `Firewall.List.<ListKey>` (Instances seen: `5`, Example: `Firewall.List.MPTCP_WhiteList`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ChainName` | `string` | `writable`, `persistent` | range/len: `0..64` | `"PREROUTING_MPTCP_WL"` |
| `DefaultPolicy` | `string` | `writable`, `persistent` | - | `"TargetChain"` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `ListEntryNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `Name` | `string` | `writable`, `persistent` | range/len: `0..28` | `"MPTCP_WhiteList"` |
| `TableName` | `string` | `writable`, `persistent` | - | `"nat"` |
| `TargetChain` | `string` | `writable`, `persistent` | range/len: `0..64` | `"PREROUTING_MPTCP_Redirect"` |

#### `Firewall.List.<ListKey>.Entry` (Instances seen: `5`, Example: `Firewall.List.MPTCP_WhiteList.Entry`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DestinationPrefix` | `string` | read-write | - | `""` |
| `Enable` | `bool` | read-write | - | `true` |
| `Id` | `string` | read-write | - | `""` |
| `Protocol` | `string` | read-write | - | `""` |
| `SourcePrefix` | `string` | read-write | - | `""` |
| `Status` | `string` | `read_only` | - | `"Disabled"` |

#### `Firewall.List.Entry` (Instances seen: `1`, Example: `Firewall.List.Entry`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DestinationPrefix` | `string` | read-write | - | `""` |
| `Enable` | `bool` | read-write | - | `true` |
| `Id` | `string` | read-write | - | `""` |
| `Protocol` | `string` | read-write | - | `""` |
| `SourcePrefix` | `string` | read-write | - | `""` |
| `Status` | `string` | `read_only` | - | `"Disabled"` |

#### `Firewall.PCP` (Instances seen: `1`, Example: `Firewall.PCP`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | read-write | - | `false` |
| `Interface` | `string` | `writable`, `persistent` | - | `"data"` |
| `MAPNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `PCPServer` | `string` | `writable`, `persistent` | - | `""` |
| `PCPServerMaxlifetime` | `uint32` | `writable`, `persistent` | - | `0` |
| `PCPServerMinlifetime` | `uint32` | `writable`, `persistent` | - | `0` |
| `PCPVersion` | `uint32` | `writable`, `persistent` | range/len: `0..2` | `2` |
| `PeerNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `Status` | `string` | `read_only` | - | `"PCP_INIT"` |
| `WANIPAddress` | `string` | `read_only` | - | `""` |

#### `Firewall.PCP.MAP` (Instances seen: `1`, Example: `Firewall.PCP.MAP`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ActiveLifetime` | `uint32` | `read_only` | - | `0` |
| `AssignedLifetime` | `uint32` | read-write | - | `0` |
| `Enable` | `bool` | read-write | - | `false` |
| `ExternalIPAddress` | `string` | `writable`, `persistent` | - | `""` |
| `ExternalPort` | `uint16` | `writable`, `persistent` | - | `0` |
| `FilterNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `InternalIPAddress` | `string` | `writable`, `persistent` | - | `""` |
| `InternalPort` | `uint16` | `writable`, `persistent` | - | `0` |
| `Lifetime` | `uint32` | `writable`, `persistent` | - | `0` |
| `Nonce` | `string` | `writable`, `persistent` | - | `""` |
| `PCPStatus` | `string` | read-write | - | `"INIT"` |
| `ProposedExternalIPAddress` | `string` | `writable`, `persistent` | - | `""` |
| `ProposedExternalPort` | `uint16` | `writable`, `persistent` | - | `0` |
| `Protocol` | `uint8` | `writable`, `persistent` | - | `0` |
| `Status` | `bool` | read-write | - | `false` |
| `UPnPv1Compat` | `bool` | read-write | - | `false` |

#### `Firewall.PCP.MAP.Filter` (Instances seen: `1`, Example: `Firewall.PCP.MAP.Filter`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `IPAddress` | `string` | `writable`, `persistent` | - | `""` |
| `Prefix` | `uint32` | `writable`, `persistent` | range/len: `0..32` | `32` |
| `RemotePort` | `uint16` | `writable`, `persistent` | - | `0` |

#### `Firewall.PCP.Peer` (Instances seen: `1`, Example: `Firewall.PCP.Peer`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ActiveLifetime` | `uint32` | `read_only` | - | `0` |
| `AssignedLifetime` | `uint32` | read-write | - | `0` |
| `Enable` | `bool` | read-write | - | `false` |
| `ExternalIPAddress` | `string` | read-write | - | `""` |
| `ExternalPort` | `uint16` | read-write | - | `0` |
| `InternalIPAddress` | `string` | read-write | - | `""` |
| `InternalPort` | `uint16` | read-write | - | `0` |
| `Lifetime` | `uint32` | read-write | - | `0` |
| `Name` | `string` | read-write | - | `""` |
| `Nonce` | `string` | read-write | - | `""` |
| `PCPStatus` | `string` | read-write | - | `"INIT"` |
| `Protocol` | `uint8` | read-write | - | `0` |
| `RemoteIPAddress` | `string` | read-write | - | `""` |
| `RemotePort` | `uint16` | read-write | - | `0` |
| `Status` | `bool` | read-write | - | `false` |

#### `Firewall.PCP.Stats` (Instances seen: `1`, Example: `Firewall.PCP.Stats`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `FailurePCPMAPCount` | `uint32` | `read_only` | - | `0` |
| `SuccessPCPMAPCount` | `uint32` | `read_only` | - | `0` |

#### `Firewall.PCP.Transmission` (Instances seen: `1`, Example: `Firewall.PCP.Transmission`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `IRT` | `uint32` | `writable`, `persistent` | - | `3` |
| `MRC` | `uint32` | `writable`, `persistent` | - | `4` |
| `MRD` | `uint32` | `writable`, `persistent` | - | `0` |
| `MRT` | `uint32` | `writable`, `persistent` | - | `1024` |

#### `Firewall.Pinhole` (Instances seen: `1`, Example: `Firewall.Pinhole`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Description` | `string` | `writable`, `persistent` | range/len: `0..256` | `""` |
| `DestinationIPAddress` | `string` | `writable`, `persistent` | - | `""` |
| `DestinationMACAddress` | `string` | `writable`, `persistent` | - | `""` |
| `DestinationPort` | `string` | `writable`, `persistent` | - | `""` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `IPVersion` | `int32` | `writable`, `persistent` | - | `6` |
| `Id` | `string` | `writable`, `persistent` | range/len: `0..64` | `""` |
| `Origin` | `string` | `writable`, `persistent` | - | `"webui"` |
| `Protocol` | `string` | `writable`, `persistent` | - | `""` |
| `SourceInterface` | `string` | `writable`, `persistent` | - | `"data"` |
| `SourcePort` | `string` | `writable`, `persistent` | - | `""` |
| `SourcePrefix` | `string` | `writable`, `persistent` | - | `""` |
| `Status` | `string` | `read_only` | - | `"Disabled"` |

#### `Firewall.Pinhole.<PinholeKey>` (Instances seen: `1`, Example: `Firewall.Pinhole.webui_1`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Description` | `string` | `writable`, `persistent` | range/len: `0..256` | `"ipv6_dmz"` |
| `DestinationIPAddress` | `string` | `writable`, `persistent` | - | `"2001:db8:1234::d"` |
| `DestinationMACAddress` | `string` | `writable`, `persistent` | - | `""` |
| `DestinationPort` | `string` | `writable`, `persistent` | - | `"1-65535"` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `IPVersion` | `int32` | `writable`, `persistent` | - | `6` |
| `Id` | `string` | `writable`, `persistent` | range/len: `0..64` | `"webui_1"` |
| `Origin` | `string` | `writable`, `persistent` | - | `"webui"` |
| `Protocol` | `string` | `writable`, `persistent` | - | `"6,17"` |
| `SourceInterface` | `string` | `writable`, `persistent` | - | `"data"` |
| `SourcePort` | `string` | `writable`, `persistent` | - | `""` |
| `SourcePrefix` | `string` | `writable`, `persistent` | - | `""` |
| `Status` | `string` | `read_only` | - | `"Enabled"` |

#### `Firewall.PortForwarding` (Instances seen: `1`, Example: `Firewall.PortForwarding`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Description` | `string` | `writable`, `persistent` | range/len: `0..256` | `""` |
| `DestinationIPAddress` | `string` | `writable`, `persistent` | - | `""` |
| `DestinationMACAddress` | `string` | `writable`, `persistent` | - | `""` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `ExternalPort` | `string` | `writable`, `persistent` | - | `""` |
| `ExternalPortEndRange` | `uint32` | `writable`, `persistent` | - | `0` |
| `HairpinNAT` | `bool` | `writable`, `persistent` | - | `true` |
| `Id` | `string` | `writable`, `persistent` | range/len: `0..64` | `""` |
| `InternalPort` | `string` | `writable`, `persistent` | - | `""` |
| `LeaseDuration` | `uint32` | `writable`, `persistent` | - | `0` |
| `Origin` | `string` | `writable`, `persistent` | - | `"cwmp"` |
| `Protocol` | `string` | `writable`, `persistent` | - | `""` |
| `SourceInterface` | `string` | `writable`, `persistent` | - | `"data"` |
| `SourcePrefix` | `string` | `writable`, `persistent` | - | `""` |
| `Status` | `string` | `read_only` | - | `"Disabled"` |
| `SymmetricSNAT` | `bool` | `writable`, `persistent` | - | `false` |
| `UPnPV1Compat` | `bool` | `writable`, `persistent` | - | `false` |

#### `Firewall.PortForwarding.<PortForwardingKey>` (Instances seen: `5`, Example: `Firewall.PortForwarding.webui_HTTP`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Description` | `string` | `writable`, `persistent` | range/len: `0..256` | `"HTTP"` |
| `DestinationIPAddress` | `string` | `writable`, `persistent` | - | `"192.168.2.1"` |
| `DestinationMACAddress` | `string` | `writable`, `persistent` | - | `""` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `ExternalPort` | `string` | `writable`, `persistent` | - | `"80"` |
| `ExternalPortEndRange` | `uint32` | `writable`, `persistent` | - | `0` |
| `HairpinNAT` | `bool` | `writable`, `persistent` | - | `true` |
| `Id` | `string` | `writable`, `persistent` | range/len: `0..64` | `"webui_HTTP"` |
| `InternalPort` | `string` | `writable`, `persistent` | - | `"80"` |
| `LeaseDuration` | `uint32` | `writable`, `persistent` | - | `0` |
| `Origin` | `string` | `writable`, `persistent` | - | `"webui"` |
| `Protocol` | `string` | `writable`, `persistent` | - | `"6,17"` |
| `SourceInterface` | `string` | `writable`, `persistent` | - | `"data"` |
| `SourcePrefix` | `string` | `writable`, `persistent` | - | `""` |
| `Status` | `string` | `read_only` | - | `"Enabled"` |
| `SymmetricSNAT` | `bool` | `writable`, `persistent` | - | `false` |
| `UPnPV1Compat` | `bool` | `writable`, `persistent` | - | `false` |

#### `Firewall.ProtocolForwarding` (Instances seen: `1`, Example: `Firewall.ProtocolForwarding`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Description` | `string` | `writable`, `persistent` | range/len: `0..256` | `""` |
| `DestinationIPAddress` | `string` | `writable`, `persistent` | - | `""` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `Id` | `string` | `writable`, `persistent` | range/len: `0..64` | `""` |
| `Protocol` | `string` | `writable`, `persistent` | - | `""` |
| `SourceInterface` | `string` | `writable`, `persistent` | - | `"data"` |
| `SourcePrefix` | `string` | `writable`, `persistent` | - | `""` |
| `Status` | `string` | `read_only` | - | `"Disabled"` |

#### `Firewall.Redirect` (Instances seen: `1`, Example: `Firewall.Redirect`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DestinationPorts` | `string` | read-write | - | `""` |
| `Enable` | `bool` | read-write | - | `false` |
| `IPVersion` | `uint32` | read-write | - | `4` |
| `Id` | `string` | read-write | - | `""` |
| `Protocol` | `string` | read-write | - | `""` |
| `SourceInterface` | `string` | read-write | - | `""` |
| `Status` | `string` | `read_only` | - | `"Disabled"` |

### 2.5 `DHCPv4` Data Model Objects

#### `DHCPv4.Server` (Instances seen: `1`, Example: `DHCPv4.Server`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AckInform` | `bool` | `writable`, `persistent` | - | `false` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `PoolNumberOfEntries` | `uint32` | `read_only` | - | `2` |
| `RtBehaviour` | `string` | `writable`, `persistent` | - | `"traditional"` |
| `TrustClient` | `bool` | `writable`, `persistent` | - | `true` |
| `VerifyFirst` | `bool` | `writable`, `persistent` | - | `true` |

#### `DHCPv4.Server.Pool` (Instances seen: `1`, Example: `DHCPv4.Server.Pool`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ARPProtect` | `bool` | `writable`, `persistent` | - | `true` |
| `Allocation` | `string` | `writable`, `persistent` | - | `"dynamic"` |
| `Authoritative` | `bool` | `writable`, `persistent` | - | `true` |
| `DNSServers` | `string` | `writable`, `persistent` | - | `""` |
| `DSCPMark` | `int8` | `writable`, `persistent` | - | `-1` |
| `DomainName` | `string` | `writable`, `persistent` | range/len: `0..72` | `""` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `FileName` | `string` | `writable`, `persistent` | range/len: `0..127` | `""` |
| `Flags` | `uint32` | `read_only`, `volatile` | - | `0` |
| `IPRouters` | `string` | `writable`, `persistent` | - | `""` |
| `IncludeOption125` | `bool` | `writable`, `persistent` | - | `false` |
| `Interface` | `string` | `writable`, `persistent` | range/len: `0..255` | `""` |
| `LeaseNumberOfEntries` | `uint32` | `read_only`, `volatile` | - | `0` |
| `LeaseTime` | `uint32` | `writable`, `persistent` | - | `86400` |
| `LeasesOnHold` | `bool` | `writable`, `persistent` | - | `false` |
| `MaxAddress` | `string` | `writable`, `persistent` | - | `""` |
| `MaxLeaseTime` | `uint32` | `writable`, `persistent` | - | `0` |
| `MinAddress` | `string` | `writable`, `persistent` | - | `""` |
| `MinLeaseTime` | `uint32` | `writable`, `persistent` | - | `0` |
| `NTPServers` | `string` | `writable`, `persistent` | - | `""` |
| `Name` | `string` | `writable`, `persistent` | range/len: `0..32` | `""` |
| `OptionNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `PersistentLeases` | `bool` | `writable`, `persistent` | - | `false` |
| `RuleNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `Server` | `string` | `writable`, `persistent` | - | `""` |
| `ServerHostName` | `string` | `writable`, `persistent` | range/len: `0..63` | `""` |
| `StaticAddressNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `Status` | `string` | `read_only` | - | `"Disabled"` |
| `SubnetMask` | `string` | `writable`, `persistent` | - | `""` |
| `Unnumbered` | `bool` | `writable`, `persistent` | - | `false` |

#### `DHCPv4.Server.Pool.<PoolKey>` (Instances seen: `2`, Example: `DHCPv4.Server.Pool.default`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ARPProtect` | `bool` | `writable`, `persistent` | - | `false` |
| `Allocation` | `string` | `writable`, `persistent` | - | `"dynamic"` |
| `Authoritative` | `bool` | `writable`, `persistent` | - | `true` |
| `DNSServers` | `string` | `writable`, `persistent` | - | `"198.51.100.13,198.51.100.213"` |
| `DSCPMark` | `int8` | `writable`, `persistent` | - | `-1` |
| `DomainName` | `string` | `writable`, `persistent` | range/len: `0..72` | `"home"` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `FileName` | `string` | `writable`, `persistent` | range/len: `0..127` | `""` |
| `Flags` | `uint32` | `read_only`, `volatile` | - | `0` |
| `IPRouters` | `string` | `writable`, `persistent` | - | `"192.168.2.254"` |
| `IncludeOption125` | `bool` | `writable`, `persistent` | - | `true` |
| `Interface` | `string` | `writable`, `persistent` | range/len: `0..255` | `"bridge"` |
| `LeaseNumberOfEntries` | `uint32` | `read_only`, `volatile` | - | `10` |
| `LeaseTime` | `uint32` | `writable`, `persistent` | - | `14400` |
| `LeasesOnHold` | `bool` | `writable`, `persistent` | - | `false` |
| `MaxAddress` | `string` | `writable`, `persistent` | - | `"192.168.2.200"` |
| `MaxLeaseTime` | `uint32` | `writable`, `persistent` | - | `14400` |
| `MinAddress` | `string` | `writable`, `persistent` | - | `"192.168.2.1"` |
| `MinLeaseTime` | `uint32` | `writable`, `persistent` | - | `0` |
| `NTPServers` | `string` | `writable`, `persistent` | - | `""` |
| `Name` | `string` | `writable`, `persistent` | range/len: `0..32` | `"default"` |
| `OptionNumberOfEntries` | `uint32` | `read_only` | - | `3` |
| `PersistentLeases` | `bool` | `writable`, `persistent` | - | `false` |
| `RuleNumberOfEntries` | `uint32` | `read_only` | - | `1` |
| `Server` | `string` | `writable`, `persistent` | - | `"192.168.2.254"` |
| `ServerHostName` | `string` | `writable`, `persistent` | range/len: `0..63` | `"mijnmodem"` |
| `StaticAddressNumberOfEntries` | `uint32` | `read_only` | - | `1` |
| `Status` | `string` | `read_only` | - | `"Enabled"` |
| `SubnetMask` | `string` | `writable`, `persistent` | - | `"255.255.255.0"` |
| `Unnumbered` | `bool` | `writable`, `persistent` | - | `false` |

#### `DHCPv4.Server.Pool.<PoolKey>.Authentication` (Instances seen: `2`, Example: `DHCPv4.Server.Pool.default.Authentication`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Algorithm` | `uint8` | `writable`, `persistent` | - | `0` |
| `ConfigurationToken` | `string` | `writable`, `persistent` | range/len: `0..40` | `""` |
| `Protocol` | `int32` | `writable`, `persistent` | range/len: `0..1` | `-1` |

#### `DHCPv4.Server.Pool.<PoolKey>.Option` (Instances seen: `2`, Example: `DHCPv4.Server.Pool.default.Option`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `Name` | `string` | `writable`, `persistent` | range/len: `0..64` | `""` |
| `Policy` | `string` | `writable`, `persistent` | - | `"always"` |
| `Tag` | `uint8` | `writable`, `persistent` | range/len: `0..255` | `0` |
| `Value` | `string` | `writable`, `persistent` | - | `""` |

#### `DHCPv4.Server.Pool.<PoolKey>.Option.<OptionKey>` (Instances seen: `4`, Example: `DHCPv4.Server.Pool.default.Option.hostname`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `Name` | `string` | `writable`, `persistent` | range/len: `0..64` | `"tr111"` |
| `Policy` | `string` | `writable`, `persistent` | - | `"always"` |
| `Tag` | `uint8` | `writable`, `persistent` | range/len: `0..255` | `12` |
| `Value` | `string` | `writable`, `persistent` | - | `"436f6e6e6563744f4e"` |

#### `DHCPv4.Server.Pool.<PoolKey>.Rule` (Instances seen: `2`, Example: `DHCPv4.Server.Pool.default.Rule`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Chaddr` | `string` | `writable`, `persistent` | - | `""` |
| `ChaddrExclude` | `string` | `writable`, `persistent` | - | `"false"` |
| `ChaddrMask` | `string` | `writable`, `persistent` | - | `"ff:ff:ff:ff:ff:ff"` |
| `ClientID` | `string` | `writable`, `persistent` | range/len: `0..255` | `""` |
| `ClientIDExclude` | `bool` | `writable`, `persistent` | - | `false` |
| `Criteria` | `uint32` | `writable`, `volatile` | - | `0` |
| `Name` | `string` | `writable`, `persistent` | range/len: `0..32` | `""` |
| `UserClassID` | `string` | `writable`, `persistent` | range/len: `0..255` | `""` |
| `UserClassIDExclude` | `bool` | `writable`, `persistent` | - | `false` |
| `UserClassIDMode` | `string` | `writable`, `persistent` | - | `"Substring"` |
| `VendorClassID` | `string` | `writable`, `persistent` | range/len: `0..255` | `""` |
| `VendorClassIDExclude` | `bool` | `writable`, `persistent` | - | `false` |
| `VendorClassIDMode` | `string` | `writable`, `persistent` | - | `"Exact"` |

#### `DHCPv4.Server.Pool.<PoolKey>.Rule.<RuleKey>` (Instances seen: `2`, Example: `DHCPv4.Server.Pool.default.Rule.default`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Chaddr` | `string` | `writable`, `persistent` | - | `""` |
| `ChaddrExclude` | `string` | `writable`, `persistent` | - | `"false"` |
| `ChaddrMask` | `string` | `writable`, `persistent` | - | `"ff:ff:ff:ff:ff:ff"` |
| `ClientID` | `string` | `writable`, `persistent` | range/len: `0..255` | `""` |
| `ClientIDExclude` | `bool` | `writable`, `persistent` | - | `false` |
| `Criteria` | `uint32` | `writable`, `volatile` | - | `0` |
| `Name` | `string` | `writable`, `persistent` | range/len: `0..32` | `"default"` |
| `UserClassID` | `string` | `writable`, `persistent` | range/len: `0..255` | `""` |
| `UserClassIDExclude` | `bool` | `writable`, `persistent` | - | `false` |
| `UserClassIDMode` | `string` | `writable`, `persistent` | - | `"Substring"` |
| `VendorClassID` | `string` | `writable`, `persistent` | range/len: `0..255` | `""` |
| `VendorClassIDExclude` | `bool` | `writable`, `persistent` | - | `false` |
| `VendorClassIDMode` | `string` | `writable`, `persistent` | - | `"Exact"` |

#### `DHCPv4.Server.Pool.<PoolKey>.Rule.<RuleKey>.Lease` (Instances seen: `2`, Example: `DHCPv4.Server.Pool.default.Rule.default.Lease`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Active` | `bool` | `read_only`, `volatile` | - | `false` |
| `CIAddr` | `string` | `read_only`, `volatile` | - | `""` |
| `ClientID` | `string` | `writable`, `persistent` | - | `""` |
| `DiscoverOptionList` | `string` | read-write | - | `""` |
| `Flags` | `uint32` | `read_only`, `volatile` | - | `0` |
| `FriendlyName` | `string` | `writable`, `persistent` | - | `""` |
| `GIAddr` | `string` | `read_only`, `volatile` | - | `""` |
| `Gateway` | `string` | `writable`, `persistent` | - | `""` |
| `IPAddress` | `string` | `writable`, `persistent` | - | `""` |
| `Internal` | `bool` | `writable`, `persistent` | - | `false` |
| `LeaseTime` | `uint32` | `writable`, `persistent` | - | `0` |
| `LeaseTimeRemaining` | `int32` | `read_only`, `volatile` | - | `0` |
| `MACAddress` | `string` | `writable`, `persistent` | - | `""` |
| `MsftClasslessRt` | `bool` | `writable`, `persistent` | - | `false` |
| `NullTermination` | `bool` | `read_only`, `volatile` | - | `false` |
| `OnHold` | `bool` | `writable`, `persistent` | - | `false` |
| `OptionNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `RequestOptionList` | `string` | read-write | - | `""` |
| `Reserved` | `bool` | `writable`, `persistent` | - | `false` |
| `StopLease` | `bool` | `read_only`, `volatile` | - | `false` |
| `StoppedWaitingForPing` | `bool` | `read_only`, `volatile` | - | `false` |
| `TransactionID` | `uint32` | `read_only`, `volatile` | - | `0` |
| `WaitingForPing` | `bool` | `read_only`, `volatile` | - | `false` |

#### `DHCPv4.Server.Pool.<PoolKey>.Rule.<RuleKey>.Lease.<LeaseKey>` (Instances seen: `10`, Example: `DHCPv4.Server.Pool.default.Rule.default.Lease.02:00:00:00:04:06:01`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Active` | `bool` | `read_only`, `volatile` | - | `true` |
| `CIAddr` | `string` | `read_only`, `volatile` | - | `"0.0.0.0"` |
| `ClientID` | `string` | `writable`, `persistent` | - | `"02:00:00:00:04:06:01"` |
| `DiscoverOptionList` | `string` | read-write | - | `"53,55,125,12"` |
| `Flags` | `uint32` | `read_only`, `volatile` | - | `512` |
| `FriendlyName` | `string` | `writable`, `persistent` | - | `"SW1-000200"` |
| `GIAddr` | `string` | `read_only`, `volatile` | - | `"0.0.0.0"` |
| `Gateway` | `string` | `writable`, `persistent` | - | `"255.255.255.255"` |
| `IPAddress` | `string` | `writable`, `persistent` | - | `"192.168.2.1"` |
| `Internal` | `bool` | `writable`, `persistent` | - | `false` |
| `LeaseTime` | `uint32` | `writable`, `persistent` | - | `86400` |
| `LeaseTimeRemaining` | `int32` | `read_only`, `volatile` | - | `-1349575` |
| `MACAddress` | `string` | `writable`, `persistent` | - | `"02:00:00:00:03:01"` |
| `MsftClasslessRt` | `bool` | `writable`, `persistent` | - | `false` |
| `NullTermination` | `bool` | `read_only`, `volatile` | - | `true` |
| `OnHold` | `bool` | `writable`, `persistent` | - | `false` |
| `OptionNumberOfEntries` | `uint32` | `read_only` | - | `4` |
| `RequestOptionList` | `string` | read-write | - | `"53,55,125,12"` |
| `Reserved` | `bool` | `writable`, `persistent` | - | `true` |
| `StopLease` | `bool` | `read_only`, `volatile` | - | `false` |
| `StoppedWaitingForPing` | `bool` | `read_only`, `volatile` | - | `true` |
| `TransactionID` | `uint32` | `read_only`, `volatile` | - | `552285575` |
| `WaitingForPing` | `bool` | `read_only`, `volatile` | - | `false` |

#### `DHCPv4.Server.Pool.<PoolKey>.Rule.<RuleKey>.Lease.<LeaseKey>.Option` (Instances seen: `10`, Example: `DHCPv4.Server.Pool.default.Rule.default.Lease.02:00:00:00:04:06:01.Option`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Tag` | `uint8` | read-write | range/len: `0..255` | `0` |
| `Value` | `string` | read-write | - | `""` |

#### `DHCPv4.Server.Pool.<PoolKey>.Rule.<RuleKey>.Lease.<LeaseKey>.Option.<OptionKey>` (Instances seen: `52`, Example: `DHCPv4.Server.Pool.default.Rule.default.Lease.02:00:00:00:04:04:00.Option.12`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Tag` | `uint8` | read-write | range/len: `0..255` | `12` |
| `Value` | `string` | read-write | - | `"5357312d35424133443600"` |

#### `DHCPv4.Server.Pool.<PoolKey>.Rule.<RuleKey>.Lease.Option` (Instances seen: `2`, Example: `DHCPv4.Server.Pool.default.Rule.default.Lease.Option`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Tag` | `uint8` | read-write | range/len: `0..255` | `0` |
| `Value` | `string` | read-write | - | `""` |

#### `DHCPv4.Server.Pool.<PoolKey>.Rule.Lease` (Instances seen: `2`, Example: `DHCPv4.Server.Pool.default.Rule.Lease`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Active` | `bool` | `read_only`, `volatile` | - | `false` |
| `CIAddr` | `string` | `read_only`, `volatile` | - | `""` |
| `ClientID` | `string` | `writable`, `persistent` | - | `""` |
| `DiscoverOptionList` | `string` | read-write | - | `""` |
| `Flags` | `uint32` | `read_only`, `volatile` | - | `0` |
| `FriendlyName` | `string` | `writable`, `persistent` | - | `""` |
| `GIAddr` | `string` | `read_only`, `volatile` | - | `""` |
| `Gateway` | `string` | `writable`, `persistent` | - | `""` |
| `IPAddress` | `string` | `writable`, `persistent` | - | `""` |
| `Internal` | `bool` | `writable`, `persistent` | - | `false` |
| `LeaseTime` | `uint32` | `writable`, `persistent` | - | `0` |
| `LeaseTimeRemaining` | `int32` | `read_only`, `volatile` | - | `0` |
| `MACAddress` | `string` | `writable`, `persistent` | - | `""` |
| `MsftClasslessRt` | `bool` | `writable`, `persistent` | - | `false` |
| `NullTermination` | `bool` | `read_only`, `volatile` | - | `false` |
| `OnHold` | `bool` | `writable`, `persistent` | - | `false` |
| `OptionNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `RequestOptionList` | `string` | read-write | - | `""` |
| `Reserved` | `bool` | `writable`, `persistent` | - | `false` |
| `StopLease` | `bool` | `read_only`, `volatile` | - | `false` |
| `StoppedWaitingForPing` | `bool` | `read_only`, `volatile` | - | `false` |
| `TransactionID` | `uint32` | `read_only`, `volatile` | - | `0` |
| `WaitingForPing` | `bool` | `read_only`, `volatile` | - | `false` |

#### `DHCPv4.Server.Pool.<PoolKey>.Rule.Lease.Option` (Instances seen: `2`, Example: `DHCPv4.Server.Pool.default.Rule.Lease.Option`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Tag` | `uint8` | read-write | range/len: `0..255` | `0` |
| `Value` | `string` | read-write | - | `""` |

#### `DHCPv4.Server.Pool.<PoolKey>.StaticAddress` (Instances seen: `2`, Example: `DHCPv4.Server.Pool.default.StaticAddress`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Alias` | `string` | `writable`, `persistent` | range/len: `0..64` | `""` |
| `Chaddr` | `string` | `writable`, `persistent` | range/len: `0..17` | `""` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `Yiaddr` | `string` | `writable`, `persistent` | range/len: `0..15` | `""` |

#### `DHCPv4.Server.Pool.<PoolKey>.StaticAddress.<StaticAddressKey>` (Instances seen: `1`, Example: `DHCPv4.Server.Pool.default.StaticAddress.1`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Alias` | `string` | `writable`, `persistent` | range/len: `0..64` | `""` |
| `Chaddr` | `string` | `writable`, `persistent` | range/len: `0..17` | `"02:00:00:00:03:01"` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `Yiaddr` | `string` | `writable`, `persistent` | range/len: `0..15` | `"192.168.2.1"` |

#### `DHCPv4.Server.Pool.Authentication` (Instances seen: `1`, Example: `DHCPv4.Server.Pool.Authentication`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Algorithm` | `uint8` | `writable`, `persistent` | - | `0` |
| `ConfigurationToken` | `string` | `writable`, `persistent` | range/len: `0..40` | `""` |
| `Protocol` | `int32` | `writable`, `persistent` | range/len: `0..1` | `-1` |

#### `DHCPv4.Server.Pool.Option` (Instances seen: `1`, Example: `DHCPv4.Server.Pool.Option`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `Name` | `string` | `writable`, `persistent` | range/len: `0..64` | `""` |
| `Policy` | `string` | `writable`, `persistent` | - | `"always"` |
| `Tag` | `uint8` | `writable`, `persistent` | range/len: `0..255` | `0` |
| `Value` | `string` | `writable`, `persistent` | - | `""` |

#### `DHCPv4.Server.Pool.Rule` (Instances seen: `1`, Example: `DHCPv4.Server.Pool.Rule`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Chaddr` | `string` | `writable`, `persistent` | - | `""` |
| `ChaddrExclude` | `string` | `writable`, `persistent` | - | `"false"` |
| `ChaddrMask` | `string` | `writable`, `persistent` | - | `"ff:ff:ff:ff:ff:ff"` |
| `ClientID` | `string` | `writable`, `persistent` | range/len: `0..255` | `""` |
| `ClientIDExclude` | `bool` | `writable`, `persistent` | - | `false` |
| `Criteria` | `uint32` | `writable`, `volatile` | - | `0` |
| `Name` | `string` | `writable`, `persistent` | range/len: `0..32` | `""` |
| `UserClassID` | `string` | `writable`, `persistent` | range/len: `0..255` | `""` |
| `UserClassIDExclude` | `bool` | `writable`, `persistent` | - | `false` |
| `UserClassIDMode` | `string` | `writable`, `persistent` | - | `"Substring"` |
| `VendorClassID` | `string` | `writable`, `persistent` | range/len: `0..255` | `""` |
| `VendorClassIDExclude` | `bool` | `writable`, `persistent` | - | `false` |
| `VendorClassIDMode` | `string` | `writable`, `persistent` | - | `"Exact"` |

#### `DHCPv4.Server.Pool.Rule.Lease` (Instances seen: `1`, Example: `DHCPv4.Server.Pool.Rule.Lease`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Active` | `bool` | `read_only`, `volatile` | - | `false` |
| `CIAddr` | `string` | `read_only`, `volatile` | - | `""` |
| `ClientID` | `string` | `writable`, `persistent` | - | `""` |
| `DiscoverOptionList` | `string` | read-write | - | `""` |
| `Flags` | `uint32` | `read_only`, `volatile` | - | `0` |
| `FriendlyName` | `string` | `writable`, `persistent` | - | `""` |
| `GIAddr` | `string` | `read_only`, `volatile` | - | `""` |
| `Gateway` | `string` | `writable`, `persistent` | - | `""` |
| `IPAddress` | `string` | `writable`, `persistent` | - | `""` |
| `Internal` | `bool` | `writable`, `persistent` | - | `false` |
| `LeaseTime` | `uint32` | `writable`, `persistent` | - | `0` |
| `LeaseTimeRemaining` | `int32` | `read_only`, `volatile` | - | `0` |
| `MACAddress` | `string` | `writable`, `persistent` | - | `""` |
| `MsftClasslessRt` | `bool` | `writable`, `persistent` | - | `false` |
| `NullTermination` | `bool` | `read_only`, `volatile` | - | `false` |
| `OnHold` | `bool` | `writable`, `persistent` | - | `false` |
| `OptionNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `RequestOptionList` | `string` | read-write | - | `""` |
| `Reserved` | `bool` | `writable`, `persistent` | - | `false` |
| `StopLease` | `bool` | `read_only`, `volatile` | - | `false` |
| `StoppedWaitingForPing` | `bool` | `read_only`, `volatile` | - | `false` |
| `TransactionID` | `uint32` | `read_only`, `volatile` | - | `0` |
| `WaitingForPing` | `bool` | `read_only`, `volatile` | - | `false` |

#### `DHCPv4.Server.Pool.Rule.Lease.Option` (Instances seen: `1`, Example: `DHCPv4.Server.Pool.Rule.Lease.Option`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Tag` | `uint8` | read-write | range/len: `0..255` | `0` |
| `Value` | `string` | read-write | - | `""` |

#### `DHCPv4.Server.Pool.StaticAddress` (Instances seen: `1`, Example: `DHCPv4.Server.Pool.StaticAddress`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Alias` | `string` | `writable`, `persistent` | range/len: `0..64` | `""` |
| `Chaddr` | `string` | `writable`, `persistent` | range/len: `0..17` | `""` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `Yiaddr` | `string` | `writable`, `persistent` | range/len: `0..15` | `""` |

#### `DHCPv4.Server.Stats` (Instances seen: `1`, Example: `DHCPv4.Server.Stats`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ACK` | `uint32` | `read_only`, `volatile` | - | `2797` |
| `BOOTP` | `uint32` | `read_only`, `volatile` | - | `0` |
| `CorruptPackets` | `uint32` | `read_only`, `volatile` | - | `0` |
| `Decline` | `uint32` | `read_only`, `volatile` | - | `0` |
| `Discover` | `uint32` | `read_only`, `volatile` | - | `619` |
| `DoraCyclesAverageDuration_normal_ms` | `uint32` | `read_only` | - | `0` |
| `DoraCyclesAverageDuration_short_ms` | `uint32` | `read_only` | - | `0` |
| `ForceRenew` | `uint32` | `read_only`, `volatile` | - | `0` |
| `Inform` | `uint32` | `read_only`, `volatile` | - | `0` |
| `NAK` | `uint32` | `read_only`, `volatile` | - | `0` |
| `Offer` | `uint32` | `read_only`, `volatile` | - | `616` |
| `OtherMessageTypes` | `uint32` | `read_only`, `volatile` | - | `0` |
| `RelayOptionDropped` | `uint32` | `read_only`, `volatile` | - | `0` |
| `Release` | `uint32` | `read_only`, `volatile` | - | `114` |
| `Request` | `uint32` | `read_only`, `volatile` | - | `2797` |
| `SecondServerDetected` | `bool` | `read_only`, `volatile` | - | `false` |
| `State` | `string` | read-write | - | `"Running"` |
| `TxFailure` | `uint32` | `read_only`, `volatile` | - | `0` |

### 2.6 `DHCPv6` Data Model Objects

#### `DHCPv6.Server` (Instances seen: `1`, Example: `DHCPv6.Server`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `PoolNumberOfEntries` | `uint32` | `read_only` | - | `2` |
| `Status` | `string` | `read_only` | - | `"Enabled"` |

#### `DHCPv6.Server.Pool` (Instances seen: `1`, Example: `DHCPv6.Server.Pool`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DNSServers` | `string` | `writable`, `persistent` | - | `""` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `SNTPServers` | `string` | `writable`, `persistent` | - | `""` |

#### `DHCPv6.Server.Pool.<PoolKey>` (Instances seen: `2`, Example: `DHCPv6.Server.Pool.lan`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DNSServers` | `string` | `writable`, `persistent` | - | `"2001:db8:1234::b,fe80::200:ff:fe00:6"` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `SNTPServers` | `string` | `writable`, `persistent` | - | `""` |

#### `DHCPv6.Server.Pool.<PoolKey>.Prefix` (Instances seen: `2`, Example: `DHCPv6.Server.Pool.lan.Prefix`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Prefix` | `string` | read-write | - | `""` |
| `PrefixLength` | `int32` | read-write | range/len: `0..128` | `64` |

#### `DHCPv6.Server.Pool.<PoolKey>.Prefix.<PrefixKey>` (Instances seen: `2`, Example: `DHCPv6.Server.Pool.lan.Prefix.2001:db8:1234::`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Prefix` | `string` | read-write | - | `"2001:db8:1234::"` |
| `PrefixLength` | `int32` | read-write | range/len: `0..128` | `64` |

#### `DHCPv6.Server.Pool.Prefix` (Instances seen: `1`, Example: `DHCPv6.Server.Pool.Prefix`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Prefix` | `string` | read-write | - | `""` |
| `PrefixLength` | `int32` | read-write | range/len: `0..128` | `64` |

### 2.7 `DNS` Data Model Objects

#### `DNS` (Instances seen: `1`, Example: `DNS`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Mode` | `string` | `writable`, `persistent` | - | `"Dynamic"` |

#### `DNS.Server` (Instances seen: `1`, Example: `DNS.Server`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Status` | `bool` | `read_only` | - | `true` |

#### `DNS.Server.Cache` (Instances seen: `1`, Example: `DNS.Server.Cache`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `MaxEntries` | `uint32` | `writable`, `persistent` | range/len: `0..1000` | `500` |
| `NegativeCache` | `bool` | read-write | - | `true` |
| `Status` | `bool` | `read_only` | - | `true` |

#### `DNS.Server.Route` (Instances seen: `1`, Example: `DNS.Server.Route`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DNS` | `string` | `writable`, `persistent` | - | `""` |
| `Status` | `string` | `read_only` | - | `"Disabled"` |

#### `DNS.Server.Route.<RouteKey>` (Instances seen: `4`, Example: `DNS.Server.Route.dataV6_1`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DNS` | `string` | `writable`, `persistent` | - | `"2a02:a47f:e000::53"` |
| `Domain` | `string` | `writable`, `persistent` | - | `""` |
| `Flags` | `uint32` | `writable`, `persistent` | - | `7` |
| `Intf` | `string` | `writable`, `persistent` | - | `""` |
| `Metric` | `uint8` | `writable`, `persistent` | - | `0` |
| `SRC` | `string` | `writable`, `persistent` | - | `""` |
| `Srcmask` | `uint8` | `writable`, `persistent` | - | `0` |
| `Status` | `string` | `read_only` | - | `"Enabled"` |

### 2.8 `NetMaster` Data Model Objects

#### `NetMaster` (Instances seen: `1`, Example: `NetMaster`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DisablePhysicalInterfaces` | `bool` | `writable`, `persistent` | - | `true` |
| `EnableIPv6` | `bool` | `writable`, `persistent` | - | `true` |
| `EnableInterfaces` | `bool` | `writable`, `persistent` | - | `true` |
| `IPv6PrefixMode` | `string` | `writable`, `persistent` | - | `"RAandDHCPv6"` |
| `WANMode` | `string` | read-write | - | `"Ethernet_PPP"` |

#### `NetMaster.DR` (Instances seen: `1`, Example: `NetMaster.DR`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DNSSLLifetime` | `uint32` | `writable`, `persistent` | - | `60` |
| `DefaultLifetime` | `uint32` | `writable`, `persistent` | - | `180` |
| `RDNSSLifetime` | `uint32` | `writable`, `persistent` | - | `60` |

#### `NetMaster.DialOnPlug` (Instances seen: `1`, Example: `NetMaster.DialOnPlug`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `EnableGlobalIdleTimeout` | `bool` | `writable`, `persistent` | - | `true` |
| `GlobalIdleTimeout` | `uint32` | `writable`, `persistent` | - | `30` |

#### `NetMaster.IPv6` (Instances seen: `1`, Example: `NetMaster.IPv6`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ULA` | `string` | `writable`, `persistent` | - | `"fd4c:4b32:3131::1"` |

#### `NetMaster.IPv6.IPv6rd` (Instances seen: `1`, Example: `NetMaster.IPv6.IPv6rd`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DHCPv6PDEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `DefaultDeprecatedLifetime` | `int32` | `writable`, `persistent` | - | `7200` |
| `DefaultPreferredLifetime` | `int32` | `writable`, `persistent` | - | `14400` |
| `DefaultValidLifetime` | `int32` | `writable`, `persistent` | - | `86400` |
| `DhcpLifeTimeRatio` | `int32` | `writable`, `persistent` | - | `6` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `InterfaceSettingNumberOfEntries` | `uint32` | `read_only` | - | `1` |
| `Status` | `string` | read-write | - | `"Disabled"` |
| `UseDhcpIPLeaseTimeOption` | `bool` | `writable`, `persistent` | - | `false` |

#### `NetMaster.IPv6.IPv6rd.InterfaceSetting` (Instances seen: `1`, Example: `NetMaster.IPv6.IPv6rd.InterfaceSetting`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BorderRelayIPv4Addresses` | `string` | `writable`, `persistent` | - | `""` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `IPv4MaskLength` | `uint32` | `writable`, `persistent` | - | `0` |
| `Interface` | `string` | `writable`, `persistent` | - | `"data"` |
| `SPIPv6Prefix` | `string` | `writable`, `persistent` | - | `""` |

#### `NetMaster.IPv6.IPv6rd.InterfaceSetting.<InterfaceSettingKey>` (Instances seen: `1`, Example: `NetMaster.IPv6.IPv6rd.InterfaceSetting.static`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BorderRelayIPv4Addresses` | `string` | `writable`, `persistent` | - | `""` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `IPv4MaskLength` | `uint32` | `writable`, `persistent` | - | `0` |
| `Interface` | `string` | `writable`, `persistent` | - | `"data"` |
| `SPIPv6Prefix` | `string` | `writable`, `persistent` | - | `""` |

#### `NetMaster.LAN` (Instances seen: `1`, Example: `NetMaster.LAN`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Name` | `string` | `read_only` | - | `""` |

#### `NetMaster.LAN.<LANKey>` (Instances seen: `1`, Example: `NetMaster.LAN.default`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Name` | `string` | `read_only` | - | `"default"` |

#### `NetMaster.LAN.<LANKey>.Bridge` (Instances seen: `1`, Example: `NetMaster.LAN.default.Bridge`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ClientIsolations` | `bool` | read-write | - | `false` |
| `DomainName` | `string` | read-write | - | `""` |
| `Name` | `string` | `read_only` | - | `""` |
| `NemoName` | `string` | `read_only` | - | `""` |

#### `NetMaster.LAN.<LANKey>.Bridge.<BridgeKey>` (Instances seen: `2`, Example: `NetMaster.LAN.default.Bridge.lan`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ClientIsolations` | `bool` | read-write | - | `false` |
| `DomainName` | `string` | read-write | - | `"home"` |
| `Name` | `string` | `read_only` | - | `"lan"` |
| `NemoName` | `string` | `read_only` | - | `"bridge"` |

#### `NetMaster.LAN.<LANKey>.Bridge.<BridgeKey>.DHCPv4` (Instances seen: `2`, Example: `NetMaster.LAN.default.Bridge.lan.DHCPv4`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Authoritative` | `bool` | read-write | - | `true` |
| `DNSServers` | `string` | read-write | - | `"198.51.100.13,198.51.100.213"` |
| `DomainSearchList` | `string` | read-write | - | `""` |
| `Enable` | `bool` | read-write | - | `true` |
| `LeaseTime` | `uint32` | read-write | - | `14400` |
| `MaxAddress` | `string` | read-write | - | `"192.168.2.200"` |
| `MinAddress` | `string` | read-write | - | `"192.168.2.1"` |
| `NTPServers` | `string` | read-write | - | `""` |
| `Pool` | `string` | `read_only` | - | `"default"` |

#### `NetMaster.LAN.<LANKey>.Bridge.<BridgeKey>.HostName` (Instances seen: `2`, Example: `NetMaster.LAN.default.Bridge.lan.HostName`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `IPVersion` | `uint8` | read-write | - | `0` |
| `Name` | `string` | read-write | - | `""` |

#### `NetMaster.LAN.<LANKey>.Bridge.<BridgeKey>.HostName.<HostNameKey>` (Instances seen: `1`, Example: `NetMaster.LAN.default.Bridge.lan.HostName.default`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `IPVersion` | `uint8` | read-write | - | `0` |
| `Name` | `string` | read-write | - | `"mijnmodem"` |

#### `NetMaster.LAN.<LANKey>.Bridge.<BridgeKey>.IPv4` (Instances seen: `2`, Example: `NetMaster.LAN.default.Bridge.lan.IPv4`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Address` | `string` | read-write | - | `""` |
| `Enable` | `bool` | read-write | - | `true` |
| `NATEnable` | `bool` | read-write | - | `true` |
| `NemoName` | `string` | `read_only` | - | `""` |
| `PrefixLength` | `uint8` | read-write | range/len: `0..30` | `0` |

#### `NetMaster.LAN.<LANKey>.Bridge.<BridgeKey>.IPv4.<IPv4Key>` (Instances seen: `2`, Example: `NetMaster.LAN.default.Bridge.lan.IPv4.default`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Address` | `string` | read-write | - | `"192.168.2.254"` |
| `Enable` | `bool` | read-write | - | `true` |
| `NATEnable` | `bool` | read-write | - | `true` |
| `NemoName` | `string` | `read_only` | - | `"lan"` |
| `PrefixLength` | `uint8` | read-write | range/len: `0..30` | `24` |

#### `NetMaster.LAN.<LANKey>.Bridge.<BridgeKey>.IPv6` (Instances seen: `2`, Example: `NetMaster.LAN.default.Bridge.lan.IPv6`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Address` | `string` | read-write | - | `""` |
| `DNSMode` | `string` | read-write | - | `"GUA"` |
| `DNSServers` | `string` | read-write | - | `""` |
| `Enable` | `bool` | read-write | - | `true` |
| `Intf` | `string` | read-write | - | `"data"` |
| `NTPServers` | `string` | read-write | - | `""` |
| `PrefixLength` | `string` | read-write | - | `""` |
| `SubnetOffset` | `uint8` | read-write | - | `0` |

#### `NetMaster.LAN.<LANKey>.Bridge.<BridgeKey>.IPv6.<IPv6Key>` (Instances seen: `3`, Example: `NetMaster.LAN.default.Bridge.lan.IPv6.lan`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Address` | `string` | read-write | - | `"fd4c:4b32:3131::1"` |
| `DNSMode` | `string` | read-write | - | `"GUA_LLA"` |
| `DNSServers` | `string` | read-write | - | `"2001:db8:1234::b,fe80::200:ff:fe00:6"` |
| `Enable` | `bool` | read-write | - | `true` |
| `Intf` | `string` | read-write | - | `"data"` |
| `NTPServers` | `string` | read-write | - | `""` |
| `PrefixLength` | `string` | read-write | - | `"0"` |
| `SubnetOffset` | `uint8` | read-write | - | `1` |

#### `NetMaster.LAN.<LANKey>.Bridge.<BridgeKey>.IPv6.<IPv6Key>.DHCPv6` (Instances seen: `3`, Example: `NetMaster.LAN.default.Bridge.lan.IPv6.lan.DHCPv6`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DefaultPreferredLifetime` | `int32` | `writable`, `persistent` | - | `7200` |
| `DefaultValidLifetime` | `int32` | `writable`, `persistent` | - | `86400` |
| `DeprecatedTimeout` | `int32` | `writable`, `persistent` | - | `7200` |
| `Enable` | `bool` | read-write | - | `true` |
| `IANAEnable` | `bool` | read-write | - | `false` |
| `IAPDEnable` | `bool` | read-write | - | `true` |
| `IAPDLeasePrefixLength` | `uint32` | read-write | range/len: `0..64` | `56` |
| `IAPDPrefixLength` | `uint32` | read-write | range/len: `0..62` | `56` |
| `IAPDPrefixMask` | `string` | read-write | - | `"ffff::"` |
| `Pool` | `string` | `read_only` | - | `"lan"` |

#### `NetMaster.LAN.<LANKey>.Bridge.<BridgeKey>.IPv6.DHCPv6` (Instances seen: `2`, Example: `NetMaster.LAN.default.Bridge.lan.IPv6.DHCPv6`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DefaultPreferredLifetime` | `int32` | `writable`, `persistent` | - | `-1` |
| `DefaultValidLifetime` | `int32` | `writable`, `persistent` | - | `-1` |
| `DeprecatedTimeout` | `int32` | `writable`, `persistent` | - | `7200` |
| `Enable` | `bool` | read-write | - | `false` |
| `IANAEnable` | `bool` | read-write | - | `false` |
| `IAPDEnable` | `bool` | read-write | - | `false` |
| `IAPDLeasePrefixLength` | `uint32` | read-write | range/len: `0..64` | `0` |
| `IAPDPrefixLength` | `uint32` | read-write | range/len: `0..62` | `0` |
| `IAPDPrefixMask` | `string` | read-write | - | `""` |
| `Pool` | `string` | `read_only` | - | `""` |

#### `NetMaster.LAN.<LANKey>.Bridge.<BridgeKey>.LLIntf` (Instances seen: `2`, Example: `NetMaster.LAN.default.Bridge.lan.LLIntf`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Name` | `string` | read-write | - | `""` |

#### `NetMaster.LAN.<LANKey>.Bridge.<BridgeKey>.LLIntf.<LLIntfKey>` (Instances seen: `6`, Example: `NetMaster.LAN.default.Bridge.lan.LLIntf.ETH0`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Name` | `string` | read-write | - | `"ETH0"` |

#### `NetMaster.LAN.<LANKey>.Bridge.DHCPv4` (Instances seen: `1`, Example: `NetMaster.LAN.default.Bridge.DHCPv4`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Authoritative` | `bool` | read-write | - | `true` |
| `DNSServers` | `string` | read-write | - | `""` |
| `DomainSearchList` | `string` | read-write | - | `""` |
| `Enable` | `bool` | read-write | - | `false` |
| `LeaseTime` | `uint32` | read-write | - | `0` |
| `MaxAddress` | `string` | read-write | - | `""` |
| `MinAddress` | `string` | read-write | - | `""` |
| `NTPServers` | `string` | read-write | - | `""` |
| `Pool` | `string` | `read_only` | - | `""` |

#### `NetMaster.LAN.<LANKey>.Bridge.HostName` (Instances seen: `1`, Example: `NetMaster.LAN.default.Bridge.HostName`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `IPVersion` | `uint8` | read-write | - | `0` |
| `Name` | `string` | read-write | - | `""` |

#### `NetMaster.LAN.<LANKey>.Bridge.IPv4` (Instances seen: `1`, Example: `NetMaster.LAN.default.Bridge.IPv4`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Address` | `string` | read-write | - | `""` |
| `Enable` | `bool` | read-write | - | `true` |
| `NATEnable` | `bool` | read-write | - | `true` |
| `NemoName` | `string` | `read_only` | - | `""` |
| `PrefixLength` | `uint8` | read-write | range/len: `0..30` | `0` |

#### `NetMaster.LAN.<LANKey>.Bridge.IPv6` (Instances seen: `1`, Example: `NetMaster.LAN.default.Bridge.IPv6`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Address` | `string` | read-write | - | `""` |
| `DNSMode` | `string` | read-write | - | `"GUA"` |
| `DNSServers` | `string` | read-write | - | `""` |
| `Enable` | `bool` | read-write | - | `true` |
| `Intf` | `string` | read-write | - | `"data"` |
| `NTPServers` | `string` | read-write | - | `""` |
| `PrefixLength` | `string` | read-write | - | `""` |
| `SubnetOffset` | `uint8` | read-write | - | `0` |

#### `NetMaster.LAN.<LANKey>.Bridge.IPv6.DHCPv6` (Instances seen: `1`, Example: `NetMaster.LAN.default.Bridge.IPv6.DHCPv6`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DefaultPreferredLifetime` | `int32` | `writable`, `persistent` | - | `-1` |
| `DefaultValidLifetime` | `int32` | `writable`, `persistent` | - | `-1` |
| `DeprecatedTimeout` | `int32` | `writable`, `persistent` | - | `7200` |
| `Enable` | `bool` | read-write | - | `false` |
| `IANAEnable` | `bool` | read-write | - | `false` |
| `IAPDEnable` | `bool` | read-write | - | `false` |
| `IAPDLeasePrefixLength` | `uint32` | read-write | range/len: `0..64` | `0` |
| `IAPDPrefixLength` | `uint32` | read-write | range/len: `0..62` | `0` |
| `IAPDPrefixMask` | `string` | read-write | - | `""` |
| `Pool` | `string` | `read_only` | - | `""` |

#### `NetMaster.LAN.<LANKey>.Bridge.LLIntf` (Instances seen: `1`, Example: `NetMaster.LAN.default.Bridge.LLIntf`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Name` | `string` | read-write | - | `""` |

#### `NetMaster.LAN.Bridge` (Instances seen: `1`, Example: `NetMaster.LAN.Bridge`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ClientIsolations` | `bool` | read-write | - | `false` |
| `DomainName` | `string` | read-write | - | `""` |
| `Name` | `string` | `read_only` | - | `""` |
| `NemoName` | `string` | `read_only` | - | `""` |

#### `NetMaster.LAN.Bridge.DHCPv4` (Instances seen: `1`, Example: `NetMaster.LAN.Bridge.DHCPv4`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Authoritative` | `bool` | read-write | - | `true` |
| `DNSServers` | `string` | read-write | - | `""` |
| `DomainSearchList` | `string` | read-write | - | `""` |
| `Enable` | `bool` | read-write | - | `false` |
| `LeaseTime` | `uint32` | read-write | - | `0` |
| `MaxAddress` | `string` | read-write | - | `""` |
| `MinAddress` | `string` | read-write | - | `""` |
| `NTPServers` | `string` | read-write | - | `""` |
| `Pool` | `string` | `read_only` | - | `""` |

#### `NetMaster.LAN.Bridge.HostName` (Instances seen: `1`, Example: `NetMaster.LAN.Bridge.HostName`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `IPVersion` | `uint8` | read-write | - | `0` |
| `Name` | `string` | read-write | - | `""` |

#### `NetMaster.LAN.Bridge.IPv4` (Instances seen: `1`, Example: `NetMaster.LAN.Bridge.IPv4`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Address` | `string` | read-write | - | `""` |
| `Enable` | `bool` | read-write | - | `true` |
| `NATEnable` | `bool` | read-write | - | `true` |
| `NemoName` | `string` | `read_only` | - | `""` |
| `PrefixLength` | `uint8` | read-write | range/len: `0..30` | `0` |

#### `NetMaster.LAN.Bridge.IPv6` (Instances seen: `1`, Example: `NetMaster.LAN.Bridge.IPv6`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Address` | `string` | read-write | - | `""` |
| `DNSMode` | `string` | read-write | - | `"GUA"` |
| `DNSServers` | `string` | read-write | - | `""` |
| `Enable` | `bool` | read-write | - | `true` |
| `Intf` | `string` | read-write | - | `"data"` |
| `NTPServers` | `string` | read-write | - | `""` |
| `PrefixLength` | `string` | read-write | - | `""` |
| `SubnetOffset` | `uint8` | read-write | - | `0` |

#### `NetMaster.LAN.Bridge.IPv6.DHCPv6` (Instances seen: `1`, Example: `NetMaster.LAN.Bridge.IPv6.DHCPv6`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DefaultPreferredLifetime` | `int32` | `writable`, `persistent` | - | `-1` |
| `DefaultValidLifetime` | `int32` | `writable`, `persistent` | - | `-1` |
| `DeprecatedTimeout` | `int32` | `writable`, `persistent` | - | `7200` |
| `Enable` | `bool` | read-write | - | `false` |
| `IANAEnable` | `bool` | read-write | - | `false` |
| `IAPDEnable` | `bool` | read-write | - | `false` |
| `IAPDLeasePrefixLength` | `uint32` | read-write | range/len: `0..64` | `0` |
| `IAPDPrefixLength` | `uint32` | read-write | range/len: `0..62` | `0` |
| `IAPDPrefixMask` | `string` | read-write | - | `""` |
| `Pool` | `string` | `read_only` | - | `""` |

#### `NetMaster.LAN.Bridge.LLIntf` (Instances seen: `1`, Example: `NetMaster.LAN.Bridge.LLIntf`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Name` | `string` | read-write | - | `""` |

#### `NetMaster.LANConfig` (Instances seen: `1`, Example: `NetMaster.LANConfig`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `InvalidSubnets` | `string` | `writable`, `persistent` | - | `"10.0.1.0/24"` |
| `LANMode` | `string` | `writable`, `persistent` | - | `"default"` |
| `ValidSubnets` | `string` | `writable`, `persistent` | - | `"10.0.0.0/8,172.16.0.0/12,192.168.0.0/16"` |

#### `NetMaster.SFP` (Instances seen: `1`, Example: `NetMaster.SFP`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Type` | `string` | `writable`, `persistent` | - | `""` |

#### `NetMaster.WAN` (Instances seen: `1`, Example: `NetMaster.WAN`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Name` | `string` | read-write | - | `""` |
| `PhysicalInterface` | `string` | read-write | - | `"Ethernet"` |

#### `NetMaster.WAN.<WANKey>` (Instances seen: `4`, Example: `NetMaster.WAN.Ethernet_PPP`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Name` | `string` | read-write | - | `"Ethernet_PPP"` |
| `PhysicalInterface` | `string` | read-write | - | `"Ethernet"` |

#### `NetMaster.WAN.<WANKey>.Intf` (Instances seen: `4`, Example: `NetMaster.WAN.Ethernet_PPP.Intf`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DialOnPlug` | `bool` | read-write | - | `false` |
| `DialOnPlugIdleTimeout` | `uint32` | read-write | - | `30` |
| `Flags` | `string` | read-write | - | `"untagged"` |
| `IPVersion` | `uint32` | read-write | - | `0` |
| `Name` | `string` | `writable`, `persistent` | - | `""` |

#### `NetMaster.WAN.<WANKey>.Intf.<IntfKey>` (Instances seen: `10`, Example: `NetMaster.WAN.Ethernet_PPP.Intf.data`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DialOnPlug` | `bool` | read-write | - | `false` |
| `DialOnPlugIdleTimeout` | `uint32` | read-write | - | `30` |
| `Flags` | `string` | read-write | - | `"vlan"` |
| `IPVersion` | `uint32` | read-write | - | `4` |
| `Name` | `string` | `writable`, `persistent` | - | `"data"` |

#### `NetMaster.WAN.<WANKey>.Intf.<IntfKey>.PPP` (Instances seen: `10`, Example: `NetMaster.WAN.Ethernet_PPP.Intf.data.PPP`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DialOnPlug` | `bool` | read-write | - | `false` |
| `DialOnPlugIdleTimeout` | `uint32` | read-write | - | `30` |
| `Enable` | `bool` | read-write | - | `false` |
| `IPVersion` | `uint32` | read-write | - | `0` |
| `LCPEcho` | `uint32` | read-write | - | `30` |
| `LCPEchoRetry` | `uint32` | read-write | - | `3` |
| `MaxMRUSize` | `uint32` | read-write | - | `1492` |
| `Name` | `string` | read-write | - | `""` |
| `Password` | `string` | read-write | - | `""` |
| `Username` | `string` | read-write | - | `""` |

#### `NetMaster.WAN.<WANKey>.Intf.<IntfKey>.PPP.<PPPKey>` (Instances seen: `3`, Example: `NetMaster.WAN.Ethernet_PPP.Intf.data.PPP.ppp_vdata`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DialOnPlug` | `bool` | read-write | - | `false` |
| `DialOnPlugIdleTimeout` | `uint32` | read-write | - | `30` |
| `Enable` | `bool` | read-write | - | `true` |
| `IPVersion` | `uint32` | read-write | - | `0` |
| `LCPEcho` | `uint32` | read-write | - | `10` |
| `LCPEchoRetry` | `uint32` | read-write | - | `5` |
| `MaxMRUSize` | `uint32` | read-write | - | `1500` |
| `Name` | `string` | read-write | - | `"ppp_vdata"` |
| `Password` | `string` | read-write | - | `"ppp"` |
| `Username` | `string` | read-write | - | `"58-2F-F7-34-59-80@internet"` |

#### `NetMaster.WAN.<WANKey>.Intf.<IntfKey>.PPP.<PPPKey>.Service` (Instances seen: `3`, Example: `NetMaster.WAN.Ethernet_PPP.Intf.data.PPP.ppp_vdata.Service`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DialOnPlug` | `bool` | read-write | - | `false` |
| `DialOnPlugIdleTimeout` | `uint32` | read-write | - | `30` |
| `Enable` | `bool` | read-write | - | `false` |
| `Flags` | `string` | read-write | - | `""` |
| `IPVersion` | `uint32` | read-write | - | `0` |
| `Name` | `string` | read-write | - | `""` |

#### `NetMaster.WAN.<WANKey>.Intf.<IntfKey>.PPP.<PPPKey>.Service.<ServiceKey>` (Instances seen: `3`, Example: `NetMaster.WAN.Ethernet_PPP.Intf.data.PPP.ppp_vdata.Service.dhcpv6_pdata`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DialOnPlug` | `bool` | read-write | - | `false` |
| `DialOnPlugIdleTimeout` | `uint32` | read-write | - | `30` |
| `Enable` | `bool` | read-write | - | `true` |
| `Flags` | `string` | read-write | - | `"dhcp6"` |
| `IPVersion` | `uint32` | read-write | - | `6` |
| `Name` | `string` | read-write | - | `"dhcpv6_pdata"` |

#### `NetMaster.WAN.<WANKey>.Intf.<IntfKey>.PPP.Service` (Instances seen: `10`, Example: `NetMaster.WAN.Ethernet_PPP.Intf.data.PPP.Service`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DialOnPlug` | `bool` | read-write | - | `false` |
| `DialOnPlugIdleTimeout` | `uint32` | read-write | - | `30` |
| `Enable` | `bool` | read-write | - | `false` |
| `Flags` | `string` | read-write | - | `""` |
| `IPVersion` | `uint32` | read-write | - | `0` |
| `Name` | `string` | read-write | - | `""` |

#### `NetMaster.WAN.<WANKey>.Intf.<IntfKey>.Service` (Instances seen: `10`, Example: `NetMaster.WAN.Ethernet_PPP.Intf.data.Service`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DialOnPlug` | `bool` | read-write | - | `false` |
| `DialOnPlugIdleTimeout` | `uint32` | read-write | - | `30` |
| `Enable` | `bool` | read-write | - | `false` |
| `Flags` | `string` | read-write | - | `""` |
| `IPVersion` | `uint32` | read-write | - | `0` |
| `Name` | `string` | read-write | - | `""` |

#### `NetMaster.WAN.<WANKey>.Intf.<IntfKey>.Service.<ServiceKey>` (Instances seen: `5`, Example: `NetMaster.WAN.Ethernet_PPP.Intf.iptv.Service.dhcp_viptv`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DialOnPlug` | `bool` | read-write | - | `false` |
| `DialOnPlugIdleTimeout` | `uint32` | read-write | - | `30` |
| `Enable` | `bool` | read-write | - | `true` |
| `Flags` | `string` | read-write | - | `"dhcp"` |
| `IPVersion` | `uint32` | read-write | - | `4` |
| `Name` | `string` | read-write | - | `"dhcp_viptv"` |

#### `NetMaster.WAN.<WANKey>.Intf.<IntfKey>.StaticRoute` (Instances seen: `10`, Example: `NetMaster.WAN.Ethernet_PPP.Intf.data.StaticRoute`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Dst` | `string` | read-write | - | `""` |
| `DstLen` | `uint32` | read-write | - | `0` |
| `Enable` | `bool` | read-write | - | `false` |
| `Gateway` | `string` | read-write | - | `""` |
| `Table` | `string` | read-write | - | `"main"` |

#### `NetMaster.WAN.<WANKey>.Intf.PPP` (Instances seen: `4`, Example: `NetMaster.WAN.Ethernet_PPP.Intf.PPP`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DialOnPlug` | `bool` | read-write | - | `false` |
| `DialOnPlugIdleTimeout` | `uint32` | read-write | - | `30` |
| `Enable` | `bool` | read-write | - | `false` |
| `IPVersion` | `uint32` | read-write | - | `0` |
| `LCPEcho` | `uint32` | read-write | - | `30` |
| `LCPEchoRetry` | `uint32` | read-write | - | `3` |
| `MaxMRUSize` | `uint32` | read-write | - | `1492` |
| `Name` | `string` | read-write | - | `""` |
| `Password` | `string` | read-write | - | `""` |
| `Username` | `string` | read-write | - | `""` |

#### `NetMaster.WAN.<WANKey>.Intf.PPP.Service` (Instances seen: `4`, Example: `NetMaster.WAN.Ethernet_PPP.Intf.PPP.Service`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DialOnPlug` | `bool` | read-write | - | `false` |
| `DialOnPlugIdleTimeout` | `uint32` | read-write | - | `30` |
| `Enable` | `bool` | read-write | - | `false` |
| `Flags` | `string` | read-write | - | `""` |
| `IPVersion` | `uint32` | read-write | - | `0` |
| `Name` | `string` | read-write | - | `""` |

#### `NetMaster.WAN.<WANKey>.Intf.Service` (Instances seen: `4`, Example: `NetMaster.WAN.Ethernet_PPP.Intf.Service`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DialOnPlug` | `bool` | read-write | - | `false` |
| `DialOnPlugIdleTimeout` | `uint32` | read-write | - | `30` |
| `Enable` | `bool` | read-write | - | `false` |
| `Flags` | `string` | read-write | - | `""` |
| `IPVersion` | `uint32` | read-write | - | `0` |
| `Name` | `string` | read-write | - | `""` |

#### `NetMaster.WAN.<WANKey>.Intf.StaticRoute` (Instances seen: `4`, Example: `NetMaster.WAN.Ethernet_PPP.Intf.StaticRoute`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Dst` | `string` | read-write | - | `""` |
| `DstLen` | `uint32` | read-write | - | `0` |
| `Enable` | `bool` | read-write | - | `false` |
| `Gateway` | `string` | read-write | - | `""` |
| `Table` | `string` | read-write | - | `"main"` |

#### `NetMaster.WAN.Intf` (Instances seen: `1`, Example: `NetMaster.WAN.Intf`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DialOnPlug` | `bool` | read-write | - | `false` |
| `DialOnPlugIdleTimeout` | `uint32` | read-write | - | `30` |
| `Flags` | `string` | read-write | - | `"untagged"` |
| `IPVersion` | `uint32` | read-write | - | `0` |
| `Name` | `string` | `writable`, `persistent` | - | `""` |

#### `NetMaster.WAN.Intf.PPP` (Instances seen: `1`, Example: `NetMaster.WAN.Intf.PPP`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DialOnPlug` | `bool` | read-write | - | `false` |
| `DialOnPlugIdleTimeout` | `uint32` | read-write | - | `30` |
| `Enable` | `bool` | read-write | - | `false` |
| `IPVersion` | `uint32` | read-write | - | `0` |
| `LCPEcho` | `uint32` | read-write | - | `30` |
| `LCPEchoRetry` | `uint32` | read-write | - | `3` |
| `MaxMRUSize` | `uint32` | read-write | - | `1492` |
| `Name` | `string` | read-write | - | `""` |
| `Password` | `string` | read-write | - | `""` |
| `Username` | `string` | read-write | - | `""` |

#### `NetMaster.WAN.Intf.PPP.Service` (Instances seen: `1`, Example: `NetMaster.WAN.Intf.PPP.Service`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DialOnPlug` | `bool` | read-write | - | `false` |
| `DialOnPlugIdleTimeout` | `uint32` | read-write | - | `30` |
| `Enable` | `bool` | read-write | - | `false` |
| `Flags` | `string` | read-write | - | `""` |
| `IPVersion` | `uint32` | read-write | - | `0` |
| `Name` | `string` | read-write | - | `""` |

#### `NetMaster.WAN.Intf.Service` (Instances seen: `1`, Example: `NetMaster.WAN.Intf.Service`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DialOnPlug` | `bool` | read-write | - | `false` |
| `DialOnPlugIdleTimeout` | `uint32` | read-write | - | `30` |
| `Enable` | `bool` | read-write | - | `false` |
| `Flags` | `string` | read-write | - | `""` |
| `IPVersion` | `uint32` | read-write | - | `0` |
| `Name` | `string` | read-write | - | `""` |

#### `NetMaster.WAN.Intf.StaticRoute` (Instances seen: `1`, Example: `NetMaster.WAN.Intf.StaticRoute`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Dst` | `string` | read-write | - | `""` |
| `DstLen` | `uint32` | read-write | - | `0` |
| `Enable` | `bool` | read-write | - | `false` |
| `Gateway` | `string` | read-write | - | `""` |
| `Table` | `string` | read-write | - | `"main"` |

### 2.9 `Time` Data Model Objects

#### `Time` (Instances seen: `1`, Example: `Time`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CurrentLocalTime` | `date_time` | `read_only` | - | `"2026-10-28T02:10:56Z"` |
| `DaylightSavingsEnd` | `date_time` | read-write | - | `"2027-10-31T03:00:00Z"` |
| `DaylightSavingsStart` | `date_time` | read-write | - | `"2027-03-28T02:00:00Z"` |
| `DaylightSavingsUsed` | `bool` | read-write | - | `true` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `Interface` | `string` | `writable`, `persistent` | - | `"data"` |
| `LastTimeAdjustment` | `int32` | read-write | - | `-1` |
| `ListenOn1` | `string` | `writable`, `persistent` | - | `""` |
| `ListenOn2` | `string` | `writable`, `persistent` | - | `""` |
| `ListenOn3` | `string` | `writable`, `persistent` | - | `""` |
| `ListenOn4` | `string` | `writable`, `persistent` | - | `""` |
| `ListenOn5` | `string` | `writable`, `persistent` | - | `""` |
| `LocalTimeZone` | `string` | read-write | - | `"CET-1CEST,M3.5.0,M10.5.0/3"` |
| `LocalTimeZoneName` | `string` | `writable`, `persistent` | - | `"Amsterdam, Bern, Rome, Stockholm"` |
| `NTPReqInterval` | `uint32` | `writable`, `persistent` | - | `86400` |
| `NTPServer1` | `string` | `writable`, `persistent` | - | `"ntppool.time.nl"` |
| `NTPServer1IP` | `string` | read-write | - | `""` |
| `NTPServer2` | `string` | `writable`, `persistent` | - | `"time.kpn.net"` |
| `NTPServer2IP` | `string` | read-write | - | `""` |
| `NTPServer3` | `string` | `writable`, `persistent` | - | `"0.nl.pool.ntp.org"` |
| `NTPServer3IP` | `string` | read-write | - | `""` |
| `NTPServer4` | `string` | `writable`, `persistent` | - | `"1.nl.pool.ntp.org"` |
| `NTPServer4IP` | `string` | read-write | - | `""` |
| `NTPServer5` | `string` | `writable`, `persistent` | - | `"2.nl.pool.ntp.org"` |
| `NTPServer5IP` | `string` | read-write | - | `""` |
| `PreferredServer` | `string` | `writable`, `persistent` | - | `""` |
| `Retry1` | `string` | `writable`, `persistent` | - | `""` |
| `Retry2` | `string` | `writable`, `persistent` | - | `""` |
| `Retry3` | `string` | `writable`, `persistent` | - | `""` |
| `Retry4` | `string` | `writable`, `persistent` | - | `""` |
| `Retry5` | `string` | `writable`, `persistent` | - | `""` |
| `Status` | `string` | `read_only` | - | `"Synchronized"` |
| `SyncMode` | `string` | `writable`, `persistent` | - | `"openntpd"` |
| `SyncModeList` | `string` | `read_only` | - | `"openntpd,simple.sh"` |

### 2.10 `ToD` Data Model Objects

#### `ToD` (Instances seen: `1`, Example: `ToD`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BlacklistDevices` | `string` | `read_only`, `persistent` | - | `""` |
| `BlockDevices` | `bool` | `writable`, `persistent` | - | `false` |
| `BlockExpression` | `string` | `writable`, `persistent` | - | `"lan and physical and not self and infected"` |
| `GlobalBlockEnable` | `bool` | `writable`, `persistent` | - | `false` |
| `WhitelistCoverage` | `string` | `writable`, `persistent` | - | `""` |
| `WhitelistDevices` | `string` | `writable`, `persistent` | - | `""` |

#### `ToD.MaxSurfTime` (Instances seen: `1`, Example: `ToD.MaxSurfTime`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `Granularity` | `uint32` | `writable`, `persistent` | range/len: `1..1440` | `5` |
| `SubjectNumberOfEntries` | `uint32` | `read_only` | - | `0` |

#### `ToD.MaxSurfTime.Subject` (Instances seen: `1`, Example: `ToD.MaxSurfTime.Subject`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AllowedFri` | `uint32` | `writable`, `persistent` | range/len: `0..1440` | `1440` |
| `AllowedMon` | `uint32` | `writable`, `persistent` | range/len: `0..1440` | `1440` |
| `AllowedSat` | `uint32` | `writable`, `persistent` | range/len: `0..1440` | `1440` |
| `AllowedSun` | `uint32` | `writable`, `persistent` | range/len: `0..1440` | `1440` |
| `AllowedThu` | `uint32` | `writable`, `persistent` | range/len: `0..1440` | `1440` |
| `AllowedTue` | `uint32` | `writable`, `persistent` | range/len: `0..1440` | `1440` |
| `AllowedWed` | `uint32` | `writable`, `persistent` | range/len: `0..1440` | `1440` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `Status` | `string` | `read_only` | - | `"<ERROR>"` |
| `Subject` | `string` | `writable`, `persistent` | - | `""` |
| `TimeConsumed` | `uint32` | `read_only`, `persistent` | - | `0` |
| `TimeLeft` | `uint32` | `read_only`, `persistent` | - | `1440` |

### 2.11 `Scheduler` Data Model Objects

#### `Scheduler` (Instances seen: `1`, Example: `Scheduler`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `TypesNumberOfEntries` | `uint32` | `read_only` | - | `2` |

### 2.12 `UPnP-IGD` Data Model Objects

#### `UPnP-IGD` (Instances seen: `1`, Example: `UPnP-IGD`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AllowedHostHeader` | `string` | `writable`, `persistent` | - | `"mijnmodem.kpn, mijnmodem.kpn.home, mijnmodem, mijnmodem.home, lan, lan.home,...` |
| `AlwaysStartIgdDaemon` | `bool` | `writable`, `persistent` | - | `true` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `FriendlyName` | `string` | `writable`, `persistent` | - | `"InternetBox"` |
| `ModelName` | `string` | `writable`, `persistent` | - | `"B12"` |
| `ModelNumber` | `string` | `writable`, `persistent` | - | `"1.0"` |
| `TR064ServiceURL` | `string` | read-write | - | `""` |
| `WANAccessProvider` | `string` | `writable`, `persistent` | - | `"KPN"` |

#### `UPnP-IGD.PnP-X` (Instances seen: `1`, Example: `UPnP-IGD.PnP-X`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `HardwareId-DID` | `string` | `writable`, `persistent` | - | `"0000"` |
| `HardwareId-RID` | `string` | `writable`, `persistent` | - | `"000000"` |
| `HardwareId-SID` | `string` | `writable`, `persistent` | - | `"00"` |
| `HardwareId-VID` | `string` | `writable`, `persistent` | - | `"0000"` |

#### `UPnP-IGD.UDN` (Instances seen: `1`, Example: `UPnP-IGD.UDN`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Id` | `string` | `read_only` | - | `""` |
| `Value` | `string` | `read_only` | - | `""` |

#### `UPnP-IGD.UDN.<UDNKey>` (Instances seen: `3`, Example: `UPnP-IGD.UDN.InternetGatewayDevice`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Id` | `string` | `read_only` | - | `"InternetGatewayDevice"` |
| `Value` | `string` | `read_only` | - | `"uuid:a4ea66ff-e582-3d19-861b-67ae9fca7ef9"` |

### 2.13 `LEDs` Data Model Objects

#### `LEDs.LED` (Instances seen: `1`, Example: `LEDs.LED`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BlinkPeriod` | `uint32` | `read_only` | - | `0` |
| `Brightness` | `uint8` | `writable`, `persistent` | range/len: `0..255` | `255` |
| `CalibrationTable` | `string` | `read_only` | - | `"0:0,128:128,255:255"` |
| `CurrentColor` | `string` | `read_only` | - | `"Off"` |
| `Path` | `string` | `read_only` | - | `""` |

#### `LEDs.LED.<LEDKey>` (Instances seen: `7`, Example: `LEDs.LED.PowerGreen`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BlinkPeriod` | `uint32` | `read_only` | - | `0` |
| `Brightness` | `uint8` | `writable`, `persistent` | range/len: `0..255` | `255` |
| `CalibrationTable` | `string` | `read_only` | - | `"0:0,128:128,255:255"` |
| `CurrentColor` | `string` | `read_only` | - | `"PlainGreen"` |
| `Path` | `string` | `read_only` | - | `"/var/dev/led/PowerGreen"` |

### 2.14 `SSW` Data Model Objects

#### `SSW.APRoaming` (Instances seen: `1`, Example: `SSW.APRoaming`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `LogSize` | `uint32` | `writable`, `persistent` | - | `5` |

#### `SSW.APRoaming.Config` (Instances seen: `1`, Example: `SSW.APRoaming.Config`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ActivationFailPeriod` | `uint32` | `writable`, `persistent` | range/len: `10..` | `30` |
| `AllowRoamWhilePrioTrafficBusy` | `bool` | `writable`, `persistent` | - | `false` |
| `AllowRoamWhileTrafficBusy` | `bool` | `writable`, `persistent` | - | `false` |
| `BandsAllowed` | `string` | `writable`, `persistent` | - | `"5GHz,6GHz"` |
| `BusyRoamScoreThreshold` | `uint32` | `writable`, `persistent` | - | `249` |
| `BusyScoreGainBase` | `uint32` | `writable`, `persistent` | - | `80` |
| `BusyScoreGainFactor` | `uint32` | `writable`, `persistent` | range/len: `1..1000` | `500` |
| `BusyThreshold` | `uint32` | `writable`, `persistent` | - | `30` |
| `ConnectFailPeriod` | `uint32` | `writable`, `persistent` | range/len: `20..` | `30` |
| `DecayPeriod` | `uint32` | `writable`, `persistent` | - | `3600` |
| `DownSteerThreshold` | `uint32` | `writable`, `persistent` | - | `200` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `EnableMLORoaming` | `bool` | `writable`, `persistent` | - | `true` |
| `FailureDelay` | `int32` | `writable`, `persistent` | - | `43200` |
| `FailureDelayMultiplier` | `string` | `writable`, `persistent` | - | `"1,1,2,2,4,4,0"` |
| `GroupName` | `string` | `writable`, `persistent` | - | `"lan"` |
| `HighFreqBonus` | `uint32` | `writable`, `persistent` | - | `150` |
| `IdleRoamScoreThreshold` | `uint32` | `writable`, `persistent` | - | `300` |
| `IdleScoreGainBase` | `uint32` | `writable`, `persistent` | - | `60` |
| `IdleScoreGainFactor` | `uint32` | `writable`, `persistent` | range/len: `1..1000` | `300` |
| `MaxDepth` | `int32` | `writable`, `persistent` | - | `-1` |
| `MaxPenalty` | `uint32` | `writable`, `persistent` | - | `30` |
| `MaxScanFailureCount` | `uint32` | `writable`, `persistent` | - | `100` |
| `MaxWirelessDepth` | `int32` | `writable`, `persistent` | - | `-1` |
| `MinimalConnectionPeriod` | `uint32` | `writable`, `persistent` | - | `1200` |
| `MinimalRoamTimeout` | `uint32` | `writable`, `persistent` | - | `1800` |
| `PenaltyDecay` | `uint32` | `writable`, `persistent` | - | `1` |
| `PenaltyDivider` | `uint32` | `writable`, `persistent` | - | `3` |
| `PenaltyFactor` | `int32` | `writable`, `persistent` | - | `10000` |
| `RoamMode` | `string` | `writable`, `persistent` | - | `"MasterOnly"` |
| `RoamingPeriod` | `uint32` | `writable`, `persistent` | - | `3600` |
| `RssiAvoidanceThreshold` | `int16` | `writable`, `persistent` | - | `-87` |
| `SNRThreshold` | `uint16` | `writable`, `persistent` | - | `5` |
| `ScanTriggerCount` | `uint32` | `writable`, `persistent` | range/len: `1..` | `2` |
| `ScanTriggerPeriod` | `uint32` | `writable`, `persistent` | - | `20` |
| `StartRoamOnNewEssAp` | `bool` | `writable`, `persistent` | - | `true` |
| `TopologyThresholdReduction` | `uint32` | `writable`, `persistent` | - | `50` |
| `UpSteerThreshold` | `uint32` | `writable`, `persistent` | - | `100` |

#### `SSW.APRoaming.Config.MultiBackhaul` (Instances seen: `1`, Example: `SSW.APRoaming.Config.MultiBackhaul`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `MinimumScore` | `uint32` | `writable`, `persistent` | - | `300` |
| `SameDevice` | `bool` | `writable`, `persistent` | - | `true` |

#### `SSW.APRoaming.Log` (Instances seen: `1`, Example: `SSW.APRoaming.Log`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ActivationTimeStamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `AssociationTimeStamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `ConnectApBand` | `string` | `read_only` | - | `""` |
| `ConnectApChannel` | `uint32` | `read_only` | - | `0` |
| `ConnectApDepth` | `int32` | `read_only` | - | `0` |
| `ConnectApLocalNoise` | `int32` | `read_only` | - | `0` |
| `ConnectApLocalSNR` | `int32` | `read_only` | - | `0` |
| `ConnectApLocalTimestamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `ConnectApName` | `string` | `read_only` | - | `""` |
| `ConnectApRemoteNoise` | `int32` | `read_only` | - | `0` |
| `ConnectApRemoteSNR` | `int32` | `read_only` | - | `0` |
| `ConnectApRemoteTimestamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `ConnectApScore` | `uint32` | `read_only` | - | `0` |
| `ConnectApWirelessDepth` | `int32` | `read_only` | - | `0` |
| `ConnectBands` | `string` | `read_only` | - | `""` |
| `ConnectIsMLO` | `bool` | `read_only` | - | `false` |
| `DisassociationTimeStamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `LastAssociationTimeStamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `MACAddress` | `string` | `read_only` | - | `""` |
| `Result` | `string` | `read_only` | - | `"Unknown"` |
| `RoamTime` | `uint32` | `read_only` | - | `0` |
| `SourceApBand` | `string` | `read_only` | - | `""` |
| `SourceApChannel` | `uint32` | `read_only` | - | `0` |
| `SourceApDepth` | `int32` | `read_only` | - | `0` |
| `SourceApLocalNoise` | `int32` | `read_only` | - | `0` |
| `SourceApLocalSNR` | `int32` | `read_only` | - | `0` |
| `SourceApLocalTimestamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `SourceApName` | `string` | `read_only` | - | `""` |
| `SourceApRemoteNoise` | `int32` | `read_only` | - | `0` |
| `SourceApRemoteSNR` | `int32` | `read_only` | - | `0` |
| `SourceApRemoteTimestamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `SourceApScore` | `uint32` | `read_only` | - | `0` |
| `SourceApWirelessDepth` | `int32` | `read_only` | - | `0` |
| `SourceBands` | `string` | `read_only` | - | `""` |
| `SourceIsMLO` | `bool` | `read_only` | - | `false` |
| `Status` | `string` | `read_only` | - | `"Unknown"` |
| `Succeeded` | `bool` | `read_only` | - | `false` |
| `SyncTime` | `uint32` | `read_only` | - | `0` |
| `TargetApBand` | `string` | `read_only` | - | `""` |
| `TargetApChannel` | `uint32` | `read_only` | - | `0` |
| `TargetApDepth` | `int32` | `read_only` | - | `0` |
| `TargetApLocalNoise` | `int32` | `read_only` | - | `0` |
| `TargetApLocalObsTimestamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `TargetApLocalObsType` | `string` | `read_only` | - | `""` |
| `TargetApLocalSNR` | `int32` | `read_only` | - | `0` |
| `TargetApName` | `string` | `read_only` | - | `""` |
| `TargetApRemoteNoise` | `int32` | `read_only` | - | `0` |
| `TargetApRemoteObsTimeStamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `TargetApRemoteObsType` | `string` | `read_only` | - | `""` |
| `TargetApRemoteSNR` | `int32` | `read_only` | - | `0` |
| `TargetApScore` | `uint32` | `read_only` | - | `0` |
| `TargetApWirelessDepth` | `int32` | `read_only` | - | `0` |
| `TargetBands` | `string` | `read_only` | - | `""` |
| `TargetIsMLO` | `bool` | `read_only` | - | `false` |
| `TimeStamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |

#### `SSW.APRoaming.Stats.Roam` (Instances seen: `1`, Example: `SSW.APRoaming.Stats.Roam`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `LastTimestamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `Nr24GHzRoamFails` | `uint32` | `read_only` | - | `0` |
| `Nr24GHzRoamSuccess` | `uint32` | `read_only` | - | `0` |
| `Nr5GHzRoamFails` | `uint32` | `read_only` | - | `0` |
| `Nr5GHzRoamSuccess` | `uint32` | `read_only` | - | `0` |
| `Nr6GHzRoamFails` | `uint32` | `read_only` | - | `0` |
| `Nr6GHzRoamSuccess` | `uint32` | `read_only` | - | `0` |
| `NrDownRoamFails` | `uint32` | `read_only` | - | `0` |
| `NrDownRoamSuccess` | `uint32` | `read_only` | - | `0` |
| `NrFail` | `uint32` | `read_only` | - | `0` |
| `NrSuccess` | `uint32` | `read_only` | - | `0` |
| `NrTrigger` | `uint32` | `read_only` | - | `0` |
| `NrUpRoamFails` | `uint32` | `read_only` | - | `0` |
| `NrUpRoamSuccess` | `uint32` | `read_only` | - | `0` |

#### `SSW.APRoaming.Stats.Scan` (Instances seen: `1`, Example: `SSW.APRoaming.Stats.Scan`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `LastTimestamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `NrFail` | `uint32` | `read_only` | - | `0` |
| `NrSuccess` | `uint32` | `read_only` | - | `0` |
| `NrTrigger` | `uint32` | `read_only` | - | `0` |

#### `SSW.DataElements.AssociationEvent` (Instances seen: `1`, Example: `SSW.DataElements.AssociationEvent`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `MaxNrElements` | `uint32` | `writable`, `persistent` | - | `10` |
| `TotalNrAssociations` | `uint32` | `read_only` | - | `1027` |

#### `SSW.DataElements.AssociationEvent.AssociationEventData` (Instances seen: `1`, Example: `SSW.DataElements.AssociationEvent.AssociationEventData`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BSSID` | `string` | `read_only` | - | `""` |
| `GlobalName` | `string` | `read_only` | - | `""` |
| `MACAddress` | `string` | `read_only` | - | `""` |
| `OperatingFrequencyBand` | `string` | `read_only` | - | `""` |
| `SignalNoiseRatio` | `int32` | read-write | - | `0` |
| `SignalStrength` | `int32` | read-write | - | `0` |
| `TimeStamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |

#### `SSW.DataElements.AssociationEvent.AssociationEventData.<AssociationEventDataKey>` (Instances seen: `5`, Example: `SSW.DataElements.AssociationEvent.AssociationEventData.951`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BSSID` | `string` | `read_only` | - | `"02:00:00:00:04:07"` |
| `GlobalName` | `string` | `read_only` | - | `"_02:00:00:00:02:00_vap2g0priv"` |
| `MACAddress` | `string` | `read_only` | - | `"02:00:00:00:03:05"` |
| `OperatingFrequencyBand` | `string` | `read_only` | - | `"2.4GHz"` |
| `SignalNoiseRatio` | `int32` | read-write | - | `32` |
| `SignalStrength` | `int32` | read-write | - | `-57` |
| `TimeStamp` | `date_time` | `read_only` | - | `"2026-10-27T22:32:59Z"` |

#### `SSW.DataElements.Config.OperatingStandardProfile` (Instances seen: `1`, Example: `SSW.DataElements.Config.OperatingStandardProfile`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Alias` | `string` | `writable`, `persistent` | - | `""` |
| `Enabled2` | `string` | `writable`, `persistent` | - | `""` |
| `Enabled5` | `string` | `writable`, `persistent` | - | `""` |
| `Enabled6` | `string` | `writable`, `persistent` | - | `""` |

#### `SSW.DataElements.DisassociationEvent` (Instances seen: `1`, Example: `SSW.DataElements.DisassociationEvent`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `MaxNrElements` | `uint32` | `writable`, `persistent` | - | `10` |
| `TotalNrAssociations` | `uint32` | `read_only` | - | `1028` |

#### `SSW.DataElements.DisassociationEvent.DisassociationEventData` (Instances seen: `1`, Example: `SSW.DataElements.DisassociationEvent.DisassociationEventData`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AssocationTimeStamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `BSSID` | `string` | `read_only` | - | `""` |
| `BytesReceived` | `uint64` | read-write | - | `0` |
| `BytesSent` | `uint64` | read-write | - | `0` |
| `ErrorsReceived` | `uint32` | read-write | - | `0` |
| `ErrorsSents` | `uint32` | read-write | - | `0` |
| `FailedRetransCount` | `uint32` | read-write | - | `0` |
| `FailedRxRetransCount` | `uint32` | read-write | - | `0` |
| `GlobalName` | `string` | `read_only` | - | `""` |
| `MACAddress` | `string` | `read_only` | - | `""` |
| `OperatingFrequencyBand` | `string` | `read_only` | - | `""` |
| `PacketsReceived` | `uint64` | read-write | - | `0` |
| `PacketsSent` | `uint64` | read-write | - | `0` |
| `ReasonCode` | `uint32` | read-write | - | `0` |
| `RetransCount` | `uint32` | read-write | - | `0` |
| `RxRetransCount` | `uint32` | read-write | - | `0` |
| `SignalNoiseRatio` | `int32` | read-write | - | `0` |
| `SignalStrength` | `int32` | read-write | - | `0` |
| `TimeStamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |

#### `SSW.DataElements.DisassociationEvent.DisassociationEventData.<DisassociationEventDataKey>` (Instances seen: `5`, Example: `SSW.DataElements.DisassociationEvent.DisassociationEventData.1024`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AssocationTimeStamp` | `date_time` | `read_only` | - | `"2026-10-27T22:27:28.307252Z"` |
| `BSSID` | `string` | `read_only` | - | `"02:00:00:00:04:0d"` |
| `BytesReceived` | `uint64` | read-write | - | `417474` |
| `BytesSent` | `uint64` | read-write | - | `594427` |
| `ErrorsReceived` | `uint32` | read-write | - | `0` |
| `ErrorsSents` | `uint32` | read-write | - | `0` |
| `FailedRetransCount` | `uint32` | read-write | - | `0` |
| `FailedRxRetransCount` | `uint32` | read-write | - | `0` |
| `GlobalName` | `string` | `read_only` | - | `"vap2g0priv"` |
| `MACAddress` | `string` | `read_only` | - | `"02:00:00:00:03:05"` |
| `OperatingFrequencyBand` | `string` | `read_only` | - | `"2.4GHz"` |
| `PacketsReceived` | `uint64` | read-write | - | `1767` |
| `PacketsSent` | `uint64` | read-write | - | `1664` |
| `ReasonCode` | `uint32` | read-write | - | `12` |
| `RetransCount` | `uint32` | read-write | - | `349` |
| `RxRetransCount` | `uint32` | read-write | - | `53` |
| `SignalNoiseRatio` | `int32` | read-write | - | `31` |
| `SignalStrength` | `int32` | read-write | - | `-66` |
| `TimeStamp` | `date_time` | `read_only` | - | `"2026-10-27T22:32:31.448142Z"` |

#### `SSW.DataElements.Network` (Instances seen: `1`, Example: `SSW.DataElements.Network`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | read-write | - | `true` |
| `EnableRadiosOnTargetEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `MLOAvailable` | `bool` | `writable`, `persistent` | - | `true` |
| `MLOEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `Mode` | `string` | `writable`, `persistent` | - | `"FunctionWrite"` |
| `PersistentEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `ShutdownForce` | `string` | `writable`, `persistent` | - | `"Capable"` |
| `ShutdownTimeout` | `uint32` | `writable`, `persistent` | range/len: `5000..300000` | `35000` |
| `TargetEnable` | `bool` | `read_only` | - | `true` |

#### `SSW.DataElements.Network.APMLDTemplate` (Instances seen: `1`, Example: `SSW.DataElements.Network.APMLDTemplate`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Alias` | `string` | `writable`, `persistent` | - | `""` |
| `EMLMREnable` | `bool` | `writable`, `persistent` | - | `true` |
| `EMLSREnable` | `bool` | `writable`, `persistent` | - | `true` |
| `GroupName` | `string` | `writable`, `persistent` | - | `""` |
| `MLOEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `STREnable` | `bool` | `writable`, `persistent` | - | `true` |
| `SingleMLDUnit` | `int32` | `writable`, `persistent` | range/len: `-1..24` | `-1` |
| `SplitMLDMode` | `string` | `writable`, `persistent` | - | `"Config"` |

#### `SSW.DataElements.Network.Band` (Instances seen: `1`, Example: `SSW.DataElements.Network.Band`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Band` | `string` | `read_only`, `persistent` | - | `"2.4"` |
| `Enable` | `bool` | read-write | - | `true` |
| `Mode` | `string` | `writable`, `persistent` | - | `"Write"` |
| `PersistentEnable` | `bool` | `writable`, `persistent` | - | `true` |

#### `SSW.DataElements.Network.Band.<BandKey>` (Instances seen: `3`, Example: `SSW.DataElements.Network.Band.Band24`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Band` | `string` | `read_only`, `persistent` | - | `"2.4"` |
| `Enable` | `bool` | read-write | - | `true` |
| `Mode` | `string` | `writable`, `persistent` | - | `"Write"` |
| `PersistentEnable` | `bool` | `writable`, `persistent` | - | `true` |

#### `SSW.DataElements.Network.Band.<BandKey>.Stats` (Instances seen: `3`, Example: `SSW.DataElements.Network.Band.Band24.Stats`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `LastEnableChangeReason` | `string` | `read_only` | - | `""` |
| `LastEnableChangeTimestamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |

#### `SSW.DataElements.Network.Band.Stats` (Instances seen: `1`, Example: `SSW.DataElements.Network.Band.Stats`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `LastEnableChangeReason` | `string` | `read_only` | - | `""` |
| `LastEnableChangeTimestamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |

#### `SSW.DataElements.Network.Group` (Instances seen: `1`, Example: `SSW.DataElements.Network.Group`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CombinedMode` | `bool` | `writable`, `persistent` | - | `false` |
| `DeviceList` | `string` | `writable`, `persistent` | - | `"All"` |
| `Enable` | `bool` | read-write | - | `true` |
| `HaulType` | `string` | `writable`, `persistent` | - | `"Fronthaul"` |
| `Name` | `string` | `writable`, `persistent` | - | `"lan"` |
| `PersistentEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `WPSPriority` | `uint32` | `writable`, `persistent` | - | `0` |

#### `SSW.DataElements.Network.Group.<GroupKey>` (Instances seen: `3`, Example: `SSW.DataElements.Network.Group.lan`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CombinedMode` | `bool` | `writable`, `persistent` | - | `true` |
| `DeviceList` | `string` | `writable`, `persistent` | - | `"All"` |
| `Enable` | `bool` | read-write | - | `true` |
| `HaulType` | `string` | `writable`, `persistent` | - | `"Fronthaul"` |
| `Name` | `string` | `writable`, `persistent` | - | `"lan"` |
| `PersistentEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `WPSPriority` | `uint32` | `writable`, `persistent` | - | `0` |

#### `SSW.DataElements.Network.Group.<GroupKey>.Stats` (Instances seen: `3`, Example: `SSW.DataElements.Network.Group.lan.Stats`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `LastEnableChangeReason` | `string` | `read_only` | - | `""` |
| `LastEnableChangeTimestamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |

#### `SSW.DataElements.Network.Group.Stats` (Instances seen: `1`, Example: `SSW.DataElements.Network.Group.Stats`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `LastEnableChangeReason` | `string` | `read_only` | - | `""` |
| `LastEnableChangeTimestamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |

#### `SSW.DataElements.Network.RadioReadConfig` (Instances seen: `1`, Example: `SSW.DataElements.Network.RadioReadConfig`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ReadEnable` | `string` | `writable`, `persistent` | - | `"DriverConfig"` |

#### `SSW.DataElements.Network.RadioTemplate` (Instances seen: `1`, Example: `SSW.DataElements.Network.RadioTemplate`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Band` | `string` | `writable`, `persistent` | - | `""` |
| `Enable` | `bool` | read-write | - | `true` |
| `Name` | `string` | `writable`, `persistent` | - | `""` |
| `OperatingStandardProfile` | `string` | `writable`, `persistent` | - | `""` |
| `PersistEnable` | `bool` | `writable`, `persistent` | - | `false` |

#### `SSW.DataElements.Network.RadioTemplate.<RadioTemplateKey>` (Instances seen: `2`, Example: `SSW.DataElements.Network.RadioTemplate.rad2g`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Band` | `string` | `writable`, `persistent` | - | `"2.4GHz"` |
| `Enable` | `bool` | read-write | - | `true` |
| `Name` | `string` | `writable`, `persistent` | - | `"rad2g"` |
| `OperatingStandardProfile` | `string` | `writable`, `persistent` | - | `""` |
| `PersistEnable` | `bool` | `writable`, `persistent` | - | `true` |

#### `SSW.DataElements.Network.SSID` (Instances seen: `1`, Example: `SSW.DataElements.Network.SSID`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `APMLDTemplate` | `string` | `writable`, `persistent` | - | `""` |
| `Band` | `string` | `writable`, `persistent` | - | `""` |
| `DeviceList` | `string` | `writable`, `persistent` | - | `"All"` |
| `Enable` | `bool` | read-write | - | `true` |
| `GroupName` | `string` | `writable`, `persistent` | - | `""` |
| `HasLocalBSS` | `bool` | `writable`, `persistent` | - | `false` |
| `HaulType` | `string` | `writable`, `persistent` | - | `"Default"` |
| `MACFilteringMode` | `string` | `writable`, `persistent` | - | `"Off"` |
| `MLDUnit` | `int32` | `read_only` | - | `-1` |
| `MLOEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `MirrorSSID` | `string` | `writable`, `persistent` | - | `""` |
| `MirrorSSIDMACFiltering` | `string` | `writable`, `persistent` | - | `""` |
| `Mode` | `string` | `writable`, `persistent` | - | `"Read"` |
| `Name` | `string` | `writable`, `persistent` | - | `""` |
| `PassPhrase` | `string` | `writable`, `persistent` | - | `""` |
| `PersistentEnable` | `bool` | `writable`, `persistent` | - | `false` |
| `SSID` | `string` | `writable`, `persistent` | - | `""` |
| `SSIDAdvertisementEnabled` | `bool` | `writable`, `persistent` | - | `false` |
| `SecurityModeEnabled` | `string` | `writable`, `persistent` | - | `""` |
| `SecurityModesSupported` | `string` | `writable`, `persistent` | - | `""` |
| `SplitMLDUnit` | `int32` | `writable`, `persistent` | range/len: `-1..24` | `-1` |
| `UAPSDEnable` | `bool` | `writable`, `persistent` | - | `false` |
| `WMMEnable` | `bool` | `writable`, `persistent` | - | `true` |

#### `SSW.DataElements.Network.SSID.<SSIDKey>` (Instances seen: `9`, Example: `SSW.DataElements.Network.SSID.priv2g`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `APMLDTemplate` | `string` | `writable`, `persistent` | - | `""` |
| `Band` | `string` | `writable`, `persistent` | - | `"2.4"` |
| `DeviceList` | `string` | `writable`, `persistent` | - | `"All"` |
| `Enable` | `bool` | read-write | - | `true` |
| `GroupName` | `string` | `writable`, `persistent` | - | `"lan"` |
| `HasLocalBSS` | `bool` | `writable`, `persistent` | - | `true` |
| `HaulType` | `string` | `writable`, `persistent` | - | `"Default"` |
| `MACFilteringMode` | `string` | `writable`, `persistent` | - | `"Off"` |
| `MLDUnit` | `int32` | `read_only` | - | `-1` |
| `MLOEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `MirrorSSID` | `string` | `writable`, `persistent` | - | `""` |
| `MirrorSSIDMACFiltering` | `string` | `writable`, `persistent` | - | `""` |
| `Mode` | `string` | `writable`, `persistent` | - | `"Read"` |
| `Name` | `string` | `writable`, `persistent` | - | `"priv2g"` |
| `PassPhrase` | `string` | `writable`, `persistent` | - | `"<redacted>"` |
| `PersistentEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `SSID` | `string` | `writable`, `persistent` | - | `"KPN_EXAMPLE"` |
| `SSIDAdvertisementEnabled` | `bool` | `writable`, `persistent` | - | `true` |
| `SecurityModeEnabled` | `string` | `writable`, `persistent` | - | `"WPA2-WPA3-Personal"` |
| `SecurityModesSupported` | `string` | `writable`, `persistent` | - | `"WPA2-Personal,WPA3-Personal,WPA2-WPA3-Personal"` |
| `SplitMLDUnit` | `int32` | `writable`, `persistent` | range/len: `-1..24` | `-1` |
| `UAPSDEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `WMMEnable` | `bool` | `writable`, `persistent` | - | `true` |

#### `SSW.DataElements.Network.SSID.<SSIDKey>.MACFilteringEntries` (Instances seen: `9`, Example: `SSW.DataElements.Network.SSID.priv2g.MACFilteringEntries`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Alias` | `string` | read-write | - | `""` |
| `MACAddress` | `string` | read-write | - | `""` |

#### `SSW.DataElements.Network.SSID.<SSIDKey>.Stats` (Instances seen: `9`, Example: `SSW.DataElements.Network.SSID.priv2g.Stats`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DisableReason` | `string` | `read_only` | - | `"S.PE"` |
| `NrApActualUp` | `uint32` | `read_only` | - | `2` |
| `NrApExpectedUp` | `uint32` | `read_only` | - | `2` |
| `NrApLinked` | `uint32` | `read_only` | - | `2` |
| `TargetEnable` | `bool` | `read_only` | - | `true` |

#### `SSW.DataElements.Network.SSID.MACFilteringEntries` (Instances seen: `1`, Example: `SSW.DataElements.Network.SSID.MACFilteringEntries`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Alias` | `string` | read-write | - | `""` |
| `MACAddress` | `string` | read-write | - | `""` |

#### `SSW.DataElements.Network.SSID.Stats` (Instances seen: `1`, Example: `SSW.DataElements.Network.SSID.Stats`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DisableReason` | `string` | `read_only` | - | `"Default"` |
| `NrApActualUp` | `uint32` | `read_only` | - | `0` |
| `NrApExpectedUp` | `uint32` | `read_only` | - | `0` |
| `NrApLinked` | `uint32` | `read_only` | - | `0` |
| `TargetEnable` | `bool` | `read_only` | - | `false` |

#### `SSW.DataElements.Network.SSIDReadConfig` (Instances seen: `1`, Example: `SSW.DataElements.Network.SSIDReadConfig`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ReadEnable` | `string` | `writable`, `persistent` | - | `"DriverConfig"` |
| `ReadMACFiltering` | `string` | `writable`, `persistent` | - | `"DriverConfig"` |
| `ReadMultiAPType` | `string` | `writable`, `persistent` | - | `"DriverConfig"` |
| `ReadPersistentEnable` | `string` | `writable`, `persistent` | - | `"DriverConfig"` |
| `ReadSSID` | `string` | `writable`, `persistent` | - | `"DriverConfig"` |
| `ReadSSIDAdvert` | `string` | `writable`, `persistent` | - | `"DriverConfig"` |
| `ReadSecurity` | `string` | `writable`, `persistent` | - | `"DriverConfig"` |
| `ReadUAPSDEnable` | `string` | `writable`, `persistent` | - | `"DriverConfig"` |
| `ReadWMMEnable` | `string` | `writable`, `persistent` | - | `"DriverConfig"` |

#### `SSW.DataElements.Network.Stats` (Instances seen: `1`, Example: `SSW.DataElements.Network.Stats`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `LastEnableChangeReason` | `string` | `read_only` | - | `""` |
| `LastEnableChangeTimestamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `NrApActualUp` | `uint32` | `read_only` | - | `4` |
| `NrApExpectedUp` | `uint32` | `read_only` | - | `4` |
| `NrApLinked` | `uint32` | `read_only` | - | `12` |

#### `SSW.DataElements.Network.WPS` (Instances seen: `1`, Example: `SSW.DataElements.Network.WPS`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `PairingInProgress` | `bool` | `read_only` | - | `false` |

#### `SSW.DataElements.Network.WPS.Stats` (Instances seen: `1`, Example: `SSW.DataElements.Network.WPS.Stats`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CancelCount` | `uint32` | `read_only` | - | `0` |
| `ConnectCount` | `uint32` | `read_only` | - | `0` |
| `ErrorCount` | `uint32` | `read_only` | - | `0` |
| `FailCount` | `uint32` | `read_only` | - | `0` |
| `StartCount` | `uint32` | `read_only` | - | `0` |
| `TimeoutCount` | `uint32` | `read_only` | - | `0` |

#### `SSW.FeatureConfig` (Instances seen: `1`, Example: `SSW.FeatureConfig`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `NaStaMonPriorizationEnable` | `bool` | read-write | - | `false` |
| `NaStaMonPriorizationRssi` | `int32` | read-write | - | `-75` |
| `NaStaMonPriorizationScore` | `int32` | read-write | - | `-1` |

#### `SSW.FeatureConfig.AddOnMode` (Instances seen: `1`, Example: `SSW.FeatureConfig.AddOnMode`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Active` | `bool` | `read_only` | - | `false` |
| `ActiveTimeout` | `int32` | `writable`, `persistent` | range/len: `-1..` | `-1` |
| `AddonMACAddress` | `string` | `read_only` | - | `""` |
| `CurrentState` | `string` | `read_only`, `persistent` | - | `"Disabled"` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `LastStateChange` | `date_time` | `read_only`, `persistent` | - | `"2026-07-24T15:50:07Z"` |

#### `SSW.FeatureConfig.AssocMonitor` (Instances seen: `1`, Example: `SSW.FeatureConfig.AssocMonitor`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `Interval` | `uint32` | `writable`, `persistent` | - | `3600` |
| `MaxNbStations` | `uint32` | `writable`, `persistent` | - | `200` |

#### `SSW.FeatureConfig.AutoPairing` (Instances seen: `1`, Example: `SSW.FeatureConfig.AutoPairing`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CertificateExpirationDate` | `string` | `read_only`, `persistent` | - | `"2055-03-17T10:41:10Z"` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `IEEE80211kRequestTimeout` | `uint32` | `writable`, `persistent` | - | `10` |
| `MonitoringTimeout` | `uint32` | `writable`, `persistent` | - | `10` |
| `PairingTimeout` | `uint32` | `writable`, `persistent` | - | `120` |
| `RSSIThreshold` | `int32` | `writable`, `persistent` | - | `-40` |
| `VendorIEData` | `string` | `writable`, `persistent` | - | `"SSW_Master"` |

#### `SSW.FeatureConfig.AutoPairing.Stats` (Instances seen: `1`, Example: `SSW.FeatureConfig.AutoPairing.Stats`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CurrentState` | `string` | `read_only` | - | `""` |
| `IsSuccess` | `bool` | `read_only` | - | `false` |
| `MACAddress` | `string` | `read_only` | - | `""` |
| `NrAttempts` | `uint32` | `read_only` | - | `0` |

#### `SSW.FeatureConfig.BackhaulRecoveryAgent` (Instances seen: `1`, Example: `SSW.FeatureConfig.BackhaulRecoveryAgent`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Status` | `string` | `read_only` | - | `"Off"` |

#### `SSW.FeatureConfig.DataExportManager` (Instances seen: `1`, Example: `SSW.FeatureConfig.DataExportManager`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |

#### `SSW.FeatureConfig.DataExportManager.StaHistogramExportConfig` (Instances seen: `1`, Example: `SSW.FeatureConfig.DataExportManager.StaHistogramExportConfig`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `FileName` | `string` | `writable`, `persistent` | - | `"ssw_staHistogram_collection"` |
| `LineSize` | `uint32` | `writable`, `persistent` | - | `1000` |
| `MaxLines` | `uint32` | `writable`, `persistent` | - | `1024` |

#### `SSW.FeatureConfig.EnergySaving` (Instances seen: `1`, Example: `SSW.FeatureConfig.EnergySaving`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AirtimeThreshold` | `uint32` | `writable`, `persistent` | - | `50` |
| `AllowVideoStation` | `bool` | `writable`, `persistent` | - | `false` |
| `AntennaConfiguration` | `string` | `writable`, `persistent` | - | `"Divided"` |
| `DeltaThreshold` | `uint8` | `writable`, `persistent` | - | `10` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `EnableThreshold` | `uint32` | `writable`, `persistent` | - | `3` |
| `FeaturesRunning` | `string` | `read_only` | - | `""` |
| `MaxStatsLength` | `uint32` | `writable`, `persistent` | - | `8` |
| `ModesEnabled` | `string` | `writable`, `persistent` | - | `"AntennaCtrl"` |
| `RssiThreshold` | `int32` | `writable`, `persistent` | - | `-55` |
| `Status` | `bool` | `read_only` | - | `false` |

#### `SSW.FeatureConfig.EnergySaving.Stats` (Instances seen: `1`, Example: `SSW.FeatureConfig.EnergySaving.Stats`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CurrentState` | `string` | `read_only` | - | `""` |
| `LastUpTime` | `uint32` | `read_only` | - | `0` |
| `Name` | `string` | `read_only` | - | `""` |
| `NrActivations` | `uint32` | `read_only` | - | `0` |

#### `SSW.FeatureConfig.EpScoreSync` (Instances seen: `1`, Example: `SSW.FeatureConfig.EpScoreSync`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `UpdateInterval` | `uint32` | `writable`, `persistent` | range/len: `10..` | `60` |

#### `SSW.FeatureConfig.IEEE80211k` (Instances seen: `1`, Example: `SSW.FeatureConfig.IEEE80211k`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `NeighbourDisabledTargetBands` | `string` | `writable`, `persistent` | - | `""` |
| `RequestEnable` | `bool` | `writable`, `persistent` | - | `false` |

#### `SSW.FeatureConfig.IEEE80211k.BeaconRequestProfiles` (Instances seen: `1`, Example: `SSW.FeatureConfig.IEEE80211k.BeaconRequestProfiles`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AddNeighbour` | `bool` | `writable`, `persistent` | - | `true` |
| `BSSID` | `string` | `writable`, `persistent` | - | `"Any"` |
| `ChannelMode` | `string` | `writable`, `persistent` | - | `"Primary"` |
| `ChannelValue` | `uint8` | `writable`, `persistent` | - | `0` |
| `Duration` | `uint16` | `writable`, `persistent` | - | `4` |
| `IgnoreCapability` | `bool` | `writable`, `persistent` | - | `false` |
| `Mode` | `string` | `writable`, `persistent` | - | `"Auto"` |
| `Name` | `string` | `writable`, `persistent` | - | `""` |
| `OperClassMode` | `string` | `writable`, `persistent` | - | `"Auto"` |
| `OperClassValue` | `uint8` | `writable`, `persistent` | - | `0` |
| `RandomizationInterval` | `uint16` | `writable`, `persistent` | - | `0` |
| `ReportingDetail` | `uint8` | `writable`, `persistent` | - | `0` |
| `SSID` | `string` | `writable`, `persistent` | - | `"Auto"` |
| `ScanPrimaryChannelOnly` | `bool` | `writable`, `persistent` | - | `true` |

#### `SSW.FeatureConfig.IEEE80211r` (Instances seen: `1`, Example: `SSW.FeatureConfig.IEEE80211r`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `MobilityDomainSyncEnable` | `bool` | `writable`, `persistent` | - | `true` |

#### `SSW.FeatureConfig.LongStats` (Instances seen: `1`, Example: `SSW.FeatureConfig.LongStats`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `HistoryEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `SendEventOnAssoc` | `bool` | `writable`, `persistent` | - | `true` |
| `SendEventOnDisassoc` | `bool` | `writable`, `persistent` | - | `true` |
| `SendPeriodicEvent` | `bool` | `writable`, `persistent` | - | `false` |

#### `SSW.FeatureConfig.MultiBackhaul` (Instances seen: `1`, Example: `SSW.FeatureConfig.MultiBackhaul`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `SteeringEnable` | `bool` | `writable`, `persistent` | - | `false` |

#### `SSW.FeatureConfig.MultiBackhaul.Config` (Instances seen: `1`, Example: `SSW.FeatureConfig.MultiBackhaul.Config`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `PrioBand` | `string` | `writable`, `persistent` | - | `"6GHz"` |
| `PrioTargets` | `string` | `writable`, `persistent` | - | `"Ethernet,2.4GHz,5GHz"` |
| `Status` | `bool` | `read_only` | - | `false` |

#### `SSW.FeatureConfig.MultiBackhaul.Config.Station` (Instances seen: `1`, Example: `SSW.FeatureConfig.MultiBackhaul.Config.Station`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CurrentBackhaulFrequency` | `string` | read-write | - | `""` |
| `MACAddress` | `string` | read-write | - | `""` |
| `RuleName` | `string` | read-write | - | `""` |

#### `SSW.FeatureConfig.MultiBackhaul.Rules` (Instances seen: `1`, Example: `SSW.FeatureConfig.MultiBackhaul.Rules`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `PrioBand` | `string` | `writable`, `persistent` | - | `"6GHz"` |
| `Query` | `string` | `writable`, `persistent` | - | `""` |
| `Type` | `string` | `writable`, `persistent` | - | `"Gmap"` |

#### `SSW.FeatureConfig.MultiBackhaul.Rules.Station` (Instances seen: `1`, Example: `SSW.FeatureConfig.MultiBackhaul.Rules.Station`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CurrentBackhaulFrequency` | `string` | read-write | - | `""` |
| `MACAddress` | `string` | read-write | - | `""` |
| `RuleName` | `string` | read-write | - | `""` |

#### `SSW.FeatureConfig.NaStaStatMon.Config` (Instances seen: `1`, Example: `SSW.FeatureConfig.NaStaStatMon.Config`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | read-write | - | `false` |
| `Interval` | `uint32` | read-write | - | `1000` |

#### `SSW.FeatureConfig.NaStaStatMon.Station` (Instances seen: `1`, Example: `SSW.FeatureConfig.NaStaStatMon.Station`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `MAC` | `string` | `read_only` | - | `"00:00:00:00:00:00"` |

#### `SSW.FeatureConfig.NodeModel` (Instances seen: `1`, Example: `SSW.FeatureConfig.NodeModel`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `HistogramCycleInterval` | `uint32` | `writable`, `persistent` | - | `3600` |
| `SendTopologyEvent` | `bool` | `writable`, `persistent` | - | `false` |

#### `SSW.FeatureConfig.QoeScoreManager` (Instances seen: `1`, Example: `SSW.FeatureConfig.QoeScoreManager`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AggregationWindowInterval` | `uint32` | `writable`, `persistent` | - | `3600` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `NumberOfWindows` | `uint32` | `writable`, `persistent` | - | `24` |

#### `SSW.FeatureConfig.QoeScoreManager.AggregationConfig` (Instances seen: `1`, Example: `SSW.FeatureConfig.QoeScoreManager.AggregationConfig`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AvailScoreMaxPenalty` | `string` | `writable`, `persistent` | - | `"2.5"` |
| `SecondaryScoreMaxPenalty` | `string` | `writable`, `persistent` | - | `"1.0"` |
| `StationAggregationMaxTraffic` | `uint64` | `writable`, `persistent` | - | `1000000000` |
| `StationAggregationMinTraffic` | `uint64` | `writable`, `persistent` | - | `1000` |

#### `SSW.FeatureConfig.QoeScoreManager.AssocScoreConfig` (Instances seen: `1`, Example: `SSW.FeatureConfig.QoeScoreManager.AssocScoreConfig`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AWIDThreshold` | `uint32` | `writable`, `persistent` | - | `20` |
| `AwidScoreSource` | `string` | `writable`, `persistent` | - | `"1000,4000,8000,12000,16000,20000"` |
| `AwidScoreTarget` | `string` | `writable`, `persistent` | - | `"10,9,8,7,6,5"` |
| `ConfigName` | `string` | `writable`, `persistent` | - | `"AssocScoreV0.3"` |
| `ScoreToWeightSource` | `string` | `writable`, `persistent` | - | `"0,2,5,8"` |
| `ScoreToWeightTarget` | `string` | `writable`, `persistent` | - | `"3,2,1.5,1"` |
| `TAWIThreshold` | `uint32` | `writable`, `persistent` | - | `1` |
| `ThroughputThreshold` | `uint32` | `writable`, `persistent` | - | `300000` |
| `WeightFunctionMultiplier` | `string` | `writable`, `persistent` | - | `"1,0.9,0.8,0.7,0.6,0.5"` |
| `WeightFunctionPenalty` | `string` | `writable`, `persistent` | - | `"0,0.5,1,2,3,6"` |
| `WeightFunctionSource` | `string` | `writable`, `persistent` | - | `"0,5,10,20,50,100"` |

#### `SSW.FeatureConfig.QoeScoreManager.AvailScoreConfig` (Instances seen: `1`, Example: `SSW.FeatureConfig.QoeScoreManager.AvailScoreConfig`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ActiveWeight` | `uint32` | `writable`, `persistent` | - | `1` |
| `AvailToScoreSource` | `string` | `writable`, `persistent` | - | `"0,80,90,95,100"` |
| `AvailToScoreTarget` | `string` | `writable`, `persistent` | - | `"0,1,2,4,10"` |
| `ConnectedWeight` | `uint32` | `writable`, `persistent` | - | `1` |
| `EnableWeight` | `uint32` | `writable`, `persistent` | - | `2` |

#### `SSW.FeatureConfig.QoeScoreManager.BadScoreEventingConfig` (Instances seen: `1`, Example: `SSW.FeatureConfig.QoeScoreManager.BadScoreEventingConfig`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AllowedEventingOverlap` | `uint32` | `writable`, `persistent` | - | `0` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `MaxNumberOfEventsPerHour` | `uint32` | `writable`, `persistent` | - | `8` |
| `MaxWindowDuration` | `uint32` | `writable`, `persistent` | - | `3600` |
| `MinimumEventInterval` | `uint32` | `writable`, `persistent` | - | `0` |
| `NumberOfBadScoresRequired` | `uint32` | `writable`, `persistent` | - | `3` |
| `QoEThreshold` | `uint64` | `writable`, `persistent` | - | `3000` |
| `WindowSize` | `uint32` | `writable`, `persistent` | - | `12` |

#### `SSW.FeatureConfig.QoeScoreManager.LinkScoreConfig` (Instances seen: `1`, Example: `SSW.FeatureConfig.QoeScoreManager.LinkScoreConfig`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ConfigName` | `string` | `writable`, `persistent` | - | `"LinkScoreV0.1"` |
| `Exponent` | `string` | `writable`, `persistent` | - | `"1.0"` |
| `HighThreshold` | `string` | `writable`, `persistent` | - | `"8.0"` |
| `HighWeight` | `string` | `writable`, `persistent` | - | `"1.0"` |
| `IgnoreMaculan` | `bool` | `writable`, `persistent` | - | `false` |
| `LowThreshold` | `string` | `writable`, `persistent` | - | `"2.0"` |
| `LowWeight` | `string` | `writable`, `persistent` | - | `"10.0"` |
| `MinimumTrafficSpeed` | `uint32` | `writable`, `persistent` | - | `80` |

#### `SSW.FeatureConfig.SettingsRestore.Config` (Instances seen: `1`, Example: `SSW.FeatureConfig.SettingsRestore.Config`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `GroupsToSave` | `string` | `writable`, `persistent` | - | `"lan"` |
| `ParamsToSave` | `string` | `writable`, `persistent` | - | `"SSID,KeyPassPhrase,SecurityModeEnabled,OperatingStandard"` |
| `RadiosToSave` | `string` | `writable`, `persistent` | - | `"rad2g0,rad5g0,rad6g0"` |
| `SSIDsToSave` | `string` | `writable`, `persistent` | - | `"priv2g,priv5g,priv6g"` |

#### `SSW.FeatureConfig.SettingsRestore.SettingsSet` (Instances seen: `1`, Example: `SSW.FeatureConfig.SettingsRestore.SettingsSet`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Alias` | `string` | `writable`, `persistent` | - | `""` |
| `SavedParams` | `string` | `writable`, `persistent` | - | `""` |

#### `SSW.FeatureConfig.SettingsRestore.SettingsSet.Radio` (Instances seen: `1`, Example: `SSW.FeatureConfig.SettingsRestore.SettingsSet.Radio`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Alias` | `string` | `writable`, `persistent` | - | `""` |
| `OperatingStandard` | `string` | `writable`, `persistent` | - | `""` |

#### `SSW.FeatureConfig.SettingsRestore.SettingsSet.SSID` (Instances seen: `1`, Example: `SSW.FeatureConfig.SettingsRestore.SettingsSet.SSID`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Alias` | `string` | `writable`, `persistent` | - | `""` |
| `KeyPassPhrase` | `string` | `writable`, `persistent` | - | `""` |
| `SSID` | `string` | `writable`, `persistent` | - | `""` |
| `SecurityModeEnabled` | `string` | `writable`, `persistent` | - | `""` |

#### `SSW.FeatureConfig.SlaveScan` (Instances seen: `1`, Example: `SSW.FeatureConfig.SlaveScan`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `ScanInterval` | `uint32` | `writable`, `persistent` | - | `30` |

#### `SSW.FeatureConfig.StaMonConfig` (Instances seen: `1`, Example: `SSW.FeatureConfig.StaMonConfig`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `FastReconnectInterval` | `uint32` | `writable`, `persistent` | - | `20000` |
| `UserFastReconnectInterval` | `uint32` | `writable`, `persistent` | - | `1500` |

#### `SSW.FeatureConfig.WDSMgmt` (Instances seen: `1`, Example: `SSW.FeatureConfig.WDSMgmt`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |

#### `SSW.Monitor.IssueMonitor.DoubleAssociation` (Instances seen: `1`, Example: `SSW.Monitor.IssueMonitor.DoubleAssociation`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AssocKickCount` | `uint32` | `read_only` | - | `0` |
| `AssocNoKickCount` | `uint32` | `read_only` | - | `346` |
| `Count` | `uint32` | `read_only` | - | `6507` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `InactiveThreshold` | `uint32` | `writable`, `persistent` | - | `10` |
| `KickDevCount` | `uint32` | `read_only` | - | `0` |
| `KickEthSlave` | `bool` | `writable`, `persistent` | - | `false` |
| `KickOnAssoc` | `bool` | `writable`, `persistent` | - | `false` |
| `NoActCount` | `uint32` | `read_only` | - | `737` |

#### `SSW.Monitor.TopologyMonitor` (Instances seen: `1`, Example: `SSW.Monitor.TopologyMonitor`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CleanOnDisassociate` | `bool` | `writable`, `persistent` | - | `false` |
| `DeviceCheckInterval` | `uint32` | `writable`, `persistent` | - | `15` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `ExternalTriggers` | `uint32` | `read_only` | - | `0` |
| `Interval` | `uint32` | `writable`, `persistent` | - | `600` |
| `MinimalInterval` | `uint32` | `writable`, `persistent` | - | `45` |
| `Status` | `bool` | `read_only` | - | `true` |

#### `SSW.Monitor.TrafficMonitor` (Instances seen: `1`, Example: `SSW.Monitor.TrafficMonitor`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |

#### `SSW.Steering` (Instances seen: `1`, Example: `SSW.Steering`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `GlobalEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `Status` | `string` | `read_only` | - | `"Up"` |

#### `SSW.Steering.ExceptionList` (Instances seen: `1`, Example: `SSW.Steering.ExceptionList`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AutoCleanEmptyTargetOnMacDelete` | `bool` | `writable`, `persistent` | - | `true` |
| `DeployExceptions` | `bool` | `writable`, `persistent` | - | `true` |
| `MACTargetSourceString` | `string` | `writable`, `persistent` | - | `""` |
| `MaxNumberOfExceptions` | `uint32` | `writable`, `persistent` | - | `128` |
| `SlaveAutoExceptAction` | `string` | `writable`, `persistent` | - | `"NoSteer"` |
| `SlaveAutoExceptEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `SlaveAutoExceptType` | `string` | `writable`, `persistent` | - | `"Legacy"` |
| `VideoAutoExceptAction` | `string` | `writable`, `persistent` | - | `"NoSteer"` |
| `VideoAutoExceptEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `VideoAutoExceptType` | `string` | `writable`, `persistent` | - | `"Legacy"` |

#### `SSW.Steering.ExceptionList.Station` (Instances seen: `1`, Example: `SSW.Steering.ExceptionList.Station`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ForceMode` | `string` | `writable`, `persistent` | - | `"Always"` |
| `MAC` | `string` | `writable`, `persistent` | - | `"00:00:00:00:00:00"` |
| `Mask` | `uint8` | `writable`, `persistent` | range/len: `0..6` | `6` |
| `Source` | `string` | `writable`, `persistent` | - | `"Unknown"` |
| `Target` | `string` | `writable`, `persistent` | - | `"NoSteer"` |
| `Type` | `string` | `writable`, `persistent` | - | `"Auto"` |

#### `SSW.Steering.ExceptionList.Station.<StationKey>` (Instances seen: `4`, Example: `SSW.Steering.ExceptionList.Station.02:00:00:00:02:00_6`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ForceMode` | `string` | `writable`, `persistent` | - | `"Always"` |
| `MAC` | `string` | `writable`, `persistent` | - | `"02:00:00:00:02:00"` |
| `Mask` | `uint8` | `writable`, `persistent` | range/len: `0..6` | `6` |
| `Source` | `string` | `writable`, `persistent` | - | `"Auto"` |
| `Target` | `string` | `writable`, `persistent` | - | `"NoSteer"` |
| `Type` | `string` | `writable`, `persistent` | - | `"Auto"` |

#### `SSW.Steering.ExternalDevice` (Instances seen: `1`, Example: `SSW.Steering.ExternalDevice`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `MACAddress` | `string` | `read_only` | - | `""` |

#### `SSW.Steering.ExternalDevice.Station` (Instances seen: `1`, Example: `SSW.Steering.ExternalDevice.Station`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `MACAddress` | `string` | `read_only` | - | `""` |

#### `SSW.Steering.FeatureConfig` (Instances seen: `1`, Example: `SSW.Steering.FeatureConfig`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `NaStaMonEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `NaStaMonMatchChannel` | `bool` | `writable`, `persistent` | - | `true` |
| `NaStaMonStatus` | `string` | `read_only` | - | `"Up"` |

#### `SSW.Steering.FeatureConfig.ApRoleSync` (Instances seen: `1`, Example: `SSW.Steering.FeatureConfig.ApRoleSync`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Depth` | `int32` | `writable`, `persistent` | - | `-1` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `Status` | `bool` | `read_only` | - | `false` |
| `WirelessDepth` | `int32` | `writable`, `persistent` | - | `1` |

#### `SSW.Steering.FeatureConfig.ProbeFiltering` (Instances seen: `1`, Example: `SSW.Steering.FeatureConfig.ProbeFiltering`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AllowHandover` | `bool` | `writable`, `persistent` | - | `true` |
| `BlockAfterSteer` | `bool` | `writable`, `persistent` | - | `false` |
| `BlockTime` | `uint32` | `writable`, `persistent` | - | `120` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `FilterOnBothBands` | `bool` | `writable`, `persistent` | - | `false` |
| `Status` | `string` | `read_only` | - | `"Down"` |

#### `SSW.Steering.FeatureConfig.StatMonConfig` (Instances seen: `1`, Example: `SSW.Steering.FeatureConfig.StatMonConfig`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `Interval` | `uint32` | `writable`, `persistent` | - | `0` |
| `Type` | `string` | `read_only`, `persistent` | - | `"unknown"` |

#### `SSW.Steering.FeatureConfig.StatMonConfig.<StatMonConfigKey>` (Instances seen: `5`, Example: `SSW.Steering.FeatureConfig.StatMonConfig.wlansta-live`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `Interval` | `uint32` | `writable`, `persistent` | - | `0` |
| `Type` | `string` | `read_only`, `persistent` | - | `"wlansta"` |

#### `SSW.Steering.FeatureConfig.UplinkQualityAssessment` (Instances seen: `1`, Example: `SSW.Steering.FeatureConfig.UplinkQualityAssessment`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `GoodBandwidthThreshold` | `uint32` | `writable`, `persistent` | range/len: `0..10000` | `250` |
| `GoodRssiThreshold` | `int32` | `writable`, `persistent` | range/len: `-100..0` | `-75` |
| `MediumBandwidthThreshold` | `uint32` | `writable`, `persistent` | range/len: `0..10000` | `125` |
| `MediumRssiThreshold` | `int32` | `writable`, `persistent` | range/len: `-100..0` | `-82` |

#### `SSW.Steering.MasterConfig` (Instances seen: `1`, Example: `SSW.Steering.MasterConfig`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ChannelMgtSyncEnable` | `bool` | `writable`, `persistent` | - | `false` |
| `EndpointSyncEnable` | `bool` | `writable`, `persistent` | - | `false` |
| `EnsureWiFi7Security` | `bool` | `writable`, `persistent` | - | `false` |
| `HeartbeatTime` | `uint32` | `writable`, `persistent` | - | `60` |
| `PrplMeshDiscoveryEnable` | `bool` | `writable`, `persistent` | - | `false` |
| `RemoteRootEnabled` | `bool` | `writable`, `persistent` | - | `false` |
| `SupportedVersions` | `string` | `read_only` | - | `"1,2,3,4,5,6,7,"` |
| `SyncEnableField` | `bool` | `writable`, `persistent` | - | `true` |
| `SyncMode` | `string` | `writable`, `persistent` | - | `"MIRRORED"` |
| `TargetBroker` | `string` | `writable`, `persistent` | - | `"local"` |
| `UpdateVAPPersistentEnableOnEnableSync` | `bool` | `writable`, `persistent` | - | `true` |
| `WPA3CMToTmIfNotSupported` | `bool` | `writable`, `persistent` | - | `true` |

#### `SSW.Steering.MasterConfig.OperatingStandards` (Instances seen: `1`, Example: `SSW.Steering.MasterConfig.OperatingStandards`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AvailableStandards` | `string` | `writable`, `persistent` | - | `"a,b,g,n,ac,ax,be"` |
| `Enabled24GHz` | `string` | `writable`, `persistent` | - | `"b,g,n,ax,be"` |
| `Enabled5GHz` | `string` | `writable`, `persistent` | - | `"a,n,ac,ax,be"` |
| `Enabled6GHz` | `string` | `writable`, `persistent` | - | `"ax,be"` |
| `PossibleStandards` | `string` | `read_only`, `persistent` | - | `"a,b,g,n,ac,ax,be"` |
| `SupportedStandards` | `string` | `read_only`, `persistent` | - | `"a,b,g,n,ac,ax"` |
| `SyncMode` | `string` | `writable`, `persistent` | - | `"Off"` |
| `UpgradeStandardsOnOldPossibleStandards` | `bool` | `writable`, `persistent` | - | `false` |

#### `SSW.Steering.QoSUpgrade` (Instances seen: `1`, Example: `SSW.Steering.QoSUpgrade`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Target` | `string` | `writable`, `persistent` | - | `"ftos"` |

#### `SSW.Steering.QoSUpgrade.Rules` (Instances seen: `1`, Example: `SSW.Steering.QoSUpgrade.Rules`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Query` | `string` | `writable`, `persistent` | - | `""` |
| `TID` | `uint8` | `writable`, `persistent` | range/len: `0..7` | `0` |

#### `SSW.Steering.QoSUpgrade.Rules.Station` (Instances seen: `1`, Example: `SSW.Steering.QoSUpgrade.Rules.Station`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `IPv4Address` | `string` | read-write | - | `""` |
| `IPv6Address` | `string` | read-write | - | `""` |
| `MACAddress` | `string` | read-write | - | `""` |

#### `SSW.Steering.SteerLog` (Instances seen: `1`, Example: `SSW.Steering.SteerLog`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `SteerLogSize` | `uint32` | `writable`, `persistent` | - | `10` |

#### `SSW.Steering.SteerLog.Attempt` (Instances seen: `1`, Example: `SSW.Steering.SteerLog.Attempt`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DiffTimeAssocDora` | `uint32` | `read_only` | - | `0` |
| `DoraCycleDuration` | `uint32` | `read_only` | - | `0` |
| `DoraCycleType` | `string` | `read_only` | - | `""` |
| `MAC` | `string` | `read_only` | - | `""` |
| `Reason` | `string` | `read_only` | - | `""` |
| `ReconnectBSSID` | `string` | `read_only` | - | `""` |
| `ReconnectChannel` | `uint32` | `read_only` | - | `0` |
| `ReconnectDevice` | `string` | `read_only` | - | `""` |
| `ReconnectIsMLO` | `uint64` | `read_only` | - | `0` |
| `ReconnectTime` | `int32` | `read_only` | - | `0` |
| `SourceAvgRate` | `uint64` | `read_only` | - | `0` |
| `SourceBSSID` | `string` | `read_only` | - | `""` |
| `SourceChannel` | `uint64` | `read_only` | - | `0` |
| `SourceDevice` | `string` | `read_only` | - | `""` |
| `SourceIsMLO` | `uint64` | `read_only` | - | `0` |
| `SourceSNR` | `uint64` | `read_only` | - | `0` |
| `SourceScore` | `uint64` | `read_only` | - | `0` |
| `Status` | `string` | `read_only` | - | `""` |
| `SteerEnd` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `SteerStart` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `SteeringTime` | `int32` | `read_only` | - | `0` |
| `TargetBSSID` | `string` | `read_only` | - | `""` |
| `TargetChannel` | `uint32` | `read_only` | - | `0` |
| `TargetDevice` | `string` | `read_only` | - | `""` |
| `TargetIsMLO` | `uint64` | `read_only` | - | `0` |
| `TargetSNR` | `uint64` | `read_only` | - | `0` |
| `TargetScore` | `uint64` | `read_only` | - | `0` |

#### `SSW.Steering.SteerLog.Attempt.<AttemptKey>` (Instances seen: `10`, Example: `SSW.Steering.SteerLog.Attempt.656`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DiffTimeAssocDora` | `uint32` | `read_only` | - | `0` |
| `DoraCycleDuration` | `uint32` | `read_only` | - | `0` |
| `DoraCycleType` | `string` | `read_only` | - | `"NOT_DETECTED"` |
| `MAC` | `string` | `read_only` | - | `"02:00:00:00:04:03"` |
| `Reason` | `string` | `read_only` | - | `"KickBadStation"` |
| `ReconnectBSSID` | `string` | `read_only` | - | `"02:00:00:00:04:0d"` |
| `ReconnectChannel` | `uint32` | `read_only` | - | `11` |
| `ReconnectDevice` | `string` | `read_only` | - | `"02:00:00:00:01:00"` |
| `ReconnectIsMLO` | `uint64` | `read_only` | - | `0` |
| `ReconnectTime` | `int32` | `read_only` | - | `256` |
| `SourceAvgRate` | `uint64` | `read_only` | - | `849908` |
| `SourceBSSID` | `string` | `read_only` | - | `"02:00:00:00:04:10"` |
| `SourceChannel` | `uint64` | `read_only` | - | `100` |
| `SourceDevice` | `string` | `read_only` | - | `"02:00:00:00:01:00"` |
| `SourceIsMLO` | `uint64` | `read_only` | - | `0` |
| `SourceSNR` | `uint64` | `read_only` | - | `11` |
| `SourceScore` | `uint64` | `read_only` | - | `198593` |
| `Status` | `string` | `read_only` | - | `"Abort"` |
| `SteerEnd` | `date_time` | `read_only` | - | `"2026-10-26T20:28:55Z"` |
| `SteerStart` | `date_time` | `read_only` | - | `"2026-10-26T20:28:53Z"` |
| `SteeringTime` | `int32` | `read_only` | - | `750` |
| `TargetBSSID` | `string` | `read_only` | - | `"02:00:00:00:04:0d"` |
| `TargetChannel` | `uint32` | `read_only` | - | `11` |
| `TargetDevice` | `string` | `read_only` | - | `"02:00:00:00:01:00"` |
| `TargetIsMLO` | `uint64` | `read_only` | - | `0` |
| `TargetSNR` | `uint64` | `read_only` | - | `48` |
| `TargetScore` | `uint64` | `read_only` | - | `261212` |

### 2.15 `SAHPairing` Data Model Objects

#### `SAHPairing` (Instances seen: `1`, Example: `SAHPairing`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BlacklistExpression` | `string` | `read_only`, `persistent` | - | `""` |
| `DevicesNumberOfEntries` | `uint32` | `read_only` | - | `2` |
| `FirmwareImageStatus` | `string` | read-write | - | `""` |
| `MaxPairedDevices` | `uint32` | `writable`, `persistent` | - | `10` |
| `Mode` | `string` | `read_only` | - | `"master"` |
| `Status` | `string` | `read_only` | - | `"MasterIdle"` |
| `Uplink` | `string` | read-write | - | `"None"` |
| `WhitelistExpression` | `string` | `read_only`, `persistent` | - | `""` |

#### `SAHPairing.ACL` (Instances seen: `1`, Example: `SAHPairing.ACL`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AccessGroup` | `string` | read-write | - | `"PairedDevices"` |
| `AccessType` | `string` | read-write | - | `"Subscribe"` |
| `SpecificDevice` | `string` | read-write | - | `""` |
| `Topic` | `string` | read-write | - | `""` |

#### `SAHPairing.ACL.<ACLKey>` (Instances seen: `16`, Example: `SAHPairing.ACL.PairingTopic`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AccessGroup` | `string` | read-write | - | `"PairedDevices"` |
| `AccessType` | `string` | read-write | - | `"Publish"` |
| `SpecificDevice` | `string` | read-write | - | `""` |
| `Topic` | `string` | read-write | - | `"sahpairing/from/$REMOTE/pair"` |

#### `SAHPairing.AutoPairingBlackList` (Instances seen: `1`, Example: `SAHPairing.AutoPairingBlackList`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Type` | `string` | `writable`, `persistent` | - | `""` |
| `Value` | `string` | `writable`, `persistent` | - | `""` |

#### `SAHPairing.Debug` (Instances seen: `1`, Example: `SAHPairing.Debug`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `LastError` | `string` | `read_only` | - | `""` |
| `LastEvent` | `string` | `read_only` | - | `"Autopairing request received(02:00:00:00:02:00)"` |

### 2.16 `WLanManager` Data Model Objects

#### `WLanManager.AccessPoint` (Instances seen: `1`, Example: `WLanManager.AccessPoint`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Bridge` | `string` | `read_only` | - | `""` |
| `Enabled` | `bool` | `read_only` | - | `false` |
| `IsBridged` | `bool` | `read_only`, `persistent` | - | `true` |
| `LastEnableTime` | `date_time` | `read_only`, `persistent` | - | `"0001-01-01T00:00:00Z"` |
| `Name` | `string` | `read_only` | - | `""` |
| `NetDevName` | `string` | `read_only` | - | `""` |
| `Path` | `string` | `read_only` | - | `""` |
| `PersistentEnabled` | `bool` | `read_only`, `persistent` | - | `false` |
| `Radio` | `string` | `read_only` | - | `""` |
| `Status` | `bool` | `read_only` | - | `false` |
| `TargetEnabled` | `bool` | `read_only` | - | `false` |
| `TargetEnabledInfo` | `string` | `read_only` | - | `""` |

#### `WLanManager.AccessPoint.<AccessPointKey>` (Instances seen: `8`, Example: `WLanManager.AccessPoint.vap2g0priv`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Bridge` | `string` | `read_only` | - | `"bridge"` |
| `Enabled` | `bool` | `read_only` | - | `true` |
| `IsBridged` | `bool` | `read_only`, `persistent` | - | `true` |
| `LastEnableTime` | `date_time` | `read_only`, `persistent` | - | `"2026-07-24T13:49:44Z"` |
| `Name` | `string` | `read_only` | - | `"vap2g0priv"` |
| `NetDevName` | `string` | `read_only` | - | `""` |
| `Path` | `string` | `read_only` | - | `"NeMo.Intf.vap2g0priv"` |
| `PersistentEnabled` | `bool` | `read_only`, `persistent` | - | `true` |
| `Radio` | `string` | `read_only` | - | `"rad2g0"` |
| `Status` | `bool` | `read_only` | - | `true` |
| `TargetEnabled` | `bool` | `read_only` | - | `true` |
| `TargetEnabledInfo` | `string` | `read_only` | - | `"useVapProxyPersistence is configured to be on while VAP is persistently disa...` |

#### `WLanManager.AccessPoint.<AccessPointKey>.WPS` (Instances seen: `8`, Example: `WLanManager.AccessPoint.vap2g0priv.WPS`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enabled` | `bool` | `read_only` | - | `true` |
| `PairingInProgress` | `bool` | `read_only` | - | `false` |

#### `WLanManager.AccessPoint.WPS` (Instances seen: `1`, Example: `WLanManager.AccessPoint.WPS`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enabled` | `bool` | `read_only` | - | `false` |
| `PairingInProgress` | `bool` | `read_only` | - | `false` |

#### `WLanManager.Band` (Instances seen: `1`, Example: `WLanManager.Band`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enabled` | `bool` | `read_only` | - | `false` |
| `OperatingFrequencyBand` | `string` | `read_only` | - | `""` |
| `PersistentEnabled` | `bool` | `read_only`, `persistent` | - | `false` |
| `WaitUntilReady` | `string` | `writable`, `persistent` | - | `"None"` |
| `WaitUntilReadyDelay` | `uint32` | `writable`, `persistent` | - | `0` |

#### `WLanManager.Band.<BandKey>` (Instances seen: `3`, Example: `WLanManager.Band.2_4GHz`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enabled` | `bool` | `read_only` | - | `true` |
| `OperatingFrequencyBand` | `string` | `read_only` | - | `"2.4GHz"` |
| `PersistentEnabled` | `bool` | `read_only`, `persistent` | - | `true` |
| `WaitUntilReady` | `string` | `writable`, `persistent` | - | `"None"` |
| `WaitUntilReadyDelay` | `uint32` | `writable`, `persistent` | - | `0` |

#### `WLanManager.Bonding` (Instances seen: `1`, Example: `WLanManager.Bonding`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CurrentBackhaulNetDevName` | `string` | `read_only` | - | `""` |

#### `WLanManager.Bonding.Rules` (Instances seen: `1`, Example: `WLanManager.Bonding.Rules`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CurrentBackhaulNetDevName` | `string` | `read_only` | - | `""` |
| `MACAddress` | `string` | `read_only` | - | `""` |

#### `WLanManager.Bridge` (Instances seen: `1`, Example: `WLanManager.Bridge`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enabled` | `bool` | `read_only` | - | `false` |
| `Name` | `string` | `read_only` | - | `""` |
| `PersistentEnabled` | `bool` | `read_only`, `persistent` | - | `false` |
| `Status` | `bool` | `read_only` | - | `false` |
| `UseVapProxyPersistence` | `bool` | `writable`, `persistent` | - | `false` |

#### `WLanManager.Bridge.<BridgeKey>` (Instances seen: `2`, Example: `WLanManager.Bridge.brguest`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enabled` | `bool` | `read_only` | - | `true` |
| `Name` | `string` | `read_only` | - | `"brguest"` |
| `PersistentEnabled` | `bool` | `read_only`, `persistent` | - | `true` |
| `Status` | `bool` | `read_only` | - | `false` |
| `UseVapProxyPersistence` | `bool` | `writable`, `persistent` | - | `true` |

#### `WLanManager.Bridge.<BridgeKey>.WPS` (Instances seen: `2`, Example: `WLanManager.Bridge.brguest.WPS`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AddMfEntryOnSuccess` | `bool` | `writable`, `persistent` | - | `false` |
| `CurrentState` | `bool` | `read_only` | - | `false` |
| `EnableOnWps` | `string` | `writable`, `persistent` | - | `"Radio"` |
| `Enabled` | `bool` | `read_only` | - | `false` |
| `PairingInProgress` | `bool` | `read_only` | - | `false` |
| `RestartOnRequest` | `bool` | `writable`, `persistent` | - | `false` |
| `WifiOnAfterApWps` | `string` | `writable`, `persistent` | - | `"OnSuccess"` |

#### `WLanManager.Bridge.WPS` (Instances seen: `1`, Example: `WLanManager.Bridge.WPS`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AddMfEntryOnSuccess` | `bool` | `writable`, `persistent` | - | `false` |
| `CurrentState` | `bool` | `read_only` | - | `false` |
| `EnableOnWps` | `string` | `writable`, `persistent` | - | `"Radio"` |
| `Enabled` | `bool` | `read_only` | - | `false` |
| `PairingInProgress` | `bool` | `read_only` | - | `false` |
| `RestartOnRequest` | `bool` | `writable`, `persistent` | - | `false` |
| `WifiOnAfterApWps` | `string` | `writable`, `persistent` | - | `"OnSuccess"` |

#### `WLanManager.Device` (Instances seen: `1`, Example: `WLanManager.Device`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enabled` | `bool` | `read_only` | - | `true` |
| `PersistentEnabled` | `bool` | `read_only`, `persistent` | - | `true` |
| `Status` | `bool` | `read_only` | - | `true` |
| `TargetStatus` | `bool` | `read_only` | - | `true` |

#### `WLanManager.Endpoint` (Instances seen: `1`, Example: `WLanManager.Endpoint`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Bridge` | `string` | `read_only` | - | `""` |
| `Enabled` | `bool` | `read_only` | - | `false` |
| `Name` | `string` | `read_only` | - | `""` |
| `NetDevName` | `string` | `read_only` | - | `""` |
| `Path` | `string` | `read_only` | - | `""` |
| `PersistentEnabled` | `bool` | `read_only`, `persistent` | - | `false` |
| `Radio` | `string` | `read_only` | - | `""` |
| `Status` | `bool` | `read_only` | - | `false` |
| `TargetEnabled` | `bool` | `read_only` | - | `false` |
| `TargetEnabledInfo` | `string` | `read_only` | - | `""` |

#### `WLanManager.Radio` (Instances seen: `1`, Example: `WLanManager.Radio`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enabled` | `bool` | `read_only` | - | `false` |
| `Name` | `string` | `read_only` | - | `""` |
| `NetDevName` | `string` | `read_only` | - | `""` |
| `OperatingFrequencyBand` | `string` | `read_only` | - | `""` |
| `Path` | `string` | `read_only` | - | `""` |
| `PersistentEnabled` | `bool` | `read_only`, `persistent` | - | `false` |
| `Status` | `bool` | `read_only` | - | `false` |
| `TargetEnabled` | `bool` | `read_only` | - | `false` |
| `TargetEnabledInfo` | `string` | `read_only` | - | `""` |
| `UseProxyPersistence` | `bool` | `writable`, `persistent` | - | `false` |
| `WpsScanRequested` | `bool` | read-write | - | `false` |

#### `WLanManager.Radio.<RadioKey>` (Instances seen: `2`, Example: `WLanManager.Radio.rad2g0`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enabled` | `bool` | `read_only` | - | `true` |
| `Name` | `string` | `read_only` | - | `"rad2g0"` |
| `NetDevName` | `string` | `read_only` | - | `""` |
| `OperatingFrequencyBand` | `string` | `read_only` | - | `"2.4GHz"` |
| `Path` | `string` | `read_only` | - | `"NeMo.Intf.rad2g0"` |
| `PersistentEnabled` | `bool` | `read_only`, `persistent` | - | `true` |
| `Status` | `bool` | `read_only` | - | `true` |
| `TargetEnabled` | `bool` | `read_only` | - | `true` |
| `TargetEnabledInfo` | `string` | `read_only` | - | `""` |
| `UseProxyPersistence` | `bool` | `writable`, `persistent` | - | `true` |
| `WpsScanRequested` | `bool` | read-write | - | `false` |

### 2.17 `UserManagement` Data Model Objects

#### `UserManagement` (Instances seen: `1`, Example: `UserManagement`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `GroupNumberOfEntries` | `uint32` | `read_only` | - | `3` |
| `PasswordValidationNumberOfEntries` | `uint32` | `read_only` | - | `1` |
| `UserNumberOfEntries` | `uint32` | `read_only` | - | `2` |
| `groupRestoreFilter` | `string` | `read_only` | - | `"cwmpd,technician"` |

#### `UserManagement.Group` (Instances seen: `1`, Example: `UserManagement.Group`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `GID` | `uint32` | `read_only`, `persistent` | - | `0` |
| `GroupName` | `string` | `read_only`, `persistent` | range/len: `0..64` | `""` |
| `LinuxGroup` | `bool` | `read_only`, `persistent` | - | `false` |
| `System` | `bool` | `read_only`, `persistent` | - | `false` |

#### `UserManagement.Group.<GroupKey>` (Instances seen: `2`, Example: `UserManagement.Group.httpd`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `GID` | `uint32` | `read_only`, `persistent` | - | `121` |
| `GroupName` | `string` | `read_only`, `persistent` | range/len: `0..64` | `"httpd"` |
| `LinuxGroup` | `bool` | `read_only`, `persistent` | - | `false` |
| `System` | `bool` | `read_only`, `persistent` | - | `true` |

#### `UserManagement.LoginAttempt` (Instances seen: `1`, Example: `UserManagement.LoginAttempt`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CustomData` | `string` | `read_only`, `persistent` | - | `""` |
| `LoginSource` | `string` | `read_only`, `persistent` | - | `"unknown"` |
| `LoginTime` | `date_time` | `read_only`, `persistent` | - | `"0001-01-01T00:00:00Z"` |
| `Success` | `bool` | `read_only`, `persistent` | - | `false` |
| `Username` | `string` | `read_only`, `persistent` | - | `""` |

#### `UserManagement.LoginAttempt.<LoginAttemptKey>` (Instances seen: `25`, Example: `UserManagement.LoginAttempt.1`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CustomData` | `string` | `read_only`, `persistent` | - | `"ip=192.168.2.1;appname=webui;useragent=Mozilla/5.0 (Linux, Android 10, K) Ap...` |
| `LoginSource` | `string` | `read_only`, `persistent` | - | `"httpd-lan"` |
| `LoginTime` | `date_time` | `read_only`, `persistent` | - | `"2026-08-22T09:19:18Z"` |
| `Success` | `bool` | `read_only`, `persistent` | - | `true` |
| `Username` | `string` | `read_only`, `persistent` | - | `"admin"` |

#### `UserManagement.LoginCounters` (Instances seen: `1`, Example: `UserManagement.LoginCounters`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AdminWebuiSuccessCounter` | `uint32` | `read_only`, `persistent` | - | `25` |
| `LoginFailureCounter` | `uint32` | `read_only`, `persistent` | - | `0` |
| `LoginSuccessCounter` | `uint32` | `read_only`, `persistent` | - | `25` |

#### `UserManagement.PasswordValidation` (Instances seen: `1`, Example: `UserManagement.PasswordValidation`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Alias` | `string` | `writable`, `persistent` | range/len: `0..64` | `""` |
| `BlackListChars` | `string` | `writable`, `persistent` | - | `""` |
| `BlackListedPasswordNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `MaxLength` | `uint8` | `writable`, `persistent` | range/len: `0..128` | `0` |
| `MinDigit` | `uint8` | `writable`, `persistent` | range/len: `0..128` | `0` |
| `MinLength` | `uint8` | `writable`, `persistent` | range/len: `0..128` | `0` |
| `MinLower` | `uint8` | `writable`, `persistent` | range/len: `0..128` | `0` |
| `MinSpecial` | `uint8` | `writable`, `persistent` | range/len: `0..128` | `0` |
| `MinUpper` | `uint8` | `writable`, `persistent` | range/len: `0..128` | `0` |
| `WhiteListChars` | `string` | `writable`, `persistent` | - | `""` |

#### `UserManagement.PasswordValidation.<PasswordValidationKey>` (Instances seen: `1`, Example: `UserManagement.PasswordValidation.default`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Alias` | `string` | `writable`, `persistent` | range/len: `0..64` | `"default"` |
| `BlackListChars` | `string` | `writable`, `persistent` | - | `""` |
| `BlackListedPasswordNumberOfEntries` | `uint32` | `read_only` | - | `1` |
| `MaxLength` | `uint8` | `writable`, `persistent` | range/len: `0..128` | `128` |
| `MinDigit` | `uint8` | `writable`, `persistent` | range/len: `0..128` | `1` |
| `MinLength` | `uint8` | `writable`, `persistent` | range/len: `0..128` | `10` |
| `MinLower` | `uint8` | `writable`, `persistent` | range/len: `0..128` | `1` |
| `MinSpecial` | `uint8` | `writable`, `persistent` | range/len: `0..128` | `1` |
| `MinUpper` | `uint8` | `writable`, `persistent` | range/len: `0..128` | `1` |
| `WhiteListChars` | `string` | `writable`, `persistent` | - | `""` |

#### `UserManagement.PasswordValidation.<PasswordValidationKey>.BlackListedPassword` (Instances seen: `1`, Example: `UserManagement.PasswordValidation.default.BlackListedPassword`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Alias` | `string` | `writable`, `persistent` | range/len: `0..64` | `""` |
| `Passwords` | `string` | `writable`, `persistent` | - | `""` |

#### `UserManagement.PasswordValidation.<PasswordValidationKey>.BlackListedPassword.<BlackListedPasswordKey>` (Instances seen: `1`, Example: `UserManagement.PasswordValidation.default.BlackListedPassword.default`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Alias` | `string` | `writable`, `persistent` | range/len: `0..64` | `"default"` |
| `Passwords` | `string` | `writable`, `persistent` | - | `"<redacted>"` |

#### `UserManagement.PasswordValidation.BlackListedPassword` (Instances seen: `1`, Example: `UserManagement.PasswordValidation.BlackListedPassword`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Alias` | `string` | `writable`, `persistent` | range/len: `0..64` | `""` |
| `Passwords` | `string` | `writable`, `persistent` | - | `""` |

#### `UserManagement.User` (Instances seen: `1`, Example: `UserManagement.User`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AllowFTPAccess` | `bool` | read-write | - | `false` |
| `AllowHTTPAccess` | `bool` | read-write | - | `false` |
| `CurrentLoginIP` | `string` | `read_only`, `persistent` | - | `""` |
| `CurrentLoginSource` | `string` | `read_only`, `persistent` | - | `"unknown"` |
| `CurrentLoginTime` | `date_time` | `read_only`, `persistent` | - | `"0001-01-01T00:00:00Z"` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `FactoryPassword` | `string` | `read_only`, `persistent` | - | `""` |
| `FriendlyName` | `string` | `writable`, `persistent` | - | `""` |
| `LinuxUser` | `bool` | `read_only`, `persistent` | - | `false` |
| `Password` | `string` | `writable`, `persistent` | - | `""` |
| `PasswordState` | `uint8` | `read_only` | - | `0` |
| `PasswordType` | `string` | `read_only`, `persistent` | - | `"SSHA256"` |
| `PreviousLoginIP` | `string` | `read_only`, `persistent` | - | `""` |
| `PreviousLoginSource` | `string` | `read_only`, `persistent` | - | `"unknown"` |
| `PreviousLoginTime` | `date_time` | `read_only`, `persistent` | - | `"0001-01-01T00:00:00Z"` |
| `RemoteAccessCapable` | `bool` | read-write | - | `false` |
| `Salt` | `string` | `read_only`, `persistent` | - | `"                                                                "` |
| `UID` | `uint32` | `read_only`, `persistent` | - | `0` |
| `UserGroupParticipation` | `string` | `read_only`, `persistent` | - | `""` |
| `UserName` | `string` | `read_only`, `persistent` | range/len: `0..64` | `""` |
| `UserType` | `string` | `read_only`, `persistent` | - | `"system"` |

#### `UserManagement.User.<UserKey>` (Instances seen: `2`, Example: `UserManagement.User.admin`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AllowFTPAccess` | `bool` | read-write | - | `false` |
| `AllowHTTPAccess` | `bool` | read-write | - | `false` |
| `CurrentLoginIP` | `string` | `read_only`, `persistent` | - | `"192.168.2.1"` |
| `CurrentLoginSource` | `string` | `read_only`, `persistent` | - | `"httpd-lan"` |
| `CurrentLoginTime` | `date_time` | `read_only`, `persistent` | - | `"2026-10-28T01:10:52Z"` |
| `CustomData` | `string` | `read_only`, `persistent` | range/len: `0..16384` | `""` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `FactoryPassword` | `string` | `read_only`, `persistent` | - | `"{SSHA256}<redacted>:98...` |
| `FriendlyName` | `string` | `writable`, `persistent` | - | `""` |
| `LinuxUser` | `bool` | `read_only`, `persistent` | - | `false` |
| `Password` | `string` | `writable`, `persistent` | - | `"*"` |
| `PasswordState` | `uint8` | `read_only` | - | `2` |
| `PasswordType` | `string` | `read_only`, `persistent` | - | `"SSHA256"` |
| `PreviousLoginIP` | `string` | `read_only`, `persistent` | - | `"192.168.2.1"` |
| `PreviousLoginSource` | `string` | `read_only`, `persistent` | - | `"httpd-lan"` |
| `PreviousLoginTime` | `date_time` | `read_only`, `persistent` | - | `"2026-10-28T01:08:41Z"` |
| `RemoteAccessCapable` | `bool` | read-write | - | `false` |
| `Salt` | `string` | `read_only`, `persistent` | - | `"<redacted>"` |
| `Shell` | `string` | `read_only`, `persistent` | - | `"/bin/false"` |
| `UID` | `uint32` | `read_only`, `persistent` | - | `1` |
| `UserGroupParticipation` | `string` | `read_only`, `persistent` | - | `"httpd,admin"` |
| `UserName` | `string` | `read_only`, `persistent` | range/len: `0..64` | `"admin"` |
| `UserType` | `string` | `read_only`, `persistent` | - | `"system"` |

### 2.18 `HTTPService` Data Model Objects

#### `HTTPService` (Instances seen: `1`, Example: `HTTPService`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `EnableWebServiceStatistics` | `bool` | `writable`, `persistent` | - | `false` |
| `SessionTimeout` | `uint32` | `writable`, `persistent` | - | `1800` |

### 2.19 `UserInterface` Data Model Objects

#### `UserInterface` (Instances seen: `1`, Example: `UserInterface`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AvailableLanguages` | `string` | `read_only` | - | `"en"` |
| `BackupFileName` | `string` | `writable`, `persistent` | - | `""` |
| `CurrentLanguage` | `string` | `writable`, `persistent` | - | `"en"` |
| `CurrentState` | `string` | `writable`, `persistent` | - | `"connected"` |

### 2.20 `PasswordRecovery` Data Model Objects

#### `PasswordRecovery` (Instances seen: `1`, Example: `PasswordRecovery`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `Status` | `string` | `read_only` | - | `"Enabled"` |

### 2.21 `DynDNS` Data Model Objects

#### `DynDNS` (Instances seen: `1`, Example: `DynDNS`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `EnableOnCgnat` | `bool` | `writable`, `persistent` | - | `false` |
| `Status` | `string` | `read_only` | - | `"Disabled EnabledOnCgnat"` |

### 2.22 `IPPingDiagnostics` Data Model Objects

#### `IPPingDiagnostics` (Instances seen: `1`, Example: `IPPingDiagnostics`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AverageResponseTime` | `uint32` | `read_only` | - | `0` |
| `DSCP` | `uint32` | read-write | range/len: `0..63` | `0` |
| `DataBlockSize` | `uint32` | read-write | range/len: `1..65535` | `1` |
| `DiagnosticsState` | `string` | read-write | - | `"None"` |
| `FailureCount` | `uint32` | `read_only` | - | `0` |
| `Host` | `string` | read-write | range/len: `0..256` | `"8.8.8.8"` |
| `Interface` | `string` | read-write | range/len: `0..256` | `""` |
| `MaximumResponseTime` | `uint32` | `read_only` | - | `0` |
| `MinimumResponseTime` | `uint32` | `read_only` | - | `0` |
| `NumberOfRepetitions` | `uint32` | read-write | range/len: `1..` | `1` |
| `ProtocolVersion` | `string` | read-write | - | `"Any"` |
| `SuccessCount` | `uint32` | `read_only` | - | `0` |
| `Timeout` | `uint32` | read-write | range/len: `1..` | `1` |
| `UsesDelay` | `bool` | read-write | - | `false` |

### 2.23 `Traceroute` Data Model Objects

#### `Traceroute` (Instances seen: `1`, Example: `Traceroute`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DSCP` | `uint32` | read-write | range/len: `0..63` | `0` |
| `DataBlockSize` | `uint32` | read-write | range/len: `1..65535` | `38` |
| `DiagnosticState` | `string` | read-write | - | `"None"` |
| `Host` | `string` | read-write | range/len: `0..256` | `""` |
| `IPAddressUsed` | `string` | `read_only` | range/len: `0..45` | `""` |
| `Interface` | `string` | read-write | range/len: `0..256` | `""` |
| `MaxHopCount` | `uint32` | read-write | range/len: `1..64` | `30` |
| `NumberOfTries` | `uint32` | read-write | range/len: `1..3` | `3` |
| `ProtocolVersion` | `string` | read-write | - | `"Any"` |
| `ResponseTime` | `uint32` | `read_only` | - | `0` |
| `RouteHopsNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `Timeout` | `uint32` | read-write | range/len: `1..` | `5000` |

#### `Traceroute.RouteHops` (Instances seen: `1`, Example: `Traceroute.RouteHops`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ErrorCode` | `uint32` | read-write | - | `0` |
| `Host` | `string` | read-write | range/len: `0..256` | `""` |
| `HostAddress` | `string` | read-write | - | `""` |
| `RTTimes` | `string` | read-write | range/len: `0..16` | `""` |

### 2.24 `USBHosts` Data Model Objects

#### `USBHosts` (Instances seen: `1`, Example: `USBHosts`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `HostNumberOfEntries` | `uint32` | `read_only` | - | `1` |
| `PortNameNumberOfEntries` | `uint32` | `read_only` | - | `1` |
| `RootDevices` | `string` | `read_only` | - | `""` |

#### `USBHosts.Host` (Instances seen: `1`, Example: `USBHosts.Host`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DeviceNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `EnableUSB3` | `bool` | `writable`, `persistent` | - | `true` |
| `Name` | `string` | `read_only` | range/len: `0..64` | `""` |
| `Type` | `string` | `read_only` | - | `"OHCI"` |

#### `USBHosts.Host.<HostKey>` (Instances seen: `1`, Example: `USBHosts.Host.usbhost_1`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DeviceNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `EnableUSB3` | `bool` | `writable`, `persistent` | - | `true` |
| `Name` | `string` | `read_only` | range/len: `0..64` | `"usbhost_1"` |
| `Type` | `string` | `read_only` | - | `"OHCI"` |

#### `USBHosts.Host.<HostKey>.Device` (Instances seen: `1`, Example: `USBHosts.Host.usbhost_1.Device`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ConfigurationNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `DeviceClass` | `string` | `read_only` | range/len: `0..4` | `""` |
| `DeviceNumber` | `uint32` | `read_only` | - | `0` |
| `DeviceProtocol` | `string` | `read_only` | range/len: `0..4` | `""` |
| `DeviceSubClass` | `string` | `read_only` | range/len: `0..4` | `""` |
| `DeviceUID` | `string` | `read_only` | - | `""` |
| `DeviceVersion` | `uint16` | `read_only` | - | `0` |
| `Eject` | `bool` | read-write | - | `false` |
| `Manufacturer` | `string` | `read_only` | range/len: `0..64` | `""` |
| `MaxChildren` | `uint32` | `read_only` | - | `0` |
| `Parent` | `string` | `read_only` | - | `""` |
| `ParentUID` | `string` | `read_only` | - | `""` |
| `PhysicalPort` | `string` | `read_only` | - | `""` |
| `Port` | `uint8` | `read_only` | - | `0` |
| `ProductClass` | `string` | `read_only` | range/len: `0..64` | `""` |
| `ProductID` | `uint16` | `read_only` | - | `0` |
| `Rate` | `string` | `read_only` | - | `"Low"` |
| `SerialNumber` | `string` | `read_only` | range/len: `0..64` | `""` |
| `USBVersion` | `string` | `read_only` | range/len: `0..4` | `""` |
| `VendorID` | `uint16` | `read_only` | - | `0` |

#### `USBHosts.Host.<HostKey>.Device.Configuration` (Instances seen: `1`, Example: `USBHosts.Host.usbhost_1.Device.Configuration`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ConfigurationNumber` | `uint32` | `read_only` | - | `0` |
| `InterfaceNumberOfEntries` | `uint32` | `read_only` | - | `0` |

#### `USBHosts.Host.<HostKey>.Device.Configuration.Interface` (Instances seen: `1`, Example: `USBHosts.Host.usbhost_1.Device.Configuration.Interface`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `InterfaceClass` | `string` | `read_only` | range/len: `0..4` | `""` |
| `InterfaceNumber` | `uint8` | `read_only` | - | `0` |
| `InterfaceProtocol` | `string` | `read_only` | range/len: `0..4` | `""` |
| `InterfaceSubClass` | `string` | `read_only` | range/len: `0..4` | `""` |

#### `USBHosts.Host.Device` (Instances seen: `1`, Example: `USBHosts.Host.Device`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ConfigurationNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `DeviceClass` | `string` | `read_only` | range/len: `0..4` | `""` |
| `DeviceNumber` | `uint32` | `read_only` | - | `0` |
| `DeviceProtocol` | `string` | `read_only` | range/len: `0..4` | `""` |
| `DeviceSubClass` | `string` | `read_only` | range/len: `0..4` | `""` |
| `DeviceUID` | `string` | `read_only` | - | `""` |
| `DeviceVersion` | `uint16` | `read_only` | - | `0` |
| `Eject` | `bool` | read-write | - | `false` |
| `Manufacturer` | `string` | `read_only` | range/len: `0..64` | `""` |
| `MaxChildren` | `uint32` | `read_only` | - | `0` |
| `Parent` | `string` | `read_only` | - | `""` |
| `ParentUID` | `string` | `read_only` | - | `""` |
| `PhysicalPort` | `string` | `read_only` | - | `""` |
| `Port` | `uint8` | `read_only` | - | `0` |
| `ProductClass` | `string` | `read_only` | range/len: `0..64` | `""` |
| `ProductID` | `uint16` | `read_only` | - | `0` |
| `Rate` | `string` | `read_only` | - | `"Low"` |
| `SerialNumber` | `string` | `read_only` | range/len: `0..64` | `""` |
| `USBVersion` | `string` | `read_only` | range/len: `0..4` | `""` |
| `VendorID` | `uint16` | `read_only` | - | `0` |

#### `USBHosts.Host.Device.Configuration` (Instances seen: `1`, Example: `USBHosts.Host.Device.Configuration`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ConfigurationNumber` | `uint32` | `read_only` | - | `0` |
| `InterfaceNumberOfEntries` | `uint32` | `read_only` | - | `0` |

#### `USBHosts.Host.Device.Configuration.Interface` (Instances seen: `1`, Example: `USBHosts.Host.Device.Configuration.Interface`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `InterfaceClass` | `string` | `read_only` | range/len: `0..4` | `""` |
| `InterfaceNumber` | `uint8` | `read_only` | - | `0` |
| `InterfaceProtocol` | `string` | `read_only` | range/len: `0..4` | `""` |
| `InterfaceSubClass` | `string` | `read_only` | range/len: `0..4` | `""` |

#### `USBHosts.PortName` (Instances seen: `1`, Example: `USBHosts.PortName`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Alias` | `string` | `read_only` | - | `"cpe-USBPort1"` |
| `DevicePath` | `string` | `read_only` | - | `""` |
| `Name` | `string` | `read_only` | - | `""` |
| `Port` | `uint8` | `read_only` | - | `0` |
| `Power` | `string` | `read_only` | - | `""` |
| `Receptacle` | `string` | `read_only` | - | `"Standard-A"` |
| `Standard` | `string` | `read_only` | - | `""` |
| `Type` | `string` | `read_only` | - | `"Host"` |

#### `USBHosts.PortName.<PortNameKey>` (Instances seen: `1`, Example: `USBHosts.PortName.1`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Alias` | `string` | `read_only` | - | `"cpe-USBPort1"` |
| `DevicePath` | `string` | `read_only` | - | `"USBHosts.Host.1"` |
| `Name` | `string` | `read_only` | - | `"USBPort1"` |
| `Port` | `uint8` | `read_only` | - | `0` |
| `Power` | `string` | `read_only` | - | `""` |
| `Receptacle` | `string` | `read_only` | - | `"Standard-A"` |
| `Standard` | `string` | `read_only` | - | `""` |
| `Type` | `string` | `read_only` | - | `"Host"` |

### 2.25 `StorageService` Data Model Objects

#### `StorageService` (Instances seen: `1`, Example: `StorageService`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `GrantGroupAccess` | `string` | `read_only`, `persistent` | - | `"admin,webdav"` |
| `LogicalVolumeNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `PhysicalMediumNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `RulesNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `UserAccountNumberOfEntries` | `uint32` | `read_only` | - | `0` |

#### `StorageService.Capabilities` (Instances seen: `1`, Example: `StorageService.Capabilities`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `FTPCapable` | `bool` | `read_only` | - | `false` |
| `HTTPCapable` | `bool` | `read_only` | - | `false` |
| `HTTPWritable` | `bool` | `read_only` | - | `false` |
| `SFTPCapable` | `bool` | `read_only` | - | `false` |
| `SHTTPCapable` | `bool` | `read_only` | - | `false` |
| `SupportedFileSystemTypes` | `string` | `read_only` | - | `"FAT16,FAT32,NTFS,HFS,HFS+,HFSJ,ext2,ext3,ext4,NFS,PTP"` |
| `SupportedNetworkProtocols` | `string` | `read_only` | - | `""` |
| `VolumeEncryptionCapable` | `bool` | `read_only` | - | `false` |

#### `StorageService.LogicalVolume` (Instances seen: `1`, Example: `StorageService.LogicalVolume`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AutoMount` | `bool` | `writable`, `persistent` | - | `true` |
| `Capacity` | `uint64` | `writable`, `persistent` | - | `0` |
| `CapacityKb` | `uint64` | `writable`, `persistent` | - | `0` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `Encrypted` | `bool` | `read_only`, `persistent` | - | `false` |
| `FileSystem` | `string` | `read_only`, `persistent` | - | `"Unknown"` |
| `FileSystemCheck` | `bool` | read-write | - | `false` |
| `FileSystemCheckDateNeeded` | `bool` | `writable`, `persistent` | - | `true` |
| `FileSystemCheckNeeded` | `bool` | `writable`, `persistent` | - | `false` |
| `FileSystemStatus` | `uint32` | `read_only`, `persistent` | - | `0` |
| `Flags` | `string` | `writable`, `persistent` | - | `""` |
| `FolderNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `LastError` | `string` | `read_only` | - | `""` |
| `LastFileSystemCheck` | `date_time` | `writable`, `persistent` | - | `"0001-01-01T00:00:00Z"` |
| `MountOptions` | `string` | `read_only` | - | `""` |
| `MountPoint` | `string` | `read_only` | - | `""` |
| `Name` | `string` | `writable`, `persistent` | - | `""` |
| `PhysicalReference` | `string` | `read_only`, `persistent` | range/len: `0..256` | `""` |
| `PhysicalURI` | `string` | `read_only`, `persistent` | - | `""` |
| `PreferredMountPoint` | `string` | `writable`, `persistent` | - | `""` |
| `Status` | `string` | `read_only` | - | `"Offline"` |
| `URI` | `string` | `read_only`, `persistent` | - | `""` |
| `UsedSpace` | `uint64` | `read_only`, `persistent` | - | `0` |
| `UsedSpaceKb` | `uint64` | `read_only`, `persistent` | - | `0` |

#### `StorageService.LogicalVolume.Folder` (Instances seen: `1`, Example: `StorageService.LogicalVolume.Folder`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `Name` | `string` | `writable`, `persistent` | - | `""` |
| `UserAccountAccess` | `uint32` | `writable`, `persistent` | - | `1` |

#### `StorageService.LogicalVolume.Folder.GroupAccess` (Instances seen: `1`, Example: `StorageService.LogicalVolume.Folder.GroupAccess`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `GroupReference` | `string` | `writable`, `persistent` | - | `""` |
| `Permissions` | `uint8` | `writable`, `persistent` | - | `0` |

#### `StorageService.LogicalVolume.Folder.UserAccess` (Instances seen: `1`, Example: `StorageService.LogicalVolume.Folder.UserAccess`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Permissions` | `uint8` | `writable`, `persistent` | - | `0` |
| `UserReference` | `string` | `writable`, `persistent` | - | `""` |

#### `StorageService.LogicalVolume.Kernel` (Instances seen: `1`, Example: `StorageService.LogicalVolume.Kernel`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DevfsPath` | `string` | `read_only`, `persistent` | - | `""` |
| `Label` | `string` | `read_only`, `persistent` | - | `""` |
| `SysfsPath` | `string` | `read_only`, `persistent` | - | `""` |
| `UUID` | `string` | `read_only`, `persistent` | - | `""` |

#### `StorageService.LogicalVolume.Process` (Instances seen: `1`, Example: `StorageService.LogicalVolume.Process`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ApplicationName` | `string` | read-write | - | `""` |
| `ProcessID` | `int32` | read-write | - | `0` |

#### `StorageService.PhysicalMedium` (Instances seen: `1`, Example: `StorageService.PhysicalMedium`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Capacity` | `uint64` | `read_only`, `persistent` | - | `0` |
| `ConnectionType` | `string` | `read_only`, `persistent` | - | `"USB 1.1"` |
| `FirmwareVersion` | `string` | `read_only`, `persistent` | - | `""` |
| `Flags` | `string` | `writable`, `persistent` | - | `""` |
| `Health` | `string` | `read_only`, `persistent` | - | `"OK"` |
| `HotSwappable` | `bool` | `read_only`, `persistent` | - | `false` |
| `Model` | `string` | `read_only`, `persistent` | - | `""` |
| `Name` | `string` | `writable`, `persistent` | - | `""` |
| `Removable` | `bool` | `read_only`, `persistent` | - | `false` |
| `SMARTCapable` | `bool` | `read_only`, `persistent` | - | `false` |
| `SerialNumber` | `string` | `read_only`, `persistent` | - | `""` |
| `Status` | `string` | `read_only` | - | `"Offline"` |
| `Temperature` | `uint32` | `read_only` | - | `0` |
| `URI` | `string` | `read_only`, `persistent` | - | `""` |
| `Uptime` | `uint32` | `read_only`, `persistent` | - | `0` |
| `Vendor` | `string` | `read_only`, `persistent` | - | `""` |

#### `StorageService.PhysicalMedium.Kernel` (Instances seen: `1`, Example: `StorageService.PhysicalMedium.Kernel`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DevfsPath` | `string` | `read_only`, `persistent` | - | `""` |
| `SysfsPath` | `string` | `read_only`, `persistent` | - | `""` |

#### `StorageService.Rules` (Instances seen: `1`, Example: `StorageService.Rules`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Condition` | `string` | `read_only`, `persistent` | - | `""` |
| `TargetNumberOfEntries` | `uint32` | `read_only` | - | `0` |

#### `StorageService.Rules.Target` (Instances seen: `1`, Example: `StorageService.Rules.Target`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Path` | `string` | `read_only`, `persistent` | - | `""` |
| `Value` | `string` | `read_only`, `persistent` | - | `""` |

### 2.26 `VPN` Data Model Objects

#### `VPN` (Instances seen: `1`, Example: `VPN`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `IPsecConfigurationNumberOfEntries` | `uint32` | `read_only` | - | `3` |
| `PPPConfigurationNumberOfEntries` | `uint32` | `read_only` | - | `1` |
| `ServerEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `ServerNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `Site2SiteEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `Site2SiteNumberOfEntries` | `uint32` | `read_only` | - | `0` |

#### `VPN.IPsecConfiguration` (Instances seen: `1`, Example: `VPN.IPsecConfiguration`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AHAllowedDiffieHellmanGroupTransforms` | `string` | `writable`, `persistent` | range/len: `0..256` | `""` |
| `AHAllowedIntegrityAlgorithms` | `string` | `writable`, `persistent` | range/len: `0..256` | `"HMAC-MD5-96, HMAC-SHA1-96"` |
| `ESPAllowedDiffieHellmanGroupTransforms` | `string` | `writable`, `persistent` | range/len: `0..256` | `""` |
| `ESPAllowedEncryptionAlgorithms` | `string` | `writable`, `persistent` | range/len: `0..256` | `"AES-CBC, AES-256-CBC"` |
| `ESPAllowedIntegrityAlgorithms` | `string` | `writable`, `persistent` | range/len: `0..256` | `"HMAC-MD5-96, HMAC-SHA1-96, HMAC-SHA2-256-128"` |
| `IKEDeadPeerDetectionTimeout` | `uint32` | `writable`, `persistent` | - | `0` |
| `IKEIDType` | `string` | `writable`, `persistent` | - | `"ID_TYPE_UNSPEC"` |
| `IKEPhase1Duration` | `uint32` | `writable`, `persistent` | - | `3600` |
| `IKEPhase2Duration` | `uint32` | `writable`, `persistent` | - | `3600` |
| `IKEVersion` | `string` | `writable`, `persistent` | - | `"IKEv1v2"` |
| `IKEv2AllowedDiffieHellmanGroupTransforms` | `string` | `writable`, `persistent` | range/len: `0..256` | `"MODP-1024, MODP-2048, MODP-3072"` |
| `IKEv2AllowedEncryptionAlgorithm` | `string` | `writable`, `persistent` | range/len: `0..256` | `"AES-CBC, AES-256-CBC"` |
| `IKEv2AllowedIntegrityAlgorithms` | `string` | `writable`, `persistent` | range/len: `0..256` | `"HMAC-MD5-96, HMAC-SHA1-96, HMAC-SHA2-256-128"` |
| `IKEv2AllowedPseudoRandomFunctions` | `string` | `writable`, `persistent` | range/len: `0..256` | `"HMAC-MD5, HMAC-SHA1"` |
| `Mode` | `string` | `writable`, `persistent` | - | `"Transport"` |
| `Name` | `string` | `read_only` | - | `""` |
| `Protocol` | `string` | `writable`, `persistent` | - | `"ESP"` |

#### `VPN.IPsecConfiguration.<IPsecConfigurationKey>` (Instances seen: `3`, Example: `VPN.IPsecConfiguration.default`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AHAllowedDiffieHellmanGroupTransforms` | `string` | `writable`, `persistent` | range/len: `0..256` | `""` |
| `AHAllowedIntegrityAlgorithms` | `string` | `writable`, `persistent` | range/len: `0..256` | `"HMAC-MD5-96, HMAC-SHA1-96"` |
| `ESPAllowedDiffieHellmanGroupTransforms` | `string` | `writable`, `persistent` | range/len: `0..256` | `""` |
| `ESPAllowedEncryptionAlgorithms` | `string` | `writable`, `persistent` | range/len: `0..256` | `"AES-CBC, AES-256-CBC"` |
| `ESPAllowedIntegrityAlgorithms` | `string` | `writable`, `persistent` | range/len: `0..256` | `"HMAC-MD5-96, HMAC-SHA1-96, HMAC-SHA2-256-128"` |
| `IKEDeadPeerDetectionTimeout` | `uint32` | `writable`, `persistent` | - | `90` |
| `IKEIDType` | `string` | `writable`, `persistent` | - | `"ID_TYPE_UNSPEC"` |
| `IKEPhase1Duration` | `uint32` | `writable`, `persistent` | - | `3600` |
| `IKEPhase2Duration` | `uint32` | `writable`, `persistent` | - | `3600` |
| `IKEVersion` | `string` | `writable`, `persistent` | - | `"IKEv1"` |
| `IKEv2AllowedDiffieHellmanGroupTransforms` | `string` | `writable`, `persistent` | range/len: `0..256` | `"MODP-1024, MODP-2048, MODP-3072"` |
| `IKEv2AllowedEncryptionAlgorithm` | `string` | `writable`, `persistent` | range/len: `0..256` | `"AES-CBC, AES-256-CBC"` |
| `IKEv2AllowedIntegrityAlgorithms` | `string` | `writable`, `persistent` | range/len: `0..256` | `"HMAC-MD5-96, HMAC-SHA1-96, HMAC-SHA2-256-128"` |
| `IKEv2AllowedPseudoRandomFunctions` | `string` | `writable`, `persistent` | range/len: `0..256` | `"HMAC-MD5, HMAC-SHA1"` |
| `Mode` | `string` | `writable`, `persistent` | - | `"Transport"` |
| `Name` | `string` | `read_only` | - | `"default"` |
| `Protocol` | `string` | `writable`, `persistent` | - | `"ESP"` |

#### `VPN.PPPConfiguration` (Instances seen: `1`, Example: `VPN.PPPConfiguration`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AllowedAuthProtocols` | `string` | `writable`, `persistent` | - | `"pap,chap,mschapv1,mschapv2"` |
| `LCPEchoFailureCount` | `uint32` | `writable`, `persistent` | - | `6` |
| `LCPEchoInterval` | `uint32` | `writable`, `persistent` | - | `5` |
| `Name` | `string` | `read_only` | - | `""` |

#### `VPN.PPPConfiguration.<PPPConfigurationKey>` (Instances seen: `1`, Example: `VPN.PPPConfiguration.default`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AllowedAuthProtocols` | `string` | `writable`, `persistent` | - | `"pap,chap,mschapv1,mschapv2"` |
| `LCPEchoFailureCount` | `uint32` | `writable`, `persistent` | - | `6` |
| `LCPEchoInterval` | `uint32` | `writable`, `persistent` | - | `5` |
| `Name` | `string` | `read_only` | - | `"default"` |

#### `VPN.Server` (Instances seen: `1`, Example: `VPN.Server`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AllowedTypes` | `string` | `writable`, `persistent` | - | `"L2TP-IPsecPSK,IKEv2-IPsecPSK"` |
| `BlockSIP` | `bool` | `writable`, `persistent` | - | `false` |
| `ClientNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `DHCPPool` | `string` | `writable`, `persistent` | - | `"default"` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `IPVersion` | `uint32` | `writable`, `persistent` | - | `4` |
| `IPsecAuthenticationMethod` | `string` | `writable`, `persistent` | - | `"PSK"` |
| `IPsecConfiguration` | `string` | `writable`, `persistent` | - | `"default"` |
| `IPsecConfigurationIKEv2PSK` | `string` | `writable`, `persistent` | - | `"ikev2psk"` |
| `IPsecPreSharedKey` | `string` | `writable`, `persistent` | - | `""` |
| `Interface` | `string` | `writable`, `persistent` | - | `"data"` |
| `InterfaceIPAddress` | `string` | `read_only` | - | `""` |
| `InternetAccessMode` | `string` | `writable`, `persistent` | - | `"THROUGHVPN"` |
| `ListenPort` | `uint32` | `writable`, `persistent` | - | `1701` |
| `MaxConnections` | `uint32` | `writable`, `persistent` | - | `0` |
| `MaxInstancesOfClients` | `uint32` | `read_only`, `persistent` | - | `0` |
| `Name` | `string` | `read_only` | - | `""` |
| `PPPConfiguration` | `string` | `writable`, `persistent` | - | `"default"` |
| `RemoteHost` | `string` | `writable`, `persistent` | - | `""` |
| `SetupStage` | `string` | `read_only` | - | `"Disabled"` |
| `Status` | `string` | `read_only` | - | `"Disabled"` |

#### `VPN.Server.Client` (Instances seen: `1`, Example: `VPN.Server.Client`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ConnectTimestamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `Connected` | `bool` | `read_only` | - | `false` |
| `ConnectionDuration` | `uint32` | `read_only` | - | `0` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `IPSecIdentifier` | `string` | `writable`, `persistent` | - | `""` |
| `LastConnectTimestamp` | `date_time` | `read_only`, `persistent` | - | `"0001-01-01T00:00:00Z"` |
| `LastConnectionDuration` | `uint32` | `read_only`, `persistent` | - | `0` |
| `Name` | `string` | `read_only` | - | `""` |
| `PPPInterface` | `string` | `read_only` | - | `""` |
| `Password` | `string` | `writable`, `persistent` | - | `""` |
| `Port` | `uint32` | `read_only` | - | `0` |
| `PrivateIPAddress` | `string` | `read_only` | - | `""` |
| `PublicIPAddress` | `string` | `read_only` | - | `""` |
| `Status` | `string` | `read_only` | - | `"Disabled"` |
| `Type` | `string` | `writable`, `persistent` | - | `"L2TP-IPsecPSK"` |
| `UniqueIdentifier` | `string` | `read_only`, `persistent` | - | `""` |
| `Username` | `string` | `writable`, `persistent` | - | `""` |

#### `VPN.Site2Site` (Instances seen: `1`, Example: `VPN.Site2Site`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ConnectTimestamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `Connected` | `bool` | `read_only` | - | `false` |
| `ConnectionDuration` | `uint32` | `read_only` | - | `0` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `IPVersion` | `uint32` | `writable`, `persistent` | - | `4` |
| `IPsecAuthenticationMethod` | `string` | `writable`, `persistent` | - | `"PSK"` |
| `IPsecConfiguration` | `string` | `writable`, `persistent` | - | `"s2s-dfault"` |
| `IPsecConnectionMode` | `string` | `writable`, `persistent` | - | `"Automatic"` |
| `IPsecLocalID` | `string` | `writable`, `persistent` | - | `""` |
| `IPsecPreSharedKey` | `string` | `writable`, `persistent` | - | `""` |
| `IPsecRemoteID` | `string` | `writable`, `persistent` | - | `""` |
| `LANInterface` | `string` | `writable`, `persistent` | - | `"lan"` |
| `LANInterfaceSubnet` | `string` | `read_only` | - | `""` |
| `LastConnectTimestamp` | `date_time` | `read_only`, `persistent` | - | `"0001-01-01T00:00:00Z"` |
| `LastConnectionDuration` | `uint32` | `read_only`, `persistent` | - | `0` |
| `Name` | `string` | `read_only` | - | `""` |
| `RemoteHost` | `string` | `writable`, `persistent` | - | `""` |
| `RemoteHostIPAddress` | `string` | `read_only` | - | `""` |
| `RemoteHostInterval` | `uint32` | `writable`, `persistent` | - | `180` |
| `RemoteHostSubnet` | `string` | `writable`, `persistent` | - | `""` |
| `SetupStage` | `string` | `read_only` | - | `"Disabled"` |
| `Status` | `string` | `read_only` | - | `"Disabled"` |
| `WANInterface` | `string` | `writable`, `persistent` | - | `"data"` |
| `WANInterfaceIPAddress` | `string` | `read_only` | - | `""` |

### 2.27 `WebuiupgradeService` Data Model Objects

#### `WebuiupgradeService` (Instances seen: `1`, Example: `WebuiupgradeService`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `LastSyncTime` | `date_time` | `read_only` | - | `"2026-10-25T01:19:00Z"` |
| `MaxCachedVersionAge` | `uint32` | `writable`, `persistent` | - | `0` |
| `MinimumDelay` | `uint32` | `writable`, `persistent` | - | `0` |
| `NewVersion` | `string` | `read_only` | - | `"26.04.02.0"` |
| `ReleaseNotesPubkey` | `string` | `writable`, `persistent` | - | `"/usr/lib/webuiupgrade_plugin/PublicKey"` |
| `ReleaseNotesTypes` | `string` | `writable`, `persistent` | - | `"text/plain,application/json,text/html,application/octet-stream"` |
| `ReleaseNotesURL` | `string` | `writable`, `persistent` | - | `""` |
| `SOPMinimumVersion` | `string` | `writable`, `persistent` | - | `"0"` |
| `Status` | `string` | `read_only` | - | `""` |
| `URL` | `string` | `writable`, `persistent` | - | `"https://sah-upgrade.kpn.com/B12-latest.rui"` |
| `UpgradeOnly` | `bool` | `writable`, `persistent` | - | `true` |

#### `WebuiupgradeService.Authentication` (Instances seen: `1`, Example: `WebuiupgradeService.Authentication`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CACert` | `string` | `writable`, `persistent` | - | `"/usr/share/ca-certificates/sah-upgrade.kpn.com.pem"` |
| `ClientCert` | `string` | `writable`, `persistent` | - | `""` |
| `Password` | `string` | `writable`, `persistent` | - | `""` |
| `PrivateKey` | `string` | `writable`, `persistent` | - | `""` |
| `Username` | `string` | `writable`, `persistent` | - | `""` |

#### `WebuiupgradeService.AutoCheck` (Instances seen: `1`, Example: `WebuiupgradeService.AutoCheck`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CheckAtBoot` | `bool` | `writable`, `persistent` | - | `false` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `Interval` | `uint32` | `writable`, `persistent` | - | `86400` |
| `TimeReference` | `date_time` | `writable`, `persistent` | - | `"0001-01-01T00:00:00Z"` |

#### `WebuiupgradeService.VendorConfigFile` (Instances seen: `1`, Example: `WebuiupgradeService.VendorConfigFile`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AlwaysAllowTLSAuthentication` | `bool` | `read_only` | - | `false` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `FileType` | `string` | `read_only` | - | `""` |
| `URL` | `string` | `read_only` | - | `""` |

### 2.28 `Syslog` Data Model Objects

#### `Syslog` (Instances seen: `1`, Example: `Syslog`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `UserSyslogPath` | `string` | `writable`, `persistent` | - | `"/ext/user/all_user_logs.log"` |

### 2.29 `Tessares` Data Model Objects

#### `Tessares` (Instances seen: `1`, Example: `Tessares`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `Status` | `string` | `read_only` | range/len: `0..256` | `"DISABLED"` |

#### `Tessares.AuthenticationListKey` (Instances seen: `1`, Example: `Tessares.AuthenticationListKey`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AuthenticationKey` | `string` | `read_only`, `persistent` | range/len: `0..256` | `""` |
| `KeyTransitionPeriod` | `uint32` | `read_only`, `persistent` | - | `0` |

#### `Tessares.AuthenticationListKey.<AuthenticationListKeyKey>` (Instances seen: `1`, Example: `Tessares.AuthenticationListKey.Keys`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AuthenticationKey` | `string` | `read_only`, `persistent` | range/len: `0..256` | `"YQWvytBWXsHRg3abWVb/QeBJjqoWrKmc/FMTIcd4AOQ="` |
| `KeyTransitionPeriod` | `uint32` | `read_only`, `persistent` | - | `0` |

### 2.30 `Probe` Data Model Objects

#### `Probe` (Instances seen: `1`, Example: `Probe`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BlacklistMQTT` | `string` | `writable`, `persistent` | - | `""` |
| `CustomerAuthorization` | `bool` | `writable`, `persistent` | - | `true` |
| `FileSizeCritical` | `bool` | read-write | - | `false` |
| `LicenseStatus` | `bool` | `writable`, `persistent` | - | `true` |
| `MaxSize` | `uint32` | `writable`, `persistent` | range/len: `50000..` | `100000` |
| `Version` | `string` | `read_only` | - | `"1.0"` |
| `firstXferMaxTimer` | `uint32` | `writable`, `persistent` | range/len: `0..` | `600` |
| `xferTimeVariation` | `uint32` | `writable`, `persistent` | range/len: `0..` | `60` |

#### `Probe.Configuration` (Instances seen: `1`, Example: `Probe.Configuration`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `URL` | `string` | `writable`, `persistent` | - | `""` |

#### `Probe.Configuration.Type` (Instances seen: `1`, Example: `Probe.Configuration.Type`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ID` | `int32` | `read_only`, `persistent` | - | `0` |
| `Interval` | `int32` | `read_only`, `persistent` | - | `0` |
| `Name` | `string` | `read_only`, `persistent` | - | `""` |
| `Status` | `string` | `read_only`, `persistent` | - | `""` |
| `Timestamp` | `date_time` | `read_only`, `persistent` | - | `"0001-01-01T00:00:00Z"` |
| `Type` | `string` | `read_only`, `persistent` | - | `""` |

### 2.31 `MSS` Data Model Objects

#### `MSS` (Instances seen: `1`, Example: `MSS`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BlacklistExpression` | `string` | `writable`, `persistent` | - | `""` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `Mode` | `string` | `writable`, `persistent` | - | `"Master"` |
| `NetworkId` | `string` | `read_only`, `persistent` | - | `"kpn"` |
| `PreviousMode` | `string` | `read_only`, `persistent` | - | `"None"` |
| `Status` | `string` | `read_only` | - | `"Master"` |
| `WhitelistExpression` | `string` | `writable`, `persistent` | - | `""` |

#### `MSS.Certificates` (Instances seen: `1`, Example: `MSS.Certificates`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CAPath` | `string` | `read_only` | - | `"/var/run/pass/ca-certificates"` |
| `ClientCert` | `string` | `read_only` | - | `"cpe_client.crt"` |
| `ClientCertPath` | `string` | `read_only` | - | `"/var/run/pass"` |
| `ClientKey` | `string` | `read_only` | - | `"cpe_client.key"` |
| `ClientKeyPath` | `string` | `read_only` | - | `"/perm/certs"` |
| `RootCACert` | `string` | `read_only` | - | `""` |
| `TlsEngine` | `bool` | `read_only` | - | `true` |

#### `MSS.Config` (Instances seen: `1`, Example: `MSS.Config`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AdvertisedName` | `string` | `read_only`, `persistent` | - | `"instellen"` |
| `AllowMasterNoUplink` | `bool` | `read_only`, `persistent` | - | `true` |
| `AllowMasterOnWiFi` | `bool` | `read_only`, `persistent` | - | `false` |
| `AutoPairingEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `ConnectPort` | `uint16` | `read_only` | - | `8883` |
| `ConnectionTimeout` | `uint32` | `read_only`, `persistent` | range/len: `5..1000` | `20` |
| `DefaultElectionTimeout` | `uint32` | `read_only`, `persistent` | range/len: `5..1000` | `60` |
| `EnableNetworkIdCheck` | `bool` | `writable`, `persistent` | - | `true` |
| `EnableReelection` | `bool` | `read_only`, `persistent` | - | `false` |
| `Interface` | `string` | `read_only` | - | `"bridge"` |
| `MasterDNSSDName` | `string` | `read_only` | - | `""` |
| `MasterElectionTimeout` | `uint32` | `read_only`, `persistent` | range/len: `5..1000` | `10` |
| `MasterIPAddress` | `string` | `read_only` | - | `"127.0.0.1"` |
| `SlaveElectionTimeout` | `uint32` | `read_only`, `persistent` | range/len: `5..1000` | `180` |
| `StartPairingImmediately` | `bool` | `read_only`, `persistent` | - | `false` |

#### `MSS.Debug` (Instances seen: `1`, Example: `MSS.Debug`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ErrorLogMaxNumberOfEntries` | `uint32` | `writable`, `persistent` | - | `20` |
| `ErrorLogNumberOfEntries` | `uint32` | `read_only` | - | `3` |
| `LastEvent` | `string` | `read_only` | - | `"master pairing completed successfully"` |

#### `MSS.Debug.ErrorLog` (Instances seen: `1`, Example: `MSS.Debug.ErrorLog`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ErrorMessage` | `string` | `read_only`, `persistent` | - | `""` |
| `LastEvent` | `string` | `read_only`, `persistent` | - | `""` |
| `MACAddress` | `string` | `read_only`, `persistent` | - | `""` |
| `Name` | `string` | `read_only`, `persistent` | - | `""` |
| `State` | `string` | `read_only`, `persistent` | - | `""` |
| `TimeOccurred` | `date_time` | `read_only`, `persistent` | - | `"0001-01-01T00:00:00Z"` |

#### `MSS.Debug.ErrorLog.<ErrorLogKey>` (Instances seen: `3`, Example: `MSS.Debug.ErrorLog.1`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ErrorMessage` | `string` | `read_only`, `persistent` | - | `"Slave was paired successfully"` |
| `LastEvent` | `string` | `read_only`, `persistent` | - | `"master pairing completed successfully"` |
| `MACAddress` | `string` | `read_only`, `persistent` | - | `"02:00:00:00:02:00"` |
| `Name` | `string` | `read_only`, `persistent` | - | `"NO_ERROR"` |
| `State` | `string` | `read_only`, `persistent` | - | `"Master"` |
| `TimeOccurred` | `date_time` | `read_only`, `persistent` | - | `"2026-10-12T10:19:15Z"` |

### 2.32 `eventmanager` Data Model Objects

#### `eventmanager` (Instances seen: `1`, Example: `eventmanager`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `channelinactivity_timeout` | `uint32` | `read_only` | - | `10000` |
| `dosprotection_maxchannels` | `uint32` | `read_only` | - | `15` |
| `dosprotection_timeout` | `uint32` | `read_only` | - | `5000` |
| `longpolling_timeout` | `uint32` | `read_only` | - | `30000` |
| `max_subscriptions` | `uint32` | `read_only` | - | `1000` |
| `message_servers` | `string` | `writable`, `persistent` | - | `"default"` |

### 2.33 `NeMo.Intf.<IntfKey>` Interface & MIB Parameter Models

#### `NeMo.Intf` (Instances seen: `1`, Example: `NeMo.Intf`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | read-write | - | `false` |
| `Flags` | `string` | read-write | - | `""` |
| `Name` | `string` | `read_only` | - | `""` |
| `Status` | `bool` | read-write | - | `false` |

#### `NeMo.Intf.<IntfKey>` (Instances seen: `130`, Example: `NeMo.Intf.lo`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `APBridgeDisable` | `bool` | `writable`, `persistent` | - | `false` |
| `APN` | `string` | `writable`, `persistent` | - | `"basicinternet"` |
| `AP_Mode` | `bool` | `writable`, `persistent` | - | `true` |
| `ActiveAntennaCtrl` | `int32` | `writable`, `persistent` | range/len: `-1..255` | `-1` |
| `ActiveAssociatedDeviceNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `ActiveAssociatedDevices` | `uint32` | `read_only` | - | `0` |
| `ActiveVideoAssociatedDevices` | `uint32` | `read_only` | - | `0` |
| `Ageing` | `uint32` | `writable`, `persistent` | - | `60` |
| `AirtimeFairnessEnabled` | `bool` | `writable`, `persistent` | - | `false` |
| `Alias` | `string` | `writable`, `persistent` | - | `"cpe-lo"` |
| `AllowedProfiles` | `string` | read-write | - | `"8a, 8b, 8c, 8d, 12a, 12b, 17a, 17b, 30a, 35b, 106a, 212a, 106b"` |
| `AntennaDefect` | `bool` | `read_only` | - | `false` |
| `ApRole` | `string` | `writable`, `persistent` | - | `"Off"` |
| `AssociatedDeviceNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `AuthenticationInfo` | `string` | `writable`, `persistent` | - | `""` |
| `AuthenticationInformation` | `string` | `writable`, `persistent` | - | `""` |
| `AuthenticationMethod` | `string` | `writable`, `persistent` | - | `"chap"` |
| `AutoBandwidthEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `AutoBandwidthSelectMode` | `string` | read-write | - | `"Default"` |
| `AutoChannelEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `AutoChannelRefreshPeriod` | `uint32` | `writable`, `persistent` | - | `0` |
| `AutoChannelSelecting` | `bool` | `read_only` | - | `false` |
| `AutoChannelSupported` | `bool` | `read_only` | - | `true` |
| `AutoConnection` | `bool` | read-write | - | `false` |
| `BSSID` | `string` | `writable`, `persistent` | - | `"02:00:00:00:04:0d"` |
| `BandwidthAdjustmentFactor` | `uint32` | `writable`, `persistent` | range/len: `5..` | `1000` |
| `BeaconPeriod` | `uint32` | `writable`, `persistent` | - | `100` |
| `BridgeInterface` | `string` | read-write | - | `"bridge"` |
| `BroadcastFlag` | `uint16` | `writable`, `persistent` | - | `65535` |
| `Channel` | `uint32` | `writable`, `persistent` | range/len: `0..255` | `11` |
| `ChannelBandwidthChangeReason` | `string` | `read_only` | - | `"INITIAL"` |
| `ChannelChangeReason` | `string` | `read_only` | - | `"CSM"` |
| `ChannelEncapsulationType` | `string` | read-write | - | `""` |
| `ChannelLoad` | `uint16` | `read_only` | - | `12` |
| `ChannelsInUse` | `string` | `read_only` | - | `"11"` |
| `CheckAuthentication` | `bool` | `writable`, `persistent` | - | `false` |
| `ConnectionError` | `string` | read-write | - | `""` |
| `ConnectionErrorSource` | `string` | read-write | - | `""` |
| `ConnectionStatus` | `string` | `read_only` | - | `"Unconfigured"` |
| `ConnectionTrigger` | `string` | `writable`, `persistent` | - | `"AlwaysOn"` |
| `CurrentBitRate` | `int32` | read-write | - | `1000` |
| `CurrentDuplexMode` | `string` | read-write | - | `"Full"` |
| `CurrentOperatingChannelBandwidth` | `string` | `read_only` | - | `"20MHz"` |
| `CurrentProfile` | `string` | read-write | - | `""` |
| `DFSChannelChangeEventCounter` | `uint32` | `read_only` | - | `34` |
| `DFSChannelChangeEventTimestamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `DHCPServer` | `string` | `read_only` | - | `"10.230.104.1"` |
| `DHCPStatus` | `string` | `read_only` | - | `"Invalid"` |
| `DNSServers` | `string` | `read_only` | - | `"195.121.1.34,195.121.1.66"` |
| `DSCPMark` | `int8` | `writable`, `persistent` | - | `-1` |
| `DSLIPC` | `string` | `read_only` | - | `"/var/run/dsl"` |
| `DSLPlugin` | `string` | `read_only` | - | `""` |
| `DTIMPeriod` | `uint32` | `writable`, `persistent` | - | `1` |
| `DUID` | `string` | `writable`, `persistent` | - | `"02:00:00:00:04:16:00:00:01:00"` |
| `DataPath` | `string` | read-write | - | `"Interleaved"` |
| `DefaultDeviceType` | `string` | `writable`, `persistent` | - | `"Data"` |
| `DelayApUpPeriod` | `uint32` | `writable`, `persistent` | - | `10` |
| `DestinationAddress` | `string` | `writable`, `persistent` | - | `"0/0"` |
| `DiscoveryMethodEnabled` | `string` | `writable`, `persistent` | - | `"Default"` |
| `DownstreamAttenuation` | `int32` | read-write | - | `0` |
| `DownstreamCurrRate` | `uint32` | read-write | - | `0` |
| `DownstreamLineAttenuation` | `int32` | read-write | - | `0` |
| `DownstreamMaxRate` | `uint32` | read-write | - | `0` |
| `DownstreamNoiseMargin` | `int32` | read-write | - | `0` |
| `DownstreamPower` | `int32` | read-write | - | `0` |
| `DscpToPbitsTable` | `string` | `writable`, `persistent` | - | `"0000000010000000005000001050000000000000000000500000000000000000"` |
| `DuplexModeEnabled` | `string` | `writable`, `persistent` | - | `"Auto"` |
| `Enable` | `bool` | read-write | - | `true` |
| `Encapsulation` | `string` | `writable`, `persistent` | - | `"VCMUX"` |
| `EssIdentifier` | `string` | `writable`, `persistent` | - | `"Primary"` |
| `ExplicitBeamFormingEnabled` | `bool` | `writable`, `persistent` | - | `true` |
| `ExplicitBeamFormingSupported` | `bool` | `read_only` | - | `true` |
| `ExtensionChannel` | `string` | `writable`, `persistent` | - | `"Auto"` |
| `ExternalAcsMgmt` | `bool` | `writable`, `persistent` | - | `false` |
| `FCSPreserved` | `bool` | `writable`, `persistent` | - | `false` |
| `FirmwareVersion` | `string` | read-write | range/len: `0..64` | `"A2pv6L047d.d27o"` |
| `Flags` | `string` | read-write | - | `"enabled up netdev ipv4 ipv6 wlanconfig netdev-bound netdev-up ipv4-up ipv6-up"` |
| `Formal` | `bool` | read-write | - | `false` |
| `ForwardDelay` | `uint32` | `writable`, `persistent` | - | `2` |
| `GuardInterval` | `string` | `writable`, `persistent` | - | `"Auto"` |
| `HeCapsEnabled` | `string` | `writable`, `persistent` | - | `"DL_OFDMA,UL_OFDMA,DL_MUMIMO"` |
| `HeCapsSupported` | `string` | `read_only` | - | `"DL_OFDMA,UL_OFDMA,DL_MUMIMO"` |
| `HelloTime` | `uint32` | `writable`, `persistent` | - | `0` |
| `IAID` | `uint32` | `writable`, `persistent` | - | `0` |
| `ICCID` | `string` | read-write | - | `""` |
| `IEEE80211hEnabled` | `bool` | `read_only` | - | `true` |
| `IEEE80211hSupported` | `bool` | `read_only` | - | `true` |
| `IEEE80211kEnabled` | `bool` | `writable`, `persistent` | - | `true` |
| `IEEE80211kSupported` | `bool` | `read_only` | - | `true` |
| `IEEE80211rSupported` | `bool` | `read_only` | - | `true` |
| `IMEI` | `string` | read-write | - | `""` |
| `IMSI` | `string` | read-write | - | `""` |
| `IPAddress` | `string` | `read_only` | - | `"10.230.107.78"` |
| `IPCPEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `IPRouter` | `string` | read-write | - | `""` |
| `IPRouters` | `string` | `read_only` | - | `"10.230.104.1"` |
| `IPv4AcceptLocal` | `bool` | read-write | - | `false` |
| `IPv4AcceptRedirects` | `bool` | read-write | - | `false` |
| `IPv4AcceptSourceRoute` | `bool` | read-write | - | `true` |
| `IPv4ArpFilter` | `bool` | read-write | - | `false` |
| `IPv4ForceIGMPVersion` | `uint32` | read-write | range/len: `0..3` | `2` |
| `IPv4Forwarding` | `bool` | read-write | - | `true` |
| `IPv6AcceptDAD` | `uint32` | read-write | - | `2` |
| `IPv6AcceptRA` | `bool` | read-write | - | `true` |
| `IPv6AcceptRedirects` | `bool` | read-write | - | `true` |
| `IPv6AcceptSourceRoute` | `bool` | read-write | - | `false` |
| `IPv6ActAsRouter` | `bool` | read-write | - | `true` |
| `IPv6AddrDelegate` | `string` | read-write | - | `"bridge"` |
| `IPv6AutoConf` | `bool` | read-write | - | `true` |
| `IPv6CPEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `IPv6CPLocalInterfaceIdentifier` | `string` | `read_only` | - | `"0000:0000:0000:0000"` |
| `IPv6CPRemoteInterfaceIdentifier` | `string` | `read_only` | - | `"0000:0000:0000:0000"` |
| `IPv6Disable` | `bool` | read-write | - | `true` |
| `IPv6HostPart` | `string` | read-write | - | `""` |
| `IPv6MaxRtrSolicitations` | `uint32` | read-write | - | `3` |
| `IPv6OptimisticDAD` | `bool` | read-write | - | `true` |
| `IPv6RouterDownTimeout` | `int32` | read-write | - | `0` |
| `IPv6RtrSolicitationInterval` | `uint32` | read-write | - | `4000` |
| `IdleDisconnectTime` | `uint32` | `writable`, `persistent` | - | `0` |
| `ImplicitBeamFormingEnabled` | `bool` | `writable`, `persistent` | - | `true` |
| `ImplicitBeamFormingSupported` | `bool` | `read_only` | - | `true` |
| `IntelligentAirtimeSchedulingEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `Interference` | `uint16` | `read_only` | - | `5` |
| `InterleaveDepth` | `uint32` | read-write | - | `0` |
| `KickRoamingStation` | `bool` | `writable`, `persistent` | - | `true` |
| `LCPEcho` | `uint32` | `writable`, `persistent` | - | `10` |
| `LCPEchoRetry` | `uint32` | `writable`, `persistent` | - | `5` |
| `LLAddress` | `string` | read-write | - | `"00:00:00:00:00:00"` |
| `LastChange` | `uint32` | `read_only`, `volatile` | - | `1349351` |
| `LastChangeTime` | `uint32` | `read_only` | - | `223` |
| `LastConnectionError` | `string` | `read_only` | - | `"ERROR_USER_DISCONNECT"` |
| `LastStatusChangeTimeStamp` | `date_time` | `read_only` | - | `"2026-10-12T10:19:58Z"` |
| `LeaseTime` | `int32` | `read_only` | - | `86400` |
| `LeaseTimeRemaining` | `int32` | `read_only`, `volatile` | - | `67232` |
| `LineStatus` | `string` | read-write | - | `"NoSignal"` |
| `Line_ACTINP` | `int32` | read-write | - | `-1` |
| `Line_ATN70` | `string` | read-write | - | `""` |
| `Line_ActualInterleavingDelay` | `uint32` | read-write | - | `0` |
| `Line_AllowedProfiles` | `string` | read-write | - | `"8a, 8b, 8c, 8d, 12a, 12b, 17a, 17b, 30a, 35b, 106a, 212a, 106b"` |
| `Line_CO_Manufacturer` | `string` | read-write | - | `""` |
| `Line_CurrentProfile` | `string` | read-write | - | `""` |
| `Line_DataPath` | `string` | read-write | - | `"Interleaved"` |
| `Line_DownstreamAttenuation` | `int32` | read-write | - | `0` |
| `Line_DownstreamCurrRate` | `uint32` | read-write | - | `0` |
| `Line_DownstreamLineAttenuation` | `int32` | read-write | - | `0` |
| `Line_DownstreamMaxRate` | `uint32` | read-write | - | `0` |
| `Line_DownstreamNoiseMargin` | `int32` | read-write | - | `0` |
| `Line_DownstreamPower` | `int32` | read-write | - | `0` |
| `Line_FirmwareVersion` | `string` | read-write | range/len: `0..64` | `"A2pv6L047d.d27o"` |
| `Line_FsmVectoring` | `string` | read-write | - | `"DISABLED"` |
| `Line_INPREPORT` | `bool` | read-write | - | `false` |
| `Line_InterleaveDepth` | `uint32` | read-write | - | `0` |
| `Line_LATNpbds` | `string` | read-write | - | `""` |
| `Line_LATNpbus` | `string` | read-write | - | `""` |
| `Line_LastChange` | `uint32` | `read_only`, `volatile` | - | `0` |
| `Line_LastChangeTime` | `uint32` | `read_only` | - | `0` |
| `Line_ModulationHint` | `string` | `writable`, `persistent` | - | `"Auto"` |
| `Line_ModulationType` | `string` | read-write | - | `""` |
| `Line_SATNpbds` | `string` | read-write | - | `""` |
| `Line_SATNpbus` | `string` | read-write | - | `""` |
| `Line_SNRMpbds` | `string` | read-write | - | `""` |
| `Line_SNRMpbus` | `string` | read-write | - | `""` |
| `Line_StandardUsed` | `string` | read-write | - | `""` |
| `Line_StandardsSupported` | `string` | read-write | - | `"G.992.1_Annex_A, G.992.1_Annex_B, G.992.1_Annex_C,T1.413, T1.413i2,ETSI_101_...` |
| `Line_TRELLISds` | `bool` | read-write | - | `false` |
| `Line_TRELLISus` | `bool` | read-write | - | `false` |
| `Line_UPBOKLE` | `uint32` | read-write | range/len: `0..1280` | `0` |
| `Line_UpstreamAttenuation` | `int32` | read-write | - | `0` |
| `Line_UpstreamCurrRate` | `uint32` | read-write | - | `0` |
| `Line_UpstreamLineAttenuation` | `int32` | read-write | - | `0` |
| `Line_UpstreamMaxRate` | `uint32` | read-write | - | `0` |
| `Line_UpstreamNoiseMargin` | `int32` | read-write | - | `0` |
| `Line_UpstreamPower` | `int32` | read-write | - | `0` |
| `Line_VCE_MAC` | `string` | read-write | - | `"00:00:00:00:00:00"` |
| `Line_XTUCVendor` | `string` | read-write | - | `"00000000"` |
| `Line_XTURVendor` | `string` | read-write | - | `"3d00534148475555"` |
| `LinkStatus` | `string` | read-write | - | `"Down"` |
| `LinkType` | `string` | `writable`, `persistent` | - | `"EoA"` |
| `LocalIPAddress` | `string` | `read_only` | - | `"0.0.0.0"` |
| `LongRetryLimit` | `uint8` | `writable`, `persistent` | - | `6` |
| `MACAddress` | `string` | `writable`, `persistent` | - | `"02:00:00:00:04:0D"` |
| `MACFilterAddressList` | `string` | `writable`, `persistent` | - | `""` |
| `MBOEnable` | `bool` | `writable`, `persistent` | - | `false` |
| `MCS` | `int32` | `writable`, `persistent` | range/len: `-1..31` | `10` |
| `MLDLinkID` | `int16` | `read_only` | range/len: `-1..14` | `-1` |
| `MLDRole` | `string` | `read_only` | - | `"None"` |
| `MLDStatus` | `string` | `read_only` | - | `"Unknown"` |
| `MLDUnit` | `int32` | `writable`, `persistent` | - | `-1` |
| `MSISDN` | `string` | read-write | - | `""` |
| `MTU` | `uint32` | read-write | - | `65536` |
| `Manufacturer` | `string` | read-write | - | `""` |
| `MaxAge` | `uint32` | `writable`, `persistent` | - | `0` |
| `MaxAssociatedDevices` | `uint32` | `writable`, `persistent` | - | `96` |
| `MaxBitRate` | `uint32` | `read_only` | - | `6` |
| `MaxBitRateEnabled` | `int32` | `writable`, `persistent` | - | `-1` |
| `MaxBitRateSupported` | `int32` | read-write | - | `1000` |
| `MaxChannelBandwidth` | `string` | `read_only` | - | `"40MHz"` |
| `MaxMRUSize` | `uint32` | `writable`, `persistent` | - | `1492` |
| `MaximumBurstSize` | `uint32` | `writable`, `persistent` | - | `0` |
| `Model` | `string` | read-write | - | `""` |
| `ModulationHint` | `string` | `writable`, `persistent` | - | `"Auto"` |
| `ModulationType` | `string` | read-write | - | `""` |
| `MultiAPType` | `string` | `writable`, `persistent` | - | `"BackhaulBSS,FronthaulBSS"` |
| `MultiAPTypesSupported` | `string` | `read_only` | - | `"FronthaulBSS,BackhaulBSS,BackhaulSTA"` |
| `MultiUserMIMOEnabled` | `bool` | `writable`, `persistent` | - | `true` |
| `NATEnabled` | `bool` | read-write | - | `true` |
| `Name` | `string` | `read_only` | - | `"lo"` |
| `NetDevFlags` | `string` | read-write | - | `"up loopback"` |
| `NetDevIndex` | `int32` | read-write | - | `1` |
| `NetDevName` | `string` | read-write | - | `"lo"` |
| `NetDevState` | `string` | `read_only` | - | `"unknown"` |
| `NetDevType` | `string` | `read_only` | - | `"loopback"` |
| `Noise` | `int32` | `read_only` | - | `-97` |
| `ObssCoexistenceEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `OfdmaEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `OperatingChannelBandwidth` | `string` | `writable`, `persistent` | - | `"Auto"` |
| `OperatingClass` | `uint32` | `read_only` | - | `4` |
| `OperatingFrequencyBand` | `string` | `writable`, `persistent` | - | `"2.4GHz"` |
| `OperatingStandards` | `string` | `writable`, `persistent` | - | `"g,n,ax"` |
| `OperatingStandardsFormat` | `string` | `writable`, `persistent` | - | `"Standard"` |
| `OperationalDataTransmitRates` | `string` | `writable`, `persistent` | - | `"6,9,12,18,24,36,48,54"` |
| `PINCode` | `string` | `writable`, `persistent` | - | `""` |
| `PPPoEACName` | `string` | read-write | - | `"198.51.100.1"` |
| `PPPoEServiceName` | `string` | read-write | - | `""` |
| `PPPoESessionID` | `uint32` | `read_only` | - | `63618` |
| `Password` | `string` | `writable`, `persistent` | - | `"ppp"` |
| `PeakCellRate` | `uint32` | `writable`, `persistent` | - | `14152` |
| `PersistentEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `PhysicalInterface` | `string` | read-write | - | `"Ethernet"` |
| `PinRetryCount` | `int32` | read-write | - | `-1` |
| `PinType` | `string` | read-write | - | `""` |
| `PossibleChannels` | `string` | `read_only` | - | `"1,2,3,4,5,6,7,8,9,10,11,12,13"` |
| `PowerSavingEnabled` | `bool` | `writable`, `persistent` | - | `false` |
| `PowerSavingStatus` | `string` | read-write | - | `"Inactive"` |
| `PowerSavingSupported` | `bool` | read-write | - | `true` |
| `Priority` | `uint16` | `writable`, `persistent` | - | `0` |
| `PriorityMark` | `int8` | `writable`, `persistent` | - | `-1` |
| `ProbeRequestAggregationTimer` | `int32` | `writable`, `persistent` | - | `1000` |
| `ProbeRequestNotify` | `string` | `writable`, `persistent` | - | `"AlwaysRSSI"` |
| `PukRetryCount` | `int32` | read-write | - | `-1` |
| `QoSClass` | `string` | `writable`, `persistent` | - | `"UBR"` |
| `RIFSEnabled` | `string` | read-write | - | `"Default"` |
| `RadioReference` | `string` | `read_only`, `persistent` | - | `""` |
| `RadioStatus` | `string` | `read_only` | - | `"Up"` |
| `RapidCommit` | `bool` | `writable`, `persistent` | - | `false` |
| `Reason` | `string` | `read_only` | - | `""` |
| `RegulatoryDomain` | `string` | `writable`, `persistent` | - | `"NL"` |
| `RemoteIPAddress` | `string` | `read_only` | - | `"0.0.0.0"` |
| `Renew` | `bool` | read-write | - | `false` |
| `RequestAddresses` | `bool` | `writable`, `persistent` | - | `false` |
| `RequestPrefixes` | `bool` | `writable`, `persistent` | - | `true` |
| `RequestedOptions` | `string` | `writable`, `persistent` | - | `"23,32,64,65"` |
| `ResetOnPhysDownTimeout` | `int32` | `writable`, `persistent` | - | `0` |
| `RetransmissionRenewTimeout` | `int32` | `writable`, `persistent` | - | `-1` |
| `RetransmissionStrategy` | `string` | `writable`, `persistent` | - | `"2000 4000 8000 16000 32000 64000 -1 0"` |
| `RetryLimit` | `uint8` | `writable`, `persistent` | - | `7` |
| `RetryOnFailedAuth` | `bool` | `writable`, `persistent` | - | `false` |
| `RtPriority` | `uint32` | read-write | - | `0` |
| `RtTable` | `int32` | read-write | range/len: `0..256` | `0` |
| `RxBeamformingCapsAvailable` | `string` | `read_only` | - | `"VHT_SU_BF,VHT_MU_BF,HE_SU_BF,HE_MU_BF,HE_CQI_BF"` |
| `RxBeamformingCapsEnabled` | `string` | read-write | - | `"DEFAULT"` |
| `RxChainCtrl` | `int32` | `writable`, `persistent` | range/len: `-1..255` | `-1` |
| `RxPowerSaveEnabled` | `bool` | read-write | - | `true` |
| `RxPowerSaveRepeaterEnable` | `bool` | read-write | - | `false` |
| `SNRAdjustmentValue` | `int32` | `writable`, `persistent` | - | `0` |
| `SSID` | `string` | `writable`, `persistent` | range/len: `0..32` | `"KPN_EXAMPLE"` |
| `SSIDAdvertisementEnabled` | `bool` | `writable`, `persistent` | - | `true` |
| `STASupported_Mode` | `bool` | `writable`, `persistent` | - | `false` |
| `STA_Mode` | `bool` | `writable`, `persistent` | - | `false` |
| `STPEnable` | `bool` | `writable`, `persistent` | - | `false` |
| `SendMaxMsgSize` | `bool` | `writable`, `persistent` | - | `true` |
| `SignalStrength` | `uint8` | read-write | - | `0` |
| `StandardUsed` | `string` | read-write | - | `""` |
| `StandardsSupported` | `string` | read-write | - | `"G.992.1_Annex_A, G.992.1_Annex_B, G.992.1_Annex_C,T1.413, T1.413i2,ETSI_101_...` |
| `Status` | `bool` | read-write | - | `true` |
| `SubnetMask` | `string` | `read_only` | - | `"255.255.252.0"` |
| `SuggestedT1` | `int32` | `writable`, `persistent` | - | `-1` |
| `SuggestedT2` | `int32` | `writable`, `persistent` | - | `-1` |
| `SupportedDataTransmitRates` | `string` | `read_only` | - | `"1,2,5.5,6,9,11,12,18,24,36,48,54"` |
| `SupportedFrequencyBands` | `string` | `read_only` | - | `"2.4GHz"` |
| `SupportedOperatingChannelBandwidth` | `string` | `read_only` | - | `""` |
| `SupportedOptions` | `string` | `writable`, `persistent` | - | `""` |
| `SupportedStandards` | `string` | `read_only` | - | `"b,g,n,ax"` |
| `SustainableCellRate` | `uint32` | `writable`, `persistent` | - | `0` |
| `TargetWakeTimeEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `Technology` | `string` | read-write | - | `"none"` |
| `TechnologyPreference` | `string` | `writable`, `persistent` | - | `""` |
| `TransmitPower` | `int32` | `writable`, `persistent` | range/len: `-1..100` | `-1` |
| `TransmitPowerSupported` | `string` | `read_only` | - | `"0,25,50,75,100,-1"` |
| `TransportType` | `string` | `read_only` | - | `"PPPoE"` |
| `TxBeamformingCapsAvailable` | `string` | `read_only` | - | `"VHT_SU_BF,VHT_MU_BF,HE_SU_BF,HE_MU_BF,HE_CQI_BF"` |
| `TxBeamformingCapsEnabled` | `string` | read-write | - | `"DEFAULT"` |
| `TxChainCtrl` | `int32` | `writable`, `persistent` | range/len: `-1..255` | `-1` |
| `TxQueueLen` | `uint32` | read-write | - | `1000` |
| `UAPSDCapability` | `bool` | `read_only` | - | `true` |
| `UAPSDEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `UPBOKLE` | `uint32` | read-write | range/len: `0..1280` | `0` |
| `UpstreamAttenuation` | `int32` | read-write | - | `0` |
| `UpstreamCurrRate` | `uint32` | read-write | - | `0` |
| `UpstreamLineAttenuation` | `int32` | read-write | - | `0` |
| `UpstreamMaxRate` | `uint32` | read-write | - | `0` |
| `UpstreamNoiseMargin` | `int32` | read-write | - | `0` |
| `UpstreamPower` | `int32` | read-write | - | `0` |
| `Uptime` | `uint32` | `read_only`, `volatile` | - | `1349529` |
| `Username` | `string` | `writable`, `persistent` | - | `"58-2F-F7-34-59-80@internet"` |
| `VAPStatus` | `string` | `read_only` | - | `"Up"` |
| `VLANID` | `uint16` | `writable`, `persistent` | range/len: `0..4095` | `4095` |
| `VLANPriority` | `int8` | `writable`, `persistent` | range/len: `-1..7` | `-1` |
| `VPNInterface` | `string` | read-write | - | `""` |
| `VPNName` | `string` | read-write | - | `""` |
| `VPNPrivateIPAddress` | `string` | read-write | - | `""` |
| `VPNUsername` | `string` | read-write | - | `""` |
| `VendorName` | `string` | `writable`, `persistent` | - | `"_bcm"` |
| `VendorRadioName` | `string` | `writable`, `persistent` | - | `"wifi1"` |
| `WDSEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `WDS_Mode` | `bool` | `writable`, `persistent` | - | `true` |
| `WET_Mode` | `bool` | `writable`, `persistent` | - | `false` |
| `WMMCapability` | `bool` | `read_only` | - | `true` |
| `WMMEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `WPS_Enrollee_Mode` | `bool` | `writable`, `persistent` | - | `false` |
| `XTMPlugin` | `string` | `read_only` | - | `""` |

#### `NeMo.Intf.<IntfKey>.ApMonitorConfig` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.ApMonitorConfig`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `InfoEventBootDelay` | `uint32` | `writable`, `persistent` | - | `3600` |
| `InfoEventEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `InfoEventInterval` | `uint32` | `writable`, `persistent` | - | `86400` |

#### `NeMo.Intf.<IntfKey>.AssociatedDevice` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.AssociatedDevice`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Active` | `bool` | `read_only` | - | `false` |
| `ActiveNumberOfAffiliatedSta` | `uint32` | `read_only` | - | `0` |
| `AssociationSetupTime` | `uint32` | `read_only` | - | `0` |
| `AssociationStartTime` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `AssociationTime` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `AssociationType` | `string` | `read_only` | - | `"Default"` |
| `AuthenticationState` | `bool` | `read_only` | - | `false` |
| `AvgSignalStrengthByChain` | `int32` | `read_only`, `volatile` | range/len: `-200..0` | `0` |
| `Capabilities` | `string` | `read_only` | - | `""` |
| `ChargeableUserId` | `string` | read-write | - | `""` |
| `DevicePriority` | `int32` | read-write | - | `0` |
| `DeviceType` | `string` | read-write | - | `"Data"` |
| `DownlinkBandwidth` | `uint32` | `read_only`, `volatile` | - | `0` |
| `DownlinkMCS` | `uint32` | `read_only`, `volatile` | - | `0` |
| `DownlinkShortGuard` | `bool` | `read_only`, `volatile` | - | `false` |
| `EhtCapabilities` | `string` | `read_only` | - | `""` |
| `EncryptionMode` | `string` | `read_only` | - | `"Default"` |
| `FrequencyCapabilities` | `string` | `read_only` | - | `""` |
| `HeCapabilities` | `string` | `read_only` | - | `""` |
| `HtCapabilities` | `string` | `read_only` | - | `""` |
| `Inactive` | `uint32` | `read_only`, `volatile` | - | `0` |
| `LastDataDownlinkRate` | `uint32` | `read_only`, `volatile` | - | `0` |
| `LastDataUplinkRate` | `uint32` | `read_only`, `volatile` | - | `0` |
| `LinkBandwidth` | `string` | `read_only` | - | `"None"` |
| `MACAddress` | `string` | `read_only` | - | `""` |
| `MCSConsistencyFlags` | `string` | `read_only` | - | `""` |
| `MLOMode` | `string` | `read_only` | - | `""` |
| `MaxBandwidthSupported` | `string` | `read_only` | - | `"Unknown"` |
| `MaxDownlinkRateReached` | `uint32` | `read_only`, `volatile` | - | `0` |
| `MaxDownlinkRateSupported` | `uint32` | `read_only` | - | `0` |
| `MaxRxSpatialStreamsSupported` | `uint16` | `read_only` | - | `0` |
| `MaxTxSpatialStreamsSupported` | `uint16` | `read_only` | - | `0` |
| `MaxUplinkRateReached` | `uint32` | `read_only`, `volatile` | - | `0` |
| `MaxUplinkRateSupported` | `uint32` | `read_only` | - | `0` |
| `Mode` | `string` | `read_only` | - | `""` |
| `Noise` | `int32` | `read_only`, `volatile` | - | `0` |
| `NoiseByChain` | `string` | `read_only`, `volatile` | - | `""` |
| `OperatingStandard` | `string` | `read_only` | - | `"Unknown"` |
| `PairwiseAKM` | `string` | `read_only` | - | `""` |
| `PairwiseCipher` | `string` | `read_only` | - | `""` |
| `ProbeRssi` | `int32` | `read_only` | - | `0` |
| `ProbeTime` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `Retransmissions` | `uint32` | `read_only`, `volatile` | range/len: `0..100` | `0` |
| `RxBytes` | `uint64` | `read_only`, `volatile` | - | `0` |
| `RxErrors` | `uint32` | `read_only`, `volatile` | - | `0` |
| `RxFrameCount` | `uint32` | `read_only`, `volatile` | - | `0` |
| `RxMulticastPacketCount` | `uint32` | `read_only`, `volatile` | - | `0` |
| `RxPacketCount` | `uint32` | `read_only`, `volatile` | - | `0` |
| `RxSupportedHe160MCS` | `string` | `read_only` | - | `""` |
| `RxSupportedHe80x80MCS` | `string` | `read_only` | - | `""` |
| `RxSupportedHeMCS` | `string` | `read_only` | - | `""` |
| `RxSupportedVhtMCS` | `string` | `read_only` | - | `""` |
| `RxUnicastPacketCount` | `uint32` | `read_only`, `volatile` | - | `0` |
| `Rx_Retransmissions` | `uint32` | `read_only`, `volatile` | - | `0` |
| `Rx_RetransmissionsFailed` | `uint32` | `read_only`, `volatile` | - | `0` |
| `SecurityModeEnabled` | `string` | `read_only` | - | `"None"` |
| `SignalNoiseRatio` | `int32` | `read_only`, `volatile` | - | `0` |
| `SignalStrength` | `int32` | `read_only`, `volatile` | range/len: `-200..0` | `0` |
| `SignalStrengthByChain` | `string` | `read_only`, `volatile` | - | `""` |
| `SignalStrengthHistory` | `string` | `read_only`, `volatile` | - | `""` |
| `SupportedHtMCS` | `string` | `read_only` | - | `""` |
| `SupportedMCS` | `string` | `read_only` | - | `""` |
| `TxBytes` | `uint64` | `read_only`, `volatile` | - | `0` |
| `TxErrors` | `uint32` | `read_only`, `volatile` | - | `0` |
| `TxFrameCount` | `uint32` | `read_only`, `volatile` | - | `0` |
| `TxMulticastPacketCount` | `uint32` | `read_only`, `volatile` | - | `0` |
| `TxPacketCount` | `uint32` | `read_only`, `volatile` | - | `0` |
| `TxSupportedHe160MCS` | `string` | `read_only` | - | `""` |
| `TxSupportedHe80x80MCS` | `string` | `read_only` | - | `""` |
| `TxSupportedHeMCS` | `string` | `read_only` | - | `""` |
| `TxSupportedVhtMCS` | `string` | `read_only` | - | `""` |
| `TxUnicastPacketCount` | `uint32` | `read_only`, `volatile` | - | `0` |
| `Tx_Retransmissions` | `uint32` | `read_only`, `volatile` | - | `0` |
| `Tx_RetransmissionsFailed` | `uint32` | `read_only`, `volatile` | - | `0` |
| `UNIIBandsCapabilities` | `string` | `read_only` | - | `""` |
| `UplinkBandwidth` | `uint32` | `read_only`, `volatile` | - | `0` |
| `UplinkMCS` | `uint32` | `read_only`, `volatile` | - | `0` |
| `UplinkShortGuard` | `bool` | `read_only`, `volatile` | - | `false` |
| `VendorCapabilities` | `string` | `read_only` | - | `""` |
| `VendorOUI` | `string` | `read_only` | - | `""` |
| `VhtCapabilities` | `string` | `read_only` | - | `""` |
| `WdsInterfaceName` | `string` | `read_only` | - | `""` |

#### `NeMo.Intf.<IntfKey>.AssociatedDevice.<AssociatedDeviceKey>` (Instances seen: `2`, Example: `NeMo.Intf.vap2g0priv.AssociatedDevice.02:00:00:00:03:06`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Active` | `bool` | `read_only` | - | `true` |
| `ActiveNumberOfAffiliatedSta` | `uint32` | `read_only` | - | `0` |
| `AssociationSetupTime` | `uint32` | `read_only` | - | `988275` |
| `AssociationStartTime` | `date_time` | `read_only` | - | `"2026-10-28T00:00:29.502549Z"` |
| `AssociationTime` | `date_time` | `read_only` | - | `"2026-10-28T00:00:30.490833Z"` |
| `AssociationType` | `string` | `read_only` | - | `"Assoc"` |
| `AuthenticationState` | `bool` | `read_only` | - | `true` |
| `AvgSignalStrengthByChain` | `int32` | `read_only`, `volatile` | range/len: `-200..0` | `-94` |
| `Capabilities` | `string` | `read_only` | - | `"RRM,BTM,QOS_MAP"` |
| `ChargeableUserId` | `string` | read-write | - | `""` |
| `DevicePriority` | `int32` | read-write | - | `1` |
| `DeviceType` | `string` | read-write | - | `"Data"` |
| `DownlinkBandwidth` | `uint32` | `read_only`, `volatile` | - | `1` |
| `DownlinkMCS` | `uint32` | `read_only`, `volatile` | - | `7` |
| `DownlinkShortGuard` | `bool` | `read_only`, `volatile` | - | `false` |
| `EhtCapabilities` | `string` | `read_only` | - | `""` |
| `EncryptionMode` | `string` | `read_only` | - | `"AES"` |
| `FrequencyCapabilities` | `string` | `read_only` | - | `"2.4GHz"` |
| `HeCapabilities` | `string` | `read_only` | - | `"SU-BFR,SU&MU-BFE"` |
| `HtCapabilities` | `string` | `read_only` | - | `"40MHz,SGI20,SGI40"` |
| `Inactive` | `uint32` | `read_only`, `volatile` | - | `4` |
| `LastDataDownlinkRate` | `uint32` | `read_only`, `volatile` | - | `6500` |
| `LastDataUplinkRate` | `uint32` | `read_only`, `volatile` | - | `9000` |
| `LinkBandwidth` | `string` | `read_only` | - | `"20MHz"` |
| `MACAddress` | `string` | `read_only` | - | `"02:00:00:00:03:06"` |
| `MCSConsistencyFlags` | `string` | `read_only` | - | `""` |
| `MLOMode` | `string` | `read_only` | - | `""` |
| `MaxBandwidthSupported` | `string` | `read_only` | - | `"Unknown"` |
| `MaxDownlinkRateReached` | `uint32` | `read_only`, `volatile` | - | `65000` |
| `MaxDownlinkRateSupported` | `uint32` | `read_only` | - | `65000` |
| `MaxRxSpatialStreamsSupported` | `uint16` | `read_only` | - | `2` |
| `MaxTxSpatialStreamsSupported` | `uint16` | `read_only` | - | `2` |
| `MaxUplinkRateReached` | `uint32` | `read_only`, `volatile` | - | `18000` |
| `MaxUplinkRateSupported` | `uint32` | `read_only` | - | `65000` |
| `Mode` | `string` | `read_only` | - | `"bgn"` |
| `Noise` | `int32` | `read_only`, `volatile` | - | `-97` |
| `NoiseByChain` | `string` | `read_only`, `volatile` | - | `"-98,-97"` |
| `OperatingStandard` | `string` | `read_only` | - | `"n"` |
| `PairwiseAKM` | `string` | `read_only` | - | `""` |
| `PairwiseCipher` | `string` | `read_only` | - | `""` |
| `ProbeRssi` | `int32` | `read_only` | - | `-95` |
| `ProbeTime` | `date_time` | `read_only` | - | `"2026-10-28T00:00:27.996637Z"` |
| `Retransmissions` | `uint32` | `read_only`, `volatile` | range/len: `0..100` | `0` |
| `RxBytes` | `uint64` | `read_only`, `volatile` | - | `200015` |
| `RxErrors` | `uint32` | `read_only`, `volatile` | - | `0` |
| `RxFrameCount` | `uint32` | `read_only`, `volatile` | - | `0` |
| `RxMulticastPacketCount` | `uint32` | `read_only`, `volatile` | - | `206` |
| `RxPacketCount` | `uint32` | `read_only`, `volatile` | - | `2186` |
| `RxSupportedHe160MCS` | `string` | `read_only` | - | `"11,11"` |
| `RxSupportedHe80x80MCS` | `string` | `read_only` | - | `""` |
| `RxSupportedHeMCS` | `string` | `read_only` | - | `"11,11"` |
| `RxSupportedVhtMCS` | `string` | `read_only` | - | `"9,9"` |
| `RxUnicastPacketCount` | `uint32` | `read_only`, `volatile` | - | `1980` |
| `Rx_Retransmissions` | `uint32` | `read_only`, `volatile` | - | `1370` |
| `Rx_RetransmissionsFailed` | `uint32` | `read_only`, `volatile` | - | `0` |
| `SecurityModeEnabled` | `string` | `read_only` | - | `"WPA2-Personal"` |
| `SignalNoiseRatio` | `int32` | `read_only`, `volatile` | - | `5` |
| `SignalStrength` | `int32` | `read_only`, `volatile` | range/len: `-200..0` | `-92` |
| `SignalStrengthByChain` | `string` | `read_only`, `volatile` | - | `"-98.0,-92.0"` |
| `SignalStrengthHistory` | `string` | `read_only`, `volatile` | - | `"-94,-91,-92,-92"` |
| `SupportedHtMCS` | `string` | `read_only` | - | `"0,1,2,3,4,5,6,7"` |
| `SupportedMCS` | `string` | `read_only` | - | `""` |
| `TxBytes` | `uint64` | `read_only`, `volatile` | - | `252616` |
| `TxErrors` | `uint32` | `read_only`, `volatile` | - | `374` |
| `TxFrameCount` | `uint32` | `read_only`, `volatile` | - | `578` |
| `TxMulticastPacketCount` | `uint32` | `read_only`, `volatile` | - | `1805` |
| `TxPacketCount` | `uint32` | `read_only`, `volatile` | - | `2102` |
| `TxSupportedHe160MCS` | `string` | `read_only` | - | `"11,11"` |
| `TxSupportedHe80x80MCS` | `string` | `read_only` | - | `""` |
| `TxSupportedHeMCS` | `string` | `read_only` | - | `"11,11"` |
| `TxSupportedVhtMCS` | `string` | `read_only` | - | `"9,9"` |
| `TxUnicastPacketCount` | `uint32` | `read_only`, `volatile` | - | `297` |
| `Tx_Retransmissions` | `uint32` | `read_only`, `volatile` | - | `4167` |
| `Tx_RetransmissionsFailed` | `uint32` | `read_only`, `volatile` | - | `374` |
| `UNIIBandsCapabilities` | `string` | `read_only` | - | `""` |
| `UplinkBandwidth` | `uint32` | `read_only`, `volatile` | - | `1` |
| `UplinkMCS` | `uint32` | `read_only`, `volatile` | - | `4` |
| `UplinkShortGuard` | `bool` | `read_only`, `volatile` | - | `false` |
| `VendorCapabilities` | `string` | `read_only` | - | `""` |
| `VendorOUI` | `string` | `read_only` | - | `"00:50:F2"` |
| `VhtCapabilities` | `string` | `read_only` | - | `"SGI80,SGI160,SU-BFR,SU-BFE,MU-BFE"` |
| `WdsInterfaceName` | `string` | `read_only` | - | `""` |

#### `NeMo.Intf.<IntfKey>.AssociatedDevice.<AssociatedDeviceKey>.AffiliatedSta` (Instances seen: `2`, Example: `NeMo.Intf.vap2g0priv.AssociatedDevice.02:00:00:00:03:06.AffiliatedSta`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `APName` | `string` | `read_only` | - | `""` |
| `Active` | `bool` | `read_only` | - | `false` |
| `BSSID` | `string` | `read_only` | - | `""` |
| `BytesReceived` | `uint64` | `read_only`, `volatile` | - | `0` |
| `BytesSent` | `uint64` | `read_only`, `volatile` | - | `0` |
| `DownlinkRateSpec` | `string` | `read_only`, `volatile` | - | `""` |
| `ErrorsSent` | `uint32` | `read_only`, `volatile` | - | `0` |
| `FrequencyBand` | `string` | `read_only` | - | `""` |
| `LastDataDownlinkRate` | `uint32` | `read_only`, `volatile` | - | `0` |
| `LastDataUplinkRate` | `uint32` | `read_only`, `volatile` | - | `0` |
| `LinkID` | `uint32` | `read_only` | - | `0` |
| `MACAddress` | `string` | `read_only` | - | `""` |
| `PacketsReceived` | `uint32` | `read_only`, `volatile` | - | `0` |
| `PacketsSent` | `uint32` | `read_only`, `volatile` | - | `0` |
| `SignalStrength` | `int32` | `read_only`, `volatile` | - | `0` |
| `UplinkRateSpec` | `string` | `read_only`, `volatile` | - | `""` |

#### `NeMo.Intf.<IntfKey>.AssociatedDevice.<AssociatedDeviceKey>.ProbeReqCaps` (Instances seen: `2`, Example: `NeMo.Intf.vap2g0priv.AssociatedDevice.02:00:00:00:03:06.ProbeReqCaps`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `EncryptionMode` | `string` | `read_only` | - | `"Default"` |
| `FrequencyCapabilities` | `string` | `read_only` | - | `""` |
| `HeCapabilities` | `string` | `read_only` | - | `""` |
| `HtCapabilities` | `string` | `read_only` | - | `"40MHz,SGI20,SGI40"` |
| `LinkBandwidth` | `string` | `read_only` | - | `"None"` |
| `SecurityModeEnabled` | `string` | `read_only` | - | `"None"` |
| `SupportedMCS` | `string` | `read_only` | - | `""` |
| `VendorOUI` | `string` | `read_only` | - | `"00:50:F2,50:6F:9A,8C:FD:F0"` |
| `VhtCapabilities` | `string` | `read_only` | - | `"SGI80,SGI160,SU-BFR,SU-BFE,MU-BFE"` |

#### `NeMo.Intf.<IntfKey>.AssociatedDevice.AffiliatedSta` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.AssociatedDevice.AffiliatedSta`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `APName` | `string` | `read_only` | - | `""` |
| `Active` | `bool` | `read_only` | - | `false` |
| `BSSID` | `string` | `read_only` | - | `""` |
| `BytesReceived` | `uint64` | `read_only`, `volatile` | - | `0` |
| `BytesSent` | `uint64` | `read_only`, `volatile` | - | `0` |
| `DownlinkRateSpec` | `string` | `read_only`, `volatile` | - | `""` |
| `ErrorsSent` | `uint32` | `read_only`, `volatile` | - | `0` |
| `FrequencyBand` | `string` | `read_only` | - | `""` |
| `LastDataDownlinkRate` | `uint32` | `read_only`, `volatile` | - | `0` |
| `LastDataUplinkRate` | `uint32` | `read_only`, `volatile` | - | `0` |
| `LinkID` | `uint32` | `read_only` | - | `0` |
| `MACAddress` | `string` | `read_only` | - | `""` |
| `PacketsReceived` | `uint32` | `read_only`, `volatile` | - | `0` |
| `PacketsSent` | `uint32` | `read_only`, `volatile` | - | `0` |
| `SignalStrength` | `int32` | `read_only`, `volatile` | - | `0` |
| `UplinkRateSpec` | `string` | `read_only`, `volatile` | - | `""` |

#### `NeMo.Intf.<IntfKey>.AssociatedDevice.ProbeReqCaps` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.AssociatedDevice.ProbeReqCaps`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `EncryptionMode` | `string` | `read_only` | - | `"Default"` |
| `FrequencyCapabilities` | `string` | `read_only` | - | `""` |
| `HeCapabilities` | `string` | `read_only` | - | `""` |
| `HtCapabilities` | `string` | `read_only` | - | `""` |
| `LinkBandwidth` | `string` | `read_only` | - | `"None"` |
| `SecurityModeEnabled` | `string` | `read_only` | - | `"None"` |
| `SupportedMCS` | `string` | `read_only` | - | `""` |
| `VendorOUI` | `string` | `read_only` | - | `""` |
| `VhtCapabilities` | `string` | `read_only` | - | `""` |

#### `NeMo.Intf.<IntfKey>.AssociationCount` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.AssociationCount`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Disconnect` | `uint32` | `read_only` | - | `313` |
| `Fail` | `uint32` | `read_only` | - | `260` |
| `FailSecurity` | `uint32` | `read_only` | - | `0` |
| `FastReconnects` | `uint32` | `read_only` | - | `127` |
| `ResetCounters` | `bool` | read-write | - | `false` |
| `Success` | `uint32` | `read_only` | - | `276` |

#### `NeMo.Intf.<IntfKey>.AssociationCount.FastReconnectTypes` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.AssociationCount.FastReconnectTypes`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Count` | `uint32` | `read_only` | - | `0` |
| `Type` | `string` | `read_only` | - | `""` |

#### `NeMo.Intf.<IntfKey>.AssociationCount.FastReconnectTypes.<FastReconnectTypesKey>` (Instances seen: `32`, Example: `NeMo.Intf.vap2g0priv.AssociationCount.FastReconnectTypes.Default`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Count` | `uint32` | `read_only` | - | `56` |
| `Type` | `string` | `read_only` | - | `"Default"` |

#### `NeMo.Intf.<IntfKey>.BackgroundScanner` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.BackgroundScanner`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AveragingFactor` | `uint32` | `writable`, `persistent` | - | `300` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `ScanInterval` | `uint32` | `writable`, `persistent` | - | `300` |

#### `NeMo.Intf.<IntfKey>.ChannelMgt` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.ChannelMgt`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ACSVendorEnabled` | `bool` | `writable`, `persistent` | - | `false` |
| `ACSVendorSupported` | `bool` | `read_only` | - | `false` |
| `CSAEnabled` | `int32` | `writable`, `persistent` | range/len: `-1..1` | `1` |
| `ChangeLogSize` | `uint32` | `writable`, `persistent` | - | `10` |
| `ChanspecShowing` | `string` | `read_only` | - | `"Sync"` |
| `ClearedDfsChannels` | `string` | `read_only` | - | `"52,56,60,64,100,104,108,112,116,120,128"` |
| `RadarTriggeredDfsChannels` | `string` | `read_only` | - | `"124"` |
| `RadioStatus` | `string` | `read_only` | - | `"Up"` |
| `Status` | `bool` | `read_only` | - | `true` |

#### `NeMo.Intf.<IntfKey>.ChannelMgt.Band` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.ChannelMgt.Band`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Availability` | `uint32` | `read_only` | - | `0` |
| `Bandwidth` | `string` | `read_only` | - | `"Auto"` |
| `Bonus` | `uint32` | `read_only` | - | `0` |
| `Channel` | `uint32` | `read_only` | - | `0` |
| `DfsCount` | `uint32` | `read_only` | - | `0` |
| `IsCurrent` | `bool` | `read_only` | - | `false` |
| `Noise` | `int32` | `read_only` | - | `0` |
| `NrAccessPoints` | `uint32` | `read_only` | - | `0` |
| `NrAdjacentAccessPoints` | `uint32` | `read_only` | - | `0` |
| `Score` | `int32` | `read_only` | - | `0` |
| `State` | `string` | `read_only` | - | `"OK"` |

#### `NeMo.Intf.<IntfKey>.ChannelMgt.Band.<BandKey>` (Instances seen: `9`, Example: `NeMo.Intf.rad2g0.ChannelMgt.Band.1_20`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Availability` | `uint32` | `read_only` | - | `78` |
| `Bandwidth` | `string` | `read_only` | - | `"20MHz"` |
| `Bonus` | `uint32` | `read_only` | - | `0` |
| `Channel` | `uint32` | `read_only` | - | `1` |
| `DfsCount` | `uint32` | `read_only` | - | `0` |
| `IsCurrent` | `bool` | `read_only` | - | `true` |
| `Noise` | `int32` | `read_only` | - | `-96` |
| `NrAccessPoints` | `uint32` | `read_only` | - | `5` |
| `NrAdjacentAccessPoints` | `uint32` | `read_only` | - | `4` |
| `Score` | `int32` | `read_only` | - | `-28` |
| `State` | `string` | `read_only` | - | `"OK"` |

#### `NeMo.Intf.<IntfKey>.ChannelMgt.BgDfs` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.ChannelMgt.BgDfs`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AllowProvider` | `bool` | `writable`, `persistent` | - | `true` |
| `Available` | `bool` | `read_only` | - | `true` |
| `Bandwidth` | `string` | `read_only` | - | `"Auto"` |
| `BgDfsBlocked` | `bool` | `read_only` | - | `false` |
| `BgDfsBlockedBy` | `string` | `read_only` | - | `""` |
| `Channel` | `int32` | `read_only` | - | `0` |
| `NrClearFailOther` | `uint32` | `read_only` | - | `0` |
| `NrClearFailOtherExt` | `uint32` | `read_only` | - | `0` |
| `NrClearFailRadar` | `uint32` | `read_only` | - | `87` |
| `NrClearFailRadarExt` | `uint32` | `read_only` | - | `0` |
| `NrClearSuccess` | `uint32` | `read_only` | - | `35` |
| `NrClearSuccessExt` | `uint32` | `read_only` | - | `0` |
| `PreclearEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `Status` | `string` | `read_only` | - | `"Off"` |

#### `NeMo.Intf.<IntfKey>.ChannelMgt.ChannelChanges` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.ChannelMgt.ChannelChanges`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ChannelChangeReason` | `string` | `read_only` | - | `""` |
| `ChannelChangeReasonExt` | `string` | `read_only` | - | `""` |
| `NewBandwidth` | `string` | `read_only` | - | `""` |
| `NewChannel` | `uint32` | `read_only` | - | `0` |
| `NrSta` | `uint16` | `read_only` | - | `0` |
| `NrVideoSta` | `uint16` | `read_only` | - | `0` |
| `OldBandwidth` | `string` | `read_only` | - | `""` |
| `OldChannel` | `uint32` | `read_only` | - | `0` |
| `PrioTrafficLevel` | `uint8` | `read_only` | - | `0` |
| `TargetBandwidth` | `string` | `read_only` | - | `""` |
| `TargetChangeTime` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `TargetChannel` | `uint32` | `read_only` | - | `0` |
| `TimeStamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `TrafficLevel` | `uint8` | `read_only` | - | `0` |

#### `NeMo.Intf.<IntfKey>.ChannelMgt.ChannelChanges.<ChannelChangesKey>` (Instances seen: `19`, Example: `NeMo.Intf.rad2g0.ChannelMgt.ChannelChanges.1`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ChannelChangeReason` | `string` | `read_only` | - | `"INITIAL"` |
| `ChannelChangeReasonExt` | `string` | `read_only` | - | `""` |
| `NewBandwidth` | `string` | `read_only` | - | `"20MHz"` |
| `NewChannel` | `uint32` | `read_only` | - | `1` |
| `NrSta` | `uint16` | `read_only` | - | `65535` |
| `NrVideoSta` | `uint16` | `read_only` | - | `0` |
| `OldBandwidth` | `string` | `read_only` | - | `"Auto"` |
| `OldChannel` | `uint32` | `read_only` | - | `1` |
| `PrioTrafficLevel` | `uint8` | `read_only` | - | `15` |
| `TargetBandwidth` | `string` | `read_only` | - | `"Auto"` |
| `TargetChangeTime` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `TargetChannel` | `uint32` | `read_only` | - | `11` |
| `TimeStamp` | `date_time` | `read_only` | - | `"2026-07-24T13:49:43Z"` |
| `TrafficLevel` | `uint8` | `read_only` | - | `15` |

#### `NeMo.Intf.<IntfKey>.ChannelMgt.ChannelSelectConfig` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.ChannelMgt.ChannelSelectConfig`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AddCurrBonusAtBoot` | `string` | `writable`, `persistent` | - | `"DFS_ONLY"` |
| `AlignChannelSwitchMode` | `string` | `writable`, `persistent` | - | `"NO_STA"` |
| `Band160OnlyWhenCleared` | `bool` | `writable`, `persistent` | - | `true` |
| `BandDataValidityPeriod` | `int32` | `writable`, `persistent` | - | `-1` |
| `BandwidthDowngradeEnable` | `bool` | `writable`, `persistent` | - | `false` |
| `BannedChannelList` | `string` | `writable`, `persistent` | - | `""` |
| `BannedChanspecList` | `string` | `writable`, `persistent` | - | `""` |
| `BonusDecayFactor` | `int32` | `writable`, `persistent` | range/len: `0..99` | `90` |
| `BootChannel` | `int32` | `writable`, `persistent` | - | `-1` |
| `ChanSpecBonusList` | `string` | `writable`, `persistent` | - | `""` |
| `ChannelBonusList` | `string` | `writable`, `persistent` | - | `""` |
| `DecayFactor` | `int32` | `writable`, `persistent` | range/len: `0..99` | `90` |
| `DfsDoneTriggerProtection` | `uint32` | `writable`, `persistent` | - | `4` |
| `DynamicChannelSelection` | `bool` | `writable`, `persistent` | - | `false` |
| `EnableDFSChannels` | `bool` | `writable`, `persistent` | - | `true` |
| `EnableLongWaitChannels` | `bool` | `writable`, `persistent` | - | `false` |
| `FarStaRssiThreshold` | `int32` | `writable`, `persistent` | - | `-78` |
| `InterferenceThreshold` | `int32` | `writable`, `persistent` | - | `50` |
| `LongWaitAsComplement` | `bool` | `writable`, `persistent` | - | `true` |
| `LongWaitOnlyWhenCleared` | `bool` | `writable`, `persistent` | - | `false` |
| `MaxNrDelaysNormalTraffic` | `int32` | `writable`, `persistent` | - | `12` |
| `MaxNrDelaysPrioTraffic` | `int32` | `writable`, `persistent` | - | `288` |
| `MaxScanDelayTime` | `uint32` | `writable`, `persistent` | - | `604800` |
| `MoveUpEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `MoveUpSwitchMode` | `string` | `writable`, `persistent` | - | `"STA_SEAMLESS"` |
| `NoiseThreshold` | `int32` | `writable`, `persistent` | - | `-80` |
| `NrMeasurements` | `uint32` | `writable`, `persistent` | range/len: `1..` | `4` |
| `ObssCoexFallbackEnable` | `bool` | `writable`, `persistent` | - | `false` |
| `ObssCoexFallbackTimeout` | `uint32` | `writable`, `persistent` | - | `600` |
| `OnlyScanRelevantChannels` | `bool` | `writable`, `persistent` | - | `true` |
| `PerformPreclear` | `bool` | `writable`, `persistent` | - | `true` |
| `PreclearNormalMaxBusyLevel` | `uint32` | `writable`, `persistent` | - | `8` |
| `PreclearPrioMaxBusyLevel` | `uint32` | `writable`, `persistent` | - | `6` |
| `PreferredChannels` | `bool` | `writable`, `persistent` | - | `true` |
| `RelevantApRssiThreshold` | `int32` | `writable`, `persistent` | - | `-110` |
| `RequireLikelyTargetChannel` | `bool` | `writable`, `persistent` | - | `true` |
| `RequireMaxCycle` | `bool` | `writable`, `persistent` | - | `true` |
| `ScanDelayWhenBusy` | `uint32` | `writable`, `persistent` | - | `300` |
| `StaActiveMode` | `string` | `writable`, `persistent` | - | `"TrafficBusy"` |
| `SwitchDelayNoSta` | `int32` | `writable`, `persistent` | - | `0` |
| `SwitchDelaySta` | `int32` | `writable`, `persistent` | - | `3600` |
| `SwitchDelayVideo` | `int32` | `writable`, `persistent` | - | `14400` |
| `SwitchModeNoSta` | `string` | `writable`, `persistent` | - | `"ALWAYS"` |
| `SwitchModeSilent` | `string` | `writable`, `persistent` | - | `"SEAMLESS"` |
| `SwitchModeSta` | `string` | `writable`, `persistent` | - | `"SEAMLESS"` |
| `SwitchModeVideo` | `string` | `writable`, `persistent` | - | `"S_DFS_R"` |
| `TimeBetweenScans` | `uint32` | `writable`, `persistent` | - | `300` |
| `TimeBetweenUpdates` | `int32` | `writable`, `persistent` | range/len: `0..` | `0` |
| `TxOpScanLimit` | `int32` | `writable`, `persistent` | - | `15` |
| `UsageScanLimit` | `int32` | `writable`, `persistent` | - | `100` |

#### `NeMo.Intf.<IntfKey>.ChannelMgt.ChannelSelectParams` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.ChannelMgt.ChannelSelectParams`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AdjacentApMaxPenalty` | `int32` | `writable`, `persistent` | - | `30` |
| `AdjacentApPenalty` | `int32` | `writable`, `persistent` | - | `10` |
| `ApCountMaxPenalty` | `int32` | `writable`, `persistent` | - | `100` |
| `ApCountPenalty` | `int32` | `writable`, `persistent` | - | `15` |
| `AvailCheckCutoff` | `int32` | `writable`, `persistent` | - | `50` |
| `AvailCheckMaxPenalty` | `int32` | `writable`, `persistent` | - | `100` |
| `AvailCheckMinPenalty` | `int32` | `writable`, `persistent` | - | `1` |
| `AvailabilityWeight` | `int32` | `writable`, `persistent` | - | `400` |
| `BandwidthDowngradePenalty` | `uint32` | `writable`, `persistent` | - | `75` |
| `BwBonus` | `uint32` | `writable`, `persistent` | - | `40` |
| `ChannelIssuesMaxPenalty` | `int32` | `writable`, `persistent` | - | `100` |
| `ChannelIssuesPenalty` | `int32` | `writable`, `persistent` | - | `10` |
| `ChannelIssuesThreshold` | `int32` | `writable`, `persistent` | - | `5` |
| `ChannelIssuesTriggerCooldown` | `int32` | `writable`, `persistent` | - | `1800` |
| `ChannelIssuesTriggerThreshold` | `int32` | `writable`, `persistent` | - | `5` |
| `CurrBonusStaConnected` | `int32` | `writable`, `persistent` | - | `50` |
| `DfsClearPenalty` | `int32` | `writable`, `persistent` | - | `10` |
| `DfsTriggerMaxPenalty` | `int32` | `writable`, `persistent` | - | `100` |
| `DfsTriggerPenalty` | `int32` | `writable`, `persistent` | - | `10` |
| `DfsWeight` | `int32` | `writable`, `persistent` | - | `20` |
| `HighPowerWeight` | `int32` | `writable`, `persistent` | - | `80` |
| `InterferenceCostDivider` | `uint32` | `writable`, `persistent` | - | `5000` |
| `InterferenceMaxPenalty` | `uint32` | `writable`, `persistent` | - | `50` |
| `InterferenceSNRLevelCost` | `uint32` | `writable`, `persistent` | - | `1` |
| `InterferenceUtilizationCost` | `uint32` | `writable`, `persistent` | - | `10` |
| `LongWaitPenalty` | `int32` | `writable`, `persistent` | - | `40` |
| `LowPowerPenaltyOnFarSta` | `int32` | `writable`, `persistent` | - | `10` |
| `MaxNoiseBonus` | `int32` | `writable`, `persistent` | - | `400` |
| `MinAvailabilityWeight` | `int32` | `writable`, `persistent` | - | `400` |
| `MoveUpThresholdNoSta` | `uint32` | `writable`, `persistent` | - | `0` |
| `MoveUpThresholdSta` | `uint32` | `writable`, `persistent` | - | `20` |
| `MoveUpThresholdVid` | `uint32` | `writable`, `persistent` | - | `70` |
| `NoiseBonus` | `int32` | `writable`, `persistent` | - | `1` |
| `ObssCoexFallbackApsThreshold` | `uint16` | `writable`, `persistent` | - | `1` |
| `PrimaryAvailabilityWeight` | `int32` | `writable`, `persistent` | - | `200` |
| `PrimaryNoiseBonus` | `int32` | `writable`, `persistent` | - | `200` |
| `WeightDifference` | `int32` | `writable`, `persistent` | - | `25` |

#### `NeMo.Intf.<IntfKey>.ChannelMgt.CurrentChanspec` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.ChannelMgt.CurrentChanspec`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Bandwidth` | `string` | `read_only` | - | `"20MHz"` |
| `Channel` | `uint16` | `read_only` | - | `11` |
| `Frequency` | `string` | `read_only` | - | `"2.4GHz"` |
| `LastChangeTime` | `date_time` | `read_only` | - | `"2026-10-27T01:03:38Z"` |
| `Reason` | `string` | `read_only` | - | `"CSM"` |
| `ReasonExt` | `string` | `read_only` | - | `""` |

#### `NeMo.Intf.<IntfKey>.ChannelMgt.Stats` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.ChannelMgt.Stats`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BlockedChannelChanges` | `uint32` | `read_only` | - | `0` |
| `ChannelChanges` | `uint32` | `read_only` | - | `0` |
| `ChannelChangesNoSta` | `uint32` | `read_only` | - | `0` |
| `ChannelChangesSta` | `uint32` | `read_only` | - | `0` |
| `ChannelChangesVideo` | `uint32` | `read_only` | - | `0` |
| `CycleScan` | `uint32` | `read_only` | - | `0` |
| `CycleSkipEvaluations` | `uint32` | `read_only` | - | `0` |
| `CycleSkipScans` | `uint32` | `read_only` | - | `0` |
| `Evaluations` | `uint32` | `read_only` | - | `0` |
| `InitScan` | `uint32` | `read_only` | - | `0` |
| `InitScanAborts` | `uint32` | `read_only` | - | `0` |
| `LastChange` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `LastChannelIssueTrigger` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `LastScan` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `ManualScan` | `uint32` | `read_only` | - | `0` |
| `ScanAborts` | `uint32` | `read_only` | - | `0` |
| `ScanFailures` | `uint32` | `read_only` | - | `0` |
| `ScanStarts` | `uint32` | `read_only` | - | `0` |
| `TriggeredScans` | `uint32` | `read_only` | - | `0` |

#### `NeMo.Intf.<IntfKey>.ChannelMgt.TargetChanspec` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.ChannelMgt.TargetChanspec`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Bandwidth` | `string` | `read_only` | - | `"20MHz"` |
| `Channel` | `uint16` | `read_only` | - | `11` |
| `Frequency` | `string` | `read_only` | - | `"2.4GHz"` |
| `LastChangeTime` | `date_time` | `read_only` | - | `"2026-10-27T01:03:38Z"` |
| `Reason` | `string` | `read_only` | - | `"CSM"` |
| `ReasonExt` | `string` | `read_only` | - | `""` |

#### `NeMo.Intf.<IntfKey>.DFS` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.DFS`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `EventLogLimit` | `uint8` | `writable`, `persistent` | range/len: `0..20` | `4` |
| `FileLogLimit` | `uint8` | `writable`, `persistent` | range/len: `0..20` | `4` |

#### `NeMo.Intf.<IntfKey>.DFS.Event` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.DFS.Event`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Bandwidth` | `string` | `read_only` | - | `"Auto"` |
| `Channel` | `uint32` | `read_only` | - | `0` |
| `RadarIndex` | `uint8` | `read_only` | - | `0` |
| `RadarZone` | `string` | `read_only` | - | `"NONE"` |
| `TimeStamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |

#### `NeMo.Intf.<IntfKey>.DFS.Event.<EventKey>` (Instances seen: `4`, Example: `NeMo.Intf.rad5g0.DFS.Event.31`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Bandwidth` | `string` | `read_only` | - | `"160MHz"` |
| `Channel` | `uint32` | `read_only` | - | `100` |
| `RadarIndex` | `uint8` | `read_only` | - | `2` |
| `RadarZone` | `string` | `read_only` | - | `"ETSI"` |
| `TimeStamp` | `date_time` | `read_only` | - | `"2026-10-26T07:19:10Z"` |

#### `NeMo.Intf.<IntfKey>.DriverConfig` (Instances seen: `10`, Example: `NeMo.Intf.rad2g0.DriverConfig`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Ampdu` | `int32` | `writable`, `persistent` | - | `-1` |
| `Amsdu` | `int32` | `writable`, `persistent` | - | `-1` |
| `BroadcastMaxBwCapability` | `int32` | `writable`, `persistent` | - | `-1` |
| `BssMaxIdlePeriod` | `int32` | `writable`, `persistent` | range/len: `-1..65535` | `-1` |
| `FragmentationThreshold` | `int32` | `writable`, `persistent` | - | `-1` |
| `RadioDownIfUnused` | `bool` | `writable`, `persistent` | - | `false` |
| `RtsThreshold` | `int32` | `writable`, `persistent` | - | `-1` |
| `TPCMode` | `string` | `writable`, `persistent` | - | `"Auto"` |
| `TxBeamforming` | `int32` | `writable`, `persistent` | - | `-1` |
| `TxBurst` | `int32` | `writable`, `persistent` | - | `-1` |
| `VhtOmnEnabled` | `int32` | `writable`, `persistent` | - | `-1` |

#### `NeMo.Intf.<IntfKey>.DriverStatus` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.DriverStatus`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DriverEnable` | `bool` | `read_only` | - | `true` |
| `NrActiveRxAntenna` | `int32` | `read_only` | - | `2` |
| `NrActiveTxAntenna` | `int32` | `read_only` | - | `2` |
| `NrRxAntenna` | `int32` | `read_only` | - | `2` |
| `NrTxAntenna` | `int32` | `read_only` | - | `2` |

#### `NeMo.Intf.<IntfKey>.ErrorToggleConfig` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.ErrorToggleConfig`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `MaxNrToggles` | `uint32` | `writable`, `persistent` | - | `4` |
| `ToggleDelay` | `uint32` | `writable`, `persistent` | - | `3600` |

#### `NeMo.Intf.<IntfKey>.ErrorToggleStats` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.ErrorToggleStats`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `LastToggleExecuted` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `LastToggleReason` | `string` | `read_only` | - | `""` |
| `NrTogglesExecuted` | `uint32` | `read_only` | - | `0` |
| `NrTogglesRequested` | `uint32` | `read_only` | - | `0` |

#### `NeMo.Intf.<IntfKey>.EventCounter` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.EventCounter`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Info` | `string` | `read_only` | - | `""` |
| `Key` | `string` | `read_only` | - | `""` |
| `LastOccurrence` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `Value` | `int32` | `read_only` | - | `0` |

#### `NeMo.Intf.<IntfKey>.EventCounter.<EventCounterKey>` (Instances seen: `26`, Example: `NeMo.Intf.rad2g0.EventCounter.FsmCommit`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Info` | `string` | `read_only` | - | `"0xffffffff 0x00000001 / 0x00000000 0x00000000"` |
| `Key` | `string` | `read_only` | - | `"FsmCommit"` |
| `LastOccurrence` | `date_time` | `read_only` | - | `"2026-10-12T10:19:45Z"` |
| `Value` | `int32` | `read_only` | - | `1` |

#### `NeMo.Intf.<IntfKey>.HealthMonitor` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.HealthMonitor`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `EventNumberOfEntries` | `uint32` | `read_only` | - | `10` |
| `EventsActive` | `uint32` | `read_only` | - | `0` |
| `EventsDetected` | `uint32` | `read_only` | - | `23` |
| `Interval` | `uint32` | `writable`, `persistent` | - | `120` |
| `MaxNumberOfEvents` | `uint32` | `writable`, `persistent` | range/len: `0..100` | `10` |
| `Status` | `bool` | `read_only` | - | `true` |
| `Supported` | `bool` | `read_only` | - | `true` |

#### `NeMo.Intf.<IntfKey>.HealthMonitor.Config` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.HealthMonitor.Config`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AntennaCheckEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `AntennaCheckMaxFailNum` | `uint32` | read-write | - | `5` |
| `AntennaCheckPowerLimit` | `string` | read-write | - | `"1.0"` |
| `AntennaCheckRequireSta` | `bool` | read-write | - | `false` |
| `FastStaReconnectEventTimeout` | `int32` | read-write | - | `30` |
| `FastStaReconnectTimeout` | `int32` | read-write | - | `20` |
| `FastStaReconnectUserTime` | `uint32` | read-write | - | `1500` |
| `IdleStaCheckEnable` | `bool` | read-write | - | `true` |
| `IdleStaCheckTimeout` | `uint32` | read-write | - | `90` |

#### `NeMo.Intf.<IntfKey>.HealthMonitor.Event` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.HealthMonitor.Event`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Description` | `string` | `read_only` | - | `""` |
| `NrObservations` | `uint32` | `read_only` | - | `0` |
| `StartTime` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `StopTime` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `Type` | `string` | `read_only` | - | `""` |

#### `NeMo.Intf.<IntfKey>.HealthMonitor.Event.<EventKey>` (Instances seen: `11`, Example: `NeMo.Intf.rad2g0.HealthMonitor.Event.14`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Description` | `string` | `read_only` | - | `"02:00:00:00:04:17 0x00 0x01 => 774631 151591 713429 148907 61202"` |
| `NrObservations` | `uint32` | `read_only` | - | `427` |
| `StartTime` | `date_time` | `read_only` | - | `"2026-10-22T17:23:07Z"` |
| `StopTime` | `date_time` | `read_only` | - | `"2026-10-23T07:45:41Z"` |
| `Type` | `string` | `read_only` | - | `"StaStuck"` |

#### `NeMo.Intf.<IntfKey>.HealthMonitor.EventType` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.HealthMonitor.EventType`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `NrEvents` | `uint32` | `read_only` | - | `0` |
| `NrObservations` | `uint32` | `read_only` | - | `0` |
| `Type` | `string` | `read_only` | - | `""` |

#### `NeMo.Intf.<IntfKey>.HealthMonitor.EventType.<EventTypeKey>` (Instances seen: `24`, Example: `NeMo.Intf.rad2g0.HealthMonitor.EventType.Default`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `NrEvents` | `uint32` | `read_only` | - | `23` |
| `NrObservations` | `uint32` | `read_only` | - | `8075` |
| `Type` | `string` | `read_only` | - | `"Default"` |

#### `NeMo.Intf.<IntfKey>.HotSpot2` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.HotSpot2`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AccessNetworkType` | `uint8` | `writable`, `persistent` | - | `2` |
| `DgafDisable` | `bool` | `writable`, `persistent` | range/len: `0..1` | `false` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `GasDelay` | `int32` | `writable`, `persistent` | - | `0` |
| `Hs2Ie` | `bool` | `writable`, `persistent` | range/len: `0..1` | `false` |
| `IcmpV4Echo` | `bool` | `writable`, `persistent` | range/len: `0..1` | `true` |
| `Internet` | `bool` | `writable`, `persistent` | range/len: `0..1` | `false` |
| `Interworking` | `bool` | `writable`, `persistent` | range/len: `0..1` | `true` |
| `L2TrafficInspect` | `bool` | `writable`, `persistent` | range/len: `0..1` | `true` |
| `P2PEnable` | `bool` | `writable`, `persistent` | range/len: `0..1` | `false` |
| `VenueGroup` | `uint8` | `writable`, `persistent` | - | `2` |
| `VenueType` | `uint8` | `writable`, `persistent` | - | `8` |

#### `NeMo.Intf.<IntfKey>.IEEE80211r` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.IEEE80211r`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enabled` | `bool` | `writable`, `persistent` | - | `false` |
| `FTOverDSEnable` | `bool` | `writable`, `persistent` | - | `false` |
| `MobilityDomain` | `uint16` | `writable`, `persistent` | range/len: `0..65535` | `40948` |
| `NASIdentifier` | `string` | read-write | - | `"EA00AB565F8A4BDD"` |
| `R0KHKey` | `string` | read-write | - | `"<redacted>"` |

#### `NeMo.Intf.<IntfKey>.IEEE80211u` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.IEEE80211u`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `InterworkingEnable` | `bool` | `writable`, `persistent` | - | `false` |
| `QoSMapSet` | `string` | `writable`, `persistent` | - | `""` |

#### `NeMo.Intf.<IntfKey>.IPv4Addr` (Instances seen: `107`, Example: `NeMo.Intf.lo.IPv4Addr`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Address` | `string` | `writable`, `persistent` | - | `""` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `Flags` | `string` | `writable`, `persistent` | - | `""` |
| `NeMoFlags` | `string` | `writable`, `persistent` | - | `""` |
| `Peer` | `string` | `writable`, `persistent` | - | `""` |
| `PrefixLen` | `uint8` | `writable`, `persistent` | - | `0` |
| `Scope` | `string` | `writable`, `persistent` | - | `"global"` |
| `Status` | `string` | `read_only` | - | `"unavailable"` |

#### `NeMo.Intf.<IntfKey>.IPv4Addr.<IPv4AddrKey>` (Instances seen: `5`, Example: `NeMo.Intf.lo.IPv4Addr.lo`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Address` | `string` | `writable`, `persistent` | - | `"127.0.0.1"` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `Flags` | `string` | `writable`, `persistent` | - | `"permanent"` |
| `NeMoFlags` | `string` | `writable`, `persistent` | - | `"@loopback"` |
| `Peer` | `string` | `writable`, `persistent` | - | `"198.51.100.1"` |
| `PrefixLen` | `uint8` | `writable`, `persistent` | - | `8` |
| `Scope` | `string` | `writable`, `persistent` | - | `"global"` |
| `Status` | `string` | `read_only` | - | `"bound"` |

#### `NeMo.Intf.<IntfKey>.IPv4Route` (Instances seen: `107`, Example: `NeMo.Intf.lo.IPv4Route`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Dst` | `string` | `writable`, `persistent` | - | `""` |
| `DstLen` | `uint8` | `writable`, `persistent` | - | `0` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `Gateway` | `string` | `writable`, `persistent` | - | `""` |
| `Origin` | `string` | `writable`, `persistent` | - | `"System"` |
| `Priority` | `int32` | `writable`, `persistent` | - | `0` |
| `Protocol` | `string` | `writable`, `persistent` | - | `"boot"` |
| `Scope` | `string` | `writable`, `persistent` | - | `"global"` |
| `Status` | `string` | `read_only` | - | `"unavailable"` |
| `Table` | `string` | `writable`, `persistent` | - | `"main"` |
| `Type` | `string` | `writable`, `persistent` | - | `"unicast"` |

#### `NeMo.Intf.<IntfKey>.IPv4Route.<IPv4RouteKey>` (Instances seen: `7`, Example: `NeMo.Intf.bridge.IPv4Route.localmc`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Dst` | `string` | `writable`, `persistent` | - | `"239.255.0.0"` |
| `DstLen` | `uint8` | `writable`, `persistent` | - | `16` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `Gateway` | `string` | `writable`, `persistent` | - | `"10.230.104.1"` |
| `Origin` | `string` | `writable`, `persistent` | - | `"System"` |
| `Priority` | `int32` | `writable`, `persistent` | - | `0` |
| `Protocol` | `string` | `writable`, `persistent` | - | `"boot"` |
| `Scope` | `string` | `writable`, `persistent` | - | `"global"` |
| `Status` | `string` | `read_only` | - | `"bound"` |
| `Table` | `string` | `writable`, `persistent` | - | `"main"` |
| `Type` | `string` | `writable`, `persistent` | - | `"unicast"` |

#### `NeMo.Intf.<IntfKey>.IPv6Addr` (Instances seen: `107`, Example: `NeMo.Intf.lo.IPv6Addr`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Address` | `string` | `writable`, `persistent` | - | `""` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `Flags` | `string` | `writable`, `persistent` | - | `""` |
| `NeMoFlags` | `string` | `writable`, `persistent` | - | `""` |
| `Peer` | `string` | `writable`, `persistent` | - | `""` |
| `PreferredLifetime` | `uint32` | `writable`, `persistent` | - | `0` |
| `PrefixLen` | `uint8` | `writable`, `persistent` | - | `0` |
| `Scope` | `string` | `writable`, `persistent` | - | `"global"` |
| `Status` | `string` | `read_only` | - | `"unavailable"` |
| `ValidLifetime` | `uint32` | `writable`, `persistent` | - | `0` |

#### `NeMo.Intf.<IntfKey>.IPv6Addr.<IPv6AddrKey>` (Instances seen: `8`, Example: `NeMo.Intf.lo.IPv6Addr.dyn1`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Address` | `string` | `writable`, `persistent` | - | `"::1"` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `Flags` | `string` | `writable`, `persistent` | - | `"permanent"` |
| `NeMoFlags` | `string` | `writable`, `persistent` | - | `"@loopback"` |
| `Peer` | `string` | `writable`, `persistent` | - | `""` |
| `PreferredLifetime` | `uint32` | `writable`, `persistent` | - | `0` |
| `PrefixLen` | `uint8` | `writable`, `persistent` | - | `128` |
| `Scope` | `string` | `writable`, `persistent` | - | `"host"` |
| `Status` | `string` | `read_only` | - | `"dynamic"` |
| `ValidLifetime` | `uint32` | `writable`, `persistent` | - | `0` |

#### `NeMo.Intf.<IntfKey>.IPv6Route` (Instances seen: `107`, Example: `NeMo.Intf.lo.IPv6Route`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Dst` | `string` | `writable`, `persistent` | - | `""` |
| `DstLen` | `uint8` | `writable`, `persistent` | - | `0` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `Gateway` | `string` | `writable`, `persistent` | - | `""` |
| `Origin` | `string` | `writable`, `persistent` | - | `"System"` |
| `Priority` | `int32` | `writable`, `persistent` | - | `0` |
| `Protocol` | `string` | `writable`, `persistent` | - | `"boot"` |
| `Scope` | `string` | `writable`, `persistent` | - | `"global"` |
| `Status` | `string` | `read_only` | - | `"unavailable"` |
| `Table` | `string` | `writable`, `persistent` | - | `"main"` |
| `Type` | `string` | `writable`, `persistent` | - | `"unicast"` |

#### `NeMo.Intf.<IntfKey>.IPv6Route.<IPv6RouteKey>` (Instances seen: `16`, Example: `NeMo.Intf.lo.IPv6Route.dyn0`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Dst` | `string` | `writable`, `persistent` | - | `"::"` |
| `DstLen` | `uint8` | `writable`, `persistent` | - | `48` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `Gateway` | `string` | `writable`, `persistent` | - | `"fe80::200:ff:fe00:3"` |
| `Origin` | `string` | `writable`, `persistent` | - | `"System"` |
| `Priority` | `int32` | `writable`, `persistent` | - | `-1` |
| `Protocol` | `string` | `writable`, `persistent` | - | `"kernel"` |
| `Scope` | `string` | `writable`, `persistent` | - | `"global"` |
| `Status` | `string` | `read_only` | - | `"dynamic"` |
| `Table` | `string` | `writable`, `persistent` | - | `"unspec"` |
| `Type` | `string` | `writable`, `persistent` | - | `"unreachable"` |

#### `NeMo.Intf.<IntfKey>.IPv6Router` (Instances seen: `21`, Example: `NeMo.Intf.lo.IPv6Router`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Address` | `string` | read-write | - | `""` |
| `CurHopLimit` | `uint8` | read-write | - | `0` |
| `HomeAgent` | `bool` | read-write | - | `false` |
| `LastAdvertisement` | `uint32` | read-write | - | `0` |
| `Managed` | `bool` | read-write | - | `false` |
| `Other` | `bool` | read-write | - | `false` |
| `Preference` | `int8` | read-write | - | `0` |
| `ReachableTime` | `uint32` | read-write | - | `0` |
| `RetransTimer` | `uint32` | read-write | - | `0` |
| `RouterLifetime` | `uint16` | read-write | - | `0` |
| `Status` | `string` | read-write | - | `""` |

#### `NeMo.Intf.<IntfKey>.IPv6Router.Option` (Instances seen: `21`, Example: `NeMo.Intf.lo.IPv6Router.Option`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Tag` | `uint8` | read-write | - | `0` |
| `Value` | `string` | read-write | - | `""` |

#### `NeMo.Intf.<IntfKey>.InterferenceMonitor` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.InterferenceMonitor`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ChannelHistoryInterval` | `uint32` | `writable`, `persistent` | - | `3600` |
| `ChannelHistoryLength` | `uint32` | `writable`, `persistent` | - | `24` |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `EventNumberOfEntries` | `uint32` | `read_only` | - | `0` |
| `MaxNumberOfEvents` | `uint32` | `writable`, `persistent` | range/len: `1..100` | `10` |
| `Status` | `string` | `read_only` | - | `"Down"` |
| `Supported` | `bool` | `read_only` | - | `false` |

#### `NeMo.Intf.<IntfKey>.InterferenceMonitor.Event` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.InterferenceMonitor.Event`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AvgStrength` | `int32` | `read_only` | range/len: `-100..-10` | `-100` |
| `Duration` | `uint32` | `read_only` | - | `0` |
| `Frequency` | `uint32` | `read_only` | - | `0` |
| `ImpactedChannels` | `string` | `read_only` | - | `""` |
| `LastUpdate` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `MaxStrength` | `int32` | `read_only` | range/len: `-100..-10` | `-100` |
| `StartTime` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |
| `Type` | `string` | `read_only` | - | `"UNKNOWN"` |

#### `NeMo.Intf.<IntfKey>.InterferenceMonitor.FullStats` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.InterferenceMonitor.FullStats`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AverageSNR` | `string` | `read_only` | - | `""` |
| `Duration` | `uint32` | `read_only` | - | `0` |
| `DurationList` | `string` | `read_only` | - | `""` |
| `NumberOfObservations` | `uint32` | `read_only` | - | `0` |
| `ObservationList` | `string` | `read_only` | - | `""` |
| `Utilization` | `string` | `read_only` | - | `""` |

#### `NeMo.Intf.<IntfKey>.InterferenceMonitor.LastIntervalStats` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.InterferenceMonitor.LastIntervalStats`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AverageSNR` | `string` | `read_only` | - | `""` |
| `Duration` | `uint32` | `read_only` | - | `0` |
| `DurationList` | `string` | `read_only` | - | `""` |
| `NumberOfObservations` | `uint32` | `read_only` | - | `0` |
| `ObservationList` | `string` | `read_only` | - | `""` |
| `Utilization` | `string` | `read_only` | - | `""` |

#### `NeMo.Intf.<IntfKey>.LLIntf` (Instances seen: `130`, Example: `NeMo.Intf.lo.LLIntf`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Name` | `string` | `read_only` | - | `""` |

#### `NeMo.Intf.<IntfKey>.LLIntf.<LLIntfKey>` (Instances seen: `161`, Example: `NeMo.Intf.ETH0.LLIntf.eth0`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Name` | `string` | `read_only` | - | `"eth0"` |

#### `NeMo.Intf.<IntfKey>.MACConfig` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.MACConfig`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BaseMacOffset` | `int64` | `writable`, `persistent` | - | `6` |
| `GuestBaseMACAddress` | `string` | `writable`, `persistent` | - | `""` |
| `LocalGuestMacOffset` | `int64` | `writable`, `persistent` | - | `256` |
| `NrBssRequired` | `uint32` | `writable`, `persistent` | - | `0` |
| `UseBaseMacOffset` | `bool` | `writable`, `persistent` | - | `true` |
| `UseLocalBitForGuest` | `bool` | `writable`, `persistent` | - | `false` |

#### `NeMo.Intf.<IntfKey>.MACFiltering` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.MACFiltering`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Mode` | `string` | `writable`, `persistent` | - | `"Off"` |
| `TempBlacklistEnable` | `bool` | `writable`, `persistent` | - | `true` |

#### `NeMo.Intf.<IntfKey>.MACFiltering.Entry` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.MACFiltering.Entry`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `MACAddress` | `string` | `writable`, `persistent` | - | `""` |

#### `NeMo.Intf.<IntfKey>.MACFiltering.TempEntry` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.MACFiltering.TempEntry`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `MACAddress` | `string` | `writable`, `persistent` | - | `""` |

#### `NeMo.Intf.<IntfKey>.MgtStats` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.MgtStats`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `NumberOfErrorToggleDisconnects` | `uint32` | `read_only` | - | `0` |
| `NumberOfErrorToggles` | `uint32` | `read_only` | - | `0` |
| `NumberOfToggleDisconnects` | `uint32` | `read_only` | - | `0` |
| `NumberOfToggles` | `uint32` | `read_only` | - | `0` |

#### `NeMo.Intf.<IntfKey>.MonitorConfig` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.MonitorConfig`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `InfoEventBootDelay` | `uint32` | `writable`, `persistent` | - | `3600` |
| `InfoEventEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `InfoEventInterval` | `uint32` | `writable`, `persistent` | - | `86400` |

#### `NeMo.Intf.<IntfKey>.NaStaMonitor` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.NaStaMonitor`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |

#### `NeMo.Intf.<IntfKey>.NaStaMonitor.MonitorDevice` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.NaStaMonitor.MonitorDevice`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `MACAddress` | `string` | `read_only` | - | `""` |
| `SignalStrength` | `int32` | `read_only` | range/len: `-200..0` | `0` |
| `TimeStamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |

#### `NeMo.Intf.<IntfKey>.NaStaMonitor.NonAssociatedDevice` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.NaStaMonitor.NonAssociatedDevice`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `MACAddress` | `string` | `read_only` | - | `""` |
| `SignalStrength` | `int32` | `read_only` | range/len: `-200..0` | `0` |
| `TimeStamp` | `date_time` | `read_only` | - | `"0001-01-01T00:00:00Z"` |

#### `NeMo.Intf.<IntfKey>.NaStaMonitor.NonAssociatedDevice.<NonAssociatedDeviceKey>` (Instances seen: `1`, Example: `NeMo.Intf.rad5g0.NaStaMonitor.NonAssociatedDevice.02:00:00:00:04:03`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `MACAddress` | `string` | `read_only` | - | `"02:00:00:00:04:03"` |
| `SignalStrength` | `int32` | `read_only` | range/len: `-200..0` | `-92` |
| `TimeStamp` | `date_time` | `read_only` | - | `"2026-10-28T01:10:11Z"` |

#### `NeMo.Intf.<IntfKey>.NaStaMonitor.RssiEventing` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.NaStaMonitor.RssiEventing`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AveragingFactor` | `uint32` | `writable`, `persistent` | range/len: `1..1000` | `1000` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `Interval` | `uint32` | `writable`, `persistent` | range/len: `100..` | `1000` |
| `RssiInterval` | `uint32` | `writable`, `persistent` | range/len: `1..` | `1` |

#### `NeMo.Intf.<IntfKey>.Neighbour` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.Neighbour`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BSSID` | `string` | read-write | - | `""` |
| `Channel` | `int32` | read-write | - | `0` |
| `ColocatedAP` | `bool` | read-write | - | `false` |
| `Information` | `int32` | read-write | - | `0` |
| `NASIdentifier` | `string` | read-write | - | `""` |
| `OperatingClass` | `int32` | read-write | - | `0` |
| `PhyType` | `int32` | read-write | - | `0` |
| `R0KHKey` | `string` | read-write | - | `""` |
| `SSID` | `string` | read-write | - | `""` |

#### `NeMo.Intf.<IntfKey>.ProbeFiltering.TempEntry` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.ProbeFiltering.TempEntry`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `MACAddress` | `string` | read-write | - | `""` |

#### `NeMo.Intf.<IntfKey>.QoS` (Instances seen: `53`, Example: `NeMo.Intf.ETH0.QoS`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Direction` | `bool` | `writable`, `persistent` | - | `false` |
| `DscpToPbits` | `int8` | `writable`, `persistent` | range/len: `-1..4` | `-1` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `FilterEthertype` | `uint16` | `writable`, `persistent` | - | `0` |
| `FilterSkbMarkFlowid` | `int16` | `writable`, `persistent` | range/len: `-1..255` | `-1` |
| `FilterSkbPriority` | `int8` | `writable`, `persistent` | range/len: `-1..127` | `-1` |
| `FilterVlanDevMacAddr` | `int8` | `writable`, `persistent` | range/len: `-1..1` | `-1` |
| `FilterVlanId` | `uint16` | `writable`, `persistent` | range/len: `0..4095` | `4095` |
| `PopTag` | `bool` | `writable`, `persistent` | - | `false` |
| `PushTag` | `bool` | `writable`, `persistent` | - | `false` |
| `SetDscp` | `int8` | `writable`, `persistent` | range/len: `-1..63` | `-1` |
| `SetEthertype` | `uint16` | `writable`, `persistent` | - | `0` |
| `SetPbits` | `int8` | `writable`, `persistent` | range/len: `-1..7` | `-1` |
| `SetVlanId` | `uint16` | `writable`, `persistent` | range/len: `0..4095` | `4095` |
| `Tags` | `uint16` | `writable`, `persistent` | range/len: `1..31` | `1` |

#### `NeMo.Intf.<IntfKey>.QoS.<QoSKey>` (Instances seen: `117`, Example: `NeMo.Intf.ETH0.QoS.default_rx`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Direction` | `bool` | `writable`, `persistent` | - | `true` |
| `DscpToPbits` | `int8` | `writable`, `persistent` | range/len: `-1..4` | `-1` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `FilterEthertype` | `uint16` | `writable`, `persistent` | - | `34915` |
| `FilterSkbMarkFlowid` | `int16` | `writable`, `persistent` | range/len: `-1..255` | `-1` |
| `FilterSkbPriority` | `int8` | `writable`, `persistent` | range/len: `-1..127` | `-1` |
| `FilterVlanDevMacAddr` | `int8` | `writable`, `persistent` | range/len: `-1..1` | `-1` |
| `FilterVlanId` | `uint16` | `writable`, `persistent` | range/len: `0..4095` | `4095` |
| `PopTag` | `bool` | `writable`, `persistent` | - | `true` |
| `PushTag` | `bool` | `writable`, `persistent` | - | `true` |
| `SetDscp` | `int8` | `writable`, `persistent` | range/len: `-1..63` | `-1` |
| `SetEthertype` | `uint16` | `writable`, `persistent` | - | `0` |
| `SetPbits` | `int8` | `writable`, `persistent` | range/len: `-1..7` | `-1` |
| `SetVlanId` | `uint16` | `writable`, `persistent` | range/len: `0..4095` | `4095` |
| `Tags` | `uint16` | `writable`, `persistent` | range/len: `1..31` | `1` |

#### `NeMo.Intf.<IntfKey>.Query` (Instances seen: `130`, Example: `NeMo.Intf.lo.Query`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Description` | `string` | `read_only` | - | `""` |
| `ResultString` | `string` | `read_only` | - | `""` |
| `Subscribers` | `string` | `read_only` | - | `""` |

#### `NeMo.Intf.<IntfKey>.Query.<QueryKey>` (Instances seen: `560`, Example: `NeMo.Intf.lo.Query.44`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Description` | `string` | `read_only` | - | `"NeMo.Intf.lo.getIntfs(flag=\"ipv6 && ra && netdev-up\", traverse=\"all\")"` |
| `ResultString` | `string` | `read_only` | - | `"[vlan_data,ppp_vdata]"` |
| `Subscribers` | `string` | `read_only` | - | `"raclient"` |

#### `NeMo.Intf.<IntfKey>.RadCaps` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.RadCaps`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Available` | `string` | `read_only` | - | `"PUSH_CC DELAY_COMMIT "` |
| `Enabled` | `string` | `writable`, `persistent` | - | `"DFS_AHEAD DELAY_COMMIT"` |
| `Status` | `string` | `read_only` | - | `"DFS_AHEAD DELAY_COMMIT "` |

#### `NeMo.Intf.<IntfKey>.ReceivedOption` (Instances seen: `3`, Example: `NeMo.Intf.dhcpv6_t.ReceivedOption`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Alias` | `string` | read-write | - | `""` |
| `Tag` | `uint16` | read-write | - | `0` |
| `Value` | `string` | read-write | - | `""` |

#### `NeMo.Intf.<IntfKey>.ReceivedOption.<ReceivedOptionKey>` (Instances seen: `27`, Example: `NeMo.Intf.dhcpv6_t.ReceivedOption.1`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Alias` | `string` | read-write | - | `"cpe-1"` |
| `Tag` | `uint16` | read-write | - | `1` |
| `Value` | `string` | read-write | - | `"02000000041600000100"` |

#### `NeMo.Intf.<IntfKey>.ReqOption` (Instances seen: `6`, Example: `NeMo.Intf.dhcp_t.ReqOption`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Alias` | `string` | `writable`, `persistent` | - | `""` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `Tag` | `uint8` | `writable`, `persistent` | - | `0` |
| `Value` | `string` | `read_only` | - | `""` |

#### `NeMo.Intf.<IntfKey>.ReqOption.<ReqOptionKey>` (Instances seen: `42`, Example: `NeMo.Intf.dhcp_t.ReqOption.1`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Alias` | `string` | `writable`, `persistent` | - | `"cpe-1"` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `Tag` | `uint8` | `writable`, `persistent` | - | `1` |
| `Value` | `string` | `read_only` | - | `"fffffc00"` |

#### `NeMo.Intf.<IntfKey>.RssiEventing` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.RssiEventing`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AveragingFactor` | `uint32` | `writable`, `persistent` | range/len: `1..1000` | `1000` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `HistoryEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `HistoryIntervalCoeff` | `uint32` | `writable`, `persistent` | range/len: `1..` | `1` |
| `HistoryLen` | `uint32` | `writable`, `persistent` | range/len: `1..` | `10` |
| `Interval` | `uint32` | `writable`, `persistent` | range/len: `100..` | `1000` |
| `RssiInterval` | `uint32` | `writable`, `persistent` | range/len: `1..` | `1` |
| `SendEventOnAssoc` | `bool` | `writable`, `persistent` | - | `true` |
| `SendEventOnDisassoc` | `bool` | `writable`, `persistent` | - | `true` |
| `SendPeriodicEvent` | `bool` | `writable`, `persistent` | - | `false` |

#### `NeMo.Intf.<IntfKey>.ScanConfig` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.ScanConfig`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ActiveChannelTime` | `int32` | `writable`, `persistent` | - | `-1` |
| `BlockScanMode` | `string` | `writable`, `persistent` | - | `"Disable"` |
| `EnableScanResultsDm` | `bool` | `writable`, `persistent` | - | `false` |
| `FastScanReasons` | `string` | `writable`, `persistent` | - | `"Ssid"` |
| `HomeTime` | `int32` | `writable`, `persistent` | - | `-1` |
| `MaxChannelsPerScan` | `int32` | `writable`, `persistent` | - | `-1` |
| `PassiveChannelTime` | `int32` | `writable`, `persistent` | - | `-1` |
| `ScanChannelCount` | `int32` | `writable`, `persistent` | - | `-1` |
| `ScanRequestInterval` | `int32` | `writable`, `persistent` | - | `-1` |

#### `NeMo.Intf.<IntfKey>.ScanResults` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.ScanResults`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `NrCoChannelAP` | `uint16` | `read_only` | - | `0` |

#### `NeMo.Intf.<IntfKey>.ScanResults.SurroundingChannels` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.ScanResults.SurroundingChannels`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Channel` | `uint16` | `read_only` | - | `0` |

#### `NeMo.Intf.<IntfKey>.ScanResults.SurroundingChannels.Accesspoint` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.ScanResults.SurroundingChannels.Accesspoint`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BSSID` | `string` | `read_only` | - | `""` |
| `RSSI` | `int16` | `read_only` | - | `0` |

#### `NeMo.Intf.<IntfKey>.ScanResults.SurroundingChannels.Accesspoint.SSID` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.ScanResults.SurroundingChannels.Accesspoint.SSID`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BSSID` | `string` | `read_only` | - | `""` |
| `Bandwidth` | `uint16` | `read_only` | - | `0` |
| `SSID` | `string` | `read_only` | - | `""` |

#### `NeMo.Intf.<IntfKey>.ScanStats` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.ScanStats`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `NrScanBlocked` | `uint32` | `read_only` | - | `0` |
| `NrScanDone` | `uint32` | `read_only` | - | `598` |
| `NrScanError` | `uint32` | `read_only` | - | `0` |
| `NrScanRequested` | `uint32` | `read_only` | - | `598` |

#### `NeMo.Intf.<IntfKey>.ScanStats.ScanReason` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.ScanStats.ScanReason`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Name` | `string` | `read_only` | - | `""` |
| `NrScanDone` | `uint32` | `read_only` | - | `0` |
| `NrScanError` | `uint32` | `read_only` | - | `0` |
| `NrScanRequested` | `uint32` | `read_only` | - | `0` |

#### `NeMo.Intf.<IntfKey>.ScanStats.ScanReason.<ScanReasonKey>` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.ScanStats.ScanReason.ChanimInfo`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Name` | `string` | `read_only` | - | `"ChanimInfo"` |
| `NrScanDone` | `uint32` | `read_only` | - | `598` |
| `NrScanError` | `uint32` | `read_only` | - | `0` |
| `NrScanRequested` | `uint32` | `read_only` | - | `598` |

#### `NeMo.Intf.<IntfKey>.Security` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.Security`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BeaconProtection` | `bool` | `writable`, `persistent` | - | `true` |
| `EncryptionMode` | `string` | `writable`, `persistent` | - | `"Default"` |
| `KeyPassPhrase` | `string` | `writable`, `persistent` | range/len: `8..63` | `"<redacted>"` |
| `MFPConfig` | `string` | `writable`, `persistent` | - | `"Disabled"` |
| `ModeEnabled` | `string` | `writable`, `persistent` | - | `"WPA2-WPA3-Personal"` |
| `ModesAvailable` | `string` | `writable`, `persistent` | - | `"WPA2-Personal,WPA3-Personal,WPA2-WPA3-Personal"` |
| `ModesSupported` | `string` | `read_only` | - | `"None,WEP-64,WEP-128,WEP-128iv,WPA-Personal,WPA2-Personal,WPA-WPA2-Personal,W...` |
| `OWETransitionInterface` | `string` | `writable`, `persistent` | - | `""` |
| `PreSharedKey` | `string` | `writable`, `persistent` | - | `""` |
| `RadiusCalledStationId` | `string` | `writable`, `persistent` | - | `""` |
| `RadiusChargeableUserId` | `bool` | `writable`, `persistent` | - | `false` |
| `RadiusDefaultSessionTimeout` | `uint32` | `writable`, `persistent` | - | `0` |
| `RadiusNASIdentifier` | `string` | `writable`, `persistent` | - | `""` |
| `RadiusOwnIPAddress` | `string` | `writable`, `persistent` | - | `""` |
| `RadiusSecret` | `string` | `writable`, `persistent` | - | `""` |
| `RadiusServerIPAddr` | `string` | `writable`, `persistent` | - | `""` |
| `RadiusServerPort` | `uint32` | `writable`, `persistent` | - | `1812` |
| `RekeyingInterval` | `uint32` | `writable`, `persistent` | - | `0` |
| `SAEPassphrase` | `string` | `writable`, `persistent` | - | `""` |
| `SPPAmsdu` | `int32` | read-write | - | `-1` |
| `TransitionDisable` | `string` | `writable`, `persistent` | - | `""` |
| `WEPKey` | `string` | `writable`, `persistent` | - | `""` |
| `WPA3Compatibility` | `bool` | `writable`, `persistent` | - | `false` |

#### `NeMo.Intf.<IntfKey>.Sensing` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.Sensing`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |

#### `NeMo.Intf.<IntfKey>.Sensing.CSIClient` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.Sensing.CSIClient`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `MACAddress` | `string` | read-write | - | `""` |
| `MonitorInterval` | `uint32` | read-write | - | `0` |

#### `NeMo.Intf.<IntfKey>.SentOption` (Instances seen: `9`, Example: `NeMo.Intf.dhcp_t.SentOption`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Alias` | `string` | `writable`, `persistent` | - | `""` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `Tag` | `uint16` | `writable`, `persistent` | - | `0` |
| `Value` | `string` | `writable`, `persistent` | - | `""` |

#### `NeMo.Intf.<IntfKey>.SentOption.<SentOptionKey>` (Instances seen: `2`, Example: `NeMo.Intf.dhcp_aiptv.SentOption.60`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Alias` | `string` | `writable`, `persistent` | - | `"cpe-60"` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `Tag` | `uint8` | `writable`, `persistent` | - | `60` |
| `Value` | `string` | `writable`, `persistent` | - | `"495054565f5247"` |

#### `NeMo.Intf.<IntfKey>.StaHistogram` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.StaHistogram`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `DetailedSpeedThresholds` | `string` | `writable`, `persistent` | - | `"0,36,200,400,700,1000,1500,2000,2500,3000,4000,4500,5000,5500,6000,7500,9000...` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `MovingAverageWindowSize` | `uint32` | `writable`, `persistent` | - | `60` |
| `NrReadingsPerWindow` | `uint32` | `writable`, `persistent` | - | `3600` |
| `NrWindows` | `uint32` | `writable`, `persistent` | - | `1` |
| `SendNotificationOnDisassoc` | `bool` | `writable`, `persistent` | - | `false` |
| `SendPeriodicNotification` | `bool` | `writable`, `persistent` | - | `true` |

#### `NeMo.Intf.<IntfKey>.StaKickOnError` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.StaKickOnError`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |
| `EnableAllTests` | `bool` | `writable`, `persistent` | - | `true` |
| `MaxNrToggles` | `uint32` | `writable`, `persistent` | - | `4` |
| `NumberOfKickActions` | `uint32` | `read_only` | - | `0` |
| `NumberOfStationsKicked` | `uint32` | `read_only` | - | `0` |
| `ToggleDelay` | `uint32` | `writable`, `persistent` | - | `600` |

#### `NeMo.Intf.<IntfKey>.StaKickOnError.GenericTests` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.StaKickOnError.GenericTests`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `IgnoredErrorsDetected` | `uint32` | `read_only` | - | `1` |
| `KickActions` | `uint32` | `read_only` | - | `0` |
| `TestsEnabled` | `string` | `writable`, `persistent` | - | `""` |
| `TestsSupported` | `string` | `read_only` | - | `"STA_STUCK,STA_IDLE"` |

#### `NeMo.Intf.<IntfKey>.StaKickOnError.VendorTests` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.StaKickOnError.VendorTests`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `IgnoredErrorsDetected` | `uint32` | `read_only` | - | `0` |
| `KickActions` | `uint32` | `read_only` | - | `0` |
| `TestsEnabled` | `string` | `writable`, `persistent` | - | `""` |
| `TestsSupported` | `string` | `read_only` | - | `"RX_CRYPTO_ERR"` |

#### `NeMo.Intf.<IntfKey>.StatMon` (Instances seen: `38`, Example: `NeMo.Intf.eth0.StatMon`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | read-write | - | `false` |
| `Interval` | `uint32` | read-write | - | `0` |
| `Type` | `string` | read-write | - | `"unknown"` |

#### `NeMo.Intf.<IntfKey>.StatMon.<StatMonKey>` (Instances seen: `58`, Example: `NeMo.Intf.eth0.StatMon.netdev-live`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | read-write | - | `false` |
| `Interval` | `uint32` | read-write | - | `15000` |
| `Type` | `string` | read-write | - | `"netdev"` |

#### `NeMo.Intf.<IntfKey>.Stats` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.Stats`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BroadcastPacketsReceived` | `uint32` | `read_only` | - | `0` |
| `BroadcastPacketsSent` | `uint32` | `read_only` | - | `0` |
| `BytesReceived` | `uint64` | `read_only` | - | `543381947` |
| `BytesSent` | `uint64` | `read_only` | - | `2451666056` |
| `DetailedChannelChangeCountList` | `string` | `read_only` | - | `"0,0,1,1,6,0,0,0,0,0,0,0"` |
| `DiscardPacketsReceived` | `uint32` | `read_only` | - | `36` |
| `DiscardPacketsSent` | `uint32` | `read_only` | - | `9` |
| `ErrorsReceived` | `uint32` | `read_only` | - | `1216` |
| `ErrorsSent` | `uint32` | `read_only` | - | `2173724` |
| `FailedRetransCount` | `uint32` | `read_only` | - | `10150` |
| `MulticastPacketsReceived` | `uint32` | `read_only` | - | `15547` |
| `MulticastPacketsSent` | `uint32` | `read_only` | - | `772671` |
| `MultipleRetryCount` | `uint32` | `read_only` | - | `54043` |
| `PacketsReceived` | `uint64` | `read_only` | - | `3196324` |
| `PacketsSent` | `uint64` | `read_only` | - | `24005314` |
| `RetransCount` | `uint32` | `read_only` | - | `8743088` |
| `RetryCount` | `uint32` | `read_only` | - | `92816` |
| `Temperature` | `int32` | `read_only` | range/len: `-274..` | `48` |
| `TotalChannelChangeCount` | `uint32` | `read_only` | - | `8` |
| `TotalTargetChannelChangeCount` | `uint32` | `read_only` | - | `8` |
| `UnicastPacketsReceived` | `uint32` | `read_only` | - | `0` |
| `UnicastPacketsSent` | `uint32` | `read_only` | - | `0` |

#### `NeMo.Intf.<IntfKey>.Stats.WmmBytesReceived` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.Stats.WmmBytesReceived`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AC_BE` | `uint32` | `read_only` | - | `541583895` |
| `AC_BK` | `uint32` | `read_only` | - | `769411` |
| `AC_VI` | `uint32` | `read_only` | - | `720289` |
| `AC_VO` | `uint32` | `read_only` | - | `308352` |

#### `NeMo.Intf.<IntfKey>.Stats.WmmBytesSent` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.Stats.WmmBytesSent`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AC_BE` | `uint32` | `read_only` | - | `2451414928` |
| `AC_BK` | `uint32` | `read_only` | - | `121956` |
| `AC_VI` | `uint32` | `read_only` | - | `123354` |
| `AC_VO` | `uint32` | `read_only` | - | `5818` |

#### `NeMo.Intf.<IntfKey>.Stats.WmmFailedBytesReceived` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.Stats.WmmFailedBytesReceived`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AC_BE` | `uint32` | `read_only` | - | `2281` |
| `AC_BK` | `uint32` | `read_only` | - | `123` |
| `AC_VI` | `uint32` | `read_only` | - | `0` |
| `AC_VO` | `uint32` | `read_only` | - | `1104` |

#### `NeMo.Intf.<IntfKey>.Stats.WmmFailedReceived` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.Stats.WmmFailedReceived`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AC_BE` | `uint32` | `read_only` | - | `46` |
| `AC_BK` | `uint32` | `read_only` | - | `1` |
| `AC_VI` | `uint32` | `read_only` | - | `0` |
| `AC_VO` | `uint32` | `read_only` | - | `4` |

#### `NeMo.Intf.<IntfKey>.Stats.WmmFailedSent` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.Stats.WmmFailedSent`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AC_BE` | `uint32` | `read_only` | - | `2173457` |
| `AC_BK` | `uint32` | `read_only` | - | `276` |
| `AC_VI` | `uint32` | `read_only` | - | `18` |
| `AC_VO` | `uint32` | `read_only` | - | `3` |

#### `NeMo.Intf.<IntfKey>.Stats.WmmFailedbytesSent` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.Stats.WmmFailedbytesSent`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AC_BE` | `uint32` | `read_only` | - | `586262827` |
| `AC_BK` | `uint32` | `read_only` | - | `345063` |
| `AC_VI` | `uint32` | `read_only` | - | `1764` |
| `AC_VO` | `uint32` | `read_only` | - | `252` |

#### `NeMo.Intf.<IntfKey>.Stats.WmmPacketsReceived` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.Stats.WmmPacketsReceived`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AC_BE` | `uint32` | `read_only` | - | `3186052` |
| `AC_BK` | `uint32` | `read_only` | - | `2429` |
| `AC_VI` | `uint32` | `read_only` | - | `4883` |
| `AC_VO` | `uint32` | `read_only` | - | `2960` |

#### `NeMo.Intf.<IntfKey>.Stats.WmmPacketsSent` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.Stats.WmmPacketsSent`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AC_BE` | `uint32` | `read_only` | - | `24004398` |
| `AC_BK` | `uint32` | `read_only` | - | `222` |
| `AC_VI` | `uint32` | `read_only` | - | `673` |
| `AC_VO` | `uint32` | `read_only` | - | `21` |

#### `NeMo.Intf.<IntfKey>.TrafficMonitor` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.TrafficMonitor`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `BusyLevelWindow` | `uint32` | `writable`, `persistent` | - | `10` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `HistogramSize` | `uint32` | `writable`, `persistent` | - | `24` |
| `MinStaTrafficLevel` | `uint8` | `writable`, `persistent` | - | `3` |
| `MinStaTrafficLevelMCS` | `uint8` | `writable`, `persistent` | - | `1` |
| `MonitorInterval` | `uint32` | `writable`, `persistent` | - | `5` |
| `NotificationMode` | `string` | `writable`, `persistent` | - | `"History"` |
| `NrWindows` | `uint32` | `writable`, `persistent` | - | `6` |
| `ObsPerWindow` | `uint32` | `writable`, `persistent` | - | `120` |
| `PrintAcCategories` | `bool` | `writable`, `persistent` | - | `false` |
| `PrintMask` | `string` | `writable`, `persistent` | - | `"Intf,TxOp,Noise"` |
| `PrintMode` | `string` | `writable`, `persistent` | - | `"History"` |
| `PrintTrafficCategories` | `bool` | `writable`, `persistent` | - | `true` |
| `TrafficBusyLevelList` | `string` | `writable`, `persistent` | - | `"10,8"` |

#### `NeMo.Intf.<IntfKey>.ULIntf` (Instances seen: `130`, Example: `NeMo.Intf.lo.ULIntf`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Name` | `string` | `read_only` | - | `""` |

#### `NeMo.Intf.<IntfKey>.ULIntf.<ULIntfKey>` (Instances seen: `161`, Example: `NeMo.Intf.eth0.ULIntf.ETH0`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Name` | `string` | `read_only` | - | `"ETH0"` |

#### `NeMo.Intf.<IntfKey>.Vendor` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.Vendor`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AmpduRxBAWindowSize` | `int16` | `writable`, `persistent` | - | `-1` |
| `AmpduTxBAWindowSize` | `int16` | `writable`, `persistent` | - | `-1` |
| `BgDfsUsageThreshold` | `uint32` | `writable`, `persistent` | - | `15` |
| `DhdFreeMemThreshold` | `uint32` | `writable`, `persistent` | - | `20` |
| `DhdPollTime` | `int32` | `writable`, `persistent` | - | `10` |
| `Diversity11b` | `int32` | read-write | - | `1` |
| `ErrorState` | `bool` | read-write | - | `false` |
| `FilterBcmEvents` | `bool` | read-write | - | `true` |
| `Interference` | `int32` | `writable`, `persistent` | - | `-1` |
| `LesiEnabled` | `bool` | read-write | - | `true` |
| `LogOnFlowringStuck` | `bool` | `writable`, `persistent` | - | `true` |
| `MLORole` | `string` | `read_only` | - | `"NA"` |
| `MaxNumberfOfMsdu` | `int32` | read-write | - | `-2` |
| `McastRegenBssEnable` | `int32` | read-write | - | `-1` |
| `NaStaMonInterval` | `uint32` | read-write | range/len: `100..` | `1000` |
| `PhyEDThreshold` | `int32` | `writable`, `persistent` | - | `0` |
| `PhyTxShaper` | `int8` | read-write | - | `-1` |
| `PsPretendRetryLimit` | `uint32` | `writable`, `persistent` | - | `5` |
| `RegulatoryDomain` | `string` | read-write | - | `"NL/0"` |
| `RxChainPowerSaveQuietTime` | `uint32` | read-write | - | `60` |
| `SSW_MeshSync_TO` | `uint32` | read-write | - | `1000` |
| `SignalStrengthPolicy` | `string` | read-write | - | `"MaxChains"` |
| `SupportedFrequencyBands` | `string` | read-write | - | `"2.4GHz"` |
| `SupportedVAPs` | `uint32` | read-write | - | `4` |

#### `NeMo.Intf.<IntfKey>.Vendor.AirIQScanner` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.Vendor.AirIQScanner`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `ScanDwellTime` | `uint32` | `writable`, `persistent` | - | `1000` |
| `Status` | `string` | `read_only` | - | `"Disabled"` |
| `SupportedFrequencyBands` | `string` | `read_only` | - | `""` |

#### `NeMo.Intf.<IntfKey>.Vendor.CustomRadConfig` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.Vendor.CustomRadConfig`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `UpdatePhyPapr` | `bool` | `writable`, `persistent` | - | `false` |

#### `NeMo.Intf.<IntfKey>.Vendor.DhdMemUse` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.Vendor.DhdMemUse`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AllocFailCount` | `uint32` | `read_only` | - | `0` |
| `HeapFree` | `uint32` | `read_only` | - | `0` |
| `HeapSize` | `uint32` | `read_only` | - | `0` |

#### `NeMo.Intf.<IntfKey>.Vendor.DhdMsgLevel` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.Vendor.DhdMsgLevel`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enabled` | `string` | read-write | - | `""` |
| `HexBitMask` | `string` | `writable`, `persistent` | - | `""` |
| `Supported` | `string` | `read_only` | - | `"error,trace,inform,data,ctl,timer,hdrs,bytes,intr,log,glom,event,bta,iscan,a...` |

#### `NeMo.Intf.<IntfKey>.Vendor.HealthMonitor` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.Vendor.HealthMonitor`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CounterIssueEndDelay` | `uint32` | read-write | - | `1800` |
| `CounterIssueMinTime` | `uint32` | read-write | - | `21600` |

#### `NeMo.Intf.<IntfKey>.Vendor.Logging` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.Vendor.Logging`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `AddSocramToStateLog` | `bool` | `writable`, `persistent` | - | `false` |
| `MaxStateLogs` | `uint32` | `writable`, `persistent` | - | `2` |
| `NumberOfStateLogs` | `uint32` | read-write | - | `1` |
| `OverwriteStateLogs` | `bool` | `writable`, `persistent` | - | `true` |

#### `NeMo.Intf.<IntfKey>.Vendor.Trap` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.Vendor.Trap`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Count` | `uint32` | read-write | - | `0` |
| `LastTimeStamp` | `string` | `writable`, `persistent` | - | `""` |
| `LogTrap` | `bool` | `writable`, `persistent` | - | `true` |
| `LogTrapToExt` | `bool` | `writable`, `persistent` | - | `false` |
| `MaxDongleReloadCount` | `uint32` | `writable`, `persistent` | - | `3` |
| `MinDongleReloadInterval` | `uint32` | `writable`, `persistent` | - | `60` |
| `OverWriteLog` | `bool` | `writable`, `persistent` | - | `true` |

#### `NeMo.Intf.<IntfKey>.Vendor.Trap.MacDbgDumpLevel` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.Vendor.Trap.MacDbgDumpLevel`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enabled` | `string` | read-write | - | `""` |
| `HexBitMask` | `string` | `writable`, `persistent` | - | `"0x0"` |
| `Supported` | `string` | `read_only` | - | `"mac,mac1,macx,sctpl,scpsm,ratelinkmem,physvmp,rxbm,bmc,peruser,ALL"` |

#### `NeMo.Intf.<IntfKey>.Vendor.WlMsgLevel` (Instances seen: `2`, Example: `NeMo.Intf.rad2g0.Vendor.WlMsgLevel`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enabled` | `string` | read-write | - | `""` |
| `HexBitMask` | `string` | `writable`, `persistent` | - | `""` |
| `Supported` | `string` | `read_only` | - | `"error,trace,prhdrs,prpkt,inform,tmp,oid,rate,assoc,prusr,ps,modesw,g_iov,dua...` |

#### `NeMo.Intf.<IntfKey>.VendorIEs` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.VendorIEs`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Enable` | `bool` | `writable`, `persistent` | - | `false` |

#### `NeMo.Intf.<IntfKey>.VendorIEs.VendorIE` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.VendorIEs.VendorIE`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Data` | `string` | `writable`, `persistent` | - | `""` |
| `FrameType` | `string` | `writable`, `persistent` | - | `""` |
| `OUI` | `string` | `writable`, `persistent` | - | `""` |

#### `NeMo.Intf.<IntfKey>.WPS` (Instances seen: `8`, Example: `NeMo.Intf.vap2g0priv.WPS`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `CertModeEnable` | `bool` | `writable`, `persistent` | - | `false` |
| `ConfigMethodsEnabled` | `string` | `writable`, `persistent` | - | `"PushButton,Label,Ethernet"` |
| `ConfigMethodsSupported` | `string` | `read_only` | - | `"Ethernet,Label,Display,PushButton,Keypad,PIN"` |
| `Configured` | `bool` | `writable`, `persistent` | - | `true` |
| `Enable` | `bool` | `writable`, `persistent` | - | `true` |
| `PairingInProgress` | `bool` | `read_only` | - | `false` |
| `RelayCredentialsEnable` | `bool` | `writable`, `persistent` | - | `true` |
| `RestartOnRequest` | `bool` | `writable`, `persistent` | - | `false` |
| `SelfPIN` | `string` | read-write | - | `""` |
| `UUID` | `string` | read-write | - | `"35383246-4637-f334-f539-383035383246"` |

#### `NeMo.Intf.LLIntf` (Instances seen: `1`, Example: `NeMo.Intf.LLIntf`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Name` | `string` | `read_only` | - | `""` |

#### `NeMo.Intf.Query` (Instances seen: `1`, Example: `NeMo.Intf.Query`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Description` | `string` | `read_only` | - | `""` |
| `ResultString` | `string` | `read_only` | - | `""` |
| `Subscribers` | `string` | `read_only` | - | `""` |

#### `NeMo.Intf.ULIntf` (Instances seen: `1`, Example: `NeMo.Intf.ULIntf`)
| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |
| :--- | :--- | :--- | :--- | :--- |
| `Name` | `string` | `read_only` | - | `""` |

