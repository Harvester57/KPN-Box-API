#!/usr/bin/env python3
"""
Generate comprehensive Markdown technical documentation in docs/ from the
extracted prplOS / sysbus PCB schemas, NeMo MIBs, JSON-RPC dumps, and
Unauthenticated vs. Authenticated matrices.
"""

import json
import re
from pathlib import Path
from typing import Any

REPO_ROOT = Path(__file__).resolve().parent.parent
SCHEMAS_DIR = REPO_ROOT / "schemas"
DUMPS_AUTH = REPO_ROOT / "dumps" / "authenticated"
DUMPS_UNAUTH = REPO_ROOT / "dumps" / "unauthenticated"
DOCS_DIR = REPO_ROOT / "docs"


def canonicalize_path(path: str, objs: dict[str, Any]) -> str:
    """
    Collapse PCB dynamic instance segments (where `attributes.instance == True`)
    into `<ParentKey>` placeholders so every singleton and template object is
    documented once with all of its parameters, validators, functions, and live values.
    """
    parts = path.split(".")
    out: list[str] = []
    cur = ""
    for p in parts:
        cur = f"{cur}.{p}" if cur else p
        obj = objs.get(cur)
        if obj and obj.get("attributes", {}).get("instance"):
            parent_name = out[-1].strip("<>") if out else "Item"
            out.append(f"<{parent_name}Key>")
        else:
            out.append(p)
    return ".".join(out)


def format_validator(val: Any) -> str:
    if not val or not isinstance(val, dict):
        return "-"
    parts = []
    if "min" in val or "max" in val:
        parts.append(f"range/len: `{val.get('min', 0)}..{val.get('max', '')}`")
    if "values" in val and isinstance(val["values"], list):
        vlist = ", ".join(f"`{x}`" for x in val["values"][:15])
        if len(val["values"]) > 15:
            vlist += f", ... ({len(val['values'])} total)"
        parts.append(f"enum: [{vlist}]")
    if not parts:
        parts.append(f"`{json.dumps(val)}`")
    return "; ".join(parts)


def format_attrs(attrs: dict[str, Any]) -> str:
    if not attrs:
        return "read-write"
    flags = [k for k, v in attrs.items() if v]
    if "read_only" not in flags:
        flags.insert(0, "writable")
    return ", ".join(f"`{f}`" for f in flags)


def safe_val_str(val: Any, max_len: int = 80) -> str:
    s = json.dumps(val, ensure_ascii=False)
    s = s.replace("|", "\\|").replace("\n", " ")
    if len(s) > max_len:
        s = s[: max_len - 3] + "..."
    return f"`{s}`"


