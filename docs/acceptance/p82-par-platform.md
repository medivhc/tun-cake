# P82 Windows / Android 跨平台验收、契约与文档刷新（2026-12-19）

> 分支：`p82-par-platform` · 基线：`origin/main` `5970d31`（P81 平台 squash 合入后）
> · 重排提交：`ebfb4a2`（恢复被 P81 平台 squash 覆盖的 P81 V05-08 采集记录/索引并统一 V05 编号）· 版本：`0.5.0`（未变更）· 固定用例：`TestP82ParPlatformContract`
> (`tests/contract/p82_par_platform_contract_test.go`)
> 关联：[P81 平台验收与契约刷新](p81-par-platform.md)、
> [P81 V05-08 证据采集接入](p81-v05-08-evidence-capture.md)、
> [P80 V05-08 平台闭环证据工具](p80-v05-08-platform-evidence.md)、
> [性能基准 §37](../benchmarks.md)、[覆盖台账](platform-coverage-ledger.md)、
> [已知问题](../known-issues.md)、[V05 设计平台矩阵](../design/v05-m0.md)

P82 在 `origin/main` `5970d31`（P81 平台 squash 合入后）上先以重排提交
`ebfb4a2` 修复 P81 平台 squash 覆盖 V05-08 采集记录/索引与 P79/P80/P81
编号的文档冲突：恢复被 `5970d31` 覆盖的
[`p81-v05-08-evidence-capture.md`](p81-v05-08-evidence-capture.md)、
`CHANGELOG` P81 V05-08 采集条目、known-issues P81 采集复核、验收/契约索引、
`docs/design/v05-m0.md` §5/§6 注记与 P80 V05-08 记录编号说明，并把重复/错位
编号保持规范顺序：P79 平台 `RELEASE` §3.41 / `ROADMAP` §1.51、P79 V05-07
§3.42 / §1.52、P80 V05-08 工具 §3.43 / §1.53、P80 平台 §3.44 / §1.54、
P81 V05-08 采集 §3.45 / §1.55、P81 平台 §3.46 / §1.56、P82 V05-08 聚合
§3.47 / §1.57 与 P82 平台 §3.48 / §1.58（P83 恢复规范编号后）；随后在重排后的
干净工作区（`commit=ebfb4a2adcc6`、Android `dirty=false`）重跑 Windows
构建机/打包冒烟与 Android x86_64 模拟器 8 阶段关键路径（清空
`android/app/build` 后重建），把本轮单次墙钟、产物规模/条目、测试二进制
与阶段计数写入 [`docs/benchmarks.md`](../benchmarks.md) §37；同时复核
[`docs/design/v05-m0.md`](../design/v05-m0.md) §5/§6 平台矩阵，补齐 P81
V05-08 采集接线（`emit` + e2e `-EvidenceJson`/`--evidence-json`）验证口径、
host-only §33/§34/§35/§36/§37 边界与仍未关闭的 V05-08 目标机证据轨道。
本轮只改验收记录、文档、平台矩阵说明与契约测试，不改运行时、CLI 默认值、
指标名、配置 schema 或版本号。

**结论：Windows 构建机/打包与 Android x86_64 模拟器/产物在 0.5.0 上无
功能回归；W7、A9、A10 状态不变。** 构建机/模拟器 PASS 不等于目标机 PASS，
墙钟耗时只是单次构建/模拟器运行观测，不是吞吐承诺。

## 1. 基线与范围

