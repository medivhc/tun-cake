# P73 Windows / Android 跨平台契约与基准基线（2026-12-19）

> 分支：`p73-par-win-android-contract-bench` · 基线：`origin/main` `e144388`
> （P72 v0.5 M0 设计定稿与 P72 Windows/Android 验收合入后）· 版本：`0.4.0`
> （未变更）· 固定用例：`TestP73PlatformContractsBenchContract`
> 关联：[P72 跨平台验收](p72-par-win-android-acceptance.md)、
> [性能基准 §27](../benchmarks.md)、
> [覆盖台账](platform-coverage-ledger.md)、[已知问题](../known-issues.md)

P73 在 `e144388` 上重跑 Windows 构建机/打包冒烟与 Android x86_64 模拟器
8 阶段关键路径，刷新生成验收文档，并把**可复现的跨平台产物规模、包数、
阶段计数与墙钟耗时**写入 [`docs/benchmarks.md`](../benchmarks.md) §27；
新增 `TestP73PlatformContractsBenchContract` 固定本轮记录、契约与基准口径。
本轮只改验收记录、文档和契约测试，不改运行时、CLI 默认值、指标名、配置
schema 或版本号。

**结论：Windows 构建机/打包与 Android x86_64 模拟器/产物无功能回归；
W7、A9、A10 状态不变。** 构建机/模拟器 PASS 不等于目标机 PASS，墙钟耗时
只是单次构建/模拟器运行观测，不是吞吐承诺。

## 1. 基线与环境

| 项 | 值 |
|---|---|
| `origin/main` | `e144388`（P72 M0 + P72 跨平台验收合入后） |
| 分支 | `p73-par-win-android-contract-bench` |
| 版本 | `0.4.0`；Android `versionName=0.4.0`、`versionCode=7` |
| Go | `go1.23.1 linux/amd64` |
| 宿主 | Linux 5.15.0-139-generic x86_64 |
| JDK | OpenJDK 17.0.20.1 |
| Android SDK / NDK | build-tools 34.0.0/35.0.0；NDK 29.0.14206865 |
| 模拟器 | `ci35`（Google ATD x86_64 / Android 15 / SDK 35），1 GiB data image，wipe=1，`/dev/kvm` 可用 |
| 缺失 | Windows 10/11 主机、Wine、`wintun.dll`、管理员权限、arm64 真机/AVD |

## 2. Windows 构建机与打包

入口：

```bash
scripts/acceptance-windows.sh
```

结果：`PASS_WITH_BLOCKED`（W0–W6/W8 PASS，W7 `BLOCKED`，Wine `SKIP`）；
单次墙钟耗时 **12.872 s**。生成记录为
[`docs/acceptance-windows.md`](../acceptance-windows.md)。

| 检查 | 状态 | 证据 |
|---|---|---|
| W0 tools | PASS | `go1.23.1 linux/amd64`，`wines=no` |
| W1 platform-sources / cross-build / cross-vet | PASS | selected `open_windows.go` + `system_windows.go`，wintun linked；windows/amd64 build/vet ok |
| W2 test-compile | PASS | **24** 个 `windows/amd64` 测试二进制 |
| W3/W6 host-tests | PASS | host fake-ring + clock + contract tests（linux/amd64） |
| W6 wintun-module | PASS | `golang.zx2c4.com/wintun v0.0.0-20211104114900-415007cec224` pinned |
| W8 windows-scripts | PASS | `smoke-windows.ps1` + `e2e-windows.ps1` flags/tokens 齐全 |
| W4 daemon-pe / tunbench-pe | PASS | 两者 PE32+ amd64；daemon 内嵌 `0.4.0` |
| W3/W6 wine-tests | **SKIP** | Wine 未安装；原生运行留在 `windows-latest` |
| W5 package / package-zip / artifacts | PASS | zip 布局、两个 exe、`WINDOWS.txt`；不捆绑 `wintun.dll` |
| W7 real-wintun | **BLOCKED** | 需要 Windows 10/11 + 管理员 + 匹配 `wintun.dll`；入口 `scripts/e2e-windows.ps1` |

