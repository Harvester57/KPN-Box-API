# 07 - Home Assistant Standalone Python API Library Plan (`aiokpnbox`)

**Target Hardware**:
- **Primary Gateway**: KPN Box 12 (`Sagemcom F5359s`, Firmware `V12.C.26.04.02`, SoftAtHome `prplOS` / `sah-ws-4`)
- **Paired Mesh Extender(s)**: KPN SuperWifi 1 / 2 (`Arcadyan WE410443B-99s`, Firmware `SW1.C.24.05.03` / `SW1.C.25.14.02`, proxied via `Devices.Device.<MAC>.SSW:execAPI`)

**Primary Reference Documentation**:
- [Building a Python library for an API (`contributors.home-assistant.io`)](https://contributors.home-assistant.io/core/integrations/api-library/)
- [Home Assistant Integration Quality Scale Rules (Bronze, Silver, Gold, Platinum)](https://contributors.home-assistant.io/core/quality-scale/)
- Workspace Skills: [`python-patterns`](../.agents/skills/python-patterns/SKILL.md), [`python-testing`](../.agents/skills/python-testing/SKILL.md), [`error-handling`](../.agents/skills/error-handling/SKILL.md)
- Protocol & Schema Docs: [`01-architecture-and-transport.md`](../docs/01-architecture-and-transport.md), [`02-unauthenticated-capabilities.md`](../docs/02-unauthenticated-capabilities.md), [`03-authenticated-api-reference.md`](../docs/03-authenticated-api-reference.md), [`04-data-structures-and-field-dictionary.md`](../docs/04-data-structures-and-field-dictionary.md), [`05-superwifi-extender-proxy-api.md`](../docs/05-superwifi-extender-proxy-api.md), [`06-homeassistant-integration-blueprint.md`](../docs/06-homeassistant-integration-blueprint.md)

---

## 1. Synthesis of Home Assistant API Library Requirements

A thorough review of [Building a Python library for an API](https://contributors.home-assistant.io/core/integrations/api-library/) and its 48 linked pages across `contributors.home-assistant.io` establishes the following non-negotiable architectural requirements for `aiokpnbox`:

### 1.1 Core Separation of Concerns
1. **Zero Protocol Logic in Home Assistant Core**:
   - *"All integrations that communicate with devices and/or services via the network must use a third-party library, packaged on PyPI. Your integration will interact with the objects in the library, never directly via network requests or parsing data from packets."*
2. **Two-Part Library Design (`api-library`)**:
   - **Part 1 - Authentication & Transport (`KPNBoxAuth` / `AbstractKPNBoxAuth`)**:
     - Handles `POST /ws` (`Content-Type: application/x-sah-ws-4-call+json`), `sah.Device.Information:createContext` (`Authorization: X-Sah-Login`), `sah.Device.Information:releaseContext` (`Authorization: X-Sah-Logout <contextID>`), and `GET /ws/<ObjectPath>`.
     - Accepts an externally managed `aiohttp.ClientSession` (`inject-websession` Platinum rule) as well as a `host` parameter.
   - **Part 2 - Data Models & Domain Client (`KPNBoxClient` + `models/`)**:
     - *"Represent the data the way the API does. Keep the names and the structure, even when the API design is odd or has a typo in it. Someone who reads the API documentation should find their way in your library without a translation table."*
     - *"And do as little as possible. A library represents data, it does not interpret it."*
     - Concretely:
       - If `DeviceInfo:get` reports `UpTime` as `int` seconds (`1349573`), the library model exposes `up_time: int` (and raw dict access `raw["UpTime"]`), **not** a converted `datetime` object (the Home Assistant `sensor` entity converts `up_time` to a timezone-aware boot `datetime` for `SensorDeviceClass.UPTIME`).
       - If `NMC.Led:get` has a firmware typo `Toggel: bool`, the library model preserves `toggel: bool` alongside `led_off: bool` and documents the upstream firmware spelling in its docstring.
       - If `DeviceInfo.MemoryStatus:get` reports `Total`, `Free`, `Buffered`, `Cached` in integer kilobytes (`uint32`), the library exposes those exact integer fields without opinionated float percentage rounding.

### 1.2 Home Assistant Integration Quality Scale Matrix

Designing `aiokpnbox` to satisfy every tier of the Home Assistant Integration Quality Scale from day one ensures the companion integration (`kpn_box`) can progress directly from Bronze to Platinum:

| Quality Scale Tier | Rule ID | Library Requirement & How `aiokpnbox` Satisfies It |
| :--- | :--- | :--- |
| **Bronze** | `dependency-transparency` | Published on PyPI (`sdist` + `wheel`) with OSI-approved `MIT` license in `pyproject.toml`, public GitHub repository with issue tracker enabled, automated GitHub Actions release pipeline (`pypa/gh-action-pypi-publish` Trusted Publishing), and git tags matching every PyPI version. |
| **Bronze** | `test-before-configure` | Provides `await client.async_get_device_info()` (unauthenticated) and `await client.async_verify_credentials()` (ephemeral login + immediate `X-Sah-Logout`) raising distinct `KPNBoxConnectionError` (`cannot_connect`) vs `KPNBoxAuthenticationError` (`invalid_auth`) in `config_flow.py`. |
| **Bronze** | `unique-config-entry` | Exposes `DeviceInfo.serial_number` (`"SN0000000000001"`) and `DeviceInfo.base_mac` (`"02:00:00:00:01:00"`) even without authentication so `async_set_unique_id(info.serial_number)` works in `user`, `ssdp`, `dhcp`, `reauth`, and `reconfigure` flows. |
| **Bronze** | `test-before-setup` | `await client.async_verify_credentials()` or initial coordinator refresh raises `KPNBoxConnectionError` / `KPNBoxTimeoutError` (mapped to `ConfigEntryNotReady`) or `KPNBoxAuthenticationError` (mapped to `ConfigEntryAuthFailed`). |
| **Bronze** | `appropriate-polling` | Supports the **Two-Tier Hybrid Polling Pattern**: Tier 1 unauthenticated polling every `10-15s` (zero session lock) and Tier 2 ephemeral authenticated batch polling every `60s` (`< 250ms` session duration, immediate `X-Sah-Logout`). |
| **Silver** | `action-exceptions` | Raises `KPNBoxValidationError` on PCB errors `196609` (`Invalid parameter value`), `196610` (`Invalid parameter type`), `196640` (`Missing mandatory argument`), and `1245185` (`Interface name is not a valid name`) -> mapped to `ServiceValidationError`; raises `KPNBoxConnectionError` / `KPNBoxRPCError` -> mapped to `HomeAssistantError`. |
| **Silver** | `config-entry-unloading` | Ephemeral context-managed sessions (`async with client.authenticated_session():`) leave no lingering sessions, plus `await client.async_logout()` is safe and idempotent during `async_unload_entry`. |
| **Silver** | `reauthentication-flow` | Distinguishes invalid credentials (`HTTP 401` `{"status": 1}`) and expired/revoked sessions (PCB error `13` `Permission denied` when authenticated) via `KPNBoxAuthenticationError` / `KPNBoxSessionExpiredError` so the coordinator raises `ConfigEntryAuthFailed` and triggers `async_step_reauth`. |
| **Gold** | `devices` & `stale-devices` | Exposes both the primary gateway (`DeviceInfo`) and all paired SuperWifi mesh extenders (`NMC.Devices:findSSW` + `SSW:execAPI` `DeviceInfo:get`) with serial numbers, MAC addresses, firmware versions, and parent linkage (`via_device`). |
| **Gold** | `diagnostics` | Every model provides `.to_dict()` and `.raw` plus a built-in `redact_sensitive_data(data)` helper that scrubs `SerialNumber`, `BaseMAC`, `MACAddress`, `PhysAddress`, `ClientID`, `BSSID`, `IPAddress` (WAN), `IPv6Address`, `IPv6DelegatedPrefix`, `KeyPassPhrase`, `SAEPassphrase`, `PreSharedKey`, `Password`, `contextID`, and `Cookie`. |
| **Gold** | `discovery` & `reconfigure-flow` | Exposes UPnP-IGD metadata (`ModelName: "B12"`, `FriendlyName: "InternetBox"`, `Manufacturer: "Sagemcom"`) and MAC OUI (`58:2F:F7`, `34:49:5B`) for `ssdp` and `dhcp` discovery, and supports updating `host` / `password` via `reconfigure`. |
| **Platinum** | `async-dependency` | 100% native `asyncio` + `aiohttp` implementation; zero blocking I/O or `urllib`/`requests` calls. |
| **Platinum** | `inject-websession` | `KPNBoxAuth` and `KPNBoxClient` accept `session: aiohttp.ClientSession` as a constructor parameter and never close an externally supplied session. |
| **Platinum** | `strict-typing` | Ships PEP 561 `py.typed` marker, uses strict Python 3.12+ type annotations throughout, and passes `mypy --strict` with zero `Any` leaks in public signatures. |

---

## 2. Package Architecture & Repository Layout

Following [`python-patterns`](../.agents/skills/python-patterns/SKILL.md) and Home Assistant library conventions (modeled after `home-assistant-libs/zwave-js-server-python` and `aiohttp`-based device libraries):

- **Distribution Name (PyPI)**: `aiokpnbox`
- **Import Package Name**: `aiokpnbox`
- **Minimum Python Version**: `>=3.12` (matching Home Assistant Core's current runtime target while supporting `3.12` and `3.13`)
- **Runtime Dependencies**: `aiohttp>=3.9.0` (zero unnecessary third-party runtime dependencies)
- **License**: `MIT` (OSI-approved, explicitly declared in `pyproject.toml` and `LICENSE`)

### 2.1 Directory Structure (`src/` Layout)

```text
aiokpnbox/                           # Or subdirectory / dedicated repo for PyPI publishing
├── .github/
│   ├── ISSUE_TEMPLATE/
│   │   └── config.yml               # Directs HA integration bugs to home-assistant/core/issues
│   └── workflows/
│       ├── ci.yml                   # ruff, mypy --strict, pytest --cov=aiokpnbox (3.12, 3.13)
│       └── release.yml              # Build sdist+wheel & publish to PyPI via Trusted Publisher on tag
├── src/
│   └── aiokpnbox/
│       ├── __init__.py              # Public API exports (__all__)
│       ├── py.typed                 # PEP 561 marker for Platinum strict-typing
│       ├── const.py                 # Default host, MIME types, header names, PCB error codes
│       ├── exceptions.py            # Typed exception hierarchy (KPNBoxError subclasses)
│       ├── auth.py                  # AbstractKPNBoxAuth & KPNBoxAuth (transport, cookies, X-Sah-Logout)
│       ├── client.py                # High-level KPNBoxClient (Tier 1/2 batching, domain & control APIs)
│       ├── diagnostics.py           # Sanitization & redaction utilities for HA diagnostics
│       └── models/
│           ├── __init__.py          # Re-exports all frozen dataclasses
│           ├── base.py              # Base DataModel protocol / raw-dict mixin
│           ├── device_info.py       # DeviceInfo, PairingInfo, MemoryStatus
│           ├── wan.py               # WANStatus, NMCConfig
│           ├── network.py           # NetDevStats, LanIPv4Config, WlanRadio, WlanVap, InterfaceMibs
│           ├── hosts.py             # HostDevice, DHCPLease, StaticLease, DHCPServerPool
│           ├── wifi.py              # WifiConfig, GuestWifiConfig, WifiStats
│           ├── firewall.py          # FirewallConfig, DMZConfig, PortForwardingRule, PinholeRule, UPnPConfig
│           ├── extender.py          # SuperWifiExtender, ExtenderTelemetry (via SSW:execAPI)
│           ├── voice.py             # VoiceTrunk, VoiceTrunkLine, VoiceHandset, CallLogEntry
│           └── system.py            # ChassisLED, NMCLedConfig, TimeStatus, MSSStatus, LoginCounters
└── tests/
    ├── conftest.py                  # Shared fixtures, mock aiohttp session, sanitized dump loader
    ├── fixtures/                    # Sanitized JSON responses derived from dumps/
    │   ├── unauthenticated/
    │   └── authenticated/
    ├── test_auth.py                 # Login, raw-IP Set-Cookie extraction, X-Sah-Logout guarantee, session expiry
    ├── test_envelopes.py            # All 4 POST /ws JSON-RPC envelopes + GET /ws streaming error repair
    ├── test_exceptions.py           # Parametrized HTTP/PCB error code -> exception mapping
    ├── test_client_tier1.py         # Unauthenticated Tier 1 methods & batch helper
    ├── test_client_tier2.py         # Authenticated Tier 2 methods, batch helper, & SSW:execAPI proxy
    ├── test_client_controls.py      # Switch/select/button mutation calls & validation errors
    ├── test_models.py               # Dataclass parsing, missing/extra fields, typo preservation, to_dict()
    └── test_diagnostics.py          # PII/secret redaction verification
```

### 2.2 `pyproject.toml` Specification

```toml
[build-system]
requires = ["hatchling>=1.25.0"]
build-backend = "hatchling.build"

[project]
name = "aiokpnbox"
version = "0.1.0"
description = "Asynchronous Python client library for KPN Box 12 (Sagemcom F5359s) and KPN SuperWifi extenders (SoftAtHome prplOS / sah-ws-4 JSON-RPC API)"
readme = "README.md"
license = { text = "MIT" }
requires-python = ">=3.12"
authors = [
    { name = "Florian" }
]
classifiers = [
    "Development Status :: 4 - Beta",
    "Framework :: AsyncIO",
    "Intended Audience :: Developers",
    "License :: OSI Approved :: MIT License",
    "Operating System :: OS Independent",
    "Programming Language :: Python :: 3",
    "Programming Language :: Python :: 3.12",
    "Programming Language :: Python :: 3.13",
    "Topic :: Home Automation",
    "Topic :: System :: Networking :: Monitoring",
    "Typing :: Typed",
]
dependencies = [
    "aiohttp>=3.9.0",
]

[project.optional-dependencies]
dev = [
    "aioresponses>=0.7.6",
    "mypy>=1.11.0",
    "pytest>=8.3.0",
    "pytest-asyncio>=0.24.0",
    "pytest-cov>=5.0.0",
    "ruff>=0.6.0",
    "syrupy>=4.7.0",
]

[project.urls]
Homepage = "https://github.com/Florian/aiokpnbox"
Repository = "https://github.com/Florian/aiokpnbox"
Issues = "https://github.com/Florian/aiokpnbox/issues"

[tool.hatch.build.targets.wheel]
packages = ["src/aiokpnbox"]

[tool.pytest.ini_options]
testpaths = ["tests"]
asyncio_mode = "auto"
addopts = [
    "-ra",
    "--strict-markers",
    "--strict-config",
    "--cov=aiokpnbox",
    "--cov-report=term-missing",
]

[tool.mypy]
python_version = "3.12"
strict = true
warn_unreachable = true
enable_error_code = ["ignore-without-code", "redundant-expr", "truthy-bool"]

[tool.ruff]
target-version = "py312"
line-length = 100

[tool.ruff.lint]
select = ["E", "F", "W", "I", "UP", "B", "SIM", "ASYNC", "RUF", "PT", "RET", "PTH"]
```

### 2.3 GitHub Issue Template (`.github/ISSUE_TEMPLATE/config.yml`)
Following the official recommendation in [Building a Python library for an API](https://contributors.home-assistant.io/core/integrations/api-library/#issue-tracker) and `home-assistant-libs/zwave-js-server-python`:

```yaml
blank_issues_enabled: true
contact_links:
  - name: Home Assistant Integration Issues
    url: https://github.com/home-assistant/core/issues/new?template=bug_report.yml
    about: Please open issues for the Home Assistant kpn_box integration in the Home Assistant Core repository.
```

---

## 3. Transport, Session Lifecycle & Protocol Normalization (`auth.py`)

### 3.1 Solving the `aiohttp` Raw-IP Cookie & Shared Websession Problem
When Home Assistant passes `async_get_clientsession(hass)` (`inject-websession` Platinum rule) to `KPNBoxAuth(session, host="http://192.168.2.254")`, two critical subtleties arise:
1. **`aiohttp.CookieJar(unsafe=False)` Drops IP Cookies**: By default, `aiohttp`'s cookie jar ignores `Set-Cookie` headers received from bare IPv4/IPv6 addresses (`192.168.2.254`). Relying on `session.cookie_jar` would cause `Cookie: <etag>/sessid=<token>` to be missing on subsequent requests!
2. **No Cookie Pollution on Shared Websession**: Mutating headers or cookies on `async_get_clientsession(hass)` is forbidden by Home Assistant's `inject-websession` guidelines.

**Solution in `KPNBoxAuth`**:
- During `sah.Device.Information:createContext`, `KPNBoxAuth` reads `response.headers.getall("Set-Cookie", [])`, extracts `<etag>/sessid=<token>` (splitting on `;`), and stores `self._context_id` and `self._session_cookie` on the `KPNBoxAuth` instance.
- On every authenticated request, `KPNBoxAuth` constructs a fresh per-request `headers` dict containing:
  - `Content-Type: application/x-sah-ws-4-call+json`
  - `Authorization: X-Sah <contextID>`
  - `X-Context: <contextID>`
  - `Cookie: <etag>/sessid=<token>`
- On every unauthenticated Tier 1 request, `KPNBoxAuth` sends **only** `Content-Type: application/x-sah-ws-4-call+json` (zero auth headers or cookies).
- On `releaseContext`, `KPNBoxAuth` sends `Authorization: X-Sah-Logout <contextID>` and clears `self._context_id = None` and `self._session_cookie = None` inside a `finally` block.

### 3.2 Session Lifecycle & Concurrency Lock (`asyncio.Lock`)
Because the KPN Box 12 WebUI and `mod_sah_ws` use a single `admin` context slot:
- `KPNBoxAuth` holds an internal `self._session_lock = asyncio.Lock()`.
- It provides an async context manager `async with auth.authenticated_session():` that:
  1. Acquires `self._session_lock` (preventing overlapping login/logout races if a user triggers a switch action at the exact moment the 60-second Tier 2 coordinator polls).
  2. Calls `await self.async_login()` (`sah.Device.Information:createContext` with `Authorization: X-Sah-Login`).
  3. Yields control so multiple RPC calls (`DeviceInfo.MemoryStatus:get`, `NeMo.Intf.*:getNetDevStats`, `Devices:get`, `NMC.Wifi:get`, `SSW:execAPI`, etc.) execute sequentially or via `asyncio.gather` over the same keep-alive connection.
  4. In a `finally:` block, **always** executes `await self.async_logout()` (`sah.Device.Information:releaseContext` with `Authorization: X-Sah-Logout <contextID>`), even if an exception or `asyncio.CancelledError` occurs mid-batch.

```mermaid
sequenceDiagram
    participant HA as Home Assistant Coordinator / Entity
    participant Client as KPNBoxClient
    participant Auth as KPNBoxAuth (asyncio.Lock)
    participant Box as KPN Box 12 (http://192.168.2.254/ws)

    Note over HA,Box: Tier 1 Poll (Every 10-15s - Unauthenticated, Zero Lockout)
    HA->>Client: async_get_tier1_telemetry()
    Client->>Auth: async_call("NMC", "getWANStatus", authenticated=False)
    Auth->>Box: POST /ws (No Auth Header)
    Box-->>Auth: 200 OK {"status": true, "data": {...}}
    Auth-->>Client: Normalized payload dict
    Client-->>HA: Tier1Telemetry(wan_status, device_info, leds, extenders)

    Note over HA,Box: Tier 2 Poll (Every 60s - Ephemeral Batch Session < 250ms)
    HA->>Client: async_get_tier2_telemetry()
    Client->>Auth: async with auth.authenticated_session()
    Auth->>Box: POST /ws (Authorization: X-Sah-Login, createContext)
    Box-->>Auth: 200 OK + Set-Cookie: a2724d9c/sessid=... + {"status": 0, "data": {"contextID": "..."}}
    loop Pipelined Batch Over Keep-Alive
        Client->>Auth: async_call("DeviceInfo.MemoryStatus", "get")
        Auth->>Box: POST /ws (Authorization: X-Sah <ctx>, X-Context: <ctx>, Cookie: ...)
        Box-->>Auth: 200 OK {"status": {"Total": 1028856, "Free": 582392, ...}}
    end
    Auth->>Box: POST /ws (Authorization: X-Sah-Logout <ctx>, releaseContext)
    Box-->>Auth: 200 OK {"status": 0}
    Client-->>HA: Tier2Telemetry(...)
```

### 3.3 Normalizing All 4 `POST /ws` JSON-RPC Response Envelopes
Our empirical audit of all 89 RPC calls in [`dumps/authenticated/RPC_Read_Only_Calls.json`](../dumps/authenticated/RPC_Read_Only_Calls.json) established that `mod_sah_ws` returns four distinct JSON shapes on `POST /ws`:

1. **Envelope 1 - Error Envelope**:
   - `{"status": null, "errors": [{"error": 13, "description": "Permission denied", "info": "NMC.Wifi"}]}`
   - Or top-level error: `{"error": 196618, "description": "Object or parameter not found", "info": "ws"}`
   - **Normalization**: Immediately parsed into the appropriate `KPNBoxRPCError` subclass (`KPNBoxPermissionError`, `KPNBoxSessionExpiredError`, `KPNBoxObjectNotFoundError`, `KPNBoxValidationError`) and raised.
2. **Envelope 2 - `status: true/0` + `data` dict**:
   - `{"status": true, "data": {"LinkState": "up", ...}}` (`NMC:getWANStatus`, `Time:getTime`, `Time:getLocalTimeZoneName`, `Scheduler:getScheduleTypes`) or `{"status": 0, "data": {"contextID": "..."}}` (`createContext`).
   - Also `"status": "en", "data": {"availableLanguages": ["en"]}` (`UserInterface:getLanguage`).
   - **Normalization**: If `"data"` is present and non-empty while `"status"` is `True` or `0`, return `payload["data"]` (or for `getLanguage` where `status` is a string and `data` is supplementary, preserve both in raw payload and return `payload`).
3. **Envelope 3 - `status: null` + `data` dict**:
   - `{"status": null, "data": {"Address": "192.168.2.254", ...}}` (`NetMaster.LAN.default.Bridge.lan:getIPv4`, `Time:getUTCTime`, `Time:getStatus`, `Time:getNTPServers`, `ToD:listMST`, `VPN:listServers`).
   - **Normalization**: When `"errors"` is absent, `"status"` is `None`, and `"data"` is present, return `payload["data"]`.
4. **Envelope 4 - Direct Value in `status` (`"data"` absent)**:
   - `{"status": {"Manufacturer": "Sagemcom", ...}}` (`DeviceInfo:get`, `DeviceInfo.MemoryStatus:get`, `NMC.Wifi:get`, `LEDs.LED:get`, `NeMo.Intf.*:getNetDevStats`, `Firewall:get*`)
   - `{"status": [...]}` (`Devices:get`, `NMC.Devices:findSSW`, `DHCPv4.Server.Pool.default:getStaticLeases`, `VoiceService.VoiceApplication:listTrunks`)
   - `{"status": "Medium"}` (`Firewall:getFirewallLevel`) or `{"status": True}` (`UserManagement:resetLoginCounters`)
   - **Normalization**: When `"data"` is absent and `"errors"` is absent, return `payload.get("status")`.

### 3.4 Repairing Malformed Streaming Error Fragments on `GET /ws/<ObjectPath>`
As verified in [`tools/kpn_client.py`](../tools/kpn_client.py) and live probes (`GET /ws/DeviceInfo/MemoryStatus` unauthenticated), when `mod_sah_ws` encounters a permission error mid-stream during an HTTP `GET /ws/<path>`, it emits a leading comma fragment instead of a valid JSON object:
```text
,"errors":[{"error":13,"description":"Permission denied","info":""}]
```
`KPNBoxAuth.async_introspect(object_path)` normalizes this before calling `json.loads()`:
```python
stripped = raw_body.strip()
if stripped.startswith(","):
    stripped = "{" + stripped.lstrip(",") + "}"
```
and then checks for `"errors"` so `KPNBoxPermissionError` is raised consistently across both `POST /ws` and `GET /ws/<path>`.

---

## 4. Custom Exception Hierarchy & Home Assistant Mapping (`exceptions.py`)

Applying the [`error-handling`](../.agents/skills/error-handling/SKILL.md) skill and Home Assistant's [`setup-failures`](https://contributors.home-assistant.io/core/integrations/setup-failures/), [`fetching-data`](https://contributors.home-assistant.io/core/integrations/fetching-data/), [`reauthentication-flow`](https://contributors.home-assistant.io/core/quality-scale/rules/reauthentication-flow/), and [`action-exceptions`](https://contributors.home-assistant.io/core/quality-scale/rules/action-exceptions/) guidelines:

```python
from typing import Any


class KPNBoxError(Exception):
    """Base exception for all aiokpnbox errors."""

    def __init__(
        self,
        message: str,
        *,
        service: str | None = None,
        method: str | None = None,
        details: dict[str, Any] | None = None,
    ) -> None:
        super().__init__(message)
        self.message = message
        self.service = service
        self.method = method
        self.details = details or {}


class KPNBoxConnectionError(KPNBoxError):
    """Raised when the KPN Box cannot be reached (network/DNS/socket error or HTTP 5xx)."""


class KPNBoxTimeoutError(KPNBoxConnectionError):
    """Raised when a request to the KPN Box times out."""


class KPNBoxAuthenticationError(KPNBoxError):
    """Raised when login fails (HTTP 401 / status=1 on createContext) or credentials are missing."""


class KPNBoxSessionExpiredError(KPNBoxAuthenticationError):
    """Raised when an active session contextID has expired or been invalidated (PCB error 13 on auth call)."""


class KPNBoxParseError(KPNBoxError):
    """Raised when the KPN Box returns malformed or unexpected JSON."""


class KPNBoxRPCError(KPNBoxError):
    """Raised when the PCB bus returns an 'errors' array in the JSON-RPC response."""

    def __init__(
        self,
        message: str,
        *,
        error_code: int,
        description: str,
        info: str = "",
        service: str | None = None,
        method: str | None = None,
        details: dict[str, Any] | None = None,
    ) -> None:
        super().__init__(message, service=service, method=method, details=details)
        self.error_code = error_code
        self.description = description
        self.info = info


class KPNBoxPermissionError(KPNBoxRPCError):
    """Raised on PCB error 13 (0x0000000D: 'Permission denied')."""


class KPNBoxValidationError(KPNBoxRPCError):
    """Raised on PCB parameter/argument validation errors (196609, 196610, 196640, 1245185)."""


class KPNBoxObjectNotFoundError(KPNBoxRPCError):
    """Raised on PCB error 196618 (0x0003000A: 'Object or parameter not found')."""


class KPNBoxFunctionNotImplementedError(KPNBoxRPCError):
    """Raised on PCB error 196636 ('Function is not implemented')."""
```

### 4.1 Exact Mapping from Device Responses to Exceptions to Home Assistant

| Device Response / Failure Condition | `aiokpnbox` Exception Raised | `config_flow.py` Handling | `async_setup_entry` / `DataUpdateCoordinator` | Entity Action (`switch`, `select`, `button`) |
| :--- | :--- | :--- | :--- | :--- |
| `aiohttp.ClientError`, connection refused, host unreachable | `KPNBoxConnectionError` | `errors["base"] = "cannot_connect"` | `ConfigEntryNotReady` / `UpdateFailed` | `HomeAssistantError(translation_key=...)` |
| `TimeoutError` / `asyncio.TimeoutError` | `KPNBoxTimeoutError` | `errors["base"] = "cannot_connect"` | `ConfigEntryNotReady` / `UpdateFailed` | `HomeAssistantError(translation_key=...)` |
| `createContext` returns `HTTP 401` or `{"status": 1, "data": {}}` | `KPNBoxAuthenticationError` | `errors["base"] = "invalid_auth"` | `ConfigEntryAuthFailed` (triggers `reauth`) | `HomeAssistantError` + `entry.async_start_reauth(hass)` |
| Authenticated call returns PCB error `13` (`Permission denied`) after session expiry | `KPNBoxSessionExpiredError` (subclass of `KPNBoxAuthenticationError`) | Auto-retries login once; if login fails -> `invalid_auth` | Auto-retries login once; if still failing -> `ConfigEntryAuthFailed` | Auto-retries login once; if failing -> `HomeAssistantError` |
| Unauthenticated call to restricted object returns PCB error `13` (`Permission denied`) | `KPNBoxPermissionError` | `errors["base"] = "unknown"` | `UpdateFailed` | `HomeAssistantError` |
| PCB error `196609` (`Invalid parameter value`), `196610` (`Invalid parameter type`), `196640` (`Missing mandatory argument`), `1245185` (`Invalid interface name`) | `KPNBoxValidationError` | `errors["base"] = "invalid_input"` | `UpdateFailed` | `ServiceValidationError(translation_key=...)` |
| PCB error `196618` (`Object or parameter not found`) | `KPNBoxObjectNotFoundError` | `errors["base"] = "not_supported"` | Handled gracefully for optional features (e.g. extender offline) | `HomeAssistantError` |
| PCB error `196630` / `196639` (`Function execution failed`) | `KPNBoxRPCError` | `errors["base"] = "unknown"` | `UpdateFailed` | `HomeAssistantError` |

---

## 5. Data Models Specification (`models/`)

Following [`python-patterns`](../.agents/skills/python-patterns/SKILL.md) and the Home Assistant [`api-library`](https://contributors.home-assistant.io/core/integrations/api-library/#part-2---data-model) guideline:
- Every model is a frozen, slotted dataclass: `@dataclass(frozen=True, slots=True, kw_only=True)`.
- Every model provides:
  - `@classmethod def from_dict(cls, data: Mapping[str, Any]) -> Self:`
  - `def to_dict(self) -> dict[str, Any]:` (returning the raw dictionary representation for diagnostics).
  - `raw: Mapping[str, Any]` field (`field(repr=False, compare=False)`) so any newly added firmware parameters remain accessible without breaking strict typing.
- Field names in Python use PEP 8 `snake_case` mapped 1:1 from the exact PCB parameter names, preserving upstream semantics and units without interpretation.

### 5.1 Gateway Identity & Memory (`models/device_info.py`)

```python
from collections.abc import Mapping
from dataclasses import dataclass, field
from typing import Any, Self


@dataclass(frozen=True, slots=True, kw_only=True)
class DeviceInfo:
    """Represents `DeviceInfo:get` on the KPN Box 12 or SuperWifi extender."""

    manufacturer: str
    manufacturer_oui: str
    model_name: str
    description: str
    product_class: str
    serial_number: str
    hardware_version: str
    software_version: str
    rescue_version: str
    modem_firmware_version: str
    enabled_options: str
    additional_hardware_version: str
    additional_software_version: str
    spec_version: str
    provisioning_code: str
    up_time: int
    first_use_date: str
    device_log: str
    vendor_config_file_number_of_entries: int
    manufacturer_url: str
    country: str
    external_ip_address: str
    device_status: str
    number_of_reboots: int
    upgrade_occurred: bool
    reset_occurred: bool
    restore_occurred: bool
    standby_occurred: bool
    additional_software_versions: str
    base_mac: str
    raw: Mapping[str, Any] = field(default_factory=dict, repr=False, compare=False)

    @classmethod
    def from_dict(cls, data: Mapping[str, Any]) -> Self:
        return cls(
            manufacturer=str(data.get("Manufacturer", "")),
            manufacturer_oui=str(data.get("ManufacturerOUI", "")),
            model_name=str(data.get("ModelName", "")),
            description=str(data.get("Description", "")),
            product_class=str(data.get("ProductClass", "")),
            serial_number=str(data.get("SerialNumber", "")),
            hardware_version=str(data.get("HardwareVersion", "")),
            software_version=str(data.get("SoftwareVersion", "")),
            rescue_version=str(data.get("RescueVersion", "")),
            modem_firmware_version=str(data.get("ModemFirmwareVersion", "")),
            enabled_options=str(data.get("EnabledOptions", "")),
            additional_hardware_version=str(data.get("AdditionalHardwareVersion", "")),
            additional_software_version=str(data.get("AdditionalSoftwareVersion", "")),
            spec_version=str(data.get("SpecVersion", "")),
            provisioning_code=str(data.get("ProvisioningCode", "")),
            up_time=int(data.get("UpTime", 0)),
            first_use_date=str(data.get("FirstUseDate", "")),
            device_log=str(data.get("DeviceLog", "")),
            vendor_config_file_number_of_entries=int(
                data.get("VendorConfigFileNumberOfEntries", 0)
            ),
            manufacturer_url=str(data.get("ManufacturerURL", "")),
            country=str(data.get("Country", "")),
            external_ip_address=str(data.get("ExternalIPAddress", "")),
            device_status=str(data.get("DeviceStatus", "")),
            number_of_reboots=int(data.get("NumberOfReboots", 0)),
            upgrade_occurred=bool(data.get("UpgradeOccurred", False)),
            reset_occurred=bool(data.get("ResetOccurred", False)),
            restore_occurred=bool(data.get("RestoreOccurred", False)),
            standby_occurred=bool(data.get("StandbyOccurred", False)),
            additional_software_versions=str(
                data.get("X_SOFTATHOME-COM_AdditionalSoftwareVersions", "")
            ),
            base_mac=str(data.get("BaseMAC", "")),
            raw=dict(data),
        )


@dataclass(frozen=True, slots=True, kw_only=True)
class MemoryStatus:
    """Represents `DeviceInfo.MemoryStatus:get` (values in kB as reported by PCB)."""

    total: int
    free: int
    buffered: int
    cached: int
    raw: Mapping[str, Any] = field(default_factory=dict, repr=False, compare=False)

    @classmethod
    def from_dict(cls, data: Mapping[str, Any]) -> Self:
        return cls(
            total=int(data.get("Total", 0)),
            free=int(data.get("Free", 0)),
            buffered=int(data.get("Buffered", 0)),
            cached=int(data.get("Cached", 0)),
            raw=dict(data),
        )
```

### 5.2 WAN & NMC Status (`models/wan.py`)

```python
@dataclass(frozen=True, slots=True, kw_only=True)
class WANStatus:
    """Represents `NMC:getWANStatus` (`data` payload)."""

    link_type: str
    link_state: str
    mac_address: str
    protocol: str
    connection_state: str
    last_connection_error: str
    ip_address: str
    remote_gateway: str
    dns_servers: str
    ipv6_address: str
    ipv6_delegated_prefix: str
    raw: Mapping[str, Any] = field(default_factory=dict, repr=False, compare=False)


@dataclass(frozen=True, slots=True, kw_only=True)
class NMCConfig:
    """Represents `NMC:get` (`status` payload)."""

    wan_mode_list: str
    wan_mode: str
    wifi_factory_state: bool
    factory_state: bool
    onboarding_status: str
    mqtt_usp_client_status: str
    username: str
    password: str
    factory_reset_scheduled: bool
    wan_ipv4_address: str
    wan_ipv6_address: str
    number_of_param: int
    voice_line_to_monitor: str
    raw: Mapping[str, Any] = field(default_factory=dict, repr=False, compare=False)
```

### 5.3 Network Interfaces, Linux NetDev Counters & Radio MIBs (`models/network.py`)

```python
@dataclass(frozen=True, slots=True, kw_only=True)
class NetDevStats:
    """Represents `NeMo.Intf.<Intf>:getNetDevStats` 64-bit counters."""

    interface: str
    rx_bytes: int
    rx_packets: int
    rx_errors: int
    rx_dropped: int
    rx_fifo: int
    rx_frame: int
    rx_compressed: int
    rx_multicast: int
    tx_bytes: int
    tx_packets: int
    tx_errors: int
    tx_dropped: int
    tx_fifo: int
    tx_collisions: int
    tx_carrier: int
    tx_compressed: int
    raw: Mapping[str, Any] = field(default_factory=dict, repr=False, compare=False)


@dataclass(frozen=True, slots=True, kw_only=True)
class WlanRadio:
    """Represents a `wlanradio` entry (`rad2g0`, `rad5g0`) from `NeMo.Intf.lan:getMIBs`."""

    name: str
    radio_status: str
    channel: int
    auto_channel_enable: bool
    current_operating_channel_bandwidth: str
    operating_frequency_band: str
    operating_standards: str
    transmit_power: int
    base_mac_address: str
    raw: Mapping[str, Any] = field(default_factory=dict, repr=False, compare=False)


@dataclass(frozen=True, slots=True, kw_only=True)
class WlanVap:
    """Represents a `wlanvap` entry (`vap2g0priv`, `vap5g0priv`, etc.) from `getMIBs`."""

    name: str
    vap_status: str
    bssid: str
    mac_address: str
    ssid: str
    ssid_advertisement_enabled: bool
    bridge_interface: str
    ess_identifier: str
    associated_device_number_of_entries: int
    active_associated_device_number_of_entries: int
    security_mode_enabled: str
    wps_enable: bool
    raw: Mapping[str, Any] = field(default_factory=dict, repr=False, compare=False)
```

### 5.4 Connected Hosts & DHCP Leases (`models/hosts.py`)

```python
@dataclass(frozen=True, slots=True, kw_only=True)
class HostDevice:
    """Represents a host device entry from `Devices:get`."""

    key: str
    name: str
    phys_address: str
    ip_address: str
    ip_address_source: str
    active: bool
    device_type: str
    discovery_source: str
    tags: str
    layer2_interface: str
    interface_name: str
    first_seen: str
    last_connection: str
    last_changed: str
    master: str
    manufacturer: str
    model_name: str
    operating_frequency_band: str | None
    operating_standard: str | None
    avg_signal_strength_by_chain: int | None
    signal_strength: int | None
    last_data_downlink_rate: int | None
    last_data_uplink_rate: int | None
    current_bit_rate: int | None
    current_duplex_mode: str | None
    raw: Mapping[str, Any] = field(default_factory=dict, repr=False, compare=False)


@dataclass(frozen=True, slots=True, kw_only=True)
class DHCPLease:
    """Represents an entry from `DHCPv4.Server.Pool.<pool>:getLeases`."""

    pool: str
    rule: str
    client_id: str
    ip_address: str
    mac_address: str
    friendly_name: str
    lease_time: int
    lease_time_remaining: int
    active: bool
    reserved: bool
    internal_lease: bool
    raw: Mapping[str, Any] = field(default_factory=dict, repr=False, compare=False)


@dataclass(frozen=True, slots=True, kw_only=True)
class StaticLease:
    """Represents an entry from `DHCPv4.Server.Pool.default:getStaticLeases`."""

    ip_address: str
    mac_address: str
    lease_path: str
    raw: Mapping[str, Any] = field(default_factory=dict, repr=False, compare=False)
```

### 5.5 Wi-Fi & Guest Wi-Fi (`models/wifi.py`)

```python
@dataclass(frozen=True, slots=True, kw_only=True)
class WifiConfig:
    """Represents `NMC.Wifi:get` (`status` payload)."""

    enable_target: str
    enable: bool
    disable_local_wifi: bool
    temp_enable: bool
    status: bool
    target_status: bool
    read_only_status: bool
    pairing_status: str
    scheduler: bool
    scheduling_override: bool
    scheduling_enabled: bool
    scheduling_activation_time_slots: str
    configuration_mode: bool
    enable_radio_when_combined: bool
    wps_enable: bool
    trigger_auto_channel_selection: bool
    wps_mode: str
    current_state: str
    vaps_enabled: bool
    current_backhaul: str
    add_on_mode_state: str
    pin_code: str
    allow_button_disable: bool
    raw: Mapping[str, Any] = field(default_factory=dict, repr=False, compare=False)


@dataclass(frozen=True, slots=True, kw_only=True)
class GuestWifiConfig:
    """Represents `NMC.Guest:get` (`status` payload)."""

    enable: bool
    status: str
    bandwidth_limitation: int
    address: str
    netmask: str
    dhcp_enable: bool
    dhcp_min_address: str
    dhcp_max_address: str
    lease_time: int
    raw: Mapping[str, Any] = field(default_factory=dict, repr=False, compare=False)
```

### 5.6 Firewall, DMZ, Port Forwarding, Pinholes & UPnP (`models/firewall.py`)

```python
@dataclass(frozen=True, slots=True, kw_only=True)
class FirewallConfig:
    """Represents `Firewall:get` (`status` payload)."""

    status: str
    advanced_level: str
    advanced_ipv6_level: str
    excluded_origins_pcp: str
    upnp_port_forwarding_status: bool
    upnp_port_forwarding_enable: bool
    chain_number_of_entries: int
    protocol_forwarding_number_of_entries: int
    pinhole_number_of_entries: int
    list_number_of_entries: int
    raw: Mapping[str, Any] = field(default_factory=dict, repr=False, compare=False)


@dataclass(frozen=True, slots=True, kw_only=True)
class DMZConfig:
    """Represents a DMZ entry (`webui`) from `Firewall:getDMZ`."""

    id: str
    source_interface: str
    destination_ip_address: str
    source_prefix: str
    status: str
    enable: bool
    raw: Mapping[str, Any] = field(default_factory=dict, repr=False, compare=False)


@dataclass(frozen=True, slots=True, kw_only=True)
class PortForwardingRule:
    """Represents an entry from `Firewall:getPortForwarding`."""

    id: str
    origin: str
    description: str
    status: str
    source_interface: str
    protocol: str
    external_port: str
    internal_port: str
    source_prefix: str
    destination_ip_address: str
    destination_mac_address: str
    lease_duration: int
    hairpin_nat: bool
    symmetric_snat: bool
    upnp_v1_compat: bool
    enable: bool
    raw: Mapping[str, Any] = field(default_factory=dict, repr=False, compare=False)


@dataclass(frozen=True, slots=True, kw_only=True)
class PinholeRule:
    """Represents an IPv6 Pinhole rule from `Firewall:getPinhole`."""

    id: str
    origin: str
    description: str
    status: str
    source_interface: str
    protocol: str
    ip_version: int
    source_port: str
    destination_port: str
    source_prefix: str
    destination_ip_address: str
    destination_mac_address: str
    enable: bool
    raw: Mapping[str, Any] = field(default_factory=dict, repr=False, compare=False)


@dataclass(frozen=True, slots=True, kw_only=True)
class RespondToPingConfig:
    """Represents `Firewall:getRespondToPing` (`status` payload)."""

    enable_ipv4: bool
    enable_ipv6: bool
    raw: Mapping[str, Any] = field(default_factory=dict, repr=False, compare=False)


@dataclass(frozen=True, slots=True, kw_only=True)
class UPnPConfig:
    """Represents `UPnP-IGD:get` (`status` payload)."""

    enable: bool
    wan_access_provider: str
    model_number: str
    model_name: str
    friendly_name: str
    allowed_host_header: str
    always_start_igd_daemon: bool
    tr064_service_url: str
    raw: Mapping[str, Any] = field(default_factory=dict, repr=False, compare=False)
```

### 5.7 SuperWifi Mesh Extenders (`models/extender.py`)

```python
@dataclass(frozen=True, slots=True, kw_only=True)
class SuperWifiExtender:
    """Represents gateway-side extender status from `NMC.Devices:getDevice`."""

    mac_address: str
    key: str
    name: str
    active: bool
    ip_address: str
    layer2_interface: str
    device_type: str
    manufacturer: str
    model_name: str
    serial_number: str
    software_version: str
    hardware_version: str
    ssw_state: str
    ssw_mode: str
    ssw_protocol: str
    uplink_type: str
    raw: Mapping[str, Any] = field(default_factory=dict, repr=False, compare=False)


@dataclass(frozen=True, slots=True, kw_only=True)
class ExtenderProxiedTelemetry:
    """Aggregated telemetry fetched via `Devices.Device.<MAC>.SSW:execAPI`."""

    mac_address: str
    device_info: DeviceInfo
    memory_status: MemoryStatus | None
    wifi_config: WifiConfig | None
    leds: Mapping[str, "ChassisLED"]
    radios: Mapping[str, WlanRadio]
    vaps: Mapping[str, WlanVap]
```

### 5.8 Chassis LEDs, System Clock & VoIP (`models/system.py` & `models/voice.py`)

```python
@dataclass(frozen=True, slots=True, kw_only=True)
class ChassisLED:
    """Represents a single LED instance under `LEDs.LED:get`."""

    name: str
    current_color: str
    brightness: int
    blink_period: int
    path: str
    calibration_table: str
    raw: Mapping[str, Any] = field(default_factory=dict, repr=False, compare=False)


@dataclass(frozen=True, slots=True, kw_only=True)
class NMCLedConfig:
    """Represents `NMC.Led:get`.

    Note: The firmware spells the writable toggle parameter `Toggel`.
    """

    led_off: bool
    toggel: bool
    raw: Mapping[str, Any] = field(default_factory=dict, repr=False, compare=False)


@dataclass(frozen=True, slots=True, kw_only=True)
class VoiceHandset:
    """Represents an entry from `VoiceService.VoiceApplication:listHandsets`."""

    line: str
    name: str
    enable: str
    status: str
    directory_number: str
    endpoint_type: str
    dtmf_method: str
    outgoing_trunk_line: str
    outgoing_subscriber_number_id: int
    call_waiting_enable: bool
    raw: Mapping[str, Any] = field(default_factory=dict, repr=False, compare=False)


@dataclass(frozen=True, slots=True, kw_only=True)
class CallLogEntry:
    """Represents an entry from `VoiceService.VoiceApplication:getCallList`."""

    call_id: str
    call_type: str
    remote_number: str
    remote_name: str
    local_number: str
    start_time: str
    duration: int
    raw: Mapping[str, Any] = field(default_factory=dict, repr=False, compare=False)
```

---

## 6. Public Client API Surface (`client.py`)

`KPNBoxClient` wraps `KPNBoxAuth` and provides three clear layers of methods:

### 6.1 Unauthenticated Tier 1 Domain Methods (`authenticated=False`)
Can be called at any frequency (`10s - 15s`) without a password and without acquiring a `webui` session slot:
- `async def async_get_wan_status(self) -> WANStatus` (`NMC:getWANStatus`)
- `async def async_get_device_info(self, *, authenticated: bool = False) -> DeviceInfo` (`DeviceInfo:get`)
- `async def async_get_pairing_info(self) -> dict[str, Any]` (`DeviceInfo:getPairingInfo`)
- `async def async_get_leds(self) -> dict[str, ChassisLED]` (`LEDs.LED:get`)
- `async def async_find_extenders(self) -> list[str]` (`NMC.Devices:findSSW`)
- `async def async_get_extender_device(self, mac_address: str) -> SuperWifiExtender` (`NMC.Devices:getDevice`)
- `async def async_get_tier1_telemetry(self) -> Tier1Telemetry` (Executes the above unauthenticated calls and returns a single `Tier1Telemetry` snapshot dataclass).

### 6.2 Authenticated Tier 2 Domain Methods (`authenticated=True`)
Each method works either inside an explicit `async with client.authenticated_session():` batch block or standalone (opening and closing a short-lived context automatically if not already inside `authenticated_session()`):
- `async def async_verify_credentials(self) -> DeviceInfo` (Opens context, fetches `DeviceInfo:get`, resets failure counter if needed, immediately logs out via `X-Sah-Logout`; used by `config_flow`).
- `async def async_get_memory_status(self) -> MemoryStatus` (`DeviceInfo.MemoryStatus:get`)
- `async def async_get_nmc_config(self) -> NMCConfig` (`NMC:get`)
- `async def async_get_wifi_config(self) -> WifiConfig` (`NMC.Wifi:get`)
- `async def async_get_guest_wifi_config(self) -> GuestWifiConfig` (`NMC.Guest:get`)
- `async def async_get_netdev_stats(self, interface: str) -> NetDevStats` (`NeMo.Intf.<interface>:getNetDevStats`)
- `async def async_get_lan_mibs(self) -> InterfaceMibs` (`NeMo.Intf.lan:getMIBs`)
- `async def async_get_hosts(self, *, expression: str = "not interface and not self and not voice", flags: str = "full_links") -> list[HostDevice]` (`Devices:get`)
- `async def async_get_dhcp_leases(self, pool: str = "default") -> list[DHCPLease]` (`DHCPv4.Server.Pool.<pool>:getLeases`)
- `async def async_get_static_leases(self, pool: str = "default") -> list[StaticLease]` (`DHCPv4.Server.Pool.<pool>:getStaticLeases`)
- `async def async_get_firewall_config(self) -> FirewallConfig` (`Firewall:get`)
- `async def async_get_firewall_level(self) -> str` (`Firewall:getFirewallLevel`)
- `async def async_get_dmz(self) -> dict[str, DMZConfig]` (`Firewall:getDMZ`)
- `async def async_get_port_forwarding(self) -> dict[str, PortForwardingRule]` (`Firewall:getPortForwarding`)
- `async def async_get_pinholes(self) -> dict[str, PinholeRule]` (`Firewall:getPinhole`)
- `async def async_get_respond_to_ping(self, source_interface: str = "data") -> RespondToPingConfig` (`Firewall:getRespondToPing`)
- `async def async_get_upnp_config(self) -> UPnPConfig` (`UPnP-IGD:get`)
- `async def async_get_nmc_led_config(self) -> NMCLedConfig` (`NMC.Led:get`)
- `async def async_get_voice_handsets(self) -> list[VoiceHandset]` (`VoiceService.VoiceApplication:listHandsets`)
- `async def async_get_call_list(self) -> list[CallLogEntry]` (`VoiceService.VoiceApplication:getCallList`)
- `async def async_call_extender(self, mac_address: str, service: str, method: str = "get", parameters: Mapping[str, Any] | None = None) -> Any` (`Devices.Device.<MAC>.SSW:execAPI`)
- `async def async_get_extender_telemetry(self, mac_address: str) -> ExtenderProxiedTelemetry` (Queries `DeviceInfo:get`, `DeviceInfo.MemoryStatus:get`, `NMC.Wifi:get`, `LEDs.LED:get`, and `NeMo.Intf.lan:getMIBs` on the extender via `SSW:execAPI`).
- `async def async_get_tier2_telemetry(self, *, interfaces: Sequence[str] = ("ppp_vdata", "bridge", "ETH0", "ETH1", "ETH2", "ETH3", "vap2g0priv", "vap5g0priv"), extender_macs: Sequence[str] = ()) -> Tier2Telemetry` (Opens a single context via `async with self.authenticated_session():`, executes all Tier 2 queries over HTTP keep-alive in `< 250ms`, and guarantees `X-Sah-Logout` release on exit).

### 6.3 Authenticated Control / Mutation Methods (`switch`, `select`, `button`, `light` Entities)
All mutation methods validate inputs upfront (raising `KPNBoxValidationError` on invalid input before hitting the network) and execute inside `async with self.authenticated_session():` to guarantee immediate `X-Sah-Logout`:
- `async def async_set_wifi_enabled(self, enabled: bool) -> None` (`NMC.Wifi:set` `{"Enable": enabled, "TempEnable": enabled}`)
- `async def async_set_guest_wifi_enabled(self, enabled: bool) -> None` (`NMC.Guest:setGuestParam` / `NMC.Guest:set` `{"Enable": enabled}`)
- `async def async_set_upnp_enabled(self, enabled: bool) -> None` (`UPnP-IGD:set` `{"parameters": {"Enable": enabled}}`)
- `async def async_set_respond_to_ping(self, *, enable_ipv4: bool, enable_ipv6: bool | None = None, source_interface: str = "data") -> bool` (`Firewall:setRespondToPing`)
- `async def async_set_firewall_level(self, level: Literal["Low", "Medium", "High", "Custom"]) -> bool` (`Firewall:setFirewallLevel`)
- `async def async_enable_port_forwarding(self, rule_id: str, enabled: bool, *, origin: str = "webui") -> None` (`Firewall:enablePortForwarding`)
- `async def async_set_gateway_led_brightness(self, brightness: int, *, led_name: str = "WifiGreen") -> None` (`LEDs.LED.<led_name>:set` `{"Brightness": brightness}`, validating `0 <= brightness <= 255`)
- `async def async_set_extender_led_brightness(self, mac_address: str, brightness: int) -> None` (`SSW:execAPI` -> `LEDs.LED.Root:set` `{"Brightness": brightness}`, validating `0 <= brightness <= 255`)
- `async def async_set_device_wan_block(self, device_key: str, blocked: bool, *, reason: str = "HomeAssistant") -> None` (`Devices.Device.<Key>.WANAccess:block` / `unblock`)
- `async def async_reboot(self, *, reason: str = "Home Assistant reboot") -> None` (`NMC:reboot` `{"reason": reason}`)
- `async def async_ring_handsets(self) -> None` (`VoiceService.VoiceApplication:ring` / `Devices.Device.<Key>:ring`)

---

## 7. Testing & Quality Assurance Strategy (`python-testing`)

Applying the [`python-testing`](../.agents/skills/python-testing/SKILL.md) skill:

### 7.1 TDD Workflow & Coverage Requirements
- **Strict Red-Green-Refactor**: Every module (`exceptions.py` -> `auth.py` -> `models/*` -> `client.py` -> `diagnostics.py`) is developed test-first.
- **Coverage Targets**:
  - **100% line and branch coverage** on `auth.py`, `exceptions.py`, and `diagnostics.py`.
  - **>= 95% overall package coverage** enforced in CI via `pytest --cov=aiokpnbox --cov-fail-under=95`.

### 7.2 Sanitized Fixture Architecture (`tests/fixtures/`)
- Real JSON responses captured in [`dumps/unauthenticated/`](../dumps/unauthenticated) and [`dumps/authenticated/`](../dumps/authenticated) are extracted into focused per-method fixture files under `tests/fixtures/` with real credentials/serials/MACs replaced by deterministic test identifiers (`SerialNumber: "LK00000TEST001"`, `BaseMAC: "02:00:00:00:04:19"`, `WANIPv4: "198.51.100.42"`, `IPv6Prefix: "2001:db8:1234::/48"`).
- `tests/conftest.py` provides:
  - `load_fixture(name: str) -> dict[str, Any]`
  - `mock_aioresponse` (`aioresponses` fixture intercepting `http://192.168.2.254/ws` and `http://192.168.2.254/ws/*`)
  - `kpn_client` (`KPNBoxClient` bound to an `aiohttp.ClientSession`)

### 7.3 Mandatory Test Suites
1. **`tests/test_auth.py` (Session Safety & Raw-IP Cookie Invariants)**:
   - Verifies that `createContext` sends `Authorization: X-Sah-Login` and parses `contextID` + `Set-Cookie: a2724d9c/sessid=...` directly from `ClientResponse.headers` even when connecting to a raw IP (`http://192.168.2.254`).
   - Verifies that authenticated requests include `Authorization: X-Sah <ctx>`, `X-Context: <ctx>`, and `Cookie: a2724d9c/sessid=...`, whereas unauthenticated requests omit all three headers.
   - **Critical Invariant Test**: Parametrized test proving that if *any* RPC call inside `async with client.authenticated_session():` raises `KPNBoxRPCError`, `KPNBoxTimeoutError`, or `asyncio.CancelledError`, `releaseContext` with `Authorization: X-Sah-Logout <ctx>` is **still sent** before the exception propagates.
   - Verifies that when an injected `aiohttp.ClientSession` is passed, `await client.async_close()` does **not** close the injected session (`inject-websession` compliance).
2. **`tests/test_envelopes.py` (All 4 `POST /ws` Envelopes & `GET /ws` Fragment Repair)**:
   - Parametrized tests with `@pytest.mark.parametrize` covering:
     - Direct value in `status` (`dict`, `list`, `str`, `bool`)
     - `status: True` / `0` + `data` dict
     - `status: None` + `data` dict (`Time:getUTCTime`, `NetMaster.LAN.default.Bridge.lan:getIPv4`)
     - `status: None` + `errors` list
     - Malformed leading-comma `GET /ws/<path>` error fragment (`,"errors":[{"error":13,...}]`)
3. **`tests/test_exceptions.py` (Error Mapping Matrix)**:
   - Parametrized tests verifying HTTP `401` / `{"status": 1}` -> `KPNBoxAuthenticationError`, PCB `13` when authenticated -> `KPNBoxSessionExpiredError`, PCB `13` when unauthenticated -> `KPNBoxPermissionError`, PCB `196609`/`196610`/`196640`/`1245185` -> `KPNBoxValidationError`, PCB `196618` -> `KPNBoxObjectNotFoundError`, PCB `196636` -> `KPNBoxFunctionNotImplementedError`, and `aiohttp.ClientConnectionError` / `asyncio.TimeoutError` -> `KPNBoxConnectionError` / `KPNBoxTimeoutError`.
4. **`tests/test_models.py` (Snapshot & Edge-Case Parsing)**:
   - Uses `syrupy` snapshots and field assertions to verify every dataclass in `models/` against real KPN Box 12 and SuperWifi 1 payloads, including missing optional keys, `None` values on offline devices, and preserved firmware typos (`NMCLedConfig.toggel`).
5. **`tests/test_diagnostics.py`**:
   - Verifies that `redact_sensitive_data()` strips all PII, MACs, serial numbers, WAN IPs, Wi-Fi passphrases, and session tokens while leaving counters and status enums intact.

---

## 8. Phased Implementation Roadmap

### Phase 1: Package Scaffolding & Core Transport (`src/aiokpnbox/`)
1. Create `pyproject.toml`, `LICENSE` (`MIT`), `README.md`, `.github/ISSUE_TEMPLATE/config.yml`, `.github/workflows/ci.yml`, `.github/workflows/release.yml`, and `src/aiokpnbox/py.typed`.
2. Implement `const.py` and `exceptions.py` + `tests/test_exceptions.py`.
3. Implement `auth.py` (`AbstractKPNBoxAuth`, `KPNBoxAuth`, 4-envelope normalizer, `GET /ws` fragment repair, raw-IP `Set-Cookie` parser, `authenticated_session()` context manager with `X-Sah-Logout` guarantee) + `tests/test_auth.py` and `tests/test_envelopes.py`.

### Phase 2: Typed Data Models & Sanitized Fixtures (`src/aiokpnbox/models/`)
1. Generate sanitized test fixtures in `tests/fixtures/` from `dumps/unauthenticated/` and `dumps/authenticated/`.
2. Implement `models/device_info.py`, `models/wan.py`, `models/network.py`, `models/hosts.py`, `models/wifi.py`, `models/firewall.py`, `models/extender.py`, `models/voice.py`, and `models/system.py`.
3. Implement `tests/test_models.py` with 100% model parsing coverage.

### Phase 3: High-Level Client, Batch Polling & Diagnostics (`client.py` & `diagnostics.py`)
1. Implement `KPNBoxClient` Tier 1 unauthenticated methods and `async_get_tier1_telemetry()` + `tests/test_client_tier1.py`.
2. Implement `KPNBoxClient` Tier 2 authenticated methods, `SSW:execAPI` extender proxy methods, and `async_get_tier2_telemetry()` + `tests/test_client_tier2.py`.
3. Implement `KPNBoxClient` control/mutation methods with fail-fast parameter validation + `tests/test_client_controls.py`.
4. Implement `diagnostics.py` (`redact_sensitive_data`) + `tests/test_diagnostics.py`.

### Phase 4: Strict Typing, Linting & Live Hardware Contract Verification
1. Run `ruff check`, `ruff format --check`, and `mypy --strict src tests`.
2. Run `pytest` and verify `>= 95%` coverage (`100%` on `auth.py`, `exceptions.py`, `diagnostics.py`).
3. Execute an opt-in live hardware contract check against `http://192.168.2.254` verifying `async_get_tier1_telemetry()` and `async_get_tier2_telemetry()` with guaranteed `X-Sah-Logout` release and `LoginFailureCounter == 0`.
