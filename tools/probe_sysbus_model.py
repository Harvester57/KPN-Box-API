#!/usr/bin/env python3
"""
Programmatically extract the complete SoftAtHome prplOS / sysbus (sah-ws-4)
data model, PCB introspection schemas, NeMo MIBs, JSON-RPC method responses,
SuperWifi (SSW) extender proxy responses, and Unauthenticated vs Authenticated
access control matrices from the KPN Box 12 (192.168.2.254).
"""

import json
import os
import sys
from pathlib import Path
from typing import Any

sys.path.insert(0, str(Path(__file__).resolve().parent))
from kpn_client import KPNBoxClient

REPO_ROOT = Path(__file__).resolve().parent.parent
DUMPS_UNAUTH = REPO_ROOT / "dumps" / "unauthenticated"
DUMPS_AUTH = REPO_ROOT / "dumps" / "authenticated"
SCHEMAS_DIR = REPO_ROOT / "schemas"

HOST = os.environ.get("KPN_HOST", "http://192.168.2.254")
USER = os.environ.get("KPN_USER", "admin")
PASS = os.environ.get("KPN_PASSWORD", "")

ACCESSIBLE_ROOTS = [
    "DHCPv4",
    "DHCPv6",
    "DNS",
    "DeviceInfo",
    "Devices",
    "DynDNS",
    "Firewall",
    "HTTPService",
    "IPPingDiagnostics",
    "MSS",
    "NMC",
    "NeMo",
    "NetMaster",
    "PasswordRecovery",
    "Phonebook",
    "Probe",
    "SAHPairing",
    "SSW",
    "Scheduler",
    "StorageService",
    "Syslog",
    "Tessares",
    "Time",
    "ToD",
    "Traceroute",
    "UPnP-IGD",
    "USBHosts",
    "UserInterface",
    "UserManagement",
    "VPN",
    "WLanManager",
    "WebuiupgradeService",
    "eventmanager",
]

PARTIAL_OR_ACL_ROOTS = [
    "BulkData",
    "CaptivePortal",
    "Conntrack",
    "DHCPv6Client",
    "DNSSD",
    "Debug",
    "Device",
    "Ethernet",
    "FaultMonitor",
    "IPsec",
    "LEDs",
    "LocalAgent",
    "MQTT",
    "ManagementServer",
    "NetDev",
    "PPP",
    "Process",
    "ProcessMonitor",
    "RouterAdvertisement",
    "UPnP",
    "Upgrade",
    "VoiceService",
    "WWAN",
]

SUBPATH_OVERRIDES = [
    "LEDs/LED",
    "VoiceService/VoiceApplication",
    "VoiceService/VoiceApplication/VoiceProfile",
    "VoiceService/VoiceApplication/VoiceProfile/SIP-Trunk1",
    "VoiceService/VoiceApplication/VoiceProfile/ATA",
    "VoiceService/VoiceApplication/VoiceProfile/SIP-Extensions",
]

NEMO_KEY_INTFS = [
    "lan",
    "data",
    "primdata",
    "brguest",
    "bridge",
    "ETH0",
    "ETH1",
    "ETH2",
    "ETH3",
    "eth0",
    "eth1",
    "eth2",
    "eth3",
    "eth4",
    "rad2g0",
    "rad5g0",
    "vap2g0priv",
    "vap5g0priv",
    "vap2g0guest",
    "vap5g0guest",
    "vap2g0ext",
    "vap5g0ext",
    "vap2g0backhaul",
    "vap5g0backhaul",
    "dhcpv6_pdata",
    "ppp_vdata",
    "vlan_data",
    "iptv",
    "voip",
    "wwan",
]