def generate_02_unauthenticated(auth_mat: dict[str, Any], unauth_rpc: dict[str, Any]) -> None:
    unauth_objs = auth_mat["unauthenticated_objects"]
    root_probes = auth_mat["root_probe_summary"]
    rpc_comp = auth_mat["rpc_method_comparison"]

    lines = [
        "# 02 - Unauthenticated (`anonymous`) API Capabilities & Security Analysis",
        "",
        "**Target Device**: KPN Box 12 (`Sagemcom F5359s`, Firmware `V12.C.26.04.02`)",
        "**Caller Context**: Unauthenticated (`user = \"anonymous\"`, `groups = []`, no `X-Context` or `Authorization` header required)",
        "**Raw Dumps**: [`dumps/unauthenticated/`](../dumps/unauthenticated)",
        "",
        "---",
        "",
        "## 1. Executive Summary of Unauthenticated Capabilities",
        "",
        "On SoftAtHome `prplOS` (`V12.C.26.04.02`), the PCB (`sysbus`) broker assigns every HTTP request without a valid `X-Context` token to the **`anonymous` ACL role**. Rather than blocking `/ws` at the HTTP layer, `mod_sah_ws` evaluates object-level, parameter-level, and function-level ACLs inside the PCB data model.",
        "",
        "Our programmatic sweep across all **56 registered root objects** and **89 read-only RPC methods** revealed that **an unauthenticated user on the LAN (`192.168.2.0/24` or routed `192.168.50.0/24`) can access**:",
        "- **27 PCB Data-Model Objects** via `GET /ws/<ObjectPath>` (exposing **89 parameters** and **24 function signatures**).",
        "- **16 JSON-RPC Methods** via `POST /ws` (`Content-Type: application/x-sah-ws-4-call+json`).",
        "- **Live WAN IPv4/IPv6 Status (`NMC:getWANStatus`)**: Public IPv4 address (`203.0.113.250`), PPP remote gateway (`198.51.100.1`), DNS servers, WAN MAC address (`02:00:00:00:01:00`), IPv6 address, and delegated IPv6 prefix (`2001:db8:1234::/48`) are all readable **without authentication**.",
        "- **Paired SuperWifi Mesh Extender Inventory (`NMC.Devices:findSSW` & `NMC.Devices:getDevice`)**: Any unauthenticated caller can enumerate all paired KPN SuperWifi extenders (`02:00:00:00:02:00`) and pull their full device record (`IPAddress: 192.168.2.23`, `SerialNumber: SN00000002`, `ProductClass: WE410443B-99s`, `SoftwareVersion: SW1.C.24.05.03`, Wi-Fi signal telemetry, and link rates) **without logging in**.",
        "- **Hardware Identity (`DeviceInfo:get` & `DeviceInfo:getPairingInfo`)**: Model (`SagemcomFast5359_KPN`), `ProductClass` (`F5359s`), `SerialNumber` (`SN0000000000001`), `SoftwareVersion` (`V12.C.26.04.02`), and `BaseMAC` (`02:00:00:00:01:00`).",
        "- **Physical LED States (`LEDs:getRootLEDs` & `LEDs.LED:get`)**: Live color, brightness (`0..255`), blink period, and `/var/dev/led/*` device paths for all 7 chassis LEDs (`PowerGreen`, `PowerRed`, `WifiGreen`, `WifiRed`, `InternetGreen`, `PhoneGreen`, `TvGreen`).",
        "- **Mesh Master/Slave & Certificate Paths (`MSS`, `MSS.Config`, `MSS.Certificates`, `MSS.Debug.ErrorLog`)**: Exposes `/var/run/pass/cpe_client.crt`, `/perm/certs/cpe_client.key`, and historical pairing logs.",
        "",
        "---",
        "",
        "## 2. Complete Catalog of Unauthenticated JSON-RPC Methods (`POST /ws`)",
        "",
        "All methods below succeed when sent via `POST http://192.168.2.254/ws` with header `Content-Type: application/x-sah-ws-4-call+json` and **no authentication headers**:",
        "",
        "| `service` | `method` | `parameters` | Live Unauthenticated Response Summary |",
        "| :--- | :--- | :--- | :--- |",
    ]

    extra_unauth_methods = [
        ("DeviceInfo", "get", {}, '{"status": {"ProductClass": "F5359s", "SerialNumber": "SN0000000000001", "SoftwareVersion": "V12.C.26.04.02", "AdditionalSoftwareVersion": "", "BaseMAC": "02:00:00:00:01:00"}}'),
        ("DeviceInfo", "getPairingInfo", {}, '{"status": {"Manufacturer": "Sagemcom", "ModelName": "SagemcomFast5359_KPN", "SerialNumber": "SN0000000000001", "ClientCertificate": "", "SoftwareVersion": "V12.C.26.04.02"}}'),
        ("NMC", "getWANStatus", {}, '{"status": true, "data": {"LinkType": "ethernet", "LinkState": "up", "MACAddress": "02:00:00:00:01:00", "Protocol": "ppp", "ConnectionState": "Connected", "IPAddress": "203.0.113.250", "RemoteGateway": "198.51.100.1", "DNSServers": "195.121.1.34,195.121.1.66,2a02:a47f:e000::53,2a02:a47f:e000::54", "IPv6Address": "2001:db8:1234::b", "IPv6DelegatedPrefix": "2001:db8:1234::/48"}}'),
        ("NMC", "getWanModeList", {}, '{"status": "Ethernet_PPP;VDSL_PPP;ADSL_PPPOA;Ethernet_DHCP"}'),
        ("NMC.Devices", "findSSW", {}, '{"status": ["02:00:00:00:02:00"]}'),
        ("NMC.Devices", "getDevice", {"macaddress": "02:00:00:00:02:00"}, '{"status": {"Key": "02:00:00:00:02:00", "Name": "SW1-000200", "DeviceType": "SAH AP", "Active": true, "IPAddress": "192.168.2.23", "Layer2Interface": "ETH1", "SerialNumber": "SN00000002", "ProductClass": "WE410443B-99s", ...}}'),
        ("MSS", "get", {}, '{"status": {"Enable": true, "Mode": "Master", "PreviousMode": "None", "Status": "Master", "NetworkId": "kpn", "BlacklistExpression": "", "WhitelistExpression": ".*"}}'),
        ("MSS.Config", "get", {}, '{"status": {"AdvertisedName": "instellen", "MasterElectionTimeout": 10, "SlaveElectionTimeout": 180, "DefaultElectionTimeout": 60, "ConnectionTimeout": 20, "AllowMasterNoUplink": true, ...}}'),
        ("MSS.Certificates", "get", {}, '{"status": {"RootCACert": "", "ClientCert": "cpe_client.crt", "ClientKey": "cpe_client.key", "CAPath": "/var/run/pass/ca-certificates", "ClientCertPath": "/var/run/pass", "ClientKeyPath": "/perm/certs", "TlsEngine": true}}'),
        ("MSS.Debug", "get", {}, '{"status": {"LastEvent": "master pairing completed successfully", "ErrorLogMaxNumberOfEntries": 20, "ErrorLogNumberOfEntries": 3}}'),
        ("HTTPService", "getCurrentUser", {}, '{"status": {"user": "anonymous", "groups": []}}'),
        ("HTTPService", "getAuthenticationModes", {}, '{"status": {"PasswordAuthentication": true, "OneTimePasswordAuthentication": false}}'),
        ("UserInterface", "get", {}, '{"status": {"SessionTimeout": "600"}}'),
        ("PasswordRecovery", "getStatus", {}, '{"status": [true, "Enabled"]}'),
        ("LEDs", "getRootLEDs", {}, '{"status": {"PowerGreen": {"CurrentColor": "PlainGreen", "Brightness": 255, ...}, "InternetGreen": {...}, "WifiGreen": {...}}}'),
        ("LEDs.LED", "get", {}, '{"status": {"PowerGreen": {...}, "PowerRed": {...}, "WifiGreen": {...}, "WifiRed": {...}, "InternetGreen": {...}, "PhoneGreen": {...}, "TvGreen": {...}}}'),
        ("eventmanager", "get", {}, '{"status": {"longpolling_timeout": 30000, "channelinactivity_timeout": 10000, "dosprotection_timeout": 5000, "dosprotection_maxchannels": 15, "max_subscriptions": 1000, "message_servers": "default"}}'),
    ]
    for srv, mth, prm, prev in extra_unauth_methods:
        lines.append(f"| `{srv}` | `{mth}` | `{json.dumps(prm)}` | `{prev}` |")

    lines.extend([
        "",
        "---",
        "",
        "## 3. All 27 Unauthenticated PCB Objects & Field-by-Field Dictionary (`GET /ws/<ObjectPath>`)",
        "",
        "Below is every PCB object and parameter visible to an unauthenticated (`anonymous`) caller via `GET /ws/<ObjectPath>`:",
        "",
    ])

    for obj_key, obj in sorted(unauth_objs.items()):
        lines.append(f"### 3.{list(sorted(unauth_objs.keys())).index(obj_key) + 1} `{obj_key}`")
        lines.append(f"- **REST Introspection URL**: `GET http://192.168.2.254/ws/{obj_key.replace('.', '/')}`")
        lines.append(f"- **Object Attributes**: {format_attrs(obj.get('attributes', {}))} | **State**: `{obj.get('state')}`")
        if obj["functions"]:
            fn_list = []
            for f in obj["functions"]:
                args = ", ".join(f"{a['name']}: {a['type']}" for a in f.get("arguments", []))
                fn_list.append(f"`{f['name']}({args}) -> {f['return_type']}`")
            lines.append(f"- **Exposed Functions ({len(fn_list)})**: " + ", ".join(fn_list))
        if obj["parameters"]:
            lines.append("")
            lines.append("| Parameter Name | Type | Access / Attributes | Validator | Live Value |")
            lines.append("| :--- | :--- | :--- | :--- | :--- |")
            for p in obj["parameters"]:
                lines.append(
                    f"| `{p['name']}` | `{p['type']}` | {format_attrs(p.get('attributes', {}))} | {format_validator(p.get('validator'))} | {safe_val_str(p.get('value'))} |"
                )
        else:
            lines.append("- *No parameters exposed to `anonymous` on this container node.*")
        lines.append("")

    lines.extend([
        "---",
        "",
        "## 4. Root Service Access Matrix: Unauthenticated (`anonymous`) vs. Authenticated (`admin,httpd`)",
        "",
        "| Root Service | Unauthenticated `GET /ws/<Root>` | Unauthenticated `POST .get` | Authenticated `GET /ws/<Root>` | Authenticated `POST .get` | Notes |",
        "| :--- | :--- | :--- | :--- | :--- | :--- |",
    ])

    pcb = json.loads((SCHEMAS_DIR / "sysbus-pcb-complete-schema.json").read_text(encoding="utf-8"))
    auth_objs = pcb["objects"]

    for root in sorted(root_probes.keys()):
        if "/" in root:
            continue
        up = root_probes[root]
        u_get = f"Allowed ({up['introspect_parameter_count']} params, {up['introspect_function_count']} funcs)" if up["introspect_get_accessible"] else "Denied (`error 13` / empty)"
        u_post_resp = up["rpc_get_response"]
        u_post = "Allowed" if (isinstance(u_post_resp, dict) and u_post_resp.get("status") not in (None, {}) and "error" not in u_post_resp and "errors" not in u_post_resp) else "Denied (`error 13`)"
        if root in auth_objs:
            ao = auth_objs[root]
            a_get = f"Full (`{ao['parameter_count']}` params, `{ao['function_count']}` funcs, `{len(ao['child_keys'])}` children)"
            a_post = "Allowed"
            note = "Publicly readable subset" if up["introspect_get_accessible"] else "Requires `admin,httpd` session"
        else:
            a_get = "Daemon-only (`error 13`)"
            a_post = "Allowed (`VoiceApplication`)" if root == "VoiceService" else ("Allowed (`LEDs.LED`)" if root == "LEDs" else "Daemon-only (`error 13`)")
            note = "Sub-objects accessible to `admin,httpd`" if root in ("LEDs", "VoiceService") else "Internal PCB daemon (exposed via `NeMo`/`NMC`)"
        lines.append(f"| `{root}` | {u_get} | {u_post} | {a_get} | {a_post} | {note} |")

    (DOCS_DIR / "02-unauthenticated-capabilities.md").write_text("\n".join(lines) + "\n", encoding="utf-8")
    print("[+] Generated docs/02-unauthenticated-capabilities.md")


