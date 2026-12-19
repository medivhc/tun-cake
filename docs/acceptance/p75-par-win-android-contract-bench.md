# P75 Windows / Android 跨平台契约与验收基线（2026-12-19）

> 分支：`p75-par-win-android-contract-bench` · 基线：`origin/main` `2993d45`
> （P74 跨平台验收与 V05-02 trace 缓存可观测合入后）· 版本：`0.4.0`
> （未变更）· 固定用例：`TestP75ParWinAndroidContractBench`
> 关联：[P74 契约与验收基线](p74-par-win-android-contract-docs.md)、
> [P74 V05-02 trace 缓存可观测](p74-v05-02-trace-cache-observability.md)、
> [性能基准 §29](../benchmarks.md)、[覆盖台账](platform-coverage-ledger.md)、
> [已知问题](../known-issues.md)

P75 在 `2993d45` 上先恢复被 P74 squash 合并覆盖的 V05-02 文档条目（恢复
提交 `b38242b`，见 §1），随后在干净工作区重跑 Windows 构建机/打包冒烟与
Android x86_64 模拟器 8 阶段关键路径，刷新生成验收记录，并把本轮可复现的
产物规模、条目数、测试二进制、阶段计数与单次墙钟耗时写入
[`docs/benchmarks.md`](../benchmarks.md) §29；新增
`TestP75ParWinAndroidContractBench` 固定本轮记录、基准口径与 V05-02 基线
恢复不变式。本轮只改验收记录、文档和契约测试，不改运行时、CLI 默认值、
指标名、配置 schema 或版本号。

**结论：Windows 构建机/打包与 Android x86_64 模拟器/产物无功能回归；
W7、A9、A10 状态不变。** 构建机/模拟器 PASS 不等于目标机 PASS，墙钟耗时
只是单次构建/模拟器运行观测，不是吞吐承诺。

## 1. 基线与 P74 合并后文档恢复

`origin/main` `2993d45` 的运行时包含 V05-02 的 trace 缓存可观测面，但
P74 squash 合并覆盖了 V05-02 在以下文档中的条目：

- `CHANGELOG.md` 的 V05-02 条目；
- `docs/RELEASE.md` 的 V05-02 小节与 `docs/ROADMAP.md` 的 V05-02 小节；
- `docs/known-issues.md` 的 V05-02 复核段与顶部索引；
- `docs/acceptance/README.md` 的 V05-02 链接/看板段；
- `tests/contract/README.md` 的 V05-02 契约测试索引行。

因 V05-02 与 P74 平台基线同时占用 `RELEASE` 3.32 / `ROADMAP` 1.42，恢复时
按合入顺序保留既有 P73/V05-01 编号并顺延冲突条目：

| 条目 | `docs/RELEASE.md` | `docs/ROADMAP.md` |
|---|---|---|
| P73 V05-01 trace cache configuration | §3.30 | §1.40 |
| P73 Windows/Android contract and benchmark baseline | §3.31 | §1.41 |
| P74 V05-02 trace cache observability | §3.32 | §1.42 |
| P74 Windows/Android contract and acceptance baseline | §3.33 | §1.43 |
| P75 V05-03 trace export | §3.34 | §1.44 |
| P75 Windows/Android contract and benchmark baseline | §3.35 | §1.45 |

恢复提交 `b38242b1730f` 后 `TestP73V0501TraceCacheConfigContract`、
`TestP73PlatformContractsBenchContract`、`TestP74V0502TraceCacheObservabilityContract`
与 `TestP74ParWinAndroidContractDocs` 均通过；验收脚本在该干净提交上执行
（生成记录显示 `branch=p75-par-win-android-contract-bench`、
`commit=b38242b1730f`、Android `dirty=false`）。

| 项 | 值 |
|---|---|
| `origin/main` | `2993d45`（V05-02 与 P74 合入后） |
| 恢复提交 | `b38242b1730f` |
| 分支 | `p75-par-win-android-contract-bench` |
| 版本 | `0.4.0`；Android `versionName=0.4.0`、`versionCode=7`、包名 `com.medivhc.tuncake.demo` |
| Go | `go1.23.1 linux/amd64` |
| 宿主 | Linux 5.15.0-139-generic x86_64 |
| JDK | OpenJDK 17.0.20.1 |
| Android SDK / NDK | build-tools 34.0.0/35.0.0；NDK 29.0.14206865 |
| 模拟器 | `ci35`（Google ATD x86_64 / Android 15 / SDK 35），1 GiB data image，`wipe=1`，`/dev/kvm` 可用 |
| 缺失 | Windows 10/11 主机、Wine、`wintun.dll`、管理员权限、arm64 真机/AVD |

## 2. Windows 构建机与打包

入口：

```bash
scripts/acceptance-windows.sh
```

结果：`PASS_WITH_BLOCKED`（W0–W6/W8 PASS，W7 `BLOCKED`，Wine `SKIP`）；
单次墙钟耗时 **14.360 s**。生成记录为
[`docs/acceptance-windows.md`](../acceptance-windows.md)。

