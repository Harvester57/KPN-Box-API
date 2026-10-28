#!/usr/bin/env python3
"""
Reusable SoftAtHome prplOS / sah-ws-4 JSON-RPC & PCB Introspection Client
for the KPN Box 12 (Sagemcom F5359s, Firmware V12.C.26.04.02).

Supports:
- Unauthenticated JSON-RPC and PCB introspection calls
- Authenticated sessions with automatic `X-Sah-Logout` context release
- Recursive PCB data-model introspection (`GET /ws/<ObjectPath>`)
- Proxied JSON-RPC calls to paired KPN SuperWifi extenders (`Devices.Device.<MAC>.SSW:execAPI`)
"""

import json
import os
import urllib.error
import urllib.request
from typing import Any, Optional


class KPNBoxClient:
    """Client for the SoftAtHome sah-ws-4 JSON-RPC and PCB introspection API."""

    def __init__(
        self,
        host: str = "http://192.168.2.254",
        username: str = "admin",
        password: Optional[str] = None,
        application_name: str = "webui",
        timeout: float = 10.0,
    ) -> None:
        self.host = host.rstrip("/")
        self.ws_url = f"{self.host}/ws"
        self.username = username
        self.password = password if password is not None else os.environ.get("KPN_PASSWORD", "")
        self.application_name = application_name
        self.timeout = timeout

        self.context_id: Optional[str] = None
        self.cookie: Optional[str] = None
        self.groups: Optional[str] = None
        self.etag: Optional[str] = None

    def __enter__(self) -> "KPNBoxClient":
        if self.password:
            self.login()
        return self

    def __exit__(self, exc_type: Any, exc_val: Any, exc_tb: Any) -> None:
        if self.context_id:
            try:
                self.logout()
            except Exception:
                pass

    def _raw_request(
        self,
        url: str,
        method: str = "POST",
        payload: Optional[dict[str, Any]] = None,
        headers: Optional[dict[str, str]] = None,
    ) -> tuple[int, dict[str, str], str]:
        data = json.dumps(payload).encode("utf-8") if payload is not None else None
        req_headers = dict(headers or {})
        req = urllib.request.Request(url, data=data, headers=req_headers, method=method)
        try:
            with urllib.request.urlopen(req, timeout=self.timeout) as resp:
                resp_headers = {k.lower(): v for k, v in resp.headers.items()}
                body = resp.read().decode("utf-8", errors="replace")
                return resp.status, resp_headers, body
        except urllib.error.HTTPError as err:
            resp_headers = {k.lower(): v for k, v in err.headers.items()}
            body = err.read().decode("utf-8", errors="replace")
            return err.code, resp_headers, body
        except Exception as exc:
            return -1, {}, str(exc)

    def _auth_headers(self, content_type: str = "application/x-sah-ws-4-call+json") -> dict[str, str]:
        headers = {"Content-Type": content_type}
        if self.context_id:
            headers["Authorization"] = f"X-Sah {self.context_id}"
            headers["X-Context"] = self.context_id
        if self.cookie:
            headers["Cookie"] = self.cookie
        return headers

    def login(self) -> dict[str, Any]:
        """Authenticate via sah.Device.Information:createContext (`X-Sah-Login`)."""
        payload = {
            "service": "sah.Device.Information",
            "method": "createContext",
            "parameters": {
                "applicationName": self.application_name,
                "username": self.username,
                "password": self.password,
            },
        }
        headers = {
            "Content-Type": "application/x-sah-ws-4-call+js",
            "Authorization": "X-Sah-Login",
        }
        status, resp_headers, body = self._raw_request(self.ws_url, "POST", payload, headers)
        if status != 200:
            raise RuntimeError(f"Login failed with HTTP {status}: {body}")

        parsed = json.loads(body)
        data = parsed.get("data", {})
        if not isinstance(data, dict) or "contextID" not in data:
            raise RuntimeError(f"Login failed, no contextID returned: {parsed}")

        self.context_id = data["contextID"]
        self.groups = data.get("groups", "")
        self.etag = resp_headers.get("etag")
        set_cookie = resp_headers.get("set-cookie", "")
        if set_cookie:
            self.cookie = set_cookie.split(";")[0]
        return parsed

    def logout(self) -> dict[str, Any]:
        """Release the active session context via `X-Sah-Logout <contextID>`."""
        if not self.context_id:
            return {"status": 0, "note": "not_logged_in"}
        payload = {
            "service": "sah.Device.Information",
            "method": "releaseContext",
            "parameters": {"applicationName": self.application_name},
        }
        headers = self._auth_headers()
        headers["Authorization"] = f"X-Sah-Logout {self.context_id}"
        status, _, body = self._raw_request(self.ws_url, "POST", payload, headers)
        self.context_id = None
        self.cookie = None
        try:
            return json.loads(body)
        except Exception:
            return {"http_status": status, "raw": body}

    def call(
        self,
        service: str,
        method: str = "get",
        parameters: Any = None,
        authenticated: bool = True,
        extra_headers: Optional[dict[str, str]] = None,
    ) -> dict[str, Any]:
        """Invoke a sysbus JSON-RPC method (`POST /ws`)."""
        payload = {
            "service": service,
            "method": method,
            "parameters": {} if parameters is None else parameters,
        }
        if authenticated and self.context_id:
            headers = self._auth_headers()
        else:
            headers = {"Content-Type": "application/x-sah-ws-4-call+json"}
        if extra_headers:
            headers.update(extra_headers)

        status, resp_headers, body = self._raw_request(self.ws_url, "POST", payload, headers)
        try:
            parsed = json.loads(body)
        except Exception:
            parsed = {"_non_json_body": body}
        return {
            "http_status": status,
            "response": parsed,
        }

    def introspect(self, object_path: str, authenticated: bool = True) -> dict[str, Any]:
        """
        Query the recursive PCB data-model schema and live values via `GET /ws/<path>`.
        Handles mod_sah_ws streaming error fragments (`,"errors":[...]`).
        """
        url_path = object_path.strip(".").replace(".", "/")
        url = f"{self.ws_url}/{url_path}"
        headers = self._auth_headers() if (authenticated and self.context_id) else {}
        status, _, body = self._raw_request(url, "GET", None, headers)
        stripped = body.strip()
        if stripped.startswith(","):
            stripped = "{" + stripped.lstrip(",") + "}"
        try:
            parsed = json.loads(stripped)
        except Exception:
            parsed = {"_raw_body": body}
        return {
            "http_status": status,
            "response": parsed,
        }

    def call_extender(
        self,
        extender_mac: str,
        service: str,
        method: str = "get",
        parameters: Any = None,
    ) -> dict[str, Any]:
        """Proxy a sysbus JSON-RPC call to a paired KPN SuperWifi extender via SSW.execAPI."""
        return self.call(
            service=f"Devices.Device.{extender_mac}.SSW",
            method="execAPI",
            parameters={
                "service": service,
                "method": method,
                "parameters": {} if parameters is None else parameters,
            },
            authenticated=True,
        )