def generate_03_authenticated_reference(pcb: dict[str, Any], auth_rpc: dict[str, Any]) -> None:
    objs = pcb["objects"]

    # Group canonical objects by root service
    by_root: dict[str, dict[str, Any]] = {}
    for path, o in objs.items():
        root = path.split(".")[0]
        cpath = canonicalize_path(path, objs)
        by_root.setdefault(root, {})
        if cpath not in by_root[root]:
            by_root[root][cpath] = {
                "canonical_path": cpath,
                "example_path": path,
                "instance_count_seen": 1,
                "attributes": o["attributes"],
                "parameters": {p["name"]: dict(p) for p in o["parameters"]},
                "functions": {f["name"]: dict(f) for f in o["functions"]},
            }
        else:
            entry = by_root[root][cpath]
            entry["instance_count_seen"] += 1
            for p in o["parameters"]:
                if p["name"] not in entry["parameters"] or entry["parameters"][p["name"]].get("value") in ("", None, 0, False):
                    entry["parameters"][p["name"]] = dict(p)
            for f in o["functions"]:
                if f["name"] not in entry["functions"]:
                    entry["functions"][f["name"]] = dict(f)

    lines = [
        "# 03 - Authenticated (`admin,httpd`) `prplOS` / `sysbus` JSON-RPC API Reference",
        "",
        "**Target Device**: KPN Box 12 (`Sagemcom F5359s`, Firmware `V12.C.26.04.02`)",
        f"**Total Extracted PCB Objects**: `{pcb['statistics']['total_authenticated_pcb_objects']}` (`{pcb['statistics']['total_authenticated_parameters']}` parameters, `{pcb['statistics']['total_authenticated_functions']}` RPC function instances)",
        "**Raw Dumps**: [`dumps/authenticated/`](../dumps/authenticated) | **Master Schema**: [`schemas/sysbus-pcb-complete-schema.json`](../schemas/sysbus-pcb-complete-schema.json)",
        "",
        "---",
        "",
        "## 1. Overview of All 34 Accessible Root Services",
        "",
        "| Root Service | Total PCB Subtree Objects | Canonical Object Types | Total RPC Function Signatures | Primary Subsystem Responsibility |",
        "| :--- | :--- | :--- | :--- | :--- |",
    ]

    descriptions = {
        "DHCPv4": "IPv4 DHCP Server pools (`default`, `guest`), static reservations, active client leases, and DHCP options",
        "DHCPv6": "IPv6 DHCPv6 Server pools (`lan`, `guest`), prefix/address assignment, and DUID bindings",
        "DNS": "Local DNS forwarder, static DNS routes (`DNS.Server.Route`), and LAN/Guest DNS server lists",
        "DeviceInfo": "Hardware identity, firmware/bootloader versions, uptime, and system RAM (`DeviceInfo.MemoryStatus`)",
        "Devices": "Unified host/topology discovery database (`Devices.Device.<Key>`), active LAN/Wi-Fi stations, and SSW proxy",
        "DynDNS": "Dynamic DNS client configuration (`addHost`, `delHost`, `getHosts`, `getServices`)",
        "Firewall": "Stateful IPv4/IPv6 firewall levels, Port Forwarding, DMZ, IPv6 Pinholes, Custom Rules, and NAT redirects",
        "HTTPService": "Web server session management, current user/groups inspection, and authentication mode queries",
        "IPPingDiagnostics": "ICMPv4/ICMPv6 ping diagnostic runner (`execDiagnostic`, `stopDiagnostic`)",
        "LEDs": "Hardware chassis LED status and brightness/color control (`PowerGreen`, `WifiGreen`, `InternetGreen`, etc.)",
        "MSS": "Master/Slave Service election and mesh controller role (`Master` vs `Slave`)",
        "NMC": "Network Management Core: WAN status, Wi-Fi/Guest master switches, backup/restore, reboot/reset, SSW lookup",
        "NeMo": "Network Modularity stack: 130 logical/physical interfaces (`NeMo.Intf.*`) and 45 MIB schemas (`NeMo.MIB.*`)",
        "NetMaster": "High-level WAN/LAN bridge & interface IPv4/IPv6 orchestrator (`NetMaster.LAN.default.Bridge.*`)",
        "PasswordRecovery": "Physical reset/recovery workflow for admin credentials",
        "Phonebook": "VoIP/DECT contact directory CRUD management (`23` methods)",
        "Probe": "Internal telemetry & event probe configuration",
        "SAHPairing": "SoftAtHome WPS / EasyMesh / SuperWifi extender pairing controller and MAC ACLs",
        "SSW": "Smart/SuperWiFi mesh band steering, AP roaming, station metrics, and IEEE 1905 DataElements",
        "Scheduler": "Time-based activation schedules (Wi-Fi night scheduler, rule schedules)",
        "StorageService": "USB/NAS storage volume management and disk SMART health checks (`24` methods)",
        "Syslog": "System log reader (`getUserSyslog`)",
        "Tessares": "Multipath TCP (MPTCP) / Hybrid LTE+DSL bonding authentication keys",
        "Time": "System clock, NTP client synchronization (`ntp1.kpn.net`), and timezone management (`34` parameters)",
        "ToD": "Time-of-Day parental access control & per-device Max Surf Time (`MST`) rules",
        "Traceroute": "IPv4/IPv6 traceroute diagnostic engine and per-hop RTT results (`Traceroute.RouteHops`)",
        "UPnP-IGD": "Universal Plug and Play Internet Gateway Device (`UPnP-IGD`) status and PnP-X descriptors",
        "USBHosts": "Physical USB controller & connected USB device enumeration (`enableUSB3`, `getDevices`)",
        "UserInterface": "WebUI language, session timeout (`600s`), and debug state",
        "UserManagement": "System users (`admin`, `user`, etc.), groups, password hashing/validation, and login attempt counters",
        "VPN": "IPsec / PPP VPN server & site-to-site tunnel management (`28` methods)",
        "WLanManager": "Low-level Broadcom Wi-Fi AccessPoint, Radio, Endpoint, and Repeater manager",
        "WebuiupgradeService": "Remote UI / firmware version check (`getLatestVersion`, `upgrade`, `getReleaseNotes`)",
        "eventmanager": "Long-polling asynchronous event subscription bus (`open_channel`, `get_events`, `subscribe`)",
    }

    for root in sorted(by_root.keys()):
        total_sub = sum(x["instance_count_seen"] for x in by_root[root].values())
        canon_cnt = len(by_root[root])
        fn_cnt = sum(len(x["functions"]) for x in by_root[root].values())
        desc = descriptions.get(root, "-")
        lines.append(f"| **`{root}`** | `{total_sub}` | `{canon_cnt}` | `{fn_cnt}` | {desc} |")

    lines.extend([
        "",
        "---",
        "",
        "## 2. Complete RPC Function Reference by Root Service",
        "",
        "Every method below can be invoked via `POST http://192.168.2.254/ws` with `{\"service\": \"<ObjectPath>\", \"method\": \"<MethodName>\", \"parameters\": { ... }}`:",
        "",
    ])

    for root in sorted(by_root.keys()):
        lines.append(f"### 2.{list(sorted(by_root.keys())).index(root) + 1} `{root}` Service Hierarchy")
        has_any_fn = False
        for cpath, cinfo in sorted(by_root[root].items()):
            funcs = cinfo["functions"]
            if not funcs:
                continue
            has_any_fn = True
            lines.append(f"#### Object `{cpath}` (Example: `{cinfo['example_path']}`)")
            lines.append("| Method (`method`) | Return Type | Arguments (`parameters` JSON keys) | Mandatory Args |")
            lines.append("| :--- | :--- | :--- | :--- |")
            for fname, fdef in sorted(funcs.items()):
                args = fdef.get("arguments", [])
                if args:
                    arg_str = ", ".join(f"`{a['name']}` (`{a['type']}`)" for a in args)
                    mand_str = ", ".join(
                        f"`{a['name']}`"
                        for a in args
                        if a.get("attributes", {}).get("mandatory")
                    ) or "*None*"
                else:
                    arg_str = "`{}` *(no arguments)*"
                    mand_str = "*None*"
                lines.append(f"| **`{fname}`** | `{fdef['return_type']}` | {arg_str} | {mand_str} |")
            lines.append("")
        if not has_any_fn:
            lines.append(f"- *All objects under `{root}` are data-container nodes accessed via standard PCB `get` / `set` methods.*")
            lines.append("")

    # Also add VoiceService which is accessible via POST RPC even though GET /ws/VoiceService is blocked
    lines.extend([
        "### 2.35 `VoiceService.VoiceApplication` (Accessible via `POST /ws` JSON-RPC)",
        "",
        "Although `GET /ws/VoiceService` is blocked by top-level PCB introspection ACLs (`error 13`), the following JSON-RPC methods on `VoiceService.VoiceApplication` and `VoiceService.VoiceApplication.VoiceProfile` are accessible to `admin,httpd` via `POST /ws`:",
        "",
        "| Service (`service`) | Method (`method`) | Parameters | Verified Response / Purpose |",
        "| :--- | :--- | :--- | :--- |",
        "| `VoiceService.VoiceApplication` | `get` | `{}` | Returns `{\"status\": {\"X_SOFTATHOME-COM_ConfigErrorList\": \"\"}}` |",
        "| `VoiceService.VoiceApplication` | `listTrunks` | `{}` | Lists configured SIP trunks (`SIP-Trunk1..4`) and registration state |",
        "| `VoiceService.VoiceApplication` | `listHandsets` | `{}` | Lists analog FXS (`ATA`) / DECT handsets |",
        "| `VoiceService.VoiceApplication` | `listGroups` | `{}` | Lists VoIP hunt/ring groups |",
        "| `VoiceService.VoiceApplication` | `getCallList` | `[{\"line\": \"\"}]` | Returns call history log (`missed`, `incoming`, `outgoing` calls with timestamps and numbers) |",
        "| `VoiceService.VoiceApplication` | `ring` | `{\"handset\": \"...\"}` | Triggers a test ring on a connected phone handset |",
        "| `VoiceService.VoiceApplication.VoiceProfile` | `get` | `{}` | Returns `{\"status\": {\"SIP-Trunk1\": {\"Name\": \"\"}, ..., \"ATA\": {\"Name\": \"ATA\"}}}` |",
        "",
    ])

    (DOCS_DIR / "03-authenticated-api-reference.md").write_text("\n".join(lines) + "\n", encoding="utf-8")
    print("[+] Generated docs/03-authenticated-api-reference.md")


