# P77 Windows / Android 跨平台验收、契约与文档刷新（2026-12-19）

> 分支：`p77-par-platform` · 基线：`origin/main` `7ea2803`（P76 平台基线
> 与 V05-04 golden 合入后）· 版本：`0.4.0`（未变更）· 固定用例：
> `TestP77ParPlatformContract`
> (`tests/contract/p77_par_platform_contract_test.go`)
> 关联：[P76 契约与基准基线](p76-par-win-android-contract-bench.md)、
> [P76 V05-04 trace export golden](p76-v05-04-trace-export-golden.md)、
> [性能基准 §31](../benchmarks.md)、[覆盖台账](platform-coverage-ledger.md)、
> [已知问题](../known-issues.md)、[V05 设计平台矩阵](../design/v05-m0.md)

P77 在 `7ea2803` 上重跑 Windows 构建机/打包冒烟与 Android x86_64 模拟器
8 阶段关键路径，刷新生成记录，把本轮可复现的产物规模、条目数、测试二叉树、
阶段计数与单次墙钟耗时写入 [`docs/benchmarks.md`](../benchmarks.md) §31；
同时复核 [`docs/design/v05-m0.md`](../design/v05-m0.md) §6 平台矩阵，补齐
V05-01/V05-03/V05-04 的验证口径、Android AAR 不打包 CLI/export 子命令的
边界、Android x86_64 模拟器行以及 Linux/arm64、macOS 与未验证 ABI 的说明。
本轮只改验收记录、文档、平台矩阵说明与契约测试，不改运行时、CLI 默认值、
指标名、配置 schema 或版本号。

**结论：Windows 构建机/打包与 Android x86_64 模拟器/产物无功能回归；
W7、A9、A10 状态不变。** 构建机/模拟器 PASS 不等于目标机 PASS，墙钟耗时
只是单次构建/模拟器运行观测，不是吞吐承诺。

## 1. 基线与范围

| 项 | 值 |
|---|---|
| `origin/main` | `7ea2803`（P76 Windows/Android 契约与基准基线 squash 合入后） |
| P76 内部提交 | `6a8990f`（V05-04 聚合/golden）、`7ea2803`（平台基线）；P76 验收记录见 [`p76-par-win-android-contract-bench.md`](p76-par-win-android-contract-bench.md) |
| 本轮分支 | `p77-par-platform`（从 `origin/main` 创建，验收在干净工作区执行） |
| 版本 | `0.4.0`；Android `versionName=0.4.0`、`versionCode=7`、包名 `com.medivhc.tuncake.demo` |
| Go | `go1.23.1 linux/amd64` |
| 宿主 | Linux 5.15.0-139-generic x86_64 |
| JDK | OpenJDK 17.0.15 |
| Android SDK / NDK | build-tools 34.0.0/35.0.0；NDK 29.0.14206865 |
| 模拟器 | `ci35`（Google ATD x86_64 / Android 15 / SDK 35），1 GiB data image，`wipe=1`，`/dev/kvm` 可用 |
| 缺失 | Windows 10/11 主机、Wine、`wintun.dll`、管理员权限、arm64 真机/AVD |

`7ea2803` 已包含 P76 的 V05-04 golden、平台验收记录与索引条目，本轮无需
恢复被 squash 合并覆盖的文档；生成记录直接显示 `branch=p77-par-platform`、
`commit=7ea2803152eb`、Android `dirty=false`。

## 2. Windows 构建机与打包

入口：

```bash
scripts/acceptance-windows.sh
```

结果：`PASS_WITH_BLOCKED`（W0–W6/W8 PASS，W7 `BLOCKED`，Wine `SKIP`）；
单次墙钟耗时 **15.221 s**。生成记录为
[`docs/acceptance-windows.md`](../acceptance-windows.md)。