| 项 | 值 |
|---|---|
| `origin/main` | `5970d31`（P81 平台 squash 合入后；P81 V05-08 采集 `bb9b4cb` 已在主线） |
| 重排提交 | `ebfb4a2`（恢复被 P81 平台 squash 覆盖的 P81 V05-08 采集记录/索引；规范编号：P79 平台 §3.41/§1.51、P79 V05-07 §3.42/§1.52、P80 V05-08 §3.43/§1.53、P80 平台 §3.44/§1.54、P81 采集 §3.45/§1.55、P81 平台 §3.46/§1.56、P82 聚合 §3.47/§1.57、P82 平台 §3.48/§1.58，P83 恢复） |
| 本轮分支 | `p82-par-platform`（从 `origin/main` `5970d31` 创建；验收在干净工作区执行；验收记录显示 `commit=ebfb4a2adcc6`、Android `dirty=false`） |
| 版本 | `0.5.0`；Android `versionName=0.5.0`、`versionCode=8`、包名 `com.medivhc.tuncake.demo` |
| Go | `go1.23.1 linux/amd64` |
| 宿主 | Linux 5.15.0-139-generic x86_64 |
| JDK | OpenJDK 17.0.15 |
| Android SDK / NDK | build-tools 34.0.0/35.0.0；NDK 29.0.14206865 |
| 模拟器 | `ci35`（Google ATD x86_64 / Android 15 / SDK 35），1 GiB data image，`wipe=1`，`/dev/kvm` 可用 |
| 缺失 | Windows 10/11 主机、Wine、`wintun.dll`、管理员权限、arm64 真机/AVD |

`5970d31` 的 P81 平台 squash 合并覆盖了 P81 V05-08 采集的文档/索引条目
（`CHANGELOG` P81 采集条目、`RELEASE` §3.45、`ROADMAP` §1.55、known-issues
P81 采集复核、验收/契约索引与 `docs/design/v05-m0.md` §5/§6 采集注记），
并留下 P79/P80/P81 章节编号错位。本轮先以 `ebfb4a2` 恢复 V05-08 采集记录、
P80 V05-08 编号说明并统一编号，再执行验收；验收工作区干净，
`docs/acceptance-windows.md` / `docs/acceptance-android.md` 显示
`branch=p82-par-platform`、`commit=ebfb4a2adcc6`、版本 `0.5.0`、
Android `dirty=false`。

## 2. Windows 构建机与打包

入口：

```bash
scripts/acceptance-windows.sh
```

结果：`PASS_WITH_BLOCKED`（W0–W6/W8 PASS，W7 `BLOCKED`，Wine `SKIP`）；
单次墙钟耗时 **12.910 s**。生成记录为
[`docs/acceptance-windows.md`](../acceptance-windows.md)。

| 检查 | 状态 | 证据 |
|---|---|---|
| W0 tools | PASS | `go1.23.1 linux/amd64`，`wines=no` |
| W1 platform-sources / cross-build / cross-vet | PASS | selected `open_windows.go` + `system_windows.go`，wintun linked；`windows/amd64` build/vet ok（含恢复后的 P81 V05-08 采集记录与统一编号文档） |
| W2 test-compile | PASS | **25** 个 `windows/amd64` 测试二进制（与 P81 持平） |
| W3/W6 host-tests | PASS | host fake-ring + clock + contract tests（linux/amd64，含恢复后的 P81 V05-08 采集契约） |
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
| 大小 | **4,815,060 B** |
| SHA-256 | `d2790a707791a531b0a6e5770cfec56806bb0e899add462212dfc6916be1cd11` |
| 条目 / 解压总量 | 132 条目；11,506,262 B |
| 关键成员 | `bin/tun-cake.exe` 7,046,656 B；`bin/tunbench.exe` 2,497,024 B |
| manifest | `commit=ebfb4a2adcc6`、`go=go1.23.1`、`built_at_utc=2026-12-19T16:23:33Z` |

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
`NOT RUN`，A10 `BLOCKED`）；单次墙钟耗时 **230.350 s**（含清空后 AAR/APK
重建与 AVD 启动/清理）。生成记录为
[`docs/acceptance-android.md`](../acceptance-android.md)。

| 检查 | 状态 | 证据 |
|---|---|---|
| A1 android-cross-build / android-cross-vet | PASS | `GOOS=android GOARCH=arm64` build/vet ok |
| A2 android-test-compile | PASS | 测试编译通过（含 `tests/integration`） |
| A5 android-aar | PASS | 脚本当次测得 4,435,638 B / 7 条目；最终落盘 AAR 4,435,624 B |
| A8 android-emulator | PASS（模拟器） | `ci35` install → start → tunnel → traffic → disconnect → stream loss → reconnect → traffic → rebuild → stop 全部 PASS |
| A9 android-performance/Doze | **NOT RUN** | 需 arm64 真机、`taskset`/Perfetto 与 Doze 场景 |
| A10 android-real-device | **BLOCKED** | 无 `ANDROID_SERIAL`/`--android-serial`；arm64 真机未执行 |

