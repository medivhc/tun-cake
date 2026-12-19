# 用户视角验收（P16 / P27 / P29 / P38 / P39 / P40 / P41 / P48 / P53 / P55 / P56 / P58 / P59 / P60 / P61 / P62 / P63 / P64 / P65 / P66 / P67 / P68 / P69 / P70 / P71 / P72 / P73 / P74 / P75 / P76 / P77 / P78 / P79 / P80 / P81 / P82 / 深化-11 / tc-next-platform）

本目录回答一个和发布门禁不同的问题：**把 tun-cake 放到真实 TUN 上，用户
能感知的行为是否符合预期？** `scripts/e2e-tun.sh` 验证模块契约（整形速率、
per-tin 参数、ECN、limit），这里用三个可复述的 Linux 用户故事验证组合
行为；Android VpnService 的真机关键路径与主机侧等价覆盖见
[android-e2e.md](android-e2e.md)。

- Linux 运行入口：[`scripts/user-acceptance.sh`](../../scripts/user-acceptance.sh)
- Linux 最近一次报告：[2026-12-12-p16.md](2026-12-12-p16.md)
- Android 最近一次验收：[android-e2e.md](android-e2e.md)（主机侧 PASS、真机 BLOCKED）
- Android 模拟器 E2E 复跑（P49）：[p49-android-e2e-refresh.md](p49-android-e2e-refresh.md)
- Windows/Android 接入冒烟：[platform-smoke.md](../platform-smoke.md)
- 0.4.0 发布后回归（P59）：[p59-post-release.md](p59-post-release.md)
- Windows/Android 兼容性收尾（P60）：[p60-win-android-compat.md](p60-win-android-compat.md)
- 0.4.0 发布回归（P61）：[p61-release-regression.md](p61-release-regression.md)
- Win/Android 回归矩阵与 v0.5 拆解（P62）：[p62-compat-roadmap.md](p62-compat-roadmap.md)
- 发布前文档包（P63）：[p63-docs.md](p63-docs.md)
- Wintun 适配器身份稳定性（P64）：[p64-platform-support.md](p64-platform-support.md)
- 主线续段回归（P65）：[p65-mainline-refresh.md](p65-mainline-refresh.md)
- 发布迭代与 README 旅程/CLI 速查（P66）：[p66-release-iter.md](p66-release-iter.md)
- Wintun 身份边界回归与 CLI 速查核对（P67）：[p67-mainline-iter.md](p67-mainline-iter.md)
- 平台适配收尾与 TUN 数据面回归（深化-11）：[deepen-11-platform-release.md](deepen-11-platform-release.md)
- issue #10/#11 覆盖台账（19 canonical + 23 场景 + W-I/A-I）：[platform-coverage-ledger.md](platform-coverage-ledger.md)
- 平台覆盖复核（tc-next-platform）：[tc-next-platform.md](tc-next-platform.md)
- 基准迭代与 v0.5 已知问题索引（P69）：[p69-bench-iter.md](p69-bench-iter.md)
- 安装到首次抓包的产品走查（P70）：[p70-product-flow.md](p70-product-flow.md)
- 平台收尾与 TUN 数据面回归（P70）：[p70-platform-closure.md](p70-platform-closure.md)
- 发布回归 Windows / Android / TUN / soak（P71）：[p71-release-regression.md](p71-release-regression.md)
- Windows/Android 跨平台验收与契约回归（P72）：[p72-par-win-android-acceptance.md](p72-par-win-android-acceptance.md)
- V05-01 trace 缓存配置面（P73）：[p73-v05-01-trace-cache-config.md](p73-v05-01-trace-cache-config.md)
- Windows/Android 契约与基准基线（P73）：[p73-par-win-android-contract-bench.md](p73-par-win-android-contract-bench.md)
- V05-02 trace 缓存可观测（P74）：[p74-v05-02-trace-cache-observability.md](p74-v05-02-trace-cache-observability.md)
- V05-03 trace 只读导出（P75）：[p75-v05-03-trace-export.md](p75-v05-03-trace-export.md)
- V05-04 trace 导出聚合与 golden（P76）：[p76-v05-04-trace-export-golden.md](p76-v05-04-trace-export-golden.md)
- V05-05 运行时 JSONL 对齐（P77）：[p77-v05-05-runtime-jsonl.md](p77-v05-05-runtime-jsonl.md)
- Windows/Android 平台验收与契约刷新（P78）：[p78-par-platform.md](p78-par-platform.md)
- Windows/Android 平台验收与契约刷新（P79）：[p79-par-platform.md](p79-par-platform.md)
- Windows/Android 平台验收与契约刷新（P80）：[p80-par-platform.md](p80-par-platform.md)
- Windows/Android 平台验收与契约刷新（P81）：[p81-par-platform.md](p81-par-platform.md)
- Windows/Android 平台验收与契约刷新（P82）：[p82-par-platform.md](p82-par-platform.md)
- V05-08 证据 bundle 聚合与闭环报告（P82）：[p82-v05-08-evidence-aggregation.md](p82-v05-08-evidence-aggregation.md)
- V05-08 证据回填复核单（P83）：[p83-v05-08-evidence-backfill.md](p83-v05-08-evidence-backfill.md)
- Windows/Android 平台验收与契约刷新（P84）：[p84-par-platform.md](p84-par-platform.md)
- V05-06 性能与容量守卫（P78）：[p78-v05-06-performance-capacity.md](p78-v05-06-performance-capacity.md)
- V05-07 文档、迁移、发布与 tracekit v0.5.0（P79）：[p79-v05-07-docs-migration-release.md](p79-v05-07-docs-migration-release.md)
- V05-08 平台闭环证据工具（P80）：[p80-v05-08-platform-evidence.md](p80-v05-08-platform-evidence.md)
- V05-08 证据 bundle 格式：[v05-platform-evidence-schema.md](v05-platform-evidence-schema.md)
- V05-08 目标机证据采集接入（P81）：[p81-v05-08-evidence-capture.md](p81-v05-08-evidence-capture.md)
- Windows/Android 契约与验收基线（P74）：[p74-par-win-android-contract-docs.md](p74-par-win-android-contract-docs.md)
- V05-03 trace 只读导出（P75）：[p75-v05-03-trace-export.md](p75-v05-03-trace-export.md)
- Windows/Android 契约与基准基线（P75）：[p75-par-win-android-contract-bench.md](p75-par-win-android-contract-bench.md)
- Windows/Android 契约与基准基线（P76）：[p76-par-win-android-contract-bench.md](p76-par-win-android-contract-bench.md)
- Windows/Android 平台验收与契约刷新（P77）：[p77-par-platform.md](p77-par-platform.md)
- W-I5 网络全家桶 tun-cake 侧（issue #14）：[i5-netlink.md](i5-netlink.md)
- 当前已知问题汇总（KI-01…KI-14）：[../known-issues.md](../known-issues.md)
- Windows 冒烟验收记录（P56）：[../acceptance-windows.md](../acceptance-windows.md)
- Android 冒烟验收记录（P56）：[../acceptance-android.md](../acceptance-android.md)
- Windows/Android 平台验收汇总：[platform-acceptance.md](../platform-acceptance.md)
- Windows/Android 安装与升级冒烟：[platform-install-smoke.md](../platform-install-smoke.md)
- Windows/macOS 桌面端打包与产物清单：[desktop-packaging.md](../desktop-packaging.md)
- Android issue #11 已覆盖/未覆盖清单：[android-e2e.md](../android-e2e.md)
- 生成物（不提交）：`dist/user-acceptance-report.md`

## 跨平台验收看板（2026-12-19 · 0.5.0）

> 这里只汇总当前可复现的证据。构建机、交叉编译或打包 PASS 都不代表目标机
> PASS；真实 Wintun 与 Android 设备项以详细清单里的 `BLOCKED` / `NOT RUN`
> 为准。

