# KPN Box 12 (`Sagemcom F5359s`) `prplOS` / `sysbus` JSON-RPC & PCB API Reverse Engineering

**Target Hardware**: Sagemcom `F5359s` (`SagemcomFast5359_KPN`, Hardware `1.0`) + Paired Arcadyan `WE410443B-99s` (`KPN SuperWifi 1`)
**Target Firmware**: `V12.C.26.04.02` (Rescue: `V12.C.25.08.16`, Bootloader: `0.96.42-sec`)
**Software Stack**: SoftAtHome `prplOS` / `Lifebox` (`PCB` Process Communication Bus + `mod_sah_ws` `sah-ws-4` gateway + `NeMo` Network Modularity stack)

---

## 1. Key Findings & Statistics

By combining recursive PCB REST introspection (`GET /ws/<ObjectPath>`) with `sah-ws-4` JSON-RPC probing (`POST /ws`) across both the `anonymous` (unauthenticated) and `admin,httpd` (authenticated) ACL contexts, we extracted the complete live data model of `prplOS` on the KPN Box 12:

| Metric | Value |
| :--- | :--- |
| **Total Registered Root Services on `sysbus`** | **56** (`33` fully introspectable + `2` sub-object accessible + `21` internal daemon-only) |
| **Total Authenticated PCB Object Nodes** | **4,973** (`673` canonical singleton/template schemas) |
| **Total Authenticated PCB Parameters** | **31,362** (with types, read/write flags, `min`/`max`/enum validators, and live values) |
| **Total Authenticated RPC Function Instances** | **8,238** |
| **Registered `NeMo.MIB` Data Models** | **45** (`base`, `ppp`, `dhcp`, `dhcpv6`, `nat`, `netdev`, `wlanradio`, `wlanvap`, etc.) |
| **Instantiated `NeMo.Intf` Interfaces** | **130** (`data`, `ppp_vdata`, `dhcpv6_pdata`, `lan`, `bridge`, `brguest`, `ETH0..ETH3`, `rad2g0`, `rad5g0`, `vap*`, etc.) |
| **Unauthenticated (`anonymous`) Accessible PCB Objects** | **27** (`DeviceInfo`, `NMC`, `NMC.Devices`, `MSS`, `LEDs`, `PasswordRecovery`, `UserInterface`, `eventmanager`) |
| **Unauthenticated (`anonymous`) Accessible JSON-RPC Calls** | **16+** (including `NMC:getWANStatus`, `NMC.Devices:findSSW`, `NMC.Devices:getDevice`, `DeviceInfo:get`, `LEDs.LED:get`) |

---

## 2. Documentation Index (`docs/`)

| Document | Description |
| :--- | :--- |
| [**`docs/01-architecture-and-transport.md`**](./docs/01-architecture-and-transport.md) | `mod_sah_ws` HTTP/JSON-RPC transport protocol, `Content-Type` envelopes (`sah-ws-1..4`), `X-Sah-Login` / `X-Sah-Logout` session lifecycle, 4 response envelope shapes, `aiohttp` raw-IP cookie handling, and error codes |
| [**`docs/02-unauthenticated-capabilities.md`**](./docs/02-unauthenticated-capabilities.md) | Full analysis of all 27 PCB objects, 89 parameters, and 16+ JSON-RPC methods reachable **without credentials** (`NMC:getWANStatus`, `NMC.Devices:findSSW`, `NMC.Devices:getDevice`, `LEDs`, `MSS`), plus the 56-service ACL comparison matrix |
| [**`docs/03-authenticated-api-reference.md`**](./docs/03-authenticated-api-reference.md) | Complete reference of all 34+ accessible root services and every RPC method signature (`name`, return type, argument names, argument types, and mandatory flags) |
| [**`docs/04-data-structures-and-field-dictionary.md`**](./docs/04-data-structures-and-field-dictionary.md) | Exhaustive field-by-field and value-by-value dictionary for all `673` canonical PCB object schemas, all `45` `NeMo.MIB` models, and `getNetDevStats` 64-bit interface counters |
| [**`docs/05-superwifi-extender-proxy-api.md`**](./docs/05-superwifi-extender-proxy-api.md) | How the KPN Box 12 proxies `sysbus` JSON-RPC calls over MQTT to paired KPN SuperWifi extenders via `Devices.Device.<MAC>.SSW:execAPI` (including `DeviceInfo.MemoryStatus:get` and `LEDs.LED:get`) |
| [**`docs/06-homeassistant-integration-blueprint.md`**](./docs/06-homeassistant-integration-blueprint.md) | Complete architectural blueprint and entity mapping for the Home Assistant custom integration (`custom_components/kpn_box`) using Two-Tier Hybrid Polling |
| [**`docs/07-homeassistant-api-library-plan.md`**](./docs/07-homeassistant-api-library-plan.md) | Comprehensive engineering plan for the standalone async Python library (`aiokpnbox`) aligned with Home Assistant's API Library guidelines, Bronze-to-Platinum Quality Scale rules, `/python-patterns`, `/python-testing`, and `/error-handling` |