| 产物 | 大小 | 关键字段 |
|---|---|---|
| `android/app/libs/tuncake.aar` | 4,435,624 B（最终落盘；A5 脚本当次测得 4,435,638 B） | SHA-256 `d5ae7f4d3a7e5b38777bbe86fa48e58ae08bea068a6fb64c3d52d92424d6df8a`；7 条目：`AndroidManifest.xml`、`proguard.txt`、`classes.jar`、`jni/arm64-v8a/libgojni.so`、`jni/x86_64/libgojni.so`、`R.txt`、`res/` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,693,085 B | SHA-256 `12bbcd98f601e3c0045bdeff0f9924c8e52fa2cb1bdfce7a4fdbff2276be7ac5`；`versionCode=8`、`versionName=0.5.0`、包名 `com.medivhc.tuncake.demo`；`arm64-v8a` + `x86_64` |

口径说明：A5 先构建一次 AAR 并由脚本记录字节数，A8 的模拟器入口会再构建
一次 AAR/APK，因此最终落盘 AAR 与 A5 当次报告值有元数据级差异，均保持
7 条目/双 ABI（KI-13 仍不能宣称逐字节可复现）。

模拟器阶段读数（同轮 `dist/android-emulator-report.md`）：

```text
start: around fd=112
tunnel: fd=112 rebuild=false reconnect=false running=true mtu=1500
traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
disconnect: disconnected engine running=true
stream loss: sent=2000 send_errors=0 before_packets=1998 packets=1998 bytes=2049156 forwarded=false
reconnect: around fd=117
reconnect traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
rebuild: around fd=120
stop: stopped engine running=false
e2e-android: PASS traffic_packets=1998 reconnect_traffic_packets=1998
```

首次 `traffic_packets=1998` 与 stream-loss `before_packets=1998` 一致；
stream-loss 阶段 `packets` 维持 1998、`forwarded=false`（流断开后无新包
转发，脚本 8 阶段判定 PASS）；重连与重建流量 `send_errors=0`、
`forwarded=true`。fd 路径为 112→117→120（start/reconnect/rebuild 各自
分配/记录；stop 后 `running=false`）。A8 只覆盖 x86_64 模拟器；不覆盖
arm64 真机、厂商 ROM/内核差异、屏幕授权弹窗和 Doze。模拟器 PASS 不升级为
真机 PASS。A9 仍 `NOT RUN`、A10 仍 `BLOCKED`。

## 4. V05 设计平台矩阵缺口复核

复核对象：[`docs/design/v05-m0.md`](../design/v05-m0.md) §5/§6“平台说明
（issue #10 / #11）”。P82 在 `5970d31`（P81 平台 squash）后复核 V05-08
平台闭环轨道：P81 V05-08 采集记录/索引被平台 squash 覆盖、P79/P80/P81
编号错位、采集接线（`emit` + e2e `-EvidenceJson`/`--evidence-json`）与
host-only §33–§37 边界尚未写入矩阵。发现并修正如下：

