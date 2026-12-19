# tun-cake 已知问题清单

> 更新：2026-12-19 · 版本 `0.5.0` · 基线 `main` `e38ebc3`（P82 平台 squash 后；P83 恢复规范编号；P82 平台验收基线 `5970d31` + 重排 `ebfb4a2`）
> 本轮复核：[`docs/acceptance/p83-v05-08-evidence-backfill.md`](acceptance/p83-v05-08-evidence-backfill.md)（P83 V05-08 证据回填复核单：`backfill` 子命令，固定 `platform_status`、`applied=false`、`upgrades_status=false`）
> 同轮复核：[`docs/acceptance/p82-par-platform.md`](acceptance/p82-par-platform.md)（P82 复核：Windows/Android 平台验收与契约刷新，基线 `5970d31` + 重排 `ebfb4a2`，含 `docs/benchmarks.md` §37 与 V05 设计 §5/§6 平台矩阵复核）
> 同轮复核：[`docs/acceptance/p82-v05-08-evidence-aggregation.md`](acceptance/p82-v05-08-evidence-aggregation.md)（P82 V05-08 证据 bundle 聚合与闭环报告：`report` 子命令，恢复 P82 复核规范编号，固定 `platform_status`、`upgrades_status=false`）
> 同轮复核：[`docs/acceptance/p81-par-platform.md`](acceptance/p81-par-platform.md)（P81 Windows/Android 平台验收与契约刷新，含 `docs/benchmarks.md` §36 与 V05 设计 §5/§6 平台矩阵复核）
> 同轮复核：[`docs/acceptance/p81-v05-08-evidence-capture.md`](acceptance/p81-v05-08-evidence-capture.md)（P81 V05-08 目标机证据采集接入：emit + e2e `-EvidenceJson`/`--evidence-json`）
> 同轮复核：[`docs/acceptance/p80-v05-08-platform-evidence.md`](acceptance/p80-v05-08-platform-evidence.md)（P80 V05-08 平台闭环证据 preflight/validator 工具）
> 同轮复核：[`docs/acceptance/p80-par-platform.md`](acceptance/p80-par-platform.md)（P80 Windows/Android 平台验收与契约刷新，含 `docs/benchmarks.md` §35 与 V05 设计 §5/§6 平台矩阵复核）
> 本轮复核：[`docs/acceptance/p79-v05-07-docs-migration-release.md`](acceptance/p79-v05-07-docs-migration-release.md)（P79 V05-07 文档、迁移、发布与 vendored tracekit `v0.5.0` 重新固定）
> 本轮复核：[`docs/acceptance/p79-par-platform.md`](acceptance/p79-par-platform.md)（P79 Windows/Android 平台验收与契约刷新，含 `docs/benchmarks.md` §34 与 V05 设计 §6 平台矩阵复核）
> 上一轮复核：[`docs/acceptance/p78-par-platform.md`](acceptance/p78-par-platform.md)（P78 Windows/Android 平台验收与契约刷新，含 `docs/benchmarks.md` §32 与 V05 设计 §6 平台矩阵复核）
> 上一轮复核：[`docs/acceptance/p78-v05-06-performance-capacity.md`](acceptance/p78-v05-06-performance-capacity.md)（P78 V05-06 性能与容量守卫，含 `docs/benchmarks.md` §33）
> 同轮复核：[`docs/acceptance/p77-par-platform.md`](acceptance/p77-par-platform.md)（恢复被 P77 V05-05 squash 覆盖的 P77 Windows/Android 平台验收与契约刷新记录，含 `docs/benchmarks.md` §31 与 V05 设计 §6 平台矩阵复核）
> 同轮复核：[`docs/acceptance/p77-v05-05-runtime-jsonl.md`](acceptance/p77-v05-05-runtime-jsonl.md)（P77 V05-05 运行时 JSONL 只读批量导出与对齐，含 golden 语料）
> 上一轮复核：[`docs/acceptance/p76-par-win-android-contract-bench.md`](acceptance/p76-par-win-android-contract-bench.md)（Windows/Android 契约与基准基线，含 `docs/benchmarks.md` §30）
> 上一轮复核：[`docs/acceptance/p75-par-win-android-contract-bench.md`](acceptance/p75-par-win-android-contract-bench.md)（Windows/Android 契约与基准基线，含 `docs/benchmarks.md` §29）
> 上一轮复核：[`docs/acceptance/p75-v05-03-trace-export.md`](acceptance/p75-v05-03-trace-export.md)（P75 V05-03 trace export）
> 上一轮复核：[`docs/acceptance/p74-par-win-android-contract-docs.md`](acceptance/p74-par-win-android-contract-docs.md)（Windows/Android 契约与验收基线，含 `docs/benchmarks.md` §28）
> 上一轮复核：[`docs/acceptance/p74-v05-02-trace-cache-observability.md`](acceptance/p74-v05-02-trace-cache-observability.md)（P74 V05-02 trace 缓存可观测，`status`/`/metrics` 计数与磁盘预算）
> 上一轮复核：[`docs/acceptance/p73-par-win-android-contract-bench.md`](acceptance/p73-par-win-android-contract-bench.md)（Windows/Android 契约与基准基线，含 `docs/benchmarks.md` §27）
> 上一轮复核：[`docs/acceptance/p73-v05-01-trace-cache-config.md`](acceptance/p73-v05-01-trace-cache-config.md)（V05-01 trace 缓存配置面）
> 上一轮复核：[`docs/acceptance/p72-par-win-android-acceptance.md`](acceptance/p72-par-win-android-acceptance.md)（Windows/Android 跨平台验收与契约回归）
> 上一轮复核：[`docs/acceptance/p71-release-regression.md`](acceptance/p71-release-regression.md)（Windows / Android / TUN / soak 发布回归）
> 上一轮复核：[`docs/acceptance/p70-product-flow.md`](acceptance/p70-product-flow.md)（安装到首次抓包产品走查）
> 上一轮基准复核：[`docs/acceptance/p69-bench-iter.md`](acceptance/p69-bench-iter.md)（基准与索引整理）
> 上一轮复核：[`docs/acceptance/p70-platform-closure.md`](acceptance/p70-platform-closure.md)（平台收尾与 TUN 回归）
> 上一轮基准：[`docs/acceptance/p69-bench-iter.md`](acceptance/p69-bench-iter.md)（基线 `371def4`）
> 平台复核：[`docs/acceptance/tc-next-platform.md`](acceptance/tc-next-platform.md)、
> [`docs/acceptance/platform-coverage-ledger.md`](acceptance/platform-coverage-ledger.md)
> 上一轮记录（基线 `cd1cf6e`）：[`docs/acceptance/deepen-11-platform-release.md`](acceptance/deepen-11-platform-release.md)
> P61 首次索引：[`docs/acceptance/p61-release-regression.md`](acceptance/p61-release-regression.md)
> 状态词与 [`docs/platform-smoke-matrix.md`](platform-smoke-matrix.md) 一致：
> `PASS` / `BLOCKED` / `NOT RUN` / `SKIP`。