| 平台/范围 | 构建机 / CI | 产物 / 主机侧证据 | 目标机状态 | 详细清单 |
|---|---|---|---|---|
| Linux amd64/arm64 | `go build/vet/test`、Linux CI | GA 0.5.0；真实 TUN 用户验收见 P16 | **PASS（主机）** | [P16 报告](2026-12-12-p16.md)、[PLATFORMS](../PLATFORMS.md) |
| macOS amd64/arm64 | `darwin/amd64`、`darwin/arm64` 打包 | CLI/tunbench 可启动；`tunio.Open` 仍不支持 | **N/A（仅打包）** | [PLATFORMS](../PLATFORMS.md) |
| Windows amd64 | `windows/amd64` build/vet/测试编译；CI `windows-latest` | P70 复跑 PE32+ zip（4,235,980 B）；Wintun fake-ring / 包边界测试；首次抓包清单 W-P1…W-P8 | **BLOCKED** | [P70 记录](p70-product-flow.md)、[P65 记录](p65-mainline-refresh.md)、[深化-11 记录](deepen-11-platform-release.md)、[tc-next 记录](tc-next-platform.md)、[覆盖台账](platform-coverage-ledger.md)、[接入冒烟](../platform-smoke.md)、[安装冒烟](../platform-install-smoke.md)；缺 Windows/DLL/管理员 |
| Android arm64 | `android/arm64` build/vet/测试编译；AAR/APK | P70 复跑 demo APK + x86_64 模拟器 8 阶段 PASS（`traffic_packets=1998`）与手工 UI 走查；首次抓包清单 A-P1…A-P6 | **BLOCKED（真机）** | [P70 记录](p70-product-flow.md)、[P65 记录](p65-mainline-refresh.md)、[深化-11 记录](deepen-11-platform-release.md)、[tc-next 记录](tc-next-platform.md)、[覆盖台账](platform-coverage-ledger.md)、[接入冒烟](../platform-smoke.md)、[安装冒烟](../platform-install-smoke.md)、[Android E2E](android-e2e.md)；真机待设备，性能 NOT RUN，模拟器截图全黑 |

P71 在 `04b26a1` 上复核同一看板：Windows 构建机/打包仍
`PASS_WITH_BLOCKED`（zip 4,244,838 B，W7 `BLOCKED`、Wine `SKIP`），
Android x86_64 模拟器 8 阶段仍 PASS（`traffic_packets=1998`、
`reconnect_traffic_packets=1998`，A10 `BLOCKED`、A9 `NOT RUN`）。
真实 TUN 四场景与 600 s quick soak 也复跑通过；对比数字与边界见
[`p71-release-regression.md`](p71-release-regression.md)。

P72 在 `f0d824f`（P71/P70 记录恢复 + W-I5 `i5-netlink` 合入后）复核同一
看板：Windows 构建机/打包仍 `PASS_WITH_BLOCKED`（zip 4,535,452 B、24 个
`windows/amd64` 测试二进制，W7 `BLOCKED`、Wine `SKIP`）；Android x86_64
模拟器 8 阶段仍 PASS（`traffic_packets=1996`、
`reconnect_traffic_packets=1998`，AAR 7 条目、APK 8,623,721 B、
`versionCode=7`，A10 `BLOCKED`、A9 `NOT RUN`）。本轮未重跑真实 TUN/soak；
对比数字与边界见
[`p72-par-win-android-acceptance.md`](p72-par-win-android-acceptance.md)。

P73 在 `e144388`（P72 合入后）上实现 v0.5 M0 的 V05-01 trace 缓存配置面：
`-trace-capacity` 默认 `32768`、`-trace-flush` 默认 `100ms`，启动前校验与
仅内存/落盘生命周期、8 MiB 轮转与磁盘预算文档；未新增指标/导出入口，未改
数据面、版本或平台状态（W7 `BLOCKED`、A9 `NOT RUN`、A10 `BLOCKED`）。
记录见 [`p73-v05-01-trace-cache-config.md`](p73-v05-01-trace-cache-config.md)。

P73 在 `e144388`（P72 M0 设计定稿与 P72 验收合入后）复核同一看板：Windows
构建机/打包仍 `PASS_WITH_BLOCKED`（zip 4,551,689 B / 111 条目、24 个
`windows/amd64` 测试二进制、单次墙钟 12.872 s，W7 `BLOCKED`、Wine `SKIP`）；
Android x86_64 模拟器 8 阶段 PASS（`traffic_packets=1998`、
`reconnect_traffic_packets=1998`，AAR 7 条目、APK 8,623,713 B、
`versionCode=7`，A10 `BLOCKED`、A9 `NOT RUN`，单次墙钟 96.666 s）。墙钟
耗时是验收基线观测而非吞吐基准，见 [`docs/benchmarks.md`](../benchmarks.md)
§27；本轮未重跑真实 TUN/soak；对比数字与边界见
[`p73-par-win-android-contract-bench.md`](p73-par-win-android-contract-bench.md)。

P74 在 `51fb7b0`（P73 平台基线合入、V05-01 记录恢复后）上实现 V05-02：
`status` 新增 `trace` 对象（`capacity`/`ring_len`/`emitted`/`dropped`/
`truncated`/`written`/`write_errors`/`rejected`/`segments`/`persist`/
`closed`/`segment_files`/`segment_bytes`），`/metrics` 新增 13 个
`tun_cake_trace_*` 指标；计数与 `tracekit.Stats()` 对账，`-trace-dir ""`
时磁盘计数恒为 0，无快照时仍只输出 build_info/up 0。未改数据面、既有指标
或版本，W7/A9/A10 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`。记录见
[`p74-v05-02-trace-cache-observability.md`](p74-v05-02-trace-cache-observability.md)。

P74 在 `51fb7b0` + 恢复提交 `42274b1`（恢复被 P73 squash 覆盖的 V05-01
文档条目）上复核同一看板：Windows 构建机/打包仍 `PASS_WITH_BLOCKED`（zip
4,574,057 B / 113 条目、24 个 `windows/amd64` 测试二进制、单次墙钟 13.840 s，
W7 `BLOCKED`、Wine `SKIP`）；Android x86_64 模拟器 8 阶段 PASS
（`traffic_packets=1998`、`reconnect_traffic_packets=1997`，AAR 7 条目、APK
8,623,705 B、`versionCode=7`，A10 `BLOCKED`、A9 `NOT RUN`，单次墙钟
96.828 s）。墙钟耗时是验收基线观测而非吞吐基准，见
[`docs/benchmarks.md`](../benchmarks.md) §28；本轮未重跑真实 TUN/soak；
对比数字与边界见
[`p74-par-win-android-contract-docs.md`](p74-par-win-android-contract-docs.md)。

P75 在 `2993d45`（P74 Windows/Android 基线合入后）上实现 V05-03：
新增只读 `tun-cake trace export` 入口，复用 tracekit `Files`/`QueryFilter`/
`Scan` 语义单遍流式导出，支持 `json-array`/`csv`/`logfmt`、事件/级别/时间/
ID/KV 过滤、`--limit`/`--skip-bad` 与 `-o`；不修改输入文件或 mtime，`-o`
拒绝覆盖输入分段；恢复被 P74 平台 squash 覆盖的 V05-02 文档条目。未改数据
面、事件词汇、NDJSON/运行时 JSONL schema、版本 `0.4.0` 或 W7/A9/A10 状态
（仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`）；记录见
[`p75-v05-03-trace-export.md`](p75-v05-03-trace-export.md)。

P75 在 `2993d45` + 恢复提交 `b38242b`（恢复被 P74 squash 覆盖的 V05-02
文档条目）上复核同一看板：Windows 构建机/打包仍 `PASS_WITH_BLOCKED`（zip
4,599,906 B / 115 条目、24 个 `windows/amd64` 测试二进制、单次墙钟 14.360 s，
W7 `BLOCKED`、Wine `SKIP`）；Android x86_64 模拟器 8 阶段 PASS
（`traffic_packets=561`、`reconnect_traffic_packets=1998`，AAR 7 条目、APK
8,623,721 B、`versionCode=7`，A10 `BLOCKED`、A9 `NOT RUN`，单次墙钟
113.277 s）。墙钟耗时是验收基线观测而非吞吐基准，见
[`docs/benchmarks.md`](../benchmarks.md) §29；本轮未重跑真实 TUN/soak；
对比数字与边界见
[`p75-par-win-android-contract-bench.md`](p75-par-win-android-contract-bench.md)。

