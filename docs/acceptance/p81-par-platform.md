# P81 Windows / Android 跨平台验收、契约与文档刷新（2026-12-19）

> 分支：`p81-par-platform` · 基线：`origin/main` `131ce62`（P80 平台 squash 与 V05-08 合入后）
> · 重排提交：`069d913`（恢复被 P80 平台 squash 覆盖的 V05-08 文档/索引，统一 P79 V05-07、P79 平台、P80 V05-08、P80 平台的 `RELEASE`/`ROADMAP` 编号）· 版本：`0.5.0`（未变更）· 固定用例：`TestP81ParPlatformContract`
> (`tests/contract/p81_par_platform_contract_test.go`)
> 关联：[P80 平台验收与契约刷新](p80-par-platform.md)、
> [P80 V05-08 平台闭环证据工具](p80-v05-08-platform-evidence.md)、
> [性能基准 §36](../benchmarks.md)、[覆盖台账](platform-coverage-ledger.md)、
> [已知问题](../known-issues.md)、[V05 设计平台矩阵](../design/v05-m0.md)

P81 在 `origin/main` `131ce62` 上先以重排提交 `069d913` 修复 P80 平台
squash 与 V05-08 合并 `main` 后的文档冲突：恢复被 `131ce62` 覆盖的
V05-08 工具记录、schema 链接、`CHANGELOG`/known-issues/验收与契约索引及
`docs/design/v05-m0.md` §5/§6 注记，并把重复编号统一为 P79 V05-07
`RELEASE` §3.41 / `ROADMAP` §1.51、P79 平台 §3.42 / §1.52、P80 V05-08
§3.43 / §1.53、P80 平台 §3.44 / §1.54、P81 V05-08 采集 §3.45 / §1.55 与本
P81 平台记录 §3.46 / §1.56（P82 恢复后再确认该顺序）；随后在重排后的
干净工作区（`commit=069d91383288`、Android `dirty=false`）重跑 Windows
构建机/打包冒烟与 Android x86_64 模拟器 8 阶段关键路径（清空
`android/app/build` 后重建），把本轮单次墙钟、产物规模/条目、测试二进制
与阶段计数写入 [`docs/benchmarks.md`](../benchmarks.md) §36；同时复核
[`docs/design/v05-m0.md`](../design/v05-m0.md) §6 平台矩阵，补齐 V05-08
目标机证据 preflight/validator 的验证口径（只读 preflight 不输出 PASS、
bundle 默认拒绝 synthetic PASS、AAR/CLI 边界、host-only §33/§34/§35/§36
观测口径）以及仍未关闭的 V05-08 目标机证据轨道。本轮只改验收记录、文档、
平台矩阵说明与契约测试，不改运行时、CLI 默认值、指标名、配置 schema 或
版本号。

> P82 恢复说明（2026-12-19，基线 `main` `5970d31`）：P81 平台 squash 合并
> 再次覆盖了 P81 V05-08 与 P79/P80 记录并倒置编号；P82 恢复规范编号
> （P79 平台 §3.41/§1.51、P79 V05-07 §3.42/§1.52、P80 V05-08
> §3.43/§1.53、P80 平台 §3.44/§1.54、P81 V05-08 §3.45/§1.55），本
> P81 平台记录现固定为 `RELEASE` §3.46 / `ROADMAP` §1.56，验收数据与
> 平台状态不变。

**结论：Windows 构建机/打包与 Android x86_64 模拟器/产物在 0.5.0 上无
功能回归；W7、A9、A10 状态不变。** 构建机/模拟器 PASS 不等于目标机 PASS，
墙钟耗时只是单次构建/模拟器运行观测，不是吞吐承诺。

## 1. 基线与范围

