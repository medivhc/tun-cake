# P84 Windows / Android 跨平台验收、契约与文档刷新（2026-12-19）

> 分支：`p84-par-platform` · 基线：`origin/main` `4190752`（P83-next squash 合入后）
> · 版本：`0.5.0`（`versionName=0.5.0`、`versionCode=8`，未变更）
> · 固定用例：`TestP84ParPlatformContract` (`tests/contract/p84_par_platform_contract_test.go`)
> 关联：[P82 平台验收与契约刷新](p82-par-platform.md)、
> [P82 V05-08 证据聚合与闭环报告](p82-v05-08-evidence-aggregation.md)、
> [P83 V05-08 证据回填复核单](p83-v05-08-evidence-backfill.md)、
> [性能基准 §38](../benchmarks.md)、[V05 设计平台矩阵 §8](../design/v05-m0.md)、
> [覆盖台账](platform-coverage-ledger.md)、[已知问题](../known-issues.md)

P84 直接从最新 `origin/main` `4190752`（P83-next V05-08 证据回填复核单
squash 合入后，版本 `0.5.0` / Android `versionCode=8`）创建
`p84-par-platform`，不重放上轮未合并的 P83 平台分支文档改动，也不改写
主线已有的 `RELEASE` §3.41–§3.49 / `ROADMAP` §1.51–§1.59、
`CHANGELOG` 既有条目顺序或 V05 设计既有章节。P84 只在相应位置**追加**
新的验收分节与条目：`RELEASE` §3.50、`ROADMAP` §1.60、
`docs/benchmarks.md` §38、`docs/design/v05-m0.md` 末尾新的 §8 平台矩阵
复核节，以及本记录与 `TestP84ParPlatformContract`；同时用验收脚本刷新
由脚本生成的 `docs/acceptance-windows.md` / `docs/acceptance-android.md`。
在干净基线工作区（`branch=p84-par-platform`、`commit=4190752838e2`、
Android `dirty=false`）重跑 Windows 构建机/打包冒烟与 Android x86_64
模拟器 8 阶段关键路径（先清空 `android/app/build`），把本轮单次墙钟、
产物规模/条目、测试二进制与阶段计数追加到
[`docs/benchmarks.md`](../benchmarks.md) §38。V05 平台矩阵复核只追加
§8 说明，明确最新 `backfill` 复核单与 §33–§38 host-only 观测边界，
W7/A9/A10 目标机证据轨道仍未关闭。本轮只改验收记录、基准/平台矩阵说明、
发布/索引文档与契约测试，不改运行时、CLI 默认值、指标名、配置 schema
或版本号。

**结论：Windows 构建机/打包与 Android x86_64 模拟器/产物在 0.5.0 上无
功能回归；W7、A9、A10 状态不变。** 构建机/模拟器 PASS 不等于目标机 PASS，
墙钟耗时只是单次构建/模拟器运行观测，不是吞吐承诺。

## 1. 基线与范围

| 项 | 值 |
|---|---|
| `origin/main` | `4190752`（P83-next V05-08 证据回填复核单 squash 合入后；P82 平台 `e38ebc3` 与 P82 聚合 `62e036e` 已在主线） |
| 既有规范编号（保持不动） | P79 平台 `RELEASE` §3.41 / `ROADMAP` §1.51、P79 V05-07 §3.42 / §1.52、P80 V05-08 工具 §3.43 / §1.53、P80 平台 §3.44 / §1.54、P81 V05-08 采集 §3.45 / §1.55、P81 平台 §3.46 / §1.56、P82 证据聚合 §3.47 / §1.57、P82 平台 §3.48 / §1.58、P83 V05-08 回填复核单 §3.49 / §1.59 |
| 本轮追加编号 | P84 平台验收 `RELEASE` §3.50 / `ROADMAP` §1.60；`docs/benchmarks.md` §38；V05 设计 §8（追加节） |
| 本轮分支 | `p84-par-platform`（从最新 `origin/main` `4190752` 创建；验收在干净工作区执行；生成记录显示 `branch=p84-par-platform`、`commit=4190752838e2`、Android `dirty=false`） |
| 版本 | `0.5.0`；Android `versionName=0.5.0`、`versionCode=8`、包名 `com.medivhc.tuncake.demo` |
| Go | `go1.23.1 linux/amd64` |
| 宿主 | Linux 5.15.0-139-generic x86_64 |
| JDK | OpenJDK 17.0.15 |
| Android SDK / NDK | build-tools 34.0.0/35.0.0；NDK 29.0.14206865 |
| 模拟器 | `ci35`（Google ATD x86_64 / Android 15 / SDK 35），1 GiB data image，`wipe=1`，`/dev/kvm` 可用 |
| 缺失 | Windows 10/11 主机、Wine、`wintun.dll`、管理员权限、arm64 真机/AVD |

