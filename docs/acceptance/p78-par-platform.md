# P78 Windows / Android 跨平台验收、契约与文档刷新（2026-12-19）

> 分支：`p78-par-platform` · 基线：`origin/main` `57fbf0e`（P77 平台基线与
> V05-05 运行时 JSONL 合入后）· 恢复提交：`a10c467`（恢复被 V05-05 squash
> 合并覆盖的 P77 平台文档条目并顺延编号）· 版本：`0.4.0`（未变更）· 固定
> 用例：`TestP78ParPlatformContract`
> (`tests/contract/p78_par_platform_contract_test.go`)
> 关联：[P77 平台验收与契约刷新](p77-par-platform.md)、
> [P77 V05-05 运行时 JSONL](p77-v05-05-runtime-jsonl.md)、
> [性能基准 §32](../benchmarks.md)、[覆盖台账](platform-coverage-ledger.md)、
> [已知问题](../known-issues.md)、[V05 设计平台矩阵](../design/v05-m0.md)

P78 在 `origin/main` `57fbf0e` 上先以 `a10c467` 恢复被 P77 V05-05 squash
合并覆盖的 `CHANGELOG`/`RELEASE`/`ROADMAP`/`known-issues`/验收索引条目与
P77 平台契约，再在恢复后的干净工作区重跑 Windows 构建机/打包冒烟与 Android
x86_64 模拟器 8 阶段关键路径，刷新生成记录，把本轮可复现的产物规模、条目数、
测试二叉树、阶段计数与单次墙钟耗时写入 [`docs/benchmarks.md`](../benchmarks.md)
§32；同时复核 [`docs/design/v05-m0.md`](../design/v05-m0.md) §6 平台矩阵，
补齐已交付的 V05-02 缓存可观测与 V05-05 运行时 JSONL 对齐（`--runtime FILE`、
`tun-cake.runtime/v1`、`counter_reset`/`sequence_gap`/`sequence_missing`、
golden-runtime）在 Windows/Android 与 AAR/CLI 边界上的验证口径。本轮只改
验收记录、文档、平台矩阵说明与契约测试，不改运行时、CLI 默认值、指标名、
配置 schema 或版本号。

**结论：Windows 构建机/打包与 Android x86_64 模拟器/产物无功能回归；
W7、A9、A10 状态不变。** 构建机/模拟器 PASS 不等于目标机 PASS，墙钟耗时
只是单次构建/模拟器运行观测，不是吞吐承诺。

## 1. 基线与范围

| 项 | 值 |
|---|---|
| `origin/main` | `57fbf0e`（P77 平台基线 `2b5bc05` 与 P77 V05-05 运行时 JSONL 合入后） |
| 恢复提交 | `a10c467`（恢复被 V05-05 squash 合并覆盖的 P77 平台文档/索引条目；P77 平台回到 `RELEASE` §3.37 / `ROADMAP` §1.47，V05-05 顺延为 §3.38 / §1.48） |
| 本轮分支 | `p78-par-platform`（从 `origin/main` 创建，验收在干净工作区执行；验收记录显示 `commit=a10c46734526`、`dirty=false`） |
| 版本 | `0.4.0`；Android `versionName=0.4.0`、`versionCode=7`、包名 `com.medivhc.tuncake.demo` |
| Go | `go1.23.1 linux/amd64` |
| 宿主 | Linux 5.15.0-139-generic x86_64 |
| JDK | OpenJDK 17.0.15 |
| Android SDK / NDK | build-tools 34.0.0/35.0.0；NDK 29.0.14206865 |
| 模拟器 | `ci35`（Google ATD x86_64 / Android 15 / SDK 35），1 GiB data image，`wipe=1`，`/dev/kvm` 可用 |
| 缺失 | Windows 10/11 主机、Wine、`wintun.dll`、管理员权限、arm64 真机/AVD |

`57fbf0e` 的 V05-05 合并覆盖了 P77 平台基线的部分文档与索引条目，因此本轮
先以 `a10c467` 恢复 P77 平台记录/编号（`P77 V05-05` 文档测试同步检查
`RELEASE` §3.38 / `ROADMAP` §1.48），再执行验收；验收工作区干净，
`docs/acceptance-windows.md` / `docs/acceptance-android.md` 直接显示
`branch=p78-par-platform`、`commit=a10c46734526`、Android `dirty=false`。

## 2. Windows 构建机与打包

入口：

```bash
scripts/acceptance-windows.sh
```

结果：`PASS_WITH_BLOCKED`（W0–W6/W8 PASS，W7 `BLOCKED`，Wine `SKIP`）；
单次墙钟耗时 **13.452 s**。生成记录为
[`docs/acceptance-windows.md`](../acceptance-windows.md)。