P76 在 `ce25132` + 恢复提交 `1e4d520`（恢复被 P75 squash 覆盖的 V05-03
文档条目）上复核同一看板：Windows 构建机/打包仍 `PASS_WITH_BLOCKED`（zip
4,655,909 B / 117 条目、25 个 `windows/amd64` 测试二进制、单次墙钟 11.242 s，
W7 `BLOCKED`、Wine `SKIP`）；Android x86_64 模拟器 8 阶段 PASS
（`traffic_packets=1718`、`reconnect_traffic_packets=1957`，AAR 7 条目 / 落盘
4,393,446 B、APK 8,623,497 B、`versionCode=7`，A10 `BLOCKED`、A9 `NOT RUN`，
单次墙钟 72.522 s）。墙钟耗时是验收基线观测而非吞吐基准，见
[`docs/benchmarks.md`](../benchmarks.md) §30；本轮未重跑真实 TUN/soak；
对比数字与边界见
[`p76-par-win-android-contract-bench.md`](p76-par-win-android-contract-bench.md)。

P77 在 `7ea2803`（P76 与 V05-04 合入后）上复核同一看板：Windows 构建机/
打包仍 `PASS_WITH_BLOCKED`（zip 4,689,220 B / 119 条目、25 个
`windows/amd64` 测试二进制、单次墙钟 15.221 s，W7 `BLOCKED`、Wine `SKIP`）；
Android x86_64 模拟器 8 阶段仍 PASS（`traffic_packets=2096`、
`reconnect_traffic_packets=1998`，AAR 7 条目 / 落盘 4,393,790 B、APK
8,623,465 B、`versionCode=7`，A10 `BLOCKED`、A9 `NOT RUN`，单次墙钟
64.688 s）。同时复核 V05 设计 §6 平台矩阵并补齐 V05-01/V05-03/V05-04、
AAR 与 CLI/export、Android x86_64 模拟器及 Linux/arm64、macOS、未验证 ABI
说明。墙钟耗时是验收基线观测而非吞吐基准，见
[`docs/benchmarks.md`](../benchmarks.md) §31；本轮未重跑真实 TUN/soak；
对比数字与边界见 [`p77-par-platform.md`](p77-par-platform.md)。该条由 P78
分支从 `a10c467` 恢复（P77 V05-05 squash 覆盖）。

P77 V05-05 在 `7ea2803` 上实现运行时 JSONL 对齐：只读
`tun-cake trace export --runtime FILE` 单独选择 `tun-cake.runtime/v1`
JSONL，按 `trace_id` 与时间窗对齐，保留 `counter_reset` 并标注
`sequence_gap`/`sequence_missing`，复用 `json-array`/`csv`/`logfmt` 与
`count/sum/avg/p95` 聚合；字段顺序与 CSV 表头由
`tests/contract/testdata/v05/golden-runtime/` golden 固定。未改数据面、
事件词汇、NDJSON/运行时 schema、版本 `0.4.0` 或 W7/A9/A10 状态（仍为
`BLOCKED`/`NOT RUN`/`BLOCKED`）。记录见
[`p77-v05-05-runtime-jsonl.md`](p77-v05-05-runtime-jsonl.md)。

P78 在 `57fbf0e` + 恢复提交 `a10c467`（恢复被 P77 V05-05 squash 覆盖的
P77 平台文档/索引条目）上复核同一看板：Windows 构建机/打包仍
`PASS_WITH_BLOCKED`（zip 4,721,813 B / 121 条目、25 个 `windows/amd64`
测试二进制、单次墙钟 13.452 s，W7 `BLOCKED`、Wine `SKIP`）；Android
x86_64 模拟器 8 阶段 PASS（`traffic_packets=1998`、
`reconnect_traffic_packets=1998`，AAR 7 条目 / 最终落盘 4,393,614 B、
APK 8,623,417 B、`versionCode=7`，A10 `BLOCKED`、A9 `NOT RUN`，单次墙钟
82.042 s，清空 `android/app/build` 后重跑）。V05 设计 §6 平台矩阵已补充
V05-02、V05-05 `--runtime FILE`/`tun-cake.runtime/v1`/golden-runtime 与
AAR/CLI 边界。墙钟耗时是验收基线观测而非吞吐基准，见
[`docs/benchmarks.md`](../benchmarks.md) §32；本轮未重跑真实 TUN/soak；
对比数字与边界见 [`p78-par-platform.md`](p78-par-platform.md)。P79 恢复时 P78 V05-06 顺延为 `docs/benchmarks.md` §33。

P78 V05-06 在 `57fbf0e` 上实现性能与容量守卫：新增
`BenchmarkTraceHotPath` 覆盖 trace 关/开、32768/65536 与 flush 开关，
`TestPerfRegressionBudget` 新增 trace 32768/65536 预算用例，
`TestTraceCapacityGuard` 验证回绕前后 0 allocs/op 与仅内存计数；消除
`KitObserver`/引擎连接快照热路径分配，`Recorder` 克隆 `ConnInfo`。§26
既有 6 项最大变化 +7.8%（无 >10% 回退），所有热路径用例 0 allocs/op；
容量上限说明写入 `docs/manual/observability.md` §5 与
[`docs/benchmarks.md`](../benchmarks.md) §33（32768≈11.25 MiB、
65536≈22.5 MiB、上限 `1<<20`≈360 MiB；`-trace-dir ""` 零磁盘/无 flush
goroutine）。未改数据面语义、事件词汇、schema、CLI 默认值、版本
`0.4.0` 或 W7/A9/A10 状态（仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`）。
记录见
[`p78-v05-06-performance-capacity.md`](p78-v05-06-performance-capacity.md)。

P79 V05-07 在 `2f58f0c`（V05-01…V05-06 合入后）上完成文档、迁移与发布：
统一 README/`observability.md`/`troubleshooting.md`/`cli.md`/manual
索引/`PLATFORMS.md`/`platform-install-smoke.md` 的 trace 口径，新增
[`docs/release-notes/0.5.0.md`](../release-notes/0.5.0.md) 与
[`docs/migration-0.5.0.md`](../migration-0.5.0.md)，把源码/mobile/Android
版本对齐到 `0.5.0`（`versionCode=8`），并把 vendored tracekit 从预发布
`0.3.0` 快照重新固定到上游 tag `v0.5.0`
(`2b84863672e6506101ecdc40b175b30f8fccb9f3`)。既有 V05-04 golden 与
V05-05 golden-runtime 输出不变；未改数据面、事件词汇或 schema。Linux 仍为
GA，Windows/Wintun 与 Android VpnService 仍为 preview，W7/A9/A10 保持
`BLOCKED`/`NOT RUN`/`BLOCKED`，不声明真机 GA。记录见
[`p79-v05-07-docs-migration-release.md`](p79-v05-07-docs-migration-release.md)。

P81 在 `origin/main` `131ce62` 上清理合并产生的重复 P79/P80 章节，恢复
规范编号：P79 平台 §3.41/§1.51、P79 V05-07 §3.42/§1.52、P80 V05-08 工具
§3.43/§1.53、P80 平台从重复的 §3.43/§1.53 移至 §3.44/§1.54，并恢复
P80 V05-08 记录；新增
`scripts/v05-platform-evidence.py emit` 与 `scripts/e2e-windows.ps1
-EvidenceJson` / `scripts/e2e-android.sh --evidence-json` 采集入口，使目标机
PASS 可直接生成 W7/A10 证据 bundle 再交给 `validate`。记录见
[`p81-v05-08-evidence-capture.md`](p81-v05-08-evidence-capture.md)。

P83 在 `origin/main` `e38ebc3` 上恢复被 P82 平台 squash 覆盖的 P82 V05-08
聚合记录、规范编号与索引，并新增 V05-08 证据回填复核单 `backfill`：从
`tun-cake.v05-platform-evidence-report/v1` 报告生成人工评审用
`tun-cake.v05-platform-evidence-backfill/v1` JSON/Markdown 复核单，保持
`platform_status` 固定为 W7 `BLOCKED` / A9 `NOT RUN` / A10 `BLOCKED`、
`applied=false`、`upgrades_status=false`；不修改矩阵/台账，不升级目标机
状态。版本仍 `0.5.0`/`versionCode=8。记录见
[`p83-v05-08-evidence-backfill.md`](p83-v05-08-evidence-backfill.md)。