主线 `4190752` 已包含 P83-next 的 V05-08 `backfill` 复核单（§3.49 /
§1.59）与恢复后的规范编号；因此本轮**不重排、不重写**任何既有章节，
只在既有内容之后追加 P84 的新分节/条目。验收工作区在运行脚本时干净，
生成记录保持 `branch=p84-par-platform`、`commit=4190752838e2`、
版本 `0.5.0`、Android `dirty=false`。

## 2. Windows 构建机与打包

入口：

```bash
scripts/acceptance-windows.sh
```

结果：`PASS_WITH_BLOCKED`（W0–W6/W8 PASS，W7 `BLOCKED`，Wine `SKIP`）；
单次墙钟耗时 **27.09 s**。生成记录为
[`docs/acceptance-windows.md`](../acceptance-windows.md)。

| 检查 | 状态 | 证据 |
|---|---|---|
| W0 tools | PASS | `go1.23.1 linux/amd64`，`wines=no` |
| W1 platform-sources / cross-build / cross-vet | PASS | selected `open_windows.go` + `system_windows.go`，wintun linked；`windows/amd64` build/vet ok（含主线 P83 V05-08 回填契约与 P84 新增契约） |
| W2 test-compile | PASS | **25** 个 `windows/amd64` 测试二进制（与 P82 持平） |
| W3/W6 host-tests | PASS | host fake-ring + clock + contract tests（linux/amd64，含主线 P83 回填与 P84 平台契约） |
| W6 wintun-module | PASS | `golang.zx2c4.com/wintun v0.0.0-20211104114900-415007cec224` pinned（DLL 由操作者提供） |
| W8 windows-scripts | PASS | `smoke-windows.ps1` + `e2e-windows.ps1` flags/tokens 齐全（含 `-EvidenceJson`） |
| W4 daemon-pe / tunbench-pe | PASS | 两者 PE32+ amd64；daemon 内嵌 `0.5.0` |
| W3/W6 wine-tests | **SKIP** | Wine 未安装；原生运行留在 `windows-latest` |
| W5 package / package-zip / artifacts | PASS | zip 布局正确，两个 exe + `WINDOWS.txt`；不捆绑 `wintun.dll` |
| W7 real-wintun | **BLOCKED** | 需要 Windows 10/11 + 管理员 + 匹配 `wintun.dll`；入口 `scripts/e2e-windows.ps1` |

产物（同一次冒烟，未入库）：

| 项 | 值 |
|---|---|
| 文件 | `dist/windows-smoke/tun-cake-0.5.0-windows-amd64.zip` |
| 大小 | **4,839,133 B** |
| SHA-256 | `85ab47b2da7347934475255d3bd710840c255f2a0552bcb0ed95870370877dab` |
| 条目 / 解压总量 | 135 条目；11,591,194 B |
| 关键成员 | `bin/tun-cake.exe` 7,046,656 B；`bin/tunbench.exe` 2,497,024 B |
| manifest | `commit=4190752838e2`、`go=go1.23.1`、`built_at_utc=2026-12-19T18:51:30Z` |

W7 真机不可用，本轮没有伪造 `e2e-windows.ps1` 日志；状态保持 `BLOCKED`。
构建机 PASS 只说明交叉编译、测试编译、PE、zip 和主机侧 fake-ring 可复现。

## 3. Android 构建、产物与模拟器 8 阶段

入口（干净工作区并先清空 `android/app/build` 后执行）：

```bash
SMOKE_ANDROID_TARGETS=android/arm64,android/amd64 \
ANDROID_EMULATOR_DATA_IMAGE=/tmp/opencode/p65-avd-data.img \
ANDROID_EMULATOR_PARTITION_MB=1024 \
scripts/acceptance-android.sh --emulator
```

