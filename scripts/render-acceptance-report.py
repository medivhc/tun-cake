#!/usr/bin/env python3
"""Render a Windows/Android acceptance record from smoke-platforms JSON.

The acceptance scripts deliberately keep the checks in the existing
scripts/smoke-platforms.sh implementation and only add a stable, reviewable
Markdown record under docs/. The JSON is written to dist/ (gitignored) and the
Markdown is safe to commit.
"""

import json
import re
import sys
from pathlib import Path


PLATFORMS = {
    "windows": {
        "title": "Windows / wintun 冒烟验收（P56）",
        "issue": "https://github.com/medivhc/tun-cake/issues/10",
        "upstream": "[platform-smoke.md](platform-smoke.md)、"
        "[platform-acceptance.md](platform-acceptance.md)、"
        "[release-checklist.md](release-checklist.md)",
        "entry": "scripts/acceptance-windows.sh",
        "smoke": "scripts/smoke-windows-build.sh",
        "blocked_note": (
            "真实 Wintun 转发（W7）需要 Windows 10/11、管理员 PowerShell、"
            "与 `tun-cake.exe` 同架构的 `wintun.dll` 和空闲 `10.99.0.0/24`；"
            "执行入口是 `scripts/e2e-windows.ps1`。构建机 PASS 不升级为 W7 PASS。"
        ),
        "supplement": (
            "W3/W6 的主机侧 fake-ring/clock/contract 用例已包含在本次冒烟；"
            "仓库级 `go test ./...` 另行覆盖契约与数据面单元测试。"
        ),
    },
    "android": {
        "title": "Android / VpnService 冒烟验收（P56）",
        "issue": "https://github.com/medivhc/tun-cake/issues/11",
        "upstream": "[android-e2e.md](android-e2e.md)、"
        "[acceptance/android-e2e.md](acceptance/android-e2e.md)、"
        "[release-checklist.md](release-checklist.md)",
        "entry": "scripts/acceptance-android.sh",
        "smoke": "scripts/smoke-platforms.sh",
        "blocked_note": (
            "A8 只有显式传入 `--emulator` 才会启动 x86_64 AVD；否则沿用 "
            "`docs/acceptance/p49-android-e2e-refresh.md` 的模拟器 PASS。"
            "A10 需要 arm64 真机/arm64 AVD、adb 与首次 VPN 授权，"
            "执行入口是 `scripts/e2e-android.sh`。A9（单核 pps/Doze）仍为 "
            "NOT RUN，模拟器 PASS 不升级为真机 PASS。"
        ),
        "supplement": (
            "A3/A4/A7 由仓库级 `go test ./...`（含 `mobile/tuncake`、"
            "`tests/integration`、`tests/contract`）覆盖；A5 的 AAR 由 "
            "`scripts/build-android-aar.sh` 重建并检查成员；APK 的版本/ABI "
            "由 `android/app/build.gradle.kts` 与 Gradle 构建保证。"
        ),
    },
}


def esc(value: str) -> str:
    # Rewrite host-specific artifact paths to the tracked dist/ layout so the
    # committed record does not leak a worktree that only exists on one host.
    value = re.sub(r"(?:/[^\s|`]*)?/dist/", "dist/", value)
    return value.replace("|", "\\|").replace("\n", " ").strip()


def display_path(path: str) -> str:
    """Keep committed records free of host-specific absolute paths."""
    marker = "/dist/"
    if marker in path:
        return "dist/" + path.rsplit(marker, 1)[1]
    return path


def main() -> int:
    if len(sys.argv) != 5:
        print(
            "usage: render-acceptance-report.py <windows|android> <json> <out> <command>",
            file=sys.stderr,
        )
        return 2

    platform, json_path, out_path, command = sys.argv[1:]
    meta = PLATFORMS.get(platform)
    if meta is None:
        print(f"unknown platform: {platform}", file=sys.stderr)
        return 2

    data = json.loads(Path(json_path).read_text(encoding="utf-8"))
    checks = data.get("checks") or []
    blocked = data.get("blocked") or []

    lines = [
        f"# {meta['title']}",
        "",
        f"> 生成：{data.get('generated_at', 'unknown')} · 分支 "
        f"`{data.get('branch', 'unknown')}` · 基线提交 "
        f"`{data.get('commit', 'unknown')}` · 版本 "
        f"`{data.get('version', 'unknown')}`",
        f"> 入口：`{meta['entry']}`（内部调用 `{meta['smoke']}`）",
        f"> 关联：{meta['issue']}",
        f"> 上游：{meta['upstream']}",
        f"> 结果：**{data.get('result', 'FAIL')}**",
        "",
        "## 1. 环境",
        "",
        "| 项 | 值 |",
        "|---|---|",
        f"| 宿主 | {esc(str(data.get('host', 'unknown')))} |",
        f"| Go | {esc(str(data.get('go', 'unknown')))} |",
        f"| 分支 | `{esc(str(data.get('branch', 'unknown')))}` |",
        f"| 基线提交 | `{esc(str(data.get('commit', 'unknown')))}` |",
        f"| 版本 | `{esc(str(data.get('version', 'unknown')))}` |",
    ]
    if "dirty" in data:
        lines.append(
            f"| 工作区 dirty（运行前） | {str(data.get('dirty')).lower()} |"
        )
    lines += [
        f"| 原始报告 | `{esc(display_path(json_path))}` |",
        f"| 复现命令 | `{esc(command)}` |",
        "",
        "## 2. 冒烟结果",
        "",
        "| 状态 | ID | 检查 | 证据 |",
        "|---|---|---|---|",
    ]

    for item in checks:
        lines.append(
            "| {status} | {id} | {check} | {detail} |".format(
                status=esc(str(item.get("status", ""))),
                id=esc(str(item.get("id", ""))),
                check=esc(str(item.get("check", ""))),
                detail=esc(str(item.get("detail", ""))),
            )
        )

    lines += [
        "",
        "## 3. 阻塞与未覆盖项",
        "",
        meta["blocked_note"],
        "",
    ]

    if blocked:
        lines += [
            "| ID | 状态 | 原因 |",
            "|---|---|---|",
        ]
        for item in blocked:
            if isinstance(item, dict):
                ident = str(item.get("id", ""))
                status = str(item.get("status", ""))
                detail = str(item.get("detail", ""))
            else:
                ident, _, detail = str(item).partition(": ")
                status = "BLOCKED"
            lines.append(
                "| {id} | {status} | {detail} |".format(
                    id=esc(ident),
                    status=esc(status),
                    detail=esc(detail),
                )
            )
        lines.append("")

    lines += [
        "## 4. 口径",
        "",
        "- 构建机交叉编译、测试编译、打包和主机侧测试 **不等于** 目标平台运行。",
        "- `BLOCKED` / `SKIP` / `NOT RUN` 不写成 `PASS`；解除条件与入口保持在上游文档。",
        f"- {meta['supplement']}",
        "- 记录反映运行时的分支与基线提交；后续提交不会回写本文件，"
        "复核时以“复现命令”重跑为准。",
        "- 本文件由验收脚本生成，结果表来自同一次冒烟运行；"
        "原始 JSON 在 `dist/`，不提交。",
        "",
    ]

    Path(out_path).parent.mkdir(parents=True, exist_ok=True)
    Path(out_path).write_text("\n".join(lines), encoding="utf-8")
    print(f"acceptance: wrote {out_path}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