P82 在 `origin/main` `5970d31` 上先以重排提交 `ebfb4a2` 恢复被 P81 平台
squash 覆盖的 P81 V05-08 采集记录/索引与 P80 V05-08 编号说明，并保持
规范编号（P79 平台 §3.41/§1.51、P79 V05-07 §3.42/§1.52、P80 V05-08
§3.43/§1.53、P80 平台 §3.44/§1.54、P81 采集 §3.45/§1.55、P81 平台
§3.46/§1.56；P83 恢复 P82 聚合 §3.47/§1.57 与 P82 平台 §3.48/§1.58）；
随后在 0.5.0/`versionCode=8` 上重跑 Windows 构建机/打包冒烟与 Android
x86_64 模拟器 8 阶段，补充 V05 设计 §5/§6 的 V05-08 采集接线与
host-only §33–§37 边界，并新增 `docs/benchmarks.md` §37。记录见
[`p82-par-platform.md`](p82-par-platform.md)。

P82 在 `origin/main` `5970d31` 上恢复被 P81 平台 squash 覆盖的 P81 V05-08
与 P79/P80 记录，并新增 V05-08 证据 bundle 聚合：`scripts/v05-platform-evidence.py
report`（`scripts/v05-platform-evidence.sh report`）复用 `validate_bundle`
校验多个 bundle，输出 `tun-cake.v05-platform-evidence-report/v1` JSON 与
Markdown，计算 `evidence_status`/`closure_ready` 但固定仓库
`platform_status` 为 W7 `BLOCKED` / A9 `NOT RUN` / A10 `BLOCKED`、
`upgrades_status=false`；本机未生成目标机证据。记录见
[`p82-v05-08-evidence-aggregation.md`](p82-v05-08-evidence-aggregation.md)。

P81 平台验收在 `131ce62` + 重排提交 `069d913` 上以 0.5.0 /
`versionCode=8` 重跑 Windows 构建机/打包与 Android x86_64 模拟器 8 阶段：
Windows `PASS_WITH_BLOCKED`（zip 4,796,409 B / 130 条目、25 个测试二进制、
16.236 s，W7 `BLOCKED`、Wine `SKIP`）；Android 模拟器 8 阶段 PASS（AAR
最终落盘 4,435,653 B / 脚本 4,435,587 B、APK 8,693,085 B、
`traffic_packets=1998`/`reconnect_traffic_packets=1998`、fd 112→111→119、
98.818 s，A9 `NOT RUN`、A10 `BLOCKED`）；规范编号由 P82 恢复保留，本
P81 平台记录为 `RELEASE` §3.46 / `ROADMAP` §1.56。记录见
[`p81-par-platform.md`](p81-par-platform.md)。

P80 在 `origin/main` `0b579d3` 上恢复被 P79 平台 squash 覆盖的 P79
V05-07 记录（`CHANGELOG` `[0.5.0]` / `RELEASE` §3.42 / `ROADMAP` §1.52 /
验收与设计索引），P79 平台保持 `RELEASE` §3.41 / `ROADMAP` §1.51；新增
V05-08 目标机证据工具 `scripts/v05-platform-evidence.sh`
（`scripts/v05-platform-evidence.py`）与
[`v05-platform-evidence-schema.md`](v05-platform-evidence-schema.md)：`preflight`
只报告 READY/BLOCKED/NOT RUN，`validate` 校验目标机证据 bundle（机器、
`0.5.0` + SHA-256 产物、命令、时间戳与 W7/A9/A10 原始日志 token），默认
拒绝 synthetic PASS。Linux 主机 preflight 为 W7 `BLOCKED` / A9 `NOT RUN` /
A10 `BLOCKED`，不改变仓库状态；记录见
[`p80-v05-08-platform-evidence.md`](p80-v05-08-platform-evidence.md)。

P79 在 `2f58f0c` + 恢复提交 `2d6ae38`（恢复被 P78 V05-06 squash 覆盖的
P78 平台文档/索引条目，P78 平台回到 `docs/benchmarks.md` §32，P78 V05-06
顺延为 §33）上复核同一看板：Windows 构建机/打包仍 `PASS_WITH_BLOCKED`
（zip 4,744,420 B / 123 条目、25 个 `windows/amd64` 测试二进制、单次墙钟
19.380 s，W7 `BLOCKED`、Wine `SKIP`）；Android x86_64 模拟器 8 阶段 PASS
（`traffic_packets=1998`、`reconnect_traffic_packets=1998`，AAR 7 条目 /
最终落盘 4,394,374 B / 脚本 4,394,413 B、APK 8,624,161 B、`versionCode=7`，
A10 `BLOCKED`、A9 `NOT RUN`，单次墙钟 108.323 s，清空 `android/app/build`
后重跑）。V05 设计 §6 平台矩阵已补充 V05-06 零分配/容量/flush/仅内存边界、
§33/§34 host-only 观测口径与 V05-08 平台闭环轨道。墙钟耗时是验收基线观测
而非吞吐基准，见 [`docs/benchmarks.md`](../benchmarks.md) §34；本轮未重跑
真实 TUN/soak；对比数字与边界见
[`p79-par-platform.md`](p79-par-platform.md)。

P79 V05-07 在 `2f58f0c`（V05-01…V05-06 合入后）上完成文档、迁移与发布：
统一 README/`observability.md`/`troubleshooting.md`/`cli.md`/manual
索引/`PLATFORMS.md`/`platform-install-smoke.md` 的 trace 口径，新增
[`docs/release-notes/0.5.0.md`](../release-notes/0.5.0.md) 与
[`docs/migration-0.5.0.md`](../migration-0.5.0.md)，把源码/mobile/Android
版本对齐到 `0.5.0`（`versionCode=8`），并把 vendored tracekit 从预发布
`0.3.0` 快照重新固定到上游 tag `v0.5.0`
(`2b84863672e6506101ecdc40b175b30f8fccb9f3`)。既有 V05-04 golden 与
V05-05 golden-runtime 输出不变；未改数据面、事件词汇或 schema。Linux 仍为
GA，Windows/Wintun 与 Android VpnService 仍为 preview，W7/A9/A10 保持
`BLOCKED`/`NOT RUN`/`BLOCKED`，不声明真机 GA。记录见
[`p79-v05-07-docs-migration-release.md`](p79-v05-07-docs-migration-release.md)。

## 场景

| 场景 | 用户故事 | 注入 | 核心断言 |
|---|---|---|---|
| `call` | 一边下载大文件，一边开语音/视频通话 | diffserv4；8 Mbit/s 整形；bulk 1500 pps × 1500 B（18 Mbit/s，DSCP 0）+ voice 50 pps × 200 B（DSCP EF=46） | voice tin 峰值 sojourn ≤ 50 ms、均值 ≤ 20 ms，且比 bulk 峰值低 ≥ 4 倍；voice 零丢弃；总交付 ≥ 98%；速率 ±20% |
| `fair` | 三个客户端共享一条拥塞上行 | 6 Mbit/s 整形；3 个源主机各 900 pps × 1200 B（合计 25.9 Mbit/s） | 三方同时积压时已交付字节份额极差 ≤ 10 个百分点、最大/最小 ≤ 1.30；总交付 ≥ 98%；速率 ±20% |
| `bloat` | 上行被打满时，交互流量仍然可用 | 8 Mbit/s 整形；2 条流各 400 pps × 1500 B（9.6 Mbit/s，1.2× 过载），CoDel 默认 5 ms/100 ms | AQM 丢包 > 0 且 ≤ 25%；`buffer_drops`/`ingress_drops` = 0；全程 avg ≤ 150 ms、p50 ≤ 100 ms、p99 ≤ 1000 ms；后半程稳态 p50 ≤ 100 ms、p99 ≤ 500 ms；队列排空 |

