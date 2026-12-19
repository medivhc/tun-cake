#!/usr/bin/env python3
"""V05-08 (P80/P81/P82/P83) Windows/Android platform closure evidence helper.

This helper never marks W7/A9/A10 PASS on its own. It has five modes:

  preflight [--json PATH]
      Inspect the current host/device and report whether target-machine
      evidence can be collected. Even when all prerequisites are present the
      status is READY, never PASS: only validated raw target-machine logs can
      upgrade the repository status.

  emit --id ID --output FILE ...
      Build a tun-cake.v05-platform-evidence/v1 bundle from explicit machine,
      artifact, command and raw-log inputs. The target-machine runners use
      this on PASS; validate still decides whether the bundle is complete.

  validate --file FILE [--allow-synthetic]
      Validate one target-machine evidence bundle (JSON) for W7 (Windows
      Wintun), A9 (Android performance/Doze) or A10 (Android arm64 device).
      A PASS bundle must carry machine, artifact (0.5.0 + SHA-256), command,
      timestamp and the required raw log tokens. Synthetic bundles are
      rejected unless --allow-synthetic is given explicitly.

  report [--bundle FILE ...] [--directory DIR] [--json PATH] [--markdown PATH]
         [--allow-synthetic]
      Validate a set of bundles and aggregate them into a closure report
      (tun-cake.v05-platform-evidence-report/v1). The report keeps the
      repository platform_status fixed at W7=BLOCKED/A9=NOT RUN/A10=BLOCKED
      and upgrades_status=false; evidence_status only shows which supplied
      bundles validated as PASS and closure_ready requires all three IDs.
      Backfilling the coverage ledger remains a manual, reviewed step.

  backfill --report REPORT.json [--json PATH] [--markdown PATH]
      Turn an existing tun-cake.v05-platform-evidence-report/v1 report into a
      review packet (tun-cake.v05-platform-evidence-backfill/v1). The packet
      lists per-ID evidence status, bundle paths and file hashes, and a manual
      checklist. It never edits the coverage ledger or platform matrix,
      keeps platform_status fixed at the baseline and sets applied=false and
      upgrades_status=false. It returns 0 only when the source report is
      closure_ready without errors; otherwise it still writes an INCOMPLETE
      packet for review and returns 1.

Exit codes: 0 = ok (preflight ran, bundle emitted, bundle valid, report or
ready-for-review backfill packet generated), 1 = validation/closure error,
2 = usage/IO error.
"""
from __future__ import annotations

import argparse
import datetime as _dt
import hashlib
import json
import os
import platform
import re
import shutil
import subprocess
import sys
from pathlib import Path

SCHEMA = "tun-cake.v05-platform-evidence/v1"
SCHEMA_REPORT = "tun-cake.v05-platform-evidence-report/v1"
SCHEMA_BACKFILL = "tun-cake.v05-platform-evidence-backfill/v1"
IDS = ("W7", "A9", "A10")
BASELINE_STATUS = {"W7": "BLOCKED", "A9": "NOT RUN", "A10": "BLOCKED"}
NON_PASS = {"BLOCKED", "NOT RUN", "NOT_RUN", "READY"}
REQUIRED_VERSION = "0.5.0"
SHA256_RE = re.compile(r"^[0-9a-f]{64}$")
ISO_DATE_RE = re.compile(r"^\d{4}-\d{2}-\d{2}([T ][0-9:.+-Z]+)?$")


def _run(cmd: list[str], timeout: int = 10) -> tuple[int, str]:
    try:
        proc = subprocess.run(
            cmd, capture_output=True, text=True, timeout=timeout, check=False
        )
    except (OSError, subprocess.SubprocessError):
        return 1, ""
    return proc.returncode, (proc.stdout or "").strip()


def _android_device() -> dict:
    adb = os.environ.get("ADB") or shutil.which("adb") or "adb"
    if not shutil.which(adb) and not Path(adb).exists():
        return {"available": False, "reason": "adb not found"}
    serial = os.environ.get("ANDROID_SERIAL", "")
    base = [adb]
    if serial:
        base += ["-s", serial]
    code, out = _run(base + ["get-state"])
    if code != 0 or out.strip() != "device":
        # Fall back to the first attached device when ANDROID_SERIAL is unset.
        code, out = _run([adb, "devices"])
        devices = []
        for line in out.splitlines()[1:]:
            parts = line.split()
            if len(parts) >= 2 and parts[1] == "device":
                devices.append(parts[0])
        if not devices:
            return {"available": False, "reason": "no attached adb device"}
        serial = serial or devices[0]
        base = [adb, "-s", serial]
    _, abi = _run(base + ["shell", "getprop", "ro.product.cpu.abi"])
    _, model = _run(base + ["shell", "getprop", "ro.product.model"])
    _, release = _run(base + ["shell", "getprop", "ro.build.version.release"])
    _, sdk = _run(base + ["shell", "getprop", "ro.build.version.sdk"])
    return {
        "available": True,
        "serial": serial,
        "abi": abi.strip(),
        "model": model.strip(),
        "os": f"Android {release.strip()} (SDK {sdk.strip()})",
    }


