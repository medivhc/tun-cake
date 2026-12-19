# P80 V05-08 Windows / Android 平台闭环证据工具（2026-12-19）

> 分支：`p80-next` · 基线：`origin/main` `0b579d3`（P79 平台验收合入后）
> · 版本：`0.5.0`（`versionName=0.5.0`、`versionCode=8`，未变更）
> · 固定用例：`TestP80V0508PlatformEvidenceContract`
> (`tests/contract/p80_v05_08_platform_evidence_contract_test.go`)
> 关联：[V05 设计 §5](../design/v05-m0.md)、
> [`ROADMAP`](../ROADMAP.md) §1.53 与 §3.1 V05-08、issue #15、
> [`platform-closure.md`](../platform-closure.md) §5、
> [证据 bundle 格式](v05-platform-evidence-schema.md)、
> [P79 V05-07 记录](p79-v05-07-docs-migration-release.md)、
> [P79 平台验收](p79-par-platform.md)、[已知问题](../known-issues.md)

P80 在 `origin/main` `0b579d3`（P79 平台验收合入后）上先恢复被 P79 平台
squash 合并覆盖的 P79 V05-07 文档/索引记录，再实现 V05-08 的**目标机证据
采集前置检查与校验工具**。V05-08 本身需要 Windows 真实 Wintun 与 Android
arm64 真机原始日志；本轮没有目标机设备，因此不伪造真机 PASS，也不改变
W7/A9/A10 状态。

## 1. 记录恢复与编号

- 恢复 P79 V05-07：`CHANGELOG` `## [0.5.0] - 2026-12-19` 与 P79 V05-07
  条目、`RELEASE` §3.41、`ROADMAP` §1.51、`known-issues` 的 P79 V05-07
  复核、验收索引的 P79 V05-07 条目/说明/结果行、`docs/design/v05-m0.md`
  的 P79 V05-07 进度注记（`2b84863672e6506101ecdc40b175b30f8fccb9f3`、
  tracekit `v0.5.0`、`migration-0.5.0.md`、`release-notes/0.5.0.md`）。
- 规范编号（P81 合并重排后，P82 随平台顺序确认）：P79 V05-07 保持
  `RELEASE` §3.41 / `ROADMAP` §1.51；P79 平台为 `RELEASE` §3.42 / `ROADMAP` §1.52；
  P80 V05-08 工具为 §3.43 / §1.53；`docs/benchmarks.md` §34 不变；
  P81 去重后 P80 平台为 §3.44 / §1.54，P81 V05-08 采集 §3.45 / §1.55，
  P81 平台 §3.46 / §1.56；历史记录里的 `0.4.0`/`versionCode=7` 观测保持
  原样，live 源码仍为 `0.5.0`/`versionCode=8`。

## 2. V05-08 工具

`scripts/v05-platform-evidence.sh` 包装
`scripts/v05-platform-evidence.py`，提供两个子命令：

- `preflight [--json PATH]`：检测当前宿主 OS/架构、是否 Windows 提权、
  `wintun.dll` 是否存在（`WINTUN_DLL` 可覆盖路径）、`adb` 设备与
  `ro.product.cpu.abi`。输出仅 `READY`/`BLOCKED`/`NOT RUN`，并固定
  `platform_status` 为 `W7=BLOCKED`、`A9=NOT RUN`、`A10=BLOCKED`、
  `upgrades_status=false`；即使设备就绪也不会输出 `PASS`。
- `validate --file BUNDLE.json`：按
  [`v05-platform-evidence-schema.md`](v05-platform-evidence-schema.md) 校验
  bundle。`PASS` 必须具备机器（model/os/arch 或 abi）、产物
  `version=0.5.0` 与 64 位 SHA-256、命令、ISO 时间戳和原始日志 token：
  - W7：`e2e-windows: PASS`、`adapter=`、`packets=`、`mtu=`、Wintun；
  - A10：`PASS start`、`PASS tunnel`、`PASS traffic`、`forwarded=true`、
    `rebuilt engine around fd=`、`stopped engine running=false`、arm64；
  - A9：`taskset`、`perfetto`、`doze`、`p50`、`p99`、arm64。
  `synthetic: true` 的 `PASS` 默认拒绝（仅 `--allow-synthetic` 测试用）；
  `BLOCKED`/`NOT RUN`/`READY` bundle 只作说明，不升级状态。

## 3. 本轮验证

在 Linux 构建机（无 Windows 提权、无 `wintun.dll`、无 `adb`/arm64 设备）上：

- `scripts/v05-platform-evidence.sh preflight --json /tmp/v05-preflight.json`
  输出 W7 `BLOCKED`（host OS is Linux）、A9 `NOT RUN`（adb not found）、
  A10 `BLOCKED`（adb not found），并报告
  `repository status W7=BLOCKED A9=NOT RUN A10=BLOCKED (no upgrade)`。
- `validate` 契约用例覆盖：完整 W7/A9/A10 synthetic bundle 仅在
  `--allow-synthetic` 下通过；缺少 SHA-256/版本/日志 token、arm64 不匹配、
  synthetic PASS 默认均失败；`BLOCKED`/`NOT RUN` bundle 返回成功且不升级。
- `bash -n scripts/*.sh`、`gofmt`、`go build ./...`、`go vet ./...`、
  `go test -count=1 ./...` 全绿；`scripts/verify-release-version.sh` 15 项
  PASS（源码/文档版本 `0.5.0`）。

## 4. 平台结论（不变）

| 项 | 状态 | 说明 |
|---|---|---|
| Linux/amd64、Linux/arm64 | **GA（0.5.0）** | 运行与发布支持不变 |
| Windows/Wintun | **preview** | W7 仍 `BLOCKED`；需 Windows 10/11 + 管理员 + 匹配 `wintun.dll` 目标机原始日志通过 `validate` |
| Android VpnService | **preview** | A10 仍 `BLOCKED`（需 arm64 真机/AVD + 手工 VPN 授权）；A9 仍 `NOT RUN`（需 `taskset`/Perfetto/Doze 证据） |

W7/A9/A10 保持 `BLOCKED`/`NOT RUN`/`BLOCKED`；0.5.0 是平台预览发布，
不声明真机 GA。只有目标机原始日志通过 `validate` 并回填
`platform-smoke-matrix.md` / `platform-coverage-ledger.md` 后才允许改为
`PASS`。