READ_ONLY_RPC_CALLS = [
    ("DeviceInfo", "get", {}),
    ("DeviceInfo", "getPairingInfo", {}),
    ("NMC", "get", {}),
    ("NMC", "getWANStatus", {}),
    ("NMC", "getWanModeList", {}),
    ("NMC.Wifi", "get", {}),
    ("NMC.Guest", "get", {}),
    ("NMC.Role", "get", {}),
    ("NMC.WlanTimer", "getActivationTimer", {"InterfaceName": "Wifi"}),
    ("MSS", "get", {}),
    ("MSS.Config", "get", {}),
    ("HTTPService", "get", {}),
    ("HTTPService", "getCurrentUser", {}),
    ("HTTPService", "getAuthenticationModes", {}),
    ("UserInterface", "getLanguage", {}),
    ("UserInterface", "getState", {}),
    ("UserInterface", "getDebugInformation", {}),
    ("UserManagement", "getUsers", {}),
    ("UserManagement.User.admin", "get", {}),
    ("PasswordRecovery", "getStatus", {}),
    ("Time", "get", {}),
    ("Time", "getTime", {}),
    ("Time", "getUTCTime", {}),
    ("Time", "getStatus", {}),
    ("Time", "getNTPServers", {}),
    ("Time", "getLocalTimeZoneName", {}),
    ("DNS", "get", {}),
    ("DNS.Server", "getServers", {}),
    ("DNS.Server.Route", "get", {}),
    ("DHCPv4.Server", "getDHCPServerPool", {"id": "default"}),
    ("DHCPv4.Server", "getDHCPServerPool", {"id": "guest"}),
    ("DHCPv4.Server.Pool.default", "getStaticLeases", {}),
    ("DHCPv4.Server.Pool.default", "getLeases", {}),
    ("DHCPv4.Server.Pool.guest", "getLeases", {}),
    ("DHCPv6.Server", "getDHCPv6ServerPool", {}),
    ("NetMaster", "get", {}),
    ("NetMaster", "getWANMode", {}),
    ("NetMaster", "getWANModeList", {}),
    ("NetMaster.LAN.default.Bridge.lan", "getIPv4", {}),
    ("NetMaster.LAN.default.Bridge.lan", "getIPv6Configuration", {}),
    ("NetMaster.LAN.default.Bridge.lan.DHCPv4", "get", {}),
    ("NetMaster.LAN.default.Bridge.lan.HostName", "get", {}),
    ("Firewall", "get", {}),
    ("Firewall", "getFirewallLevel", {}),
    ("Firewall", "getDMZ", {}),
    ("Firewall", "getPortForwarding", {}),
    ("Firewall", "getPinhole", {}),
    ("Firewall", "getCustomRule", {}),
    ("Firewall", "getRedirect", {}),
    ("Firewall", "getProtocolForwarding", {}),
    ("Firewall", "getRespondToPing", {"sourceInterface": "data"}),
    ("Firewall.ConnectionTracking.SIP", "get", {}),
    ("UPnP-IGD", "get", {}),
    ("DynDNS", "getServices", {}),
    ("DynDNS", "getHosts", {}),
    ("DynDNS", "getGlobalEnable", {}),
    ("DynDNS", "getEnableOnCgnat", {}),
    ("Devices", "get", {}),
    ("Devices.Device.HGW", "get", {}),
    ("Devices.Device.HGW", "topology", {}),
    ("Devices.Device.lan", "topology", {}),
    ("Devices.Device.guest", "topology", {}),
    ("SSW.Steering.MasterConfig", "get", {}),
    ("SAHPairing", "get", {}),
    ("WLanManager.AccessPoint", "get", {}),
    ("WLanManager.Repeater", "get", {}),
    ("Scheduler", "getCompleteSchedules", {}),
    ("Scheduler", "getScheduleTypes", {}),
    ("ToD", "listMST", {}),
    ("VoiceService.VoiceApplication", "get", {}),
    ("VoiceService.VoiceApplication", "listTrunks", {}),
    ("VoiceService.VoiceApplication", "listHandsets", {}),
    ("VoiceService.VoiceApplication", "listGroups", {}),
    ("VoiceService.VoiceApplication", "getCallList", {}),
    ("VoiceService.VoiceApplication.VoiceProfile", "get", {}),
    ("LEDs", "getRootLEDs", {}),
    ("LEDs.LED", "get", {}),
    ("LEDs.LED.Root", "get", {}),
    ("USBHosts", "getDevices", {}),
    ("USBHosts", "getTopology", {}),
    ("StorageService", "getPhysicalMediums", {}),
    ("StorageService", "getLogicalVolumes", {}),
    ("VPN", "listServers", {}),
    ("VPN", "listServerClients", {}),
    ("WebuiupgradeService", "get", {}),
    ("Syslog", "get", {}),
    ("Probe", "get", {}),
    ("Tessares", "get", {}),
    ("eventmanager", "get", {}),
]


