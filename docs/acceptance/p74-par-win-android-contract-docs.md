# P74 Windows / Android 跨平台契约与验收基线（2026-12-19）

> 分支：`p74-par-win-android-contract-docs` · 基线：`origin/main` `51fb7b0`
> （P73 跨平台验收与 V05-01 trace 缓存配置合入后）· 版本：`0.4.0`
> （未变更）· 固定用例：`TestP74ParWinAndroidContractDocs`
> 关联：[P73 契约与基准基线](p73-par-win-android-contract-bench.md)、
> [P73 V05-01 trace 缓存配置](p73-v05-01-trace-cache-config.md)、
> [性能基准 §28](../benchmarks.md)、[覆盖台账](platform-coverage-ledger.md)、
> [已知问题](../known-issues.md)

P74 在 `51fb7b0` 上先恢复被 P73 squash 合并覆盖的 V05-01 文档条目（恢复
提交 `42274b1`，见 §1），随后在干净工作区重跑 Windows 构建机/打包冒烟与
Android x86_64 模拟器 8 阶段关键路径，刷新生成验收记录，并把本轮可复现的
产物规模、条目数、测试二进制、阶段计数与单次墙钟耗时写入
[`docs/benchmarks.md`](../benchmarks.md) §28；新增
`TestP74ParWinAndroidContractDocs` 固定本轮记录、基准口径与基线恢复不变式。
本轮只改验收记录、文档和契约测试，不改运行时、CLI 默认值、指标名、配置
schema 或版本号。

**结论：Windows 构建机/打包与 Android x86_64 模拟器/产物无功能回归；
W7、A9、A10 状态不变。** 构建机/模拟器 PASS 不等于目标机 PASS，墙钟耗时
只是单次构建/模拟器运行观测，不是吞吐承诺。

## 1. 基线与 P73 合并后文档恢复

`origin/main` `51fb7b0` 的运行时包含 V05-01 的 `-trace-capacity` /
`-trace-flush` 配置面，但 P73 squash 合并覆盖了 V05-01 在以下文档中的条目：

- `CHANGELOG.md` 的 V05-01 条目；
- `docs/RELEASE.md` 的 V05-01 小节与 `docs/ROADMAP.md` 的 V05-01 小节；
- `docs/known-issues.md` 的 V05-01 复核段、`docs/acceptance/README.md` 的
  V05-01 链接/看板段与 `tests/contract/README.md` 的契约测试索引行；
- 因 P73 与 V05-01 同时占用 `RELEASE` 3.30 / `ROADMAP` 1.40，恢复时按合入
  顺序将 V05-01 固定为 `RELEASE` §3.30 / `ROADMAP` §1.40，P73 顺延为
  §3.31 / §1.41，并同步 P73 契约测试的标题断言。

恢复提交 `42274b1674af` 后 `TestP73V0501TraceCacheConfigContract` 与
`TestP73PlatformContractsBenchContract` 均通过；验收脚本在该干净提交上执行
（生成记录显示 `dirty=false`、`commit=42274b1674af`）。

| 项 | 值 |
|---|---|
| `origin/main` | `51fb7b0`（P73 + V05-01 合入后） |
| 恢复提交 | `42274b1674af` |
| 分支 | `p74-par-win-android-contract-docs` |
| 版本 | `0.4.0`；Android `versionName=0.4.0`、`versionCode=7`、包名 `com.medivhc.tuncake.demo` |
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
单次墙钟耗时 **13.840 s**。生成记录为
[`docs/acceptance-windows.md`](../acceptance-windows.md)。

| 检查 | 状态 | 证据 |
|---|---|---|
| W0 tools | PASS | `go1.23.1 linux/amd64`，`wines=no` |
| W1 platform-sources / cross-build / cross-vet | PASS | selected `open_windows.go` + `system_windows.go`，wintun linked；windows/amd64 build/vet ok |
| W2 test-compile | PASS | **24** 个 `windows/amd64` 测试二进制 |
| W3/W6 host-tests | PASS | host fake-ring + clock + contract tests（linux/amd64，含本轮恢复后的 V05-01/P73 契约） |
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
| 大小 | **4,574,057 B** |
| SHA-256 | `92f6b190500ec8cfd447172100e72277db13025d727ee30ebaa69440247bd989` |
| 条目 / 解压总量 | 113 条目；10,816,388 B |
| 关键成员 | `bin/tun-cake.exe` 6,849,536 B；`bin/tunbench.exe` 2,497,024 B |
| manifest | `commit=42274b1674af`、`go=go1.23.1`、`built_at_utc=2026-12-19T04:25:36Z` |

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
`NOT RUN`，A10 `BLOCKED`）；单次墙钟耗时 **96.828 s**。生成记录为
[`docs/acceptance-android.md`](../acceptance-android.md)。