| 项 | 值 |
|---|---|
| `origin/main` | `131ce62`（P79 V05-07 `776100f`、P79 平台、P80 V05-08 `392fa90` 与 P80 平台 squash 合入后） |
| 重排提交 | `069d913`（恢复被 P80 平台 squash 覆盖的 V05-08 文档/索引；统一编号：P79 V05-07 §3.41/§1.51、P79 平台 §3.42/§1.52、P80 V05-08 §3.43/§1.53、P80 平台 §3.44/§1.54、P81 V05-08 采集 §3.45/§1.55、P81 平台 §3.46/§1.56） |
| 本轮分支 | `p81-par-platform`（从 `origin/main` `131ce62` 创建；验收在干净工作区执行；验收记录显示 `commit=069d91383288`、Android `dirty=false`） |
| 版本 | `0.5.0`；Android `versionName=0.5.0`、`versionCode=8`、包名 `com.medivhc.tuncake.demo` |
| Go | `go1.23.1 linux/amd64` |
| 宿主 | Linux 5.15.0-139-generic x86_64 |
| JDK | OpenJDK 17.0.15 |
| Android SDK / NDK | build-tools 34.0.0/35.0.0；NDK 29.0.14206865 |
| 模拟器 | `ci35`（Google ATD x86_64 / Android 15 / SDK 35），1 GiB data image，`wipe=1`，`/dev/kvm` 可用 |
| 缺失 | Windows 10/11 主机、Wine、`wintun.dll`、管理员权限、arm64 真机/AVD |

`131ce62` 的 P80 平台 squash 合并覆盖了 `392fa90` 的 V05-08 文档/索引条目
（`CHANGELOG` P80 V05-08 条目、`RELEASE` §3.43、`ROADMAP` §1.53、
known-issues P80 V05-08 复核、验收/契约索引与 `docs/design/v05-m0.md` §5/§6
平台矩阵注记），并与 V05-08 的编号重复（`RELEASE`/`ROADMAP` 出现两套
§3.42/§3.43 与 §1.52/§1.53）。本轮先以 `069d913` 恢复 V05-08 记录并统一
编号，再执行验收；验收工作区干净，`docs/acceptance-windows.md` /
`docs/acceptance-android.md` 显示 `branch=p81-par-platform`、
`commit=069d91383288`、版本 `0.5.0`、Android `dirty=false`。

## 2. Windows 构建机与打包

入口：

```bash
scripts/acceptance-windows.sh
```

结果：`PASS_WITH_BLOCKED`（W0–W6/W8 PASS，W7 `BLOCKED`，Wine `SKIP`）；
单次墙钟耗时 **16.236 s**。生成记录为
[`docs/acceptance-windows.md`](../acceptance-windows.md)。

| 检查 | 状态 | 证据 |
|---|---|---|
| W0 tools | PASS | `go1.23.1 linux/amd64`，`wines=no` |
| W1 platform-sources / cross-build / cross-vet | PASS | selected `open_windows.go` + `system_windows.go`，wintun linked；`windows/amd64` build/vet ok（含恢复后的 V05-08 文档/版本与 tracekit v0.5.0 固定） |
| W2 test-compile | PASS | **25** 个 `windows/amd64` 测试二进制（与 P80 持平） |
| W3/W6 host-tests | PASS | host fake-ring + clock + contract tests（linux/amd64，含恢复后的 V05-08 契约） |
| W6 wintun-module | PASS | `golang.zx2c4.com/wintun v0.0.0-20211104114900-415007cec224` pinned（DLL 由操作者提供） |
| W8 windows-scripts | PASS | `smoke-windows.ps1` + `e2e-windows.ps1` flags/tokens 齐全 |
| W4 daemon-pe / tunbench-pe | PASS | 两者 PE32+ amd64；daemon 内嵌 `0.5.0` |
| W3/W6 wine-tests | **SKIP** | Wine 未安装；原生运行留在 `windows-latest` |
| W5 package / package-zip / artifacts | PASS | zip 布局正确，两个 exe + `WINDOWS.txt`；不捆绑 `wintun.dll` |
| W7 real-wintun | **BLOCKED** | 需要 Windows 10/11 + 管理员 + 匹配 `wintun.dll`；入口 `scripts/e2e-windows.ps1` |

产物（同一次冒烟，未入库）：

| 项 | 值 |
|---|---|
| 文件 | `dist/windows-smoke/tun-cake-0.5.0-windows-amd64.zip` |
| 大小 | **4,796,409 B** |
| SHA-256 | `44b104681459d0961cea3f4f14bb0eeeca680faa478b85a0c558514bb94c24a7` |
| 条目 / 解压总量 | 130 条目；11,441,651 B |
| 关键成员 | `bin/tun-cake.exe` 7,046,656 B；`bin/tunbench.exe` 2,497,024 B |
| manifest | `commit=069d91383288`、`go=go1.23.1`、`built_at_utc=2026-12-19T15:05:50Z` |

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
`NOT RUN`，A10 `BLOCKED`）；单次墙钟耗时 **98.818 s**（含清空后 AAR/APK
重建与 AVD 启动/清理）。生成记录为
[`docs/acceptance-android.md`](../acceptance-android.md)。