def walk_pcb_node(node: dict[str, Any], flat_objects: dict[str, Any]) -> None:
    """Recursively flatten a PCB introspection node into flat_objects keyed by keyPath.key."""
    if not isinstance(node, dict) or "objectInfo" not in node:
        return
    oi = node["objectInfo"]
    key_path = oi.get("keyPath", "")
    key = oi.get("key", oi.get("name", ""))
    full_key = f"{key_path}.{key}".strip(".") if key_path else key

    index_path = oi.get("indexPath", "")
    name = oi.get("name", "")
    full_index = f"{index_path}.{name}".strip(".") if index_path else name

    params = []
    for p in node.get("parameters", []):
        params.append(
            {
                "name": p.get("name"),
                "type": p.get("type"),
                "attributes": p.get("attributes", {}),
                "state": p.get("state"),
                "value": p.get("value"),
                "validator": p.get("validator"),
            }
        )

    funcs = []
    for f in node.get("functions", []):
        funcs.append(
            {
                "name": f.get("name"),
                "return_type": f.get("type"),
                "attributes": f.get("attributes", {}),
                "arguments": f.get("arguments", []),
            }
        )

    children_keys = [
        c.get("objectInfo", {}).get("key")
        for c in node.get("children", [])
        if isinstance(c, dict) and "objectInfo" in c
    ]
    instance_keys = [
        i.get("objectInfo", {}).get("key")
        for i in node.get("instances", [])
        if isinstance(i, dict) and "objectInfo" in i
    ]

    flat_objects[full_key] = {
        "key_path": full_key,
        "index_path": full_index,
        "name": name,
        "key": key,
        "attributes": oi.get("attributes", {}),
        "state": oi.get("state"),
        "template_info": node.get("templateInfo"),
        "parameter_count": len(params),
        "function_count": len(funcs),
        "child_keys": children_keys,
        "instance_keys": instance_keys,
        "parameters": params,
        "functions": funcs,
    }

    for child in node.get("children", []):
        walk_pcb_node(child, flat_objects)
    for inst in node.get("instances", []):
        walk_pcb_node(inst, flat_objects)