| 检查 | 状态 | 证据 |
|---|---|---|
| W0 tools | PASS | `go1.23.1 linux/amd64`，`wines=no` |
| W1 platform-sources / cross-build / cross-vet | PASS | selected `open_windows.go` + `system_windows.go`，wintun linked；`windows/amd64` build/vet ok |
| W2 test-compile | PASS | **25** 个 `windows/amd64` 测试二进制（与 P77 持平） |
| W3/W6 host-tests | PASS | host fake-ring + clock + contract tests（linux/amd64，含 V05-05 契约） |
| W6 wintun-module | PASS | `golang.zx2c4.com/wintun v0.0.0-20211104114900-415007cec224` pinned（DLL 由操作者提供） |
| W8 windows-scripts | PASS | `smoke-windows.ps1` + `e2e-windows.ps1` flags/tokens 齐全 |
| W4 daemon-pe / tunbench-pe | PASS | 两者 PE32+ amd64；daemon 内嵌 `0.4.0` |
| W3/W6 wine-tests | **SKIP** | Wine 未安装；原生运行留在 `windows-latest` |
| W5 package / package-zip / artifacts | PASS | zip 布局正确，两个 exe + `WINDOWS.txt`；不捆绑 `wintun.dll` |
| W7 real-wintun | **BLOCKED** | 需要 Windows 10/11 + 管理员 + 匹配 `wintun.dll`；入口 `scripts/e2e-windows.ps1` |

产物（同一次冒烟，未入库）：

| 项 | 值 |
|---|---|
| 文件 | `dist/windows-smoke/tun-cake-0.4.0-windows-amd64.zip` |
| 大小 | **4,721,813 B** |
| SHA-256 | `a1e1a09d4af0b52365731d441167f47402d79db8526f9176d6f4b186eabd061d` |
| 条目 / 解压总量 | 121 条目；11,222,220 B |
| 关键成员 | `bin/tun-cake.exe` 7,035,904 B；`bin/tunbench.exe` 2,497,024 B |
| manifest | `commit=a10c46734526`、`go=go1.23.1`、`built_at_utc=2026-12-19T12:00:20Z` |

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
`NOT RUN`，A10 `BLOCKED`）；单次墙钟耗时 **82.042 s**（含 AAR/APK 构建与
AVD 启动/清理）。生成记录为
[`docs/acceptance-android.md`](../acceptance-android.md)。

| 检查 | 状态 | 证据 |
|---|---|---|
| A1 android-cross-build / android-cross-vet | PASS | `GOOS=android GOARCH=arm64` build/vet ok |
| A2 android-test-compile | PASS | 测试编译通过（含 `tests/integration`） |
| A5 android-aar | PASS | 脚本当次测得 4,393,704 B / 7 条目；最终落盘 AAR 4,393,614 B |
| A8 android-emulator | PASS（模拟器） | `ci35` install → start → tunnel → traffic → disconnect → stream loss → reconnect → traffic → rebuild → stop 全部 PASS |
| A9 android-performance/Doze | **NOT RUN** | 需 arm64 真机、`taskset`/Perfetto 与 Doze 场景 |
| A10 android-real-device | **BLOCKED** | 无 `ANDROID_SERIAL`/`--android-serial`；arm64 真机未执行 |

| 产物 | 大小 | 关键字段 |
|---|---|---|
| `android/app/libs/tuncake.aar` | 4,393,614 B（最终落盘；A5 脚本当次测得 4,393,704 B） | SHA-256 `762e0284caa7928de0297cfcb5bbdd38ea77967c526b9b5981f2c31ab1d18113`；7 条目：`AndroidManifest.xml`、`proguard.txt`、`classes.jar`、`jni/arm64-v8a/libgojni.so`、`jni/x86_64/libgojni.so`、`R.txt`、`res/` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,623,417 B | SHA-256 `203f7d22f1a43241aa033c66ad60bcbe32d7c89f8aa51bf452b73afa7a3ecc9c`；`versionCode=7`、`versionName=0.4.0`、包名 `com.medivhc.tuncake.demo`；`arm64-v8a` + `x86_64` |

口径说明：A5 先构建一次 AAR 并由脚本记录字节数，A8 的模拟器入口会再构建
一次 AAR/APK，因此最终落盘 AAR 与 A5 当次报告值有元数据级差异，均保持
7 条目/双 ABI。若复用旧 `android/app/build` 做增量打包，本机曾观察到
约 3.9 MB 的空 local-header 对齐填充使 APK 临时膨胀到 12,576,065 B；
清空 `android/app/build` 重建后恢复为 8,623,417 B，双 ABI、`versionCode=7`
与模拟器 8 阶段均不变，属构建缓存现象而非代码回归。APK/AAR 字节数仍不能
宣称逐字节可复现（KI-13）。