| 缺口 | P82 修正 |
|---|---|
| `5970d31` 覆盖 P81 V05-08 采集的 `CHANGELOG`/`RELEASE`/`ROADMAP`/known-issues/验收索引/设计 §5/§6 记录并留下编号错位 | 重排提交 `ebfb4a2` 恢复 `p81-v05-08-evidence-capture.md`、P80 V05-08 编号说明与全部索引记录；保持规范编号：P79 平台 §3.41/§1.51、P79 V05-07 §3.42/§1.52、P80 V05-08 §3.43/§1.53、P80 平台 §3.44/§1.54、P81 采集 §3.45/§1.55、P81 平台 §3.46/§1.56、P82 聚合 §3.47/§1.57、P82 平台 §3.48/§1.58（P83 恢复） |
| V05-08 采集入口（`emit` 与 e2e 脚本证据 JSON）未写入平台矩阵 | §6 明确 `scripts/v05-platform-evidence.py emit`、`scripts/e2e-windows.ps1 -EvidenceJson` 与 `scripts/e2e-android.sh --evidence-json` 仅在目标机 PASS 时生成 `tun-cake.v05-platform-evidence/v1` bundle，仍由 `validate` 校验原始日志 token（validator 默认拒绝 `synthetic: true` 的合成 PASS）；不升级任何状态 |
| 采集脚本是否改变 AAR/CLI、`OpenFD`、fd CLOEXEC 或目标机边界未说明 | 明确采集/校验脚本只是宿主/目标机脚本，不进入 AAR/APK，不打包 CLI/`trace export`/`--runtime`/聚合/golden，不改 `OpenFD`、fd CLOEXEC、session 重建或数据面；Linux 保持 GA，Windows/Wintun 与 Android VpnService 保持 preview |
| 验收基线容易混入目标机性能/容量/Doze 证据 | 明确 `docs/benchmarks.md` §33（V05-06 trace host 基准）与 §34/§35/§36/§37（平台验收基线观测）均为主机侧/模拟器单次观测，不是 Windows/Android 目标机吞吐、容量或 Doze 承诺，也不替代 §26 真实 TUN 数字 |
| V05-08 平台闭环轨道与 W7/A9/A10 状态未随本轮刷新 | 保留并更新 V05-08 缺口说明：Windows 真实 Wintun（W7）仍 `BLOCKED`、Android arm64 真机 A10 仍 `BLOCKED`、Doze/性能 A9 仍 `NOT RUN`；只有目标机原始日志通过 `validate` 并回填矩阵/台账才可升级；主机 `preflight`、`emit` 或构建机/模拟器 PASS 均不解除 |
| §5 进度注记与 §6 注记未覆盖 P82 重排/验收口径 | 恢复 P81 V05-08 进度注记与平台矩阵注记，追加 P82 重排与平台矩阵复核注记，统一指向 §34/§35/§36/§37 与 §3.41–§3.48 / §1.51–§1.58 |

平台状态不变：W7 `BLOCKED`、A9 `NOT RUN`、A10 `BLOCKED`，KI-01…KI-14
保持原状；只有目标机原始日志可解除阻塞。V05-08 的采集/校验工具已由
`TestP81V0508EvidenceCaptureContract` 与 `TestP80V0508PlatformEvidenceContract`
在 Linux 构建机固定；本轮未改运行时，也未把构建机/模拟器证据升级为
Android 真机或 Windows Wintun 证据。

## 5. 与 P81 对比

P81 基线取自 [`p81-par-platform.md`](p81-par-platform.md)（`131ce62` +
重排提交 `069d913`，版本 `0.5.0` / `versionCode=8`；随后 P81 V05-08 采集
`bb9b4cb` 与 P81 平台 `5970d31` 合入）。

| 指标 | P81 | P82 | 差异 / 判断 |
|---|---|---|---|
| 基线 | `131ce62` + 重排 `069d913` | `5970d31` + 重排 `ebfb4a2` | 恢复被 P81 平台 squash 覆盖的 V05-08 采集文档/索引并统一编号；版本仍 0.5.0 / versionCode=8 |
| Windows 版本 | 0.5.0 | 0.5.0 | 不变；`daemon-pe` 内嵌 0.5.0 |
| Windows zip | 4,796,409 B / 130 条目 | 4,815,060 B / 132 条目 | +18,651 B（+0.39%）；条目 +2（文档恢复/更新随包）；`tun-cake.exe` 7,046,656 B 不变，`tunbench.exe` 2,497,024 B 不变 |
| Windows 解压总量 | 11,441,651 B | 11,506,262 B | +64,611 B（+0.56%）；文档恢复/更新增量 |
| Windows 测试二进制 | 25 | 25 | 持平 |
| Windows 墙钟耗时 | 16.236 s | 12.910 s | -3.326 s（-20.49%），单次共享宿主观测，不作门禁 |
| Android 版本 | 0.5.0 / versionCode=8 | 0.5.0 / versionCode=8 | 不变；APK `versionName=0.5.0`、`versionCode=8` |
| Android AAR | 落盘 4,435,653 B / 脚本 4,435,587 B | 落盘 4,435,624 B / 脚本 4,435,638 B | 落盘 -29 B / 脚本当次 +51 B（重建/归档元数据波动）；仍 7 条目/双 ABI，不能宣称逐字节可复现（KI-13） |
| Android APK | 8,693,085 B | 8,693,085 B | 字节数持平；重建后 SHA-256 变化，`versionCode=8`、`0.5.0`、双 ABI 不变 |
| 首次 `traffic_packets` | 1998 | 1998 | 持平（bytes 2,049,156）；stream-loss `before_packets=1998`、`packets=1998`、`forwarded=false`，8 阶段全 PASS |
| stream-loss `send_errors` | 2000 | 0 | 流断开后无新包转发、`forwarded=false`，脚本 8 阶段判定 PASS；单次模拟器观测差异 |
| `reconnect_traffic_packets` | 1998 | 1998 | 持平（bytes 2,049,156）；`send_errors=0`、`forwarded=true` |
| Android fd 路径 | 112 → 111 → 119 | 112 → 117 → 120 | 重连/重建分配新数值 fd；stop 后 `running=false`，按脚本无残留断言 |
| Android 墙钟耗时 | 98.818 s | 230.350 s | +131.532 s（+133.11%）；清空 `android/app/build` 在干净工作区（`dirty=false`）从零重建并含 AVD 启动/清理，单次共享宿主观测，不作门禁 |
| W7 / A9 / A10 | BLOCKED / NOT RUN / BLOCKED | BLOCKED / NOT RUN / BLOCKED | 未升级 |

