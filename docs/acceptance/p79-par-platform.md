# P79 Windows / Android 跨平台验收、契约与文档刷新（2026-12-19）

> 分支：`p79-par-platform` · 基线：`origin/main` `2f58f0c`（P78 V05-06 性能与容量守卫合入后）
> · 恢复提交：`2d6ae38`（恢复被 P78 V05-06 squash 合并覆盖的 P78 平台文档/索引条目，并把 P78 V05-06 顺延编号）· 版本：`0.4.0`（未变更）· 固定用例：`TestP79ParPlatformContract`
> (`tests/contract/p79_par_platform_contract_test.go`)
> 关联：[P78 平台验收与契约刷新](p78-par-platform.md)、
> [P78 V05-06 性能与容量守卫](p78-v05-06-performance-capacity.md)、
> [性能基准 §34](../benchmarks.md)、[覆盖台账](platform-coverage-ledger.md)、
> [已知问题](../known-issues.md)、[V05 设计平台矩阵](../design/v05-m0.md)

P79 在 `origin/main` `2f58f0c`（P78 V05-06 性能与容量守卫合入后）上先以
恢复提交 `2d6ae38` 恢复被 P78 V05-06 squash 合并覆盖的 P78 平台文档/索引
条目：P78 平台回到 `RELEASE` §3.39 / `ROADMAP` §1.49 /
`docs/benchmarks.md` §32，P78 V05-06 顺延为 `RELEASE` §3.40 / `ROADMAP`
§1.50 / `docs/benchmarks.md` §33；随后在恢复后的干净工作区重跑 Windows
构建机/打包冒烟与 Android x86_64 模拟器 8 阶段关键路径（清空
`android/app/build` 后重建），把本轮单次墙钟、产物规模/条目、测试二进制与
阶段计数写入 [`docs/benchmarks.md`](../benchmarks.md) §34；同时复核
[`docs/design/v05-m0.md`](../design/v05-m0.md) §6 平台矩阵，补齐已交付的
V05-06（trace 热路径 0 allocs/op、32768/65536 容量与 flush、容量/内存上限、
仅内存零磁盘）以及尚未关闭的 V05-08 平台闭环轨道在 Windows/Android、
AAR/CLI 与 Linux 主机构建机上的验证口径，明确 §33/§34 是主机侧基准/验收
基线观测，而非目标机吞吐或容量承诺。本轮只改验收记录、文档、平台矩阵说明
与契约测试，不改运行时、CLI 默认值、指标名、配置 schema 或版本号。

**结论：Windows 构建机/打包与 Android x86_64 模拟器/产物无功能回归；
W7、A9、A10 状态不变。** 构建机/模拟器 PASS 不等于目标机 PASS，墙钟耗时
只是单次构建/模拟器运行观测，不是吞吐承诺。

## 1. 基线与范围

| 项 | 值 |
|---|---|
| `origin/main` | `2f58f0c`（P78 平台基线 `079b1ef` 与 P78 V05-06 性能与容量守卫合入后） |
| 恢复提交 | `2d6ae38`（恢复被 P78 V05-06 squash 合并覆盖的 P78 平台文档/索引条目；P78 平台回到 `RELEASE` §3.39 / `ROADMAP` §1.49 / `docs/benchmarks.md` §32，P78 V05-06 顺延为 §3.40 / §1.50 / §33） |
| 本轮分支 | `p79-par-platform`（从 `origin/main` 创建，验收在干净工作区执行；验收记录显示 `commit=2d6ae3850d7a`、`dirty=false`） |
| 版本 | `0.4.0`；Android `versionName=0.4.0`、`versionCode=7`、包名 `com.medivhc.tuncake.demo` |
| Go | `go1.23.1 linux/amd64` |
| 宿主 | Linux 5.15.0-139-generic x86_64 |
| JDK | OpenJDK 17.0.15 |
| Android SDK / NDK | build-tools 34.0.0/35.0.0；NDK 29.0.14206865 |
| 模拟器 | `ci35`（Google ATD x86_64 / Android 15 / SDK 35），1 GiB data image，`wipe=1`，`/dev/kvm` 可用 |
| 缺失 | Windows 10/11 主机、Wine、`wintun.dll`、管理员权限、arm64 真机/AVD |

`2f58f0c` 的 P78 V05-06 合并覆盖了 P78 平台基线的部分文档与索引条目，因此
本轮先以 `2d6ae38` 恢复 P78 平台记录并顺延编号（P78 V05-06 契约同步检查
`RELEASE` §3.40 / `ROADMAP` §1.50 / `docs/benchmarks.md` §33），再执行
验收；验收工作区干净，`docs/acceptance-windows.md` /
`docs/acceptance-android.md` 直接显示 `branch=p79-par-platform`、
`commit=2d6ae3850d7a`、Android `dirty=false`。