def cmd_preflight(args: argparse.Namespace) -> int:
    system = platform.system()
    is_windows = system == "Windows"
    is_admin = False
    if is_windows:
        try:
            import ctypes  # type: ignore

            is_admin = bool(ctypes.windll.shell32.IsUserAnAdmin())  # type: ignore[attr-defined]
        except Exception:
            is_admin = False
    wintun = os.environ.get("WINTUN_DLL") or str(
        Path(__file__).resolve().parent.parent / "wintun.dll"
    )
    wintun_present = Path(wintun).is_file()

    w7_reasons: list[str] = []
    if not is_windows:
        w7_reasons.append(f"host OS is {system}, need Windows 10/11 x64")
    if is_windows and not is_admin:
        w7_reasons.append("PowerShell is not elevated")
    if is_windows and not wintun_present:
        w7_reasons.append(f"wintun.dll not found at {wintun}")
    w7_status = "READY" if not w7_reasons else "BLOCKED"

    device = _android_device()
    a10_reasons: list[str] = []
    a9_reasons: list[str] = []
    if not device.get("available"):
        a10_reasons.append(device.get("reason", "no adb device"))
        a9_reasons.append(device.get("reason", "no adb device"))
    else:
        abi = device.get("abi", "")
        if abi != "arm64-v8a":
            msg = f"attached device ABI is {abi or 'unknown'}, need arm64-v8a"
            a10_reasons.append(msg)
            a9_reasons.append(msg)
        if abi == "arm64-v8a":
            # A10 also needs a human-granted VPN permission dialog; the
            # preflight can only say the device is ready to receive the run.
            pass
    a10_status = "READY" if not a10_reasons else "BLOCKED"
    a9_status = "READY" if not a9_reasons else "NOT RUN"

    report = {
        "schema": SCHEMA,
        "generated_at": _dt.datetime.now(_dt.timezone.utc).strftime(
            "%Y-%m-%dT%H:%M:%SZ"
        ),
        "host": {
            "system": system,
            "arch": platform.machine(),
            "is_windows": is_windows,
            "elevated": is_admin,
            "wintun_dll": wintun_present,
            "adb_available": bool(device.get("available")),
        },
        "platform_status": dict(BASELINE_STATUS),
        "upgrades_status": False,
        "preflight": {
            "W7": {"status": w7_status, "reasons": w7_reasons},
            "A9": {"status": a9_status, "reasons": a9_reasons},
            "A10": {"status": a10_status, "reasons": a10_reasons},
        },
        "note": (
            "preflight only reports READY/BLOCKED/NOT RUN; only target-machine "
            "evidence bundles validated by 'validate' may upgrade W7/A9/A10 to PASS"
        ),
    }
    if device.get("available"):
        report["device"] = device

    path = args.json
    if path:
        Path(path).parent.mkdir(parents=True, exist_ok=True)
        Path(path).write_text(json.dumps(report, indent=2, ensure_ascii=False) + "\n")
    print(f"v05-evidence: host={system}/{platform.machine()}")
    for pid in IDS:
        item = report["preflight"][pid]
        detail = "; ".join(item["reasons"]) if item["reasons"] else "prerequisites present"
        print(f"v05-evidence: {pid} preflight={item['status']} ({detail})")
    print("v05-evidence: repository status W7=BLOCKED A9=NOT RUN A10=BLOCKED (no upgrade)")
    if path:
        print(f"v05-evidence: report={path}")
    return 0


def _as_text(value) -> str:
    if isinstance(value, str):
        return value
    if isinstance(value, list):
        return "\n".join(str(v) for v in value)
    return ""


def _require(cond: bool, errors: list[str], msg: str) -> None:
    if not cond:
        errors.append(msg)