所有场景都在一次性 network namespace 里创建 TUN（`10.99.0.1/24`），daemon
以 in-place qdisc 方式读写同一个设备；写回的包由隔离 namespace 丢弃，因此
只观察 daemon 自身计数。宿主路由表不会被修改，退出时清理 namespace、TUN、
socket 和临时目录。

## 运行

```bash
go build -o bin/tun-cake ./cmd/tun-cake

# 三个场景（默认），报告写入 dist/user-acceptance-report.md
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/user-acceptance.sh

# 只跑指定场景 / 指定报告路径 / 保留现场
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/user-acceptance.sh call bloat
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/user-acceptance.sh -o /tmp/ua.md fair
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/user-acceptance.sh --keep bloat
```

要求：Linux、root（`CAP_NET_ADMIN` + raw socket）、`iproute2`、Python 3、
`/dev/net/tun`。脚本失败时以非零退出并打印 daemon 日志；`--keep` 保留
work 目录和 `daemon.log`。

## 指标口径

- **sojourn**：引擎内 `dequeue - enqueue` 的虚拟/单调时钟差，即包在
  tun-cake 队列里的排队时间。`status` 的 `rtt_histogram`、per-tin
  `avg_delay_ns`/`peak_delay_ns` 都由它计算。
- 它是 **RTT proxy，不是端到端 TCP RTT**：不包含 TUN 写回、设备驱动、链路
  传输和对端处理时间。真实链路的用户 RTT 应在站点用 `bench-tun.sh` 或
  业务探针测量。
- `shaped_Bps` 用队列非空期间的累计交付字节对时间做最小二乘拟合，避免把
  排空尾部的零速率算进去。
- `drops` 是 AQM/队列丢弃总数；`buffer_drops` 专指 P11 队列字节上限触发，
  `ingress_drops` 指 ingress channel 满。后两者非零即视为容量/配置问题，
  而不是「AQM 有意丢弃」。
- `call`/`fair` 关闭 CoDel（`-target/-interval 1h`）并放大 limit，构造无损
  场景；`bloat` 保留默认 CoDel，用来验证时延上界和丢包归因。

## 结果索引

