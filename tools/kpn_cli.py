#!/usr/bin/env python3
"""
Interactive & scriptable CLI for the KPN Box 12 SoftAtHome prplOS / sysbus API.

Examples:
  # Unauthenticated WAN status query:
  python tools/kpn_cli.py --unauth --service NMC --method getWANStatus

  # Authenticated PCB introspection:
  python tools/kpn_cli.py --password "<ADMIN_PASSWORD>" --introspect DeviceInfo.MemoryStatus

  # Authenticated JSON-RPC call:
  python tools/kpn_cli.py --password "<ADMIN_PASSWORD>" --service Firewall --method getPortForwarding

  # Proxy JSON-RPC call to SuperWifi extender:
  python tools/kpn_cli.py --password "<ADMIN_PASSWORD>" --extender 02:00:00:00:02:00 --service DeviceInfo --method get
"""

import argparse
import json
import os
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from kpn_client import KPNBoxClient


def main() -> None:
    parser = argparse.ArgumentParser(description="KPN Box 12 prplOS sysbus CLI")
    parser.add_argument("--host", default=os.environ.get("KPN_HOST", "http://192.168.2.254"))
    parser.add_argument("--user", default=os.environ.get("KPN_USER", "admin"))
    parser.add_argument("--password", default=os.environ.get("KPN_PASSWORD", ""))
    parser.add_argument("--unauth", action="store_true", help="Execute without authentication")
    parser.add_argument("--introspect", metavar="OBJECT_PATH", help="Run GET /ws/<OBJECT_PATH> PCB introspection")
    parser.add_argument("--extender", metavar="MAC", help="Proxy call via Devices.Device.<MAC>.SSW:execAPI")
    parser.add_argument("--service", default="DeviceInfo", help="sysbus service name")
    parser.add_argument("--method", default="get", help="sysbus method name")
    parser.add_argument("--params", default="{}", help="JSON object of method parameters")
    args = parser.parse_args()

    params = json.loads(args.params)
    pwd = None if args.unauth else args.password

    with KPNBoxClient(host=args.host, username=args.user, password=pwd) as client:
        if args.introspect:
            res = client.introspect(args.introspect, authenticated=not args.unauth)
        elif args.extender:
            res = client.call_extender(args.extender, args.service, args.method, params)
        else:
            res = client.call(args.service, args.method, params, authenticated=not args.unauth)

    print(json.dumps(res, indent=2, ensure_ascii=False))


if __name__ == "__main__":
    main()
