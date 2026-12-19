# KPN Box API & Desktop App

Documentation, schemas, Python tools, and a native Windows desktop app for KPN routers running KPN Software (`prplOS` / SoftAtHome `sysbus`).

Instead of relying on the router's built-in web interface, this repository documents the underlying local JSON-RPC and PCB REST API and provides ready-to-use tooling on top of it.

---

## What's Inside

- **KPN Box Desktop ([`desktop/`](./desktop/README.md))**: A standalone Go + Wails v2 + Svelte 5 Windows app for monitoring WAN status, live traffic, connected devices, DHCP leases, Wi-Fi/mesh extenders, and firewall/port-forward settings—without opening the router WebUI.
- **Python Client & CLI ([`tools/`](./tools/))**: A lightweight `KPNBoxClient` ([`kpn_client.py`](./tools/kpn_client.py)), an interactive CLI ([`kpn_cli.py`](./tools/kpn_cli.py)), and crawlers used to extract live API schemas and generate docs.
- **API Documentation ([`docs/`](./docs/))**: Protocol specs, unauthenticated vs. admin endpoints, full parameter/field dictionaries, SuperWifi proxy calls (`SSW:execAPI`), and Home Assistant integration blueprints.
- **Extracted Schemas & Scrubbed Dumps ([`schemas/`](./schemas/), [`dumps/`](./dumps/))**: Complete PCB object trees, WebUI API definitions, and anonymized/redacted live dumps captured from a KPN Box 12 and SuperWifi 1.

---

## Supported Hardware

Live API behavior has been verified on a KPN Box 12 and SuperWifi 1. Additional KPN Software models are wired up in `desktop/` using metadata from KPN's unified WebUI, with write-heavy or hardware-specific controls (such as LED dimming) safely disabled until confirmed with real device snapshots.

| Model | `ProductClass` | Role | Status |
| :--- | :--- | :--- | :--- |
| **KPN Box 12** (Sagemcom) | `F5359s` | Gateway | Verified live (Firmware `V12.C.26.04.02`) |
| **KPN SuperWifi 1** (Arcadyan) | `WE410443B-99s` | Mesh Extender | Verified live via `SSW:execAPI` |
| **KPN Box 14** (Arcadyan) | `BoxV14` | Gateway | Multi-box ready; LED dimming disabled until verified |
| **Experia Box V10** (ZTE) | `H369As` | Gateway | Multi-box ready (DSL `ppp_vvdata` support); LED dimming disabled until verified |
| **Experia Box V10A** (Arcadyan) | `VRV9517s` | Gateway | Multi-box ready (DSL `ppp_vvdata` support); LED dimming disabled until verified |
| **KPN SuperWifi 2** (Arcadyan) | `WE620242s` | Mesh Extender | Multi-box ready; LED dimming disabled until verified |
| **Experia Wifi** (Arcadyan) | `WE420223-99s` | Mesh Extender | Multi-box ready; LED dimming disabled until verified |

---

## Quick Start

### 1. Run or Build KPN Box Desktop

See [`desktop/README.md`](./desktop/README.md) for full details, session behavior, and verified switches. On a fresh clone (PowerShell):

```powershell
cd desktop/frontend
npm install
npm run build
cd ..
wails dev
```

To build a standalone Windows executable (`desktop/build/bin/KPNBoxDesktop.exe`):

```powershell
cd desktop
wails build -trimpath
```

### 2. Query Your Router with the Python CLI

Set your router password in `KPN_PASSWORD` (or pass `"--password=..."`) when running authenticated commands with [`tools/kpn_cli.py`](./tools/kpn_cli.py):

```powershell
# Unauthenticated: check live WAN IPv4/IPv6 status
python tools/kpn_cli.py --unauth --service NMC --method getWANStatus

# Unauthenticated: discover paired SuperWifi extenders
python tools/kpn_cli.py --unauth --service NMC.Devices --method findSSW

# Authenticated: check system RAM usage (logs in and cleanly logs out)
$env:KPN_PASSWORD = "your-router-admin-password"
python tools/kpn_cli.py --service DeviceInfo.MemoryStatus --method get

# Authenticated: query PPPoE 64-bit byte/packet counters
python tools/kpn_cli.py --service NeMo.Intf.ppp_vdata --method getNetDevStats

# Authenticated: proxy a call to a paired SuperWifi extender by MAC
python tools/kpn_cli.py --extender 02:00:00:00:02:00 --service DeviceInfo --method get
```

### 3. Share an Anonymized Hardware Snapshot (Optional)

If you own another KPN Software model (such as a KPN Box 14, V10, V10A, or SuperWifi 2) and want to help verify support, you can capture a read-only snapshot using `desktop/cmd/kpnsnap`:

```powershell
cd desktop
$env:KPNBOX_PASSWORD = "your-router-admin-password"
go run ./cmd/kpnsnap "-out=snapshot.json" -anonymize
```