| 检查 | 结果 | 证据 |
|---|---|---|
| A1 android-cross-build / cross-vet | PASS | `GOOS=android GOARCH=arm64` build/vet 通过 |
| A2 android-test-compile | PASS | 测试编译通过（含 `tests/integration`） |
| A5 android-aar | PASS（打包） | 脚本当次测得 4,393,721 B；同轮落盘 AAR 4,393,713 B；7 条目：`classes.jar` + arm64/x86_64 `libgojni.so` 等 |
| A8 android-emulator | PASS（模拟器） | `ci35` 安装 → start → tunnel → traffic → disconnect → stream loss → reconnect → traffic → rebuild → stop 全部 PASS |
| A9 android-performance/Doze | **NOT RUN** | 需要 arm64 真机、`taskset`/Perfetto 与 Doze 场景 |
| A10 android-real-device | **BLOCKED** | 没有 `ANDROID_SERIAL`/`--android-serial`；arm64 真机未执行 |

产物（同轮，未入库）：

| 产物 | 大小 | SHA-256 / 关键字段 |
|---|---|---|
| `android/app/libs/tuncake.aar` | 4,393,713 B（脚本当次测得 4,393,721 B，差异来自 gomobile 重建/归档元数据） | `1600e92c9d217f6a93e43dab37b9b41c03f188212b76ccef6c956d8737ba30e1`；7 条目，含 `arm64-v8a` + `x86_64` `libgojni.so`、`AndroidManifest.xml`、`classes.jar`、`R.txt`、`res/`、`proguard.txt` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,623,705 B | `3310e5afa2a094cf023c6a6f786325ff482efb7a9b2ce600ca84906e55aa18e4`；`versionCode=7`、`versionName=0.4.0`、包名 `com.medivhc.tuncake.demo`；`arm64-v8a` + `x86_64` |

模拟器关键路径（Google ATD x86_64 / Android 15 / SDK 35，`wipe=1`）：

```text
PASS start: started engine around fd=112
PASS tunnel: tunnel ready fd=112 rebuild=false reconnect=false running=true mtu=1500
PASS traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
PASS disconnect: disconnected engine running=true last_error=runner.run: read tun:android0: file already closed
PASS stream loss: sent=2000 send_errors=0 before_packets=1998 packets=1998 bytes=2049156 forwarded=false
PASS reconnect: reconnected engine around fd=117
PASS reconnect traffic: sent=2000 send_errors=0 before_packets=0 packets=1997 bytes=2049080 forwarded=true
PASS rebuild: rebuilt engine around fd=120
PASS stop: stopped engine running=false
e2e-android: PASS model=Google ATD built for x86_64 android=15 sdk=35 traffic_packets=1998 reconnect_traffic_packets=1997
```

A8 只覆盖 x86_64 模拟器；不覆盖 arm64 真机、厂商 ROM/内核差异、屏幕授权
弹窗和 Doze。模拟器 PASS 不升级为真机 PASS。

## 4. 与 P73 对比

P73 基线取自 [`p73-par-win-android-contract-bench.md`](p73-par-win-android-contract-bench.md)
（`e144388`，早于 V05-01 与 P73 合入）。