def validate_bundle(bundle: dict, allow_synthetic: bool) -> tuple[bool, list[str]]:
    errors: list[str] = []
    bundle_id = str(bundle.get("id", "")).upper()
    status = str(bundle.get("status", "")).upper().replace("_", " ")
    if bundle_id not in IDS:
        errors.append(f"id must be one of {', '.join(IDS)}")
    if not status:
        errors.append("status is required")
        return False, errors
    if status in NON_PASS:
        return True, [
            f"{bundle_id} status is {status}; bundle is informational and does not upgrade platform status"
        ]
    if status != "PASS":
        errors.append(f"status {status!r} must be PASS, BLOCKED, NOT RUN or READY")
        return False, errors

    if bundle.get("synthetic") is True and not allow_synthetic:
        errors.append(
            "synthetic evidence cannot be marked PASS without --allow-synthetic"
        )

    machine = bundle.get("machine")
    artifact = bundle.get("artifact")
    if not isinstance(machine, dict):
        errors.append("machine object is required")
        machine = {}
    if not isinstance(artifact, dict):
        errors.append("artifact object is required")
        artifact = {}

    _require(
        bool(str(machine.get("model", "")).strip()), errors, "machine.model is required"
    )
    _require(
        bool(str(machine.get("os", "")).strip()), errors, "machine.os is required"
    )
    _require(
        bool(str(machine.get("arch", "")).strip()), errors, "machine.arch is required"
    )
    _require(
        bool(str(artifact.get("name", "")).strip()), errors, "artifact.name is required"
    )
    _require(
        str(artifact.get("version", "")) == REQUIRED_VERSION,
        errors,
        f"artifact.version must be {REQUIRED_VERSION}",
    )
    sha = str(artifact.get("sha256", "")).lower()
    _require(
        bool(SHA256_RE.match(sha)),
        errors,
        "artifact.sha256 must be a 64-char lowercase hex digest",
    )
    _require(
        bool(str(bundle.get("command", "")).strip()), errors, "command is required"
    )
    executed_at = str(bundle.get("executed_at", ""))
    _require(
        bool(ISO_DATE_RE.match(executed_at)),
        errors,
        "executed_at must be an ISO date/timestamp",
    )

    raw = _as_text(bundle.get("raw_log"))
    _require(bool(raw.strip()), errors, "raw_log must contain the target-machine logs")
    low = raw.lower()

    def need_token(token: str, label: str | None = None) -> None:
        _require(token.lower() in low, errors, f"raw_log is missing {label or token!r}")

    if bundle_id == "W7":
        _require(
            "windows" in str(machine.get("os", "")).lower(),
            errors,
            "W7 machine.os must identify Windows",
        )
        _require(
            str(machine.get("arch", "")).lower() in {"amd64", "x86_64", "x64"},
            errors,
            "W7 machine.arch must be amd64/x64",
        )
        for token in ("e2e-windows: pass", "adapter=", "packets=", "mtu="):
            need_token(token)
        _require(
            "wintun" in low and ("wintun.dll" in low or "wintun" in low),
            errors,
            "W7 raw_log is missing Wintun evidence",
        )
        _require(
            "tun_cake_packets_total" in low or "packets=" in low,
            errors,
            "W7 raw_log is missing packet counter evidence",
        )
    elif bundle_id == "A10":
        _require(
            "android" in str(machine.get("os", "")).lower(),
            errors,
            "A10 machine.os must identify Android",
        )
        abi = str(machine.get("abi", "") or machine.get("arch", "")).lower()
        _require(
            "arm64" in abi or "aarch64" in abi,
            errors,
            "A10 machine.abi/arch must be arm64",
        )
        for token in (
            "pass start",
            "pass tunnel",
            "pass traffic",
            "rebuilt engine around fd=",
            "stopped engine running=false",
        ):
            need_token(token)
        _require(
            "forwarded=true" in low,
            errors,
            "A10 raw_log is missing forwarded=true evidence",
        )
    elif bundle_id == "A9":
        _require(
            "android" in str(machine.get("os", "")).lower(),
            errors,
            "A9 machine.os must identify Android",
        )
        abi = str(machine.get("abi", "") or machine.get("arch", "")).lower()
        _require(
            "arm64" in abi or "aarch64" in abi,
            errors,
            "A9 machine.abi/arch must be arm64",
        )
        for token in ("taskset", "perfetto", "doze", "p50", "p99"):
            need_token(token)

    return (not errors), errors


