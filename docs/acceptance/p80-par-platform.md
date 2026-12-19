# P80 Windows / Android 跨平台验收、契约与文档刷新（2026-12-19）

> 分支：`p80-par-platform` · 基线：`origin/main` `0b579d3`（P79 平台与 V05-07 合入后）
> · 恢复提交：`15a5bb3`（恢复被 P79 平台 squash 覆盖的 P79 V05-07 文档/索引条目；P81 恢复规范编号：P79 平台 §3.41/§1.51、P79 V05-07 §3.42/§1.52、P80 V05-08 工具 §3.43/§1.53、P80 平台从重复的 §3.43/§1.53 移至 §3.44/§1.54）· 版本：`0.5.0`（未变更）· 固定用例：`TestP80ParPlatformContract`
> (`tests/contract/p80_par_platform_contract_test.go`)
> 关联：[P79 平台验收与契约刷新](p79-par-platform.md)、
> [P79 V05-07 文档/迁移/发布](p79-v05-07-docs-migration-release.md)、
> [性能基准 §35](../benchmarks.md)、[覆盖台账](platform-coverage-ledger.md)、
> [已知问题](../known-issues.md)、[V05 设计平台矩阵](../design/v05-m0.md)

> P81 合并重排说明（2026-12-19，`main` `131ce62`）：本记录原在分支上使用
> P79 平台 `RELEASE` §3.41 / `ROADMAP` §1.51、V05-07 §3.42 / §1.52 与 P80
> §3.43 / §1.53；与 V05-08 同时合入 `main` 后编号冲突，经 P81 统一为 P79
> V05-07 §3.41 / §1.51、P79 平台 §3.42 / §1.52、P80 V05-08 §3.43 / §1.53、
> P80 平台 §3.44 / §1.54、P81 §3.45 / §1.55。下列验收数据与边界不变。

P80 在 `origin/main` `0b579d3`（P79 平台 squash 合入后；P79 V05-07 已由
`776100f` 合入）上先以恢复提交 `15a5bb3` 恢复被 P79 平台 squash 覆盖的
P79 V05-07 文档/索引条目：P79 平台保持 `RELEASE` §3.41 / `ROADMAP` §1.51 /
`docs/benchmarks.md` §34，P79 V05-07 顺延为 `RELEASE` §3.42 / `ROADMAP`
§1.52（文档/迁移/发布/tracekit v0.5.0 重新固定；P81 保持规范编号，P80
平台去重后为 §3.44 / §1.54）；随后在恢复后的干净工作区
（`commit=15a5bb3f05fa`、Android `dirty=false`）重跑 Windows 构建机/打包
冒烟与 Android x86_64 模拟器 8 阶段关键路径（清空 `android/app/build` 后
重建，版本 `0.5.0` / Android `versionCode=8`），把本轮单次墙钟、产物规模/
条目、测试二进制与阶段计数写入 [`docs/benchmarks.md`](../benchmarks.md) §35；
同时复核 [`docs/design/v05-m0.md`](../design/v05-m0.md) §6 平台矩阵，补齐
已交付的 V05-07（`docs/release-notes/0.5.0.md`、`docs/migration-0.5.0.md`、
0.5.0 发布清单、tracekit v0.5.0 library-only 重新固定、Linux GA 与
Windows/Android preview 口径）以及仍未关闭的 V05-08 平台闭环轨道在
Windows/Android、AAR/CLI 与 Linux 主机构建机上的验证口径，明确 §33/§34/§35
是主机侧基准/验收基线观测，而非目标机吞吐或容量承诺。本轮只改验收记录、
文档、平台矩阵说明与契约测试，不改运行时、CLI 默认值、指标名、配置 schema
或版本号。

**结论：Windows 构建机/打包与 Android x86_64 模拟器/产物在 0.5.0 上无功能
回归；W7、A9、A10 状态不变。** 构建机/模拟器 PASS 不等于目标机 PASS，墙钟
耗时只是单次构建/模拟器运行观测，不是吞吐承诺。

## 1. 基线与范围

