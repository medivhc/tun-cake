# Windows / wintun 冒烟验收（P56）

> 生成：2026-12-19T05:19:05Z · 分支 `p75-par-win-android-contract-bench` · 基线提交 `b38242b1730f` · 版本 `0.4.0`
> 入口：`scripts/acceptance-windows.sh`（内部调用 `scripts/smoke-windows-build.sh`）
> 关联：https://github.com/medivhc/tun-cake/issues/10
> 上游：[platform-smoke.md](platform-smoke.md)、[platform-acceptance.md](platform-acceptance.md)、[release-checklist.md](release-checklist.md)
> 结果：**PASS_WITH_BLOCKED**

## 1. 环境

| 项 | 值 |
|---|---|
| 宿主 | Linux 5.15.0-139-generic x86_64 |
| Go | go1.23.1 |
| 分支 | `p75-par-win-android-contract-bench` |
| 基线提交 | `b38242b1730f` |
| 版本 | `0.4.0` |
| 原始报告 | `dist/acceptance-windows-smoke.json` |
| 复现命令 | `scripts/acceptance-windows.sh` |

## 2. 冒烟结果

| 状态 | ID | 检查 | 证据 |
|---|---|---|---|
| PASS | W0 | tools | go version go1.23.1 linux/amd64, wines=no |
| PASS | W1 | platform-sources | selected open_windows.go + system_windows.go, wintun linked |
| PASS | W6 | wintun-module | golang.zx2c4.com/wintun v0.0.0-20211104114900-415007cec224 pinned (DLL supplied by operator) |
| PASS | W1 | cross-build | go build ./... (windows/amd64) ok |
| PASS | W1 | cross-vet | go vet ./... (windows/amd64) ok |
| PASS | W2 | test-compile | compiled 24 windows/amd64 test binaries |
| PASS | W3/W6 | host-tests | host fake-ring + clock + contract tests ok (linux/amd64) |
| PASS | W8 | windows-scripts | smoke-windows.ps1 + e2e-windows.ps1 flags/tokens present |
| PASS | W4 | daemon-pe | PE32+ amd64, version 0.4.0 embedded |
| PASS | W4 | tunbench-pe | PE32+ amd64 |
| SKIP | W3/W6 | wine-tests | wine not installed; native run stays on windows-latest |
| PASS | W5 | package | scripts/release.sh built tun-cake-0.4.0-windows-amd64.zip |
| PASS | W5 | package-zip | zip layout ok, both exe PE32+ amd64, WINDOWS.txt notes DLL/elevation |
| PASS | W5 | artifacts | artifacts copied to dist/windows-smoke |
| BLOCKED | W7 | real-wintun | needs Windows 10/11 + administrator + matching wintun.dll; run scripts/e2e-windows.ps1 |

## 3. 阻塞与未覆盖项

真实 Wintun 转发（W7）需要 Windows 10/11、管理员 PowerShell、与 `tun-cake.exe` 同架构的 `wintun.dll` 和空闲 `10.99.0.0/24`；执行入口是 `scripts/e2e-windows.ps1`。构建机 PASS 不升级为 W7 PASS。

| ID | 状态 | 原因 |
|---|---|---|
| real-wintun | BLOCKED | needs Windows 10/11 + administrator + matching wintun.dll; run scripts/e2e-windows.ps1 |

## 4. 口径

- 构建机交叉编译、测试编译、打包和主机侧测试 **不等于** 目标平台运行。
- `BLOCKED` / `SKIP` / `NOT RUN` 不写成 `PASS`；解除条件与入口保持在上游文档。
- W3/W6 的主机侧 fake-ring/clock/contract 用例已包含在本次冒烟；仓库级 `go test ./...` 另行覆盖契约与数据面单元测试。
- 记录反映运行时的分支与基线提交；后续提交不会回写本文件，复核时以“复现命令”重跑为准。
- 本文件由验收脚本生成，结果表来自同一次冒烟运行；原始 JSON 在 `dist/`，不提交。