def cmd_emit(args: argparse.Namespace) -> int:
    machine: dict[str, str] = {}
    for field in ("model", "os", "arch", "abi"):
        value = getattr(args, f"machine_{field}", "")
        if value:
            machine[field] = value
    artifact = {
        "name": args.artifact_name,
        "version": args.artifact_version,
        "sha256": args.artifact_sha256,
    }
    raw_log: list[str] = list(args.raw_log or [])
    if args.raw_log_file:
        try:
            raw_log.append(Path(args.raw_log_file).read_text())
        except OSError as exc:
            print(
                f"v05-evidence: ERROR: cannot read raw log {args.raw_log_file}: {exc}",
                file=sys.stderr,
            )
            return 2
    executed_at = args.executed_at or _dt.datetime.now(_dt.timezone.utc).strftime(
        "%Y-%m-%dT%H:%M:%SZ"
    )
    bundle = {
        "id": args.id.upper(),
        "status": args.status.upper().replace("_", " "),
        "synthetic": bool(args.synthetic),
        "machine": machine,
        "artifact": artifact,
        "command": args.command,
        "executed_at": executed_at,
        "raw_log": raw_log,
    }
    path = Path(args.output)
    try:
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(json.dumps(bundle, indent=2, ensure_ascii=False) + "\n")
    except OSError as exc:
        print(f"v05-evidence: ERROR: cannot write bundle {path}: {exc}", file=sys.stderr)
        return 2
    print(
        f"v05-evidence: emitted {bundle['id']} {bundle['status']} bundle={path} "
        "(run validate before upgrading platform status)"
    )
    return 0


def cmd_validate(args: argparse.Namespace) -> int:
    path = Path(args.file)
    try:
        bundle = json.loads(path.read_text())
    except (OSError, json.JSONDecodeError) as exc:
        print(f"v05-evidence: ERROR: cannot read bundle {path}: {exc}", file=sys.stderr)
        return 2
    if not isinstance(bundle, dict):
        print("v05-evidence: ERROR: bundle root must be a JSON object", file=sys.stderr)
        return 2
    ok, messages = validate_bundle(bundle, args.allow_synthetic)
    if ok:
        for msg in messages:
            print(f"v05-evidence: {msg}")
        if not messages:
            print(
                f"v05-evidence: PASS bundle {bundle.get('id')} validated "
                f"({bundle.get('artifact', {}).get('name', '?')}, "
                f"sha256={str(bundle.get('artifact', {}).get('sha256', ''))[:12]}…)"
            )
        return 0
    for msg in messages:
        print(f"v05-evidence: FAIL: {msg}", file=sys.stderr)
    return 1


def _normalize_status(value) -> str:
    return str(value or "").upper().replace("_", " ").strip()


def _render_report_markdown(report: dict) -> str:
    evidence = report["evidence_status"]
    lines = [
        "# V05-08 platform evidence closure report",
        "",
        f"- Generated: `{report['generated_at']}`",
        "- Repository platform status: W7=`{}` A9=`{}` A10=`{}` (upgrades_status=false)"
        .format(
            report["platform_status"]["W7"],
            report["platform_status"]["A9"],
            report["platform_status"]["A10"],
        ),
        "- Evidence status: W7=`{}` A9=`{}` A10=`{}`"
        .format(evidence["W7"], evidence["A9"], evidence["A10"]),
        "- Closure ready: `{}`".format(str(report["closure_ready"]).lower()),
        "",
        "| ID | Baseline | Evidence | Valid | Bundle | Result |",
        "|---|---|---|---|---|---|",
    ]
    for item in report["bundles"]:
        bid = item.get("id") or "?"
        baseline = BASELINE_STATUS.get(bid, "BLOCKED")
        ev = evidence.get(bid, baseline)
        valid = "yes" if item.get("valid") else "no"
        result = "validated PASS" if item.get("valid") and item.get("status") == "PASS" else (
            "informational" if item.get("valid") else "invalid"
        )
        detail = "; ".join(item.get("errors") or item.get("notes") or [])
        bundle = item.get("path", "")
        if detail:
            bundle = f"{bundle} ({detail})"
        lines.append(
            f"| {bid} | {baseline} | {ev} | {valid} | `{bundle}` | {result} |"
        )
    if not report["bundles"]:
        lines.append("| - | BLOCKED / NOT RUN / BLOCKED | - | no | (no bundles supplied) | missing |")
    if report.get("errors"):
        lines.extend(["", "## Errors", ""])
        for err in report["errors"]:
            lines.append(f"- {err}")
    lines.extend(["", "## Note", "", report["note"], ""])
    return "\n".join(lines)