| 项 | 值 |
|---|---|
| `origin/main` | `0b579d3`（P78 V05-06、P79 V05-07 `776100f` 与 P79 平台 squash 合入后） |
| 恢复提交 | `15a5bb3`（恢复被 P79 平台 squash 覆盖的 P79 V05-07 文档/索引条目；P79 平台保持 `RELEASE` §3.41 / `ROADMAP` §1.51 / `docs/benchmarks.md` §34，P79 V05-07 顺延为 §3.42 / §1.52；P81 保持规范编号，P80 平台去重后为 §3.44 / §1.54） |
| 本轮分支 | `p80-par-platform`（从 `origin/main` `0b579d3` 创建；验收在干净工作区执行；验收记录显示 `commit=15a5bb3f05fa`、Android `dirty=false`） |
| 版本 | `0.5.0`；Android `versionName=0.5.0`、`versionCode=8`、包名 `com.medivhc.tuncake.demo` |
| Go | `go1.23.1 linux/amd64` |
| 宿主 | Linux 5.15.0-139-generic x86_64 |
| JDK | OpenJDK 17.0.15 |
| Android SDK / NDK | build-tools 34.0.0/35.0.0；NDK 29.0.14206865 |
| 模拟器 | `ci35`（Google ATD x86_64 / Android 15 / SDK 35），1 GiB data image，`wipe=1`，`/dev/kvm` 可用 |
| 缺失 | Windows 10/11 主机、Wine、`wintun.dll`、管理员权限、arm64 真机/AVD |

`0b579d3` 的 P79 平台 squash 合并覆盖了 `776100f` 中的 P79 V05-07 文档与
索引条目（`CHANGELOG` `[0.5.0]` 标题、`RELEASE` §3.41、`ROADMAP` §1.51、
`docs/known-issues.md`、验收/契约索引与 `docs/design/v05-m0.md` §5 进度
注记），因此本轮先以 `15a5bb3` 恢复 V05-07 并顺延编号（P79 平台保持
§3.41 / §1.51 / §34；P79 V05-07 顺延为 `RELEASE` §3.42 / `ROADMAP` §1.52；
P80 使用 `RELEASE` §3.43 / `ROADMAP` §1.53 / `docs/benchmarks.md` §35），
再执行验收；验收工作区干净，`docs/acceptance-windows.md` /
`docs/acceptance-android.md` 显示 `branch=p80-par-platform`、
`commit=15a5bb3f05fa`、版本 `0.5.0`、Android `dirty=false`。

## 2. Windows 构建机与打包

入口：

```bash
scripts/acceptance-windows.sh
```

结果：`PASS_WITH_BLOCKED`（W0–W6/W8 PASS，W7 `BLOCKED`，Wine `SKIP`）；
单次墙钟耗时 **15.791 s**。生成记录为
[`docs/acceptance-windows.md`](../acceptance-windows.md)。

| 检查 | 状态 | 证据 |
|---|---|---|
| W0 tools | PASS | `go1.23.1 linux/amd64`，`wines=no` |
| W1 platform-sources / cross-build / cross-vet | PASS | selected `open_windows.go` + `system_windows.go`，wintun linked；`windows/amd64` build/vet ok（含 V05-07 文档/版本与 tracekit v0.5.0 固定） |
| W2 test-compile | PASS | **25** 个 `windows/amd64` 测试二进制（与 P79 持平） |
| W3/W6 host-tests | PASS | host fake-ring + clock + contract tests（linux/amd64，含恢复后的 V05-07 契约） |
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
| 大小 | **4,776,464 B** |
| SHA-256 | `b955b34bd798511e8bbb4a819ac1b308476d6390967b2d7c83aaad3201bd836c` |
| 条目 / 解压总量 | 127 条目；11,379,365 B |
| 关键成员 | `bin/tun-cake.exe` 7,046,656 B；`bin/tunbench.exe` 2,497,024 B |
| manifest | `commit=15a5bb3f05fa`、`go=go1.23.1`、`built_at_utc=2026-12-19T14:10:27Z` |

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
`NOT RUN`，A10 `BLOCKED`）；单次墙钟耗时 **78.137 s**（含清空后 AAR/APK
重建与 AVD 启动/清理）。生成记录为
[`docs/acceptance-android.md`](../acceptance-android.md)。