| 检查 | 状态 | 证据 |
|---|---|---|
| A1 android-cross-build / android-cross-vet | PASS | `GOOS=android GOARCH=arm64` build/vet ok |
| A2 android-test-compile | PASS | 测试编译通过（含 `tests/integration`） |
| A5 android-aar | PASS | 脚本当次测得 4,435,587 B / 7 条目；最终落盘 AAR 4,435,653 B |
| A8 android-emulator | PASS（模拟器） | `ci35` install → start → tunnel → traffic → disconnect → stream loss → reconnect → traffic → rebuild → stop 全部 PASS |
| A9 android-performance/Doze | **NOT RUN** | 需 arm64 真机、`taskset`/Perfetto 与 Doze 场景 |
| A10 android-real-device | **BLOCKED** | 无 `ANDROID_SERIAL`/`--android-serial`；arm64 真机未执行 |

| 产物 | 大小 | 关键字段 |
|---|---|---|
| `android/app/libs/tuncake.aar` | 4,435,653 B（最终落盘；A5 脚本当次测得 4,435,587 B） | SHA-256 `92f296e80764b85ab829755a48f6d4d6dc36d453e53c3bc6386077444619a38e`；7 条目：`AndroidManifest.xml`、`proguard.txt`、`classes.jar`、`jni/arm64-v8a/libgojni.so`、`jni/x86_64/libgojni.so`、`R.txt`、`res/` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,693,085 B | SHA-256 `0f76e9a9b4a0a7521274936d2a454d2812f476822b1557a8f002a7bc15ee8cc3`；`versionCode=8`、`versionName=0.5.0`、包名 `com.medivhc.tuncake.demo`；`arm64-v8a` + `x86_64` |

口径说明：A5 先构建一次 AAR 并由脚本记录字节数，A8 的模拟器入口会再构建
一次 AAR/APK，因此最终落盘 AAR 与 A5 当次报告值有元数据级差异，均保持
7 条目/双 ABI（KI-13 仍不能宣称逐字节可复现）。

模拟器阶段读数（同轮 `dist/android-emulator-report.md`）：

```text
start: around fd=112
tunnel: fd=112 rebuild=false reconnect=false running=true mtu=1500
traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
disconnect: disconnected engine running=true
stream loss: sent=2000 send_errors=2000 before_packets=1998 packets=1998 bytes=2049156 forwarded=false
reconnect: around fd=111
reconnect traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
rebuild: around fd=119
stop: stopped engine running=false
e2e-android: PASS traffic_packets=1998 reconnect_traffic_packets=1998
```

首次 `traffic_packets=1998` 与 stream-loss `before_packets=1998` 一致；
stream-loss 阶段 `send_errors=2000`、`packets` 维持 1998、`forwarded=false`
（无新包转发，脚本 8 阶段判定 PASS）；重连与重建流量 `send_errors=0`、
`forwarded=true`。fd 路径为 112→111→119（start/reconnect/rebuild 各自
分配/记录；stop 后 `running=false`）。A8 只覆盖 x86_64 模拟器；不覆盖
arm64 真机、厂商 ROM/内核差异、屏幕授权弹窗和 Doze。模拟器 PASS 不升级为
真机 PASS。A9 仍 `NOT RUN`、A10 仍 `BLOCKED`。

## 4. V05 设计平台矩阵缺口复核

复核对象：[`docs/design/v05-m0.md`](../design/v05-m0.md) §6“平台说明
（issue #10 / #11）”。P81 合并 `131ce62` 后 V05-08 的 preflight/validator
工具与 schema 文档曾被 P80 平台 squash 覆盖，本轮恢复并针对 V05-08 平台
闭环轨道的验证口径继续复核，发现并修正如下：