本文件把散落在 `CHANGELOG.md`、`docs/RELEASE.md` §5、`docs/PLATFORMS.md` 和
平台验收记录里的“还没做到/故意不做”集中成一份可复核清单。它只记录**当前
当前 0.5.0 基线**的事实：构建机 PASS、交叉编译 PASS 或打包 PASS 都不代表目标机
PASS。发布回归（P61 起）每次复核本表，状态变化必须同时更新对应证据链接。

## 1. 目标机阻塞项（发布门禁未关闭）

| ID | 范围 | 现象 / 限制 | 影响 | 状态 | 证据 / 复跑入口 |
|---|---|---|---|---|---|
| KI-01 | Windows 真机 | W7 真实 Wintun 转发未在 Windows 10/11 + 管理员 + 匹配 `wintun.dll` 上执行 | Windows 数据面只由 fake-ring/包边界主机测试覆盖，真机转发未验收 | `BLOCKED` | [`acceptance-windows.md`](acceptance-windows.md) W7；`scripts/e2e-windows.ps1` |
| KI-02 | Android 真机 | A10 无 arm64 真机 / arm64 AVD，`scripts/e2e-android.sh` 未在设备上执行 | 真机 VPN 授权、射频与厂商 ROM 行为未验收；主机 fd/断流/重连只算等价覆盖 | `BLOCKED` | [`acceptance-android.md`](acceptance-android.md) A10；[`android-e2e.md`](android-e2e.md) |
| KI-03 | Android 生命周期/性能 | A9 目标机安装、升级、回滚与单核 pps/队列时延/Doze 基线未跑 | 不能对 Android 容量、省电或升级路径作承诺 | `NOT RUN` | [`acceptance-android.md`](acceptance-android.md) A9；[`platform-install-smoke.md`](platform-install-smoke.md) |
| KI-04 | Android 交互 | 首次 VPN 屏幕授权弹窗、厂商 ROM/内核差异未覆盖（CI 用 `appops` 仅作快捷方式） | 以 `appops` 代替人工授权的结论不能外推到真实用户路径 | `NOT RUN` | [`android-e2e.md`](android-e2e.md) §6 |

关闭规则：必须有目标设备上的原始报告（脚本、时间、设备/ROM/SoC、关键
计数），并把本表状态、平台矩阵和验收记录一起更新；只改本文件不算关闭。

P69 复核（基线 `371def4`）：KI-01…KI-04 仍无目标机证据，状态保持
`BLOCKED`/`NOT RUN`，不静默升级。

P70 复核（基线 `d09da8e`）：把首次抓包拆成 Windows 的 W-P1…W-P8 与
Android 的 A-P1…A-P6 截图清单后，KI-01…KI-04 仍无目标机证据：模拟器画面
读回全黑只影响截图证据，不改变状态。KI-01/KI-02 继续 `BLOCKED`，
KI-03/KI-04 继续 `NOT RUN`；记录见
[`docs/acceptance/p70-product-flow.md`](acceptance/p70-product-flow.md)。
P70 收尾（基线 `d09da8e`）：GitHub 上 issue #10/#11 已于 2026-12-12 关闭
（`completed`），但 KI-01…KI-04 仍无目标机证据，状态保持
`BLOCKED`/`NOT RUN`。本轮只刷新 Windows 构建机、Android x86_64 模拟器、
真实 TUN `acceptance` 与 600 s quick soak 证据；GitHub 关闭状态不改变本表
的关闭规则。

P71 复核（基线 `04b26a1`）：在 P70 合入后的最新 `main` 上重跑发布回归。
Windows 构建机/打包 `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、
Wine `SKIP`，zip 4,244,838 B），Android x86_64 模拟器 8 阶段 PASS
（`traffic_packets=1998`、`reconnect_traffic_packets=1998`，A10 `BLOCKED`），
真实 TUN 四场景与 600 s quick soak PASS。KI-01…KI-04 的目标机证据仍为空：
KI-01/KI-02 继续 `BLOCKED`，KI-03/KI-04 继续 `NOT RUN`；A9 保持 `NOT RUN`，
A10 保持 `BLOCKED`。记录见
[`docs/acceptance/p71-release-regression.md`](acceptance/p71-release-regression.md)。

P72 复核（基线 `f0d824f`）：在 P71/P70 记录恢复与 W-I5 `i5-netlink` 合入
后的 `main` 上重跑 Windows 构建机/打包与 Android x86_64 模拟器关键路径。
Windows 为 `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、Wine `SKIP`，
24 个 `windows/amd64` 测试二进制，zip 4,535,452 B）；Android x86_64 模拟器
8 阶段 PASS（AAR 4,393,846 B、APK 8,623,721 B、`versionCode=7`，
`traffic_packets=1996`、`reconnect_traffic_packets=1998`，A10 `BLOCKED`、
A9 `NOT RUN`）。KI-01…KI-04 的目标机证据仍为空：KI-01/KI-02 继续
`BLOCKED`，KI-03/KI-04 继续 `NOT RUN`。记录见
[`docs/acceptance/p72-par-win-android-acceptance.md`](acceptance/p72-par-win-android-acceptance.md)。