| 检查 | 状态 | 证据 |
|---|---|---|
| A1 android-cross-build / android-cross-vet | PASS | `GOOS=android GOARCH=arm64` build/vet ok |
| A2 android-test-compile | PASS | 测试编译通过（含 `tests/integration`） |
| A5 android-aar | PASS | 脚本当次测得 4,435,746 B / 7 条目；最终落盘 AAR 4,435,613 B |
| A8 android-emulator | PASS（模拟器） | `ci35` install → start → tunnel → traffic → disconnect → stream loss → reconnect → traffic → rebuild → stop 全部 PASS |
| A9 android-performance/Doze | **NOT RUN** | 需 arm64 真机、`taskset`/Perfetto 与 Doze 场景 |
| A10 android-real-device | **BLOCKED** | 无 `ANDROID_SERIAL`/`--android-serial`；arm64 真机未执行 |

| 产物 | 大小 | 关键字段 |
|---|---|---|
| `android/app/libs/tuncake.aar` | 4,435,613 B（最终落盘；A5 脚本当次测得 4,435,746 B） | SHA-256 `6a5629bf67018368a9f3e0f199b4644dbc1626eba2ed4ec850c2a64b6c7db136`；7 条目：`AndroidManifest.xml`、`proguard.txt`、`classes.jar`、`jni/arm64-v8a/libgojni.so`、`jni/x86_64/libgojni.so`、`R.txt`、`res/` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,693,077 B | SHA-256 `02c79a58ddc3fe0b87c06ac8a88db4f3f0640898606d7836cda3c5e08808a322`；`versionCode=8`、`versionName=0.5.0`、包名 `com.medivhc.tuncake.demo`；`arm64-v8a` + `x86_64` |

口径说明：A5 先构建一次 AAR 并由脚本记录字节数，A8 的模拟器入口会再构建
一次 AAR/APK，因此最终落盘 AAR 与 A5 当次报告值有元数据级差异，均保持
7 条目/双 ABI（KI-13 仍不能宣称逐字节可复现）。

模拟器阶段读数（同轮 `dist/android-emulator-report.md`）：

```text
start: around fd=110
tunnel: fd=110 rebuild=false reconnect=false running=true mtu=1500
traffic: sent=2000 send_errors=0 before_packets=5 packets=3969 bytes=4075344 forwarded=true
disconnect: disconnected engine running=true
stream loss: sent=2000 send_errors=0 before_packets=3969 packets=3969 bytes=4075344 forwarded=false
reconnect: around fd=117
reconnect traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
rebuild: around fd=119
stop: stopped engine running=false
e2e-android: PASS traffic_packets=3969 reconnect_traffic_packets=1998
```

首次 `traffic_packets=3969` 与 stream-loss `before_packets=3969` 一致，
stream-loss 阶段 `send_errors=0`、`packets` 维持 3969、`forwarded=false`
（无新包转发，脚本 8 阶段判定 PASS）；重连与重建流量 `send_errors=0`、
`forwarded=true`。fd 路径为 110→117→119（start/reconnect/rebuild 各自
分配/记录；stop 后 `running=false`）。A8 只覆盖 x86_64 模拟器；不覆盖
arm64 真机、厂商 ROM/内核差异、屏幕授权弹窗和 Doze。模拟器 PASS 不升级为
真机 PASS。

## 4. V05 设计平台矩阵缺口复核

复核对象：[`docs/design/v05-m0.md`](../design/v05-m0.md) §6“平台说明
（issue #10 / #11）”。P79 已补齐 V05-06 与 V05-08 平台闭环轨道；本轮针对
`0b579d3` 合入后 P79 V05-07 文档被覆盖、版本已切 `0.5.0`（Android
`versionCode=8`）但平台矩阵仍停留在 0.4.0/V05-06 口径的缺口继续复核，发现
并修正如下：