| 检查 | 状态 | 证据 |
|---|---|---|
| W0 tools | PASS | `go1.23.1 linux/amd64`，`wines=no` |
| W1 platform-sources / cross-build / cross-vet | PASS | selected `open_windows.go` + `system_windows.go`，wintun linked；windows/amd64 build/vet ok |
| W2 test-compile | PASS | **24** 个 `windows/amd64` 测试二进制 |
| W3/W6 host-tests | PASS | host fake-ring + clock + contract tests（linux/amd64，含恢复后的 V05-02/P74 契约） |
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
| 大小 | **4,599,906 B** |
| SHA-256 | `544d00a953410c348f7a8bf22f53f663f93b8c48b4429b14b79ac0e17f13b902` |
| 条目 / 解压总量 | 115 条目；10,894,598 B |
| 关键成员 | `bin/tun-cake.exe` 6,870,528 B；`bin/tunbench.exe` 2,497,024 B |
| manifest | `commit=b38242b1730f`、`go=go1.23.1`、`built_at_utc=2026-12-19T05:19:05Z` |

新增的两个随包条目为 `docs/acceptance/p74-par-win-android-contract-docs.md`
与 `docs/acceptance/p74-v05-02-trace-cache-observability.md`。W7 真机不可用，
本轮没有伪造 `e2e-windows.ps1` 日志；状态保持 `BLOCKED`。构建机 PASS 只
说明交叉编译、测试编译、PE、zip 和主机侧 fake-ring 可复现。

## 3. Android 构建、产物与模拟器 8 阶段

入口（干净工作区执行）：

```bash
SMOKE_ANDROID_TARGETS=android/arm64,android/amd64 \
ANDROID_EMULATOR_DATA_IMAGE=/tmp/opencode/p65-avd-data.img \
ANDROID_EMULATOR_PARTITION_MB=1024 \
scripts/acceptance-android.sh --emulator
```