## 2. Windows 构建机与打包

入口：

```bash
scripts/acceptance-windows.sh
```

结果：`PASS_WITH_BLOCKED`（W0–W6/W8 PASS，W7 `BLOCKED`，Wine `SKIP`）；
单次墙钟耗时 **19.380 s**。生成记录为
[`docs/acceptance-windows.md`](../acceptance-windows.md)。

| 检查 | 状态 | 证据 |
|---|---|---|
| W0 tools | PASS | `go1.23.1 linux/amd64`，`wines=no` |
| W1 platform-sources / cross-build / cross-vet | PASS | selected `open_windows.go` + `system_windows.go`，wintun linked；`windows/amd64` build/vet ok（含 V05-06 pure-Go 重构） |
| W2 test-compile | PASS | **25** 个 `windows/amd64` 测试二进制（与 P78 持平） |
| W3/W6 host-tests | PASS | host fake-ring + clock + contract tests（linux/amd64，含 P78 V05-06 契约） |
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
| 大小 | **4,744,420 B** |
| SHA-256 | `99bcacd40b847ceab85051a522c55302cbf246ef1e0a95d6bdd96d9fe66a9535` |
| 条目 / 解压总量 | 123 条目；11,291,144 B |
| 关键成员 | `bin/tun-cake.exe` 7,035,904 B；`bin/tunbench.exe` 2,497,024 B |
| manifest | `commit=2d6ae3850d7a`、`go=go1.23.1`、`built_at_utc=2026-12-19T13:14:05Z` |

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
`NOT RUN`，A10 `BLOCKED`）；单次墙钟耗时 **108.323 s**（含清空后 AAR/APK
重建与 AVD 启动/清理）。生成记录为
[`docs/acceptance-android.md`](../acceptance-android.md)。

| 检查 | 状态 | 证据 |
|---|---|---|
| A1 android-cross-build / android-cross-vet | PASS | `GOOS=android GOARCH=arm64` build/vet ok |
| A2 android-test-compile | PASS | 测试编译通过（含 `tests/integration`） |
| A5 android-aar | PASS | 脚本当次测得 4,394,413 B / 7 条目；最终落盘 AAR 4,394,374 B |
| A8 android-emulator | PASS（模拟器） | `ci35` install → start → tunnel → traffic → disconnect → stream loss → reconnect → traffic → rebuild → stop 全部 PASS |
| A9 android-performance/Doze | **NOT RUN** | 需 arm64 真机、`taskset`/Perfetto 与 Doze 场景 |
| A10 android-real-device | **BLOCKED** | 无 `ANDROID_SERIAL`/`--android-serial`；arm64 真机未执行 |

| 产物 | 大小 | 关键字段 |
|---|---|---|
| `android/app/libs/tuncake.aar` | 4,394,374 B（最终落盘；A5 脚本当次测得 4,394,413 B） | SHA-256 `f36f51dc85b27c02b7f8e07725beae2c5c63ee3a14d56a3d06c26cabb80d1c17`；7 条目：`AndroidManifest.xml`、`proguard.txt`、`classes.jar`、`jni/arm64-v8a/libgojni.so`、`jni/x86_64/libgojni.so`、`R.txt`、`res/` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,624,161 B | SHA-256 `3433989ccad583629de4222b4d85351fec7c53a8ee6c4b5c8b683e9d3767c85a`；`versionCode=7`、`versionName=0.4.0`、包名 `com.medivhc.tuncake.demo`；`arm64-v8a` + `x86_64` |

口径说明：A5 先构建一次 AAR 并由脚本记录字节数，A8 的模拟器入口会再构建
一次 AAR/APK，因此最终落盘 AAR 与 A5 当次报告值有元数据级差异，均保持
7 条目/双 ABI（KI-13 仍不能宣称逐字节可复现）。

模拟器阶段读数（同轮 `dist/android-emulator-report.md`）：

```text
start: around fd=112
tunnel: fd=112 rebuild=false reconnect=false running=true mtu=1500
traffic: sent=2000 send_errors=0 before_packets=5 packets=1998 bytes=2049156 forwarded=true
disconnect: disconnected engine running=true
stream loss: sent=2000 send_errors=0 before_packets=1998 packets=1998 bytes=2049156 forwarded=false
reconnect: around fd=115
reconnect traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
rebuild: around fd=121
stop: stopped engine running=false
e2e-android: PASS traffic_packets=1998 reconnect_traffic_packets=1998
```

