# Windows / Android 平台支持闭环

> 日期：2026-12-14 · P70 收尾于 `p70-platform-closure`（基线 `origin/main`
> `d09da8e`）；覆盖复核于 `tc-next-platform`（基线 `d3abb86`）；P60 收尾于
> `p60-win-android-compat`，P56 建立于 `p56-platform-closure`
> 关联：[Issue #10 W-30 Windows/wintun](https://github.com/medivhc/tun-cake/issues/10)、
> [Issue #11 W-31 Android VpnService fd](https://github.com/medivhc/tun-cake/issues/11)
>
> 本页回答两个问题：**issue #10/#11 现在到底完成到什么程度**，以及**还需要
> 什么证据才能关闭它们**。逐项状态与复跑入口见
> [`platform-smoke-matrix.md`](platform-smoke-matrix.md)；逐行步骤、断言、
> 证据字段与解除条件见
> [`acceptance/platform-coverage-ledger.md`](acceptance/platform-coverage-ledger.md)；
> 安装步骤见 [`docs/install.md`](install.md)（仓库内相对路径 `install.md`）；
> 安装/升级/回滚门禁见 [`platform-install-smoke.md`](platform-install-smoke.md)。

## 1. 范围与判定原则

- issue #10：Windows/amd64 + Wintun 数据面、单调时钟、包边界、构建/打包、
  安装与真实适配器转发。
- issue #11：Android/arm64 + `VpnService` fd、session 重建、断流/重连、
  AAR/APK、模拟器与真机关键路径。
- **构建机 PASS / 交叉编译 PASS / 打包 PASS 都不等于目标机 PASS。**
  `BLOCKED` 与 `NOT RUN` 必须保留原样，直到有人在上表中回填目标机证据。

## 2. 当前结论

| 问题 | 结论 |
|---|---|
| issue #10 的 GitHub 状态？ | **已关闭（`completed`，2026-12-12）。** 关闭依据是构建、测试编译、PE、zip、PowerShell 脚本和主机侧 Wintun fake-ring 已 PASS；W7 真实 Wintun 转发仍 `BLOCKED`，不能据此声明真机 PASS。 |
| issue #11 的 GitHub 状态？ | **已关闭（`completed`，2026-12-12）。** arm64 build/vet、AAR/APK、主机 fd 路径和 x86_64 模拟器关键路径已 PASS；A10 arm64 真机授权/转发仍 `BLOCKED`，A9 性能基线仍 `NOT RUN`。 |
| 仓库内闭环是否完成？ | **否（目标机未闭环）。** GitHub `closed` 与证据 `PASS` 分开记录：D6/D7 仍缺 W7/A9/A10；不得把构建机或模拟器 PASS 写成目标机 PASS。 |
| 0.4.0 能否进入 release-cut？ | **构建机可交付，真机 GA 不可声明。** 版本对齐、release notes、tag 仍需在 release-cut 分支完成；W7/A9/A10 未闭合。 |
| v1.x 发布物是否仍可验证？ | **可以。** `scripts/verify-release-artifacts.sh --version 1.2.0` 会对 legacy 1.x 包做布局、摘要、内嵌 GOOS/GOARCH 与 `-version` 复核；1.x 是历史发布线，不再是当前线。 |

> P60 兼容性收尾（2026-12-13）：Wintun 后端新增空包与短 send-ring 防御，
> Android `OpenFD` 改用原子 `F_DUPFD_CLOEXEC` 并拒绝空写；Windows 构建机
> 冒烟、Android 主机 fd/断流/重连和 AAR/APK 打包均已在本轮复跑。W7、A9、
> A10 的状态没有变化，仍分别为 `BLOCKED`、`NOT RUN`、`BLOCKED`。逐项证据见
> [`acceptance/p60-win-android-compat.md`](acceptance/p60-win-android-compat.md)。

> P62 矩阵扩展（2026-12-13）：[`platform-smoke-matrix.md`](platform-smoke-matrix.md)
> 在 19 项接入冒烟之上新增 §2.1/§2.2 的 23 个 issue #10/#11 场景行
> （W-S1…W-S9、A-S1…A-S14），把 DLL 缺失、提权、适配器生命周期、包边界/
> MTU、QPC 时钟、系统撤销、Doze、arm64 真机和升级回滚分别落到唯一状态。
> W7/A9/A10 仍未升级，契约快照见
> [`acceptance/p62-compat-roadmap.md`](acceptance/p62-compat-roadmap.md)。

> `tc-next-platform` 覆盖复核（2026-12-14，基线 `d3abb86`）：新增
> [`acceptance/platform-coverage-ledger.md`](acceptance/platform-coverage-ledger.md)，
> 把 19 个 canonical 行、23 个场景行和 W-I/A-I 安装行逐行映射到命令、
> 断言、证据字段与解除条件。Windows 构建机/打包与 Android x86_64 模拟器
> 8 阶段在本轮复跑 PASS（`traffic_packets=1998`、
> `reconnect_traffic_packets=3992`）；W7/A9/A10 仍为
> `BLOCKED`/`NOT RUN`/`BLOCKED`，目标机项没有升级。记录见
> [`acceptance/tc-next-platform.md`](acceptance/tc-next-platform.md)。

> P70 收尾（2026-12-14，基线 `d09da8e`）：GitHub 上 issue #10/#11 已于
> 2026-12-12 标记 `closed/completed`，但仓库内 D1–D8 的目标机证据没有变化：
> W7 `BLOCKED`、A9 `NOT RUN`、A10 `BLOCKED`。本轮复跑 Windows 构建机
> （`PASS_WITH_BLOCKED`）、Android x86_64 模拟器 8 阶段（PASS，
> `traffic_packets=1998`/`reconnect_traffic_packets=1998`）、真实 TUN
> `shape`/`rtt`/`ecn`/`buffer` 与 600 s quick soak，只刷新证据，不升级目标机
> 状态；残余项继续按 KI-01…KI-03 跟踪。记录见
> [`acceptance/p70-platform-closure.md`](acceptance/p70-platform-closure.md)。

## 3. Definition of Done

一个平台只有同时满足以下 8 组条件，才允许把对应 issue 标记为完成。

| # | 条件 | Windows（issue #10） | Android（issue #11） |
|---|---|---|---|
| D1 | 代码路径存在且平台分支明确 | `open_windows.go` / `system_windows.go`；wintun pin | `VpnService` fd、session/rebuild、OpenFD |
| D2 | 构建与静态检查 | `GOOS=windows` build/vet PASS | `GOOS=android` build/vet PASS |
| D3 | 测试可执行或可编译 | Windows 测试二进制 + CI `windows-latest` | `go test -exec=true` + 主机 fd/重连测试 |
| D4 | 发布产物可复现 | zip 布局、PE、版本、SHA-256、无捆绑 DLL | AAR/APK、ABI、`versionName`/`versionCode` |
| D5 | 从产物安装/启动 | W-I1–W-I4 构建机 PASS；W-I5–W-I8 目标机 `BLOCKED`（台账 §4.1） | A-I1–A-I3/A-I5/A-I9 构建机/模拟器 PASS；A-I4/A-I6–A-I8 `BLOCKED`（台账 §4.2） |
| D6 | 真实数据面 | **W7 必须在 Windows 10/11 + Wintun 上 PASS** | **A10 必须在 arm64 真机上 PASS** |
| D7 | 生命周期/性能 | 启动/停止/升级/回滚无残留 | 断流/重连/`onRevoke`/Doze 基线（A9） |
| D8 | 文档与 Evidence | `WINDOWS.txt`、PowerShell 脚本、Evidence 回填 | AAR/APK 说明、`e2e-android.sh`、Evidence 回填 |

当前只有 D1–D4 与 D8 的构建机部分满足；D5 的目标机项、D6、D7 未闭合。
GitHub 上 issue #10/#11 虽已标记 `closed/completed`，仓库内目标机口径仍为
**preview**：不得以“构建机全绿”把 W7/A9/A10 写成 PASS，也不得因 GitHub
已关闭而删除残余阻塞项。

## 4. 闭环状态摘要

完整 19 项（W1–W8、A1–A11）见 [`platform-smoke-matrix.md`](platform-smoke-matrix.md)
§2；23 个 issue #10/#11 场景行见同页 §2.1/§2.2；17 项安装/升级/回滚行见
[`platform-install-smoke.md`](platform-install-smoke.md) §2。三组行的逐行
命令、断言与证据落点见
[`acceptance/platform-coverage-ledger.md`](acceptance/platform-coverage-ledger.md)。
与关闭 issue 直接相关的缺口只有三项：

| ID | 平台 | 当前状态 | 为什么不能关闭 |
|---|---|---|---|
| W7 | Windows | **BLOCKED** | 没有 Windows 10/11 主机、管理员权限和匹配 `wintun.dll`；真实适配器转发未执行 |
| A9 | Android | **NOT RUN** | 没有 arm64 真机与 `taskset`/Perfetto/Doze 场景；绝对性能与省电基线未测 |
| A10 | Android | **BLOCKED** | 没有 arm64 真机或 arm64 AVD；`VpnService` 授权弹窗与真机隧道未执行 |

其余项（W1–W6、W8、A1–A8、A11）已有构建机、打包、主机或模拟器证据，且
`scripts/smoke-platforms.sh` 可一条命令复跑；这些 PASS 不改变上面三项的状态。

## 5. 解除条件与回填方式

| 缺口 | 解除条件 | 执行入口 | 回填位置 |
|---|---|---|---|
| W7 | Windows 10/11 x64、管理员 PowerShell、匹配架构 `wintun.dll`、空闲 `10.99.0.0/24` | `scripts/e2e-windows.ps1` + `scripts/v05-platform-evidence.sh preflight` / `validate --file BUNDLE.json` | `platform-smoke.md` W7、`acceptance/p29-windows-e2e.md` Evidence、[`acceptance/v05-platform-evidence-schema.md`](acceptance/v05-platform-evidence-schema.md) |
| A9 | arm64 真机/AVD、`taskset`、Perfetto、Doze 场景 | `PLATFORMS.md` §6 口径 + `scripts/v05-platform-evidence.sh preflight` / `validate --file BUNDLE.json` | 性能报告 + 硬件/ROM/内核信息 + [`acceptance/v05-platform-evidence-schema.md`](acceptance/v05-platform-evidence-schema.md) |
| A10 | arm64 真机或 arm64 AVD、adb、可人工确认的 VPN 授权 | `scripts/e2e-android.sh --serial <arm64>` + `scripts/v05-platform-evidence.sh preflight` / `validate --file BUNDLE.json` | `android-e2e.md` §6 Evidence、[`acceptance/v05-platform-evidence-schema.md`](acceptance/v05-platform-evidence-schema.md) |

回填时必须写清：设备型号/OS 版本、产物版本与 SHA-256、执行命令、关键日志
token、通过/失败判据。P80 的工具
`scripts/v05-platform-evidence.sh preflight [--json PATH]` 只检测宿主/设备
就绪度并输出 READY/BLOCKED/NOT RUN（绝不输出 PASS）；`validate --file BUNDLE.json`
按 [`acceptance/v05-platform-evidence-schema.md`](acceptance/v05-platform-evidence-schema.md)
校验证据 bundle，默认拒绝 synthetic PASS。只有目标机原始日志通过校验并回填
台账后，才能把 `BLOCKED`/`NOT RUN` 改为 `PASS`；仅重跑构建机脚本或
preflight 不算解除。P81 已把 `emit` 接入
`scripts/e2e-windows.ps1 -EvidenceJson PATH`（W7）与
`scripts/e2e-android.sh --evidence-json PATH`（A10），在 PASS 时生成
bundle；运行后仍须执行 `validate --file BUNDLE.json` 并回填
`platform-smoke-matrix.md` / `platform-coverage-ledger.md` 才能升级状态。
P82 新增 `scripts/v05-platform-evidence.sh report --bundle FILE ...`
（`--directory DIR`、`--json PATH`、`--markdown PATH`）：复用同一校验逻辑
汇总多个 bundle 生成 `tun-cake.v05-platform-evidence-report/v1` 报告并
派生 `evidence_status`/`closure_ready`，但报告中的 `platform_status` 固定
为 W7 `BLOCKED` / A9 `NOT RUN` / A10 `BLOCKED`、`upgrades_status=false`；
报告本身不升级台账，仍须按本页人工回填评审；`preflight`、`emit`、
`validate`、`report` 都不算解除。P83 新增
`scripts/v05-platform-evidence.sh backfill --report REPORT.json [--json PATH]
[--markdown PATH]`：把 `tun-cake.v05-platform-evidence-report/v1` 报告整理成
`tun-cake.v05-platform-evidence-backfill/v1` 人工评审复核单，包含 bundle
路径/SHA-256 与人工检查清单，固定 `platform_status`、
`applied=false`、`upgrades_status=false`；不修改矩阵/台账，只有源报告
`closure_ready` 无错误时才返回 0（`READY_FOR_REVIEW`），否则写出
`INCOMPLETE` 复核单并返回 1。`preflight`、`emit`、`validate`、`report`、
`backfill` 都不算解除。

## 6. 发布物复核（含 legacy 1.x）

`scripts/verify-release-artifacts.sh` 是独立于构建脚本的产物复核入口：

```bash
# 当前 0.x 发布包
scripts/verify-release-artifacts.sh

# legacy 1.x 发布包（历史发布线）
scripts/verify-release-artifacts.sh --version 1.2.0 --strict

# 全部版本
scripts/verify-release-artifacts.sh --all
```

它逐包检查布局（`bin/tun-cake`、`bin/tunbench`、`docs/`、`configs/`、
`scripts/`）、`SHA256SUMS` 成员、ELF/Mach-O/PE、`go version -m` 的内嵌
GOOS/GOARCH、宿主可执行时的 `-version`，以及 Windows zip 不捆绑
`wintun.dll`、Android AAR 的 `classes.jar` 与 `libgojni.so`。报告写入
`dist/artifact-verify-report.md` / `.json`。发布 workflow 在 `make dist`
之后自动执行一次 `--strict`。

1.x 与 0.x 的关系以 [`migration-0.3.0.md`](migration-0.3.0.md) 为准：
`0.3.0` 取代 `1.2.0`/`1.3.0`，但 1.x 包仍作为历史发布物保留验证能力，不因
版本线重置而无法审计。

## 7. 关闭 issue 与回填证据的操作顺序

> issue #10/#11 已在 GitHub 关闭（`completed`，2026-12-12）。若后续补齐目标机
> 证据，按以下顺序更新仓库记录并在对应 issue 下补评论；若发现回归，重新打开
> issue。

1. 在目标设备执行 §5 的入口，保存原始日志与截图。
2. 回填对应 Evidence 文档，并把 `platform-smoke-matrix.md` 的 W7/A9/A10
   状态改为 `PASS`（附证据链接）。
3. 重跑 `scripts/smoke-platforms.sh` 与 `scripts/verify-release-artifacts.sh`，
   确认没有回归。
4. 在 release PR 中引用本页 §2 的结论；只有 D1–D8 全部满足才把目标机行改为
   `PASS`。
5. 若只完成构建机部分，保持仓库内 `BLOCKED`/`NOT RUN`，并在 PR 中写
   “构建机 PASS，目标机 BLOCKED/NOT RUN”；不要因为 GitHub 已关闭就改写为
   目标机完成。

## 8. 非目标

- 不在 P56 内伪造 Windows/Android 真机结果。
- 不把 macOS 纳入 TUN 数据面闭环；当前仅 CLI/tunbench。
- 不改变 0.x 与 1.x 的版本线规则；迁移语义仍以 `migration-0.3.0.md` 为准。

## 9. P84 补充：报告与复核单离线审计

P84 新增只读审计入口：

```sh
scripts/v05-platform-evidence.sh audit --report REPORT.json \
  [--packet BACKFILL.json] [--json PATH] [--markdown PATH]
```

它核对已保存的 `tun-cake.v05-platform-evidence-report/v1` 报告及可选
`tun-cake.v05-platform-evidence-backfill/v1` 复核单与磁盘 bundle 文件：
检查 bundle 是否存在、SHA-256 是否漂移（hash drift）、报告/复核单是否保持
W7 `BLOCKED` / A9 `NOT RUN` / A10 `BLOCKED`、`upgrades_status=false`、
`applied=false`、`review_required=true`，以及 `closure_ready`、复核单
`source_report`/entries/bundle 引用是否与源报告一致，并写出
`tun-cake.v05-platform-evidence-audit/v1` JSON/Markdown。无问题的闭环输入
返回 0（`PASS`）；漂移、不安全或未闭环仍写出 `FAIL` 审计并返回 1；不可读
或 schema 错误返回 2。审计不修改 `platform-smoke-matrix.md`、
`platform-coverage-ledger.md`、源报告或复核单；`PASS` 只证明保存的证据包
与当前文件一致，仍须按 §5 人工回填评审，不能替代目标机原始日志。