P73 复核（基线 `e144388`）：在 P72 合入后的 `main` 上实现 v0.5 M0 的
V05-01 trace 缓存配置面（`-trace-capacity` 默认 32768、`-trace-flush` 默认
100ms、启动前校验、仅内存/落盘生命周期与 8 MiB 轮转测试）。本轮不实现
V05-02 的 `status`/`/metrics` 计数，也不改变数据面或目标机证据：KI-01/KI-02
继续 `BLOCKED`，KI-03/KI-04 继续 `NOT RUN`，KI-05…KI-14 状态不变；KI-09
的“不自动删除旧段”仍是运维限制。记录见
[`docs/acceptance/p73-v05-01-trace-cache-config.md`](acceptance/p73-v05-01-trace-cache-config.md)。

P73 复核（基线 `e144388`）：在 P72 M0 设计定稿与 P72 跨平台验收合入后的
`main` 上重跑 Windows 构建机/打包与 Android x86_64 模拟器关键路径。
Windows 为 `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、Wine `SKIP`，
24 个 `windows/amd64` 测试二进制，zip 4,551,689 B / 111 条目）；Android
x86_64 模拟器 8 阶段 PASS（`traffic_packets=1998`、
`reconnect_traffic_packets=1998`，AAR 7 条目、APK 8,623,713 B、
`versionCode=7`，A10 `BLOCKED`、A9 `NOT RUN`）。KI-01…KI-04 的目标机证据
仍为空：KI-01/KI-02 继续 `BLOCKED`，KI-03/KI-04 继续 `NOT RUN`。记录见
[`docs/acceptance/p73-par-win-android-contract-bench.md`](acceptance/p73-par-win-android-contract-bench.md)；
墙钟耗时等验收基线见 `docs/benchmarks.md` §27（不是吞吐基准），本轮未重跑
真实 TUN/soak。

P74 V05-02 复核（基线 `51fb7b0`）：在 P73 平台基线合入后的 `main` 上把
trace 缓存容量/已用/丢弃/截断/写入/写错误/拒绝/分段数与磁盘文件数/字节数
接入 `status`（`trace` 对象）与 `/metrics`（13 个 `tun_cake_trace_*` 指标），
计数与 `tracekit.Stats()` 对账；`-trace-dir ""` 时磁盘计数恒为 0，目录扫描
只读且失败不阻塞快照。KI-09 的“轮转不自动删除旧段”仍是运维限制，文档给出
磁盘预算与外部轮转口径；KI-01/KI-02 继续 `BLOCKED`，KI-03/KI-04 继续
`NOT RUN`（W7/A9/A10 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`）。记录见
[`docs/acceptance/p74-v05-02-trace-cache-observability.md`](acceptance/p74-v05-02-trace-cache-observability.md)。

P74 复核（基线 `51fb7b0` + 恢复提交 `42274b1`）：先恢复被 P73 squash 合并
覆盖的 V05-01 文档条目（`CHANGELOG`/`RELEASE`/`ROADMAP`/验收与契约索引），
再重跑 Windows 构建机/打包与 Android x86_64 模拟器关键路径。Windows 为
`PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、Wine `SKIP`，24 个
`windows/amd64` 测试二进制，zip 4,574,057 B / 113 条目）；Android x86_64
模拟器 8 阶段 PASS（`traffic_packets=1998`、
`reconnect_traffic_packets=1997`，AAR 7 条目、APK 8,623,705 B、
`versionCode=7`，A10 `BLOCKED`、A9 `NOT RUN`）。KI-01…KI-04 的目标机证据
仍为空：KI-01/KI-02 继续 `BLOCKED`，KI-03/KI-04 继续 `NOT RUN`。记录见
[`docs/acceptance/p74-par-win-android-contract-docs.md`](acceptance/p74-par-win-android-contract-docs.md)；
墙钟耗时等验收基线见 `docs/benchmarks.md` §28（不是吞吐基准），本轮未重跑
真实 TUN/soak。

P75 V05-03 复核（基线 `2993d45`）：实现只读 `tun-cake trace export` 子命令，
复用 tracekit `Files`/`QueryFilter`/`Scan` 语义单遍流式导出，支持
`json-array`/`csv`/`logfmt`、过滤、时间窗、`--limit`/`--skip-bad` 与 `-o`；
不修改输入文件或 mtime，`-o` 不覆盖输入分段。数据面、事件词汇、NDJSON/
运行时 JSONL schema、默认值、版本 `0.4.0` 与 W7/A9/A10
`BLOCKED`/`NOT RUN`/`BLOCKED` 均未改变；不实现 V05-04 聚合/golden 或
V05-05 运行时 JSONL。记录见
[`docs/acceptance/p75-v05-03-trace-export.md`](acceptance/p75-v05-03-trace-export.md)。

P75 复核（基线 `2993d45` + 恢复提交 `b38242b`）：先恢复被 P74 squash 合并
覆盖的 V05-02 文档条目（`CHANGELOG`/`RELEASE`/`ROADMAP`/验收与契约索引），
再重跑 Windows 构建机/打包与 Android x86_64 模拟器关键路径。Windows 为
`PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、Wine `SKIP`，24 个
`windows/amd64` 测试二进制，zip 4,599,906 B / 115 条目，14.360 s）；Android
x86_64 模拟器 8 阶段 PASS（`traffic_packets=561`、
`reconnect_traffic_packets=1998`，AAR 7 条目 / 落盘 4,393,689 B、APK
8,623,721 B、`versionCode=7`，A10 `BLOCKED`、A9 `NOT RUN`，113.277 s）。
KI-01…KI-04 的目标机证据仍为空：KI-01/KI-02 继续 `BLOCKED`，KI-03/KI-04
继续 `NOT RUN`。记录见
[`docs/acceptance/p75-par-win-android-contract-bench.md`](acceptance/p75-par-win-android-contract-bench.md)；
墙钟耗时等验收基线见 `docs/benchmarks.md` §29（不是吞吐基准），本轮未重跑
真实 TUN/soak。