---

## 3. Repository Layout

```text

├── AGENTS.md                                       # Operational guide for AI agents working in this repo
├── README.md                                       # Repository index & quickstart
├── TASKS.md                                        # Active task tracker
├── BACKLOG.md                                      # Completed work & research log
├── docs\                                           # Comprehensive technical documentation (01..07)
├── schemas\                                        # Programmatically extracted JSON schemas
│   ├── sysbus-pcb-complete-schema.json             # All 4,973 PCB objects, 31,362 params, 8,238 functions
│   ├── unauthenticated-vs-authenticated-matrix.json# Anonymous vs admin ACL comparison matrix
│   ├── webui-api-catalog.json                      # 462 WebUI API definitions across 89 services
│   └── webui-resources-manifest.json               # Full HTTP server static asset manifest (733 files)
├── dumps\                                          # Raw live JSON dumps from 192.168.2.254
│   ├── unauthenticated\                            # Unauthenticated GET /ws/<Root> & POST /ws dumps
│   └── authenticated\                              # Authenticated GET /ws/<Root>, NeMo MIBs, SSW & RPC dumps
├── tools\                                          # Python client library, crawlers, and CLI tools
│   ├── kpn_client.py                               # Reusable KPNBoxClient with context manager auto-logout
│   ├── kpn_cli.py                                  # Command-line query & introspection tool
│   ├── probe_sysbus_model.py                       # Full PCB & JSON-RPC crawler (unauth + auth + SSW)
│   ├── extract_webui_assets.py                     # WebUI asset downloader & YAML API extractor
│   └── generate_docs.py                            # Automated Markdown documentation generator
└── raw-webui\                                      # Mirror of WebUI YAML screens, JS helpers, and i18n files
```

---

## 4. Quickstart CLI Usage (`tools/kpn_cli.py`)

```powershell
# 1. Query live WAN IPv4/IPv6 status WITHOUT authentication:
python tools/kpn_cli.py --unauth --service NMC --method getWANStatus

# 2. Discover paired SuperWifi extenders WITHOUT authentication:
python tools/kpn_cli.py --unauth --service NMC.Devices --method findSSW

# 3. Query system RAM usage (`DeviceInfo.MemoryStatus:get`) with automatic login & logout:
python tools/kpn_cli.py "--password=<ADMIN_PASSWORD>" --service DeviceInfo.MemoryStatus --method get

# 4. Query WAN PPPoE 64-bit byte/packet counters (`NeMo.Intf.ppp_vdata:getNetDevStats`):
python tools/kpn_cli.py "--password=<ADMIN_PASSWORD>" --service NeMo.Intf.ppp_vdata --method getNetDevStats

# 5. Proxy a `DeviceInfo.get` call to the paired SuperWifi extender (`02:00:00:00:02:00`):
python tools/kpn_cli.py "--password=<ADMIN_PASSWORD>" --extender 02:00:00:00:02:00 --service DeviceInfo --method get
```