def generate_04_data_structures(pcb: dict[str, Any], nemo_dump: dict[str, Any]) -> None:
    objs = pcb["objects"]

    # Group canonical objects
    canon_map: dict[str, dict[str, Any]] = {}
    for path, o in objs.items():
        cpath = canonicalize_path(path, objs)
        if cpath not in canon_map:
            canon_map[cpath] = {
                "canonical_path": cpath,
                "example_path": path,
                "instance_count": 1,
                "attributes": o["attributes"],
                "parameters": {p["name"]: dict(p) for p in o["parameters"]},
            }
        else:
            canon_map[cpath]["instance_count"] += 1
            for p in o["parameters"]:
                if p["name"] not in canon_map[cpath]["parameters"] or canon_map[cpath]["parameters"][p["name"]].get("value") in ("", None, 0, False):
                    canon_map[cpath]["parameters"][p["name"]] = dict(p)

    lines = [
        "# 04 - Data Structures, `NeMo` MIBs & Field-by-Field Dictionary",
        "",
        "**Target Device**: KPN Box 12 (`Sagemcom F5359s`, Firmware `V12.C.26.04.02`)",
        "",
        "This document provides the complete field-by-field and value-by-value reference for the data structures returned by the KPN Box 12 `prplOS` JSON-RPC API (`POST /ws` and `GET /ws/<ObjectPath>`), including:",
        "1. **All 45 `NeMo` (`Network Modularity`) MIB Data Models** and the **130 `NeMo.Intf` interface instances**.",
        "2. **Core System, WAN, LAN, Wi-Fi, Mesh, Firewall, DHCP, DNS, Time, User, and Device Data Models** with exact data types, mutability (`read_only` vs `writable`), validators (`min`/`max`/enums), and live values.",
        "",
        "---",
        "",
        "## 1. `NeMo` (`Network Modularity`) Architecture & MIB Dictionary",
        "",
        "In SoftAtHome `prplOS`, every physical port (`ETH0..ETH3`, `eth0..eth4`, `dsl0`, `rad2g0`, `rad5g0`, `usb0`), virtual access point (`vap2g0priv`, `vap5g0priv`, `vap2g0guest`, `vap5g0guest`, `vap2g0ext`, `vap5g0ext`), bridge (`lan`, `bridge`, `brguest`), VLAN (`vlan_data`, `vlan_iptv`), PPP session (`ppp_vdata`), and logical interface (`data`, `iptv`, `voip`, `wwan`, `dhcpv6_pdata`) is represented as an instance under **`NeMo.Intf.<IntfKey>`** (`130` instances total).",
        "",
        "Each `NeMo.Intf.<IntfKey>` instance attaches one or more **MIBs (`Management Information Bases`)** depending on its layer and role. Calling:",
        "```json",
        "{\"service\": \"NeMo.Intf.data\", \"method\": \"getMIBs\", \"parameters\": {}}",
        "```",
        "returns a dictionary keyed by MIB name (`base`, `ppp`, `dhcp`, `dhcpv6`, `nat`, `netdev`, `statmon`, `wan`, `wlanradio`, `wlanvap`, etc.).",
        "",
        "### 1.1 Key Logical & Physical `NeMo.Intf` Interfaces on KPN Box 12",
        "",
        "| `NeMo.Intf` Key | Interface Role | Active MIBs Attached | Live `getNetDevStats` Counter Support |",
        "| :--- | :--- | :--- | :--- |",
    ]

    intf_roles = {
        "data": "Logical Upstream WAN Interface (PPPoE over Fiber VLAN)",
        "primdata": "Primary WAN Logical Container",
        "ppp_vdata": "Active WAN PPPoE Session (`ppp0`, IP `203.0.113.250`)",
        "dhcpv6_pdata": "WAN DHCPv6 Client & Prefix Delegation (`2001:db8:1234::/48`)",
        "vlan_data": "WAN VLAN 6 (`eth4.6`) Fiber ONT Tagging Interface",
        "eth4": "Physical 1GbE/2.5GbE WAN Port (`WAN` RJ45 to Fiber ONT)",
        "lan": "Top-Level Trusted Home LAN Logical Interface (`192.168.2.254/24`)",
        "bridge": "Primary LAN Linux Bridge (`br-lan`, MAC `02:00:00:00:01:00`)",
        "brguest": "Guest Network Linux Bridge (`br-guest`, `192.168.178.x`)",
        "ETH0": "Physical Gigabit LAN Port 1 (`eth0` -> ASUS GT-AX6000 `192.168.2.1`)",
        "ETH1": "Physical Gigabit LAN Port 2 (`eth1` -> SuperWifi Extender `192.168.2.23`)",
        "ETH2": "Physical Gigabit LAN Port 3 (`eth2`)",
        "ETH3": "Physical 2.5GbE LAN Port 4 (`eth3`)",
        "rad2g0": "Broadcom 2.4 GHz 802.11ax Physical Radio (`wl0`)",
        "rad5g0": "Broadcom 5 GHz 802.11ax Physical Radio (`wl1`)",
        "vap2g0priv": "2.4 GHz Main Private Wi-Fi VAP (`SSID: KPN_EXAMPLE`)",
        "vap5g0priv": "5 GHz Main Private Wi-Fi VAP (`SSID: KPN_EXAMPLE`)",
        "vap2g0guest": "2.4 GHz Guest Wi-Fi VAP (`SSID: KPN_EXAMPLE-gast`)",
        "vap5g0guest": "5 GHz Guest Wi-Fi VAP (`SSID: KPN_EXAMPLE-gast`)",
        "vap2g0ext": "2.4 GHz Extra Wi-Fi VAP",
        "vap5g0ext": "5 GHz Extra Wi-Fi VAP",
        "vap2g0backhaul": "2.4 GHz Hidden SuperWifi Mesh Backhaul VAP",
        "vap5g0backhaul": "5 GHz Hidden SuperWifi Mesh Backhaul VAP",
        "iptv": "KPN Interactive TV (`iTV` VLAN 4) Interface",
        "voip": "SIP VoIP Logical Interface",
        "wwan": "4G/LTE USB Dongle Backup WAN Interface",
    }

    for intf_key, intf_data in nemo_dump.items():
        mibs_resp = intf_data.get("getMIBs", {}).get("status", {})
        mib_names = sorted(mibs_resp.keys()) if isinstance(mibs_resp, dict) else []
        stats_resp = intf_data.get("getNetDevStats", {}).get("status", {})
        has_stats = isinstance(stats_resp, dict) and "RxBytes" in stats_resp
        rx_tx = f"Yes (`RxBytes={stats_resp.get('RxBytes')}`, `TxBytes={stats_resp.get('TxBytes')}`)" if has_stats else "No (Logical container)"
        role = intf_roles.get(intf_key, "Physical/Virtual Interface")
        lines.append(f"| **`NeMo.Intf.{intf_key}`** | {role} | {', '.join(f'`{m}`' for m in mib_names[:10])} | {rx_tx} |")

    lines.extend([
        "",
        "### 1.2 `getNetDevStats` Counter Structure (`NeMo.Intf.<Intf>:getNetDevStats`)",
        "",
        "Calling `{\"service\": \"NeMo.Intf.<Intf>\", \"method\": \"getNetDevStats\", \"parameters\": {}}` on any netdev-bound interface (`bridge`, `ETH0..ETH3`, `eth0..eth4`, `ppp_vdata`, `vlan_data`, `rad2g0`, `rad5g0`, `vap2g0priv`, `vap5g0priv`, `brguest`) returns 23 real-time Linux kernel `/proc/net/dev` 64-bit counters:",
        "",
        "| Field Name | Type | Unit | Description | Example (`NeMo.Intf.ppp_vdata`) |",
        "| :--- | :--- | :--- | :--- | :--- |",
    ])
    ppp_stats = nemo_dump.get("ppp_vdata", {}).get("getNetDevStats", {}).get("status", {})
    stat_descs = {
        "RxBytes": ("uint64", "bytes", "Total bytes received on interface"),
        "RxPackets": ("uint64", "packets", "Total packets received on interface"),
        "RxErrors": ("uint64", "packets", "Bad packets received"),
        "RxDropped": ("uint64", "packets", "Received packets dropped (no buffer space)"),
        "RxFifo": ("uint64", "errors", "FIFO overrun errors on receive"),
        "RxFrame": ("uint64", "errors", "Frame alignment errors on receive"),
        "RxCompressed": ("uint64", "packets", "Compressed packets received"),
        "RxMulticast": ("uint64", "packets", "Multicast packets received"),
        "TxBytes": ("uint64", "bytes", "Total bytes transmitted on interface"),
        "TxPackets": ("uint64", "packets", "Total packets transmitted on interface"),
        "TxErrors": ("uint64", "packets", "Packet transmit problems"),
        "TxDropped": ("uint64", "packets", "Transmit packets dropped"),
        "TxFifo": ("uint64", "errors", "FIFO underrun errors on transmit"),
        "TxCollisions": ("uint64", "events", "Ethernet collisions detected"),
        "TxCarrier": ("uint64", "errors", "Carrier loss errors on transmit"),
        "TxCompressed": ("uint64", "packets", "Compressed packets transmitted"),
    }
    for k, (tp, unit, dsc) in stat_descs.items():
        lines.append(f"| `{k}` | `{tp}` | {unit} | {dsc} | `{ppp_stats.get(k, 0)}` |")

    lines.extend([
        "",
        "---",
        "",
        "## 2. Core PCB Data Models: Field-by-Field Reference",
        "",
        "Below are the complete parameter dictionaries (including data types, read/write attributes, validators, and live values from `192.168.2.254`) for the primary PCB objects.",
        "",
    ])

    priority_prefixes = [
        "DeviceInfo",
        "NMC",
        "Devices",
        "Firewall",
        "DHCPv4",
        "DHCPv6",
        "DNS",
        "NetMaster",
        "Time",
        "ToD",
        "Scheduler",
        "UPnP-IGD",
        "LEDs",
        "SSW",
        "SAHPairing",
        "WLanManager",
        "UserManagement",
        "HTTPService",
        "UserInterface",
        "PasswordRecovery",
        "DynDNS",
        "IPPingDiagnostics",
        "Traceroute",
        "USBHosts",
        "StorageService",
        "VPN",
        "WebuiupgradeService",
        "Syslog",
        "Tessares",
        "Probe",
        "MSS",
        "eventmanager",
    ]

    sec_idx = 0
    for pref in priority_prefixes:
        matching = [
            (cp, cobj)
            for cp, cobj in sorted(canon_map.items())
            if (cp == pref or cp.startswith(pref + ".")) and len(cobj["parameters"]) > 0
        ]
        if not matching:
            continue
        sec_idx += 1
        lines.append(f"### 2.{sec_idx} `{pref}` Data Model Objects")
        lines.append("")
        for cp, cobj in matching:
            lines.append(f"#### `{cp}` (Instances seen: `{cobj['instance_count']}`, Example: `{cobj['example_path']}`)")
            lines.append("| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |")
            lines.append("| :--- | :--- | :--- | :--- | :--- |")
            for pname, p in sorted(cobj["parameters"].items()):
                lines.append(
                    f"| `{pname}` | `{p['type']}` | {format_attrs(p.get('attributes', {}))} | {format_validator(p.get('validator'))} | {safe_val_str(p.get('value'))} |"
                )
            lines.append("")

    # Also document the NeMo.Intf.<IntfKey> sub-objects (MIB parameters!)
    lines.extend([
        f"### 2.{sec_idx + 1} `NeMo.Intf.<IntfKey>` Interface & MIB Parameter Models",
        "",
    ])
    nemo_matching = [
        (cp, cobj)
        for cp, cobj in sorted(canon_map.items())
        if cp.startswith("NeMo.Intf") and len(cobj["parameters"]) > 0
    ]
    for cp, cobj in nemo_matching:
        lines.append(f"#### `{cp}` (Instances seen: `{cobj['instance_count']}`, Example: `{cobj['example_path']}`)")
        lines.append("| Parameter Name | Type | Attributes | Validator / Allowed Values | Live Value |")
        lines.append("| :--- | :--- | :--- | :--- | :--- |")
        for pname, p in sorted(cobj["parameters"].items()):
            lines.append(
                f"| `{pname}` | `{p['type']}` | {format_attrs(p.get('attributes', {}))} | {format_validator(p.get('validator'))} | {safe_val_str(p.get('value'))} |"
            )
        lines.append("")

    (DOCS_DIR / "04-data-structures-and-field-dictionary.md").write_text("\n".join(lines) + "\n", encoding="utf-8")
    print("[+] Generated docs/04-data-structures-and-field-dictionary.md")


