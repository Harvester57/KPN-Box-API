# KPN Box Desktop

A standalone Windows app, written in Go with [Wails v2](https://wails.io), for the KPN Box 12 (`Sagemcom F5359s`) and its paired SuperWifi extenders. It talks directly to the box's `sysbus` JSON-RPC API (see `../docs/`), so the built-in WebUI is not needed.

## Status

Milestone 3 of the plan.

Without a login (Tier 1, polled every 10 s):

- WAN state, public IPv4, IPv6 address and delegated prefix, remote gateway, DNS servers
- Gateway identity, firmware, and front-panel LED states
- Paired SuperWifi extenders: sync state, uplink, IP, firmware

After signing in with the admin password (Tier 2):

- Live WAN throughput (every 5 s, 10-minute chart), gateway memory, uptime
- Devices: clients with medium, band, signal, link rate, IP and last seen; DHCP leases (home and guest) and reserved addresses (every 30 s)
- Wi-Fi & mesh (every 30 s while the page is open): main and guest networks per band, radios (channel, width, standard, load, interference), extra networks, and each SuperWifi's uptime, memory, light and radios
- Security (every 30 s while the page is open): firewall level, DMZ (shown, never changed), UPnP and the ports devices opened, ping from the internet, IPv4 port forwards with device names, IPv6 open ports

### Changes the app can make

Every change asks for confirmation, reads the box first, writes once (a write is never retried), then reads back until the box shows the new value. The payloads are the WebUI's own (`../schemas/webui-api-catalog.json`). "Verified live" below means a `cmd/kpntoggle` round trip whose read-back matched; the in-app path uses the same calls.

| Switch | Call | Verified live |
| :--- | :--- | :--- |
| Main Wi-Fi | `NMC.Wifi:set`, `NeMo.Intf.rad2g0/rad5g0:set {Enable}`; on: also `vap2g0priv/vap5g0priv:set {PersistentEnable}` | off in 6 s, back on in 32 s |
| Box light | `LEDs.LED.WifiGreen:set {Brightness}` | 25 and 255 read back; visible dimming not yet confirmed |
| SuperWifi light | execAPI `LEDs.LED.DimPin:set {Brightness}` | 25 and 255 read back; visible dimming not yet confirmed |
| Ping from internet | `Firewall:setRespondToPing {sourceInterface: data, service_enable}` (IPv4 and IPv6 together) | yes |
| UPnP | `Firewall:set {UpnpPortForwardingEnable}` | yes; turning it off deletes the ports devices opened, and they do not come back until the device asks again |
| Port forward on/off | `Firewall:enablePortForwarding {id, origin: webui, enable}` (answers `null`) | Traccar; other rules unchanged |
| Restart box | `NMC:reboot`, after typing REBOOT | no |

Guest Wi-Fi has no switch yet: its call (`NeMo.Intf.lan:setWLANConfig` penable) is implemented but not verified live.

### Sessions and credentials

- The password is kept in Go only. With "Remember on this PC" it is stored in Windows Credential Manager (service `KPNBoxDesktop`, account `admin@<box address>`).
- Each login raises `UserManagement.LoginCounters.LoginSuccessCounter` by one (measured live), so the app does not log in per poll. It keeps one context open while the window is visible and reuses it. It sends `X-Sah-Logout` after 45 s without polling, at once when the window is hidden or minimized, on sign-out and on quit. A logout counts as done only when the box answers without an error.
- It logs in with `applicationName` `KPNBoxDesktop` rather than the WebUI's `webui`, so the box does not count its logins in `AdminWebuiSuccessCounter`.
- A rejected password is never retried. If the saved one is rejected, `%APPDATA%\KPNBoxDesktop\state.json` records it, so the next start does not send it again either.
- Set `KPNBOX_LOG` to a file path to log session activity (logins, logouts, visibility, failures). The log never contains the password.

### Login-counter probe

`cmd/kpnprobe` opens two short sessions with the saved password and prints the box's login counters and uptime from each. Close the app first.

```powershell
go run ./cmd/kpnprobe
```

### Snapshot and toggle tools

- `cmd/kpnsnap` reads 24 Wi-Fi, mesh and firewall objects in one session and writes them to a file with every secret removed (it refuses any method not starting with `get`, and writes nothing if a removed value still appears elsewhere).
- `cmd/kpntoggle` runs one live round trip of a switch: read, write a test value, hold it, restore, and check the state matches what it read first. It saves the state before the change to `-snapshot` and never repeats a write. It changes the live box, so run it only on purpose.

```powershell
go run ./cmd/kpntoggle "-snapshot=before.json" led
```

## Layout

```text
main.go, app.go           Wails bootstrap, bound methods, sign-in, Tier 2 poll loop
app_pages.go              Wi-Fi and Security page batches
app_writes.go             the switches: read, write once, read back
view*.go                  UI view models
internal/sysbus/          mod_sah_ws transport: envelopes, PCB errors, kept-alive sessions with verified X-Sah-Logout
internal/kpnbox/          typed sysbus calls and models (testdata/ holds real envelopes from ../dumps, secrets stripped)
internal/poller/          periodic fetch loop, throughput rate tracker
internal/secrets/         Windows Credential Manager wrapper
internal/settings/        small state file in %APPDATA%\KPNBoxDesktop
cmd/kpnprobe/             login-counter probe
cmd/kpnsnap/              read-only, redacted snapshot
cmd/kpntoggle/            live round trip of one switch
frontend/                 Svelte 5 + TypeScript + Vite UI
```

## Develop

```powershell
wails dev
```

This opens the app window with hot reload. The same UI, with working Go bindings, is served at http://localhost:34115.

Set `KPNBOX_HOST` to point at another address (default `http://192.168.2.254`).

## Test

`go:embed` needs `frontend/dist`, so build the frontend once on a fresh clone:

```powershell
cd frontend; npm install; npm run build; cd ..
go test ./...
cd frontend; npm run check
```

## Build

```powershell
wails build -trimpath
```

This produces a single `build/bin/KPNBoxDesktop.exe` and needs no CGo or gcc on Windows. It requires the WebView2 runtime, which current Windows 10 and 11 installs already include.