产物（同一次冒烟，未入库）：

| 项 | 值 |
|---|---|
| 文件 | `dist/windows-smoke/tun-cake-0.4.0-windows-amd64.zip` |
| 大小 | **4,551,689 B** |
| SHA-256 | `718d724c2933b11ea77efad5e0f0eafcff567eff150beac042d827441eeec9c2` |
| manifest | `commit=e144388bea32`、`go=go1.23.1`、`built_at_utc=2026-12-19T03:18:21Z` |
| 内容摘要 | 111 条目；`tun-cake.exe` 6,846,976 B、`tunbench.exe` 2,497,024 B |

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
`NOT RUN`，A10 `BLOCKED`）；单次墙钟耗时 **96.666 s**。生成记录为
[`docs/acceptance-android.md`](../acceptance-android.md)。

| 检查 | 结果 | 证据 |
|---|---|---|
| A1 android-cross-build / cross-vet | PASS | `GOOS=android GOARCH=arm64` build/vet 通过 |
| A2 android-test-compile | PASS | 测试编译通过（含 `tests/integration`） |
| A5 android-aar | PASS（打包） | 验收脚本测得 4,393,685 B；同轮最终 AAR 4,393,718 B；7 条目：`classes.jar` + arm64/x86_64 `libgojni.so` |
| A8 android-emulator | PASS（模拟器） | `ci35` 安装 → start → tunnel → traffic → disconnect → stream loss → reconnect → traffic → rebuild → stop 全部 PASS |
| A9 android-performance/Doze | **NOT RUN** | 需要 arm64 真机、`taskset`/Perfetto 与 Doze 场景 |
| A10 android-real-device | **BLOCKED** | 没有 `ANDROID_SERIAL`/`--android-serial`；arm64 真机未执行 |

产物（同轮，未入库）：

| 产物 | 大小 | SHA-256 | 关键字段 |
|---|---|---|---|
| `android/app/libs/tuncake.aar` | 4,393,718 B（脚本同轮测得 4,393,685 B，差异来自 gomobile zip 时间戳） | 由 gomobile 重建，zip 时间戳会改变字节 | 7 条目；`classes.jar` + `arm64-v8a`/`x86_64` `libgojni.so` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,623,713 B | `2bb7848356e314c4def335a1f5f9e74053953e8f99e62af644c8a6b7eb77c585` | `versionCode=7`、`versionName=0.4.0`、包名 `com.medivhc.tuncake.demo`；`arm64-v8a` + `x86_64` |

模拟器关键路径（Google ATD x86_64 / Android 15 / SDK 35，`wipe=1`）：

```text
PASS start: started engine around fd=112
PASS tunnel: tunnel ready fd=112 rebuild=false reconnect=false running=true mtu=1500
PASS traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
PASS disconnect: disconnected engine running=true last_error=runner.run: read tun:android0: file already closed
PASS stream loss: sent=2000 send_errors=0 before_packets=1998 packets=1998 bytes=2049156 forwarded=false
PASS reconnect: reconnected engine around fd=114
PASS reconnect traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
PASS rebuild: rebuilt engine around fd=120
PASS stop: stopped engine running=false
e2e-android: PASS model=Google ATD built for x86_64 android=15 sdk=35 traffic_packets=1998 reconnect_traffic_packets=1998
```

A8 只覆盖 x86_64 模拟器；不覆盖 arm64 真机、厂商 ROM/内核差异、屏幕授权
弹窗和 Doze。模拟器 PASS 不升级为真机 PASS。

## 4. 与 P72 对比

P72 基线取自 [`p72-par-win-android-acceptance.md`](p72-par-win-android-acceptance.md)
（`f0d824f`，早于 P72 M0 设计定稿与 P72 验收合入）。