| 指标 | P73 | P74 | 差异 / 判断 |
|---|---|---|---|
| 基线 | `e144388` | `51fb7b0` + 恢复提交 `42274b1` | 含 V05-01 trace 配置面与 P73 验收记录；恢复被 P73 squash 覆盖的 V05-01 文档条目 |
| Windows zip | 4,551,689 B / 111 条目 | 4,574,057 B / 113 条目 | +22,368 B（+0.49%）；条目 +2 为随包新增的 P73 契约记录与 V05-01 验收记录；`tun-cake.exe` 6,846,976→6,849,536 B（+2,560 B，V05-01 flag 解析/配置代码），`tunbench.exe` 2,497,024 B 不变；其余为文档更新 |
| Windows 测试二进制 | 24 | 24 | 持平 |
| Windows 墙钟耗时 | 12.872 s | 13.840 s | +0.968 s（+7.5%），单次共享宿主观测，不作门禁 |
| Android AAR | 落盘 4,393,718 B / 脚本 4,393,685 B | 落盘 4,393,713 B / 脚本 4,393,721 B | -5 B（落盘）；重建/归档元数据波动，7 条目/双 ABI 不变 |
| Android APK | 8,623,713 B | 8,623,705 B | -8 B；`versionCode=7`、`0.4.0`、双 ABI 不变 |
| 首次 `traffic_packets` | 1998 | 1998 | 持平；`before_packets=0`、`send_errors=0`、`forwarded=true` |
| `reconnect_traffic_packets` | 1998 | 1997 | -1 包（bytes 2,049,156→2,049,080）；`send_errors=0`、`forwarded=true`，8 阶段全 PASS，单次探针计数波动，不构成回退 |
| Android fd 路径 | 112 → 114 → 120 | 112 → 117 → 120 | 代际重建正常，stop 后 `running=false`，无 fd 泄漏 |
| Android 墙钟耗时 | 96.666 s | 96.828 s | +0.162 s（+0.17%），单次共享宿主观测，不作门禁 |
| W7 / A9 / A10 | BLOCKED / NOT RUN / BLOCKED | BLOCKED / NOT RUN / BLOCKED | 未升级 |

判定：Windows 构建机/打包与 Android 模拟器关键路径均 PASS，无功能回退。
Windows zip 增量来自 V05-01 `tun-cake.exe` 代码增量与随包文档；APK/AAR
字节差来自重建元数据，不能宣称逐字节可复现。`reconnect_traffic_packets`
的 -1 与 fd 中间代际 114→117 是单次模拟器运行观测差异，所有阶段断言与
`send_errors=0`/`forwarded=true` 均保持通过。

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
- `tests/contract`：全部顶层 `--- PASS`，包含恢复后的
  `TestP73V0501TraceCacheConfigContract`、`TestP73PlatformContractsBenchContract`
  与新增 `TestP74ParWinAndroidContractDocs`。
- `make verify-version`：版本保持 `0.4.0`，Android `versionCode=7`、
  `versionName=0.4.0`。
- `docs/benchmarks.md` 新增 §28“P74 跨平台验收基线（含 V05-01 合并后复跑）”，
  记录 Windows/Android 单次墙钟、产物规模/条目、测试二进制与阶段计数；明确
  为验收基线观测而非吞吐基准，不替代 §26 的真实 TUN 数据面数字。
- 恢复 P73 合并时被覆盖的 V05-01 文档条目并同步 P73 契约的章节号断言（P73
  平台基线顺延为 `RELEASE` §3.31 / `ROADMAP` §1.41）。

## 6. 本轮结论与边界

- 在 `51fb7b0` + 恢复提交 `42274b1` 上复跑通过：Windows 构建机/打包冒烟
  `PASS_WITH_BLOCKED`（zip 4,574,057 B / 113 条目、24 个测试二进制、
  13.840 s）与 Android x86_64 模拟器 8 阶段 `PASS`（AAR 7 条目、APK
  8,623,705 B、双 ABI、`traffic_packets=1998`、96.828 s）。
- **W7 仍 `BLOCKED`、A9 仍 `NOT RUN`、A10 仍 `BLOCKED`**；构建机/模拟器
  PASS 不升级为目标机 PASS。
- 版本、Android `versionCode=7`、CLI 默认值、指标名和配置 schema 未变；
  P74 没有运行时改动，也未重跑真实 TUN/soak（数据面证据沿用 P71 与
  `docs/benchmarks.md` §26/§27）。
- 生成文档记录的是运行时分支与基线提交；原始 JSON 与日志在 `dist/`，
  不提交。