| 检查 | 状态 | 证据 |
|---|---|---|
| W0 tools | PASS | `go1.23.1 linux/amd64`，`wines=no` |
| W1 platform-sources / cross-build / cross-vet | PASS | selected `open_windows.go` + `system_windows.go`，wintun linked；`windows/amd64` build/vet ok |
| W2 test-compile | PASS | **25** 个 `windows/amd64` 测试二进制（与 P76 持平） |
| W3/W6 host-tests | PASS | host fake-ring + clock + contract tests（linux/amd64，含 V05-04 契约） |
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
| 大小 | **4,689,220 B** |
| SHA-256 | `fe660253d2db35ec8fb3c8b528c4676bccccf956726fd7e01c2485970d71408f` |
| 条目 / 解压总量 | 119 条目；11,123,811 B |
| 关键成员 | `bin/tun-cake.exe` 6,997,504 B；`bin/tunbench.exe` 2,497,024 B |
| manifest | `commit=7ea2803152eb`、`go=go1.23.1`、`built_at_utc=2026-12-19T09:51:38Z` |

W7 真机不可用，本轮没有伪造 `e2e-windows.ps1` 日志；状态保持 `BLOCKED`。
构建机 PASS 只说明交叉编译、测试编译、PE、zip 和主机侧 fake-ring 可复现。

## 3. Android 构建、产物与模拟器 8 阶段

入口（干净工作区执行）：

```bash
SMOKE_ANDROID_TARGETS=android/arm64,android/amd64 \
ANDROID_EMULATOR_DATA_IMAGE=/tmp/opencode/p65-avd-data.img \
ANDROID_EMULATOR_PARTITION_MB=1024 \
scripts/acceptance-android.sh --emulator
```