| 指标 | P72 | P73 | 差异 / 判断 |
|---|---|---|---|
| 基线 | `f0d824f` | `e144388` | 合入 P72 v0.5 M0 设计与 P72 验收 |
| Windows zip | 4,535,452 B / 108 条目 | 4,551,689 B / 111 条目 | +16,237 B（+0.36%）；`tun-cake.exe`/`tunbench.exe` 字节不变，增量来自 zip 内 `docs/` 新增的 M0 设计与 P72 验收文档 |
| Windows 测试二进制 | 24 | 24 | 持平 |
| Windows 墙钟耗时 | 未记录 | 12.872 s | 首次记录，单次共享宿主观测，不作门禁 |
| Android AAR | 4,393,846 B（同轮脚本 4,393,705 B） | 4,393,718 B（同轮脚本 4,393,685 B） | 重建时间戳波动；仍为 7 条目/双 ABI |
| Android APK | 8,623,721 B | 8,623,713 B | -8 B；`versionCode=7`、`0.4.0`、双 ABI 未变 |
| 首次 traffic_packets | 1996 | 1998 | P72 探针启动前 `before_packets=5`；P73 为 0，`send_errors=0`、`forwarded=true` |
| reconnect_traffic_packets | 1998 | 1998 | 持平；reconnect 字节 2,049,156 |
| Android fd 路径 | fd 112 → 117 → 120 | fd 112 → 114 → 120 | 代际重建正常，stop 后 `running=false`，无 fd 泄漏 |
| Android 墙钟耗时 | 未记录 | 96.666 s | 首次记录，含 AAR/APK 构建与 AVD 启动/清理，不作门禁 |
| W7 / A9 / A10 | BLOCKED / NOT RUN / BLOCKED | BLOCKED / NOT RUN / BLOCKED | 未升级 |

判定：Windows 构建机/打包与 Android 模拟器关键路径均 PASS，无功能回退。
zip 增量完全来自随包文档；APK/AAR 字节差来自重建时间戳，不能宣称逐字节
可复现。

## 5. 契约与验证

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

- `go list ./...`：28 个包；`go test -count=1 ./...` 25 个包 `ok`、3 个包
  无测试文件，全部通过。
- `tests/contract`：全部顶层 `--- PASS`。
- `make verify-version`：版本保持 `0.4.0`，Android `versionCode=7`、
  `versionName=0.4.0`。
- 新增 `TestP73PlatformContractsBenchContract`，固定本记录、`docs/benchmarks.md`
  §27、生成验收记录的稳定状态词、P72 对比与 W7/A9/A10 边界。
- `docs/benchmarks.md` 新增 §27“P73 跨平台验收基线”，记录 Windows 构建机
  耗时/测试二进制/zip 条目、Android 构建与模拟器耗时/产物/阶段计数；明确
  这些是验收基线观测而非吞吐基准，不替代 §12–§26 的数据面吞吐数字。

## 6. 本轮结论与边界

- 在 `e144388` 上复跑通过：Windows 构建机/打包冒烟 `PASS_WITH_BLOCKED`
  （zip 4,551,689 B、24 个测试二进制、12.872 s）与 Android x86_64 模拟器
  8 阶段 `PASS`（AAR 7 条目、APK 8,623,713 B、双 ABI、96.666 s）。
- **W7 仍 `BLOCKED`、A9 仍 `NOT RUN`、A10 仍 `BLOCKED`**；构建机/模拟器
  PASS 不升级为目标机 PASS。
- 版本、产物布局、Android `versionCode=7`、CLI 默认值、指标名和配置 schema
  未变；没有运行时改动，也未重跑 TUN/soak（沿用 P71 数据面证据）。
- 生成文档记录的是运行时分支与基线提交；原始 JSON 与日志在 `dist/`，
  不提交。
