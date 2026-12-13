# 01 - SoftAtHome `prplOS` / `sysbus` (`sah-ws-4`) API Architecture & Transport Protocol

**Target Device**: KPN Box 12 (`Sagemcom F5359s`, Hardware `1.0`)
**Active Firmware**: `V12.C.26.04.02` (Rescue: `V12.C.25.08.16`, Bootloader: `0.96.42-sec`)
**Software Stack**: SoftAtHome `prplOS` / `Lifebox` (`PCB` Process Communication Bus + `mod_sah_ws` HTTP/JSON-RPC gateway + `NeMo` Network Modularity daemon)

---

## 1. High-Level Architecture

The KPN Box 12 runs a Linux-based **SoftAtHome `prplOS`** firmware where every system subsystem (WAN, LAN, Wi-Fi, Firewall, DHCPv4/v6, DNS, VoIP, Mesh Steering, USB/Storage, User Management, LEDs) is an independent daemon connected to an internal inter-process bus called **PCB (`Process Communication Bus`, also exposed as `sysbus`)**.

An HTTP server module (`mod_sah_ws`) exposes this internal PCB data model over port `80` (`http://192.168.2.254` / `http://mijnmodem.kpn`) through two complementary interfaces at `/ws` (and `/sysbus`):

```mermaid
flowchart LR
    Client["API Client / Home Assistant"]
    subgraph KPN_Box_12["KPN Box 12 (Sagemcom F5359s - prplOS V12.C.26.04.02)"]
        HTTP["Embedded HTTP Server + mod_sah_ws<br/>(/ws and /sysbus)"]
        ACL["Session & ACL Engine<br/>(anonymous vs admin,httpd)"]
        PCB["PCB / sysbus Object Broker"]
        Daemons["56 Registered System Daemons<br/>(DeviceInfo, NMC, NeMo, Firewall, Devices, SSW, ...)"]
        SSWProxy["SSW MQTT Mesh Proxy<br/>(Devices.Device.&lt;MAC&gt;.SSW:execAPI)"]
    end
    Extender["KPN SuperWifi Extender<br/>(02:00:00:00:02:00)"]

    Client -- "1. POST /ws (JSON-RPC 1/2/3/4)<br/>Content-Type: application/x-sah-ws-4-call+json" --> HTTP
    Client -- "2. GET /ws/&lt;ObjectPath&gt;<br/>(Recursive PCB Schema & Value Introspection)" --> HTTP
    HTTP --> ACL --> PCB --> Daemons
    PCB --> SSWProxy -- "MQTT over LAN/Backhaul" --> Extender
```

---

## 2. HTTP Server & Transport Quirks

1. **HTTP `HEAD` Requests Return `404 Not Found`**:
   - Probing `http://192.168.2.254/` with `HEAD` (`curl -I`) returns `HTTP/1.1 404 Not Found`. Always use `GET` or `POST`.
2. **Endpoint URL Routing (`/ws` vs `/ws/<AnyPath>` vs `/sysbus/<AnyPath>`)**:
   - **For `POST` JSON-RPC calls**: Any path beginning with `/ws` (including `/ws`, `/ws/`, or `/ws/NeMo/Intf/lan:getMIBs` as used by the KPN WebUI) is routed to the JSON-RPC dispatcher, which ignores the URL path suffix and dispatches strictly based on the JSON body fields `{"service": "...", "method": "...", "parameters": {...}}`.
   - **For `GET` PCB Introspection calls**: The URL path after `/ws/` or `/sysbus/` (e.g. `GET /ws/DeviceInfo` or `GET /ws/NeMo/Intf/lan`) specifies the exact PCB object path (`DeviceInfo` or `NeMo.Intf.lan`) to introspect recursively.
3. **Supported `Content-Type` Headers on `POST /ws`**:
   - `mod_sah_ws` requires a SoftAtHome vendor MIME type on `POST /ws`. Standard `application/json` is **rejected** with `{"error": 196618, "description": "Object or parameter not found", "info": "ws"}`.
   - Supported `Content-Type` values:

| `Content-Type` Header | Envelope Format | Example Response (`Time:getTime`) |
| :--- | :--- | :--- |
| `application/x-sah-ws-1-call+json` | Wrapped in `{"result": ...}` | `{"result": {"status": true, "data": {"time": "..."}}}` |
| `application/x-sah-ws-2-call+json` | Direct object | `{"status": true, "data": {"time": "..."}}` |
| `application/x-sah-ws-3-call+json` | Direct object | `{"status": true, "data": {"time": "..."}}` |
| `application/x-sah-ws-4-call+json` | Direct object (**Standard**) | `{"status": true, "data": {"time": "..."}}` |
| `application/x-sah-ws-4-call+js` | Direct object (used by `createContext`) | `{"status": 0, "data": {"contextID": "...", "groups": "admin,httpd"}}` |