`kpnsnap` only executes allowlisted read-only methods (`get*` and `findSSW`), redacts Wi-Fi passphrases/keys/PINs before anonymizing MACs, public IPs, serial numbers, SSIDs, and device names, and refuses to write if any redacted secret still appears in the output.

---

## Documentation ([`docs/`](./docs/))

| Guide | What It Covers |
| :--- | :--- |
| [**`docs/01-architecture-and-transport.md`**](./docs/01-architecture-and-transport.md) | `mod_sah_ws` HTTP/JSON-RPC transport, `X-Sah-Login` / `X-Sah-Logout` session lifecycle, 4 response envelope shapes, and error codes |
| [**`docs/02-unauthenticated-capabilities.md`**](./docs/02-unauthenticated-capabilities.md) | All 27 PCB objects, 89 parameters, and 16+ RPC methods available without logging in, plus the 56-service ACL comparison matrix |
| [**`docs/03-authenticated-api-reference.md`**](./docs/03-authenticated-api-reference.md) | Reference of all 34+ accessible root services and RPC method signatures |
| [**`docs/04-data-structures-and-field-dictionary.md`**](./docs/04-data-structures-and-field-dictionary.md) | Field-by-field dictionary for 673 canonical PCB object schemas, 45 `NeMo.MIB` models, and `getNetDevStats` counters |
| [**`docs/05-superwifi-extender-proxy-api.md`**](./docs/05-superwifi-extender-proxy-api.md) | How the gateway proxies JSON-RPC calls over MQTT to SuperWifi extenders via `Devices.Device.<MAC>.SSW:execAPI` |
| [**`docs/06-homeassistant-integration-blueprint.md`**](./docs/06-homeassistant-integration-blueprint.md) | Architectural blueprint for a Home Assistant integration using Two-Tier Hybrid Polling |
| [**`docs/07-homeassistant-api-library-plan.md`**](./docs/07-homeassistant-api-library-plan.md) | Engineering plan for a standalone async Python library (`aiokpnbox`) |

---

## Repository Layout

```text
KPN-API/
├── README.md                                        # Project overview & quickstart
├── AGENTS.md                                        # Operational rules for AI agents
├── TASKS.md                                         # Active task tracker
├── BACKLOG.md                                       # Research log & completed milestones
├── desktop/                                         # KPN Box Desktop (Go + Wails v2 + Svelte 5)
├── docs/                                            # Protocol & API documentation (01..07)
├── schemas/                                         # Extracted PCB, ACL, and WebUI API schemas
│   ├── sysbus-pcb-complete-schema.json              # 4,973 PCB objects, 31,362 params, 8,238 functions
│   ├── unauthenticated-vs-authenticated-matrix.json # Anonymous vs. admin ACL matrix
│   ├── webui-api-catalog.json                       # 462 WebUI API definitions across 89 services
│   └── webui-resources-manifest.json                # WebUI static asset manifest (733 files)
├── dumps/                                           # Scrubbed live JSON captures
│   ├── unauthenticated/                             # Anonymous GET /ws/<Root> & POST /ws dumps
│   └── authenticated/                               # Admin GET /ws/<Root>, NeMo MIBs, SSW & RPC dumps
├── tools/                                           # Python client, CLI, crawlers & doc generator
│   ├── kpn_client.py                                # Reusable KPNBoxClient with auto-logout
│   ├── kpn_cli.py                                   # Command-line query & introspection tool
│   ├── probe_sysbus_model.py                        # Full PCB & JSON-RPC crawler
│   ├── extract_webui_assets.py                      # WebUI asset & YAML API extractor
│   └── generate_docs.py                             # Markdown documentation generator
└── raw-webui/                                       # Mirror of stock WebUI YAML screens, JS, and i18n
```

---

## Key API Notes & Stats

- **Mapped Surface (Box 12 `V12.C.26.04.02`)**: 56 root `sysbus` services (`33` introspectable, `2` sub-object accessible, `21` internal), `4,973` PCB object nodes (`673` canonical schemas), `31,362` parameters, `8,238` RPC functions, `45` `NeMo.MIB` models, and `27` unauthenticated PCB objects.
- **Always Close Sessions (`X-Sah-Logout`)**: Every `sah.Device.Information:createContext` login increments the router's persistent `LoginSuccessCounter`. Always release contexts with `Authorization: X-Sah-Logout <contextID>` (or use `with KPNBoxClient(...) as client:` in Python / `sysbus.SessionManager` in Go). Sending `X-Sah <contextID>` on `releaseContext` does **not** close the session and returns error `196618`.
- **Example Identifiers**: Public IPs (`203.0.113.x`, `2001:db8:1234::/48`), MAC addresses (`02:00:00:00:...`), serial numbers, SSIDs, and secrets across [`dumps/`](./dumps/), [`schemas/`](./schemas/), [`docs/`](./docs/), and test fixtures are scrubbed/documentation placeholders.
