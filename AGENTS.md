# AGENTS.md - Operational Guide for AI Agents Working on `KPN-API`

**Workspace**: `.`
**Target Hardware**: KPN Box 12 (`Sagemcom F5359s`, `http://192.168.2.254`, Firmware `V12.C.26.04.02`) + Paired KPN SuperWifi 1 (`Arcadyan WE410443B-99s`, `02:00:00:00:02:00`, `192.168.2.23`, Firmware `SW1.C.24.05.03`)

---

## 1. Mandatory Rules

1. **Zero Emojis**: Never use emojis anywhere in responses, documentation, code, or commit messages.
2. **PowerShell Quoting**: Always double-quote CLI flags that contain `=` or `.` (for example, `python tools/kpn_cli.py "--password=..."`) and set `$env:PYTHONIOENCODING = "utf-8"`.
3. **Session Safety (`X-Sah-Logout` Required)**:
   - Whenever opening an authenticated session via `sah.Device.Information:createContext`, **always** use `with KPNBoxClient(...) as client:` from [`tools/kpn_client.py`](./tools/kpn_client.py) or explicitly send `releaseContext` with header `Authorization: X-Sah-Logout <contextID>`.
   - Note that sending `Authorization: X-Sah <contextID>` on `releaseContext` does **not** release the session (it falls through to the PCB bus and returns `error 196618`); the header **must** be `Authorization: X-Sah-Logout <contextID>`.

---

## 2. Key Technical Insights for Home Assistant Plugin Development

1. **Two-Tier Hybrid Polling Pattern**:
   - **Tier 1 (Unauthenticated - Every 10-15s)**:
     - `NMC:getWANStatus` (WAN link state, IPv4 `203.0.113.250`, IPv6 `2001:db8:1234::/48`, DNS servers, gateway)
     - `DeviceInfo:get` & `DeviceInfo:getPairingInfo` (serial, firmware, MAC)
     - `NMC.Devices:findSSW` & `NMC.Devices:getDevice({"macaddress": "<SSW_MAC>"})` (SuperWifi mesh extender online state, IP, firmware, signal telemetry)
     - `LEDs.LED:get` (chassis LED states)
   - **Tier 2 (Short-Lived Authenticated Batch - Every 60s)**:
     - Open context -> query `DeviceInfo.MemoryStatus:get` (for `MemoryStatus`), `NeMo.Intf.ppp_vdata:getNetDevStats`, `NeMo.Intf.ETH0..3:getNetDevStats`, `Devices:get`, `NMC.Wifi:get`, `NMC.Guest:get`, `Firewall:getDMZ`, `UPnP-IGD:get`, and `Devices.Device.<SSW_MAC>.SSW:execAPI` -> immediately close context (`X-Sah-Logout`).
2. **Schema & Dump Lookup Before Network Probing**:
   - Before making exploratory calls to `192.168.2.254`, check [`schemas/sysbus-pcb-complete-schema.json`](./schemas/sysbus-pcb-complete-schema.json) (`4,973` objects, `31,362` parameters, `8,238` functions) and [`docs/04-data-structures-and-field-dictionary.md`](./docs/04-data-structures-and-field-dictionary.md).