| 缺口 | P81 修正 |
|---|---|
| `131ce62` 覆盖 V05-08 的 `CHANGELOG`/`RELEASE`/`ROADMAP`/known-issues/验收索引/设计 §5/§6 记录并产生重复编号 | 重排提交 `069d913` 恢复 `p80-v05-08-platform-evidence.md`、`v05-platform-evidence-schema.md`、`scripts/v05-platform-evidence.*` 与全部索引记录；统一为 P79 V05-07 §3.41/§1.51、P79 平台 §3.42/§1.52、P80 V05-08 §3.43/§1.53、P80 平台 §3.44/§1.54、P81 V05-08 采集 §3.45/§1.55、P81 平台 §3.46/§1.56 |
| V05-08 工具的平台矩阵口径不完整：preflight 可能被误读为目标机 PASS，validator 与合成证据边界未写入 §5/§6 | §6 明确 `preflight` 只报告 `READY`/`BLOCKED`/`NOT RUN` 且固定 `upgrades_status=false`，绝不输出 `PASS`；`validate --file BUNDLE.json` 要求机器、`0.5.0` + 64 位 SHA-256、命令、ISO 时间戳与原始日志 token，`synthetic: true` 的 `PASS` 默认拒绝；`BLOCKED`/`NOT RUN`/`READY` bundle 只作说明、不升级状态 |
| V05-08 工具是否改变 AAR/CLI、`OpenFD`、fd CLOEXEC 或目标机边界未说明 | 明确 `scripts/v05-platform-evidence.*` 只是宿主机/目标机证据 preflight/validator 脚本，不进入 AAR/APK，不打包 CLI/`trace export`/`--runtime`/聚合/golden，不改 `OpenFD`、fd CLOEXEC、session 重建或数据面；Linux 保持 GA，Windows/Wintun 与 Android VpnService 保持 preview |
| 主机验收基线容易被误读为目标机性能/容量/Doze 证据 | 明确 `docs/benchmarks.md` §33（V05-06 trace host 基准）与 §34/§35/§36（平台验收基线观测）均为主机侧/模拟器单次观测，不是 Windows/Android 目标机吞吐、容量或 Doze 承诺，也不替代 §26 真实 TUN 数据面数字 |
| V05-08 平台闭环轨道与 W7/A9/A10 状态未随本轮刷新 | 保留并更新 V05-08 缺口说明：Windows 真实 Wintun（W7）仍 `BLOCKED`、Android arm64 真机 A10 仍 `BLOCKED`、Doze/性能 A9 仍 `NOT RUN`；只有目标机原始日志通过 `validate` 并回填矩阵/台账才可升级；主机 `preflight` 或构建机/模拟器 PASS 均不解除 |
| §5 进度注记与 §6 注记编号停留在冲突前口径 | 恢复 P80 V05-08 进度注记与平台矩阵注记，追加 P81 合并重排与矩阵复核注记，统一指向 §34/§35/§36 与 §3.41–§3.46 / §1.51–§1.56 |

平台状态不变：W7 `BLOCKED`、A9 `NOT RUN`、A10 `BLOCKED`，KI-01…KI-14
保持原状；只有目标机原始日志可解除阻塞。V05-08 的 preflight/validator 工具
已由 `TestP80V0508PlatformEvidenceContract` 在 Linux 构建机固定；本轮未改
运行时，也未把构建机/模拟器证据升级为 Android 真机或 Windows Wintun 证据。

## 5. 与 P80 对比

P80 基线取自 [`p80-par-platform.md`](p80-par-platform.md)（`0b579d3` +
恢复提交 `15a5bb3`，版本 `0.5.0` / `versionCode=8`；随后 P80 V05-08
`392fa90` 与 P80 平台 `131ce62` 合入）。