def cmd_report(args: argparse.Namespace) -> int:
    paths: list[Path] = [Path(p) for p in (args.bundle or [])]
    if args.directory:
        dir_path = Path(args.directory)
        if not dir_path.is_dir():
            print(
                f"v05-evidence: ERROR: bundle directory not found: {dir_path}",
                file=sys.stderr,
            )
            return 2
        output_paths = {
            Path(p).resolve() for p in (args.json, args.markdown) if p
        }
        for candidate in sorted(dir_path.glob("*.json")):
            if not candidate.is_file() or candidate.resolve() in output_paths:
                continue
            try:
                maybe_report = json.loads(candidate.read_text(encoding="utf-8"))
            except (OSError, UnicodeDecodeError, json.JSONDecodeError):
                paths.append(candidate)
                continue
            if isinstance(maybe_report, dict) and maybe_report.get("schema") == SCHEMA_REPORT:
                # Ignore previously generated report JSON written into the bundle dir.
                continue
            paths.append(candidate)

    bundles: list[dict] = []
    errors: list[str] = []
    evidence_status = dict(BASELINE_STATUS)
    seen: dict[str, str] = {}
    invalid_ids: set[str] = set()

    for path in paths:
        try:
            raw_bytes = path.read_bytes()
        except OSError as exc:
            msg = f"cannot read bundle {path}: {exc}"
            errors.append(msg)
            bundles.append(
                {
                    "path": str(path),
                    "id": "",
                    "status": "",
                    "valid": False,
                    "errors": [msg],
                    "notes": [],
                    "file_sha256": "",
                }
            )
            continue
        file_sha = hashlib.sha256(raw_bytes).hexdigest()
        try:
            bundle = json.loads(raw_bytes.decode("utf-8"))
        except (UnicodeDecodeError, json.JSONDecodeError) as exc:
            msg = f"cannot parse bundle {path}: {exc}"
            errors.append(msg)
            bundles.append(
                {
                    "path": str(path),
                    "id": "",
                    "status": "",
                    "valid": False,
                    "errors": [msg],
                    "notes": [],
                    "file_sha256": file_sha,
                }
            )
            continue
        if not isinstance(bundle, dict):
            msg = f"bundle root must be a JSON object: {path}"
            errors.append(msg)
            bundles.append(
                {
                    "path": str(path),
                    "id": "",
                    "status": "",
                    "valid": False,
                    "errors": [msg],
                    "notes": [],
                    "file_sha256": file_sha,
                }
            )
            continue

        bid = str(bundle.get("id", "")).upper()
        status = _normalize_status(bundle.get("status"))
        ok, messages = validate_bundle(bundle, args.allow_synthetic)
        valid = bool(ok)
        notes = list(messages) if ok else []
        item_errors = [] if ok else list(messages)
        if bid in IDS:
            if bid in seen:
                msg = f"duplicate bundle for {bid}: {path} (already supplied by {seen[bid]})"
                errors.append(msg)
                item_errors.append(msg)
                valid = False
                invalid_ids.add(bid)
                evidence_status[bid] = BASELINE_STATUS[bid]
            else:
                seen[bid] = str(path)
        else:
            # validate_bundle already reports the bad id; keep it explicit.
            if not any("id must be one of" in m for m in item_errors):
                msg = f"unknown evidence id {bid!r} in {path}"
                errors.append(msg)
                item_errors.append(msg)
            valid = False

        if not valid:
            errors.extend(e for e in item_errors if e not in errors)
            if bid in IDS and bid not in invalid_ids:
                invalid_ids.add(bid)
                evidence_status[bid] = BASELINE_STATUS[bid]
        elif status == "PASS" and bid in IDS and bid not in invalid_ids:
            evidence_status[bid] = "PASS"
        bundles.append(
            {
                "path": str(path),
                "id": bid,
                "status": status,
                "valid": valid,
                "errors": item_errors,
                "notes": notes,
                "file_sha256": file_sha,
            }
        )

    for bid in invalid_ids:
        evidence_status[bid] = BASELINE_STATUS[bid]

    closure_ready = not errors and all(evidence_status[bid] == "PASS" for bid in IDS)
    report = {
        "schema": SCHEMA_REPORT,
        "generated_at": _dt.datetime.now(_dt.timezone.utc).strftime(
            "%Y-%m-%dT%H:%M:%SZ"
        ),
        "baseline_status": dict(BASELINE_STATUS),
        "platform_status": dict(BASELINE_STATUS),
        "evidence_status": evidence_status,
        "upgrades_status": False,
        "closure_ready": closure_ready,
        "bundles": bundles,
        "errors": errors,
        "note": (
            "report validates supplied bundles and derives evidence_status; "
            "repository platform_status stays W7=BLOCKED/A9=NOT RUN/A10=BLOCKED "
            "and upgrades_status stays false until target-machine evidence is "
            "backfilled into platform-smoke-matrix.md and "
            "platform-coverage-ledger.md and reviewed; only raw target-machine "
            "logs can close W7/A9/A10"
        ),
    }

    if args.json:
        try:
            json_path = Path(args.json)
            json_path.parent.mkdir(parents=True, exist_ok=True)
            json_path.write_text(
                json.dumps(report, indent=2, ensure_ascii=False) + "\n"
            )
        except OSError as exc:
            print(
                f"v05-evidence: ERROR: cannot write report {args.json}: {exc}",
                file=sys.stderr,
            )
            return 2
    if args.markdown:
        try:
            md_path = Path(args.markdown)
            md_path.parent.mkdir(parents=True, exist_ok=True)
            md_path.write_text(_render_report_markdown(report))
        except OSError as exc:
            print(
                f"v05-evidence: ERROR: cannot write report {args.markdown}: {exc}",
                file=sys.stderr,
            )
            return 2

    print(
        "v05-evidence: report baseline W7={} A9={} A10={} (upgrades_status=false)".format(
            report["platform_status"]["W7"],
            report["platform_status"]["A9"],
            report["platform_status"]["A10"],
        )
    )
    print(
        "v05-evidence: report evidence W7={} A9={} A10={} closure_ready={}".format(
            evidence_status["W7"],
            evidence_status["A9"],
            evidence_status["A10"],
            str(closure_ready).lower(),
        )
    )
    if args.json:
        print(f"v05-evidence: report-json={args.json}")
    if args.markdown:
        print(f"v05-evidence: report-markdown={args.markdown}")
    for err in errors:
        print(f"v05-evidence: FAIL: {err}", file=sys.stderr)
    return 0 if not errors else 1