首次 `traffic_packets=1998` 与 stream-loss `before_packets=1998` 一致，
stream-loss 阶段 `send_errors=0`、`packets` 维持 1998、`forwarded=false`
（无新包转发，脚本 8 阶段判定 PASS）；重连与重建流量 `send_errors=0`、
`forwarded=true`。fd 路径为 112→115→121（start/reconnect/rebuild 各自
分配/记录；stop 后 `running=false`）。A8 只覆盖 x86_64 模拟器；不覆盖
arm64 真机、厂商 ROM/内核差异、屏幕授权弹窗和 Doze。模拟器 PASS 不升级为
真机 PASS。

## 4. V05 设计平台矩阵缺口复核

复核对象：[`docs/design/v05-m0.md`](../design/v05-m0.md) §6“平台说明
（issue #10 / #11）”。P78 已补齐 V05-01…V05-05、AAR 与 CLI/export 边界、
Android x86_64 模拟器、Linux/arm64、macOS amd64/arm64 与 Android
armv7/x86 未验证 ABI；本轮针对 `2f58f0c` 合入的 V05-06 与尚未关闭的
V05-08 平台闭环轨道继续复核，发现并修正如下缺口：

| 缺口 | P79 修正 |
|---|---|
| V05-06 已交付但未进入平台矩阵 | Windows/Android 行明确 V05-06 的 `KitObserver`/引擎连接快照零分配重构、`Recorder` 克隆 `ConnInfo`、`-trace-capacity`/`-trace-flush`（32768≈11.25 MiB、65536≈22.5 MiB、上限 `1<<20`≈360 MiB，`-trace-dir ""` 零磁盘/无 flush goroutine）均为 `internal/trace` + `internal/engine` 纯 Go 增量，由交叉 build/vet、测试编译与 AAR/APK 重建覆盖 |
| V05-06 的主机基准容易被误读为目标机性能证据 | 明确 `docs/benchmarks.md` §33 的 trace 关/开、容量与 flush 基准是 linux/amd64 虚拟时钟主机结果，不是 Windows/Android 目标机吞吐、容量或 Doze 承诺；§34 同样只是验收基线观测 |
| AAR 边界未说明 V05-06 代码是否进入 AAR | 明确 V05-06 的 `internal/trace` + `internal/engine` 纯 Go 变更会编译进 AAR/APK，但 AAR 仍不暴露 `-trace-capacity`/`-trace-flush` CLI flag、`trace export` 子命令、`--runtime`、聚合或 golden；A8 模拟器不升级为 A9/A10 目标机证据 |
| V05-08 平台闭环轨道在 §6 中未显式列出 | 增加 V05-08 缺口说明：Windows 真实 Wintun（W7）仍 `BLOCKED`、Android arm64 真机（A10）仍 `BLOCKED`、Doze/性能（A9）仍 `NOT RUN`；只有目标机原始日志可升级状态 |
| 文档/基准编号在恢复后发生顺延 | 矩阵与记录统一指向恢复后的编号：P78 平台 §32、P78 V05-06 §33、P79 §34；`docs/manual/observability.md` 与 P78 V05-06 记录同步改指 §33 |

平台状态不变：W7 `BLOCKED`、A9 `NOT RUN`、A10 `BLOCKED`，KI-01…KI-14
保持原状；只有目标机原始日志可解除阻塞。V05-06 的运行时代码与基准已由
P78 的 `TestP78V0506PerformanceCapacityContract` / `TestPerfRegressionBudget`
/ `TestTraceCapacityGuard` 在 Linux 构建机固定；本轮未改运行时，也未把
构建机/模拟器证据升级为 Android 真机或 Windows Wintun 证据。

## 5. 与 P78 对比

P78 基线取自 [`p78-par-platform.md`](p78-par-platform.md)（`57fbf0e` +
恢复提交 `a10c467`；随后 `2f58f0c` 合入 P78 V05-06）。