模拟器阶段读数（同轮 `dist/android-emulator-report.md`）：

```text
start: around fd=112
tunnel: fd=112 rebuild=false reconnect=false running=true mtu=1500
traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
disconnect: disconnected engine running=true
stream loss: sent=2000 send_errors=2000 before_packets=1998 packets=1998 bytes=2049156 forwarded=false
reconnect: around fd=114
reconnect traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
rebuild: around fd=119
stop: stopped engine running=false
e2e-android: PASS traffic_packets=1998 reconnect_traffic_packets=1998
```

首轮 `traffic_packets=1998` 与 stream-loss `before_packets=1998` 一致，
stream-loss 阶段 `packets` 维持 1998、`forwarded=false`（失效接口探针
`send_errors=2000`，脚本判定 PASS）；重连与重建流量 `send_errors=0`、
`forwarded=true`。fd 路径为 112→114→119（start/reconnect/rebuild 各自
分配/记录；stop 后 `running=false`）。A8 只覆盖 x86_64 模拟器；不覆盖
arm64 真机、厂商 ROM/内核差异、屏幕授权弹窗和 Doze。模拟器 PASS 不升级为
真机 PASS。

## 4. V05 设计平台矩阵缺口复核

复核对象：[`docs/design/v05-m0.md`](../design/v05-m0.md) §6“平台说明
（issue #10 / #11）”。P77 已补齐 V05-01/V05-03/V05-04、AAR 与 CLI/export
边界、Android x86_64 模拟器、Linux/arm64、macOS amd64/arm64 与 Android
armv7/x86 未验证 ABI 说明；本轮针对 `57fbf0e` 新增的 V05-05 运行时 JSONL
对齐继续复核，发现并修正如下缺口：

| 缺口 | P78 修正 |
|---|---|
| V05-05 的 `--runtime FILE` 与 `tun-cake.runtime/v1` 未进入平台矩阵 | Windows/Android 行明确 V05-05 只读运行时 JSONL 导出为纯 Go 增量，覆盖 `--runtime FILE`、`counter_reset` 保留、`sequence_gap`/`sequence_missing` 对齐与 `tests/contract/testdata/v05/golden-runtime/` golden；不修改 wintun/`OpenFD` 与运行时 JSONL 写入 schema |
| V05-02 缓存可观测未在矩阵验证口径中点名 | 平台矩阵说明改为按已交付的 V05-01…V05-05 统一表述，Windows/Android 交叉编译、测试编译与既有契约覆盖 `status.trace`/`tun_cake_trace_*` 的纯 Go 增量 |
| AAR/CLI 边界未覆盖运行时 JSONL/导出子命令 | 明确 AAR 仍是 `mobile/tuncake` VpnService 数据面库，不打包 CLI/export 子命令，也不打包 `--runtime` 运行时 JSONL 导出/聚合与 golden；A8 模拟器只证明 VpnService 关键路径，不替代在 Android 设备上执行 `trace export --runtime` 的证据 |
| V05-05 新增 CLI 代码的跨平台编译面未说明 | 说明 Windows/Android 的 build/vet 与测试二进制/测试编译包含新增 `--runtime` 路径；导出仍用 Go `filepath` 与只读流式扫描，不依赖 shell 或外部 tracekit 二进制 |
| 目标机缺口只有一句总述 | 保留并展开 W7（Windows 10/11 + 管理员 + 匹配 `wintun.dll`）、A9（arm64 真机/AVD + 性能/Doze）、A10（arm64 真机/AVD + 授权）和 macOS utun 缺口；均不升级状态 |

平台状态不变：W7 `BLOCKED`、A9 `NOT RUN`、A10 `BLOCKED`，KI-01…KI-14
保持原状；只有目标机原始日志可解除阻塞。V05-05 的运行时代码与 CLI 行为已由
P77 的 `TestP77V0505RuntimeJSONLContract` / local golden harness 在 Linux
构建机固定；本轮未改代码，也未把构建机/模拟器证据升级为 Android 真机或
Windows Wintun 证据。

## 5. 与 P77 对比

P77 基线取自 [`p77-par-platform.md`](p77-par-platform.md)（`7ea2803`）。

