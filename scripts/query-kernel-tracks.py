#!/usr/bin/env python3
"""Read upstream kernel release metadata without changing the installed kernel."""

from __future__ import annotations

import argparse
import datetime as dt
import json
import re
import sys
import urllib.request
from pathlib import Path
from typing import Any

SOURCE = "https://www.kernel.org/releases.json"
VERSION_RE = re.compile(r"^[0-9]+\.[0-9]+(?:\.[0-9]+)?(?:-rc[0-9]+)?$")


def version_or_none(value: Any) -> str | None:
    if not isinstance(value, str) or not VERSION_RE.fullmatch(value):
        return None
    return value


def make_report(document: dict[str, Any], checked_at: str) -> dict[str, Any]:
    releases = document.get("releases")
    if not isinstance(releases, list):
        raise ValueError("kernel.org response has no releases array")

    mainline = next(
        (item for item in releases if isinstance(item, dict) and item.get("moniker") == "mainline"),
        None,
    )
    latest_stable_raw = document.get("latest_stable", {})
    latest_stable = version_or_none(
        latest_stable_raw.get("version") if isinstance(latest_stable_raw, dict) else None
    )
    if latest_stable is None:
        raise ValueError("kernel.org response has no valid latest_stable version")

    stable_releases: list[dict[str, str]] = []
    longterm_releases: list[dict[str, str]] = []
    for item in releases:
        if not isinstance(item, dict) or item.get("iseol") is True:
            continue
        version = version_or_none(item.get("version"))
        if version is None:
            continue
        moniker = item.get("moniker")
        released = item.get("released")
        release_date = released.get("isodate") if isinstance(released, dict) else None
        record = {"version": version, "released": release_date or "unknown"}
        if moniker == "stable":
            stable_releases.append(record)
        elif moniker == "longterm":
            longterm_releases.append(record)

    mainline_version = version_or_none(mainline.get("version")) if isinstance(mainline, dict) else None
    if not longterm_releases:
        raise ValueError("kernel.org returned no active longterm releases")

    return {
        "schema_version": 1,
        "project": "olfoxOS",
        "source": SOURCE,
        "checked_utc": checked_at,
        "upstream": {
            "latest_stable": latest_stable,
            "mainline_candidate": mainline_version,
            "active_stable_releases": stable_releases,
            "active_longterm_releases": longterm_releases,
        },
        "policy": {
            "auto_install": False,
            "stable_requires_hardware_qualification": True,
            "keep_known_good_kernel": True,
            "note": "This file reports upstream releases only. It never selects or installs a kernel.",
        },
    }


def load_document(input_path: str | None) -> dict[str, Any]:
    if input_path:
        with Path(input_path).open("r", encoding="utf-8") as handle:
            value = json.load(handle)
    else:
        request = urllib.request.Request(
            SOURCE,
            headers={"User-Agent": "olfoxOS-kernel-track-report/1.5"},
        )
        with urllib.request.urlopen(request, timeout=15) as response:
            if response.status != 200:
                raise RuntimeError(f"kernel.org returned HTTP {response.status}")
            value = json.loads(response.read(2 * 1024 * 1024 + 1))
    if not isinstance(value, dict):
        raise ValueError("kernel.org response must be a JSON object")
    return value


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", required=True, help="write report JSON to this path")
    parser.add_argument("--input", help="read a saved kernel.org JSON response instead of using the network")
    args = parser.parse_args()

    checked_at = dt.datetime.now(dt.timezone.utc).replace(microsecond=0).isoformat()
    output = Path(args.output)
    try:
        document = load_document(args.input)
        report = make_report(document, checked_at)
        output.parent.mkdir(parents=True, exist_ok=True)
        temporary = output.with_name(output.name + ".tmp")
        temporary.write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
        temporary.replace(output)
    except (OSError, ValueError, RuntimeError, json.JSONDecodeError) as exc:
        print(f"kernel-track-report: {exc}", file=sys.stderr)
        return 1

    print(f"Kernel metadata written to {output}")
    print(f"Latest upstream stable: {report['upstream']['latest_stable']}")
    print(f"Mainline candidate: {report['upstream']['mainline_candidate'] or 'not published'}")
    print(f"Active LTS tracks: {len(report['upstream']['active_longterm_releases'])}")
    print("No kernel was installed or selected.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