P76 复核（基线 `ce25132` + 恢复提交 `1e4d520`）：先恢复被 P75 squash 合并
覆盖的 V05-03 文档条目（`CHANGELOG`/`RELEASE` §3.34/`ROADMAP` §1.44/
known-issues/验收索引；P75 平台基线顺延为 §3.35/§1.45），再重跑 Windows
构建机/打包与 Android x86_64 模拟器关键路径。Windows 为
`PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、Wine `SKIP`，25 个
`windows/amd64` 测试二进制，zip 4,655,909 B / 117 条目，11.242 s）；Android
x86_64 模拟器 8 阶段 PASS（`traffic_packets=1718`、
`reconnect_traffic_packets=1957`，AAR 7 条目 / 落盘 4,393,446 B / 脚本
4,393,409 B、APK 8,623,497 B、`versionCode=7`，A10 `BLOCKED`、A9
`NOT RUN`，72.522 s）。KI-01…KI-04 的目标机证据仍为空：KI-01/KI-02 继续
`BLOCKED`，KI-03/KI-04 继续 `NOT RUN`。记录见
[`docs/acceptance/p76-par-win-android-contract-bench.md`](acceptance/p76-par-win-android-contract-bench.md)；
墙钟耗时等验收基线见 `docs/benchmarks.md` §30（不是吞吐基准），本轮未重跑
真实 TUN/soak。

P77 复核（基线 `7ea2803`，P76 与 V05-04 合入后）：在干净工作区重跑
Windows 构建机/打包与 Android x86_64 模拟器关键路径。Windows 为
`PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、Wine `SKIP`，25 个
`windows/amd64` 测试二进制，zip 4,689,220 B / 119 条目，15.221 s）；
Android x86_64 模拟器 8 阶段 PASS（`traffic_packets=2096`、
`reconnect_traffic_packets=1998`，AAR 7 条目 / 落盘 4,393,790 B / 脚本
4,393,652 B、APK 8,623,465 B、`versionCode=7`，A10 `BLOCKED`、A9
`NOT RUN`，64.688 s）。V05 设计 §6 平台矩阵补齐 V05-01/V05-03/V05-04
纯 Go 边界、AAR 不打包 CLI/export、x86_64 模拟器行与 Linux/arm64、macOS、
未验证 ABI 说明。KI-01…KI-04 的目标机证据仍为空：KI-01/KI-02 继续
`BLOCKED`，KI-03/KI-04 继续 `NOT RUN`。记录见
[`docs/acceptance/p77-par-platform.md`](acceptance/p77-par-platform.md)；
墙钟耗时等验收基线见 `docs/benchmarks.md` §31（不是吞吐基准），本轮未重跑
真实 TUN/soak。该条由 P78 分支从 `a10c467` 恢复（P77 V05-05 squash 覆盖）。