| 日期 | 版本/分支 | 报告 | 结论 |
|---|---|---|---|
| 2026-12-19 | P84 / `p84-par-platform` | [p84-par-platform.md](p84-par-platform.md) | Windows/Android 平台验收与契约刷新（append-only）：基于最新主线 `4190752` 重跑，不改既有 §3.41–§3.49/§1.51–§1.59 与 CHANGELOG 顺序，追加 §3.50/§1.60/`docs/benchmarks.md` §38/设计 §8；Windows `PASS_WITH_BLOCKED`（zip 4,839,133 B / 135 条目、25 测试二进制、27.09 s，W7 BLOCKED、Wine SKIP）；Android x86_64 模拟器 8 阶段 PASS（AAR 最终落盘 4,435,664 B / 脚本 4,435,672 B、APK 8,693,077 B、`traffic_packets=530`/`reconnect_traffic_packets=1998`、stream-loss `send_errors=0`、fd 112→117→121、199.14 s，A10 BLOCKED、A9 NOT RUN）；设计 §8 补 P83 `backfill` 固定状态边界与 host-only §33–§38 边界，版本未变、目标机状态未升级 |
| 2026-12-19 | P83 / `p83-next` | [p83-v05-08-evidence-backfill.md](p83-v05-08-evidence-backfill.md) | V05-08 证据回填复核单：恢复被 P82 平台 squash 覆盖的 P82 聚合记录/规范编号（P79 平台 §3.41/§1.51 至 P82 聚合 §3.47/§1.57，P82 平台 §3.48/§1.58），新增 `backfill` 子命令从聚合报告生成 `tun-cake.v05-platform-evidence-backfill/v1` 复核单，`review_required=true`、`applied=false`、`upgrades_status=false`，固定 `platform_status`，不修改矩阵/台账；版本 0.5.0/versionCode=8，W7/A9/A10 仍 BLOCKED/NOT RUN/BLOCKED |
| 2026-12-19 | P82 / `p82-par-platform` | [p82-par-platform.md](p82-par-platform.md) | Windows/Android 平台验收与契约刷新：重排提交 `ebfb4a2` 恢复被 P81 平台 squash 覆盖的 P81 V05-08 采集记录/索引并保持规范编号（P79 平台 §3.41/§1.51、P79 V05-07 §3.42/§1.52、P80 V05-08 §3.43/§1.53、P80 平台 §3.44/§1.54、P81 采集 §3.45/§1.55、P81 平台 §3.46/§1.56；P83 恢复 P82 聚合 §3.47/§1.57 与本记录 §3.48/§1.58），在 `5970d31`+`ebfb4a2` 上以 0.5.0/`versionCode=8` 重跑；Windows `PASS_WITH_BLOCKED`（zip 4,815,060 B / 132 条目、25 测试二进制、12.910 s，W7 BLOCKED、Wine SKIP）；Android x86_64 模拟器 8 阶段 PASS（AAR 最终落盘 4,435,624 B / 脚本 4,435,638 B、APK 8,693,085 B、`traffic_packets=1998`/`reconnect_traffic_packets=1998`、stream-loss `send_errors=0`、fd 112→117→120、230.350 s，A10 BLOCKED、A9 NOT RUN）；V05 设计 §5/§6 平台矩阵补 V05-08 采集接线与 host-only §33–§37 边界，版本未变、目标机状态未升级 |
| 2026-12-19 | P82 / `p82-next` | [p82-v05-08-evidence-aggregation.md](p82-v05-08-evidence-aggregation.md) | V05-08 证据 bundle 聚合与闭环报告：恢复被 P81 平台 squash 覆盖的 P79/P80/P81 记录与规范编号（P79 平台 §3.41/§1.51、P79 V05-07 §3.42/§1.52、P80 V05-08 §3.43/§1.53、P80 平台 §3.44/§1.54、P81 V05-08 §3.45/§1.55、P81 平台 §3.46/§1.56），新增 `report` 子命令输出 JSON/Markdown 并派生 `evidence_status`/`closure_ready`；版本 0.5.0/versionCode=8，W7/A9/A10 仍 BLOCKED/NOT RUN/BLOCKED，`upgrades_status=false` |
| 2026-12-19 | P81 / `p81-par-platform` | [p81-par-platform.md](p81-par-platform.md) | Windows/Android 平台验收与契约刷新：重排提交 `069d913` 恢复被 P80 平台 squash 覆盖的 V05-08 文档/索引并统一规范编号（P82 复核恢复保留：P79 平台 §3.41/§1.51、P79 V05-07 §3.42/§1.52、P80 V05-08 §3.43/§1.53、P80 平台 §3.44/§1.54、P81 V05-08 §3.45/§1.55、P81 平台 §3.46/§1.56），在 `131ce62`+`069d913` 上以 0.5.0/`versionCode=8` 重跑；Windows `PASS_WITH_BLOCKED`（zip 4,796,409 B / 130 条目、25 测试二进制、16.236 s，W7 BLOCKED、Wine SKIP）；Android x86_64 模拟器 8 阶段 PASS（AAR 最终落盘 4,435,653 B / 脚本 4,435,587 B、APK 8,693,085 B、`traffic_packets=1998`/`reconnect_traffic_packets=1998`、fd 112→111→119、98.818 s，A10 BLOCKED、A9 NOT RUN）；V05 设计 §5/§6 平台矩阵补 V05-08 preflight/validator 口径与 host-only §33–§36 边界，版本未变、目标机状态未升级 |
| 2026-12-19 | P81 / `p81-next` | [p81-v05-08-evidence-capture.md](p81-v05-08-evidence-capture.md) | V05-08 证据采集接入：清理 P79/P80 重复章节并恢复规范编号（P79 平台 §3.41/§1.51、P79 V05-07 §3.42/§1.52、P80 V05-08 §3.43/§1.53、P80 平台 §3.44/§1.54），新增 emit 子命令与 e2e 脚本证据 JSON 输出；版本 0.5.0/versionCode=8，W7/A9/A10 仍 BLOCKED/NOT RUN/BLOCKED |
| 2026-12-19 | P80 / `p80-next` | [p80-v05-08-platform-evidence.md](p80-v05-08-platform-evidence.md) | V05-08 平台闭环证据工具：恢复 P79 V05-07 记录（P79 平台保持 §3.41/§1.51、P79 V05-07 为 §3.42/§1.52），新增 preflight/evidence validator 与 bundle schema，默认拒绝 synthetic PASS；Linux GA，版本仍 0.5.0/versionCode=8，W7/A9/A10 保持 BLOCKED/NOT RUN/BLOCKED |
| 2026-12-19 | P80 / `p80-par-platform` | [p80-par-platform.md](p80-par-platform.md) | Windows/Android 平台验收与契约刷新：先恢复被 P79 平台 squash 覆盖的 P79 V05-07 文档/索引（V05-07 顺延 §3.42/§1.52），在 `0b579d3`+`15a5bb3` 上以 0.5.0/`versionCode=8` 重跑；Windows `PASS_WITH_BLOCKED`（zip 4,776,464 B / 127 条目、25 测试二进制、15.791 s，W7 BLOCKED、Wine SKIP）；Android x86_64 模拟器 8 阶段 PASS（AAR 最终落盘 4,435,613 B / 脚本 4,435,746 B、APK 8,693,077 B、`traffic_packets=3969`/`reconnect_traffic_packets=1998`、fd 110→117→119、78.137 s，A10 BLOCKED、A9 NOT RUN）；V05 设计 §5/§6 平台矩阵补 V05-07 0.5.0/迁移/发布/tracekit v0.5.0 与 V05-08 轨道，版本未变、目标机状态未升级 |
| 2026-12-19 | P78 / `p78-par-platform` | [p78-par-platform.md](p78-par-platform.md) | Windows/Android 平台验收与契约刷新：恢复被 V05-05 squash 覆盖的 P77 平台文档/索引，在 `57fbf0e`+`a10c467` 上重跑；Windows `PASS_WITH_BLOCKED`（zip 4,721,813 B / 121 条目、25 测试二进制、13.452 s，W7 BLOCKED、Wine SKIP）；Android x86_64 模拟器 8 阶段 PASS（AAR 最终落盘 4,393,614 B / 脚本 4,393,704 B、APK 8,623,417 B、`traffic_packets=1998`/`reconnect_traffic_packets=1998`、fd 112→114→119、82.042 s，A10 BLOCKED、A9 NOT RUN）；V05 设计 §6 平台矩阵补 V05-02/V05-05 与 AAR/CLI 边界，版本与目标机状态未变 |
| 2026-12-19 | P79 / `p79-next` | [p79-v05-07-docs-migration-release.md](p79-v05-07-docs-migration-release.md) | V05-07 文档、迁移、发布与 tracekit 重新固定：统一 README/手册/troubleshooting/CLI 的 trace 口径；新增 `release-notes/0.5.0.md`、`migration-0.5.0.md` 与 0.5.0 清单（`versionCode=8`）；vendored tracekit 固定到上游 `v0.5.0`，既有 golden 输出不变；Linux GA，W7/A9/A10 仍 BLOCKED/NOT RUN/BLOCKED |
| 2026-12-19 | P79 / `p79-par-platform` | [p79-par-platform.md](p79-par-platform.md) | Windows/Android 平台验收与契约刷新：恢复被 P78 V05-06 squash 覆盖的 P78 平台文档/索引（P78 平台 §3.39/§1.49/§32，P78 V05-06 顺延 §3.40/§1.50/§33），在 `2f58f0c`+`2d6ae38` 上重跑；Windows `PASS_WITH_BLOCKED`（zip 4,744,420 B / 123 条目、25 测试二进制、19.380 s，W7 BLOCKED、Wine SKIP）；Android x86_64 模拟器 8 阶段 PASS（AAR 最终落盘 4,394,374 B / 脚本 4,394,413 B、APK 8,624,161 B、`traffic_packets=1998`/`reconnect_traffic_packets=1998`、fd 112→115→121、108.323 s，A10 BLOCKED、A9 NOT RUN）；V05 设计 §6 平台矩阵补 V05-06 零分配/容量/flush/仅内存与 V05-08 平台闭环轨道，版本与目标机状态未变 |
| 2026-12-19 | P78 / `p78-next` | [p78-v05-06-performance-capacity.md](p78-v05-06-performance-capacity.md) | V05-06 性能与容量守卫：trace 关/开 32768/65536 与 flush 前后基准，热路径 0 allocs/op；§26 既有 6 项最大 +7.8%（无 >10% 回退）；容量/内存上限 32768≈11.25 MiB、65536≈22.5 MiB、上限 `1<<20`≈360 MiB 与仅内存零磁盘语义写入文档；版本 `0.4.0` 与 W7/A9/A10 状态未变 |
| 2026-12-19 | P77 / `p77-par-platform` | [p77-par-platform.md](p77-par-platform.md) | Windows/Android 平台验收与契约刷新：在 `7ea2803` 上重跑；Windows `PASS_WITH_BLOCKED`（zip 4,689,220 B / 119 条目、25 测试二进制、15.221 s，W7 BLOCKED、Wine SKIP）；Android x86_64 模拟器 8 阶段 PASS（AAR 落盘 4,393,790 B、APK 8,623,465 B、`traffic_packets=2096`/`reconnect_traffic_packets=1998`、64.688 s，A10 BLOCKED、A9 NOT RUN）；刷新 V05 设计 §6 平台矩阵，版本与目标机状态未变 |
| 2026-12-19 | P76 / `p76-par-win-android-contract-bench` | [p76-par-win-android-contract-bench.md](p76-par-win-android-contract-bench.md) | Windows/Android 跨平台契约与基准基线：先恢复被 P75 squash 覆盖的 V05-03 文档条目，再在 `ce25132`+`1e4d520` 上复跑；Windows `PASS_WITH_BLOCKED`（zip 4,655,909 B / 117 条目、25 测试二进制、11.242 s，W7 BLOCKED、Wine SKIP）；Android x86_64 模拟器 8 阶段 PASS（AAR 落盘 4,393,446 B、APK 8,623,497 B、`traffic_packets=1718`/`reconnect_traffic_packets=1957`、72.522 s，A10 BLOCKED、A9 NOT RUN）；版本与目标机状态未变 |
| 2026-12-19 | P75 / `p75-v05-03-trace-export` | [p75-v05-03-trace-export.md](p75-v05-03-trace-export.md) | V05-03 trace export：只读 `tun-cake trace export` 入口与单遍 `tracekit.Scan` 流式导出；`json-array`/`csv`/`logfmt`、过滤/时间窗/KV/`--limit`/`--skip-bad`/`-o`、输入只读与 `-o` 重叠保护；恢复被覆盖的 P74 V05-02 文档；版本 `0.4.0` 与 W7/A9/A10 状态未变 |
| 2026-12-19 | P75 / `p75-par-win-android-contract-bench` | [p75-par-win-android-contract-bench.md](p75-par-win-android-contract-bench.md) | Windows/Android 跨平台契约与基准基线：先恢复被 P74 squash 覆盖的 V05-02 文档条目，再在 `2993d45`+`b38242b` 上复跑；Windows `PASS_WITH_BLOCKED`（zip 4,599,906 B / 115 条目、24 测试二进制、14.360 s，W7 BLOCKED、Wine SKIP）；Android x86_64 模拟器 8 阶段 PASS（AAR 落盘 4,393,689 B、APK 8,623,721 B、`traffic_packets=561`/`reconnect_traffic_packets=1998`、113.277 s，A10 BLOCKED、A9 NOT RUN）；版本与目标机状态未变 |
| 2026-12-19 | P74 / `p74-par-win-android-contract-docs` | [p74-par-win-android-contract-docs.md](p74-par-win-android-contract-docs.md) | Windows/Android 跨平台契约与验收基线：先恢复被 P73 squash 覆盖的 V05-01 文档条目，再在 `51fb7b0`+`42274b1` 上复跑；Windows `PASS_WITH_BLOCKED`（zip 4,574,057 B / 113 条目、24 测试二进制、13.840 s，W7 BLOCKED、Wine SKIP）；Android x86_64 模拟器 8 阶段 PASS（APK 8,623,705 B、`traffic_packets=1998`/`reconnect_traffic_packets=1997`、96.828 s，A10 BLOCKED、A9 NOT RUN）；版本与目标机状态未变 |
| 2026-12-19 | P73 / `p73-v05-01-trace-cache-config` | [p73-v05-01-trace-cache-config.md](p73-v05-01-trace-cache-config.md) | V05-01 trace 缓存配置面：新增 `-trace-capacity`（默认 32768）与 `-trace-flush`（默认 100ms）、启动前校验、仅内存/落盘生命周期与 8 MiB 轮转测试；数据面/指标/版本 `0.4.0` 与 W7/A9/A10 状态未变 |
| 2026-12-19 | P72 / `p72-par-win-android-acceptance` | [p72-par-win-android-acceptance.md](p72-par-win-android-acceptance.md) | Windows/Android 跨平台验收与契约回归：Windows 构建机/打包 `PASS_WITH_BLOCKED`（zip 4,535,452 B、24 个测试二进制，W7 BLOCKED、Wine SKIP）；Android x86_64 模拟器 8 阶段 PASS（AAR 4,393,846 B、APK 8,623,721 B、`traffic_packets=1996`/`reconnect_traffic_packets=1998`，A10 BLOCKED、A9 NOT RUN）；版本与目标机状态未变 |
| 2026-12-14 | P70 / `p70-product-flow` | [p70-product-flow.md](p70-product-flow.md) | 安装到首次抓包的产品走查：Windows 构建机 `PASS_WITH_BLOCKED`（zip 4,235,980 B，W7 BLOCKED、Wine SKIP）；Android x86_64 模拟器 8 阶段 PASS（`traffic_packets=1998`）+ 手工 UI 走查（`packets` 2000→2001）；四种采集配置全黑，截图记 BLOCKED；版本与 A9/A10 状态未变 |
| 2026-12-14 | P70 / `p70-platform-closure` | [p70-platform-closure.md](p70-platform-closure.md) | 平台收尾与 TUN 回归：Windows `PASS_WITH_BLOCKED`（W7 BLOCKED、Wine SKIP，zip 4,225,500 B），Android x86_64 模拟器 8 阶段 PASS（1998/1998），TUN `shape` 1,003,390 B/s（+0.3%）+ `rtt`/`ecn`/`buffer` 与 600 s quick soak PASS；GitHub issue #10/#11 已 closed（2026-12-12），但 W7/A9/A10 仍 BLOCKED/NOT RUN/BLOCKED |
| 2026-12-14 | P69 / `p69-bench-iter` | [p69-bench-iter.md](p69-bench-iter.md) | 基准迭代：真实 TUN 5 次均值相对 §24 差 -0.69%～+0.14%，e2e `shape` 1,003,394 B/s（+0.34%）、`ecn` 124 marks/0 drops，热路径 12.9–305.5 ns/op；已知问题索引按 KI ↔ V05-01…V05-08 整理；W7/A9/A10 与版本 `0.4.0` 未变 |
| 2026-12-14 | P68 / `p68-docs` | [p68-docs-onboarding.md](p68-docs-onboarding.md) | 新用户上手走查：实际构建/验收/解包后修正安装页版本号、manifest 路径、Windows 指标监听、Android APK 路径与包名，以及 `status` 文本/JSON 字段漂移；版本与目标机状态未变 |
| 2026-12-13 | P62 / `p62-compat-roadmap` | [p62-compat-roadmap.md](p62-compat-roadmap.md) | 兼容回归矩阵扩展：19 项接入冒烟 + 23 个 issue #10/#11 场景（W-S1…W-S9、A-S1…A-S14）；v0.5 拆为 V05-01…V05-08 与 M0–M3；W7 BLOCKED、A9 NOT RUN、A10 BLOCKED 未升级 |
| 2026-12-13 | P60 / `p60-win-android-compat` | [p60-win-android-compat.md](p60-win-android-compat.md)、[acceptance-windows.md](../acceptance-windows.md)、[acceptance-android.md](../acceptance-android.md) | Win/Android 兼容性收尾：Wintun 空包/短 send-ring 防御、Android fd CLOEXEC/空写保护；Windows `PASS_WITH_BLOCKED`（W7 BLOCKED、Wine SKIP），A1/A2/A5/A6 PASS、A8 沿用模拟器证据、A9 NOT RUN、A10 BLOCKED |
| 2026-12-13 | P59 / `p59-post-release` | [p59-post-release.md](p59-post-release.md) | 0.4.0 发布后回归：契约测试 109/109 PASS；Windows 构建机 PASS（W0–W4/W6/W8 PASS、Wine/W5 SKIP、W7 BLOCKED）；Android `PASS_WITH_BLOCKED`（A1/A2 PASS、A5/A8 SKIP、A10 BLOCKED、A9 NOT RUN）；v0.5 规划草案见 ROADMAP §3.1 |
| 2026-12-13 | P58 / `p58-release-040` | [p58-release-040.md](p58-release-040.md)、[acceptance-windows.md](../acceptance-windows.md) | 0.4.0 正式发布核对：源码/CHANGELOG/产物三处一致；Windows 冒烟 W0–W6/W8 PASS、W7 BLOCKED、Wine SKIP，总结果 `PASS_WITH_BLOCKED`；A9/A10 未重跑，保持 NOT RUN/BLOCKED |
| 2026-12-13 | P57 / `p57-rc-finalize` | [release-notes/0.4.0.md](../release-notes/0.4.0.md)、[RELEASE.md §3.18](../RELEASE.md#318-p57-040-release-candidate-finalize-2026-12-13) | 0.4.0 版本对齐与发布收尾；复跑 `scripts/smoke-platforms.sh` 得 `PASS_WITH_BLOCKED`（W1–W6/W8 PASS、W7 BLOCKED、Wine SKIP；A1/A2/A5 PASS、A8 SKIP、A9 NOT RUN、A10 BLOCKED）；目标机安装/升级/回滚与 tag 保持 NOT RUN/BLOCKED |
| 2026-12-13 | P56 / `p56-win-android-acceptance` | [acceptance-windows.md](../acceptance-windows.md)、[acceptance-android.md](../acceptance-android.md) | 生成可提交的 Windows/Android 验收记录：Windows W0–W6/W8 PASS、Wine SKIP、W7 BLOCKED；Android A1/A2/A5 PASS、A8 SKIP、A10 BLOCKED；版本仍为 `0.3.0`，0.4.0 门禁保持 NOT RUN |
| 2026-12-13 | P55 / `p55-release-prep` | [release-checklist.md](../release-checklist.md)、[platform-smoke.md](../platform-smoke.md) | 0.4.0 门禁落成；`scripts/smoke-platforms.sh` 复跑 Windows 构建机与 Android arm64/AAR，W1–W6/W8 PASS、W7 BLOCKED、A10 BLOCKED；A8 沿用 P47 模拟器 PASS |
| 2026-12-13 | P48 / `p48-win-smoke-revive` | [platform-smoke.md](../platform-smoke.md) | 在 `origin/main` `d2216df` 上复跑 Windows 自动冒烟：W1–W6/W8 PASS、W7 BLOCKED、Wine SKIP，zip 4,072,394 B；真实 Wintun 仍 BLOCKED |
| 2026-12-13 | P53 / `p53-android-regression` | [p53-android-regression.md](p53-android-regression.md) | P46 预检与 P47 模拟器 8 阶段 PASS 证据复核一致；补 `--serial` 复用与 `--data-image` 磁盘守卫两条边界用例；arm64 真机仍 BLOCKED |
| 2026-12-13 | P47 / `p47-android-e2e-run` | [android-e2e.md](../android-e2e.md)、[platform-acceptance.md](../platform-acceptance.md) | 小磁盘构建机用 1 GiB data image 实际启动 x86_64 AVD，8 阶段关键路径 PASS；arm64 真机仍 BLOCKED |
| 2026-12-13 | P45 / `p45-platform-acceptance` | [platform-acceptance.md](../platform-acceptance.md) | Windows 构建/打包、Android AAR/APK 重建 PASS；本机模拟器复跑受磁盘阻塞；真实 Wintun/真机 BLOCKED |
| 2026-12-13 | P44 / `p44-parallel-android` | [android-e2e.md](../android-e2e.md) | 对照 issue #11 整理已覆盖/未覆盖与下一步；模拟器沿用 P42 PASS，arm64 真机与性能仍 BLOCKED / NOT RUN |
| 2026-12-13 | P41 / `p41-release-030` | [platform-install-smoke.md](../platform-install-smoke.md)、[RELEASE.md](../RELEASE.md) | 0.3.0 安装输入重建；Windows zip / Android AAR+APK PASS；真实安装 BLOCKED |
| 2026-12-13 | P40 / `p40-platform-smoke-contract` | [platform-smoke.md](../platform-smoke.md) | 清单结构/状态词/引用资产契约 PASS；真实设备项保持 BLOCKED / NOT RUN |
| 2026-12-13 | P39 / `p39-release-prep` | [platform-smoke.md](../platform-smoke.md) | 0.2.2 本机复跑 PASS；Windows/Android 真机 BLOCKED |
| 2026-12-13 | P38 / `p38-win-android-smoke` | [platform-smoke.md](../platform-smoke.md) | 清单建立；Windows 交叉/打包、Android AAR/APK PASS；真机 BLOCKED |
| 2026-12-13 | P32 / `p32-release-iter` | [RELEASE.md §3.9](../RELEASE.md#39-p32-021-patch-release-drill-2026-12-13) | 0.2.1 发布清单 PASS；Windows zip 与 Android AAR 产物 smoke PASS |
| 2026-12-13 | P29 / `p29-android-e2e` | [android-e2e.md](android-e2e.md) | 主机连接/断流/重连 PASS；真机执行被环境阻塞（无 Android SDK/NDK/adb） |
| 2026-12-13 | P29 / `p29-win-smoke` | [p29-win-smoke.md](p29-win-smoke.md) | 构建机交叉编译 + Windows 打包 PASS；原生 Windows/Wintun 运行待 CI 或目标机 |
| 2026-12-13 | P29 / `p29-windows-e2e` | [p29-windows-e2e.md](p29-windows-e2e.md) | 主机关键路径 + windows/amd64 交叉编译 PASS；真实 Wintun 冒烟待目标环境 |
| 2026-12-13 | P27 / `p27-android-e2e` | [android-e2e.md](android-e2e.md) | 主机关键路径 PASS；真机执行被环境阻塞（无 Android SDK/NDK/adb） |
| 2026-12-12 | 1.2.0 / `p16-product-deepening` | [2026-12-12-p16.md](2026-12-12-p16.md) | 3/3 PASS |
| 2026-12-12 | W-30/W-31 / `p23-cross-accept` | [2026-12-12-p23.md](2026-12-12-p23.md) | 主机 + 交叉编译 PASS；真实驱动/真机待目标环境 |

## Android E2E 与 critical_path 覆盖（P27 / P29）

Android 的关键路径是 **service start → tunnel attach → traffic forwarding →
status snapshot → stream loss → reconnect → fd rebuild → clean stop**，真机入口为
[`scripts/e2e-android.sh`](../../scripts/e2e-android.sh)，完整判据、日志证据
和 Evidence 模板见 [android-e2e.md](android-e2e.md)。

主机侧 CI 不依赖 adb，用 socketpair 代替 VpnService fd，覆盖同一 Go 数据
路径；它证明 facade/session/engine/fd 后端没有回归，但不能替代
`VpnService.establish()`、系统 VPN 授权和真机内核 TUN 行为：

| 关键路径阶段 | 主机侧覆盖（CI 可执行） | 真机脚本断言（P27 / P29） | 真机独有部分 |
|---|---|---|---|
| service start | `TestServiceCriticalPath`：`Start` → `Running`/`StatusJSON.running` | `started engine around fd=...` | 系统 VPN 授权、前台服务生命周期 |
| tunnel attach | `OpenFD` + socketpair；`testgen` 帧回环 | `tunnel ready ... running=true mtu=1500` | `VpnService.establish()` 返回的真实 fd |
| traffic forwarding | `TestServiceCriticalPath` 精确回环；`TestAndroidFDEngineSmoke` 覆盖 `OpenFD→engine→OpenFD`；`snapshot.global.packets` 增长 | `traffic probe complete ... forwarded=true packets=N` | 真实 TUN/驱动、路由与 Doze |
| status snapshot | `TestServiceCriticalPath` 读取同一份 `StatusJSON` | `smoke status {"running":true,...}` | 状态面板/UI 线程 |
| stream loss | `TestReconnectAfterStreamLoss`：`Disconnect()` 后 supervisor 存活、`LastError` 可见、失效 fd 不再暴露 | `disconnected engine running=true`；再次 Traffic `forwarded=false` | 系统撤销 VPN、Doze/省电、真实 fd 失效 |
| reconnect | 同一测试 `Rebuild(newFd)` 后恢复回环；`TestDisconnectReconnectLifecycle` 覆盖 Stop→Start | `reconnected engine around fd=...` + `reconnect=true` + `forwarded=true` | `VpnService.establish()` 时机与系统重连策略 |
| fd rebuild | `TestEngineForwardsAcrossRebuild`：新 fd 回环、旧代际关闭、`LastError` 清空 | `rebuilt engine around fd=...` + `rebuild=true` | Android 替换 fd 的时机 |
| clean stop | `TestServiceCriticalPath`：`Stop`、`Running()==false`、`LastError()==""` | `stopped engine running=false` | 通知/前台服务清理 |

CI 额外执行 `GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build ./...` 与
`go test -exec=true ./...`，保证 Android 测试可编译；这仍不是执行结果。
当前 P29 执行环境没有 Android SDK/NDK 和 adb 设备，因此结果记为**主机
连接/断流/重连 PASS、真机 BLOCKED**，不写成设备 PASS。解除阻塞后按
[android-e2e.md §6](android-e2e.md#6-evidence-模板) 回填证据。

## 平台验收（W-30 / W-31 / P27 / P29 / P38 / P41 / P55 / P56）

Windows/wintun 与 Android VpnService 的真实设备验收入口、判定标准和
Evidence 模板见 [platform-acceptance.md](platform-acceptance.md)。构建机侧
接入检查与逐项状态见 [platform-smoke.md](../platform-smoke.md)，安装/升级
检查见 [platform-install-smoke.md](../platform-install-smoke.md)。只有
`scripts/e2e-windows.ps1` / `scripts/e2e-android.sh` 在目标环境通过后，才应
把对应平台记为真机 PASS；Android 的 critical_path 主机覆盖见上一节，
Windows 的 critical_path、离线用例和指标脚本修复见
[p29-windows-e2e.md](p29-windows-e2e.md)，构建/打包冒烟与产物清单见
[p29-win-smoke.md](p29-win-smoke.md)。

P56 的收敛记录见 [p56-platform-closure.md](p56-platform-closure.md)：19 项
冒烟矩阵是 [platform-smoke-matrix.md](../platform-smoke-matrix.md)，issue
#10/#11 的关闭判据是 [platform-closure.md](../platform-closure.md)，统一安装
步骤是 [install.md](../install.md)。W7、A9、A10 仍为
`BLOCKED`/`NOT RUN`/`BLOCKED`。

## 限制

- 发送端是 Python UDP，接收端故意不存在；验证的是 daemon 的入队、分类、
  整形、AQM 和计数，不是完整转发链路。
- `call` 的 DSCP 由 `IP_TOS` 设置，验证分类表和 per-tin 调度；不模拟真实
  WebRTC 的自适应码率和重传。
- `fair` 用三个源地址代表三个客户端，同一 tin 内由 DRR 字节公平服务。
- 共享开发机的墙钟抖动会影响 pps/时延的绝对值；报告中的整形速率和
  sojourn 在多次运行间应保持同量级，异常时先看 `daemon.log` 和宿主负载。