结果：`PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 模拟器 8 阶段 PASS，A9
`NOT RUN`，A10 `BLOCKED`）；单次墙钟耗时 **199.14 s**（含清空后 AAR/APK
重建与 AVD 启动/清理）。生成记录为
[`docs/acceptance-android.md`](../acceptance-android.md)。

| 检查 | 状态 | 证据 |
|---|---|---|
| A1 android-cross-build / android-cross-vet | PASS | `GOOS=android GOARCH=arm64` build/vet ok |
| A2 android-test-compile | PASS | 测试编译通过（含 `tests/integration`） |
| A5 android-aar | PASS | 脚本当次测得 4,435,672 B / 7 条目；最终落盘 AAR 4,435,664 B |
| A8 android-emulator | PASS（模拟器） | `ci35` install → start → tunnel → traffic → disconnect → stream loss → reconnect → traffic → rebuild → stop 全部 PASS |
| A9 android-performance/Doze | **NOT RUN** | 需 arm64 真机、`taskset`/Perfetto 与 Doze 场景 |
| A10 android-real-device | **BLOCKED** | 无 `ANDROID_SERIAL`/`--android-serial`；arm64 真机未执行 |

| 产物 | 大小 | 关键字段 |
|---|---|---|
| `android/app/libs/tuncake.aar` | 4,435,664 B（最终落盘；A5 脚本当次测得 4,435,672 B） | SHA-256 `489275311395228f59b1855bac01248edfcec1114c0852917699015d79af5c16`；7 条目：`AndroidManifest.xml`、`proguard.txt`、`classes.jar`、`jni/arm64-v8a/libgojni.so`、`jni/x86_64/libgojni.so`、`R.txt`、`res/` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,693,077 B | SHA-256 `2dd59957b4b18e06885f9e4de48b94035742f68c581899d68cbe3b9293417514`；`versionCode=8`、`versionName=0.5.0`、包名 `com.medivhc.tuncake.demo`；`arm64-v8a` + `x86_64` |

口径说明：A5 先构建一次 AAR 并由脚本记录字节数，A8 的模拟器入口会再构建
一次 AAR/APK，因此最终落盘 AAR 与 A5 当次报告值有元数据级差异，均保持
7 条目/双 ABI（KI-13 仍不能宣称逐字节可复现）。

模拟器阶段读数（同轮 `dist/android-emulator-report.md`）：

```text
start: started engine around fd=112
tunnel: tunnel ready fd=112 rebuild=false reconnect=false running=true mtu=1500
traffic: sent=2000 send_errors=0 before_packets=5 packets=530 bytes=540052 forwarded=true
disconnect: disconnected engine running=true
stream loss: sent=2000 send_errors=0 before_packets=530 packets=530 bytes=540052 forwarded=false
reconnect: reconnected engine around fd=117
reconnect traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
rebuild: rebuilt engine around fd=121
stop: stopped engine running=false
e2e-android: PASS traffic_packets=530 reconnect_traffic_packets=1998
```

首次 `traffic_packets=530`（`bytes=540052`）与 stream-loss
`before_packets=530` 一致；stream-loss 阶段 `packets=530` 未增长、
`forwarded=false`、`send_errors=0`（脚本 8 阶段判定 PASS）；重连与重建流量
`send_errors=0`、`forwarded=true`，`reconnect_traffic_packets=1998`。fd
路径为 112→117→121（start/reconnect/rebuild 各自分配/记录；stop 后
`running=false`）。A8 只覆盖 x86_64 模拟器；不覆盖 arm64 真机、厂商
ROM/内核差异、屏幕授权弹窗和 Doze。模拟器 PASS 不升级为真机 PASS。A9
仍 `NOT RUN`、A10 仍 `BLOCKED`。

## 4. V05 设计平台矩阵缺口复核（append-only）

复核对象：[`docs/design/v05-m0.md`](../design/v05-m0.md) 既有 §5/§6 与
主线已合入的 P83 V05-08 回填复核单（§3.49 / §1.59）。P84 遵守
append-only 约束，不修改既有 §5/§6 注记与编号，而在设计文档末尾追加
新的 §8“P84 平台矩阵复核（append-only）”，刷新以下缺口：

| 缺口 | P84 追加修正（不改既有章节） |
|---|---|
| 平台矩阵仍只引用 §33–§37，未纳入最新验收基线 §38 | 新 §8 明确 `docs/benchmarks.md` §33（V05-06 trace host 基准）与 §34/§35/§36/§37/§38（平台验收基线观测）均为主机侧/模拟器单次观测，不是 Windows/Android 目标机吞吐、容量或 Doze 承诺，也不替代 §26 真实 TUN 数字 |
| 主线 P83 新增的 V05-08 `backfill` 复核单边界未在平台矩阵刷新 | 新 §8 明确 `scripts/v05-platform-evidence.py backfill`（`scripts/v05-platform-evidence.sh backfill`）只从 `tun-cake.v05-platform-evidence-report/v1` 生成 `tun-cake.v05-platform-evidence-backfill/v1` 人工复核单，固定 `platform_status` 与 `baseline_status`、`review_required=true`、`applied=false`、`upgrades_status=false`，拒绝不安全报告，不自动回填矩阵/台账、不产生任何平台状态升级；`report` 仍只派生 `evidence_status`/`closure_ready`（默认拒绝 synthetic PASS），`emit`/`validate`/`preflight` 边界不变 |
| 工具与 AAR/CLI、`OpenFD`、fd CLOEXEC 的边界需保持 | 新 §8 明确 `preflight`/`validate`/`emit`/`report`/`backfill` 与 e2e `-EvidenceJson`/`--evidence-json` 只是宿主/目标机脚本，不进入 AAR/APK、不打包 CLI/`trace export`/`--runtime`/聚合/golden，不改 `OpenFD`、fd CLOEXEC、session 重建或数据面；Linux 保持 GA，Windows/Wintun 与 Android VpnService 保持 preview |
| 目标机证据轨道与 W7/A9/A10 状态需随本轮刷新 | 新 §8 明确 Windows 真实 Wintun（W7）仍 `BLOCKED`、Android arm64 真机 A10 仍 `BLOCKED`、Doze/性能 A9 仍 `NOT RUN`；只有目标机原始日志通过 `validate` 并人工回填矩阵/台账才可升级，主机 `preflight`/`emit`/`report`/`backfill` 或构建机/模拟器 PASS（A8 不升级为 A10 真机 PASS）均不解除 |
| 既有编号与 CHANGELOG 顺序容易被上轮冲突重写 | 既有 `RELEASE` §3.41–§3.49 / `ROADMAP` §1.51–§1.59 / `CHANGELOG` 既有条目与设计 §5/§6 全部保持原样；P84 只追加 §3.50 / §1.60 / §38 / 设计 §8 与新的索引/记录条目 |

平台状态不变：W7 `BLOCKED`、A9 `NOT RUN`、A10 `BLOCKED`，KI-01…KI-14
保持原状；只有目标机原始日志可解除阻塞。V05-08 工具已由
`TestP80V0508PlatformEvidenceContract`、
`TestP81V0508EvidenceCaptureContract`、
`TestP82V0508EvidenceAggregationContract` 与
`TestP83V0508EvidenceBackfillContract` 在 Linux 构建机固定，本轮未改
运行时，也未把构建机/模拟器证据升级为 Android 真机或 Windows Wintun 证据。

## 5. 与 P82 对比

P82 基线取自 [`p82-par-platform.md`](p82-par-platform.md)（主线
`5970d31` + 重排提交 `ebfb4a2`，版本 `0.5.0` / `versionCode=8`；随后
P82 平台 `e38ebc3`、P82 V05-08 聚合 `62e036e` 与 P83 V05-08 回填复核单
`4190752` 合入主线）。P84 基线 `4190752` 不重排既有文档。

| 指标 | P82 | P84 | 差异 / 判断 |
|---|---|---|---|
| 基线 | `5970d31` + 重排 `ebfb4a2` | `4190752`（append-only） | 基于最新主线；既有 §3.41–§3.49 / §1.51–§1.59 与 CHANGELOG 顺序不改，P84 追加 §3.50 / §1.60 / §38；版本仍 0.5.0 / versionCode=8 |
| Windows 版本 | 0.5.0 | 0.5.0 | 不变；`daemon-pe` 内嵌 0.5.0 |
| Windows zip | 4,815,060 B / 132 条目 | 4,839,133 B / 135 条目 | +24,073 B（+0.50%）；条目 +3（P84 记录/文档与索引随包）；`tun-cake.exe` 7,046,656 B 不变，`tunbench.exe` 2,497,024 B 不变 |
| Windows 解压总量 | 11,506,262 B | 11,591,194 B | +84,932 B（+0.74%）；文档/契约增量 |
| Windows 测试二进制 | 25 | 25 | 持平 |
| Windows 墙钟耗时 | 12.910 s | 27.09 s | +14.180 s（+109.84%），单次共享宿主观测，不作门禁 |
| Android 版本 | 0.5.0 / versionCode=8 | 0.5.0 / versionCode=8 | 不变；APK `versionName=0.5.0`、`versionCode=8` |
| Android AAR | 落盘 4,435,624 B / 脚本 4,435,638 B | 落盘 4,435,664 B / 脚本 4,435,672 B | 落盘 +40 B / 脚本 +34 B（重建/归档元数据波动）；仍 7 条目/双 ABI，不能宣称逐字节可复现（KI-13） |
| Android APK | 8,693,085 B | 8,693,077 B | -8 B；重建后 SHA-256 变化，`versionCode=8`、`0.5.0`、双 ABI 不变 |
| 首次 `traffic_packets` | 1998 | 530 | -1468（bytes 2,049,156→540,052，`before_packets=5`）；单次模拟器探针观测，8 阶段全 PASS |
| stream-loss `send_errors` | 0 | 0 | 持平；`before_packets=530`、`packets=530`、`forwarded=false`，8 阶段判定 PASS |
| `reconnect_traffic_packets` | 1998 | 1998 | 持平（bytes 2,049,156）；`send_errors=0`、`forwarded=true` |
| Android fd 路径 | 112 → 117 → 120 | 112 → 117 → 121 | 重连/重建分配新数值 fd；stop 后 `running=false`，按脚本无残留断言 |
| Android 墙钟耗时 | 230.350 s | 199.14 s | -31.210 s（-13.55%）；清空 `android/app/build` 在干净工作区（`dirty=false`）重建并含 AVD 启动/清理，单次共享宿主观测，不作门禁 |
| W7 / A9 / A10 | BLOCKED / NOT RUN / BLOCKED | BLOCKED / NOT RUN / BLOCKED | 未升级 |

判定：Windows 构建机/打包与 Android 模拟器关键路径在 0.5.0 上均 PASS，无
功能回退。Windows zip 增量来自追加的 V05/P84 文档、验收记录与契约随包；
APK/AAR 字节差来自重建/归档元数据，不能宣称逐字节可复现。
`traffic_packets`、fd 数值与单次墙钟是模拟器/宿主观测差异，所有阶段断言保持
通过。

## 6. 契约与验证

本轮验证：

```bash
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./tests/contract
go test -count=1 ./...
make verify-version
```

- `go test -count=1 ./...` 全绿（Linux 构建机）；`tests/contract` 包含新增
  `TestP84ParPlatformContract`，并保留 `TestP83V0508EvidenceBackfillContract`、
  `TestP82ParPlatformContract`、`TestP82V0508EvidenceAggregationContract`、
  `TestP81V0508EvidenceCaptureContract`、`TestP81ParPlatformContract`、
  `TestP80V0508PlatformEvidenceContract`、`TestP80ParPlatformContract`、
  `TestP79V0507DocsMigrationReleaseContract`、`TestP79ParPlatformContract`、
  `TestP78V0506PerformanceCapacityContract` 与 `TestP78ParPlatformContract`。
- `make verify-version`：版本保持 `0.5.0`，Android `versionCode=8`、
  `versionName=0.5.0`。
- `docs/benchmarks.md` 追加 §38“P84 跨平台验收基线”，记录 Windows/Android
  单次墙钟、产物规模/条目、测试二进制与阶段计数；明确为验收基线观测而非
  吞吐基准，不替代 §26 的真实 TUN 数据面数字或 §33 的 V05-06 host 基准。
- `docs/design/v05-m0.md` 追加 §8 平台矩阵复核；既有 §5/§6 未改写，
  W7/A9/A10 未升级。
- `docs/RELEASE.md` 追加 §3.50、`docs/ROADMAP.md` 追加 §1.60、
  `CHANGELOG.md` 增加 P84 条目；既有 §3.41–§3.49 / §1.51–§1.59 与既有
  CHANGELOG 条目顺序保持不动；验收/契约索引与 known-issues 只追加 P84
  条目。

## 7. 本轮结论与边界

- 在最新 `origin/main` `4190752` 上复跑通过：Windows 构建机/打包冒烟
  `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、Wine `SKIP`，zip
  4,839,133 B / 135 条目、25 个测试二进制、27.09 s）与 Android x86_64
  模拟器 8 阶段 `PASS`（AAR 7 条目、最终落盘 4,435,664 B / 脚本
  4,435,672 B、APK 8,693,077 B、双 ABI、`versionCode=8`、
  `traffic_packets=530`、`reconnect_traffic_packets=1998`、fd
  112→117→121、199.14 s；A9 `NOT RUN`、A10 `BLOCKED`）。
- **W7 仍 `BLOCKED`、A9 仍 `NOT RUN`、A10 仍 `BLOCKED`**；构建机/模拟器
  PASS 不升级为目标机 PASS。
- 版本保持 `0.5.0`、Android `versionCode=8`，CLI 默认值、指标名和配置
  schema 未变；P84 只追加文档/记录/契约，不改既有编号、顺序或主线新章节，
  也未重跑真实 TUN/soak（数据面证据沿用 P71 与 `docs/benchmarks.md`
  §26–§30，V05-06 host 基准沿用 §33）。
- 生成文档记录的是运行时分支与基线提交；原始 JSON 与日志在 `dist/`，
  不提交。验收记录不泄漏宿主用户目录路径。