P77 V05-05 实现复核（基线 `7ea2803`）：V05-05 已由 P77 实现，
`tun-cake trace export --runtime FILE` 单独读取 `tun-cake.runtime/v1` JSONL，
复用 V05-03/V05-04 的只读流式导出、过滤与聚合，不把运行时 JSONL 混入
tracekit `.ndjson` 扫描；按 `trace_id` 与时间窗对齐，保留 `counter_reset`
并标注 `sequence_gap`/`sequence_missing`，字段顺序与 CSV 表头由
`tests/contract/testdata/v05/golden-runtime/` golden 固定。记录见
[`docs/acceptance/p77-v05-05-runtime-jsonl.md`](acceptance/p77-v05-05-runtime-jsonl.md)。
版本保持 `0.4.0`，W7/A9/A10 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`；本轮未运行
目标机，KI-01…KI-04 状态不变，导出仍为只读且不改变队列预算/吞吐口径。

P81 复核（基线 `131ce62`）：清理合并产生的重复 P79/P80 章节并恢复被 P80
平台 squash 覆盖的 P80 V05-08 文档/索引记录，恢复规范编号：P79 平台
`RELEASE` §3.41 / `ROADMAP` §1.51，P79 V05-07 §3.42 / §1.52，P80 V05-08
工具 §3.43 / §1.53，P80 平台从重复的 §3.43 / §1.53 移至 §3.44 / §1.54；
`docs/benchmarks.md` §35 不变。新增
`scripts/v05-platform-evidence.py emit` 与
`scripts/e2e-windows.ps1 -EvidenceJson` / `scripts/e2e-android.sh
--evidence-json` 证据 bundle 采集；记录见
[`docs/acceptance/p81-v05-08-evidence-capture.md`](acceptance/p81-v05-08-evidence-capture.md)。
版本仍为 `0.5.0`、`versionCode=8`；Linux GA，Windows/Android preview，
W7/A9/A10 保持 `BLOCKED`/`NOT RUN`/`BLOCKED`。

P82 复核（基线 `5970d31`）：P81 平台 squash 合并再次覆盖了 P81 V05-08 与
P79/P80 记录并倒置编号；本轮恢复规范编号（P79 平台 `RELEASE` §3.41 /
`ROADMAP` §1.51、P79 V05-07 §3.42 / §1.52、P80 V05-08 §3.43 / §1.53、
P80 平台 §3.44 / §1.54、P81 V05-08 §3.45 / §1.55、P81 平台 §3.46 /
§1.56、P82 §3.47 / §1.57）和所有被覆盖的验收/契约索引。新增
`scripts/v05-platform-evidence.py report`（`scripts/v05-platform-evidence.sh
report`）：校验多个 bundle 并生成 `tun-cake.v05-platform-evidence-report/v1`
JSON/Markdown 报告，派生 `evidence_status`/`closure_ready`，但仓库
`platform_status` 固定为 W7 `BLOCKED` / A9 `NOT RUN` / A10 `BLOCKED` 且
`upgrades_status=false`；非法/重复/未知/synthetic PASS 保持基线并返回 1。
记录见 [`docs/acceptance/p82-v05-08-evidence-aggregation.md`](acceptance/p82-v05-08-evidence-aggregation.md)；
本轮未生成目标机证据，版本保持 `0.5.0`，KI-01…KI-04 状态不变。

P81 平台复核（基线 `131ce62` + 重排提交 `069d913`）：恢复被 P80 平台
squash 覆盖的 V05-08 记录与 schema 链接，并统一规范编号（P82 复核恢复
保留：P79 平台 §3.41/§1.51、P79 V05-07 §3.42/§1.52、P80 V05-08
§3.43/§1.53、P80 平台 §3.44/§1.54、P81 V05-08 §3.45/§1.55、本 P81 平台
§3.46/§1.56）；在 0.5.0（Android `versionCode=8`）的干净工作区
（`commit=069d91383288`、Android `dirty=false`）重跑 Windows 构建机/打包与
Android x86_64 模拟器关键路径：Windows 为 `PASS_WITH_BLOCKED`（W0–W6/W8
PASS、W7 `BLOCKED`、Wine `SKIP`，25 个 `windows/amd64` 测试二进制，zip
4,796,409 B / 130 条目，16.236 s）；Android 模拟器 8 阶段 PASS
（`traffic_packets=1998`、`reconnect_traffic_packets=1998`、fd 112→111→119，
AAR 7 条目 / 最终落盘 4,435,653 B / 脚本 4,435,587 B、APK 8,693,085 B、
`versionCode=8`，A10 `BLOCKED`、A9 `NOT RUN`，98.818 s）。V05 设计 §5/§6
补齐 V05-08 preflight/validator 口径（`preflight` 只报告 READY/BLOCKED/NOT
RUN 且不输出 PASS，`validate` 默认拒绝 synthetic PASS，工具不进入 AAR/CLI，
host-only §33/§34/§35/§36 观测口径）；`docs/benchmarks.md` §36 为验收基线
观测（不是吞吐基准）。W7/A9/A10 保持 `BLOCKED`/`NOT RUN`/`BLOCKED`，版本
保持 `0.5.0`。记录见
[`docs/acceptance/p81-par-platform.md`](acceptance/p81-par-platform.md)。

P80 复核（基线 `0b579d3`）：先恢复被 P79 平台 squash 合并覆盖的 P79
V05-07 记录（`CHANGELOG` `[0.5.0]` / `RELEASE` §3.42 / `ROADMAP` §1.52 /
验收与设计索引），P79 平台保持 `RELEASE` §3.41 / `ROADMAP` §1.51，
`docs/benchmarks.md` §34 不变。随后新增 V05-08 目标机证据工具
`scripts/v05-platform-evidence.sh`（`preflight` 只报告 READY/BLOCKED/NOT RUN，
`validate` 校验目标机 bundle 的机器/产物 SHA-256/命令/原始日志 token，默认
拒绝 synthetic PASS）与
[`docs/acceptance/v05-platform-evidence-schema.md`](acceptance/v05-platform-evidence-schema.md)；
记录见 [`docs/acceptance/p80-v05-08-platform-evidence.md`](acceptance/p80-v05-08-platform-evidence.md)。
版本仍为 `0.5.0`、`versionCode=8`；Linux 仍为 GA，Windows/Wintun 与
Android VpnService 仍为 preview，W7/A9/A10 保持
`BLOCKED`/`NOT RUN`/`BLOCKED`，KI-01…KI-04 状态不变。

P78 复核（基线 `57fbf0e` + 恢复提交 `a10c467`）：先恢复被 P77 V05-05
squash 合并覆盖的 P77 平台文档/索引条目（P77 平台回到 `RELEASE` §3.37 /
`ROADMAP` §1.47，V05-05 顺延为 §3.38 / §1.48），再在干净工作区重跑
Windows 构建机/打包与 Android x86_64 模拟器关键路径。Windows 为
`PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、Wine `SKIP`，25 个
`windows/amd64` 测试二进制，zip 4,721,813 B / 121 条目，13.452 s）；Android
x86_64 模拟器 8 阶段 PASS（`traffic_packets=1998`、
`reconnect_traffic_packets=1998`、fd 112→114→119，AAR 7 条目 / 最终落盘
4,393,614 B / 脚本 4,393,704 B、APK 8,623,417 B、`versionCode=7`，A10
`BLOCKED`、A9 `NOT RUN`，82.042 s）。KI-01…KI-04 的目标机证据仍为空：
KI-01/KI-02 继续 `BLOCKED`，KI-03/KI-04 继续 `NOT RUN`。记录见
[`docs/acceptance/p78-par-platform.md`](acceptance/p78-par-platform.md)；
墙钟耗时等验收基线见 `docs/benchmarks.md` §32（不是吞吐基准），本轮未重跑
真实 TUN/soak。V05 设计 §6 平台矩阵已补齐 V05-02、V05-05 `--runtime FILE`/
`tun-cake.runtime/v1`/golden-runtime 与 AAR/CLI 边界说明，目标机状态未变。P79 恢复时 P78 V05-06 顺延为 `docs/benchmarks.md` §33。

P78 V05-06 复核（基线 `57fbf0e`）：V05-01…V05-05 已由 P73–P77 实现，
P78 补齐性能与容量守卫：新增 `BenchmarkTraceHotPath`（trace 关/开、
32768/65536 与 flush 开关）并把 trace 32768/65536 纳入
`TestPerfRegressionBudget`；所有热路径预算项与基准保持 0 allocs/op，§26
既有 6 项最大变化 +7.8%（无 >10% 回退）。仅内存 ring 固定槽位实测 360 B：
默认 32768 预分配约 11.25 MiB、显式 65536 约 22.5 MiB、启动上限
`1<<20` 约 360 MiB；`-trace-dir ""` 零磁盘且不启动后台 flush goroutine，
`-trace-dir DIR` 才后台 drain，分段仍为 8 MiB 且不自动删除（KI-09）。
KI-01/KI-02 继续 `BLOCKED`，KI-03/KI-04 继续 `NOT RUN`；W7/A9/A10 仍为
`BLOCKED`/`NOT RUN`/`BLOCKED`，版本 `0.4.0`、Android `versionCode=7`
未变。本轮未重跑真实 TUN/soak 或目标机。记录见
[`docs/acceptance/p78-v05-06-performance-capacity.md`](acceptance/p78-v05-06-performance-capacity.md)
与 [`docs/benchmarks.md`](benchmarks.md) §33；已知限制口径不变，体积/
内存上界不构成目标机容量承诺。

