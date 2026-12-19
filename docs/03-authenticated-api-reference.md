# 03 - Authenticated (`admin,httpd`) `prplOS` / `sysbus` JSON-RPC API Reference

**Target Device**: KPN Box 12 (`Sagemcom F5359s`, Firmware `V12.C.26.04.02`)
**Total Extracted PCB Objects**: `4973` (`31362` parameters, `8238` RPC function instances)
**Raw Dumps**: [`dumps/authenticated/`](../dumps/authenticated) | **Master Schema**: [`schemas/sysbus-pcb-complete-schema.json`](../schemas/sysbus-pcb-complete-schema.json)

---

## 1. Overview of All 34 Accessible Root Services

| Root Service | Total PCB Subtree Objects | Canonical Object Types | Total RPC Function Signatures | Primary Subsystem Responsibility |
| :--- | :--- | :--- | :--- | :--- |
| **`DHCPv4`** | `107` | `25` | `25` | IPv4 DHCP Server pools (`default`, `guest`), static reservations, active client leases, and DHCP options |
| **`DHCPv6`** | `10` | `7` | `5` | IPv6 DHCPv6 Server pools (`lan`, `guest`), prefix/address assignment, and DUID bindings |
| **`DNS`** | `8` | `5` | `8` | Local DNS forwarder, static DNS routes (`DNS.Server.Route`), and LAN/Guest DNS server lists |
| **`DeviceInfo`** | `6` | `6` | `6` | Hardware identity, firmware/bootloader versions, uptime, and system RAM (`DeviceInfo.MemoryStatus`) |
| **`Devices`** | `1300` | `50` | `93` | Unified host/topology discovery database (`Devices.Device.<Key>`), active LAN/Wi-Fi stations, and SSW proxy |
| **`DynDNS`** | `1` | `1` | `8` | Dynamic DNS client configuration (`addHost`, `delHost`, `getHosts`, `getServices`) |
| **`Firewall`** | `45` | `25` | `49` | Stateful IPv4/IPv6 firewall levels, Port Forwarding, DMZ, IPv6 Pinholes, Custom Rules, and NAT redirects |
| **`HTTPService`** | `1` | `1` | `5` | Web server session management, current user/groups inspection, and authentication mode queries |
| **`IPPingDiagnostics`** | `1` | `1` | `2` | ICMPv4/ICMPv6 ping diagnostic runner (`execDiagnostic`, `stopDiagnostic`) |
| **`LEDs`** | `8` | `2` | `0` | Hardware chassis LED status and brightness/color control (`PowerGreen`, `WifiGreen`, `InternetGreen`, etc.) |
| **`MSS`** | `8` | `6` | `7` | Master/Slave Service election and mesh controller role (`Master` vs `Slave`) |
| **`NMC`** | `56` | `45` | `65` | Network Management Core: WAN status, Wi-Fi/Guest master switches, backup/restore, reboot/reset, SSW lookup |
| **`NeMo`** | `2957` | `245` | `261` | Network Modularity stack: 130 logical/physical interfaces (`NeMo.Intf.*`) and 45 MIB schemas (`NeMo.MIB.*`) |
| **`NetMaster`** | `148` | `58` | `134` | High-level WAN/LAN bridge & interface IPv4/IPv6 orchestrator (`NetMaster.LAN.default.Bridge.*`) |
| **`PasswordRecovery`** | `1` | `1` | `8` | Physical reset/recovery workflow for admin credentials |
| **`Phonebook`** | `1` | `1` | `23` | VoIP/DECT contact directory CRUD management (`23` methods) |
| **`Probe`** | `3` | `3` | `6` | Internal telemetry & event probe configuration |
| **`SAHPairing`** | `20` | `5` | `13` | SoftAtHome WPS / EasyMesh / SuperWifi extender pairing controller and MAC ACLs |
| **`SSW`** | `161` | `104` | `105` | Smart/SuperWiFi mesh band steering, AP roaming, station metrics, and IEEE 1905 DataElements |
| **`Scheduler`** | `1` | `1` | `11` | Time-based activation schedules (Wi-Fi night scheduler, rule schedules) |
| **`StorageService`** | `12` | `12` | `24` | USB/NAS storage volume management and disk SMART health checks (`24` methods) |
| **`Syslog`** | `1` | `1` | `1` | System log reader (`getUserSyslog`) |
| **`Tessares`** | `3` | `3` | `0` | Multipath TCP (MPTCP) / Hybrid LTE+DSL bonding authentication keys |
| **`Time`** | `1` | `1` | `8` | System clock, NTP client synchronization (`ntp1.kpn.net`), and timezone management (`34` parameters) |
| **`ToD`** | `3` | `3` | `13` | Time-of-Day parental access control & per-device Max Surf Time (`MST`) rules |
| **`Traceroute`** | `2` | `2` | `2` | IPv4/IPv6 traceroute diagnostic engine and per-hop RTT results (`Traceroute.RouteHops`) |
| **`UPnP-IGD`** | `6` | `4` | `2` | Universal Plug and Play Internet Gateway Device (`UPnP-IGD`) status and PnP-X descriptors |
| **`USBHosts`** | `11` | `11` | `8` | Physical USB controller & connected USB device enumeration (`enableUSB3`, `getDevices`) |
| **`UserInterface`** | `1` | `1` | `7` | WebUI language, session timeout (`600s`), and debug state |
| **`UserManagement`** | `39` | `13` | `38` | System users (`admin`, `user`, etc.), groups, password hashing/validation, and login attempt counters |
| **`VPN`** | `10` | `8` | `28` | IPsec / PPP VPN server & site-to-site tunnel management (`28` methods) |
| **`WLanManager`** | `36` | `17` | `39` | Low-level Broadcom Wi-Fi AccessPoint, Radio, Endpoint, and Repeater manager |
| **`WebuiupgradeService`** | `4` | `4` | `6` | Remote UI / firmware version check (`getLatestVersion`, `upgrade`, `getReleaseNotes`) |
| **`eventmanager`** | `1` | `1` | `4` | Long-polling asynchronous event subscription bus (`open_channel`, `get_events`, `subscribe`) |

---

## 2. Complete RPC Function Reference by Root Service

Every method below can be invoked via `POST http://192.168.2.254/ws` with `{"service": "<ObjectPath>", "method": "<MethodName>", "parameters": { ... }}`:

### 2.1 `DHCPv4` Service Hierarchy
#### Object `DHCPv4.Server` (Example: `DHCPv4.Server`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`clearStatistics`** | `void` | `{}` *(no arguments)* | *None* |
| **`createPool`** | `void` | `name` (`string`), `interface` (`string`) | `name`, `interface` |
| **`deleteDHCPServerPool`** | `void` | `id` (`string`) | `id` |
| **`getDHCPServerPool`** | `void` | `id` (`string`) | *None* |
| **`setDHCPServerPool`** | `void` | `id` (`string`), `interface` (`string`), `dhcpserver` (`string`), `enable` (`bool`), `minaddress` (`string`), `maxaddress` (`string`), `netmask` (`string`), `leasetime` (`uint32`), `dnsservers` (`string`), `iprouters` (`string`), `onHold` (`bool`), `ntpservers` (`string`), `domainname` (`string`), `options` (`list`), `authoritative` (`bool`) | `id`, `interface`, `dhcpserver`, `enable`, `minaddress`, `maxaddress`, `netmask` |
| **`setDHCPServerPoolRange`** | `void` | `id` (`string`), `ipaddress` (`string`), `minaddress` (`string`), `maxaddress` (`string`), `netmask` (`string`), `dnsservers` (`string`), `iprouters` (`string`), `ntpservers` (`string`) | `id`, `ipaddress`, `minaddress`, `maxaddress`, `netmask` |

#### Object `DHCPv4.Server.Pool` (Example: `DHCPv4.Server.Pool`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addLeaseFromPool`** | `string` | `MACAddress` (`string`) | `MACAddress` |
| **`addStaticLease`** | `void` | `MACAddress` (`string`), `IPAddress` (`string`) | `MACAddress`, `IPAddress` |
| **`deleteStaticLease`** | `void` | `MACAddress` (`string`) | `MACAddress` |
| **`getLeases`** | `list` | `rule` (`string`) | *None* |
| **`getStaticLeases`** | `list` | `{}` *(no arguments)* | *None* |
| **`setLeaseTime`** | `void` | `leasetime` (`uint32`) | `leasetime` |
| **`setStaticLease`** | `void` | `MACAddress` (`string`), `IPAddress` (`string`), `Enable` (`bool`) | `MACAddress` |

#### Object `DHCPv4.Server.Pool.<PoolKey>` (Example: `DHCPv4.Server.Pool.default`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addLeaseFromPool`** | `string` | `MACAddress` (`string`) | `MACAddress` |
| **`addStaticLease`** | `void` | `MACAddress` (`string`), `IPAddress` (`string`) | `MACAddress`, `IPAddress` |
| **`deleteStaticLease`** | `void` | `MACAddress` (`string`) | `MACAddress` |
| **`getLeases`** | `list` | `rule` (`string`) | *None* |
| **`getStaticLeases`** | `list` | `{}` *(no arguments)* | *None* |
| **`setLeaseTime`** | `void` | `leasetime` (`uint32`) | `leasetime` |
| **`setStaticLease`** | `void` | `MACAddress` (`string`), `IPAddress` (`string`), `Enable` (`bool`) | `MACAddress` |

#### Object `DHCPv4.Server.Pool.<PoolKey>.Rule.<RuleKey>.Lease` (Example: `DHCPv4.Server.Pool.default.Rule.default.Lease`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`forceRenew`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `DHCPv4.Server.Pool.<PoolKey>.Rule.<RuleKey>.Lease.<LeaseKey>` (Example: `DHCPv4.Server.Pool.default.Rule.default.Lease.02:00:00:00:04:07:01`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`forceRenew`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `DHCPv4.Server.Pool.<PoolKey>.Rule.Lease` (Example: `DHCPv4.Server.Pool.default.Rule.Lease`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`forceRenew`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `DHCPv4.Server.Pool.Rule.Lease` (Example: `DHCPv4.Server.Pool.Rule.Lease`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`forceRenew`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `DHCPv4.Server.Stats` (Example: `DHCPv4.Server.Stats`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getDoraCyclesDetails`** | `list` | `{}` *(no arguments)* | *None* |

### 2.2 `DHCPv6` Service Hierarchy
#### Object `DHCPv6.Server` (Example: `DHCPv6.Server`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`createPool`** | `void` | `name` (`string`), `interface` (`string`) | `name`, `interface` |
| **`enableDHCPv6Server`** | `void` | `enable` (`bool`) | `enable` |
| **`getDHCPv6ServerStatus`** | `string` | `{}` *(no arguments)* | *None* |
| **`getPDPrefixInformation`** | `list` | `{}` *(no arguments)* | *None* |
| **`getPDPrefixLeases`** | `list` | `{}` *(no arguments)* | *None* |

### 2.3 `DNS` Service Hierarchy
#### Object `DNS` (Example: `DNS`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`setMode`** | `void` | `mode` (`string`) | `mode` |

#### Object `DNS.Server` (Example: `DNS.Server`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`checkServer`** | `bool` | `{}` *(no arguments)* | *None* |
| **`configureCache`** | `void` | `enable` (`bool`), `maxCachedEntries` (`uint32`), `commit` (`bool`) | `enable` |
| **`deleteRoute`** | `bool` | `id` (`string`), `dns` (`string`), `commit` (`bool`) | *None* |
| **`resetMetrics`** | `void` | `{}` *(no arguments)* | *None* |
| **`setRoute`** | `bool` | `id` (`string`), `dns` (`string`), `src` (`string`), `srcmask` (`uint8`), `domain` (`string`), `metric` (`uint8`), `intf` (`string`), `commit` (`bool`), `flags` (`uint32`) | *None* |

#### Object `DNS.Server.Cache` (Example: `DNS.Server.Cache`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`dump`** | `list` | `{}` *(no arguments)* | *None* |
| **`flush`** | `void` | `{}` *(no arguments)* | *None* |

### 2.4 `DeviceInfo` Service Hierarchy
#### Object `DeviceInfo` (Example: `DeviceInfo`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`export`** | `bool` | `fileName` (`string`) | *None* |
| **`get`** | `variant` | `{}` *(no arguments)* | *None* |
| **`getPairingInfo`** | `variant` | `{}` *(no arguments)* | *None* |
| **`update`** | `bool` | `{}` *(no arguments)* | *None* |

#### Object `DeviceInfo.VendorConfigFile` (Example: `DeviceInfo.VendorConfigFile`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`Restore`** | `void` | `URL` (`string`), `Username` (`string`), `Password` (`string`), `FileSize` (`uint32`), `TargetFileName` (`string`), `CheckSumAlgorithm` (`string`), `CheckSum` (`string`) | `URL`, `Username`, `Password` |
| **`RestoreExtended`** | `void` | `URL` (`string`), `Username` (`string`), `Password` (`string`), `CACert` (`string`), `ClientCert` (`string`), `PrivateKey` (`string`), `FileSize` (`uint32`), `TargetFileName` (`string`), `CheckSumAlgorithm` (`string`), `CheckSum` (`string`) | `URL`, `Username`, `Password` |

### 2.5 `Devices` Service Hierarchy
#### Object `Devices` (Example: `Devices`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`destroyDevice`** | `bool` | `key` (`string`) | `key` |
| **`fetchDevice`** | `device_t` | `key` (`string`), `flags` (`string`) | `key` |
| **`find`** | `list` | `expression` (`variant`), `flags` (`string`) | *None* |
| **`findByIPAddress`** | `list` | `ipaddress` (`string`), `ipstatus` (`string`), `flags` (`string`) | `ipaddress` |
| **`get`** | `list` | `expression` (`variant`), `flags` (`string`) | *None* |

#### Object `Devices.Device` (Example: `Devices.Device`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addName`** | `bool` | `name` (`string`), `source` (`string`) | `name` |
| **`clearTag`** | `void` | `tag` (`string`), `expression` (`string`), `traverse` (`string`) | `tag` |
| **`delName`** | `bool` | `name` (`string`), `source` (`string`) | `name` |
| **`get`** | `device_t` | `flags` (`string`) | *None* |
| **`getFirstParameter`** | `variant` | `parameter` (`string`), `expression` (`string`), `traverse` (`string`) | `parameter` |
| **`getParameters`** | `list` | `parameter` (`string`), `expression` (`string`), `traverse` (`string`) | `parameter` |
| **`hasTag`** | `bool` | `tag` (`string`), `expression` (`string`), `traverse` (`string`) | `tag` |
| **`isAlternative`** | `bool` | `alternative` (`string`) | `alternative` |
| **`isImplemented`** | `bool` | `function` (`string`), `subObject` (`string`) | `function` |
| **`isLinkedTo`** | `bool` | `device` (`string`), `traverse` (`string`) | `device` |
| **`remove`** | `bool` | `path` (`string`) | `path` |
| **`removeAlternative`** | `bool` | `alternative` (`string`) | `alternative` |
| **`removeAlternativeRules`** | `bool` | `{}` *(no arguments)* | *None* |
| **`removeName`** | `bool` | `source` (`string`) | `source` |
| **`removeType`** | `bool` | `source` (`string`) | `source` |
| **`set`** | `bool` | `parameters` (`device_t`) | `parameters` |
| **`setAlternative`** | `bool` | `alternative` (`string`) | `alternative` |
| **`setAlternativeRules`** | `bool` | `rules` (`list`) | `rules` |
| **`setName`** | `bool` | `name` (`string`), `source` (`string`) | `name` |
| **`setTag`** | `void` | `tag` (`string`), `expression` (`string`), `traverse` (`string`) | `tag` |
| **`setType`** | `bool` | `type` (`string`), `source` (`string`) | `type` |
| **`topology`** | `variant` | `expression` (`string`), `traverse` (`string`), `flags` (`string`) | *None* |

#### Object `Devices.Device.<DeviceKey>` (Example: `Devices.Device.02:00:00:00:01:00`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addName`** | `bool` | `name` (`string`), `source` (`string`) | `name` |
| **`addService`** | `void` | `service` (`variant`) | `service` |
| **`clearTag`** | `void` | `tag` (`string`), `expression` (`string`), `traverse` (`string`) | `tag` |
| **`delName`** | `bool` | `name` (`string`), `source` (`string`) | `name` |
| **`fetchFingerprints`** | `string` | `{}` *(no arguments)* | *None* |
| **`get`** | `device_t` | `flags` (`string`) | *None* |
| **`getAddress`** | `list` | `family` (`string`) | *None* |
| **`getEventLog`** | `list` | `type` (`string`), `since` (`datetime`), `until` (`datetime`) | `type` |
| **`getFirstParameter`** | `variant` | `parameter` (`string`), `expression` (`string`), `traverse` (`string`) | `parameter` |
| **`getParameters`** | `list` | `parameter` (`string`), `expression` (`string`), `traverse` (`string`) | `parameter` |
| **`hasTag`** | `bool` | `tag` (`string`), `expression` (`string`), `traverse` (`string`) | `tag` |
| **`isAlternative`** | `bool` | `alternative` (`string`) | `alternative` |
| **`isImplemented`** | `bool` | `function` (`string`), `subObject` (`string`) | `function` |
| **`isLinkedTo`** | `bool` | `device` (`string`), `traverse` (`string`) | `device` |
| **`listLiveEventTypes`** | `list` | `{}` *(no arguments)* | *None* |
| **`listLogEventTypes`** | `list` | `{}` *(no arguments)* | *None* |
| **`performBDDLookup`** | `void` | `{}` *(no arguments)* | *None* |
| **`remove`** | `bool` | `path` (`string`) | `path` |
| **`removeAlternative`** | `bool` | `alternative` (`string`) | `alternative` |
| **`removeAlternativeRules`** | `bool` | `{}` *(no arguments)* | *None* |
| **`removeInformation`** | `void` | `type` (`string`), `source` (`string`) | `type`, `source` |
| **`removeName`** | `bool` | `source` (`string`) | `source` |
| **`removeType`** | `bool` | `source` (`string`) | `source` |
| **`ring`** | `void` | `{}` *(no arguments)* | *None* |
| **`set`** | `bool` | `parameters` (`device_t`) | `parameters` |
| **`setAlternative`** | `bool` | `alternative` (`string`) | `alternative` |
| **`setAlternativeRules`** | `bool` | `rules` (`list`) | `rules` |
| **`setInformation`** | `void` | `type` (`string`), `source` (`string`), `value` (`string`), `priority` (`uint32`) | `type`, `source` |
| **`setLocalWiFiEnable`** | `void` | `value` (`bool`) | `value` |
| **`setLocalWiFiTempEnable`** | `void` | `value` (`bool`) | `value` |
| **`setLocation`** | `bool` | `location` (`string`) | `location` |
| **`setMDNSRecord`** | `boolean` | `key` (`string`), `type` (`string`), `entry` (`string`), `value` (`string`) | `key`, `type`, `entry`, `value` |
| **`setName`** | `bool` | `name` (`string`), `source` (`string`) | `name` |
| **`setOwner`** | `bool` | `username` (`string`) | `username` |
| **`setTag`** | `void` | `tag` (`string`), `expression` (`string`), `traverse` (`string`) | `tag` |
| **`setType`** | `bool` | `type` (`string`), `source` (`string`) | `type` |
| **`startEventing`** | `void` | `name` (`string`), `types` (`string`) | `name` |
| **`startPairing`** | `void` | `{}` *(no arguments)* | *None* |
| **`stopEventing`** | `void` | `name` (`string`) | `name` |
| **`stopPairing`** | `void` | `{}` *(no arguments)* | *None* |
| **`topology`** | `variant` | `expression` (`string`), `traverse` (`string`), `flags` (`string`) | *None* |