def _baseline_status_map(value) -> bool:
    if not isinstance(value, dict):
        return False
    return all(str(value.get(pid, "")) == BASELINE_STATUS[pid] for pid in IDS)


def _render_backfill_markdown(packet: dict) -> str:
    source = packet["source_report"]
    evidence = packet["evidence_status"]
    lines = [
        "# V05-08 platform evidence backfill review packet",
        "",
        f"- Generated: `{packet['generated_at']}`",
        f"- Source report: `{source['path']}` (sha256 `{source['file_sha256']}`)",
        f"- Review status: `{packet['review_status']}`",
        "- Applied: `false` (manual review and backfill required)",
        "- Repository platform status: W7=`{}` A9=`{}` A10=`{}` (upgrades_status=false)"
        .format(
            packet["platform_status"]["W7"],
            packet["platform_status"]["A9"],
            packet["platform_status"]["A10"],
        ),
        "- Evidence status: W7=`{}` A9=`{}` A10=`{}`".format(
            evidence["W7"], evidence["A9"], evidence["A10"]
        ),
        f"- Closure ready: `{str(packet['closure_ready']).lower()}`",
        "",
        "## Review checklist",
        "",
    ]
    for item in packet["checklist"]:
        lines.append(f"- [ ] {item}")
    lines.extend(
        [
            "",
            "## Entries",
            "",
            "| ID | Current | Evidence | Proposed | Action | Bundles |",
            "|---|---|---|---|---|---|",
        ]
    )
    for entry in packet["entries"]:
        bundles = entry.get("bundles") or []
        if bundles:
            detail = "<br>".join(
                "`{}` ({}, sha256 `{}`)".format(
                    b.get("path", "?"),
                    "valid" if b.get("valid") else "invalid",
                    str(b.get("file_sha256", ""))[:12],
                )
                for b in bundles
            )
        else:
            detail = "(no bundle supplied)"
        lines.append(
            "| {id} | {cur} | {ev} | {prop} | {action} | {detail} |".format(
                id=entry["id"],
                cur=entry["current_status"],
                ev=entry["evidence_status"],
                prop=entry["proposed_status"],
                action=entry["action"],
                detail=detail,
            )
        )
    if packet["source_report"].get("errors"):
        lines.extend(["", "## Source report errors", ""])
        for err in packet["source_report"]["errors"]:
            lines.append(f"- {err}")
    lines.extend(["", "## Note", "", packet["note"], ""])
    return "\n".join(lines)