P79 复核（基线 `2f58f0c` + 恢复提交 `2d6ae38`）：先恢复被 P78 V05-06
squash 合并覆盖的 P78 平台文档/索引条目（P78 平台回到 `RELEASE` §3.39 /
`ROADMAP` §1.49 / `docs/benchmarks.md` §32，P78 V05-06 顺延为 §3.40 /
§1.50 / §33），再在干净工作区重跑 Windows 构建机/打包与 Android x86_64
模拟器关键路径。Windows 为 `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7
`BLOCKED`、Wine `SKIP`，25 个 `windows/amd64` 测试二进制，zip 4,744,420 B /
123 条目，19.380 s）；Android x86_64 模拟器 8 阶段 PASS
（`traffic_packets=1998`、`reconnect_traffic_packets=1998`、fd
112→115→121，AAR 7 条目 / 最终落盘 4,394,374 B / 脚本 4,394,413 B、APK
8,624,161 B、`versionCode=7`，A10 `BLOCKED`、A9 `NOT RUN`，108.323 s）。
V05 设计 §6 平台矩阵已补齐 V05-06 零分配/容量/flush/仅内存边界与 V05-08
平台闭环轨道说明（§33/§34 为主机侧观测，非目标机性能证据）。KI-01…KI-04
的目标机证据仍为空：KI-01/KI-02 继续 `BLOCKED`，KI-03/KI-04 继续
`NOT RUN`。记录见 [`docs/acceptance/p79-par-platform.md`](acceptance/p79-par-platform.md)；
墙钟耗时等验收基线见 `docs/benchmarks.md` §34（不是吞吐基准），本轮未重跑
真实 TUN/soak。

P79 V05-07 复核（基线 `2f58f0c`）：V05-01…V05-06 已由 P73–P78 实现。
P79 在功能冻结后统一同步文档并切 0.5.0：README、`observability.md`、
`troubleshooting.md`、`cli.md`、manual 索引、`PLATFORMS.md` 与
`platform-install-smoke.md` 使用同一套 trace 口径；新增
[`docs/release-notes/0.5.0.md`](release-notes/0.5.0.md)、
[`docs/migration-0.5.0.md`](migration-0.5.0.md) 与 0.5.0 发布前清单；
`third_party/tracekit` 从预发布 `0.3.0` 快照重新固定到上游 tag `v0.5.0`
(`2b84863672e6506101ecdc40b175b30f8fccb9f3`)，既有 V05-04 golden 输出不变。
版本为 `0.5.0`、Android `versionCode=8`；Linux 仍为 GA，Windows/Wintun 与
Android VpnService 仍为 preview，W7/A9/A10 保持
`BLOCKED`/`NOT RUN`/`BLOCKED`，KI-01…KI-04 状态不变。

P78 复核（基线 `57fbf0e` + 恢复提交 `a10c467`）：先恢复被 P77 V05-05
squash 合并覆盖的 P77 平台文档/索引条目（P77 平台回到 `RELEASE` §3.37 /
`ROADMAP` §1.47，V05-05 顺延为 §3.38 / §1.48），再在干净工作区重跑
Windows 构建机/打包与 Android x86_64 模拟器关键路径。Windows 为
`PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、Wine `SKIP`，25 个
`windows/amd64` 测试二进制，zip 4,721,813 B / 121 条目，13.452 s）；Android
x86_64 模拟器 8 阶段 PASS（`traffic_packets=1998`、
`reconnect_traffic_packets=1998`、fd 112→114→119，AAR 7 条目 / 最终落盘
4,393,614 B / 脚本 4,393,704 B、APK 8,623,417 B、`versionCode=7`，A10
`BLOCKED`、A9 `NOT RUN`，82.042 s）。KI-01…KI-04 的目标机证据仍为空：
KI-01/KI-02 继续 `BLOCKED`，KI-03/KI-04 继续 `NOT RUN`。记录见
[`docs/acceptance/p78-par-platform.md`](acceptance/p78-par-platform.md)；
墙钟耗时等验收基线见 `docs/benchmarks.md` §32（不是吞吐基准），本轮未重跑
真实 TUN/soak。V05 设计 §6 平台矩阵已补齐 V05-02、V05-05 `--runtime FILE`/
`tun-cake.runtime/v1`/golden-runtime 与 AAR/CLI 边界说明，目标机状态未变。P79 恢复时 P78 V05-06 顺延为 `docs/benchmarks.md` §33。

P78 V05-06 复核（基线 `57fbf0e`）：V05-01…V05-05 已由 P73–P77 实现，
P78 补齐性能与容量守卫：新增 `BenchmarkTraceHotPath`（trace 关/开、
32768/65536 与 flush 开关）并把 trace 32768/65536 纳入
`TestPerfRegressionBudget`；所有热路径预算项与基准保持 0 allocs/op，§26
既有 6 项最大变化 +7.8%（无 >10% 回退）。仅内存 ring 固定槽位实测 360 B：
默认 32768 预分配约 11.25 MiB、显式 65536 约 22.5 MiB、启动上限
`1<<20` 约 360 MiB；`-trace-dir ""` 零磁盘且不启动后台 flush goroutine，
`-trace-dir DIR` 才后台 drain，分段仍为 8 MiB 且不自动删除（KI-09）。
KI-01/KI-02 继续 `BLOCKED`，KI-03/KI-04 继续 `NOT RUN`；W7/A9/A10 仍为
`BLOCKED`/`NOT RUN`/`BLOCKED`，版本 `0.4.0`、Android `versionCode=7`
未变。本轮未重跑真实 TUN/soak 或目标机。记录见
[`docs/acceptance/p78-v05-06-performance-capacity.md`](acceptance/p78-v05-06-performance-capacity.md)
与 [`docs/benchmarks.md`](benchmarks.md) §33；已知限制口径不变，体积/
内存上界不构成目标机容量承诺。