#### Object `Devices.Device.<DeviceKey>.SSW` (Example: `Devices.Device.02:00:00:00:01:00.SSW`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`execAPI`** | `void` | `service` (`string`), `method` (`string`), `parameters` (`variant`) | `service`, `method` |
| **`unpair`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `Devices.Device.<DeviceKey>.Security` (Example: `Devices.Device.02:00:00:00:03:01.Security`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`removeScore`** | `void` | `source` (`string`) | `source` |
| **`reset`** | `void` | `score` (`string`) | *None* |
| **`setAlgorithm`** | `void` | `value` (`string`) | `value` |
| **`setScore`** | `void` | `source` (`string`), `score` (`uint32`), `priority` (`uint32`), `weight` (`uint32`) | `source`, `score` |

#### Object `Devices.Device.<DeviceKey>.Service.<ServiceKey>` (Example: `Devices.Device.uuid:caaab97d-3b4f-4e97-b117-fafcf402d7fe.Service.1`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`GetCurrentConnectionIDs`** | `uint32` | `ConnectionIDs` (`string`) | *None* |
| **`GetCurrentConnectionInfo`** | `uint32` | `ConnectionID` (`int32`), `RcsID` (`int32`), `AVTransportID` (`int32`), `ProtocolInfo` (`string`), `PeerConnectionManager` (`string`), `PeerConnectionID` (`int32`), `Direction` (`string`), `Status` (`string`) | *None* |
| **`GetMute`** | `uint32` | `InstanceID` (`uint32`), `Channel` (`string`), `CurrentMute` (`string`) | *None* |
| **`GetProtocolInfo`** | `uint32` | `Source` (`string`), `Sink` (`string`) | *None* |
| **`GetVolume`** | `uint32` | `InstanceID` (`uint32`), `Channel` (`string`), `CurrentVolume` (`string`) | *None* |
| **`GetVolumeDB`** | `uint32` | `InstanceID` (`uint32`), `Channel` (`string`), `CurrentVolume` (`string`) | *None* |
| **`ListPresets`** | `uint32` | `InstanceID` (`uint32`), `CurrentPresetNameList` (`string`) | *None* |
| **`SelectPreset`** | `uint32` | `InstanceID` (`uint32`), `PresetName` (`string`) | *None* |
| **`SetMute`** | `uint32` | `InstanceID` (`uint32`), `Channel` (`string`), `DesiredMute` (`string`) | *None* |
| **`SetVolume`** | `uint32` | `InstanceID` (`uint32`), `Channel` (`string`), `DesiredVolume` (`string`) | *None* |
| **`SetVolumeDB`** | `uint32` | `InstanceID` (`uint32`), `Channel` (`string`), `DesiredVolume` (`string`) | *None* |
| **`X_Get3DFormatter`** | `uint32` | `InstanceID` (`uint32`), `Current3DFormatter` (`string`), `Possible3DFormatter` (`string`) | *None* |
| **`X_GetSubtitle`** | `uint32` | `InstanceID` (`uint32`), `CurrentSubtitle` (`string`) | *None* |
| **`X_Set3DFormatter`** | `uint32` | `InstanceID` (`uint32`), `Desired3DFormatter` (`string`) | *None* |
| **`X_SetSubtitle`** | `uint32` | `InstanceID` (`uint32`), `DesiredSubtitle` (`string`) | *None* |

#### Object `Devices.Device.<DeviceKey>.WANAccess` (Example: `Devices.Device.02:00:00:00:03:01.WANAccess`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`block`** | `void` | `reason` (`string`) | `reason` |
| **`unblock`** | `void` | `reason` (`string`) | *None* |

#### Object `Devices.Device.<DeviceKey>.WPS` (Example: `Devices.Device.vap2g0priv.WPS`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`startPairing`** | `void` | `pin` (`string`) | *None* |
| **`stopPairing`** | `void` | `{}` *(no arguments)* | *None* |

### 2.6 `DynDNS` Service Hierarchy
#### Object `DynDNS` (Example: `DynDNS`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addHost`** | `bool` | `service` (`string`), `hostname` (`string`), `username` (`string`), `password` (`string`), `enable` (`bool`) | *None* |
| **`delHost`** | `bool` | `hostname` (`string`) | *None* |
| **`getEnableOnCgnat`** | `bool` | `{}` *(no arguments)* | *None* |
| **`getGlobalEnable`** | `bool` | `{}` *(no arguments)* | *None* |
| **`getHosts`** | `list` | `{}` *(no arguments)* | *None* |
| **`getServices`** | `list` | `{}` *(no arguments)* | *None* |
| **`setEnableOnCgnat`** | `void` | `value` (`bool`) | *None* |
| **`setGlobalEnable`** | `void` | `enable` (`bool`) | *None* |

### 2.7 `Firewall` Service Hierarchy
#### Object `Firewall` (Example: `Firewall`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`commit`** | `bool` | `{}` *(no arguments)* | *None* |
| **`deleteCustomRule`** | `bool` | `id` (`string`), `chain` (`string`) | `id` |
| **`deleteDMZ`** | `bool` | `id` (`string`) | `id` |
| **`deleteInterface`** | `void` | `id` (`string`) | `id` |
| **`deleteListEntry`** | `void` | `listName` (`string`), `entryId` (`string`) | `listName`, `entryId` |
| **`deletePinhole`** | `bool` | `id` (`string`), `origin` (`string`) | `origin` |
| **`deletePortForwarding`** | `bool` | `id` (`string`), `origin` (`string`), `destinationIPAddress` (`string`) | `origin` |
| **`deleteProtocolForwarding`** | `bool` | `id` (`string`) | `id` |
| **`deleteRedirect`** | `bool` | `id` (`string`) | `id` |
| **`enablePortForwarding`** | `void` | `id` (`string`), `origin` (`string`), `enable` (`bool`) | `id`, `origin`, `enable` |
| **`getChainPolicy`** | `string` | `chain` (`string`) | `chain` |
| **`getCustomRule`** | `list` | `id` (`string`), `chain` (`string`) | *None* |
| **`getDMZ`** | `list` | `id` (`string`) | *None* |
| **`getFirewallIPv6Level`** | `string` | `{}` *(no arguments)* | *None* |
| **`getFirewallLevel`** | `string` | `{}` *(no arguments)* | *None* |
| **`getInterface`** | `list` | `id` (`string`) | `id` |
| **`getListEntries`** | `list` | `listName` (`string`), `entryId` (`string`) | `listName` |
| **`getPinhole`** | `list` | `id` (`string`), `origin` (`string`) | *None* |
| **`getPortForwarding`** | `list` | `id` (`string`), `origin` (`string`) | *None* |
| **`getProtocolForwarding`** | `list` | `id` (`string`) | *None* |
| **`getRedirect`** | `list` | `id` (`string`) | `id` |
| **`getRespondToPing`** | `service_enable_t` | `sourceInterface` (`string`) | `sourceInterface` |
| **`getService`** | `list` | `id` (`string`) | `id` |
| **`getSpecificPinhole`** | `string` | `index` (`int32`), `destinationIPAddress` (`string`), `sourcePort` (`string`), `protocol` (`string`) | *None* |
| **`getSpecificPortForwarding`** | `string` | `index` (`int32`), `destinationIPAddress` (`string`), `sourcePort` (`string`), `protocol` (`string`), `sourceInterface` (`string`) | *None* |
| **`refreshPortForwarding`** | `string` | `id` (`string`), `origin` (`string`), `description` (`string`), `persistent` (`bool`), `leaseDuration` (`int32`) | `id`, `origin` |
| **`save`** | `bool` | `{}` *(no arguments)* | *None* |
| **`setChainPolicy`** | `void` | `chain` (`string`), `policy` (`string`) | `chain`, `policy` |
| **`setCustomRule`** | `string` | `id` (`string`), `chain` (`string`), `action` (`string`), `destinationPort` (`string`), `sourcePort` (`string`), `destinationPrefix` (`string`), `sourcePrefix` (`string`), `protocol` (`string`), `ipversion` (`int32`), `enable` (`bool`), `description` (`string`), `destinationMAC` (`string`), `sourceMAC` (`string`), `persistent` (`bool`) | `action` |
| **`setDMZ`** | `string` | `id` (`string`), `sourceInterface` (`string`), `destinationIPAddress` (`string`), `sourcePrefix` (`string`), `enable` (`bool`) | `sourceInterface`, `destinationIPAddress`, `enable` |
| **`setFirewallIPv6Level`** | `bool` | `level` (`string`) | `level` |
| **`setFirewallLevel`** | `bool` | `level` (`string`) | `level` |
| **`setInterface`** | `void` | `id` (`string`), `NATEnable` (`bool`), `StrictNATInterface` (`bool`), `SourceAddress6Spoofing` (`bool`), `SourceAddress4Spoofing` (`bool`), `IsolateInterface` (`string`), `IsNATInterface` (`bool`), `persistent` (`bool`) | `id` |
| **`setListEntry`** | `void` | `listName` (`string`), `entryId` (`string`), `destinationPrefix` (`string`), `protocol` (`string`), `enable` (`bool`), `sourcePrefix` (`string`) | `listName`, `entryId`, `destinationPrefix`, `protocol` |
| **`setNATConfiguration`** | `void` | `intf` (`string`), `natOnLan` (`bool`), `natEnable` (`bool`), `strictNat` (`bool`) | `intf` |
| **`setPinhole`** | `string` | `id` (`string`), `origin` (`string`), `sourceInterface` (`string`), `sourcePort` (`string`), `destinationPort` (`string`), `destinationIPAddress` (`string`), `sourcePrefix` (`string`), `protocol` (`string`), `ipversion` (`int32`), `enable` (`bool`), `persistent` (`bool`), `description` (`string`), `destinationMACAddress` (`string`) | `origin`, `sourceInterface`, `destinationPort`, `destinationIPAddress`, `protocol` |
| **`setPortForwarding`** | `string` | `id` (`string`), `origin` (`string`), `sourceInterface` (`string`), `externalPort` (`string`), `internalPort` (`string`), `destinationIPAddress` (`string`), `sourcePrefix` (`string`), `protocol` (`string`), `enable` (`bool`), `persistent` (`bool`), `description` (`string`), `destinationMACAddress` (`string`), `leaseDuration` (`int32`), `upnpv1Compat` (`bool`) | `origin`, `sourceInterface`, `internalPort`, `destinationIPAddress`, `protocol` |
| **`setProtocolForwarding`** | `string` | `id` (`string`), `destinationIPAddress` (`string`), `protocol` (`string`), `sourceInterface` (`string`), `sourcePrefix` (`string`), `enable` (`bool`), `persistent` (`bool`), `description` (`string`) | `id`, `destinationIPAddress`, `protocol` |
| **`setRedirect`** | `string` | `id` (`string`), `sourceInterface` (`string`), `destinationPort` (`string`), `protocol` (`string`), `ipversion` (`int32`), `enable` (`bool`) | `id`, `protocol` |
| **`setRespondToPing`** | `bool` | `sourceInterface` (`string`), `service_enable` (`service_enable_t`) | `sourceInterface`, `service_enable` |
| **`suspendPinhole`** | `void` | `id` (`string`), `origin` (`string`), `suspend` (`bool`) | `origin`, `suspend` |
| **`suspendPortForwarding`** | `void` | `id` (`string`), `origin` (`string`), `suspend` (`bool`) | `origin`, `suspend` |

#### Object `Firewall.PCP` (Example: `Firewall.PCP`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`deleteMapByName`** | `void` | `name` (`string`) | `name` |
| **`deletePeerByName`** | `void` | `name` (`string`) | `name` |
| **`getExternalIpAddress`** | `string` | `internalIpAddress` (`string`) | *None* |
| **`setMap`** | `pcp_result` | `name` (`string`), `enable` (`bool`), `protocol` (`uint32`), `internalIpAddress` (`string`), `internalPort` (`uint32`), `requestedLifetime` (`uint32`), `bootPersistent` (`bool`), `externalIpAddress` (`string`), `externalPort` (`uint32`), `remoteIpAddress` (`string`), `remotePrefixLength` (`uint8`), `remotePort` (`uint16`), `upnp_v1_compat` (`bool`) | `name`, `enable`, `protocol`, `internalIpAddress`, `internalPort`, `requestedLifetime` |
| **`setPCPServer`** | `bool` | `pcpServer` (`string`), `enable` (`bool`) | `pcpServer`, `enable` |
| **`setPeer`** | `void` | `name` (`string`), `enable` (`bool`), `protocol` (`uint32`), `internalIpAddress` (`string`), `internalPort` (`uint32`), `requestedLifetime` (`uint32`), `remoteIpAddress` (`string`), `remotePort` (`uint32`), `externalIpAddress` (`string`), `externalPort` (`uint32`) | `name`, `enable`, `protocol`, `internalIpAddress`, `internalPort`, `requestedLifetime`, `remoteIpAddress`, `remotePort` |
| **`setPortForwarding`** | `pcp_result` | `name` (`string`), `enable` (`bool`), `protocol` (`uint32`), `internalIpAddress` (`string`), `internalPort` (`uint32`), `requestedLifetime` (`uint32`), `bootPersistent` (`bool`), `externalIpAddress` (`string`), `externalPort` (`uint32`), `remoteIpAddress` (`string`), `remotePrefixLength` (`uint8`), `remotePort` (`uint16`), `upnp_v1_compat` (`bool`) | `name`, `enable`, `protocol`, `internalIpAddress`, `internalPort`, `requestedLifetime` |

### 2.8 `HTTPService` Service Hierarchy
#### Object `HTTPService` (Example: `HTTPService`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`export`** | `bool` | `{}` *(no arguments)* | *None* |
| **`getAuthenticationModes`** | `bool` | `{}` *(no arguments)* | *None* |
| **`getCurrentUser`** | `bool` | `{}` *(no arguments)* | *None* |
| **`import`** | `bool` | `{}` *(no arguments)* | *None* |
| **`setSessionTimeout`** | `bool` | `timeout` (`uint32`) | `timeout` |

### 2.9 `IPPingDiagnostics` Service Hierarchy
#### Object `IPPingDiagnostics` (Example: `IPPingDiagnostics`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`execDiagnostic`** | `void` | `ipHost` (`string`), `interface` (`string`), `numberOfRepetitions` (`uint32`), `dataBlockSize` (`uint32`), `timeout` (`uint32`), `dscp` (`uint32`), `ProtocolVersion` (`string`) | *None* |
| **`stopDiagnostic`** | `void` | `{}` *(no arguments)* | *None* |

### 2.10 `LEDs` Service Hierarchy
- *All objects under `LEDs` are data-container nodes accessed via standard PCB `get` / `set` methods.*

### 2.11 `MSS` Service Hierarchy
#### Object `MSS` (Example: `MSS`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`enableMSS`** | `void` | `enable` (`bool`) | `enable` |
| **`export`** | `void` | `{}` *(no arguments)* | *None* |
| **`import`** | `void` | `{}` *(no arguments)* | *None* |
| **`setAutoconfiguration`** | `void` | `{}` *(no arguments)* | *None* |
| **`setMaster`** | `void` | `{}` *(no arguments)* | *None* |
| **`setSlave`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `MSS.Debug` (Example: `MSS.Debug`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`inject`** | `void` | `event` (`string`), `data` (`variant`) | `event` |

### 2.12 `NMC` Service Hierarchy
#### Object `NMC` (Example: `NMC`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`backup`** | `bool` | `{}` *(no arguments)* | *None* |
| **`export`** | `void` | `{}` *(no arguments)* | *None* |
| **`factoryReset`** | `void` | `{}` *(no arguments)* | *None* |
| **`get`** | `variant` | `{}` *(no arguments)* | *None* |
| **`getLANIP`** | `void` | `Address` (`string`), `Netmask` (`string`), `DHCPEnable` (`bool`), `DHCPMinAddress` (`string`), `DHCPMaxAddress` (`string`), `LeaseTime` (`uint32`) | *None* |
| **`getVoIPConfig`** | `list` | `{}` *(no arguments)* | *None* |
| **`getWANStatus`** | `bool` | `LinkType` (`string`), `LinkState` (`string`), `MACAddress` (`string`), `Protocol` (`string`), `ConnectionState` (`string`), `LastConnectionError` (`string`), `IPAddress` (`string`), `RemoteGateway` (`string`), `DNSServers` (`string`), `IPv6Address` (`string`), `IPv6DelegatedPrefix` (`string`) | *None* |
| **`getWanModeList`** | `string` | `{}` *(no arguments)* | *None* |
| **`import`** | `void` | `{}` *(no arguments)* | *None* |
| **`reboot`** | `void` | `reason` (`string`) | *None* |
| **`reset`** | `void` | `reason` (`string`) | *None* |
| **`restore`** | `bool` | `{}` *(no arguments)* | *None* |
| **`saveflush`** | `void` | `{}` *(no arguments)* | *None* |
| **`set`** | `bool` | `parameters` (`variant`) | *None* |
| **`setLANIP`** | `void` | `Address` (`string`), `Netmask` (`string`), `DHCPEnable` (`bool`), `DHCPMinAddress` (`string`), `DHCPMaxAddress` (`string`), `LeaseTime` (`uint32`) | `Address`, `Netmask`, `DHCPEnable`, `DHCPMinAddress`, `DHCPMaxAddress` |
| **`setWanMode`** | `bool` | `WanMode` (`string`), `Username` (`string`), `Password` (`string`) | `WanMode` |
| **`shutdown`** | `void` | `reason` (`string`) | *None* |

#### Object `NMC.CaptivePortal` (Example: `NMC.CaptivePortal`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addBlockedURLsList`** | `void` | `URL` (`string`) | `URL` |
| **`getBlockEventsEnable`** | `bool` | `{}` *(no arguments)* | *None* |
| **`getBlockListSize`** | `uint32t` | `{}` *(no arguments)* | *None* |
| **`getBlockedURLs`** | `void` | `urls` (`list`), `counters` (`map`) | *None* |
| **`resetBlockedUrlsList`** | `void` | `{}` *(no arguments)* | *None* |
| **`setBlockEventsEnable`** | `void` | `enable` (`bool`) | `enable` |
| **`setBlockListSize`** | `void` | `size` (`uint32t`) | `size` |

#### Object `NMC.Devices` (Example: `NMC.Devices`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`findSSW`** | `list` | `{}` *(no arguments)* | *None* |
| **`getDevice`** | `void` | `macaddress` (`string`), `flags` (`string`) | *None* |
| **`getQoSPriority`** | `void` | `MACAddress` (`string`) | *None* |
| **`resetQoSPriority`** | `void` | `{}` *(no arguments)* | *None* |
| **`setQoSPriority`** | `void` | `MACAddress` (`string`), `Priority` (`string`) | *None* |
| **`startZTP`** | `void` | `MACAddress` (`string`) | *None* |
| **`stopZTP`** | `void` | `MACAddress` (`string`) | *None* |

#### Object `NMC.Error` (Example: `NMC.Error`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getPrimaryErrorCode`** | `string` | `{}` *(no arguments)* | *None* |

#### Object `NMC.GroupFunction` (Example: `NMC.GroupFunction`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`ResetAdminPassword`** | `void` | `{}` *(no arguments)* | *None* |
| **`factoryReset`** | `void` | `{}` *(no arguments)* | *None* |
| **`reboot`** | `void` | `{}` *(no arguments)* | *None* |
| **`wififactoryReset`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NMC.Guest` (Example: `NMC.Guest`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getGuestParam`** | `void` | `Enable` (`bool`), `Status` (`string`), `Address` (`string`), `Netmask` (`string`), `DHCPEnable` (`bool`), `DHCPMinAddress` (`string`), `DHCPMaxAddress` (`string`), `BandwidthLimitation` (`uint32`), `LeaseTime` (`uint32`) | *None* |
| **`setGuestParam`** | `void` | `Enable` (`bool`), `Address` (`string`), `Netmask` (`string`), `DHCPEnable` (`bool`), `DHCPMinAddress` (`string`), `DHCPMaxAddress` (`string`), `BandwidthLimitation` (`uint32`), `LeaseTime` (`uint32`) | *None* |

#### Object `NMC.LAN` (Example: `NMC.LAN`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addStaticRoute`** | `void` | `Name` (`string`), `Dst` (`string`), `DstLen` (`uint8`), `Gateway` (`string`), `Enable` (`bool`), `Priority` (`int32`), `MTU` (`uint32`) | `Name`, `Dst`, `DstLen`, `Gateway` |
| **`deleteStaticRoute`** | `void` | `Name` (`string`) | `Name` |
| **`getStaticRoutes`** | `staticroute_t` | `{}` *(no arguments)* | *None* |

#### Object `NMC.Migration` (Example: `NMC.Migration`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`ScheduleMigration`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NMC.Reboot` (Example: `NMC.Reboot`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`flush`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NMC.WWAN` (Example: `NMC.WWAN`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getWWanMode`** | `string` | `{}` *(no arguments)* | *None* |

#### Object `NMC.Wifi` (Example: `NMC.Wifi`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`debug`** | `void` | `{}` *(no arguments)* | *None* |
| **`get`** | `variant` | `{}` *(no arguments)* | *None* |
| **`getStats`** | `void` | `RxBytes` (`uint32_t`), `TxBytes` (`uint32_t`) | *None* |
| **`restoreAccessPoint`** | `bool` | `AccessPoint` (`string`) | `AccessPoint` |
| **`set`** | `void` | `Enable` (`bool`), `Status` (`bool`), `ConfigurationMode` (`bool`), `TriggerAutoChannelSelection` (`bool`), `TempEnable` (`bool`) | *None* |
| **`setEnable`** | `void` | `value` (`bool`), `temporary` (`bool`), `source` (`string`) | `value` |
| **`setInternal`** | `void` | `EnableTarget` (`string`) | *None* |
| **`setScheduler`** | `void` | `Scheduler` (`bool`) | *None* |
| **`setSchedulingEnabled`** | `void` | `SchedulingEnabled` (`bool`) | *None* |
| **`setStatus`** | `void` | `Status` (`bool`) | *None* |
| **`setWPSEnable`** | `void` | `enable` (`bool`) | *None* |
| **`startAutoChannelSelection`** | `void` | `{}` *(no arguments)* | *None* |
| **`startPairing`** | `void` | `clientPIN` (`string`) | *None* |
| **`stopPairing`** | `void` | `{}` *(no arguments)* | *None* |
| **`toggleEnable`** | `void` | `temporary` (`bool`), `source` (`string`) | *None* |
| **`wififactoryReset`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NMC.Wifi.WPS` (Example: `NMC.Wifi.WPS`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`generateSelfPIN`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NMC.WlanTimer` (Example: `NMC.WlanTimer`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`disableActivationTimer`** | `void` | `InterfaceName` (`string`) | *None* |
| **`getActivationTimer`** | `uint32` | `InterfaceName` (`string`) | *None* |
| **`setActivationTimer`** | `void` | `InterfaceName` (`string`), `Timeout` (`uint32`) | *None* |
| **`setActivationTimerSec`** | `void` | `InterfaceName` (`string`), `Timeout` (`uint32`) | *None* |

### 2.13 `NeMo` Service Hierarchy
#### Object `NeMo` (Example: `NeMo`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`linkIntfs`** | `void` | `ulintf` (`string`), `llintf` (`string`) | *None* |
| **`loadMIB`** | `void` | `odlfile` (`string`) | *None* |
| **`unlinkIntfs`** | `void` | `ulintf` (`string`), `llintf` (`string`) | *None* |
| **`unloadMIB`** | `void` | `odlfile` (`string`) | *None* |

#### Object `NeMo.Intf` (Example: `NeMo.Intf`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`clearFlag`** | `void` | `flag` (`string`), `condition` (`string`), `traverse` (`string`) | *None* |
| **`closeQuery`** | `void` | `subscriber` (`string`) | *None* |
| **`csiFinish`** | `void` | `id` (`uint32`) | *None* |
| **`csiRegister`** | `void` | `func` (`string`) | *None* |
| **`csiUnregister`** | `void` | `func` (`string`) | *None* |
| **`getFirstParameter`** | `string` | `name` (`string`), `flag` (`string`), `traverse` (`string`) | *None* |
| **`getIntfs`** | `list` | `flag` (`string`), `traverse` (`string`) | *None* |
| **`getMIBs`** | `void` | `mibs` (`string`), `flag` (`string`), `traverse` (`string`) | *None* |
| **`getParameters`** | `string` | `name` (`string`), `flag` (`string`), `traverse` (`string`) | *None* |
| **`hasFlag`** | `bool` | `flag` (`string`), `condition` (`string`), `traverse` (`string`) | *None* |
| **`isLinkedTo`** | `bool` | `target` (`string`), `traverse` (`string`) | *None* |
| **`isUp`** | `bool` | `flag` (`string`), `traverse` (`string`) | *None* |
| **`luckyIntf`** | `string` | `flag` (`string`), `traverse` (`string`) | *None* |
| **`openQuery`** | `uint32` | `subscriber` (`string`) | *None* |
| **`setFirstParameter`** | `void` | `name` (`string`), `value` (`string`), `flag` (`string`), `traverse` (`string`) | *None* |
| **`setFlag`** | `void` | `flag` (`string`), `condition` (`string`), `traverse` (`string`) | *None* |
| **`setMIBs`** | `void` | `mibs` (`string`) | *None* |
| **`setParameters`** | `void` | `name` (`string`), `value` (`string`), `flag` (`string`), `traverse` (`string`) | *None* |

#### Object `NeMo.Intf.<IntfKey>` (Example: `NeMo.Intf.lo`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`DFS_drvdbg`** | `int32` | `dbg_action` (`string`) | *None* |
| **`apDelayUpDone`** | `void` | `{}` *(no arguments)* | *None* |
| **`cleanStation`** | `void` | `macaddress` (`string`) | *None* |
| **`clearFlag`** | `void` | `flag` (`string`), `condition` (`string`), `traverse` (`string`) | *None* |
| **`clearNetDevFlag`** | `void` | `flags` (`string`) | `flags` |
| **`closeQuery`** | `void` | `subscriber` (`string`) | *None* |
| **`configureConnection`** | `void` | `apn` (`string`), `username` (`string`), `password` (`string`) | *None* |
| **`copy`** | `void` | `name` (`string`) | `name` |
| **`csiFinish`** | `void` | `id` (`uint32`) | *None* |
| **`csiRegister`** | `void` | `func` (`string`) | *None* |
| **`csiUnregister`** | `void` | `func` (`string`) | *None* |
| **`delNeighbourAP`** | `void` | `BSSID` (`string`) | *None* |
| **`getAddrs`** | `list` | `flag` (`string`), `traverse` (`string`) | *None* |
| **`getDHCPOption`** | `variant` | `type` (`string`), `tag` (`uint8`), `traverse` (`string`) | *None* |
| **`getDSLChannelStats`** | `void` | `{}` *(no arguments)* | *None* |
| **`getDSLLineStats`** | `void` | `{}` *(no arguments)* | *None* |
| **`getDSLStats`** | `void` | `{}` *(no arguments)* | *None* |
| **`getFarAssociatedDevicesCount`** | `uint32` | `threshold` (`int32`) | *None* |
| **`getFirstParameter`** | `string` | `name` (`string`), `flag` (`string`), `traverse` (`string`) | *None* |
| **`getIntfs`** | `list` | `flag` (`string`), `traverse` (`string`) | *None* |
| **`getLatestPower`** | `variant` | `{}` *(no arguments)* | *None* |
| **`getMIBs`** | `void` | `mibs` (`string`), `flag` (`string`), `traverse` (`string`) | *None* |
| **`getNetDevStats`** | `void` | `{}` *(no arguments)* | *None* |
| **`getParameters`** | `string` | `name` (`string`), `flag` (`string`), `traverse` (`string`) | *None* |
| **`getPerAntennaRssi`** | `void` | `{}` *(no arguments)* | *None* |
| **`getPinType`** | `string` | `{}` *(no arguments)* | *None* |
| **`getProbeRequests`** | `void` | `fromTime` (`datetime`) | *None* |
| **`getRAOptions`** | `void` | `tag` (`uint8`), `traverse` (`string`) | `tag` |
| **`getRARouters`** | `void` | `traverse` (`string`) | *None* |
| **`getRadioAirStats`** | `void` | `{}` *(no arguments)* | *None* |
| **`getRadioStats`** | `void` | `{}` *(no arguments)* | *None* |
| **`getSSIDStats`** | `void` | `{}` *(no arguments)* | *None* |
| **`getScanResults`** | `list` | `results` (`variant`) | *None* |
| **`getSpectrumInfo`** | `void` | `update` (`bool`) | *None* |
| **`getStationStats`** | `void` | `{}` *(no arguments)* | *None* |
| **`getStatusHistogram`** | `variant` | `{}` *(no arguments)* | *None* |
| **`getXDSLNoiseMeasure`** | `void` | `typeMeasure` (`string`) | `typeMeasure` |
| **`hasFlag`** | `bool` | `flag` (`string`), `condition` (`string`), `traverse` (`string`) | *None* |
| **`isLinkedTo`** | `bool` | `target` (`string`), `traverse` (`string`) | *None* |
| **`isUp`** | `bool` | `flag` (`string`), `traverse` (`string`) | *None* |
| **`kickStation`** | `void` | `macaddress` (`string`) | *None* |
| **`kickStationReason`** | `void` | `macaddress` (`string`), `reason` (`int32`) | *None* |
| **`luckyAddr`** | `void` | `flag` (`string`), `traverse` (`string`) | *None* |
| **`luckyAddrAddress`** | `string` | `flag` (`string`), `traverse` (`string`) | *None* |
| **`luckyIntf`** | `string` | `flag` (`string`), `traverse` (`string`) | *None* |
| **`oamPing`** | `bool` | `{}` *(no arguments)* | *None* |
| **`openQuery`** | `uint32` | `subscriber` (`string`) | *None* |
| **`rebind`** | `void` | `numberOfRebind` (`int32`), `delay` (`int32`), `reason` (`string`) | *None* |
| **`refreshNetDev`** | `void` | `{}` *(no arguments)* | *None* |
| **`renew`** | `void` | `numberOfRenew` (`int32`), `delay` (`int32`), `reason` (`string`) | *None* |
| **`resetPin`** | `void` | `puk` (`string`), `newpin` (`string`) | *None* |
| **`restart`** | `void` | `reason` (`string`) | *None* |
| **`scan`** | `list` | `SSID` (`string`), `channels` (`string`), `minRssi` (`int`), `scanReason` (`string`), `forceFast` (`bool`), `updateUsage` (`bool`) | *None* |
| **`scanCombinedData`** | `void` | `SSID` (`string`), `channels` (`string`), `minRssi` (`int`), `scanReason` (`string`), `forceFast` (`bool`) | *None* |
| **`sendBssTransferRequest`** | `bool` | `mac` (`string`), `target` (`string`), `class` (`int`), `channel` (`int`), `wait` (`int`), `retries` (`int`), `bssidInfo` (`uint32`), `transitionReason` (`int`) | *None* |
| **`sendPublicAction`** | `bool` | `mac` (`string`), `oui` (`string`), `type` (`uint8`), `subtype` (`uint8`), `channel` (`uint8`), `data` (`string`), `numberOfRetries` (`uint32`), `retryDelayInterval` (`uint32`) | *None* |
| **`sendRemoteMeasumentRequest`** | `bool` | `mac` (`string`), `bssid` (`string`), `class` (`uint32`), `channel` (`uint32`), `timeout` (`uint32`), `ssid` (`string`) | *None* |
| **`setChanspec`** | `void` | `channel` (`uint16`), `bandwidth` (`string`), `frequency` (`string`), `reason` (`string`), `direct` (`bool`), `reasonDetails` (`string`) | *None* |
| **`setFirstParameter`** | `void` | `name` (`string`), `value` (`string`), `flag` (`string`), `traverse` (`string`) | *None* |
| **`setFlag`** | `void` | `flag` (`string`), `condition` (`string`), `traverse` (`string`) | *None* |
| **`setMIBs`** | `void` | `mibs` (`string`) | *None* |
| **`setNetDevFlag`** | `void` | `flags` (`string`) | `flags` |
| **`setParameters`** | `void` | `name` (`string`), `value` (`string`), `flag` (`string`), `traverse` (`string`) | *None* |
| **`setPin`** | `void` | `pin` (`string`) | *None* |
| **`setTechnologyPreference`** | `void` | `tech` (`string`) | *None* |
| **`setWLANConfig`** | `void` | `mibs` (`string`) | *None* |
| **`startAutoChannelSelection`** | `void` | `{}` *(no arguments)* | *None* |
| **`startDFSclear`** | `void` | `{}` *(no arguments)* | *None* |
| **`startScan`** | `void` | `SSID` (`string`), `channels` (`string`), `scanReason` (`string`), `forceFast` (`bool`) | *None* |
| **`stopDFSclear`** | `void` | `{}` *(no arguments)* | *None* |
| **`stopScan`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.Intf.<IntfKey>.BackgroundScanner` (Example: `NeMo.Intf.rad2g0.BackgroundScanner`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getAirtimeResults`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.Intf.<IntfKey>.ChannelMgt` (Example: `NeMo.Intf.rad2g0.ChannelMgt`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getAverageChannelMeasurement`** | `void` | `{}` *(no arguments)* | *None* |
| **`getBandScores`** | `void` | `{}` *(no arguments)* | *None* |
| **`getLatestChannelMeasurement`** | `void` | `{}` *(no arguments)* | *None* |
| **`performSelection`** | `void` | `{}` *(no arguments)* | *None* |
| **`retrievePerformanceLog`** | `void` | `reset` (`bool`) | *None* |

#### Object `NeMo.Intf.<IntfKey>.ChannelMgt.BgDfs` (Example: `NeMo.Intf.rad2g0.ChannelMgt.BgDfs`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`block`** | `void` | `name` (`string`) | *None* |
| **`startBgDfsClear`** | `void` | `channel` (`int`), `bandwidth` (`int`) | *None* |
| **`stopBgDfsClear`** | `void` | `{}` *(no arguments)* | *None* |
| **`unblock`** | `void` | `name` (`string`) | *None* |

#### Object `NeMo.Intf.<IntfKey>.ChannelMgt.Stats` (Example: `NeMo.Intf.rad2g0.ChannelMgt.Stats`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`resetCsmStats`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.Intf.<IntfKey>.ErrorToggleStats` (Example: `NeMo.Intf.vap2g0priv.ErrorToggleStats`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`resetStats`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.Intf.<IntfKey>.InterferenceMonitor` (Example: `NeMo.Intf.rad2g0.InterferenceMonitor`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getInterferenceHistory`** | `void` | `{}` *(no arguments)* | *None* |
| **`getInterferenceInfo`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.Intf.<IntfKey>.MACFiltering` (Example: `NeMo.Intf.vap2g0priv.MACFiltering`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addEntry`** | `void` | `mac` (`string`) | *None* |
| **`addTempEntry`** | `void` | `mac` (`string`) | *None* |
| **`delEntry`** | `void` | `mac` (`string`) | *None* |
| **`delTempEntry`** | `void` | `mac` (`string`) | *None* |

#### Object `NeMo.Intf.<IntfKey>.NaStaMonitor` (Example: `NeMo.Intf.rad2g0.NaStaMonitor`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`clearNonAssociatedDevices`** | `void` | `{}` *(no arguments)* | *None* |
| **`createMonitorDevice`** | `void` | `macaddress` (`string`) | *None* |
| **`createNonAssociatedDevice`** | `void` | `macaddress` (`string`) | *None* |
| **`deleteMonitorDevice`** | `void` | `macaddress` (`string`) | *None* |
| **`deleteNonAssociatedDevice`** | `void` | `macaddress` (`string`) | *None* |
| **`getNaStationStats`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.Intf.<IntfKey>.ProbeFiltering` (Example: `NeMo.Intf.vap2g0priv.ProbeFiltering`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addTempEntry`** | `void` | `mac` (`string`) | *None* |
| **`delTempEntry`** | `void` | `mac` (`string`) | *None* |

#### Object `NeMo.Intf.<IntfKey>.Query` (Example: `NeMo.Intf.lo.Query`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getResult`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.Intf.<IntfKey>.Query.<QueryKey>` (Example: `NeMo.Intf.lo.Query.44`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getResult`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.Intf.<IntfKey>.RadCaps` (Example: `NeMo.Intf.rad2g0.RadCaps`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`Disable`** | `void` | `capability` (`string`) | *None* |
| **`Enable`** | `void` | `capability` (`string`) | *None* |

#### Object `NeMo.Intf.<IntfKey>.RssiEventing` (Example: `NeMo.Intf.vap2g0priv.RssiEventing`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getShortHistoryStats`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.Intf.<IntfKey>.Sensing` (Example: `NeMo.Intf.rad2g0.Sensing`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addClient`** | `void` | `macAddr` (`string`), `interval` (`uint32`) | *None* |
| **`csiStats`** | `void` | `{}` *(no arguments)* | *None* |
| **`delClient`** | `void` | `macAddr` (`string`) | *None* |
| **`resetStats`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.Intf.<IntfKey>.StaHistogram` (Example: `NeMo.Intf.vap2g0priv.StaHistogram`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`clearStaHistograms`** | `void` | `{}` *(no arguments)* | *None* |
| **`getAllStaHistograms`** | `void` | `{}` *(no arguments)* | *None* |
| **`getCurrentStaHistograms`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.Intf.<IntfKey>.StaKickOnError` (Example: `NeMo.Intf.vap2g0priv.StaKickOnError`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`debug`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.Intf.<IntfKey>.TrafficMonitor` (Example: `NeMo.Intf.rad2g0.TrafficMonitor`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getBusyStatus`** | `variant` | `{}` *(no arguments)* | *None* |
| **`getHistogram`** | `variant` | `{}` *(no arguments)* | *None* |
| **`getTrafficInformation`** | `variant` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.Intf.<IntfKey>.Vendor.Logging` (Example: `NeMo.Intf.rad2g0.Vendor.Logging`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`doneLog`** | `void` | `{}` *(no arguments)* | *None* |
| **`logState`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.Intf.<IntfKey>.Vendor.Trap` (Example: `NeMo.Intf.rad2g0.Vendor.Trap`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`reportTrap`** | `bool` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.Intf.<IntfKey>.VendorIEs` (Example: `NeMo.Intf.vap2g0priv.VendorIEs`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`createVendorIE`** | `void` | `oui` (`string`), `data` (`string`), `frame_type` (`string`) | *None* |
| **`deleteVendorIE`** | `void` | `oui` (`string`), `data` (`string`) | *None* |

#### Object `NeMo.Intf.<IntfKey>.WPS` (Example: `NeMo.Intf.vap2g0priv.WPS`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`InitiateWPSPBC`** | `uint32` | `clientPIN` (`string`) | *None* |
| **`InitiateWPSPin`** | `uint32` | `clientPIN` (`string`) | *None* |
| **`cancelPairing`** | `void` | `{}` *(no arguments)* | *None* |
| **`generateSelfPIN`** | `string` | `{}` *(no arguments)* | *None* |
| **`pushButton`** | `uint32` | `clientPIN` (`string`) | *None* |

#### Object `NeMo.Intf.Query` (Example: `NeMo.Intf.Query`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getResult`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.MIB.<MIBKey>.DataModel` (Example: `NeMo.MIB.6rd.DataModel`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`DFS_drvdbg`** | `int32` | `dbg_action` (`string`) | *None* |
| **`apDelayUpDone`** | `void` | `{}` *(no arguments)* | *None* |
| **`cleanStation`** | `void` | `macaddress` (`string`) | *None* |
| **`clearNetDevFlag`** | `void` | `flags` (`string`) | `flags` |
| **`configureConnection`** | `void` | `apn` (`string`), `username` (`string`), `password` (`string`) | *None* |
| **`copy`** | `void` | `name` (`string`) | `name` |
| **`delNeighbourAP`** | `void` | `BSSID` (`string`) | *None* |
| **`getAddrs`** | `list` | `flag` (`string`), `traverse` (`string`) | *None* |
| **`getDHCPOption`** | `variant` | `type` (`string`), `tag` (`uint8`), `traverse` (`string`) | *None* |
| **`getDSLChannelStats`** | `void` | `{}` *(no arguments)* | *None* |
| **`getDSLLineStats`** | `void` | `{}` *(no arguments)* | *None* |
| **`getDSLStats`** | `void` | `{}` *(no arguments)* | *None* |
| **`getFarAssociatedDevicesCount`** | `uint32` | `threshold` (`int32`) | *None* |
| **`getLatestPower`** | `variant` | `{}` *(no arguments)* | *None* |
| **`getNetDevStats`** | `void` | `{}` *(no arguments)* | *None* |
| **`getPerAntennaRssi`** | `void` | `{}` *(no arguments)* | *None* |
| **`getPinType`** | `string` | `{}` *(no arguments)* | *None* |
| **`getProbeRequests`** | `void` | `fromTime` (`datetime`) | *None* |
| **`getRAOptions`** | `void` | `tag` (`uint8`), `traverse` (`string`) | `tag` |
| **`getRARouters`** | `void` | `traverse` (`string`) | *None* |
| **`getRadioAirStats`** | `void` | `{}` *(no arguments)* | *None* |
| **`getRadioStats`** | `void` | `{}` *(no arguments)* | *None* |
| **`getSSIDStats`** | `void` | `{}` *(no arguments)* | *None* |
| **`getScanResults`** | `list` | `results` (`variant`) | *None* |
| **`getSpectrumInfo`** | `void` | `update` (`bool`) | *None* |
| **`getStationStats`** | `void` | `{}` *(no arguments)* | *None* |
| **`getStats`** | `void` | `stats` (`variant`) | *None* |
| **`getStatusHistogram`** | `variant` | `{}` *(no arguments)* | *None* |
| **`getXDSLNoiseMeasure`** | `void` | `typeMeasure` (`string`) | `typeMeasure` |
| **`kickStation`** | `void` | `macaddress` (`string`) | *None* |
| **`kickStationReason`** | `void` | `macaddress` (`string`), `reason` (`int32`) | *None* |
| **`luckyAddr`** | `void` | `flag` (`string`), `traverse` (`string`) | *None* |
| **`luckyAddrAddress`** | `string` | `flag` (`string`), `traverse` (`string`) | *None* |
| **`oamPing`** | `bool` | `{}` *(no arguments)* | *None* |
| **`rebind`** | `void` | `numberOfRebind` (`int32`), `delay` (`int32`), `reason` (`string`) | *None* |
| **`refreshNetDev`** | `void` | `{}` *(no arguments)* | *None* |
| **`renew`** | `void` | `numberOfRenew` (`int32`), `delay` (`int32`), `reason` (`string`) | *None* |
| **`resetPin`** | `void` | `puk` (`string`), `newpin` (`string`) | *None* |
| **`restart`** | `void` | `reason` (`string`) | *None* |
| **`roamTo`** | `variant` | `bssid` (`string`), `tries` (`int32`), `timeoutInSec` (`int32`) | `bssid` |
| **`scan`** | `list` | `SSID` (`string`), `channels` (`string`), `minRssi` (`int`), `scanReason` (`string`), `forceFast` (`bool`), `updateUsage` (`bool`) | *None* |
| **`scanCombinedData`** | `void` | `SSID` (`string`), `channels` (`string`), `minRssi` (`int`), `scanReason` (`string`), `forceFast` (`bool`) | *None* |
| **`sendBssTransferRequest`** | `bool` | `mac` (`string`), `target` (`string`), `class` (`int`), `channel` (`int`), `wait` (`int`), `retries` (`int`), `bssidInfo` (`uint32`), `transitionReason` (`int`) | *None* |
| **`sendPublicAction`** | `bool` | `mac` (`string`), `oui` (`string`), `type` (`uint8`), `subtype` (`uint8`), `channel` (`uint8`), `data` (`string`), `numberOfRetries` (`uint32`), `retryDelayInterval` (`uint32`) | *None* |
| **`sendRemoteMeasumentRequest`** | `bool` | `mac` (`string`), `bssid` (`string`), `class` (`uint32`), `channel` (`uint32`), `timeout` (`uint32`), `ssid` (`string`) | *None* |
| **`setChanspec`** | `void` | `channel` (`uint16`), `bandwidth` (`string`), `frequency` (`string`), `reason` (`string`), `direct` (`bool`), `reasonDetails` (`string`) | *None* |
| **`setNetDevFlag`** | `void` | `flags` (`string`) | `flags` |
| **`setPin`** | `void` | `pin` (`string`) | *None* |
| **`setSFP_TXDisable`** | `void` | `value` (`bool`) | *None* |
| **`setTechnologyPreference`** | `void` | `tech` (`string`) | *None* |
| **`setWLANConfig`** | `void` | `mibs` (`string`) | *None* |
| **`startAutoChannelSelection`** | `void` | `{}` *(no arguments)* | *None* |
| **`startDFSclear`** | `void` | `{}` *(no arguments)* | *None* |
| **`startScan`** | `void` | `SSID` (`string`), `channels` (`string`), `scanReason` (`string`), `forceFast` (`bool`) | *None* |
| **`stopDFSclear`** | `void` | `{}` *(no arguments)* | *None* |
| **`stopScan`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.MIB.<MIBKey>.DataModel.BackgroundScanner` (Example: `NeMo.MIB.wlanradio.DataModel.BackgroundScanner`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getAirtimeResults`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.MIB.<MIBKey>.DataModel.ChannelMgt` (Example: `NeMo.MIB.wlanradio.DataModel.ChannelMgt`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getAverageChannelMeasurement`** | `void` | `{}` *(no arguments)* | *None* |
| **`getBandScores`** | `void` | `{}` *(no arguments)* | *None* |
| **`getLatestChannelMeasurement`** | `void` | `{}` *(no arguments)* | *None* |
| **`performSelection`** | `void` | `{}` *(no arguments)* | *None* |
| **`retrievePerformanceLog`** | `void` | `reset` (`bool`) | *None* |

#### Object `NeMo.MIB.<MIBKey>.DataModel.ChannelMgt.BgDfs` (Example: `NeMo.MIB.wlanradio.DataModel.ChannelMgt.BgDfs`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`block`** | `void` | `name` (`string`) | *None* |
| **`startBgDfsClear`** | `void` | `channel` (`int`), `bandwidth` (`int`) | *None* |
| **`stopBgDfsClear`** | `void` | `{}` *(no arguments)* | *None* |
| **`unblock`** | `void` | `name` (`string`) | *None* |

#### Object `NeMo.MIB.<MIBKey>.DataModel.ChannelMgt.Stats` (Example: `NeMo.MIB.wlanradio.DataModel.ChannelMgt.Stats`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`resetCsmStats`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.MIB.<MIBKey>.DataModel.EndpointMonitoring` (Example: `NeMo.MIB.wlanendpoint.DataModel.EndpointMonitoring`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getEpInfo`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.MIB.<MIBKey>.DataModel.ErrorToggleStats` (Example: `NeMo.MIB.wlanvap.DataModel.ErrorToggleStats`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`resetStats`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.MIB.<MIBKey>.DataModel.InterferenceMonitor` (Example: `NeMo.MIB.wlanradio.DataModel.InterferenceMonitor`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getInterferenceHistory`** | `void` | `{}` *(no arguments)* | *None* |
| **`getInterferenceInfo`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.MIB.<MIBKey>.DataModel.MACFiltering` (Example: `NeMo.MIB.wlanvap.DataModel.MACFiltering`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addEntry`** | `void` | `mac` (`string`) | *None* |
| **`addTempEntry`** | `void` | `mac` (`string`) | *None* |
| **`delEntry`** | `void` | `mac` (`string`) | *None* |
| **`delTempEntry`** | `void` | `mac` (`string`) | *None* |

#### Object `NeMo.MIB.<MIBKey>.DataModel.NaStaMonitor` (Example: `NeMo.MIB.wlanradio.DataModel.NaStaMonitor`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`clearNonAssociatedDevices`** | `void` | `{}` *(no arguments)* | *None* |
| **`createMonitorDevice`** | `void` | `macaddress` (`string`) | *None* |
| **`createNonAssociatedDevice`** | `void` | `macaddress` (`string`) | *None* |
| **`deleteMonitorDevice`** | `void` | `macaddress` (`string`) | *None* |
| **`deleteNonAssociatedDevice`** | `void` | `macaddress` (`string`) | *None* |
| **`getNaStationStats`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.MIB.<MIBKey>.DataModel.ProbeFiltering` (Example: `NeMo.MIB.wlanvap.DataModel.ProbeFiltering`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addTempEntry`** | `void` | `mac` (`string`) | *None* |
| **`delTempEntry`** | `void` | `mac` (`string`) | *None* |

#### Object `NeMo.MIB.<MIBKey>.DataModel.RadCaps` (Example: `NeMo.MIB.wlanradio.DataModel.RadCaps`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`Disable`** | `void` | `capability` (`string`) | *None* |
| **`Enable`** | `void` | `capability` (`string`) | *None* |

#### Object `NeMo.MIB.<MIBKey>.DataModel.RoamConfig` (Example: `NeMo.MIB.wlanendpoint.DataModel.RoamConfig`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addEssAccessPointList`** | `void` | `EssAccessPoints` (`list`) | *None* |
| **`forceStateExecution`** | `void` | `{}` *(no arguments)* | *None* |
| **`getDebug`** | `void` | `{}` *(no arguments)* | *None* |
| **`getLatestRoamAps`** | `void` | `{}` *(no arguments)* | *None* |
| **`getStoredAps`** | `void` | `{}` *(no arguments)* | *None* |
| **`triggerRoam`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.MIB.<MIBKey>.DataModel.RssiEventing` (Example: `NeMo.MIB.wlanvap.DataModel.RssiEventing`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getShortHistoryStats`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.MIB.<MIBKey>.DataModel.Sensing` (Example: `NeMo.MIB.wlanradio.DataModel.Sensing`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addClient`** | `void` | `macAddr` (`string`), `interval` (`uint32`) | *None* |
| **`csiStats`** | `void` | `{}` *(no arguments)* | *None* |
| **`delClient`** | `void` | `macAddr` (`string`) | *None* |
| **`resetStats`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.MIB.<MIBKey>.DataModel.StaHistogram` (Example: `NeMo.MIB.wlanvap.DataModel.StaHistogram`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`clearStaHistograms`** | `void` | `{}` *(no arguments)* | *None* |
| **`getAllStaHistograms`** | `void` | `{}` *(no arguments)* | *None* |
| **`getCurrentStaHistograms`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.MIB.<MIBKey>.DataModel.StaKickOnError` (Example: `NeMo.MIB.wlanvap.DataModel.StaKickOnError`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`debug`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.MIB.<MIBKey>.DataModel.TrafficMonitor` (Example: `NeMo.MIB.wlanradio.DataModel.TrafficMonitor`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getBusyStatus`** | `variant` | `{}` *(no arguments)* | *None* |
| **`getHistogram`** | `variant` | `{}` *(no arguments)* | *None* |
| **`getTrafficInformation`** | `variant` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.MIB.<MIBKey>.DataModel.Vendor.Logging` (Example: `NeMo.MIB.wlanbcmrad.DataModel.Vendor.Logging`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`doneLog`** | `void` | `{}` *(no arguments)* | *None* |
| **`logState`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.MIB.<MIBKey>.DataModel.Vendor.Trap` (Example: `NeMo.MIB.wlanbcmrad.DataModel.Vendor.Trap`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`reportTrap`** | `bool` | `{}` *(no arguments)* | *None* |

#### Object `NeMo.MIB.<MIBKey>.DataModel.VendorIEs` (Example: `NeMo.MIB.wlanvap.DataModel.VendorIEs`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`createVendorIE`** | `void` | `oui` (`string`), `data` (`string`), `frame_type` (`string`) | *None* |
| **`deleteVendorIE`** | `void` | `oui` (`string`), `data` (`string`) | *None* |

#### Object `NeMo.MIB.<MIBKey>.DataModel.WPS` (Example: `NeMo.MIB.wlanendpoint.DataModel.WPS`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`InitiateWPSPBC`** | `uint32` | `clientPIN` (`string`) | *None* |
| **`InitiateWPSPin`** | `uint32` | `clientPIN` (`string`) | *None* |
| **`cancelPairing`** | `void` | `{}` *(no arguments)* | *None* |
| **`generateSelfPIN`** | `string` | `{}` *(no arguments)* | *None* |
| **`pushButton`** | `void` | `ssid` (`string`), `bssid` (`string`), `clientPIN` (`string`) | *None* |

#### Object `NeMo.Module.<ModuleKey>` (Example: `NeMo.Module.wlan`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addVendor`** | `void` | `root` (`string`), `suffix` (`string`), `flag` (`string`), `dst` (`string`), `isPWHM` (`bool`) | `root` |
| **`deleteVendor`** | `void` | `root` (`string`) | `root` |

### 2.14 `NetMaster` Service Hierarchy
#### Object `NetMaster` (Example: `NetMaster`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addWANMode`** | `void` | `wanmode` (`string`) | `wanmode` |
| **`delWANMode`** | `void` | `wanmode` (`string`) | `wanmode` |
| **`export`** | `void` | `filename` (`string`) | *None* |
| **`getInterfaceConfig`** | `map` | `name` (`string`) | `name` |
| **`getWANMode`** | `string` | `{}` *(no arguments)* | *None* |
| **`getWANModeList`** | `list` | `{}` *(no arguments)* | *None* |
| **`import`** | `void` | `{}` *(no arguments)* | *None* |
| **`renameWANMode`** | `void` | `wanmode` (`string`), `new_wanmode` (`string`) | `wanmode` |
| **`setInterfaceConfig`** | `void` | `name` (`string`), `interfacetype` (`string`), `configs` (`map`) | `name`, `interfacetype`, `configs` |
| **`setWANMode`** | `void` | `wanmode` (`string`), `username` (`string`), `password` (`string`) | `wanmode` |
| **`shutdownWANMode`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `NetMaster.DialOnPlug` (Example: `NetMaster.DialOnPlug`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`get`** | `variant` | `{}` *(no arguments)* | *None* |
| **`set`** | `bool` | `parameters` (`variant`) | *None* |

#### Object `NetMaster.IPv6.IPv6rd` (Example: `NetMaster.IPv6.IPv6rd`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`get`** | `variant` | `{}` *(no arguments)* | *None* |
| **`set`** | `bool` | `parameters` (`variant`) | *None* |

#### Object `NetMaster.IPv6.IPv6rd.InterfaceSetting` (Example: `NetMaster.IPv6.IPv6rd.InterfaceSetting`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`get`** | `variant` | `{}` *(no arguments)* | *None* |
| **`set`** | `bool` | `parameters` (`variant`) | *None* |

#### Object `NetMaster.IPv6.IPv6rd.InterfaceSetting.<InterfaceSettingKey>` (Example: `NetMaster.IPv6.IPv6rd.InterfaceSetting.static`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`get`** | `variant` | `{}` *(no arguments)* | *None* |
| **`set`** | `bool` | `parameters` (`variant`) | *None* |

#### Object `NetMaster.LAN` (Example: `NetMaster.LAN`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addBridge`** | `void` | `Name` (`string`) | `Name` |
| **`removeBridge`** | `void` | `Name` (`string`) | `Name` |

#### Object `NetMaster.LAN.<LANKey>` (Example: `NetMaster.LAN.default`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addBridge`** | `void` | `Name` (`string`) | `Name` |
| **`removeBridge`** | `void` | `Name` (`string`) | `Name` |

#### Object `NetMaster.LAN.<LANKey>.Bridge` (Example: `NetMaster.LAN.default.Bridge`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addIntf`** | `void` | `Intf` (`string`) | `Intf` |
| **`getIPv4`** | `void` | `Address` (`string`), `PrefixLength` (`uint8`), `DHCPEnable` (`bool`), `DHCPMinAddress` (`string`), `DHCPMaxAddress` (`string`), `LeaseTime` (`uint32`), `DNSServers` (`string`), `NTPServers` (`string`), `DomainSearchList` (`string`), `Enable` (`bool`), `AllowPublic` (`bool`), `NATEnable` (`bool`), `DHCPAuthoritative` (`bool`) | *None* |
| **`getIPv6Configuration`** | `void` | `Name` (`string`), `Address` (`string`), `PrefixLength` (`uint8`), `Intf` (`string`), `SubnetOffset` (`uint8`), `DHCPEnable` (`bool`), `DHCPIAPDEnable` (`bool`), `DHCPIANAEnable` (`bool`), `DNSServers` (`string`), `NTPServers` (`string`), `Enable` (`bool`) | `Name` |
| **`removeHostName`** | `void` | `Key` (`string`) | `Key` |
| **`removeIntf`** | `void` | `Intf` (`string`) | `Intf` |
| **`setHostName`** | `void` | `Key` (`string`), `HostName` (`string`), `IpVersion` (`uint8`) | `Key`, `HostName` |
| **`setIPv4`** | `void` | `Address` (`string`), `PrefixLength` (`uint8`), `DHCPEnable` (`bool`), `DHCPMinAddress` (`string`), `DHCPMaxAddress` (`string`), `LeaseTime` (`uint32`), `DNSServers` (`string`), `NTPServers` (`string`), `DomainSearchList` (`string`), `Enable` (`bool`), `AllowPublic` (`bool`), `NATEnable` (`bool`), `DHCPAuthoritative` (`bool`) | `Address`, `PrefixLength`, `DHCPEnable`, `DHCPMinAddress`, `DHCPMaxAddress` |
| **`setIPv4Configuration`** | `void` | `Name` (`string`), `Address` (`string`), `PrefixLength` (`uint8`), `Enable` (`bool`), `AllowPublic` (`bool`), `NATEnable` (`bool`) | `Name`, `Address`, `PrefixLength` |
| **`setIPv6Configuration`** | `void` | `Name` (`string`), `Address` (`string`), `PrefixLength` (`uint8`), `Intf` (`string`), `SubnetOffset` (`uint8`), `DHCPEnable` (`bool`), `DHCPIAPDEnable` (`bool`), `DHCPIANAEnable` (`bool`), `DNSServers` (`string`), `NTPServers` (`string`), `Enable` (`bool`) | `Name` |

#### Object `NetMaster.LAN.<LANKey>.Bridge.<BridgeKey>` (Example: `NetMaster.LAN.default.Bridge.lan`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addIntf`** | `void` | `Intf` (`string`) | `Intf` |
| **`getIPv4`** | `void` | `Address` (`string`), `PrefixLength` (`uint8`), `DHCPEnable` (`bool`), `DHCPMinAddress` (`string`), `DHCPMaxAddress` (`string`), `LeaseTime` (`uint32`), `DNSServers` (`string`), `NTPServers` (`string`), `DomainSearchList` (`string`), `Enable` (`bool`), `AllowPublic` (`bool`), `NATEnable` (`bool`), `DHCPAuthoritative` (`bool`) | *None* |
| **`getIPv6Configuration`** | `void` | `Name` (`string`), `Address` (`string`), `PrefixLength` (`uint8`), `Intf` (`string`), `SubnetOffset` (`uint8`), `DHCPEnable` (`bool`), `DHCPIAPDEnable` (`bool`), `DHCPIANAEnable` (`bool`), `DNSServers` (`string`), `NTPServers` (`string`), `Enable` (`bool`) | `Name` |
| **`removeHostName`** | `void` | `Key` (`string`) | `Key` |
| **`removeIntf`** | `void` | `Intf` (`string`) | `Intf` |
| **`setHostName`** | `void` | `Key` (`string`), `HostName` (`string`), `IpVersion` (`uint8`) | `Key`, `HostName` |
| **`setIPv4`** | `void` | `Address` (`string`), `PrefixLength` (`uint8`), `DHCPEnable` (`bool`), `DHCPMinAddress` (`string`), `DHCPMaxAddress` (`string`), `LeaseTime` (`uint32`), `DNSServers` (`string`), `NTPServers` (`string`), `DomainSearchList` (`string`), `Enable` (`bool`), `AllowPublic` (`bool`), `NATEnable` (`bool`), `DHCPAuthoritative` (`bool`) | `Address`, `PrefixLength`, `DHCPEnable`, `DHCPMinAddress`, `DHCPMaxAddress` |
| **`setIPv4Configuration`** | `void` | `Name` (`string`), `Address` (`string`), `PrefixLength` (`uint8`), `Enable` (`bool`), `AllowPublic` (`bool`), `NATEnable` (`bool`) | `Name`, `Address`, `PrefixLength` |
| **`setIPv6Configuration`** | `void` | `Name` (`string`), `Address` (`string`), `PrefixLength` (`uint8`), `Intf` (`string`), `SubnetOffset` (`uint8`), `DHCPEnable` (`bool`), `DHCPIAPDEnable` (`bool`), `DHCPIANAEnable` (`bool`), `DNSServers` (`string`), `NTPServers` (`string`), `Enable` (`bool`) | `Name` |

#### Object `NetMaster.LAN.Bridge` (Example: `NetMaster.LAN.Bridge`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addIntf`** | `void` | `Intf` (`string`) | `Intf` |
| **`getIPv4`** | `void` | `Address` (`string`), `PrefixLength` (`uint8`), `DHCPEnable` (`bool`), `DHCPMinAddress` (`string`), `DHCPMaxAddress` (`string`), `LeaseTime` (`uint32`), `DNSServers` (`string`), `NTPServers` (`string`), `DomainSearchList` (`string`), `Enable` (`bool`), `AllowPublic` (`bool`), `NATEnable` (`bool`), `DHCPAuthoritative` (`bool`) | *None* |
| **`getIPv6Configuration`** | `void` | `Name` (`string`), `Address` (`string`), `PrefixLength` (`uint8`), `Intf` (`string`), `SubnetOffset` (`uint8`), `DHCPEnable` (`bool`), `DHCPIAPDEnable` (`bool`), `DHCPIANAEnable` (`bool`), `DNSServers` (`string`), `NTPServers` (`string`), `Enable` (`bool`) | `Name` |
| **`removeHostName`** | `void` | `Key` (`string`) | `Key` |
| **`removeIntf`** | `void` | `Intf` (`string`) | `Intf` |
| **`setHostName`** | `void` | `Key` (`string`), `HostName` (`string`), `IpVersion` (`uint8`) | `Key`, `HostName` |
| **`setIPv4`** | `void` | `Address` (`string`), `PrefixLength` (`uint8`), `DHCPEnable` (`bool`), `DHCPMinAddress` (`string`), `DHCPMaxAddress` (`string`), `LeaseTime` (`uint32`), `DNSServers` (`string`), `NTPServers` (`string`), `DomainSearchList` (`string`), `Enable` (`bool`), `AllowPublic` (`bool`), `NATEnable` (`bool`), `DHCPAuthoritative` (`bool`) | `Address`, `PrefixLength`, `DHCPEnable`, `DHCPMinAddress`, `DHCPMaxAddress` |
| **`setIPv4Configuration`** | `void` | `Name` (`string`), `Address` (`string`), `PrefixLength` (`uint8`), `Enable` (`bool`), `AllowPublic` (`bool`), `NATEnable` (`bool`) | `Name`, `Address`, `PrefixLength` |
| **`setIPv6Configuration`** | `void` | `Name` (`string`), `Address` (`string`), `PrefixLength` (`uint8`), `Intf` (`string`), `SubnetOffset` (`uint8`), `DHCPEnable` (`bool`), `DHCPIAPDEnable` (`bool`), `DHCPIANAEnable` (`bool`), `DNSServers` (`string`), `NTPServers` (`string`), `Enable` (`bool`) | `Name` |

#### Object `NetMaster.LANConfig` (Example: `NetMaster.LANConfig`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`enableIPv6`** | `bool` | `IPv6Enable` (`bool`) | *None* |
| **`export`** | `bool` | `{}` *(no arguments)* | *None* |
| **`import`** | `bool` | `{}` *(no arguments)* | *None* |
| **`setIPv6PrefixMode`** | `string` | `IPv6PrefixMode` (`string`) | *None* |
| **`setLANMode`** | `void` | `lanmode` (`string`) | `lanmode` |

#### Object `NetMaster.WAN` (Example: `NetMaster.WAN`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getConfig`** | `list` | `flag` (`string`) | *None* |

#### Object `NetMaster.WAN.<WANKey>` (Example: `NetMaster.WAN.Ethernet_PPP`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getConfig`** | `list` | `flag` (`string`) | *None* |

#### Object `NetMaster.WAN.<WANKey>.Intf` (Example: `NetMaster.WAN.Ethernet_PPP.Intf`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`deleteService`** | `void` | `type` (`string`) | `type` |
| **`deleteStaticRoute`** | `void` | `name` (`string`) | `name` |
| **`getConfig`** | `list` | `flag` (`string`) | *None* |
| **`setBridgeConfig`** | `void` | `ipversion` (`uint32`), `alias` (`string`), `apply` (`bool`) | `ipversion` |
| **`setBridgeVCConfig`** | `void` | `alias` (`string`), `destinationAddress` (`string`), `encapsulation` (`string`), `qosclass` (`string`), `peakCellRate` (`uint32`), `maximumBurstSize` (`uint32`), `sustainableCellRate` (`uint32`), `apply` (`bool`) | `alias`, `destinationAddress`, `encapsulation`, `qosclass` |
| **`setBridgeVLANConfig`** | `void` | `alias` (`string`), `vlanid` (`uint32`), `vlanpriority` (`int32`), `apply` (`bool`) | `alias`, `vlanid`, `vlanpriority` |
| **`setDHCP4ClientConfig`** | `void` | `enable` (`bool`), `name` (`string`), `no_export` (`bool`), `dialonplug` (`bool`), `dialonplugidletimeout` (`uint32`), `option_req` (`string`), `option_sent` (`list`), `check_authentication` (`bool`), `authentication_info` (`string`) | `enable` |
| **`setDHCP6ClientConfig`** | `void` | `enable` (`bool`), `name` (`string`), `no_export` (`bool`), `dialonplug` (`bool`), `dialonplugidletimeout` (`uint32`), `option_req` (`string`), `option_sent` (`list`), `check_authentication` (`bool`), `authentication_info` (`string`) | `enable` |
| **`setFirewallConfig`** | `void` | `destinationInterface` (`string`), `ipversion` (`uint32`), `level` (`string`) | `destinationInterface`, `ipversion`, `level` |
| **`setPPPConfig`** | `void` | `username` (`string`), `password` (`string`), `ipversion` (`uint32`), `ppptype` (`string`), `enable` (`bool`), `no_export` (`bool`), `maxmrusize` (`uint32`), `lcpEcho` (`uint32`), `lcpEchoRetry` (`uint32`) | `username`, `password` |
| **`setReferenceConfig`** | `void` | `lowerInterface` (`string`) | `lowerInterface` |
| **`setStaticRoute`** | `void` | `name` (`string`), `enable` (`bool`), `dst` (`string`), `dstlen` (`uint16`), `gateway` (`string`), `table` (`string`) | `name` |
| **`setUNTAGGEDConfig`** | `void` | `ipversion` (`uint32`), `apply` (`bool`) | *None* |
| **`setVCConfig`** | `void` | `destinationAddress` (`string`), `encapsulation` (`string`), `qosclass` (`string`), `peakCellRate` (`uint32`), `maximumBurstSize` (`uint32`), `sustainableCellRate` (`uint32`), `ipversion` (`uint32`), `apply` (`bool`) | `destinationAddress`, `encapsulation`, `qosclass` |
| **`setVLANConfig`** | `void` | `vlanid` (`uint32`), `vlanpriority` (`int32`), `ipversion` (`uint32`), `apply` (`bool`) | `vlanid`, `vlanpriority` |
| **`setVLANoVCConfig`** | `void` | `vlanid` (`uint32`), `vlanpriority` (`int32`), `destinationAddress` (`string`), `encapsulation` (`string`), `qosclass` (`string`), `peakCellRate` (`uint32`), `maximumBurstSize` (`uint32`), `sustainableCellRate` (`uint32`), `ipversion` (`uint32`), `apply` (`bool`) | `vlanid`, `vlanpriority`, `destinationAddress`, `encapsulation`, `qosclass` |

#### Object `NetMaster.WAN.<WANKey>.Intf.<IntfKey>` (Example: `NetMaster.WAN.Ethernet_PPP.Intf.data`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`deleteService`** | `void` | `type` (`string`) | `type` |
| **`deleteStaticRoute`** | `void` | `name` (`string`) | `name` |
| **`getConfig`** | `list` | `flag` (`string`) | *None* |
| **`setBridgeConfig`** | `void` | `ipversion` (`uint32`), `alias` (`string`), `apply` (`bool`) | `ipversion` |
| **`setBridgeVCConfig`** | `void` | `alias` (`string`), `destinationAddress` (`string`), `encapsulation` (`string`), `qosclass` (`string`), `peakCellRate` (`uint32`), `maximumBurstSize` (`uint32`), `sustainableCellRate` (`uint32`), `apply` (`bool`) | `alias`, `destinationAddress`, `encapsulation`, `qosclass` |
| **`setBridgeVLANConfig`** | `void` | `alias` (`string`), `vlanid` (`uint32`), `vlanpriority` (`int32`), `apply` (`bool`) | `alias`, `vlanid`, `vlanpriority` |
| **`setDHCP4ClientConfig`** | `void` | `enable` (`bool`), `name` (`string`), `no_export` (`bool`), `dialonplug` (`bool`), `dialonplugidletimeout` (`uint32`), `option_req` (`string`), `option_sent` (`list`), `check_authentication` (`bool`), `authentication_info` (`string`) | `enable` |
| **`setDHCP6ClientConfig`** | `void` | `enable` (`bool`), `name` (`string`), `no_export` (`bool`), `dialonplug` (`bool`), `dialonplugidletimeout` (`uint32`), `option_req` (`string`), `option_sent` (`list`), `check_authentication` (`bool`), `authentication_info` (`string`) | `enable` |
| **`setFirewallConfig`** | `void` | `destinationInterface` (`string`), `ipversion` (`uint32`), `level` (`string`) | `destinationInterface`, `ipversion`, `level` |
| **`setPPPConfig`** | `void` | `username` (`string`), `password` (`string`), `ipversion` (`uint32`), `ppptype` (`string`), `enable` (`bool`), `no_export` (`bool`), `maxmrusize` (`uint32`), `lcpEcho` (`uint32`), `lcpEchoRetry` (`uint32`) | `username`, `password` |
| **`setReferenceConfig`** | `void` | `lowerInterface` (`string`) | `lowerInterface` |
| **`setStaticRoute`** | `void` | `name` (`string`), `enable` (`bool`), `dst` (`string`), `dstlen` (`uint16`), `gateway` (`string`), `table` (`string`) | `name` |
| **`setUNTAGGEDConfig`** | `void` | `ipversion` (`uint32`), `apply` (`bool`) | *None* |
| **`setVCConfig`** | `void` | `destinationAddress` (`string`), `encapsulation` (`string`), `qosclass` (`string`), `peakCellRate` (`uint32`), `maximumBurstSize` (`uint32`), `sustainableCellRate` (`uint32`), `ipversion` (`uint32`), `apply` (`bool`) | `destinationAddress`, `encapsulation`, `qosclass` |
| **`setVLANConfig`** | `void` | `vlanid` (`uint32`), `vlanpriority` (`int32`), `ipversion` (`uint32`), `apply` (`bool`) | `vlanid`, `vlanpriority` |
| **`setVLANoVCConfig`** | `void` | `vlanid` (`uint32`), `vlanpriority` (`int32`), `destinationAddress` (`string`), `encapsulation` (`string`), `qosclass` (`string`), `peakCellRate` (`uint32`), `maximumBurstSize` (`uint32`), `sustainableCellRate` (`uint32`), `ipversion` (`uint32`), `apply` (`bool`) | `vlanid`, `vlanpriority`, `destinationAddress`, `encapsulation`, `qosclass` |

#### Object `NetMaster.WAN.<WANKey>.Intf.<IntfKey>.PPP` (Example: `NetMaster.WAN.Ethernet_PPP.Intf.data.PPP`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`deleteService`** | `void` | `type` (`string`) | `type` |
| **`getConfig`** | `list` | `flag` (`string`) | *None* |
| **`setDHCP4ClientConfig`** | `void` | `enable` (`bool`), `name` (`string`) | `enable` |
| **`setDHCP6ClientConfig`** | `void` | `enable` (`bool`), `name` (`string`) | `enable` |
| **`setFirewallConfig`** | `void` | `destinationInterface` (`string`), `ipversion` (`uint32`), `level` (`string`) | `destinationInterface`, `ipversion`, `level` |

#### Object `NetMaster.WAN.<WANKey>.Intf.<IntfKey>.PPP.<PPPKey>` (Example: `NetMaster.WAN.Ethernet_PPP.Intf.data.PPP.ppp_vdata`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`deleteService`** | `void` | `type` (`string`) | `type` |
| **`getConfig`** | `list` | `flag` (`string`) | *None* |
| **`setDHCP4ClientConfig`** | `void` | `enable` (`bool`), `name` (`string`) | `enable` |
| **`setDHCP6ClientConfig`** | `void` | `enable` (`bool`), `name` (`string`) | `enable` |
| **`setFirewallConfig`** | `void` | `destinationInterface` (`string`), `ipversion` (`uint32`), `level` (`string`) | `destinationInterface`, `ipversion`, `level` |

#### Object `NetMaster.WAN.<WANKey>.Intf.<IntfKey>.PPP.<PPPKey>.Service` (Example: `NetMaster.WAN.Ethernet_PPP.Intf.data.PPP.ppp_vdata.Service`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getConfig`** | `list` | `flag` (`string`) | *None* |

#### Object `NetMaster.WAN.<WANKey>.Intf.<IntfKey>.PPP.<PPPKey>.Service.<ServiceKey>` (Example: `NetMaster.WAN.Ethernet_PPP.Intf.data.PPP.ppp_vdata.Service.dhcpv6_pdata`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getConfig`** | `list` | `flag` (`string`) | *None* |

#### Object `NetMaster.WAN.<WANKey>.Intf.<IntfKey>.PPP.Service` (Example: `NetMaster.WAN.Ethernet_PPP.Intf.data.PPP.Service`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getConfig`** | `list` | `flag` (`string`) | *None* |

#### Object `NetMaster.WAN.<WANKey>.Intf.<IntfKey>.Service` (Example: `NetMaster.WAN.Ethernet_PPP.Intf.data.Service`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getConfig`** | `list` | `flag` (`string`) | *None* |

#### Object `NetMaster.WAN.<WANKey>.Intf.<IntfKey>.Service.<ServiceKey>` (Example: `NetMaster.WAN.Ethernet_PPP.Intf.iptv.Service.dhcp_viptv`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getConfig`** | `list` | `flag` (`string`) | *None* |

#### Object `NetMaster.WAN.<WANKey>.Intf.PPP` (Example: `NetMaster.WAN.Ethernet_PPP.Intf.PPP`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`deleteService`** | `void` | `type` (`string`) | `type` |
| **`getConfig`** | `list` | `flag` (`string`) | *None* |
| **`setDHCP4ClientConfig`** | `void` | `enable` (`bool`), `name` (`string`) | `enable` |
| **`setDHCP6ClientConfig`** | `void` | `enable` (`bool`), `name` (`string`) | `enable` |
| **`setFirewallConfig`** | `void` | `destinationInterface` (`string`), `ipversion` (`uint32`), `level` (`string`) | `destinationInterface`, `ipversion`, `level` |

#### Object `NetMaster.WAN.<WANKey>.Intf.PPP.Service` (Example: `NetMaster.WAN.Ethernet_PPP.Intf.PPP.Service`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getConfig`** | `list` | `flag` (`string`) | *None* |

#### Object `NetMaster.WAN.<WANKey>.Intf.Service` (Example: `NetMaster.WAN.Ethernet_PPP.Intf.Service`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getConfig`** | `list` | `flag` (`string`) | *None* |

#### Object `NetMaster.WAN.Intf` (Example: `NetMaster.WAN.Intf`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`deleteService`** | `void` | `type` (`string`) | `type` |
| **`deleteStaticRoute`** | `void` | `name` (`string`) | `name` |
| **`getConfig`** | `list` | `flag` (`string`) | *None* |
| **`setBridgeConfig`** | `void` | `ipversion` (`uint32`), `alias` (`string`), `apply` (`bool`) | `ipversion` |
| **`setBridgeVCConfig`** | `void` | `alias` (`string`), `destinationAddress` (`string`), `encapsulation` (`string`), `qosclass` (`string`), `peakCellRate` (`uint32`), `maximumBurstSize` (`uint32`), `sustainableCellRate` (`uint32`), `apply` (`bool`) | `alias`, `destinationAddress`, `encapsulation`, `qosclass` |
| **`setBridgeVLANConfig`** | `void` | `alias` (`string`), `vlanid` (`uint32`), `vlanpriority` (`int32`), `apply` (`bool`) | `alias`, `vlanid`, `vlanpriority` |
| **`setDHCP4ClientConfig`** | `void` | `enable` (`bool`), `name` (`string`), `no_export` (`bool`), `dialonplug` (`bool`), `dialonplugidletimeout` (`uint32`), `option_req` (`string`), `option_sent` (`list`), `check_authentication` (`bool`), `authentication_info` (`string`) | `enable` |
| **`setDHCP6ClientConfig`** | `void` | `enable` (`bool`), `name` (`string`), `no_export` (`bool`), `dialonplug` (`bool`), `dialonplugidletimeout` (`uint32`), `option_req` (`string`), `option_sent` (`list`), `check_authentication` (`bool`), `authentication_info` (`string`) | `enable` |
| **`setFirewallConfig`** | `void` | `destinationInterface` (`string`), `ipversion` (`uint32`), `level` (`string`) | `destinationInterface`, `ipversion`, `level` |
| **`setPPPConfig`** | `void` | `username` (`string`), `password` (`string`), `ipversion` (`uint32`), `ppptype` (`string`), `enable` (`bool`), `no_export` (`bool`), `maxmrusize` (`uint32`), `lcpEcho` (`uint32`), `lcpEchoRetry` (`uint32`) | `username`, `password` |
| **`setReferenceConfig`** | `void` | `lowerInterface` (`string`) | `lowerInterface` |
| **`setStaticRoute`** | `void` | `name` (`string`), `enable` (`bool`), `dst` (`string`), `dstlen` (`uint16`), `gateway` (`string`), `table` (`string`) | `name` |
| **`setUNTAGGEDConfig`** | `void` | `ipversion` (`uint32`), `apply` (`bool`) | *None* |
| **`setVCConfig`** | `void` | `destinationAddress` (`string`), `encapsulation` (`string`), `qosclass` (`string`), `peakCellRate` (`uint32`), `maximumBurstSize` (`uint32`), `sustainableCellRate` (`uint32`), `ipversion` (`uint32`), `apply` (`bool`) | `destinationAddress`, `encapsulation`, `qosclass` |
| **`setVLANConfig`** | `void` | `vlanid` (`uint32`), `vlanpriority` (`int32`), `ipversion` (`uint32`), `apply` (`bool`) | `vlanid`, `vlanpriority` |
| **`setVLANoVCConfig`** | `void` | `vlanid` (`uint32`), `vlanpriority` (`int32`), `destinationAddress` (`string`), `encapsulation` (`string`), `qosclass` (`string`), `peakCellRate` (`uint32`), `maximumBurstSize` (`uint32`), `sustainableCellRate` (`uint32`), `ipversion` (`uint32`), `apply` (`bool`) | `vlanid`, `vlanpriority`, `destinationAddress`, `encapsulation`, `qosclass` |

#### Object `NetMaster.WAN.Intf.PPP` (Example: `NetMaster.WAN.Intf.PPP`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`deleteService`** | `void` | `type` (`string`) | `type` |
| **`getConfig`** | `list` | `flag` (`string`) | *None* |
| **`setDHCP4ClientConfig`** | `void` | `enable` (`bool`), `name` (`string`) | `enable` |
| **`setDHCP6ClientConfig`** | `void` | `enable` (`bool`), `name` (`string`) | `enable` |
| **`setFirewallConfig`** | `void` | `destinationInterface` (`string`), `ipversion` (`uint32`), `level` (`string`) | `destinationInterface`, `ipversion`, `level` |

#### Object `NetMaster.WAN.Intf.PPP.Service` (Example: `NetMaster.WAN.Intf.PPP.Service`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getConfig`** | `list` | `flag` (`string`) | *None* |

#### Object `NetMaster.WAN.Intf.Service` (Example: `NetMaster.WAN.Intf.Service`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getConfig`** | `list` | `flag` (`string`) | *None* |

### 2.15 `PasswordRecovery` Service Hierarchy
#### Object `PasswordRecovery` (Example: `PasswordRecovery`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`export`** | `bool` | `fileName` (`string`) | *None* |
| **`getStatus`** | `list` | `{}` *(no arguments)* | *None* |
| **`import`** | `bool` | `fileName` (`string`) | *None* |
| **`resetAdminPassword`** | `int` | `{}` *(no arguments)* | *None* |
| **`setEnable`** | `bool` | `Enable` (`bool`) | *None* |
| **`setPassword`** | `int` | `password` (`string`) | *None* |
| **`start`** | `void` | `{}` *(no arguments)* | *None* |
| **`stop`** | `void` | `{}` *(no arguments)* | *None* |

### 2.16 `Phonebook` Service Hierarchy
#### Object `Phonebook` (Example: `Phonebook`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addContact`** | `bool` | `contact` (`contact_t`) | `contact` |
| **`addContactAndGenUUID`** | `string` | `contact` (`contact_t`) | `contact` |
| **`addContacts`** | `bool` | `contacts` (`list`), `result` (`list`) | `contacts` |
| **`checkContactExistsWithUniqueID`** | `bool` | `uniqueID` (`string`) | `uniqueID` |
| **`disableCardDavAndCleanupEntries`** | `bool` | `{}` *(no arguments)* | *None* |
| **`getAllContacts`** | `list` | `{}` *(no arguments)* | *None* |
| **`getAvailableNumberOfContacts`** | `uint32` | `{}` *(no arguments)* | *None* |
| **`getContact`** | `contact_t` | `formattedName` (`string`) | `formattedName` |
| **`getContactByFormattedName`** | `contact_t` | `formattedName` (`string`) | `formattedName` |
| **`getContactByNumber`** | `contact_t` | `number` (`string`) | `number` |
| **`getContactByUniqueID`** | `contact_t` | `uniqueID` (`string`) | `uniqueID` |
| **`getContactByUsername`** | `contact_t` | `username` (`string`) | `username` |
| **`getContactByVref`** | `contact_t` | `vref` (`string`) | `vref` |
| **`getMaxNumberOfContacts`** | `uint32` | `{}` *(no arguments)* | *None* |
| **`getNumberOfContacts`** | `uint32` | `{}` *(no arguments)* | *None* |
| **`modifyContact`** | `bool` | `formattedName` (`string`), `contact` (`contact_t`) | *None* |
| **`modifyContactByFormattedName`** | `bool` | `formattedName` (`string`), `contact` (`contact_t`) | `formattedName`, `contact` |
| **`modifyContactByUniqueID`** | `bool` | `uniqueID` (`string`), `contact` (`contact_t`) | `uniqueID`, `contact` |
| **`removeAllContacts`** | `bool` | `{}` *(no arguments)* | *None* |
| **`removeContact`** | `bool` | `formattedName` (`string`) | `formattedName` |
| **`removeContactByFormattedName`** | `bool` | `formattedName` (`string`) | `formattedName` |
| **`removeContactByUniqueID`** | `bool` | `uniqueID` (`string`) | `uniqueID` |
| **`removeContactByVref`** | `bool` | `vref` (`string`) | `vref` |

### 2.17 `Probe` Service Hierarchy
#### Object `Probe` (Example: `Probe`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addTag`** | `bool` | `tag` (`string`) | `tag` |
| **`clearTags`** | `bool` | `{}` *(no arguments)* | *None* |
| **`export`** | `bool` | `{}` *(no arguments)* | *None* |
| **`import`** | `bool` | `{}` *(no arguments)* | *None* |
| **`logEvents`** | `void` | `events` (`plib_event_list_t`), `type` (`bool`) | `events` |
| **`removeTag`** | `bool` | `tag` (`string`) | `tag` |

### 2.18 `SAHPairing` Service Hierarchy
#### Object `SAHPairing` (Example: `SAHPairing`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addAclEntry`** | `bool` | `topic` (`string`), `deviceClass` (`string`), `accessType` (`string`), `device` (`string`) | `topic` |
| **`removeAclTopic`** | `void` | `topic` (`string`), `deviceClass` (`string`), `device` (`string`) | `topic` |
| **`setBlacklistExpression`** | `bool` | `BlacklistExpression` (`string`) | `BlacklistExpression` |
| **`setMaster`** | `void` | `{}` *(no arguments)* | *None* |
| **`setSlave`** | `void` | `{}` *(no arguments)* | *None* |
| **`setWhitelistExpression`** | `bool` | `WhitelistExpression` (`string`) | `WhitelistExpression` |
| **`startAutoPairing`** | `void` | `{}` *(no arguments)* | *None* |
| **`startPairing`** | `void` | `{}` *(no arguments)* | *None* |
| **`stopAutoPairing`** | `void` | `{}` *(no arguments)* | *None* |
| **`stopPairing`** | `void` | `{}` *(no arguments)* | *None* |
| **`unpair`** | `void` | `CN` (`string`) | *None* |

#### Object `SAHPairing.Debug` (Example: `SAHPairing.Debug`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`inject`** | `void` | `eventName` (`string`), `eventArg` (`variant`) | `eventName` |
| **`injectError`** | `void` | `errorName` (`string`) | `errorName` |

### 2.19 `SSW` Service Hierarchy
#### Object `SSW` (Example: `SSW`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`debugConfig`** | `void` | `filePath` (`string`) | *None* |
| **`setWLANConfig`** | `void` | `global` (`map`), `group` (`map`), `bssTemplate` (`map`), `radioTemplate` (`map`), `source` (`string`), `reason` (`string`) | *None* |

#### Object `SSW.APRoaming` (Example: `SSW.APRoaming`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`debug`** | `void` | `op` (`string`) | *None* |
| **`devRoam`** | `void` | `Dev` (`string`), `Dest` (`string`), `Bands` (`string`) | *None* |
| **`getDevScoreInfo`** | `void` | `Dev` (`string`) | *None* |
| **`getDeviceRoamStats`** | `void` | `{}` *(no arguments)* | *None* |
| **`getTopology`** | `void` | `{}` *(no arguments)* | *None* |
| **`globalScan`** | `void` | `{}` *(no arguments)* | *None* |
| **`listPossiblePaths`** | `void` | `{}` *(no arguments)* | *None* |
| **`manualRoam`** | `void` | `macaddress` (`string`), `bssid2G` (`string`), `bssid5G` (`string`), `bssid6G` (`string`) | *None* |
| **`runCheck`** | `void` | `essUpdate` (`bool`) | *None* |

#### Object `SSW.APRoaming.Stats` (Example: `SSW.APRoaming.Stats`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getAllStats`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `SSW.DataElements.Network` (Example: `SSW.DataElements.Network`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`debug`** | `void` | `{}` *(no arguments)* | *None* |
| **`getShutdownBandInfo`** | `void` | `band` (`string`) | `band` |
| **`setEnable`** | `void` | `enable` (`bool`), `reason` (`string`) | *None* |
| **`setPersistentEnable`** | `void` | `enable` (`bool`), `reason` (`string`) | *None* |
| **`setRadioBandEnable`** | `void` | `band` (`string`), `enable` (`bool`), `reason` (`string`) | `band`, `enable`, `reason` |
| **`setRadioBandPersistentEnable`** | `void` | `band` (`string`), `enable` (`bool`), `reason` (`string`) | `band`, `enable`, `reason` |
| **`setSSIDEnableMirror`** | `void` | `mirrorEnable` (`bool`), `targetEnable` (`bool`), `targetPersistentEnable` (`bool`) | *None* |
| **`shutdownBand`** | `bool` | `band` (`string`), `force` (`string`), `timeout` (`uint32`) | `band` |

#### Object `SSW.DataElements.Network.Band` (Example: `SSW.DataElements.Network.Band`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getEnableStats`** | `void` | `{}` *(no arguments)* | *None* |
| **`setEnable`** | `void` | `enable` (`bool`), `reason` (`string`) | *None* |
| **`setPersistentEnable`** | `void` | `enable` (`bool`), `reason` (`string`) | *None* |
| **`toggleEnable`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `SSW.DataElements.Network.Band.<BandKey>` (Example: `SSW.DataElements.Network.Band.Band24`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getEnableStats`** | `void` | `{}` *(no arguments)* | *None* |
| **`setEnable`** | `void` | `enable` (`bool`), `reason` (`string`) | *None* |
| **`setPersistentEnable`** | `void` | `enable` (`bool`), `reason` (`string`) | *None* |
| **`toggleEnable`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `SSW.DataElements.Network.Group` (Example: `SSW.DataElements.Network.Group`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`setConfig`** | `void` | `ssid` (`string`), `passPhrase` (`string`), `securityModeEnabled` (`string`), `split` (`bool`) | *None* |
| **`setEnable`** | `void` | `enable` (`bool`), `reason` (`string`) | *None* |
| **`setPersistentEnable`** | `void` | `enable` (`bool`), `reason` (`string`) | *None* |

#### Object `SSW.DataElements.Network.Group.<GroupKey>` (Example: `SSW.DataElements.Network.Group.lan`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`setConfig`** | `void` | `ssid` (`string`), `passPhrase` (`string`), `securityModeEnabled` (`string`), `split` (`bool`) | *None* |
| **`setEnable`** | `void` | `enable` (`bool`), `reason` (`string`) | *None* |
| **`setPersistentEnable`** | `void` | `enable` (`bool`), `reason` (`string`) | *None* |

#### Object `SSW.DataElements.Network.RadioTemplate` (Example: `SSW.DataElements.Network.RadioTemplate`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`debug`** | `void` | `{}` *(no arguments)* | *None* |
| **`getLinkedRadios`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `SSW.DataElements.Network.RadioTemplate.<RadioTemplateKey>` (Example: `SSW.DataElements.Network.RadioTemplate.rad2g`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`debug`** | `void` | `{}` *(no arguments)* | *None* |
| **`getLinkedRadios`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `SSW.DataElements.Network.SSID` (Example: `SSW.DataElements.Network.SSID`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`debug`** | `void` | `{}` *(no arguments)* | *None* |
| **`debugQoeScore`** | `void` | `{}` *(no arguments)* | *None* |
| **`getLinkedBss`** | `void` | `{}` *(no arguments)* | *None* |
| **`moveStaFromBand`** | `bool` | `sendBssTermination` (`bool`), `preferredTargetBand` (`string`) | *None* |
| **`setWLANConfig`** | `void` | `ssid` (`string`), `passPhrase` (`string`), `securityModeEnabled` (`string`), `ssidAdvertisementEnabled` (`bool`), `wmmEnable` (`bool`), `uapsdEnable` (`bool`), `enable` (`bool`), `persistentEnable` (`bool`), `source` (`string`), `reason` (`string`), `mirrorSSIDMACFiltering` (`string`), `mfMode` (`string`), `haulType` (`string`), `splitMldUnit` (`int32`) | *None* |

#### Object `SSW.DataElements.Network.SSID.<SSIDKey>` (Example: `SSW.DataElements.Network.SSID.priv2g`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`debug`** | `void` | `{}` *(no arguments)* | *None* |
| **`debugQoeScore`** | `void` | `{}` *(no arguments)* | *None* |
| **`getLinkedBss`** | `void` | `{}` *(no arguments)* | *None* |
| **`moveStaFromBand`** | `bool` | `sendBssTermination` (`bool`), `preferredTargetBand` (`string`) | *None* |
| **`setWLANConfig`** | `void` | `ssid` (`string`), `passPhrase` (`string`), `securityModeEnabled` (`string`), `ssidAdvertisementEnabled` (`bool`), `wmmEnable` (`bool`), `uapsdEnable` (`bool`), `enable` (`bool`), `persistentEnable` (`bool`), `source` (`string`), `reason` (`string`), `mirrorSSIDMACFiltering` (`string`), `mfMode` (`string`), `haulType` (`string`), `splitMldUnit` (`int32`) | *None* |

#### Object `SSW.DataElements.Network.WPS` (Example: `SSW.DataElements.Network.WPS`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`InitiateWPSPBC`** | `void` | `{}` *(no arguments)* | *None* |
| **`cancelWPSPairing`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `SSW.FeatureConfig` (Example: `SSW.FeatureConfig`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`startEventing`** | `void` | `MAC` (`string`) | *None* |
| **`stopEventing`** | `void` | `MAC` (`string`) | *None* |

#### Object `SSW.FeatureConfig.AssocMonitor` (Example: `SSW.FeatureConfig.AssocMonitor`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getLatestStaAssociationAttempts`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `SSW.FeatureConfig.AutoPairing` (Example: `SSW.FeatureConfig.AutoPairing`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`startAutoPairing`** | `void` | `MAC` (`string`), `channel` (`uint8`) | `MAC`, `channel` |

#### Object `SSW.FeatureConfig.DataExportManager.StaHistogramExportConfig` (Example: `SSW.FeatureConfig.DataExportManager.StaHistogramExportConfig`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`cleanFiles`** | `void` | `{}` *(no arguments)* | *None* |
| **`triggerExport`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `SSW.FeatureConfig.EnergySaving` (Example: `SSW.FeatureConfig.EnergySaving`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getStats`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `SSW.FeatureConfig.EpScoreSync` (Example: `SSW.FeatureConfig.EpScoreSync`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`debug`** | `void` | `{}` *(no arguments)* | *None* |
| **`performUpdate`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `SSW.FeatureConfig.LongStats` (Example: `SSW.FeatureConfig.LongStats`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getLongHistoryStats`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `SSW.FeatureConfig.MultiBackhaul` (Example: `SSW.FeatureConfig.MultiBackhaul`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`debugMultiBackhaul`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `SSW.FeatureConfig.QoeScoreManager` (Example: `SSW.FeatureConfig.QoeScoreManager`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getAggregationConfig`** | `void` | `{}` *(no arguments)* | *None* |
| **`getAssocScoreConfig`** | `void` | `{}` *(no arguments)* | *None* |
| **`getAvailScoreConfig`** | `void` | `{}` *(no arguments)* | *None* |
| **`getAvailTotalScore`** | `void` | `{}` *(no arguments)* | *None* |
| **`getAvailWindowList`** | `void` | `{}` *(no arguments)* | *None* |
| **`getBadScoreEventingConfig`** | `void` | `{}` *(no arguments)* | *None* |
| **`getLinkScoreConfig`** | `void` | `{}` *(no arguments)* | *None* |
| **`reloadLinkScoreConfig`** | `void` | `filePath` (`string`) | *None* |

#### Object `SSW.FeatureConfig.QoeScoreManager.BadScoreEventingConfig` (Example: `SSW.FeatureConfig.QoeScoreManager.BadScoreEventingConfig`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`debug`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `SSW.FeatureConfig.SettingsRestore` (Example: `SSW.FeatureConfig.SettingsRestore`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`restore`** | `void` | `settingsName` (`string`), `parameters` (`string`), `radios` (`string`), `ssids` (`string`), `groups` (`string`) | `settingsName` |
| **`save`** | `void` | `settingsName` (`string`), `parameters` (`string`), `ssids` (`string`), `groups` (`string`) | `settingsName` |

#### Object `SSW.FeatureConfig.WDSMgmt` (Example: `SSW.FeatureConfig.WDSMgmt`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`debugWDS`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `SSW.Monitor.IssueMonitor.DoubleAssociation` (Example: `SSW.Monitor.IssueMonitor.DoubleAssociation`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`debug`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `SSW.Monitor.TopologyMonitor` (Example: `SSW.Monitor.TopologyMonitor`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`debug`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `SSW.Monitor.TrafficMonitor` (Example: `SSW.Monitor.TrafficMonitor`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getTraffic`** | `list` | `{}` *(no arguments)* | *None* |

#### Object `SSW.Steering` (Example: `SSW.Steering`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`checkEnableValid`** | `bool` | `{}` *(no arguments)* | *None* |
| **`deleteStationInfo`** | `bool` | `MAC` (`string`) | *None* |
| **`dumpNodeModel`** | `void` | `{}` *(no arguments)* | *None* |
| **`getAllNetdevStats`** | `list` | `device` (`string`), `interface` (`string`) | *None* |
| **`getAllStations`** | `list` | `ap` (`string`) | *None* |
| **`getAllStationsCompactInfo`** | `void` | `{}` *(no arguments)* | *None* |
| **`getNodeBackhaul`** | `void` | `MAC` (`string`) | *None* |
| **`getNodeUplinks`** | `void` | `MAC` (`string`), `dev` (`bool`) | *None* |
| **`getQoEStats`** | `void` | `MAC` (`string`) | *None* |
| **`getRoamInfo`** | `void` | `MAC` (`string`) | *None* |
| **`getStaObs`** | `void` | `MAC` (`string`) | *None* |
| **`getStationInfo`** | `stationInfo` | `MAC` (`string`) | *None* |
| **`getStationSteerStats`** | `stationInfo` | `MAC` (`string`) | *None* |
| **`getTopologyScoreInfo`** | `void` | `{}` *(no arguments)* | *None* |
| **`purgeMAC`** | `bool` | `MAC` (`string`) | *None* |
| **`setStationSteer`** | `void` | `MAC` (`string`), `steered` (`bool`), `failed` (`bool`) | *None* |
| **`steerStation`** | `bool` | `MAC` (`string`) | *None* |

#### Object `SSW.Steering.ExceptionList` (Example: `SSW.Steering.ExceptionList`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`cleanAllExceptionsByMac`** | `void` | `MAC` (`string`) | *None* |
| **`createException`** | `void` | `MAC` (`string`), `mask` (`uint8`), `target` (`string`), `type` (`string`), `forceMode` (`string`), `source` (`string`) | *None* |
| **`createGmapAutoException`** | `void` | `query` (`string`), `target` (`string`), `type` (`string`), `persistent` (`bool`), `key` (`string`) | `query` |
| **`deleteException`** | `void` | `MAC` (`string`), `mask` (`uint8`) | *None* |
| **`deleteGmapAutoExceptionByKey`** | `void` | `key` (`string`) | `key` |
| **`deleteGmapAutoExceptionByQuery`** | `void` | `query` (`string`) | `query` |

#### Object `SSW.Steering.FeatureConfig.ProbeFiltering` (Example: `SSW.Steering.FeatureConfig.ProbeFiltering`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`debug`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `SSW.Steering.MasterConfig.OperatingStandards` (Example: `SSW.Steering.MasterConfig.OperatingStandards`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`debug`** | `void` | `{}` *(no arguments)* | *None* |
| **`disable`** | `void` | `opStd` (`string`), `band` (`string`) | *None* |
| **`enable`** | `void` | `opStd` (`string`), `band` (`string`) | *None* |

#### Object `SSW.Steering.QoSUpgrade` (Example: `SSW.Steering.QoSUpgrade`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`createRule`** | `void` | `mac` (`string`), `tid` (`uint8`) | `mac` |
| **`deleteRule`** | `void` | `mac` (`string`) | `mac` |

### 2.20 `Scheduler` Service Hierarchy
#### Object `Scheduler` (Example: `Scheduler`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addSchedule`** | `bool` | `type` (`string`), `info` (`schedule_t`) | `type`, `info` |
| **`enableAllSchedule`** | `bool` | `type` (`string`), `enable` (`bool`) | `type`, `enable` |
| **`enableSchedule`** | `bool` | `type` (`string`), `ID` (`string`), `enable` (`bool`), `device` (`string`) | `type`, `ID` |
| **`getCompleteSchedules`** | `bool` | `type` (`string`), `scheduleInfo` (`list`), `target` (`list`) | `type` |
| **`getSchedule`** | `bool` | `type` (`string`), `ID` (`string`), `info` (`schedule_t`), `device` (`string`) | `type`, `ID` |
| **`getScheduleTypes`** | `bool` | `types` (`list`) | *None* |
| **`getSchedules`** | `bool` | `type` (`string`), `scheduleInfo` (`list`), `target` (`list`) | `type` |
| **`overrideSchedule`** | `bool` | `type` (`string`), `ID` (`string`), `override` (`string`), `device` (`string`) | `type`, `ID`, `override` |
| **`overrideState`** | `bool` | `type` (`string`), `ID` (`string`), `state` (`string`), `device` (`string`) | `type`, `ID`, `state` |
| **`removeSchedules`** | `bool` | `type` (`string`), `ID` (`list`), `device` (`list`) | `type` |
| **`updateScheduleEntries`** | `bool` | `type` (`string`), `ID` (`string`), `entries` (`list`), `device` (`string`) | `type`, `ID`, `entries` |

### 2.21 `StorageService` Service Hierarchy
#### Object `StorageService` (Example: `StorageService`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`checkLogicalVolumeUsed`** | `bool` | `uri` (`string`), `users` (`list`) | `uri` |
| **`copyFile`** | `bool` | `srcuri` (`string`), `srcpath` (`string`), `desturi` (`string`), `destpath` (`string`), `options` (`list`) | `srcuri`, `srcpath`, `desturi`, `destpath` |
| **`deleteFile`** | `bool` | `uri` (`string`), `path` (`string`) | `uri`, `path` |
| **`ejectLogicalVolume`** | `bool` | `uri` (`string`) | `uri` |
| **`ejectPhysicalMedium`** | `bool` | `uri` (`string`) | `uri` |
| **`getFileSystemCheckStatus`** | `bool` | `uri` (`string`), `status` (`uint32`), `progress` (`uint32`) | `uri` |
| **`getLogicalVolume`** | `logicalVolume_t` | `uri` (`string`) | `uri` |
| **`getLogicalVolumes`** | `list` | `{}` *(no arguments)* | *None* |
| **`getPhysicalMedium`** | `physicalMedium_t` | `uri` (`string`) | `uri` |
| **`getPhysicalMediums`** | `list` | `{}` *(no arguments)* | *None* |
| **`getSMARTCheckAttributes`** | `bool` | `uri` (`string`), `attributes` (`list`) | `uri` |
| **`getSMARTCheckStatus`** | `bool` | `uri` (`string`), `status` (`uint32_t`), `progress` (`uint32`) | `uri` |
| **`getShareList`** | `bool` | `userAccount` (`string`), `shares` (`list`) | *None* |
| **`grantGroupAccess`** | `bool` | `uri` (`string`), `path` (`string`), `groupname` (`string`), `permissions` (`uint8_t`) | `uri`, `path`, `groupname`, `permissions` |
| **`grantUserAccess`** | `bool` | `uri` (`string`), `path` (`string`), `username` (`string`), `permissions` (`uint8_t`) | `uri`, `path`, `username`, `permissions` |
| **`makeDirectory`** | `bool` | `uri` (`string`), `path` (`string`) | `uri`, `path` |
| **`moveFile`** | `bool` | `srcuri` (`string`), `srcpath` (`string`), `desturi` (`string`), `destpath` (`string`), `options` (`list`) | `srcuri`, `srcpath`, `desturi`, `destpath` |
| **`openFile`** | `variant` | `uri` (`string`), `path` (`string`), `mode` (`uint32`), `options` (`list`) | `uri`, `path` |
| **`readDirectory`** | `list` | `uri` (`string`), `path` (`string`), `options` (`object`) | `uri`, `path` |
| **`setLogicalVolumeName`** | `bool` | `uri` (`string`), `name` (`string`) | `uri`, `name` |
| **`startFileSystemCheck`** | `bool` | `uri` (`string`), `repair` (`bool`) | `uri`, `repair` |
| **`startSMARTCheck`** | `bool` | `uri` (`string`), `type` (`string`) | `uri`, `type` |
| **`stopFileSystemCheck`** | `bool` | `uri` (`string`) | `uri` |
| **`stopSMARTCheck`** | `bool` | `uri` (`string`) | `uri` |

### 2.22 `Syslog` Service Hierarchy
#### Object `Syslog` (Example: `Syslog`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getUserSyslog`** | `variant` | `categories` (`string`) | *None* |

### 2.23 `Tessares` Service Hierarchy
- *All objects under `Tessares` are data-container nodes accessed via standard PCB `get` / `set` methods.*

### 2.24 `Time` Service Hierarchy
#### Object `Time` (Example: `Time`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getLocalTimeZoneName`** | `bool` | `timezone` (`string`) | *None* |
| **`getNTPServers`** | `void` | `servers` (`variant`) | *None* |
| **`getStatus`** | `void` | `status` (`string`) | *None* |
| **`getTime`** | `bool` | `time` (`string`) | *None* |
| **`getUTCTime`** | `void` | `time` (`string`) | *None* |
| **`listLocalTimeZoneNames`** | `bool` | `timezones` (`list`) | *None* |
| **`setLocalTimeZoneName`** | `bool` | `timezone` (`string`) | `timezone` |
| **`setNTPServers`** | `void` | `servers` (`variant`) | `servers` |

### 2.25 `ToD` Service Hierarchy
#### Object `ToD` (Example: `ToD`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addBlacklistEntry`** | `void` | `MACAddress` (`string`) | `MACAddress` |
| **`configureMST`** | `void` | `enable` (`bool`), `granularity` (`uint32`) | *None* |
| **`deleteBlacklistEntry`** | `void` | `MACAddress` (`string`) | `MACAddress` |
| **`deleteMST`** | `void` | `id` (`string`) | `id` |
| **`export`** | `bool` | `fileName` (`string`) | *None* |
| **`findMST`** | `void` | `subject` (`string`), `ids` (`list`) | `subject` |
| **`getMST`** | `void` | `id` (`string`), `subject` (`string`), `enable` (`bool`), `status` (`string`), `allowedTime` (`map`) | `id` |
| **`import`** | `bool` | `fileName` (`string`) | *None* |
| **`listMST`** | `void` | `ids` (`list`) | *None* |
| **`resetMST`** | `void` | `id` (`string`) | `id` |
| **`setMST`** | `void` | `id` (`string`), `subject` (`string`), `enable` (`bool`), `allowedTime` (`map`) | `id` |
| **`setState`** | `bool` | `ID` (`string`), `state` (`string`) | *None* |
| **`statsMST`** | `void` | `id` (`string`), `enable` (`bool`), `status` (`string`), `consumed` (`uint32`), `left` (`uint32`) | `id` |

### 2.26 `Traceroute` Service Hierarchy
#### Object `Traceroute` (Example: `Traceroute`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`start_diagnostic`** | `void` | `host` (`string`), `ipversion` (`string`), `interface` (`string`), `numberoftries` (`uint32`), `timeout` (`uint32`), `datablocksize` (`uint32`), `dscp` (`uint32`), `maxhopcount` (`uint32`) | `host` |
| **`stop_diagnostic`** | `void` | `{}` *(no arguments)* | *None* |

### 2.27 `UPnP-IGD` Service Hierarchy
#### Object `UPnP-IGD` (Example: `UPnP-IGD`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`get`** | `variant` | `{}` *(no arguments)* | *None* |
| **`set`** | `bool` | `parameters` (`variant`) | *None* |

### 2.28 `USBHosts` Service Hierarchy
#### Object `USBHosts` (Example: `USBHosts`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`devicePlugged`** | `void` | `syspath` (`string`) | *None* |
| **`deviceUnplugged`** | `void` | `syspath` (`string`) | *None* |
| **`enableUSB3`** | `bool` | `enable` (`bool`) | `enable` |
| **`export`** | `void` | `{}` *(no arguments)* | *None* |
| **`getDevice`** | `usbdev_t` | `id` (`string`) | *None* |
| **`getDevices`** | `list` | `deviceClass` (`list`) | *None* |
| **`getTopology`** | `list` | `{}` *(no arguments)* | *None* |
| **`import`** | `void` | `{}` *(no arguments)* | *None* |

### 2.29 `UserInterface` Service Hierarchy
#### Object `UserInterface` (Example: `UserInterface`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`export`** | `bool` | `fileName` (`string`) | *None* |
| **`getDebugInformation`** | `variant` | `{}` *(no arguments)* | *None* |
| **`getLanguage`** | `string` | `availableLanguages` (`string`) | *None* |
| **`getState`** | `string` | `{}` *(no arguments)* | *None* |
| **`import`** | `bool` | `fileName` (`string`) | *None* |
| **`setLanguage`** | `bool` | `currentLanguage` (`string`) | `currentLanguage` |
| **`setState`** | `string` | `currentState` (`string`) | `currentState` |

### 2.30 `UserManagement` Service Hierarchy
#### Object `UserManagement` (Example: `UserManagement`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addAuthenticationLog`** | `void` | `username` (`string`), `success` (`bool`), `loginsource` (`string`), `customdata` (`customdata_t`) | *None* |
| **`addGroup`** | `bool` | `name` (`string`), `enable` (`bool`), `linux_group` (`bool`) | *None* |
| **`addPasswordValidation`** | `void` | `alias` (`string`), `minlen` (`int`), `maxlen` (`int`), `minupper` (`int`), `minlower` (`int`), `mindigit` (`int`), `minspecial` (`int`), `whitelistchar` (`string`), `blacklistchar` (`string`) | `alias`, `minlen`, `maxlen`, `minupper`, `minlower`, `mindigit`, `minspecial`, `whitelistchar`, `blacklistchar` |
| **`addUser`** | `bool` | `name` (`string`), `password` (`string`), `groups` (`list`), `enable` (`bool`), `usertype` (`string`), `salt` (`string`), `uid` (`uint32`), `linux_user` (`bool`), `friendlyname` (`string`) | *None* |
| **`addUserToGroups`** | `bool` | `name` (`string`), `groups` (`list`) | *None* |
| **`changeGroup`** | `bool` | `name` (`string`), `enable` (`bool`) | *None* |
| **`changePassword`** | `bool` | `name` (`string`), `password` (`string`) | *None* |
| **`changePasswordPrehashed`** | `bool` | `name` (`string`), `password` (`string`), `salt` (`string`), `password_type` (`string`) | *None* |
| **`changePasswordSec`** | `bool` | `name` (`string`), `password` (`string`), `old_password` (`string`), `validationRef` (`string`) | *None* |
| **`changePasswordType`** | `void` | `name` (`string`), `password_type` (`string`) | `name`, `password_type` |
| **`changeUser`** | `bool` | `name` (`string`), `password` (`string`), `groups` (`list`), `enable` (`bool`), `usertype` (`string`), `friendlyname` (`string`) | *None* |
| **`export`** | `bool` | `filename` (`string`) | *None* |
| **`getGroup`** | `list` | `name` (`string`) | *None* |
| **`getGroups`** | `list` | `{}` *(no arguments)* | *None* |
| **`getLastLoginInfo`** | `lastlogininfo_t` | `username` (`string`) | *None* |
| **`getLoginCounters`** | `counters_t` | `{}` *(no arguments)* | *None* |
| **`getUser`** | `list` | `name` (`string`) | `name` |
| **`getUserCustomData`** | `bool` | `name` (`string`), `keys` (`list`), `custom_data` (`variant`) | `name` |
| **`getUserFromKeyValue`** | `bool` | `key` (`string`), `value` (`string`), `users` (`list`) | `key`, `value` |
| **`getUserLog`** | `list` | `username` (`string`) | *None* |
| **`getUsers`** | `list` | `{}` *(no arguments)* | *None* |
| **`getUsersAndGroups`** | `bool` | `users` (`list`), `groups` (`list`) | *None* |
| **`import`** | `bool` | `filename` (`string`) | *None* |
| **`registerCallbacks`** | `bool` | `path` (`string`) | *None* |
| **`removeGroup`** | `bool` | `name` (`string`) | *None* |
| **`removePasswordValidation`** | `bool` | `alias` (`string`) | `alias` |
| **`removeUser`** | `bool` | `name` (`string`) | *None* |
| **`removeUserCustomData`** | `bool` | `name` (`string`), `keys` (`list`) | `name`, `keys` |
| **`removeUserFromGroups`** | `bool` | `name` (`string`), `groups` (`list`) | *None* |
| **`removeUsers`** | `bool` | `name` (`string`), `type` (`string`) | *None* |
| **`resetLoginCounters`** | `void` | `{}` *(no arguments)* | *None* |
| **`setUserCustomData`** | `bool` | `name` (`string`), `custom_data` (`list`) | `name`, `custom_data` |
| **`unregisterCallbacks`** | `bool` | `path` (`string`) | *None* |
| **`validatePassword`** | `string` | `alias` (`string`), `password` (`string`) | `alias`, `password` |

#### Object `UserManagement.PasswordValidation` (Example: `UserManagement.PasswordValidation`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addBlackListedPassword`** | `void` | `alias` (`string`), `passwords` (`string`) | `alias`, `passwords` |
| **`removeBlackListedPassword`** | `bool` | `alias` (`string`) | `alias` |

#### Object `UserManagement.PasswordValidation.<PasswordValidationKey>` (Example: `UserManagement.PasswordValidation.default`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addBlackListedPassword`** | `void` | `alias` (`string`), `passwords` (`string`) | `alias`, `passwords` |
| **`removeBlackListedPassword`** | `bool` | `alias` (`string`) | `alias` |

### 2.31 `VPN` Service Hierarchy
#### Object `VPN` (Example: `VPN`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`deleteIPsecConfiguration`** | `void` | `profile` (`string`) | `profile` |
| **`deletePPPConfiguration`** | `void` | `profile` (`string`) | `profile` |
| **`deleteServer`** | `void` | `server` (`string`) | `server` |
| **`deleteServerClient`** | `void` | `server` (`string`), `client` (`string`) | `server`, `client` |
| **`deleteSite2Site`** | `void` | `name` (`string`) | `name` |
| **`disconnectServerClient`** | `void` | `server` (`string`), `client` (`string`) | `server`, `client` |
| **`disconnectSite2Site`** | `void` | `name` (`string`) | `name` |
| **`enableServer`** | `void` | `enable` (`bool`), `enabled` (`bool`) | *None* |
| **`enableSite2Site`** | `void` | `enable` (`bool`), `enabled` (`bool`) | *None* |
| **`export`** | `bool` | `fileName` (`string`) | *None* |
| **`getIPsecConfiguration`** | `void` | `profile` (`string`), `settings` (`variant`) | `profile` |
| **`getPPPConfiguration`** | `void` | `profile` (`string`), `settings` (`variant`) | `profile` |
| **`getServer`** | `void` | `server` (`string`), `settings` (`variant`) | `server` |
| **`getServerClient`** | `void` | `server` (`string`), `client` (`string`), `settings` (`variant`) | `server`, `client` |
| **`getServersConfig`** | `void` | `config` (`variant`) | *None* |
| **`getSite2Site`** | `void` | `name` (`string`), `settings` (`variant`) | `name` |
| **`getSite2SitesConfig`** | `void` | `config` (`variant`) | *None* |
| **`import`** | `bool` | `fileName` (`string`) | *None* |
| **`listIPsecConfigurations`** | `void` | `profiles` (`list`) | *None* |
| **`listPPPConfigurations`** | `void` | `profiles` (`list`) | *None* |
| **`listServerClients`** | `void` | `server` (`string`), `clients` (`list`) | `server` |
| **`listServers`** | `void` | `servers` (`list`) | *None* |
| **`listSite2Site`** | `void` | `names` (`list`) | *None* |
| **`setIPsecConfiguration`** | `void` | `profile` (`string`), `settings` (`variant`) | `profile` |
| **`setPPPConfiguration`** | `void` | `profile` (`string`), `settings` (`variant`) | `profile` |
| **`setServer`** | `void` | `server` (`string`), `enable` (`bool`), `settings` (`variant`) | `server` |
| **`setServerClient`** | `void` | `server` (`string`), `client` (`string`), `enable` (`bool`), `settings` (`variant`) | `server`, `client` |
| **`setSite2Site`** | `void` | `name` (`string`), `enable` (`bool`), `settings` (`variant`) | `name` |

### 2.32 `WLanManager` Service Hierarchy
#### Object `WLanManager` (Example: `WLanManager`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`configBart`** | `void` | `configuration` (`variant`) | `configuration` |
| **`export`** | `void` | `usersetting` (`bool`), `changed` (`bool`), `data` (`variant`) | *None* |
| **`import`** | `void` | `data` (`variant`) | `data` |

#### Object `WLanManager.AccessPoint` (Example: `WLanManager.AccessPoint`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`setEnabled`** | `bool` | `enabled` (`bool`), `reason` (`string`) | `enabled`, `reason` |
| **`setPersistentEnabled`** | `bool` | `enabled` (`bool`), `reason` (`string`) | `enabled`, `reason` |

#### Object `WLanManager.AccessPoint.<AccessPointKey>` (Example: `WLanManager.AccessPoint.vap2g0priv`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`setEnabled`** | `bool` | `enabled` (`bool`), `reason` (`string`) | `enabled`, `reason` |
| **`setPersistentEnabled`** | `bool` | `enabled` (`bool`), `reason` (`string`) | `enabled`, `reason` |

#### Object `WLanManager.Band` (Example: `WLanManager.Band`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`setEnabled`** | `bool` | `enabled` (`bool`), `reason` (`string`) | `enabled`, `reason` |
| **`setPersistentEnabled`** | `bool` | `enabled` (`bool`), `reason` (`string`) | `enabled`, `reason` |

#### Object `WLanManager.Band.<BandKey>` (Example: `WLanManager.Band.2_4GHz`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`setEnabled`** | `bool` | `enabled` (`bool`), `reason` (`string`) | `enabled`, `reason` |
| **`setPersistentEnabled`** | `bool` | `enabled` (`bool`), `reason` (`string`) | `enabled`, `reason` |

#### Object `WLanManager.Bonding` (Example: `WLanManager.Bonding`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`addPrioSta`** | `void` | `mac` (`string`), `netDevName` (`string`) | `mac`, `netDevName` |
| **`delPrioSta`** | `void` | `mac` (`string`), `netDevName` (`string`) | `mac`, `netDevName` |
| **`flushAllSta`** | `void` | `{}` *(no arguments)* | *None* |
| **`setDefaultBackhaul`** | `void` | `netDevName` (`string`) | `netDevName` |

#### Object `WLanManager.Bridge` (Example: `WLanManager.Bridge`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`debug`** | `void` | `{}` *(no arguments)* | *None* |
| **`setEnabled`** | `bool` | `enabled` (`bool`), `reason` (`string`) | `enabled`, `reason` |
| **`setPersistentEnabled`** | `bool` | `enabled` (`bool`), `reason` (`string`) | `enabled`, `reason` |

#### Object `WLanManager.Bridge.<BridgeKey>` (Example: `WLanManager.Bridge.brguest`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`debug`** | `void` | `{}` *(no arguments)* | *None* |
| **`setEnabled`** | `bool` | `enabled` (`bool`), `reason` (`string`) | `enabled`, `reason` |
| **`setPersistentEnabled`** | `bool` | `enabled` (`bool`), `reason` (`string`) | `enabled`, `reason` |

#### Object `WLanManager.Bridge.<BridgeKey>.WPS` (Example: `WLanManager.Bridge.brguest.WPS`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`setVAPWPSEnable`** | `void` | `enable` (`bool`) | *None* |
| **`startPairing`** | `uint32` | `pin` (`string`) | *None* |
| **`stopPairing`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `WLanManager.Bridge.WPS` (Example: `WLanManager.Bridge.WPS`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`setVAPWPSEnable`** | `void` | `enable` (`bool`) | *None* |
| **`startPairing`** | `uint32` | `pin` (`string`) | *None* |
| **`stopPairing`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `WLanManager.Device` (Example: `WLanManager.Device`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`setEnabled`** | `bool` | `enabled` (`bool`), `reason` (`string`) | `enabled`, `reason` |
| **`setPersistentEnabled`** | `bool` | `enabled` (`bool`), `reason` (`string`) | `enabled`, `reason` |
| **`startAutoChannelSelection`** | `void` | `{}` *(no arguments)* | *None* |

#### Object `WLanManager.Endpoint` (Example: `WLanManager.Endpoint`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`debug`** | `void` | `{}` *(no arguments)* | *None* |
| **`setEnabled`** | `bool` | `enabled` (`bool`), `reason` (`string`) | `enabled`, `reason` |
| **`setPersistentEnabled`** | `bool` | `enabled` (`bool`), `reason` (`string`) | `enabled`, `reason` |

#### Object `WLanManager.Radio` (Example: `WLanManager.Radio`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`debug`** | `void` | `{}` *(no arguments)* | *None* |
| **`setEnabled`** | `bool` | `enabled` (`bool`), `reason` (`string`) | `enabled`, `reason` |
| **`setPersistentEnabled`** | `bool` | `enabled` (`bool`), `reason` (`string`) | `enabled`, `reason` |

#### Object `WLanManager.Radio.<RadioKey>` (Example: `WLanManager.Radio.rad2g0`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`debug`** | `void` | `{}` *(no arguments)* | *None* |
| **`setEnabled`** | `bool` | `enabled` (`bool`), `reason` (`string`) | `enabled`, `reason` |
| **`setPersistentEnabled`** | `bool` | `enabled` (`bool`), `reason` (`string`) | `enabled`, `reason` |

### 2.33 `WebuiupgradeService` Service Hierarchy
#### Object `WebuiupgradeService` (Example: `WebuiupgradeService`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`getLatestVersion`** | `void` | `useCachedValue` (`bool`), `url` (`string`), `updateAvailable` (`bool`), `currentVersion` (`string`), `newVersion` (`string`) | *None* |
| **`getReleaseNotes`** | `void` | `version` (`string`), `language` (`string`), `releaseNotes` (`string`) | *None* |
| **`isCustomFileTypeSupported`** | `bool` | `filetype` (`string`), `cert` (`bool`) | *None* |
| **`openfile`** | `openfile_return_t` | `filemap` (`filemap_t`), `cert` (`bool`) | *None* |
| **`upgrade`** | `void` | `url` (`string`) | *None* |
| **`verifyRUIVersion`** | `bool` | `filetype` (`string`), `version` (`string`) | *None* |

### 2.34 `eventmanager` Service Hierarchy
#### Object `eventmanager` (Example: `eventmanager`)
| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |
| :--- | :--- | :--- | :--- |
| **`get_events`** | `notification` | `channelid` (`uint32`), `events` (`list`) | *None* |
| **`open_channel`** | `notification` | `events` (`list`) | *None* |
| **`subscribe`** | `void` | `channelid` (`uint32`), `events` (`list`) | *None* |
| **`unsubscribe`** | `void` | `channelid` (`uint32`), `events` (`list`) | *None* |

### 2.35 `VoiceService.VoiceApplication` (Accessible via `POST /ws` JSON-RPC)

Although `GET /ws/VoiceService` is blocked by top-level PCB introspection ACLs (`error 13`), the following JSON-RPC methods on `VoiceService.VoiceApplication` and `VoiceService.VoiceApplication.VoiceProfile` are accessible to `admin,httpd` via `POST /ws`:

| Service (`service`) | Method (`method`) | Parameters | Verified Response / Purpose |
| :--- | :--- | :--- | :--- |
| `VoiceService.VoiceApplication` | `get` | `{}` | Returns `{"status": {"X_SOFTATHOME-COM_ConfigErrorList": ""}}` |
| `VoiceService.VoiceApplication` | `listTrunks` | `{}` | Lists configured SIP trunks (`SIP-Trunk1..4`) and registration state |
| `VoiceService.VoiceApplication` | `listHandsets` | `{}` | Lists analog FXS (`ATA`) / DECT handsets |
| `VoiceService.VoiceApplication` | `listGroups` | `{}` | Lists VoIP hunt/ring groups |
| `VoiceService.VoiceApplication` | `getCallList` | `[{"line": ""}]` | Returns call history log (`missed`, `incoming`, `outgoing` calls with timestamps and numbers) |
| `VoiceService.VoiceApplication` | `ring` | `{"handset": "..."}` | Triggers a test ring on a connected phone handset |
| `VoiceService.VoiceApplication.VoiceProfile` | `get` | `{}` | Returns `{"status": {"SIP-Trunk1": {"Name": ""}, ..., "ATA": {"Name": "ATA"}}}` |

