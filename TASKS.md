# TASKS.md - Active Task Tracker for KPN Box 12 API Library Planning & Verification

## Current Objective
Read and synthesize the Home Assistant API Library documentation (`https://contributors.home-assistant.io/core/integrations/api-library/` and all links/sublinks), apply `/python-patterns`, `/python-testing`, and `/error-handling` skills, iterate over the live KPN Box 12 JSON-RPC interface where needed, update repository documentation on the fly, and produce a comprehensive implementation plan for the standalone async Python library (`aiokpnbox`).

---

## Completed Tasks (Current Goal)

- [x] **Task 1: Fetch & Analyze Home Assistant API Library Documentation (Primary + Links + Sublinks)**
  - [x] Fetch and parse `https://contributors.home-assistant.io/core/integrations/api-library/`
  - [x] Extract all internal (`contributors.home-assistant.io` / `developers.home-assistant.io`) and external links from the page
  - [x] Fetch and read all linked pages and their relevant sublinks (Integration Quality Scale Bronze/Silver/Gold/Platinum, async/aiohttp guidelines, config flow, coordinator, exceptions, typing, licensing, PyPI publishing, Home Assistant library examples)
  - [x] Document all mandatory and recommended requirements for a Home Assistant integration API library

- [x] **Task 2: Audit & Iterate on KPN Box 12 JSON-RPC Interface for Library Needs**
  - [x] Check existing dumps (`dumps/`), schemas (`schemas/`), and docs (`docs/01..06`) for any gaps required by a production Home Assistant API library
  - [x] Verify JSON-RPC response envelopes, error codes, session timeout behavior, batch/concurrent call behavior over HTTP keep-alive, `GET /ws/<path>` vs `POST /ws`, and `SSW:execAPI` extender proxy responses
  - [x] Probe live hardware (`192.168.2.254`) safely using `KPNBoxClient` (`with KPNBoxClient(...) as client:` to guarantee `X-Sah-Logout`) for any missing edge cases or method signatures
  - [x] Update `docs/` and `dumps/` on the fly with new findings

- [x] **Task 3: Design the Python Library Architecture (`python-patterns` & `error-handling`)**
  - [x] Define package naming (`aiokpnbox`), repository structure (`src/` layout, `pyproject.toml`, `py.typed`), and Python 3.12+ / 3.13+ compatibility
  - [x] Design async HTTP transport using `aiohttp.ClientSession` (supporting externally injected websession per Home Assistant rules as well as raw-IP `Set-Cookie` extraction)
  - [x] Design the Two-Tier Hybrid Polling & Session Lifecycle manager (Tier 1 unauthenticated calls + Tier 2 short-lived authenticated batch context with guaranteed `X-Sah-Logout`)
  - [x] Design typed data models (`@dataclass(frozen=True, slots=True, kw_only=True)`) for Gateway Info, WAN Status, Memory Status, Network Interface Stats, LAN/Wi-Fi Devices, DHCP Leases, Wi-Fi/Guest Config, Firewall/DMZ/UPnP/Port Forwarding, SuperWifi Extender, LEDs, and VoIP Call Logs
  - [x] Design custom exception hierarchy (`KPNBoxError`, `KPNBoxConnectionError`, `KPNBoxTimeoutError`, `KPNBoxAuthenticationError`, `KPNBoxSessionExpiredError`, `KPNBoxPermissionError`, `KPNBoxValidationError`, `KPNBoxObjectNotFoundError`, `KPNBoxRPCError`, `KPNBoxParseError`) mapped to Home Assistant's `ConfigEntryNotReady`, `ConfigEntryAuthFailed`, `UpdateFailed`, `HomeAssistantError`, and `ServiceValidationError`

- [x] **Task 4: Design the Testing & Quality Assurance Strategy (`python-testing`)**
  - [x] Define TDD workflow, `pytest`, `pytest-asyncio`, `aioresponses`, `syrupy` snapshot testing, and `pytest-cov` (95%+ overall coverage, 100% critical-path coverage)
  - [x] Plan fixture architecture sanitizing real hardware dumps from `dumps/unauthenticated/` and `dumps/authenticated/`
  - [x] Plan unit tests, 4-envelope normalization tests, error/exception parametrization tests, session-safety (`X-Sah-Logout`) guarantee tests, and optional live hardware contract tests
  - [x] Define static analysis & CI pipeline (`ruff`, `mypy --strict`, GitHub Actions, PyPI Trusted Publisher)

- [x] **Task 5: Write Comprehensive Library Plan & Update Documentation**
  - [x] Create [`docs/07-homeassistant-api-library-plan.md`](./docs/07-homeassistant-api-library-plan.md) with the complete, actionable specification and phased implementation roadmap
  - [x] Update [`docs/01-architecture-and-transport.md`](./docs/01-architecture-and-transport.md), [`docs/05-superwifi-extender-proxy-api.md`](./docs/05-superwifi-extender-proxy-api.md), [`docs/06-homeassistant-integration-blueprint.md`](./docs/06-homeassistant-integration-blueprint.md), [`AGENTS.md`](./AGENTS.md), and [`README.md`](./README.md)
  - [x] Log all completed tasks in [`BACKLOG.md`](./BACKLOG.md)

---

## Upcoming Implementation Tasks (Next Phase: Library Execution)

- [ ] **Phase 1**: Scaffold `src/aiokpnbox/` (`pyproject.toml`, `py.typed`, `const.py`, `exceptions.py`, `auth.py`) and write `tests/test_exceptions.py`, `tests/test_envelopes.py`, and `tests/test_auth.py`.
- [ ] **Phase 2**: Create sanitized fixtures in `tests/fixtures/` and implement frozen dataclass models in `src/aiokpnbox/models/` with `tests/test_models.py`.
- [ ] **Phase 3**: Implement `KPNBoxClient` (`src/aiokpnbox/client.py`) and `redact_sensitive_data` (`src/aiokpnbox/diagnostics.py`) with `tests/test_client_tier1.py`, `tests/test_client_tier2.py`, `tests/test_client_controls.py`, and `tests/test_diagnostics.py`.
- [ ] **Phase 4**: Verify `ruff`, `mypy --strict`, `pytest --cov=aiokpnbox` (`>= 95%`), and live hardware contract tests against `http://192.168.2.254`.