| 指标 | P80 | P81 | 差异 / 判断 |
|---|---|---|---|
| 基线 | `0b579d3` + 恢复 `15a5bb3` | `131ce62` + 重排 `069d913` | 恢复被 P80 平台 squash 覆盖的 V05-08 文档/索引并统一编号；版本仍 0.5.0 / versionCode=8 |
| Windows 版本 | 0.5.0 | 0.5.0 | 不变；`daemon-pe` 内嵌 0.5.0 |
| Windows zip | 4,776,464 B / 127 条目 | 4,796,409 B / 130 条目 | +19,945 B（+0.42%）；条目 +3（V05-08 工具记录/schema 与 P81 记录等文档随包）；`tun-cake.exe` 7,046,656 B 不变，`tunbench.exe` 2,497,024 B 不变 |
| Windows 解压总量 | 11,379,365 B | 11,441,651 B | +62,286 B（+0.55%）；V05-08 与 P81 文档增量 |
| Windows 测试二进制 | 25 | 25 | 持平 |
| Windows 墙钟耗时 | 15.791 s | 16.236 s | +0.445 s（+2.82%），单次共享宿主观测，不作门禁 |
| Android 版本 | 0.5.0 / versionCode=8 | 0.5.0 / versionCode=8 | 不变；APK `versionName=0.5.0`、`versionCode=8` |
| Android AAR | 落盘 4,435,613 B / 脚本 4,435,746 B | 落盘 4,435,653 B / 脚本 4,435,587 B | 落盘 +40 B（重建/归档元数据波动）；脚本当次 -159 B；仍 7 条目/双 ABI，不能宣称逐字节可复现（KI-13） |
| Android APK | 8,693,077 B | 8,693,085 B | +8 B；`versionCode=8`、`0.5.0`、双 ABI 不变 |
| 首次 `traffic_packets` | 3969 | 1998 | 单次模拟器探针观测差异（bytes 4,075,344→2,049,156）；stream-loss `before_packets=1998`、`packets=1998`、`forwarded=false`，8 阶段全 PASS |
| stream-loss `send_errors` | 0 | 2000 | 流断开后无新包转发、`forwarded=false`，脚本 8 阶段判定 PASS；单次模拟器观测差异 |
| `reconnect_traffic_packets` | 1998 | 1998 | 持平（bytes 2,049,156）；`send_errors=0`、`forwarded=true` |
| Android fd 路径 | 110 → 117 → 119 | 112 → 111 → 119 | 重连/重建分配新数值 fd；stop 后 `running=false`，按脚本无残留断言 |
| Android 墙钟耗时 | 78.137 s | 98.818 s | +20.681 s（+26.47%）；清空 `android/app/build` 在干净工作区（`dirty=false`）从零重建并含 AVD 启动/清理，单次共享宿主观测，不作门禁 |
| W7 / A9 / A10 | BLOCKED / NOT RUN / BLOCKED | BLOCKED / NOT RUN / BLOCKED | 未升级 |

判定：Windows 构建机/打包与 Android 模拟器关键路径在 0.5.0 上均 PASS，无
功能回退。Windows zip 增量来自 V05-08 工具记录/schema 与 P81 记录随包；
APK/AAR 字节差来自重建/归档元数据，不能宣称逐字节可复现。
`traffic_packets`、`send_errors`、fd 数值与单次墙钟是模拟器/宿主观测差异，
所有阶段断言保持通过。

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
  `TestP81ParPlatformContract`，并保留恢复后的
  `TestP80V0508PlatformEvidenceContract`、`TestP80ParPlatformContract`、
  `TestP79V0507DocsMigrationReleaseContract`、`TestP79ParPlatformContract`、
  `TestP78V0506PerformanceCapacityContract` 与 `TestP78ParPlatformContract`。
- `make verify-version`：版本保持 `0.5.0`，Android `versionCode=8`、
  `versionName=0.5.0`。
- `docs/benchmarks.md` 新增 §36“P81 跨平台验收基线”，记录 Windows/Android
  单次墙钟、产物规模/条目、测试二进制与阶段计数；明确为验收基线观测而非
  吞吐基准，不替代 §26 的真实 TUN 数据面数字或 §33 的 V05-06 host 基准。
- `docs/design/v05-m0.md` §5/§6 已按 §4 的缺口表刷新；W7/A9/A10 未升级。

## 7. 本轮结论与边界

- 在 `origin/main` `131ce62` + 重排提交 `069d913` 上复跑通过：Windows
  构建机/打包冒烟 `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、Wine
  `SKIP`，zip 4,796,409 B / 130 条目、25 个测试二进制、16.236 s）与
  Android x86_64 模拟器 8 阶段 `PASS`（AAR 7 条目、最终落盘 4,435,653 B /
  脚本 4,435,587 B、APK 8,693,085 B、双 ABI、`versionCode=8`、
  `traffic_packets=1998`、`reconnect_traffic_packets=1998`、fd
  112→111→119、98.818 s；A9 `NOT RUN`、A10 `BLOCKED`）。
- **W7 仍 `BLOCKED`、A9 仍 `NOT RUN`、A10 仍 `BLOCKED`**；构建机/模拟器
  PASS 不升级为目标机 PASS。
- 版本保持 `0.5.0`、Android `versionCode=8`，CLI 默认值、指标名和配置
  schema 未变；V05-08 文档/索引与编号已恢复统一，P81 没有运行时改动，也未
  重跑真实 TUN/soak（数据面证据沿用 P71 与 `docs/benchmarks.md` §26–§30，
  V05-06 host 基准沿用 §33）。
- 生成文档记录的是运行时分支与基线提交；原始 JSON 与日志在 `dist/`，
  不提交。验收记录不泄漏宿主用户目录路径。