P79 复核（基线 `2f58f0c` + 恢复提交 `2d6ae38`）：先恢复被 P78 V05-06
squash 合并覆盖的 P78 平台文档/索引条目（P78 平台回到 `RELEASE` §3.39 /
`ROADMAP` §1.49 / `docs/benchmarks.md` §32，P78 V05-06 顺延为 §3.40 /
§1.50 / §33），再在干净工作区重跑 Windows 构建机/打包与 Android x86_64
模拟器关键路径。Windows 为 `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7
`BLOCKED`、Wine `SKIP`，25 个 `windows/amd64` 测试二进制，zip 4,744,420 B /
123 条目，19.380 s）；Android x86_64 模拟器 8 阶段 PASS
（`traffic_packets=1998`、`reconnect_traffic_packets=1998`、fd
112→115→121，AAR 7 条目 / 最终落盘 4,394,374 B / 脚本 4,394,413 B、APK
8,624,161 B、`versionCode=7`，A10 `BLOCKED`、A9 `NOT RUN`，108.323 s）。
V05 设计 §6 平台矩阵已补齐 V05-06 零分配/容量/flush/仅内存边界与 V05-08
平台闭环轨道说明（§33/§34 为主机侧观测，非目标机性能证据）。KI-01…KI-04
的目标机证据仍为空：KI-01/KI-02 继续 `BLOCKED`，KI-03/KI-04 继续
`NOT RUN`。记录见 [`docs/acceptance/p79-par-platform.md`](acceptance/p79-par-platform.md)；
墙钟耗时等验收基线见 `docs/benchmarks.md` §34（不是吞吐基准），本轮未重跑
真实 TUN/soak。

P80 复核（基线 `0b579d3` + 恢复提交 `15a5bb3`）：先恢复被 P79 平台 squash
覆盖的 P79 V05-07 文档/索引条目（P79 平台保持 `RELEASE` §3.41 /
`ROADMAP` §1.51 / `docs/benchmarks.md` §34，V05-07 顺延为 §3.42 / §1.52），
再在 0.5.0（Android `versionCode=8`）的干净工作区（`commit=15a5bb3f05fa`、
Android `dirty=false`）重跑 Windows 构建机/打包与 Android x86_64 模拟器
关键路径。Windows 为 `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、
Wine `SKIP`，25 个 `windows/amd64` 测试二进制，zip 4,776,464 B / 127 条目，
15.791 s）；Android x86_64 模拟器 8 阶段 PASS（`traffic_packets=3969`、
`reconnect_traffic_packets=1998`、fd 110→117→119，AAR 7 条目 / 最终落盘
4,435,613 B / 脚本 4,435,746 B、APK 8,693,077 B、`versionCode=8`，A10
`BLOCKED`、A9 `NOT RUN`，78.137 s）。V05 设计 §5/§6 平台矩阵补齐 V05-07
的 0.5.0 文档/迁移/发布、tracekit v0.5.0 library-only 重新固定与
Linux GA / Windows/Android preview 口径，并保留 V05-08 平台闭环轨道；
`docs/benchmarks.md` §35 为主机/模拟器验收基线观测（不是吞吐基准）。
KI-01…KI-04 的目标机证据仍为空：KI-01/KI-02 继续 `BLOCKED`，
KI-03/KI-04 继续 `NOT RUN`。记录见
[`docs/acceptance/p80-par-platform.md`](acceptance/p80-par-platform.md)；
本轮未重跑真实 TUN/soak，版本保持 `0.5.0`。

P84 复核（基线 `4190752`，append-only）：从最新主线（P83 V05-08 回填复核单
`backfill` 已合入）直接创建 `p84-par-platform`，不改写既有 `RELEASE`
§3.41–§3.49 / `ROADMAP` §1.51–§1.59 / `CHANGELOG` 既有条目顺序 / V05 设计
§5/§6，只追加 §3.50 / §1.60 / `docs/benchmarks.md` §38 / 设计 §8。在
0.5.0（Android `versionCode=8`）的干净工作区
（`commit=4190752838e2`、Android `dirty=false`）重跑 Windows 构建机/打包与
Android x86_64 模拟器关键路径：Windows 为 `PASS_WITH_BLOCKED`（W0–W6/W8
PASS、W7 `BLOCKED`、Wine `SKIP`，25 个 `windows/amd64` 测试二进制，zip
4,839,133 B / 135 条目，27.09 s）；Android 模拟器 8 阶段 PASS
（`traffic_packets=530`、`reconnect_traffic_packets=1998`、stream-loss
`send_errors=0`、fd 112→117→121，AAR 7 条目 / 最终落盘 4,435,664 B / 脚本
4,435,672 B、APK 8,693,077 B、`versionCode=8`，A10 `BLOCKED`、A9 `NOT RUN`，
199.14 s）。平台矩阵追加 §8 明确主线 P83 `backfill` 复核单
（`review_required=true`、`applied=false`、`upgrades_status=false`、固定
`platform_status`，不自动回填台账、不进入 AAR/APK/CLI）与 host-only
§33/§34/§35/§36/§37/§38 观测口径；§38 为主机/模拟器验收基线观测（不是
吞吐基准）。KI-01…KI-04 的目标机证据仍为空：KI-01/KI-02 继续 `BLOCKED`，
KI-03/KI-04 继续 `NOT RUN`。记录见
[`docs/acceptance/p84-par-platform.md`](acceptance/p84-par-platform.md)；
本轮未重跑真实 TUN/soak，版本保持 `0.5.0`。

## 2. 运行期 / 数据面限制（设计如此，不是缺陷）

| ID | 范围 | 现象 / 限制 | 运维建议 | 状态 |
|---|---|---|---|---|
| KI-05 | 引擎模型 | 单 Engine goroutine、单向整形；不是完整转发网关 | 双向链路起两个实例，或按文档接入现有转发面 | 设计限制 |
| KI-06 | 队列预算 | P11 起 `-limit` 与速率×间隔字节预算生效，超限从最长队列丢弃并计入 `buffer_drops` | 按目标积压设置 `-limit`/`-interval`；不要把超限当成内存自动扩容 | 设计限制 |
| KI-07 | DRR 公平性 | 每包 deficit 扫描上限为“常驻流 + 1”；极端多 bulk 流时按轮转服务，per-host 公平为近似值 | 高基数场景用 `-flows` 限制常驻流，或以实测份额为准 | 设计限制 |
| KI-08 | 吞吐上界 | 非整形吞吐与 RSS 依赖 CPU、包长和方向；`docs/benchmarks.md` 的数字不是通用容量承诺 | 用 `scripts/tunbench` 在目标机型复测 | 设计限制 |
| KI-09 | 追踪落盘 | tracekit NDJSON 每 8 MiB 轮转但不自动删除；`-trace-capacity`/`-trace-flush` 只调缓存容量与落盘节奏 | 按事件速率×每行字节估算日增量并加外部保留策略，或用 `-trace-dir ""` 只保留内存 | 设计限制 |