def generate_05_superwifi_proxy(ext_dump: dict[str, Any]) -> None:
    lines = [
        "# 05 - KPN SuperWifi Mesh Extender Proxy API (`Devices.Device.<MAC>.SSW:execAPI`)",
        "",
        "**Gateway**: KPN Box 12 (`192.168.2.254`)",
        "**Paired Mesh Extender Discovered**: `SW1-000200` (`MAC: 02:00:00:00:02:00`, `IP: 192.168.2.23`, Arcadyan `WE410443B-99s`, Firmware `SW1.C.24.05.03`)",
        "**Raw Dump**: [`dumps/authenticated/SuperWifi_Extender_SSW_execAPI.json`](../dumps/authenticated/SuperWifi_Extender_SSW_execAPI.json)",
        "",
        "---",
        "",
        "## 1. How the MQTT `SSW:execAPI` Proxy Works",
        "",
        "Paired KPN SuperWifi extenders (`SW1` / `SW2`) run their own SoftAtHome `prplOS` / `sysbus` stack and maintain a persistent TLS MQTT session (`Protocol: MQTT`, `State: Synced`) to the master KPN Box 12 (`192.168.2.254`).",
        "",
        "Instead of requiring clients to log in separately to each extender's IP address (`192.168.2.23`), the master KPN Box 12 exposes an RPC proxy method `execAPI` on `Devices.Device.<EXTENDER_MAC>.SSW`:",
        "",
        "```json",
        "{",
        "  \"service\": \"Devices.Device.02:00:00:00:02:00.SSW\",",
        "  \"method\": \"execAPI\",",
        "  \"parameters\": {",
        "    \"service\": \"DeviceInfo\",",
        "    \"method\": \"get\",",
        "    \"parameters\": {}",
        "  }",
        "}",
        "```",
        "",
        "When invoked on `192.168.2.254` (with the gateway's `X-Context` session), the KPN Box 12 encapsulates the inner `{\"service\", \"method\", \"parameters\"}` payload over MQTT to `02:00:00:00:02:00`, executes it on the extender's local `sysbus`, and returns the extender's response inline.",
        "",
        "---",
        "",
        "## 2. Discovering Paired SuperWifi Extenders",
        "",
        "### Method A: `NMC.Devices:findSSW` (Works Unauthenticated & Authenticated)",
        "```json",
        "{\"service\": \"NMC.Devices\", \"method\": \"findSSW\", \"parameters\": {}}",
        "```",
        "**Response**:",
        "```json",
        "{\"status\": [\"02:00:00:00:02:00\"]}",
        "```",
        "",
        "### Method B: `NMC.Devices:getDevice` (Works Unauthenticated & Authenticated)",
        "```json",
        "{\"service\": \"NMC.Devices\", \"method\": \"getDevice\", \"parameters\": {\"macaddress\": \"02:00:00:00:02:00\"}}",
        "```",
        "Returns the gateway-side representation of the extender, including its backhaul interface (`Layer2Interface: \"ETH1\"`, `UplinkType: \"Ethernet\"`), IP address (`192.168.2.23`), and `SSW` synchronization metadata.",
        "",
        "---",
        "",
        "## 3. Verified `SSW:execAPI` Calls Against `02:00:00:00:02:00`",
        "",
        "### 3.1 Extender `DeviceInfo.get`",
        "```json",
        json.dumps(ext_dump.get("DeviceInfo.get", {}), indent=2),
        "```",
        "",
        "### 3.2 Extender `NMC.Wifi.get`",
        "```json",
        json.dumps(ext_dump.get("NMC.Wifi.get", {}), indent=2),
        "```",
        "",
        "### 3.3 Extender `NMC.Guest.get`",
        "```json",
        json.dumps(ext_dump.get("NMC.Guest.get", {}), indent=2),
        "```",
        "",
        "### 3.4 Extender `Time.getTime`",
        "```json",
        json.dumps(ext_dump.get("Time.getTime", {}), indent=2),
        "```",
        "",
        "### 3.5 Extender `NeMo.Intf.lan.getMIBs` (Connected Stations & Radio State on Extender)",
        "Returns the extender's complete `base`, `wlanradio` (`rad2g0`, `rad5g0`), and `wlanvap` (`vap2g0priv`, `vap5g0priv`, including every Wi-Fi client currently associated to the SuperWifi extender and its RSSI/MCS rate!).",
    ]
    (DOCS_DIR / "05-superwifi-extender-proxy-api.md").write_text("\n".join(lines) + "\n", encoding="utf-8")
    print("[+] Generated docs/05-superwifi-extender-proxy-api.md")