| 指标 | P77 | P78 | 差异 / 判断 |
|---|---|---|---|
| 基线 | `7ea2803`（P76 合入后） | `57fbf0e` + 恢复 `a10c467` | 含 P77 V05-05 运行时 JSONL；本轮先恢复被 V05-05 合并覆盖的 P77 平台文档/索引条目 |
| Windows zip | 4,689,220 B / 119 条目 | 4,721,813 B / 121 条目 | +32,593 B（+0.69%）；条目 +2 为随包文档/发布输入增量；`tun-cake.exe` 6,997,504→7,035,904 B（+38,400 B，V05-05 运行时 JSONL CLI 代码），`tunbench.exe` 2,497,024 B 不变；解压总量 11,123,811→11,222,220 B（+98,409 B） |
| Windows 测试二进制 | 25 | 25 | 持平（新契约测试不增加包数量） |
| Windows 墙钟耗时 | 15.221 s | 13.452 s | -1.769 s（-11.62%），单次共享宿主观测，不作门禁 |
| Android AAR | 落盘 4,393,790 B / 脚本 4,393,652 B | 落盘 4,393,614 B / 脚本 4,393,704 B | 落盘 -176 B / 脚本 +52 B；重建/归档元数据波动，7 条目/双 ABI 不变 |
| Android APK | 8,623,465 B | 8,623,417 B | -48 B；`versionCode=7`、`0.4.0`、双 ABI 不变 |
| 首次 `traffic_packets` | 2096 | 1998 | -98 包，单次探针调度观测；stream-loss `before_packets=1998`、`packets=1998`、`forwarded=false`，8 阶段全 PASS |
| stream-loss `send_errors` | 2000 | 2000 | 失效接口上的探针观测；无新包转发（`forwarded=false`），脚本 8 阶段判定仍 PASS；重连/重建阶段 `send_errors=0` |
| `reconnect_traffic_packets` | 1998 | 1998 | 持平（bytes 2,049,156）；`send_errors=0`、`forwarded=true` |
| Android fd 路径 | 110 → 110 → 119 | 112 → 114 → 119 | 重连分配新数值 fd、重建分配 119；stop 后 `running=false`，按脚本无残留断言 |
| Android 墙钟耗时 | 64.688 s | 82.042 s | +17.354 s（+26.83%）；P78 先清空 `android/app/build` 并含 AVD 启动/清理，单次共享宿主观测，不作门禁 |
| W7 / A9 / A10 | BLOCKED / NOT RUN / BLOCKED | BLOCKED / NOT RUN / BLOCKED | 未升级 |

判定：Windows 构建机/打包与 Android 模拟器关键路径均 PASS，无功能回退。
Windows zip 增量来自 V05-05 运行时 JSONL CLI 代码与随包文档；APK/AAR 字节差
来自重建元数据，不能宣称逐字节可复现。`traffic_packets`、
`reconnect_traffic_packets`、fd 数值与 stream-loss `send_errors` 是单次模拟器
观测差异，所有阶段断言保持通过。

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

- `go list ./...`：29 个包；`go test -count=1 ./...` 全绿（Linux 构建机）；
  `tests/contract` 包含新增 `TestP78ParPlatformContract`，并保留恢复后的
  `TestP77ParPlatformContract` / `TestP77V0505RuntimeJSONLContract`。
- `make verify-version`：版本保持 `0.4.0`，Android `versionCode=7`、
  `versionName=0.4.0`。
- `docs/benchmarks.md` 新增 §32“P78 跨平台验收基线”，记录 Windows/Android
  单次墙钟、产物规模/条目、测试二进制与阶段计数；明确为验收基线观测而非
  吞吐基准，不替代 §26 的真实 TUN 数据面数字。
- `docs/design/v05-m0.md` §6 已按 §4 的缺口表刷新；W7/A9/A10 未升级。

## 7. 本轮结论与边界

- 在 `origin/main` `57fbf0e` + 恢复提交 `a10c467` 上复跑通过：Windows
  构建机/打包冒烟 `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、
  Wine `SKIP`，zip 4,721,813 B / 121 条目、25 个测试二进制、13.452 s）与
  Android x86_64 模拟器 8 阶段 `PASS`（AAR 7 条目、APK 8,623,417 B、双
  ABI、`traffic_packets=1998`、`reconnect_traffic_packets=1998`、fd
  112→114→119、82.042 s；A9 `NOT RUN`、A10 `BLOCKED`）。
- **W7 仍 `BLOCKED`、A9 仍 `NOT RUN`、A10 仍 `BLOCKED`**；构建机/模拟器
  PASS 不升级为目标机 PASS。
- 版本、Android `versionCode=7`、CLI 默认值、指标名和配置 schema 未变；
  P78 没有运行时改动，也未重跑真实 TUN/soak（数据面证据沿用 P71 与
  `docs/benchmarks.md` §26/§27/§28/§29/§30）。
- 生成文档记录的是运行时分支与基线提交；原始 JSON 与日志在 `dist/`，
  不提交。验收记录不泄漏宿主用户目录路径。