## 3. 验证覆盖缺口（构建机无法替代）

| ID | 范围 | 现象 / 限制 | 本轮状态 | 复跑入口 |
|---|---|---|---|---|
| KI-10 | Windows 原生测试 | 构建机无 Wine，Windows 测试二进制只编译不原生执行 | `SKIP`（原生执行交给 `windows-latest` CI） | `scripts/smoke-windows-build.sh` W3/W6 |
| KI-11 | Android AAR / 模拟器 | 本轮无 `ANDROID_HOME`/gomobile/AVD，AAR 与 x86_64 模拟器 8 阶段未执行 | `SKIP`（沿用 P47/P49 模拟器 PASS 证据） | `scripts/smoke-platforms.sh` A5/A8、`make android-emulator-e2e` |
| KI-12 | macOS | 无 utun 后端，`tunio.Open` 返回 `ErrUnsupported`；macOS 产物只做构建/启动核对 | 构建机 PASS、目标机 `N/A` | [`PLATFORMS.md`](PLATFORMS.md)、`make dist` |
| KI-13 | AAR 可复现性 | gomobile AAR 归档元数据不稳定，不能按 SHA-256 逐字节复现 | 按成员布局/ABI 校验 | `scripts/verify-release-artifacts.sh` |
| KI-14 | 版本序列 | 发布线是 `0.x`：`0.4.0`/`0.5.0` 按 semver 排序低于旧的 `1.2.0`，但按日期取代它 | 已文档化，非缺陷 | [`migration-0.5.0.md`](migration-0.5.0.md) |

## 4. 复核与汇报

每次发布回归至少执行：

```bash
go build ./... && go vet ./... && gofmt -l .
go test -count=1 ./...
go test ./tests/contract -count=1 -v
make verify-version
scripts/smoke-windows-build.sh --no-release
scripts/smoke-platforms.sh --no-android-aar --no-release
```

数据面/性能发布门禁（P69 起每轮基准迭代至少跑一次）：

```bash
taskset -c 0,2,4,6,8,10,12,14 chrt -f 10 \
  env KEEP=1 BENCH_REPEATS=5 BENCH_DURATION=6 BENCH_LAT_DURATION=10 \
  TUNCAKE_BIN=$PWD/bin/tun-cake TUNBENCH_BIN=$PWD/bin/tunbench \
  scripts/bench-tun.sh
sudo E2E_SCENARIOS="shape rtt ecn" TUNCAKE_BIN=$PWD/bin/tun-cake \
  scripts/e2e-tun.sh
go test ./bench -run TestPerfRegressionBudget -count=1 -v
```

基准注意事项（不是缺陷，汇报时必须一起写）：

- **KI-08 的测量面**：吞吐/RSS 随 CPU、包长、方向和共享宿主负载变化，
  §26 的数字只代表这台 i7-12700 + 8 P-core + `chrt -f 10` 的窗口。
- **轻载 p99 尾延迟**：SCHED_FIFO 下 10/100 Mbit 轻载 p99 可在 0.05–14 ms
  间跳动（§24.4、§26.3）；判断回退看同场景 p50、交付速率和丢弃率是否同时
  变化，不要用单次 p99 触发修复。
- **不限速吞吐**：默认调度会受宿主其它基准影响出现双峰，需隔离后再比较。

结论写入 `docs/acceptance/p61-release-regression.md`（或同编号的后续记录，
当前基线的上手走查见 `docs/acceptance/p68-docs-onboarding.md`，基准与索引
整理见 `docs/acceptance/p69-bench-iter.md`，本轮平台收尾与 TUN 回归见
`docs/acceptance/p70-platform-closure.md`），
并检查本表每一条是否仍然成立。状态从 `BLOCKED`/`NOT RUN`/`SKIP` 变成
`PASS` 时，必须附目标环境证据；反方向（例如新发现的回归）也应新增条目而
不是静默删除。历史发布说明中的 `Known limitations` 段落保留原文，本文件是
当前基线的唯一汇总入口。

## 5. v0.5 索引：已知问题与工作包的对应

v0.5 的执行清单见 [`docs/ROADMAP.md`](ROADMAP.md) §3.1（V05-01…V05-08）。
本表只做对应关系，不改变上面任何状态：

| v0.5 工作包 | 关联 KI | 说明 |
|---|---|---|
| V05-01 / V05-02（trace 缓存配置与可观测） | KI-09 | V05-01 已实现配置面、V05-02 已把容量/flush/丢弃/写错误/分段计数接入 `status` 与 `/metrics` 并用 `segment_files`/`segment_bytes` 观察磁盘占用；KI-09 的“轮转不自动删除”仍是运维限制，文档给出磁盘预算与外部轮转口径 |
| V05-03 / V05-04 / V05-05（导出入口与格式） | KI-06、KI-08 | V05-03 已实现只读导出、V05-04 已实现聚合与 golden、V05-05 已由 P77 实现运行时 JSONL 对齐（`--runtime`、重置/序号断档与 golden）；导出只读、流式扫描，不得改变队列预算或吞吐口径 |
| V05-06（性能与容量守卫） | KI-08 | 以 `TestPerfRegressionBudget` + §26 的 5 次均值为回归基线，>10% 回退必须显式归因 |
| V05-07（文档、迁移与发布） | KI-05、KI-14 | 已由 P79 实现：新增 `migration-0.5.0.md`/`release-notes/0.5.0.md`，延续单向整形与 `0.x` 版本序列说明；0.5.0 不得写成 1.x |
| V05-08（平台闭环证据） | KI-01、KI-02、KI-03、KI-04、KI-10、KI-11、KI-12、KI-13 | 只有目标机原始日志能把 W7/A9/A10 改为 PASS；AAR 逐字节复现仍按 KI-13 的成员布局校验 |

维护规则：新增 KI 时同时决定它是否进入上表；状态升级只按 §1 的关闭规则
执行，并在 `docs/acceptance/` 下留原始证据链接。