def generate_06_homeassistant_blueprint() -> None:
    lines = [
        "# 06 - Home Assistant Custom Integration Blueprint (`custom_components/kpn_box`)",
        "",
        "**Target Platform**: Home Assistant OS (`192.168.2.50` on `ha-host`) -> KPN Box 12 (`192.168.2.254`) & KPN SuperWifi Extender (`02:00:00:00:02:00`)",
        "",
        "---",
        "",
        "## 1. Architectural Design & Session Concurrency Strategy",
        "",
        "### 1.1 Solving the Single-Session WebUI Lockout Problem",
        "On Sagemcom firmware `V12.C.26.04.02`, holding an open authenticated `webui` context indefinitely can conflict with interactive browser logins at `http://192.168.2.254`. Based on our protocol analysis, we can eliminate this problem completely using a **Two-Tier Hybrid Polling Architecture**:",
        "",
        "1. **Tier 1 - Fast Unauthenticated Polling (Every `10s - 15s`, Zero Session Lock)**:",
        "   - Because `NMC:getWANStatus`, `DeviceInfo:get`, `LEDs.LED:get`, `NMC.Devices:findSSW`, and `NMC.Devices:getDevice` work **completely unauthenticated**, Home Assistant can poll WAN link status, external IPv4/IPv6 addresses, SuperWifi mesh extender status, and LED states every 10 seconds with **zero login overhead and zero impact on the WebUI**.",
        "2. **Tier 2 - Ephemeral Authenticated Batch Polling (Every `60s`, `< 250ms` Session Lifetime)**:",
        "   - For authenticated telemetry (memory usage `DeviceInfo.MemoryStatus`, interface byte/packet counters `NeMo.Intf.*:getNetDevStats`, connected LAN/Wi-Fi host table `Devices:get`, DHCP leases, Wi-Fi/Guest state, Firewall/DMZ/UPnP state, and SuperWifi extender `SSW:execAPI` stats), the `DataUpdateCoordinator` opens a context (`createContext`), pipelines the 6-8 JSON-RPC requests over a single HTTP keep-alive connection (`~180ms` total), and **immediately calls `releaseContext` (`Authorization: X-Sah-Logout <ctx>`) in a `finally` block**.",
        "   - Because the session is open for less than `0.25s` once per minute, interactive WebUI logins are never blocked.",
        "",
        "---",
        "",
        "## 2. Home Assistant Device Registry Hierarchy",
        "",
        "The integration automatically registers **2 (or more) linked devices** in Home Assistant's Device Registry:",
        "",
        "1. **Primary Gateway Device (`KPN Box 12 - F5359s`)**:",
        "   - `identifiers`: `{(\"kpn_box\", \"SN0000000000001\")}`",
        "   - `connections`: `{(\"mac\", \"02:00:00:00:01:00\")}`",
        "   - `manufacturer`: `\"Sagemcom\"`",
        "   - `model`: `\"F5359s (SagemcomFast5359_KPN)\"`",
        "   - `sw_version`: `\"V12.C.26.04.02\"`",
        "   - `hw_version`: `\"1.0 (Bootloader 0.96.42-sec)\"`",
        "   - `configuration_url`: `\"http://192.168.2.254\"`",
        "2. **Child Mesh Extender Device (`KPN SuperWifi 1 - SW1-000200`)**:",
        "   - `identifiers`: `{(\"kpn_box\", \"SN00000002\")}`",
        "   - `connections`: `{(\"mac\", \"02:00:00:00:02:00\")}`",
        "   - `via_device`: `(\"kpn_box\", \"SN0000000000001\")`",
        "   - `manufacturer`: `\"Arcadyan\"`",
        "   - `model`: `\"WE410443B-99s (SuperWifi 1)\"`",
        "   - `sw_version`: `\"SW1.C.24.05.03\"`",
        "",
        "---",
        "",
        "## 3. Complete Entity Mapping Matrix",
        "",
        "### 3.1 Sensors (`sensor` platform)",
        "",
        "| Entity Name | Device | `sysbus` Service & Method | JSON Field Path | Unit / Device Class | Auth Tier |",
        "| :--- | :--- | :--- | :--- | :--- | :--- |",
        "| **WAN IPv4 Address** | KPN Box 12 | `NMC:getWANStatus` | `data.IPAddress` (`203.0.113.250`) | IP string | Unauth (Tier 1) |",
        "| **WAN Remote Gateway** | KPN Box 12 | `NMC:getWANStatus` | `data.RemoteGateway` (`198.51.100.1`) | IP string | Unauth (Tier 1) |",
        "| **WAN IPv6 Address** | KPN Box 12 | `NMC:getWANStatus` | `data.IPv6Address` | IPv6 string | Unauth (Tier 1) |",
        "| **WAN IPv6 Delegated Prefix** | KPN Box 12 | `NMC:getWANStatus` | `data.IPv6DelegatedPrefix` (`2001:db8:1234::/48`) | Prefix string | Unauth (Tier 1) |",
        "| **System Uptime** | KPN Box 12 | `DeviceInfo:get` | `status.UpTime` (seconds) | `s` / `duration` | Auth (Tier 2) |",
        "| **Memory Free** | KPN Box 12 | `GET /ws/DeviceInfo` (`MemoryStatus`) | `MemoryStatus.Free` (`587592`) | `kB` / `data_size` | Auth (Tier 2) |",
        "| **Memory Usage %** | KPN Box 12 | `GET /ws/DeviceInfo` (`MemoryStatus`) | `(Total - Free - Buffered - Cached) / Total * 100` | `%` | Auth (Tier 2) |",
        "| **WAN RX / TX Bytes** | KPN Box 12 | `NeMo.Intf.ppp_vdata:getNetDevStats` | `status.RxBytes` / `status.TxBytes` | `B` (`total_increasing`) | Auth (Tier 2) |",
        "| **WAN RX / TX Throughput** | KPN Box 12 | Derived delta of `ppp_vdata:getNetDevStats` | `d(RxBytes)/dt`, `d(TxBytes)/dt` | `B/s` / `data_rate` | Auth (Tier 2) |",
        "| **LAN Port 1 (`ETH0` - GT-AX6000) RX/TX** | KPN Box 12 | `NeMo.Intf.ETH0:getNetDevStats` | `status.RxBytes` / `status.TxBytes` | `B` (`total_increasing`) | Auth (Tier 2) |",
        "| **LAN Port 2 (`ETH1` - SuperWifi) RX/TX** | KPN Box 12 | `NeMo.Intf.ETH1:getNetDevStats` | `status.RxBytes` / `status.TxBytes` | `B` (`total_increasing`) | Auth (Tier 2) |",
        "| **2.4 GHz Radio Channel & Bandwidth** | KPN Box 12 | `NeMo.Intf.lan:getMIBs` | `status.wlanradio.rad2g0.Channel` / `CurrentOperatingChannelBandwidth` | Channel | Auth (Tier 2) |",
        "| **5 GHz Radio Channel & Bandwidth** | KPN Box 12 | `NeMo.Intf.lan:getMIBs` | `status.wlanradio.rad5g0.Channel` / `CurrentOperatingChannelBandwidth` | Channel | Auth (Tier 2) |",
        "| **Active LAN/Wi-Fi Devices Count** | KPN Box 12 | `Devices:get` | Count where `Active == true and 'lan' in Tags` | `devices` | Auth (Tier 2) |",
        "| **VoIP Missed Calls** | KPN Box 12 | `VoiceService.VoiceApplication:getCallList` | Count where `callType == 'missed'` | `calls` | Auth (Tier 2) |",
        "| **Extender Uptime** | SuperWifi 1 | `SSW:execAPI` -> `DeviceInfo:get` | `status.UpTime` | `s` / `duration` | Auth (Tier 2) |",
        "",
        "### 3.2 Binary Sensors (`binary_sensor` platform)",
        "",
        "| Entity Name | Device | `sysbus` Service & Method | Condition for `ON` | Device Class | Auth Tier |",
        "| :--- | :--- | :--- | :--- | :--- | :--- |",
        "| **WAN Connectivity** | KPN Box 12 | `NMC:getWANStatus` | `data.ConnectionState == 'Connected' and data.LinkState == 'up'` | `connectivity` | Unauth (Tier 1) |",
        "| **Cloud USP / MQTT Agent** | KPN Box 12 | `GET /ws/NMC` | `MQTTUSPClientStatus == 'Connected'` | `connectivity` | Unauth (Tier 1) |",
        "| **SuperWifi Mesh Extender Online** | SuperWifi 1 | `NMC.Devices:getDevice` | `status.Active == true and status.SSW.State == 'Synced'` | `connectivity` | Unauth (Tier 1) |",
        "| **Main Wi-Fi Active** | KPN Box 12 | `NMC.Wifi:get` | `status.Status == true` | `connectivity` | Auth (Tier 2) |",
        "| **Guest Wi-Fi Active** | KPN Box 12 | `NMC.Guest:get` | `status.Status == 'Enabled'` | `connectivity` | Auth (Tier 2) |",
        "| **DMZ Enabled** | KPN Box 12 | `Firewall:getDMZ` | `status.webui_dmz.Enable == true` | `safety` | Auth (Tier 2) |",
        "| **UPnP-IGD Enabled** | KPN Box 12 | `UPnP-IGD:get` | `status.Enable == true` | `safety` | Auth (Tier 2) |",
        "| **WAN Ping Response** | KPN Box 12 | `Firewall:getRespondToPing` | `status.enable == true` | `connectivity` | Auth (Tier 2) |",
        "",
        "### 3.3 Switches, Selects & Buttons (`switch`, `select`, `button` platforms)",
        "",
        "| Entity Name | Platform | Read Service / Method | Write Service / Method & Payload |",
        "| :--- | :--- | :--- | :--- |",
        "| **Main Wi-Fi** | `switch` | `NMC.Wifi:get` (`Enable`) | `NMC.Wifi:set` (`{\"Enable\": true/false, \"TempEnable\": true/false}`) |",
        "| **Guest Wi-Fi** | `switch` | `NMC.Guest:get` (`Enable`) | `NMC.Guest:set` (`{\"Enable\": true/false}`) |",
        "| **UPnP-IGD** | `switch` | `UPnP-IGD:get` (`Enable`) | `UPnP-IGD:set` (`{\"Enable\": true/false}`) |",
        "| **WAN Respond to Ping** | `switch` | `Firewall:getRespondToPing` | `Firewall:setRespondToPing` (`{\"sourceInterface\": \"data\", \"service_enable\": true/false}`) |",
        "| **Status LEDs** | `switch` | `LEDs.LED.Root:get` | `LEDs.LED.Root:set` (`{\"Enable\": true/false}`) |",
        "| **Port Forwarding Rule (`<id>`)** | `switch` | `Firewall:getPortForwarding` | `Firewall:setPortForwarding` (`{\"id\": \"<id>\", \"enable\": true/false, ...}`) |",
        "| **Firewall Security Level** | `select` | `Firewall:getFirewallLevel` | `Firewall:setFirewallLevel` (`{\"level\": \"Low\" \\| \"Medium\" \\| \"High\" \\| \"Custom\"}`) |",
        "| **Reboot KPN Box 12** | `button` | - | `NMC:reboot` (`{}`) |",
        "| **Ring VoIP Handset** | `button` | - | `VoiceService.VoiceApplication:ring` (`{}`) |",
        "",
        "### 3.4 Device Tracker (`device_tracker` platform - Airbnb & Transit Subnet Monitoring)",
        "- Queries `Devices:get` (`parameters: {\"expression\": \"lan and physical\"}`) to track connected clients on the `192.168.2.0/24` subnet (including ground-floor Airbnb guest Wi-Fi clients and the SuperWifi extender), exposing `ip_address`, `mac_address`, `hostname`, `interface` (`ETH0..ETH3`, `vap2g0priv`, `vap5g0priv`), `rssi` (`SignalStrength`), and `rx_tx_rate` (`LastDataDownlinkRate` / `LastDataUplinkRate`).",
    ]
    (DOCS_DIR / "06-homeassistant-integration-blueprint.md").write_text("\n".join(lines) + "\n", encoding="utf-8")
    print("[+] Generated docs/06-homeassistant-integration-blueprint.md")