结果：`PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 模拟器 8 阶段 PASS，A9
`NOT RUN`，A10 `BLOCKED`）；单次墙钟耗时 **64.688 s**。生成记录为
[`docs/acceptance-android.md`](../acceptance-android.md)。

| 检查 | 状态 | 证据 |
|---|---|---|
| A1 android-cross-build / android-cross-vet | PASS | `GOOS=android GOARCH=arm64` build/vet ok |
| A2 android-test-compile | PASS | 测试编译通过（含 `tests/integration`） |
| A5 android-aar | PASS | 脚本当次测得 4,393,652 B / 7 条目；落盘 AAR 4,393,790 B |
| A8 android-emulator | PASS（模拟器） | `ci35` install → start → tunnel → traffic → disconnect → stream loss → reconnect → traffic → rebuild → stop 全部 PASS |
| A9 android-performance/Doze | **NOT RUN** | 需 arm64 真机、`taskset`/Perfetto 与 Doze 场景 |
| A10 android-real-device | **BLOCKED** | 无 `ANDROID_SERIAL`/`--android-serial`；arm64 真机未执行 |

| 产物 | 大小 | 关键字段 |
|---|---|---|
| `android/app/libs/tuncake.aar` | 4,393,790 B（落盘；脚本当次测得 4,393,652 B） | SHA-256 `d9b5a36dbf7e4f4e62b3f24af961a83f6b6c42dc0de7c4d53cd146ff82741189`；7 条目：`AndroidManifest.xml`、`proguard.txt`、`classes.jar`、`jni/arm64-v8a/libgojni.so`、`jni/x86_64/libgojni.so`、`R.txt`、`res/` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,623,465 B | SHA-256 `04ef2952809fd1153c552f28ab41236f02ba8c690b7eb9248874d0d7ca58f565`；`versionCode=7`、`versionName=0.4.0`、包名 `com.medivhc.tuncake.demo`；`arm64-v8a` + `x86_64` |

模拟器阶段读数（同轮 `dist/android-emulator-report.md`）：

```text
start: around fd=110
tunnel: fd=110 rebuild=false reconnect=false running=true mtu=1500
traffic: sent=2000 send_errors=0 before_packets=0 packets=2096 bytes=2149900 forwarded=true
disconnect: disconnected engine running=true
stream loss: sent=2000 send_errors=2000 before_packets=2096 packets=2096 bytes=2149900 forwarded=false
reconnect: around fd=110
reconnect traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
rebuild: around fd=119
stop: stopped engine running=false
e2e-android: PASS traffic_packets=2096 reconnect_traffic_packets=1998
```

首轮 `traffic_packets=2096` 与 stream-loss `before_packets=2096` 一致，
stream-loss 阶段 `packets` 维持 2096、`forwarded=false`（该次探针
`send_errors=2000`，脚本判定 PASS）；重连与重建流量 `send_errors=0`、
`forwarded=true`。fd 路径为 110→110→119（start/reconnect/rebuild；重连复用
同一数值 fd，重建分配 119），stop 后 `running=false`。A8 只覆盖 x86_64
模拟器；不覆盖 arm64 真机、厂商 ROM/内核差异、屏幕授权弹窗和 Doze。模拟器
PASS 不升级为真机 PASS。

## 4. V05 设计平台矩阵缺口复核

复核对象：[`docs/design/v05-m0.md`](../design/v05-m0.md) §6“平台说明
（issue #10 / #11）”。原表只列 Windows/amd64、Android/arm64、Linux/amd64、
macOS 四行，且 Android 行写“导出子命令可编译进 CLI/AAR 侧”，未区分 CLI
与 AAR 的内容；也未覆盖已实现的 V05-04 聚合/golden、实际承载 A8 的 Android
x86_64 模拟器、Linux/arm64 交叉编译目标和未验证 ABI。本轮更新如下：

| 缺口 | P77 修正 |
|---|---|
| V05-04 聚合/golden 未进入验证口径 | Windows/Android 行明确 V05-01 flag、V05-03 导出与 V05-04 聚合/golden 均为纯 Go 增量；验证包含 build/vet、测试二进制/编译与既有契约 |
| “CLI/AAR 侧”表述混淆库与命令 | 明确 CLI 侧可交叉编译 `trace export`/聚合，AAR 只承载 `mobile/tuncake` VpnService 数据面库，不打包 CLI/export 子命令 |
| A8 证据实际来自 x86_64 AVD 而矩阵只有 Android/arm64 | 单列 Android/x86_64（模拟器）行，限定为 A8 关键路径载体，不代表 arm64 真机、`onRevoke()`、Doze 或 ROM 行为 |
| Linux/arm64、macOS 与 Android armv7/x86 边界未列全 | 增加 Linux/arm64 交叉编译行、macOS amd64/arm64 仅 CLI/导出且 TUN `ErrUnsupported` 的 N/A 行、armv7/x86 未验证行 |
| 目标机缺口只有一句总述 | 保留并展开 W7（Windows 10/11 + 管理员 + 匹配 `wintun.dll`）、A9（arm64 真机/AVD + 性能/Doze）、A10（arm64 真机/AVD + 授权）和 macOS utun 缺口；均不升级状态 |

平台状态不变：W7 `BLOCKED`、A9 `NOT RUN`、A10 `BLOCKED`，KI-01…KI-14
保持原状；只有目标机原始日志可解除阻塞。

## 5. 与 P76 对比

P76 基线取自 [`p76-par-win-android-contract-bench.md`](p76-par-win-android-contract-bench.md)
（`ce25132` + 恢复提交 `1e4d520`）。

| 指标 | P76 | P77 | 差异 / 判断 |
|---|---|---|---|
| 基线 | `ce25132` + 恢复 `1e4d520` | `7ea2803`（P76 合入后） | 含 V05-04 聚合/golden 与 P76 平台记录/索引；本轮无需恢复文档 |
| Windows zip | 4,655,909 B / 117 条目 | 4,689,220 B / 119 条目 | +33,311 B（+0.72%）；条目 +2 为随包新增的 P76 V05-04 与 P76 平台基线验收记录；`tun-cake.exe` 6,955,008→6,997,504 B（+42,496 B，V05-04 聚合/golden 代码），`tunbench.exe` 2,497,024 B 不变；解压总量 11,037,467→11,123,811 B（+86,344 B） |
| Windows 测试二进制 | 25 | 25 | 持平（新契约测试不增加包数量） |
| Windows 墙钟耗时 | 11.242 s | 15.221 s | +3.979 s（+35.39%），单次共享宿主观测，不作门禁 |
| Android AAR | 落盘 4,393,446 B / 脚本 4,393,409 B | 落盘 4,393,790 B / 脚本 4,393,652 B | 落盘 +344 B / 脚本 +243 B；重建/归档元数据波动，7 条目/双 ABI 不变 |
| Android APK | 8,623,497 B | 8,623,465 B | -32 B；`versionCode=7`、`0.4.0`、双 ABI 不变 |
| 首次 `traffic_packets` | 1718 | 2096 | +378，单次探针调度观测；stream-loss `before_packets=2096`、`packets=2096`、`forwarded=false`，8 阶段全 PASS |
| stream-loss `send_errors` | 0 | 2000 | 失效接口上的探针观测；无新包转发（`forwarded=false`），脚本 8 阶段判定仍 PASS；重连/重建阶段 `send_errors=0` |
| `reconnect_traffic_packets` | 1957 | 1998 | +41 包（bytes 2,007,008→2,049,156）；`send_errors=0`、`forwarded=true` |
| Android fd 路径 | 110 → 117 → 120 | 110 → 110 → 119 | 重连复用数值 fd，重建分配 119；stop 后 `running=false`，按脚本无残留断言 |
| Android 墙钟耗时 | 72.522 s | 64.688 s | -7.834 s（-10.80%），单次共享宿主观测，不作门禁 |
| W7 / A9 / A10 | BLOCKED / NOT RUN / BLOCKED | BLOCKED / NOT RUN / BLOCKED | 未升级 |

判定：Windows 构建机/打包与 Android 模拟器关键路径均 PASS，无功能回退。
Windows zip 增量来自 V05-04 聚合/golden 代码与随包文档；APK/AAR 字节差来自
重建元数据，不能宣称逐字节可复现。`traffic_packets`、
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

- `go list ./...`：29 个包；`go test -count=1 ./...` 结果见下节；
  `tests/contract` 包含新增 `TestP77ParPlatformContract`。
- `make verify-version`：版本保持 `0.4.0`，Android `versionCode=7`、
  `versionName=0.4.0`。
- `docs/benchmarks.md` 新增 §31“P77 跨平台验收基线”，记录 Windows/Android
  单次墙钟、产物规模/条目、测试二进制与阶段计数；明确为验收基线观测而非
  吞吐基准，不替代 §26 的真实 TUN 数据面数字。
- `docs/design/v05-m0.md` §6 已按 §4 的缺口表刷新；W7/A9/A10 未升级。

## 7. 本轮结论与边界

- 在 `7ea2803` 上复跑通过：Windows 构建机/打包冒烟
  `PASS_WITH_BLOCKED`（zip 4,689,220 B / 119 条目、25 个测试二进制、
  15.221 s）与 Android x86_64 模拟器 8 阶段 `PASS`（AAR 7 条目、APK
  8,623,465 B、双 ABI、`traffic_packets=2096`、
  `reconnect_traffic_packets=1998`、64.688 s）。
- **W7 仍 `BLOCKED`、A9 仍 `NOT RUN`、A10 仍 `BLOCKED`**；构建机/模拟器
  PASS 不升级为目标机 PASS。
- 版本、Android `versionCode=7`、CLI 默认值、指标名和配置 schema 未变；
  P77 没有运行时改动，也未重跑真实 TUN/soak（数据面证据沿用 P71 与
  `docs/benchmarks.md` §26/§27/§28/§29/§30）。
- 生成文档记录的是运行时分支与基线提交；原始 JSON 与日志在 `dist/`，
  不提交。