结果：`PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 模拟器 8 阶段 PASS，A9
`NOT RUN`，A10 `BLOCKED`）；单次墙钟耗时 **113.277 s**。生成记录为
[`docs/acceptance-android.md`](../acceptance-android.md)。

| 检查 | 结果 | 证据 |
|---|---|---|
| A1 android-cross-build / cross-vet | PASS | `GOOS=android GOARCH=arm64` build/vet 通过 |
| A2 android-test-compile | PASS | 测试编译通过（含 `tests/integration`） |
| A5 android-aar | PASS（打包） | 脚本当次测得 4,393,768 B；同轮落盘 AAR 4,393,689 B；7 条目：`classes.jar` + arm64/x86_64 `libgojni.so` 等 |
| A8 android-emulator | PASS（模拟器） | `ci35` 安装 → start → tunnel → traffic → disconnect → stream loss → reconnect → traffic → rebuild → stop 全部 PASS |
| A9 android-performance/Doze | **NOT RUN** | 需要 arm64 真机、`taskset`/Perfetto 与 Doze 场景 |
| A10 android-real-device | **BLOCKED** | 没有 `ANDROID_SERIAL`/`--android-serial`；arm64 真机未执行 |

产物（同轮，未入库）：

| 产物 | 大小 | SHA-256 / 关键字段 |
|---|---|---|
| `android/app/libs/tuncake.aar` | 4,393,689 B（脚本当次测得 4,393,768 B，差异来自 gomobile 重建/归档元数据） | `0a37a490e2a5efbd94c1240c3bf8cded33ffd434cb41b76a0e48f868be79bce1`；7 条目，含 `arm64-v8a` + `x86_64` `libgojni.so`、`AndroidManifest.xml`、`classes.jar`、`R.txt`、`res/`、`proguard.txt` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,623,721 B | `b634bccd2273908967045f28b0992422a4aeaddb3c86678dd71d9aed430e5c3e`；`versionCode=7`、`versionName=0.4.0`、包名 `com.medivhc.tuncake.demo`；`arm64-v8a` + `x86_64` |

模拟器关键路径（Google ATD x86_64 / Android 15 / SDK 35，`wipe=1`）：

```text
PASS start: started engine around fd=110
PASS tunnel: tunnel ready fd=110 rebuild=false reconnect=false running=true mtu=1500
PASS traffic: sent=2000 send_errors=0 before_packets=0 packets=561 bytes=571920 forwarded=true
PASS disconnect: disconnected engine running=true last_error=runner.run: read tun:android0: file already closed
PASS stream loss: sent=2000 send_errors=0 before_packets=1953 packets=1953 bytes=2002896 forwarded=false
PASS reconnect: reconnected engine around fd=110
PASS reconnect traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
PASS rebuild: rebuilt engine around fd=119
PASS stop: stopped engine running=false
e2e-android: PASS model=Google ATD built for x86_64 android=15 sdk=35 traffic_packets=561 reconnect_traffic_packets=1998
```

首轮 `traffic_packets=561` 是单次模拟器调度观测：探针快照读取时引擎已转发
561 包，而在紧接着的 stream-loss 步骤 `before_packets=1953`，说明其余包随后
被转发；`send_errors=0`、`forwarded=true`、8 阶段全部 PASS。该差值记入验收
基线观测而非性能结论。A8 只覆盖 x86_64 模拟器；不覆盖 arm64 真机、厂商
ROM/内核差异、屏幕授权弹窗和 Doze。模拟器 PASS 不升级为真机 PASS。

## 4. 与 P74 对比

P74 基线取自 [`p74-par-win-android-contract-docs.md`](p74-par-win-android-contract-docs.md)
（`51fb7b0` + 恢复提交 `42274b1`）。

| 指标 | P74 | P75 | 差异 / 判断 |
|---|---|---|---|
| 基线 | `51fb7b0` + 恢复 `42274b1` | `2993d45` + 恢复 `b38242b` | 含 V05-02 trace 可观测与 P74 验收记录；恢复被 P74 squash 覆盖的 V05-02 文档条目 |
| Windows zip | 4,574,057 B / 113 条目 | 4,599,906 B / 115 条目 | +25,849 B（+0.57%）；条目 +2 为随包新增的 P74 平台记录与 V05-02 验收记录；`tun-cake.exe` 6,849,536→6,870,528 B（+20,992 B，V05-02 trace 可观测代码），`tunbench.exe` 2,497,024 B 不变；其余为文档更新 |
| Windows 测试二进制 | 24 | 24 | 持平 |
| Windows 墙钟耗时 | 13.840 s | 14.360 s | +0.520 s（+3.76%），单次共享宿主观测，不作门禁 |
| Android AAR | 落盘 4,393,713 B / 脚本 4,393,721 B | 落盘 4,393,689 B / 脚本 4,393,768 B | 落盘 -24 B；重建/归档元数据波动，7 条目/双 ABI 不变 |
| Android APK | 8,623,705 B | 8,623,721 B | +16 B；`versionCode=7`、`0.4.0`、双 ABI 不变 |
| 首次 `traffic_packets` | 1998 | 561 | 单次探针调度差值；stream-loss 步骤 `before_packets=1953`，`send_errors=0`、`forwarded=true`，8 阶段全 PASS |
| `reconnect_traffic_packets` | 1997 | 1998 | +1 包（bytes 2,049,080→2,049,156）；`send_errors=0`、`forwarded=true` |
| Android fd 路径 | 112 → 117 → 120 | 110 → 110 → 119 | 重连复用 fd 110、重建使用新 fd 119；stop 后 `running=false`，无 fd 泄漏 |
| Android 墙钟耗时 | 96.828 s | 113.277 s | +16.449 s（+16.99%），单次共享宿主观测，不作门禁 |
| W7 / A9 / A10 | BLOCKED / NOT RUN / BLOCKED | BLOCKED / NOT RUN / BLOCKED | 未升级 |

判定：Windows 构建机/打包与 Android 模拟器关键路径均 PASS，无功能回退。
Windows zip 增量来自 V05-02 `tun-cake.exe` 代码增量与随包文档；APK/AAR
字节差来自重建元数据，不能宣称逐字节可复现。`traffic_packets=561`、
`reconnect_traffic_packets=1998` 与 fd 复用/重建是单次模拟器运行观测差异，
所有阶段断言与 `send_errors=0`/`forwarded=true` 均保持通过。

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
  `TestP73V0501TraceCacheConfigContract`、`TestP73PlatformContractsBenchContract`、
  `TestP74V0502TraceCacheObservabilityContract`、`TestP74ParWinAndroidContractDocs`
  与新增 `TestP75ParWinAndroidContractBench`。
- `make verify-version`：版本保持 `0.4.0`，Android `versionCode=7`、
  `versionName=0.4.0`。
- `docs/benchmarks.md` 新增 §29“P75 跨平台验收基线（含 V05-02 合并后复跑）”，
  记录 Windows/Android 单次墙钟、产物规模/条目、测试二进制与阶段计数；明确
  为验收基线观测而非吞吐基准，不替代 §26 的真实 TUN 数据面数字。
- 恢复 P74 合并时被覆盖的 V05-02 文档条目并同步 P74 契约的章节号断言（P74
  平台基线顺延为 `RELEASE` §3.33 / `ROADMAP` §1.43）。

## 6. 本轮结论与边界

- 在 `2993d45` + 恢复提交 `b38242b` 上复跑通过：Windows 构建机/打包冒烟
  `PASS_WITH_BLOCKED`（zip 4,599,906 B / 115 条目、24 个测试二进制、
  14.360 s）与 Android x86_64 模拟器 8 阶段 `PASS`（AAR 7 条目、APK
  8,623,721 B、双 ABI、`traffic_packets=561`、
  `reconnect_traffic_packets=1998`、113.277 s）。
- **W7 仍 `BLOCKED`、A9 仍 `NOT RUN`、A10 仍 `BLOCKED`**；构建机/模拟器
  PASS 不升级为目标机 PASS。
- 版本、Android `versionCode=7`、CLI 默认值、指标名和配置 schema 未变；
  P75 没有运行时改动，也未重跑真实 TUN/soak（数据面证据沿用 P71 与
  `docs/benchmarks.md` §26/§27/§28）。
- 生成文档记录的是运行时分支与基线提交；原始 JSON 与日志在 `dist/`，
  不提交。