def cmd_backfill(args: argparse.Namespace) -> int:
    path = Path(args.report)
    try:
        raw_bytes = path.read_bytes()
        report = json.loads(raw_bytes.decode("utf-8"))
    except (OSError, UnicodeDecodeError, json.JSONDecodeError) as exc:
        print(
            f"v05-evidence: ERROR: cannot read report {path}: {exc}",
            file=sys.stderr,
        )
        return 2
    if not isinstance(report, dict) or report.get("schema") != SCHEMA_REPORT:
        print(
            f"v05-evidence: ERROR: report schema must be {SCHEMA_REPORT}",
            file=sys.stderr,
        )
        return 2
    if report.get("upgrades_status") is not False:
        print(
            "v05-evidence: ERROR: report upgrades_status must be false; refusing unsafe backfill packet",
            file=sys.stderr,
        )
        return 2
    for field in ("baseline_status", "platform_status"):
        if not _baseline_status_map(report.get(field)):
            print(
                f"v05-evidence: ERROR: report {field} must stay W7=BLOCKED/A9=NOT RUN/A10=BLOCKED",
                file=sys.stderr,
            )
            return 2
    evidence_raw = report.get("evidence_status")
    if not isinstance(evidence_raw, dict):
        print("v05-evidence: ERROR: report evidence_status object is required", file=sys.stderr)
        return 2
    evidence_status = {}
    for pid in IDS:
        value = _normalize_status(evidence_raw.get(pid, BASELINE_STATUS[pid]))
        if value not in {"PASS", BASELINE_STATUS[pid]}:
            print(
                f"v05-evidence: ERROR: report evidence_status[{pid}] must be PASS or {BASELINE_STATUS[pid]}",
                file=sys.stderr,
            )
            return 2
        evidence_status[pid] = value
    report_errors = [str(e) for e in (report.get("errors") or [])]
    if not isinstance(report.get("bundles", []), list):
        print("v05-evidence: ERROR: report bundles must be an array", file=sys.stderr)
        return 2
    closure_ready = (
        bool(report.get("closure_ready"))
        and not report_errors
        and all(evidence_status[pid] == "PASS" for pid in IDS)
    )
    review_status = "READY_FOR_REVIEW" if closure_ready else "INCOMPLETE"
    entries = []
    for pid in IDS:
        matched = []
        for item in report.get("bundles", []):
            if not isinstance(item, dict) or str(item.get("id", "")).upper() != pid:
                continue
            matched.append(
                {
                    "path": str(item.get("path", "")),
                    "status": str(item.get("status", "")),
                    "valid": bool(item.get("valid")),
                    "file_sha256": str(item.get("file_sha256", "")),
                }
            )
        ev = evidence_status[pid]
        entries.append(
            {
                "id": pid,
                "current_status": BASELINE_STATUS[pid],
                "evidence_status": ev,
                "proposed_status": "PASS" if ev == "PASS" else BASELINE_STATUS[pid],
                "action": "manual-review-and-backfill" if ev == "PASS" else "keep-baseline",
                "bundles": matched,
            }
        )
    packet = {
        "schema": SCHEMA_BACKFILL,
        "generated_at": _dt.datetime.now(_dt.timezone.utc).strftime(
            "%Y-%m-%dT%H:%M:%SZ"
        ),
        "source_report": {
            "path": str(args.report),
            "file_sha256": hashlib.sha256(raw_bytes).hexdigest(),
            "schema": report.get("schema"),
            "generated_at": report.get("generated_at", ""),
            "closure_ready": closure_ready,
            "errors": report_errors,
        },
        "baseline_status": dict(BASELINE_STATUS),
        "platform_status": dict(BASELINE_STATUS),
        "evidence_status": evidence_status,
        "upgrades_status": False,
        "applied": False,
        "review_required": True,
        "closure_ready": closure_ready,
        "review_status": review_status,
        "entries": entries,
        "checklist": [
            "Confirm every bundle is raw target-machine output and matches the artifact version/SHA-256.",
            "Re-run validate/report on the bundle files and confirm bundle path/hash matches this packet.",
            "Confirm platform-smoke-matrix.md and platform-coverage-ledger.md are updated in the same reviewed change.",
            "Keep W7/A9/A10 at BLOCKED/NOT RUN/BLOCKED until review is complete; this packet applies no status change.",
        ],
        "note": (
            "backfill is a manual review packet only; it never edits platform-smoke-matrix.md "
            "or platform-coverage-ledger.md, keeps platform_status fixed at W7=BLOCKED/A9=NOT RUN/"
            "A10=BLOCKED with upgrades_status=false and applied=false; only reviewed raw target-machine "
            "logs can close W7/A9/A10"
        ),
    }
    if args.json:
        try:
            json_path = Path(args.json)
            json_path.parent.mkdir(parents=True, exist_ok=True)
            json_path.write_text(
                json.dumps(packet, indent=2, ensure_ascii=False) + "\n"
            )
        except OSError as exc:
            print(
                f"v05-evidence: ERROR: cannot write backfill packet {args.json}: {exc}",
                file=sys.stderr,
            )
            return 2
    if args.markdown:
        try:
            md_path = Path(args.markdown)
            md_path.parent.mkdir(parents=True, exist_ok=True)
            md_path.write_text(_render_backfill_markdown(packet))
        except OSError as exc:
            print(
                f"v05-evidence: ERROR: cannot write backfill packet {args.markdown}: {exc}",
                file=sys.stderr,
            )
            return 2
    print(
        "v05-evidence: backfill review_status={} (applied=false, upgrades_status=false)".format(
            review_status
        )
    )
    print(
        "v05-evidence: backfill baseline W7={} A9={} A10={} evidence W7={} A9={} A10={}".format(
            packet["platform_status"]["W7"],
            packet["platform_status"]["A9"],
            packet["platform_status"]["A10"],
            evidence_status["W7"],
            evidence_status["A9"],
            evidence_status["A10"],
        )
    )
    if args.json:
        print(f"v05-evidence: backfill-json={args.json}")
    if args.markdown:
        print(f"v05-evidence: backfill-markdown={args.markdown}")
    if review_status != "READY_FOR_REVIEW":
        for err in report_errors:
            print(f"v05-evidence: FAIL: {err}", file=sys.stderr)
        print(
            "v05-evidence: backfill packet is INCOMPLETE; keep W7/A9/A10 at baseline",
            file=sys.stderr,
        )
        return 1
    return 0


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        description="tun-cake V05-08 platform closure evidence preflight/emit/validate/report/backfill"
    )
    sub = parser.add_subparsers(dest="cmd", required=True)
    pre = sub.add_parser("preflight", help="inspect host/device prerequisites")
    pre.add_argument("--json", help="write machine-readable report to PATH")
    pre.set_defaults(func=cmd_preflight)
    em = sub.add_parser("emit", help="emit one evidence bundle JSON file")
    em.add_argument("--id", required=True, choices=IDS)
    em.add_argument("--status", default="PASS", help="PASS/BLOCKED/NOT RUN/READY")
    em.add_argument("--output", required=True, help="bundle JSON path to write")
    em.add_argument("--machine-model", default="")
    em.add_argument("--machine-os", default="")
    em.add_argument("--machine-arch", default="")
    em.add_argument("--machine-abi", default="")
    em.add_argument("--artifact-name", default="")
    em.add_argument("--artifact-version", default=REQUIRED_VERSION)
    em.add_argument("--artifact-sha256", default="")
    em.add_argument("--command", default="")
    em.add_argument("--executed-at", default="")
    em.add_argument(
        "--raw-log",
        action="append",
        default=[],
        help="raw log line/block (repeatable)",
    )
    em.add_argument("--raw-log-file", default="", help="append raw log from PATH")
    em.add_argument(
        "--synthetic",
        action="store_true",
        help="mark as synthetic (validate rejects PASS unless --allow-synthetic)",
    )
    em.set_defaults(func=cmd_emit)
    val = sub.add_parser("validate", help="validate one evidence bundle JSON file")
    val.add_argument("--file", required=True, help="evidence bundle JSON")
    val.add_argument(
        "--allow-synthetic",
        action="store_true",
        help="allow synthetic PASS bundles (tests only)",
    )
    val.set_defaults(func=cmd_validate)
    rep = sub.add_parser(
        "report", help="validate bundles and aggregate a closure report"
    )
    rep.add_argument(
        "--bundle",
        action="append",
        default=[],
        help="bundle JSON file (repeatable)",
    )
    rep.add_argument(
        "--directory",
        default="",
        help="also include *.json bundle files from DIR",
    )
    rep.add_argument("--json", help="write JSON report to PATH")
    rep.add_argument("--markdown", help="write markdown report to PATH")
    rep.add_argument(
        "--allow-synthetic",
        action="store_true",
        help="allow synthetic PASS bundles (tests/drills only)",
    )
    rep.set_defaults(func=cmd_report)
    back = sub.add_parser(
        "backfill", help="render a manual review packet from a closure report"
    )
    back.add_argument(
        "--report", required=True, help="tun-cake.v05-platform-evidence-report/v1 JSON"
    )
    back.add_argument("--json", help="write JSON review packet to PATH")
    back.add_argument("--markdown", help="write markdown review packet to PATH")
    back.set_defaults(func=cmd_backfill)
    return parser


def main(argv: list[str] | None = None) -> int:
    args = build_parser().parse_args(argv)
    return int(args.func(args))


if __name__ == "__main__":
    raise SystemExit(main())