---

## 3. Authentication & Session Lifecycle (`sah.Device.Information`)

Session creation and destruction are handled by an internal `mod_sah_ws` filter pseudo-service named `sah.Device.Information`.

> [!IMPORTANT]
> `sah.Device.Information` is **only** intercepted by `mod_sah_ws` when the `Authorization` HTTP header is set to `X-Sah-Login` (for `createContext`) or `X-Sah-Logout <contextID>` (for `releaseContext`). If you send `Authorization: X-Sah <contextID>` with `"service": "sah.Device.Information"`, `mod_sah_ws` forwards the request to the PCB bus, which fails with `error 196618 ("Object or parameter not found: releaseContext")`.

### 3.1 Step 1: Login (`createContext`)
- **Request**:
  ```http
  POST /ws HTTP/1.1
  Host: 192.168.2.254
  Content-Type: application/x-sah-ws-4-call+js
  Authorization: X-Sah-Login

  {
    "service": "sah.Device.Information",
    "method": "createContext",
    "parameters": {
      "applicationName": "webui",
      "username": "admin",
      "password": "<ADMIN_PASSWORD>"
    }
  }
  ```
- **Response (`HTTP 200 OK`)**:
  - **Response Header**: `Set-Cookie: a2724d9c/sessid=<24_BYTE_BASE64_TOKEN>; path=/; HttpOnly; SameSite=Strict` (where `a2724d9c` is the firmware's `ETAG` prefix).
  - **Response Body**:
    ```json
    {
      "status": 0,
      "data": {
        "contextID": "TmZUj6wAa3...",
        "username": "admin",
        "groups": "admin,httpd"
      }
    }
    ```
- **Invalid Credentials Response (`HTTP 401 Unauthorized`)**:
  - When `password` is invalid, `createContext` returns `HTTP 401` with JSON body `{"status": 1, "data": {}}` and increments `UserManagement.LoginCounters.LoginFailureCounter`.
- **`aiohttp` Raw-IP Cookie Handling Caveat**:
  - Standard RFC 6265 / `aiohttp.CookieJar(unsafe=False)` **silently drops `Set-Cookie` headers from raw IP addresses** such as `http://192.168.2.254`. Furthermore, Home Assistant's shared `async_get_clientsession(hass)` should not mutate shared cookies. Therefore, client libraries must extract the `<etag>/sessid=<token>` pair directly from `response.headers["Set-Cookie"]` during `createContext` and pass `Cookie: <etag>/sessid=<token>` explicitly in per-request headers only on authenticated calls.

### 3.2 Step 2: Authenticated Requests (`POST /ws` and `GET /ws/<ObjectPath>`)
Every authenticated call must include three headers:
- `Authorization: X-Sah <contextID>`
- `X-Context: <contextID>`
- `Cookie: a2724d9c/sessid=<SESSION_COOKIE_VALUE>`

> [!IMPORTANT]
> **Expired or Invalidated Context Behavior**:
> When an authenticated `POST /ws` request is sent with an expired or logged-out `contextID`, `mod_sah_ws` does **not** return `HTTP 401`. Instead, it silently downgrades the caller's ACL group to the unauthenticated `default` role and returns `HTTP 200` with PCB error `13` (`{"status": null, "errors": [{"error": 13, "description": "Permission denied", "info": "<Service>"}]}`). On `GET /ws/<ObjectPath>`, an expired context either returns `{"errors": [{"error": 13, "description": "Permission denied", "info": ""}]}` (for fully restricted nodes like `DeviceInfo/MemoryStatus`) or silently strips restricted parameters/children (for partially public nodes like `DeviceInfo`).

### 3.3 Step 3: Logout (`releaseContext`)
- **Request**:
  ```http
  POST /ws HTTP/1.1
  Host: 192.168.2.254
  Content-Type: application/x-sah-ws-4-call+json
  Authorization: X-Sah-Logout <contextID>
  X-Context: <contextID>
  Cookie: a2724d9c/sessid=<SESSION_COOKIE_VALUE>

  {
    "service": "sah.Device.Information",
    "method": "releaseContext",
    "parameters": {
      "applicationName": "webui"
    }
  }
  ```
- **Response**:
  ```json
  {"status": 0}
  ```
- **Idle Session Timeout**: Controlled by `UserInterface.SessionTimeout` (default `600` seconds / 10 minutes) and `HTTPService.SessionTimeout`.

---

## 4. Two Complementary Query Modes

### Mode A: JSON-RPC Method Invocation (`POST /ws`)
Used to invoke PCB functions (`get`, `set`, `getMIBs`, `getWANStatus`, `getLeases`, `execAPI`, etc.):
```json
{
  "service": "NMC",
  "method": "getWANStatus",
  "parameters": {}
}
```
- **Parameter Value Read (`method: "get"`)**: Almost every PCB object supports `"method": "get", "parameters": {}`, returning a dictionary of all readable parameter names and their current values inside `{"status": { ... }}`. Child objects can also be queried directly via `POST /ws` (for example, `{"service": "DeviceInfo.MemoryStatus", "method": "get", "parameters": {}}` returns `{"status": {"Total": 1028856, "Free": 582392, "Buffered": 30348, "Cached": 102176}}` in 85 bytes without requiring a recursive `GET /ws/DeviceInfo` dump).
- **Parameter Value Write (`method: "set"`)**: Writable PCB objects support `"method": "set", "parameters": {"ParamName": "NewValue"}`.
- **Four `POST /ws` Response Envelope Shapes**:
  Across the 34 accessible root services, `mod_sah_ws` returns four distinct JSON envelope shapes that client libraries must normalize:
  1. **Direct value in `status`** (when `"data"` key is absent): `{"status": {...}}`, `{"status": [...]}`, `{"status": "Medium"}`, or `{"status": true}` (used by standard PCB `get`/`set`, `Devices:get`, `Firewall:get*`, `DHCPv4.Server.Pool.default:getLeases`, `VoiceService.VoiceApplication:list*`, etc.).
  2. **Boolean or integer `status` + `data` dict**: `{"status": true, "data": {...}}` or `{"status": 0, "data": {...}}` (used by `NMC:getWANStatus`, `Time:getTime`, `Time:getLocalTimeZoneName`, `Scheduler:getScheduleTypes`, `UserInterface:getLanguage`, and `sah.Device.Information:createContext`).
  3. **`status: null` + `data` dict**: `{"status": null, "data": {...}}` (used by methods with `out` arguments and `void` return type such as `Time:getUTCTime`, `Time:getStatus`, `Time:getNTPServers`, `NetMaster.LAN.default.Bridge.lan:getIPv4`, `ToD:listMST`, and `VPN:listServers`).
  4. **Error envelope**: `{"status": null, "errors": [{"error": <int>, "description": "<str>", "info": "<str>"}]}` (or top-level `{"error": 196618, "description": "...", "info": "ws"}` when `Content-Type` is invalid).

### Mode B: Recursive PCB Data-Model Introspection (`GET /ws/<ObjectPath>`)
Sending an HTTP `GET` request to `/ws/<ObjectPath>` (replacing dots `.` with slashes `/`, e.g., `GET /ws/DeviceInfo` or `GET /ws/Firewall` or `GET /ws/NeMo/Intf/lan`) returns the **entire recursive PCB schema and current values** of that object and all of its children and template instances:
```json
{
  "objectInfo": {
    "indexPath": "",
    "keyPath": "",
    "name": "DeviceInfo",
    "key": "DeviceInfo",
    "attributes": {"persistent": true},
    "state": "ready",
    "parameterCount": 30,
    "childCount": 4,
    "instanceCount": 0
  },
  "functions": [
    {
      "name": "export",
      "type": "bool",
      "attributes": {},
      "arguments": [
        {"name": "fileName", "type": "string", "attributes": {}}
      ]
    }
  ],
  "parameters": [
    {
      "name": "UpTime",
      "type": "uint32",
      "attributes": {"read_only": true, "volatile": true},
      "state": "ready",
      "value": 1349210
    }
  ],
  "children": [ ... ],
  "instances": [ ... ]
}
```
> [!TIP]
> `GET /ws/<ObjectPath>` exposes child objects and parameters that are **omitted** by `POST {"service": "<Object>", "method": "get"}` — for example, `DeviceInfo.MemoryStatus` (`Total`, `Free`, `Buffered`, `Cached` RAM in kB) is returned inside `children` of `GET /ws/DeviceInfo` (and via `POST {"service": "DeviceInfo.MemoryStatus", "method": "get"}`), even though `POST {"service": "DeviceInfo", "method": "get"}` only returns top-level `DeviceInfo` parameters!

---

## 5. Standard PCB / `sah-ws-4` Error Codes

| Error Code | Description | Meaning |
| :--- | :--- | :--- |
| `13` (`0x0000000D`) | `Permission denied` | The object or method exists in the PCB tree, but the current caller's ACL group (`anonymous` or `admin,httpd`) is not permitted to access it. |
| `196609` (`0x00030001`) | `Invalid parameter value` | A parameter or argument failed validator constraints (`min`, `max`, or enum list). |
| `196610` (`0x00030002`) | `Invalid parameter type` | Argument type mismatch. |
| `196618` (`0x0003000A`) | `Object or parameter not found` | The requested `service` object path or `method` name does not exist on the PCB bus. |
| `196630` (`0x00030016`) | `Function execution failed` | Internal daemon error during RPC execution. |