def main() -> None:
    DOCS_DIR.mkdir(parents=True, exist_ok=True)
    auth_mat = json.loads(
        (SCHEMAS_DIR / "unauthenticated-vs-authenticated-matrix.json").read_text(encoding="utf-8")
    )
    unauth_rpc = json.loads(
        (DUMPS_UNAUTH / "RPC_Read_Only_Calls_Unauthenticated.json").read_text(encoding="utf-8")
    )
    pcb = json.loads(
        (SCHEMAS_DIR / "sysbus-pcb-complete-schema.json").read_text(encoding="utf-8")
    )
    auth_rpc = json.loads(
        (DUMPS_AUTH / "RPC_Read_Only_Calls.json").read_text(encoding="utf-8")
    )
    nemo_dump = json.loads(
        (DUMPS_AUTH / "NeMo_Intf_MIBs_and_Stats.json").read_text(encoding="utf-8")
    )
    ext_dump = json.loads(
        (DUMPS_AUTH / "SuperWifi_Extender_SSW_execAPI.json").read_text(encoding="utf-8")
    )

    generate_02_unauthenticated(auth_mat, unauth_rpc)
    generate_03_authenticated_reference(pcb, auth_rpc)
    generate_04_data_structures(pcb, nemo_dump)
    generate_05_superwifi_proxy(ext_dump)
    generate_06_homeassistant_blueprint()


if __name__ == "__main__":
    main()