| 指标 | P78 | P79 | 差异 / 判断 |
|---|---|---|---|
| 基线 | `57fbf0e` + 恢复 `a10c467` | `2f58f0c` + 恢复 `2d6ae38` | 含 P78 V05-06 trace/engine 零分配重构与容量守卫；本轮先恢复被 V05-06 合并覆盖的 P78 平台文档/索引条目 |
| Windows zip | 4,721,813 B / 121 条目 | 4,744,420 B / 123 条目 | +22,607 B（+0.48%）；条目 +2（P78 V05-06 随包验收记录与文档增量）；`tun-cake.exe` 7,035,904 B、`tunbench.exe` 2,497,024 B 字节数不变（V05-06 代码/文档内容已随基线更新） |
| Windows 解压总量 | 11,222,220 B | 11,291,144 B | +68,924 B（+0.61%）；V05-06 文档/契约与恢复的文档增量 |
| Windows 测试二进制 | 25 | 25 | 持平（新契约测试不增加包数量） |
| Windows 墙钟耗时 | 13.452 s | 19.380 s | +5.928 s（+44.07%），单次共享宿主观测，不作门禁 |
| Android AAR | 落盘 4,393,614 B / 脚本 4,393,704 B | 落盘 4,394,374 B / 脚本 4,394,413 B | +760 B / +709 B；V05-06 pure-Go 代码进入 AAR 与重建/归档元数据波动，7 条目/双 ABI 不变 |
| Android APK | 8,623,417 B | 8,624,161 B | +744 B；`versionCode=7`、`0.4.0`、双 ABI 不变 |
| 首次 `traffic_packets` | 1998 | 1998 | 持平（bytes 2,049,156）；stream-loss `before_packets=1998`、`packets=1998`、`forwarded=false`，8 阶段全 PASS |
| stream-loss `send_errors` | 2000 | 0 | 单次探针观测差异；失效接口无新包转发（`forwarded=false`），脚本 8 阶段判定仍 PASS；重连/重建阶段 `send_errors=0` |
| `reconnect_traffic_packets` | 1998 | 1998 | 持平（bytes 2,049,156）；`send_errors=0`、`forwarded=true` |
| Android fd 路径 | 112 → 114 → 119 | 112 → 115 → 121 | 重连/重建分配新数值 fd；stop 后 `running=false`，按脚本无残留断言 |
| Android 墙钟耗时 | 82.042 s | 108.323 s | +26.281 s（+32.03%）；P79 清空 `android/app/build` 从零重建并含 AVD 启动/清理，单次共享宿主观测，不作门禁 |
| W7 / A9 / A10 | BLOCKED / NOT RUN / BLOCKED | BLOCKED / NOT RUN / BLOCKED | 未升级 |

判定：Windows 构建机/打包与 Android 模拟器关键路径均 PASS，无功能回退。
Windows zip 增量来自 P78 V05-06 随包文档与恢复的文档条目；APK/AAR 字节差
来自 V05-06 代码编译与重建元数据，不能宣称逐字节可复现。
`traffic_packets`、`reconnect_traffic_packets`、fd 数值与 stream-loss
`send_errors` 是单次模拟器观测差异，所有阶段断言保持通过。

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
  `tests/contract` 包含新增 `TestP79ParPlatformContract`，并保留恢复后的
  `TestP78ParPlatformContract`、`TestP78V0506PerformanceCapacityContract`、
  `TestP77ParPlatformContract` / `TestP77V0505RuntimeJSONLContract`。
- `make verify-version`：版本保持 `0.4.0`，Android `versionCode=7`、
  `versionName=0.4.0`。
- `docs/benchmarks.md` 新增 §34“P79 跨平台验收基线”，记录 Windows/Android
  单次墙钟、产物规模/条目、测试二进制与阶段计数；明确为验收基线观测而非
  吞吐基准，不替代 §26 的真实 TUN 数据面数字或 §33 的 V05-06 host 基准。
- `docs/design/v05-m0.md` §6 已按 §4 的缺口表刷新；W7/A9/A10 未升级。

## 7. 本轮结论与边界

- 在 `origin/main` `2f58f0c` + 恢复提交 `2d6ae38` 上复跑通过：Windows
  构建机/打包冒烟 `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、
  Wine `SKIP`，zip 4,744,420 B / 123 条目、25 个测试二进制、19.380 s）与
  Android x86_64 模拟器 8 阶段 `PASS`（AAR 7 条目、最终落盘 4,394,374 B /
  脚本 4,394,413 B、APK 8,624,161 B、双 ABI、`traffic_packets=1998`、
  `reconnect_traffic_packets=1998`、fd 112→115→121、108.323 s；A9
  `NOT RUN`、A10 `BLOCKED`）。
- **W7 仍 `BLOCKED`、A9 仍 `NOT RUN`、A10 仍 `BLOCKED`**；构建机/模拟器
  PASS 不升级为目标机 PASS。
- 版本、Android `versionCode=7`、CLI 默认值、指标名和配置 schema 未变；
  P79 没有运行时改动，也未重跑真实 TUN/soak（数据面证据沿用 P71 与
  `docs/benchmarks.md` §26/§27/§28/§29/§30，V05-06 host 基准沿用 §33）。
- 生成文档记录的是运行时分支与基线提交；原始 JSON 与日志在 `dist/`，
  不提交。验收记录不泄漏宿主用户目录路径。