判定：Windows 构建机/打包与 Android 模拟器关键路径在 0.5.0 上均 PASS，无
功能回退。Windows zip 增量来自恢复的 P81 V05-08 采集/索引文档随包；APK/AAR
字节差来自重建/归档元数据，不能宣称逐字节可复现。`traffic_packets`、
`send_errors`、fd 数值与单次墙钟是模拟器/宿主观测差异，所有阶段断言保持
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
  `TestP82ParPlatformContract`，并保留恢复后的
  `TestP81V0508EvidenceCaptureContract`、`TestP81ParPlatformContract`、
  `TestP80V0508PlatformEvidenceContract`、`TestP80ParPlatformContract`、
  `TestP79V0507DocsMigrationReleaseContract`、`TestP79ParPlatformContract`、
  `TestP78V0506PerformanceCapacityContract` 与 `TestP78ParPlatformContract`。
- `make verify-version`：版本保持 `0.5.0`，Android `versionCode=8`、
  `versionName=0.5.0`。
- `docs/benchmarks.md` 新增 §37“P82 跨平台验收基线”，记录 Windows/Android
  单次墙钟、产物规模/条目、测试二进制与阶段计数；明确为验收基线观测而非
  吞吐基准，不替代 §26 的真实 TUN 数据面数字或 §33 的 V05-06 host 基准。
- `docs/design/v05-m0.md` §5/§6 已按 §4 的缺口表刷新；W7/A9/A10 未升级。

## 7. 本轮结论与边界

- 在 `origin/main` `5970d31` + 重排提交 `ebfb4a2` 上复跑通过：Windows
  构建机/打包冒烟 `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、Wine
  `SKIP`，zip 4,815,060 B / 132 条目、25 个测试二进制、12.910 s）与
  Android x86_64 模拟器 8 阶段 `PASS`（AAR 7 条目、最终落盘 4,435,624 B /
  脚本 4,435,638 B、APK 8,693,085 B、双 ABI、`versionCode=8`、
  `traffic_packets=1998`、`reconnect_traffic_packets=1998`、fd
  112→117→120、230.350 s；A9 `NOT RUN`、A10 `BLOCKED`）。
- **W7 仍 `BLOCKED`、A9 仍 `NOT RUN`、A10 仍 `BLOCKED`**；构建机/模拟器
  PASS 不升级为目标机 PASS。
- 版本保持 `0.5.0`、Android `versionCode=8`，CLI 默认值、指标名和配置
  schema 未变；V05-08 采集文档/索引与编号已恢复统一，P82 没有运行时改动，
  也未重跑真实 TUN/soak（数据面证据沿用 P71 与 `docs/benchmarks.md`
  §26–§30，V05-06 host 基准沿用 §33）。
- 生成文档记录的是运行时分支与基线提交；原始 JSON 与日志在 `dist/`，
  不提交。验收记录不泄漏宿主用户目录路径。