| 缺口 | P80 修正 |
|---|---|
| V05-07 已交付但 §6 平台矩阵未反映 0.5.0/`versionCode=8` | Windows/Android/Linux 行明确 V05-07 的 0.5.0 版本对齐（`versionName=0.5.0`、`versionCode=8`）、`docs/release-notes/0.5.0.md`、`docs/migration-0.5.0.md`、0.5.0 发布清单与 vendored tracekit v0.5.0（`2b84863672e6506101ecdc40b175b30f8fccb9f3`）为文档/发布/库快照固定增量，不改变数据面、CLI 默认值、指标名、schema 或事件词汇 |
| tracekit v0.5.0 重新固定是否影响 AAR/APK 与目标机口径未说明 | 明确 tracekit v0.5.0 为 additive library-only 快照，不含 `cmd/tracekit`，既有 V05-04/V05-05 golden 不变；AAR/APK 由 0.5.0/`versionCode=8` 源码重建，仍为 7 条目双 ABI，不打包 CLI/`trace export`/`--runtime`/聚合/golden，也不改变 `OpenFD`、fd CLOEXEC 或 session 重建；Linux GA、Windows/Wintun 与 Android VpnService 仍为 preview |
| V05-07 交付后 §5 进度注记仍写“V05-07 尚未开始” | 恢复 P79 V05-07 进度注记并补 P80 平台复核注记：V05-01…V05-07 已交付，只余 V05-08 平台证据轨道；W7/A9/A10 仍 `BLOCKED`/`NOT RUN`/`BLOCKED`，0.5.0 不声明真机 GA |
| 主机基准容易被误读为目标机性能/容量证据 | 明确 `docs/benchmarks.md` §33（V05-06 trace host 基准）与 §34/§35（平台验收基线观测）均为主机侧/模拟器单次观测，不是 Windows/Android 目标机吞吐、容量或 Doze 承诺，也不替代 §26 真实 TUN 数据面数字 |
| V05-08 平台闭环轨道未随 0.5.0 更新 | 保留并更新 V05-08 缺口说明：Windows 真实 Wintun（W7）仍 `BLOCKED`、Android arm64 真机（A10）仍 `BLOCKED`、Doze/性能（A9）仍 `NOT RUN`；只有目标机原始日志可升级状态 |
| 文档/基准编号在恢复后发生顺延 | 矩阵与记录统一指向规范编号：P78 平台 §32、P78 V05-06 §33、P79 平台 §34、P80 §35；P79 平台保持 `RELEASE` §3.41 / `ROADMAP` §1.51，P79 V05-07 为 §3.42 / §1.52，P80 V05-08 工具 §3.43 / §1.53，P80 平台去重后为 §3.44 / §1.54 |

平台状态不变：W7 `BLOCKED`、A9 `NOT RUN`、A10 `BLOCKED`，KI-01…KI-14
保持原状；只有目标机原始日志可解除阻塞。V05-07 的文档/迁移/发布与 tracekit
v0.5.0 重新固定已由 `TestP79V0507DocsMigrationReleaseContract` 在 Linux 构建机
固定；本轮未改运行时，也未把构建机/模拟器证据升级为 Android 真机或 Windows
Wintun 证据。

## 5. 与 P79 对比

P79 基线取自 [`p79-par-platform.md`](p79-par-platform.md)（`2f58f0c` +
恢复提交 `2d6ae38`，版本 `0.4.0` / `versionCode=7`；随后 P79 V05-07
`776100f` 把版本切到 `0.5.0` / `versionCode=8`，P79 平台 `0b579d3` 合入）。

| 指标 | P79 | P80 | 差异 / 判断 |
|---|---|---|---|
| 基线 | `2f58f0c` + 恢复 `2d6ae38` | `0b579d3` + 恢复 `15a5bb3` | 含 P79 V05-07 文档/迁移/发布与 tracekit v0.5.0 重新固定（版本 0.5.0 / versionCode=8）；本轮先恢复被 P79 平台 squash 覆盖的 V05-07 文档/索引条目并顺延编号 |
| Windows 版本 | 0.4.0 | 0.5.0 | V05-07 版本对齐；`daemon-pe` 内嵌 0.5.0 |
| Windows zip | 4,744,420 B / 123 条目 | 4,776,464 B / 127 条目 | +32,044 B（+0.68%）；条目 +4（V05-07 release-notes/migration/验收文档与 P79 平台记录随包）；`tun-cake.exe` 7,035,904→7,046,656 B（+10,752 B），`tunbench.exe` 2,497,024 B 不变 |
| Windows 解压总量 | 11,291,144 B | 11,379,365 B | +88,221 B（+0.78%）；V05-07 文档/迁移/发布与恢复的文档增量 |
| Windows 测试二进制 | 25 | 25 | 持平 |
| Windows 墙钟耗时 | 19.380 s | 15.791 s | -3.589 s（-18.52%），单次共享宿主观测，不作门禁 |
| Android 版本 | 0.4.0 / versionCode=7 | 0.5.0 / versionCode=8 | V05-07 版本对齐；APK `versionName=0.5.0`、`versionCode=8` |
| Android AAR | 落盘 4,394,374 B / 脚本 4,394,413 B | 落盘 4,435,613 B / 脚本 4,435,746 B | +41,239 B / +41,333 B（+0.94%）；0.5.0 代码与重建元数据波动，7 条目/双 ABI 不变 |
| Android APK | 8,624,161 B | 8,693,077 B | +68,916 B（+0.80%）；`versionCode=8`、`0.5.0`、双 ABI 不变 |
| 首次 `traffic_packets` | 1998 | 3969 | 单次模拟器探针观测差异（bytes 2,049,156→4,075,344）；stream-loss `before_packets=3969`、`packets=3969`、`forwarded=false`，8 阶段全 PASS |
| stream-loss `send_errors` | 0 | 0 | 持平；无新包转发，脚本 8 阶段判定 PASS |
| `reconnect_traffic_packets` | 1998 | 1998 | 持平（bytes 2,049,156）；`send_errors=0`、`forwarded=true` |
| Android fd 路径 | 112 → 115 → 121 | 110 → 117 → 119 | 重连/重建分配新数值 fd；stop 后 `running=false`，按脚本无残留断言 |
| Android 墙钟耗时 | 108.323 s | 78.137 s | -30.186 s（-27.87%）；P80 清空 `android/app/build` 在干净工作区（`dirty=false`）从零重建并含 AVD 启动/清理，单次共享宿主观测，不作门禁 |
| W7 / A9 / A10 | BLOCKED / NOT RUN / BLOCKED | BLOCKED / NOT RUN / BLOCKED | 未升级 |

