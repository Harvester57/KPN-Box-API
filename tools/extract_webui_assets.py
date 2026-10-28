#!/usr/bin/env python3
"""
Download all KPN Box 12 Ensemble WebUI assets (screens, widgets, scripts,
translations, configs) and programmatically extract the complete WebUI API
catalog, inputs, payloads, and response/error handlers.
"""

import json
import os
import re
import urllib.parse
import urllib.request
from pathlib import Path

import yaml

BASE_URL = os.environ.get("KPN_BASE_URL", "http://192.168.2.254")
REPO_ROOT = Path(__file__).resolve().parent.parent
RAW_WEBUI_DIR = REPO_ROOT / "raw-webui"
SCHEMAS_DIR = REPO_ROOT / "schemas"


def fetch_bytes(rel_path: str) -> tuple[bytes, dict]:
    """Fetch a relative path from the KPN Box 12 HTTP server, handling URL encoding quirks."""
    candidates = [
        rel_path,
        rel_path.replace("%2520", "%20"),
        urllib.parse.quote(urllib.parse.unquote(urllib.parse.unquote(rel_path))),
    ]
    last_err = None
    for cand in candidates:
        url = f"{BASE_URL}/{cand.lstrip('/')}"
        try:
            req = urllib.request.Request(url, method="GET")
            with urllib.request.urlopen(req, timeout=10) as resp:
                return resp.read(), dict(resp.headers)
        except Exception as exc:
            last_err = exc
    raise RuntimeError(f"Failed to fetch {rel_path}: {last_err}")


def should_download(key: str) -> bool:
    """Select all KPN WebUI source/config/script/YAML/translation files."""
    if key in (
        "index.html",
        "version.json",
        "manifest.json",
        "flutter_bootstrap.js",
        "flutter.js",
        "css/style.css",
        "js/automation.js",
        "js/export-data.js",
        "js/exporting.js",
        "assets/AssetManifest.json",
        "assets/FontManifest.json",
    ):
        return True
    if key.startswith("assets/ensemble/"):
        if key.endswith((".ttf", ".otf", ".png", ".jpg", ".jpeg", ".gif", ".svg", ".ico")):
            return False
        return True
    return False


def clean_local_path(key: str) -> Path:
    unquoted = urllib.parse.unquote(urllib.parse.unquote(key)).lstrip("/")
    if not unquoted:
        unquoted = "root_index.html"
    return RAW_WEBUI_DIR / unquoted


def extract_api_from_yaml(yaml_path: Path, rel_name: str) -> dict:
    text = yaml_path.read_text(encoding="utf-8", errors="replace")
    try:
        data = yaml.safe_load(text)
    except Exception as exc:
        return {"screen": rel_name, "parse_error": str(exc), "apis": {}}

    if not isinstance(data, dict):
        return {"screen": rel_name, "apis": {}}

    api_section = data.get("API", {})
    if not isinstance(api_section, dict):
        api_section = {}

    parsed_apis = {}
    for api_name, api_def in api_section.items():
        if not isinstance(api_def, dict):
            continue
        body = api_def.get("body")
        service = None
        method = None
        parameters = None
        if isinstance(body, dict):
            service = body.get("service")
            method = body.get("method")
            parameters = body.get("parameters")
        elif isinstance(body, str):
            # Sometimes body is a template or raw JSON string
            m_srv = re.search(r'"?service"?\s*:\s*"?([^",\n}]+)"?', body)
            m_mth = re.search(r'"?method"?\s*:\s*"?([^",\n}]+)"?', body)
            if m_srv:
                service = m_srv.group(1).strip()
            if m_mth:
                method = m_mth.group(1).strip()
            parameters = body

        headers = api_def.get("headers", {})
        requires_auth = False
        is_login = False
        if isinstance(headers, dict):
            auth_val = str(headers.get("Authorization", ""))
            x_ctx = str(headers.get("X-Context", ""))
            if "X-Sah-Login" in auth_val:
                is_login = True
            elif "contextId" in auth_val or "contextId" in x_ctx:
                requires_auth = True

        parsed_apis[api_name] = {
            "uri": api_def.get("uri"),
            "http_method": api_def.get("method", "POST"),
            "inputs": api_def.get("inputs", []),
            "headers": headers,
            "is_login_endpoint": is_login,
            "requires_auth_header": requires_auth,
            "sysbus_service": service,
            "sysbus_method": method,
            "sysbus_parameters": parameters,
            "onResponse": api_def.get("onResponse"),
            "onError": api_def.get("onError"),
        }

    # Also search inline executeCode blocks for any dynamic invokeAPI or service references
    inline_services = sorted(
        set(re.findall(r'["\']service["\']\s*:\s*["\']([^"\']+)["\']', text))
    )
    inline_methods = sorted(
        set(re.findall(r'["\']method["\']\s*:\s*["\']([^"\']+)["\']', text))
    )

    return {
        "screen": rel_name,
        "imports": data.get("Import", []),
        "api_count": len(parsed_apis),
        "apis": parsed_apis,
        "inline_services_referenced": inline_services,
        "inline_methods_referenced": inline_methods,
    }