def main() -> None:
    DUMPS_UNAUTH.mkdir(parents=True, exist_ok=True)
    DUMPS_AUTH.mkdir(parents=True, exist_ok=True)
    SCHEMAS_DIR.mkdir(parents=True, exist_ok=True)

    flat_auth_objects: dict[str, Any] = {}
    flat_unauth_objects: dict[str, Any] = {}
    rpc_comparison: list[dict[str, Any]] = []

    print("=== PHASE 1: AUTHENTICATED PCB INTROSPECTION & JSON-RPC EXTRACTION ===")
    with KPNBoxClient(host=HOST, username=USER, password=PASS, timeout=15.0) as client:
        print(f"[+] Logged in as {USER} (groups={client.groups}, etag={client.etag})")

        # 1. Introspect all 33 accessible root objects + subpath overrides
        auth_trees = {}
        for root in ACCESSIBLE_ROOTS + SUBPATH_OVERRIDES:
            res = client.introspect(root, authenticated=True)
            resp = res["response"]
            safe_fname = root.replace("/", "__") + ".json"
            (DUMPS_AUTH / safe_fname).write_text(
                json.dumps(resp, indent=2), encoding="utf-8"
            )
            if isinstance(resp, dict) and "objectInfo" in resp:
                auth_trees[root] = resp
                walk_pcb_node(resp, flat_auth_objects)
                print(
                    f"  [Auth GET /ws/{root}] OK -> total flat objects so far: {len(flat_auth_objects)}"
                )
            else:
                print(f"  [Auth GET /ws/{root}] Partial/ACL: {str(resp)[:120]}")

        # 2. Query NeMo.Intf.<intf>:getMIBs and getNetDevStats on key interfaces
        nemo_mibs_dump = {}
        for intf in NEMO_KEY_INTFS:
            mib_res = client.call(f"NeMo.Intf.{intf}", "getMIBs", {}, authenticated=True)
            stats_res = client.call(
                f"NeMo.Intf.{intf}", "getNetDevStats", {}, authenticated=True
            )
            nemo_mibs_dump[intf] = {
                "getMIBs": mib_res["response"],
                "getNetDevStats": stats_res["response"],
            }
        (DUMPS_AUTH / "NeMo_Intf_MIBs_and_Stats.json").write_text(
            json.dumps(nemo_mibs_dump, indent=2), encoding="utf-8"
        )
        print(f"[+] Saved NeMo.Intf getMIBs & getNetDevStats for {len(NEMO_KEY_INTFS)} interfaces")

        # 3. Query SuperWifi Extender (02:00:00:00:02:00) via SSW:execAPI
        extender_mac = "02:00:00:00:02:00"
        extender_calls = [
            ("DeviceInfo", "get", {}),
            ("NMC.Wifi", "get", {}),
            ("NMC.Guest", "get", {}),
            ("NeMo.Intf.lan", "getMIBs", {}),
            ("NeMo.Intf.brguest", "getMIBs", {}),
            ("Time", "getTime", {}),
            ("Devices", "get", {}),
        ]
        extender_dump = {}
        for srv, mth, prm in extender_calls:
            r = client.call_extender(extender_mac, srv, mth, prm)
            extender_dump[f"{srv}.{mth}"] = r["response"]
        (DUMPS_AUTH / "SuperWifi_Extender_SSW_execAPI.json").write_text(
            json.dumps(extender_dump, indent=2), encoding="utf-8"
        )
        print(f"[+] Saved SuperWifi Extender ({extender_mac}) SSW.execAPI responses")

        # 4. Run all read-only RPC calls (Authenticated)
        auth_rpc_results = {}
        for srv, mth, prm in READ_ONLY_RPC_CALLS:
            key = f"{srv}:{mth}({json.dumps(prm, sort_keys=True)})"
            r = client.call(srv, mth, prm, authenticated=True)
            auth_rpc_results[key] = {
                "service": srv,
                "method": mth,
                "parameters": prm,
                "http_status": r["http_status"],
                "response": r["response"],
            }
        (DUMPS_AUTH / "RPC_Read_Only_Calls.json").write_text(
            json.dumps(auth_rpc_results, indent=2), encoding="utf-8"
        )
        print(f"[+] Executed {len(auth_rpc_results)} authenticated JSON-RPC calls")

    print("\n=== PHASE 2: UNAUTHENTICATED (ANONYMOUS) INTROSPECTION & JSON-RPC PROBING ===")
    unauth_client = KPNBoxClient(host=HOST, password=None, timeout=10.0)

    unauth_roots_summary = {}
    for root in ACCESSIBLE_ROOTS + PARTIAL_OR_ACL_ROOTS + SUBPATH_OVERRIDES:
        res_get = unauth_client.introspect(root, authenticated=False)
        resp_get = res_get["response"]
        srv_name = root.replace("/", ".")
        res_post = unauth_client.call(srv_name, "get", {}, authenticated=False)
        resp_post = res_post["response"]

        get_ok = isinstance(resp_get, dict) and "objectInfo" in resp_get
        if get_ok:
            walk_pcb_node(resp_get, flat_unauth_objects)
            safe_fname = root.replace("/", "__") + ".json"
            (DUMPS_UNAUTH / safe_fname).write_text(
                json.dumps(resp_get, indent=2), encoding="utf-8"
            )

        unauth_roots_summary[root] = {
            "introspect_get_accessible": get_ok,
            "introspect_parameter_count": len(resp_get.get("parameters", [])) if get_ok else 0,
            "introspect_function_count": len(resp_get.get("functions", [])) if get_ok else 0,
            "introspect_child_count": len(resp_get.get("children", [])) if get_ok else 0,
            "rpc_get_response": resp_post,
        }

    # Also test all READ_ONLY_RPC_CALLS unauthenticated and compare with authenticated
    unauth_rpc_results = {}
    for srv, mth, prm in READ_ONLY_RPC_CALLS:
        key = f"{srv}:{mth}({json.dumps(prm, sort_keys=True)})"
        r = unauth_client.call(srv, mth, prm, authenticated=False)
        resp = r["response"]
        unauth_rpc_results[key] = {
            "service": srv,
            "method": mth,
            "parameters": prm,
            "http_status": r["http_status"],
            "response": resp,
        }
        # Determine if unauthenticated call succeeded
        has_error = False
        if isinstance(resp, dict):
            if "error" in resp or "errors" in resp:
                has_error = True
            elif resp.get("status") is None and "data" not in resp:
                has_error = True
        else:
            has_error = True

        rpc_comparison.append(
            {
                "service": srv,
                "method": mth,
                "parameters": prm,
                "unauthenticated_allowed": not has_error,
                "unauthenticated_response_preview": str(resp)[:300],
                "authenticated_response_preview": str(
                    auth_rpc_results[key]["response"]
                )[:300],
            }
        )

    (DUMPS_UNAUTH / "RPC_Read_Only_Calls_Unauthenticated.json").write_text(
        json.dumps(unauth_rpc_results, indent=2), encoding="utf-8"
    )
    (DUMPS_UNAUTH / "Unauthenticated_Root_Probes.json").write_text(
        json.dumps(unauth_roots_summary, indent=2), encoding="utf-8"
    )

    # Save master schema files
    total_params = sum(o["parameter_count"] for o in flat_auth_objects.values())
    total_funcs = sum(o["function_count"] for o in flat_auth_objects.values())

    master_schema = {
        "device": {
            "model": "Sagemcom F5359s (KPN Box 12)",
            "firmware": "V12.C.26.04.02",
            "rescue_firmware": "V12.C.25.08.16",
            "bootloader": "0.96.42-sec",
        },
        "statistics": {
            "accessible_root_objects": len(ACCESSIBLE_ROOTS),
            "acl_restricted_root_objects": len(PARTIAL_OR_ACL_ROOTS),
            "total_authenticated_pcb_objects": len(flat_auth_objects),
            "total_authenticated_parameters": total_params,
            "total_authenticated_functions": total_funcs,
            "total_unauthenticated_pcb_objects": len(flat_unauth_objects),
        },
        "accessible_roots": ACCESSIBLE_ROOTS,
        "acl_restricted_roots": PARTIAL_OR_ACL_ROOTS,
        "objects": flat_auth_objects,
    }
    (SCHEMAS_DIR / "sysbus-pcb-complete-schema.json").write_text(
        json.dumps(master_schema, indent=2), encoding="utf-8"
    )

    auth_matrix = {
        "unauthenticated_objects": flat_unauth_objects,
        "root_probe_summary": unauth_roots_summary,
        "rpc_method_comparison": rpc_comparison,
    }
    (SCHEMAS_DIR / "unauthenticated-vs-authenticated-matrix.json").write_text(
        json.dumps(auth_matrix, indent=2), encoding="utf-8"
    )

    print(
        f"[+] Complete! Extracted {len(flat_auth_objects)} authenticated PCB objects "
        f"({total_params} parameters, {total_funcs} RPC functions) and "
        f"{len(flat_unauth_objects)} unauthenticated PCB objects."
    )


if __name__ == "__main__":
    main()