判定：Windows 构建机/打包与 Android 模拟器关键路径在 0.5.0 上均 PASS，无
功能回退。Windows zip 增量来自 V05-07 release-notes/migration/验收文档与
P79 平台记录随包；APK/AAR 字节差来自 0.5.0 版本对齐、代码编译与重建元数据，
不能宣称逐字节可复现。`traffic_packets`、fd 数值与单次墙钟是模拟器/宿主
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
  `tests/contract` 包含新增 `TestP80ParPlatformContract`，并保留恢复后的
  `TestP79V0507DocsMigrationReleaseContract`、`TestP79ParPlatformContract`、
  `TestP78V0506PerformanceCapacityContract` 与 `TestP78ParPlatformContract`。
- `make verify-version`：版本保持 `0.5.0`，Android `versionCode=8`、
  `versionName=0.5.0`。
- `docs/benchmarks.md` 新增 §35“P80 跨平台验收基线”，记录 Windows/Android
  单次墙钟、产物规模/条目、测试二进制与阶段计数；明确为验收基线观测而非
  吞吐基准，不替代 §26 的真实 TUN 数据面数字或 §33 的 V05-06 host 基准。
- `docs/design/v05-m0.md` §5/§6 已按 §4 的缺口表刷新；W7/A9/A10 未升级。

## 7. 本轮结论与边界

- 在 `origin/main` `0b579d3`（P79 V05-07 `776100f` + P79 平台 squash 后）
  + 恢复提交 `15a5bb3` 上复跑通过：Windows 构建机/打包冒烟
  `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、Wine `SKIP`，zip
  4,776,464 B / 127 条目、25 个测试二进制、15.791 s）与 Android x86_64
  模拟器 8 阶段 `PASS`（AAR 7 条目、最终落盘 4,435,613 B / 脚本 4,435,746 B、
  APK 8,693,077 B、双 ABI、`versionCode=8`、`traffic_packets=3969`、
  `reconnect_traffic_packets=1998`、fd 110→117→119、78.137 s；A9 `NOT RUN`、
  A10 `BLOCKED`）。
- **W7 仍 `BLOCKED`、A9 仍 `NOT RUN`、A10 仍 `BLOCKED`**；构建机/模拟器
  PASS 不升级为目标机 PASS。
- 版本保持 `0.5.0`、Android `versionCode=8`，CLI 默认值、指标名和配置
  schema 未变；P79 V05-07 文档/编号已恢复，P80 没有运行时改动，也未重跑
  真实 TUN/soak（数据面证据沿用 P71 与 `docs/benchmarks.md` §26–§30，
  V05-06 host 基准沿用 §33）。
- 生成文档记录的是运行时分支与基线提交；原始 JSON 与日志在 `dist/`，
  不提交。验收记录不泄漏宿主用户目录路径。