def main() -> None:
    RAW_WEBUI_DIR.mkdir(parents=True, exist_ok=True)
    SCHEMAS_DIR.mkdir(parents=True, exist_ok=True)

    sw_bytes, sw_headers = fetch_bytes("flutter_service_worker.js")
    (RAW_WEBUI_DIR / "flutter_service_worker.js").write_bytes(sw_bytes)
    sw_text = sw_bytes.decode("utf-8", errors="replace")

    m = re.search(r"const RESOURCES = (\{.*?\});", sw_text, re.S)
    if not m:
        raise RuntimeError("Could not locate RESOURCES in flutter_service_worker.js")
    resources = json.loads(m.group(1))

    manifest_out = {
        "base_url": BASE_URL,
        "http_response_headers": sw_headers,
        "total_resource_count": len(resources),
        "resources": resources,
    }
    (SCHEMAS_DIR / "webui-resources-manifest.json").write_text(
        json.dumps(manifest_out, indent=2), encoding="utf-8"
    )
    print(f"[+] Saved webui-resources-manifest.json ({len(resources)} resources)")

    downloaded = []
    for key in sorted(resources.keys()):
        if not should_download(key):
            continue
        dest = clean_local_path(key)
        dest.parent.mkdir(parents=True, exist_ok=True)
        content, _ = fetch_bytes(key)
        dest.write_bytes(content)
        downloaded.append(str(dest.relative_to(RAW_WEBUI_DIR)))

    print(f"[+] Downloaded {len(downloaded)} WebUI source/config/YAML/JS files into raw-webui/")

    screens_dir = RAW_WEBUI_DIR / "assets/ensemble/apps/kpnApp/screens"
    widgets_dir = RAW_WEBUI_DIR / "assets/ensemble/apps/kpnApp/widgets"

    catalog = {
        "screens": {},
        "widgets": {},
        "unique_services": {},
        "total_api_definitions": 0,
    }

    for folder, section_key in ((screens_dir, "screens"), (widgets_dir, "widgets")):
        if not folder.exists():
            continue
        for yml in sorted(folder.glob("*.yaml")):
            info = extract_api_from_yaml(yml, yml.name)
            catalog[section_key][yml.name] = info
            catalog["total_api_definitions"] += info.get("api_count", 0)
            for api_name, api_obj in info.get("apis", {}).items():
                srv = api_obj.get("sysbus_service") or "<dynamic>"
                mth = api_obj.get("sysbus_method") or "<dynamic>"
                catalog["unique_services"].setdefault(srv, {"methods": {}, "screens": []})
                if yml.name not in catalog["unique_services"][srv]["screens"]:
                    catalog["unique_services"][srv]["screens"].append(yml.name)
                catalog["unique_services"][srv]["methods"].setdefault(mth, []).append(
                    {
                        "screen": yml.name,
                        "api_name": api_name,
                        "requires_auth_header": api_obj.get("requires_auth_header"),
                        "is_login_endpoint": api_obj.get("is_login_endpoint"),
                        "inputs": api_obj.get("inputs"),
                        "parameters": api_obj.get("sysbus_parameters"),
                    }
                )

    (SCHEMAS_DIR / "webui-api-catalog.json").write_text(
        json.dumps(catalog, indent=2), encoding="utf-8"
    )
    print(
        f"[+] Extracted {catalog['total_api_definitions']} API definitions across "
        f"{len(catalog['unique_services'])} unique sysbus services into schemas/webui-api-catalog.json"
    )


if __name__ == "__main__":
    main()
