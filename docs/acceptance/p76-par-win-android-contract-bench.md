# P76 Windows / Android 跨平台契约与基准基线（2026-12-19）

> 分支：`p76-par-win-android-contract-bench` · 基线：`origin/main` `ce25132`
> （P75 平台基线合入后）· 版本：`0.4.0`（未变更）· 固定用例：
> `TestP76ParWinAndroidContractBench`
> 关联：[P75 契约与基准基线](p75-par-win-android-contract-bench.md)、
> [P75 V05-03 trace export](p75-v05-03-trace-export.md)、
> [性能基准 §30](../benchmarks.md)、[覆盖台账](platform-coverage-ledger.md)、
> [已知问题](../known-issues.md)

P76 在 `ce25132` 上先恢复被 P75 squash 合并覆盖的 V05-03 文档条目（恢复
提交 `1e4d520`，见 §1），随后在干净工作区重跑 Windows 构建机/打包冒烟与
Android x86_64 模拟器 8 阶段关键路径，刷新生成验收记录，并把本轮可复现的
产物规模、条目数、测试二进制、阶段计数与单次墙钟耗时写入
[`docs/benchmarks.md`](../benchmarks.md) §30；新增
`TestP76ParWinAndroidContractBench` 固定本轮记录、基准口径与 V05-03 基线
恢复不变式。本轮只改验收记录、文档和契约测试，不改运行时、CLI 默认值、
指标名、配置 schema 或版本号。

**结论：Windows 构建机/打包与 Android x86_64 模拟器/产物无功能回归；
W7、A9、A10 状态不变。** 构建机/模拟器 PASS 不等于目标机 PASS，墙钟耗时
只是单次构建/模拟器运行观测，不是吞吐承诺。

## 1. 基线与 P75 合并后文档恢复

`origin/main` `ce25132` 的运行时包含 V05-03 的只读 `tun-cake trace export`
入口与测试，但 P75 平台基线的 squash 合并覆盖了 V05-03 在以下文档中的
条目：

- `CHANGELOG.md` 的 V05-03 条目；
- `docs/RELEASE.md` 的 V05-03 小节与 `docs/ROADMAP.md` 的 V05-03 小节；
- `docs/known-issues.md` 的 V05-03 复核段与顶部索引；
- `docs/acceptance/README.md` 的 V05-03 链接/看板/结果索引段。

因 V05-03 与 P75 平台基线同时占用 `RELEASE` 3.34 / `ROADMAP` 1.44，恢复时
按合入顺序保留既有条目并顺延冲突条目：

| 条目 | `docs/RELEASE.md` | `docs/ROADMAP.md` |
|---|---|---|
| P73 V05-01 trace cache configuration | §3.30 | §1.40 |
| P73 Windows/Android contract and benchmark baseline | §3.31 | §1.41 |
| P74 V05-02 trace cache observability | §3.32 | §1.42 |
| P74 Windows/Android contract and acceptance baseline | §3.33 | §1.43 |
| P75 V05-03 trace export | §3.34 | §1.44 |
| P75 Windows/Android contract and benchmark baseline | §3.35 | §1.45 |
| P76 Windows/Android contract and benchmark baseline | §3.36 | §1.46 |

恢复提交 `1e4d520746fe` 后 `TestP75V0503TraceExportContract`、
`TestP75ParWinAndroidContractBench` 与其余契约测试均通过；验收脚本在该干净
提交上执行（生成记录显示 `branch=p76-par-win-android-contract-bench`、
`commit=1e4d520746fe`、Android `dirty=false`）。

| 项 | 值 |
|---|---|
| `origin/main` | `ce25132`（P75 平台基线合入后） |
| 恢复提交 | `1e4d520746fe` |
| 分支 | `p76-par-win-android-contract-bench` |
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
单次墙钟耗时 **11.242 s**。生成记录为
[`docs/acceptance-windows.md`](../acceptance-windows.md)。

| 检查 | 状态 | 证据 |
|---|---|---|
| W0 tools | PASS | `go1.23.1 linux/amd64`，`wines=no` |
| W1 platform-sources / cross-build / cross-vet | PASS | selected `open_windows.go` + `system_windows.go`，wintun linked；windows/amd64 build/vet ok |
| W2 test-compile | PASS | **25** 个 `windows/amd64` 测试二进制 |
| W3/W6 host-tests | PASS | host fake-ring + clock + contract tests（linux/amd64，含恢复后的 V05-03/P75 契约） |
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
| 大小 | **4,655,909 B** |
| SHA-256 | `be3ee64bd16cb336cf66b5059479758e4078946a6bc7cf4b4eef8b4210ee779f` |
| 条目 / 解压总量 | 117 条目；11,037,467 B |
| 关键成员 | `bin/tun-cake.exe` 6,955,008 B；`bin/tunbench.exe` 2,497,024 B |
| manifest | `commit=1e4d520746fe`、`go=go1.23.1`、`built_at_utc=2026-12-19T08:29:23Z` |

相对 P75 运行时，`tun-cake.exe` 增加 84,480 B（V05-03 `trace export` 代码），
`tunbench.exe` 不变；随包新增两个验收记录条目为
`docs/acceptance/p75-v05-03-trace-export.md` 与
`docs/acceptance/p75-par-win-android-contract-bench.md`。W7 真机不可用，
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
`NOT RUN`，A10 `BLOCKED`）；单次墙钟耗时 **72.522 s**。生成记录为
[`docs/acceptance-android.md`](../acceptance-android.md)。

| 检查 | 状态 | 证据 |
|---|---|---|
| A1 android-cross-build / android-cross-vet | PASS | `GOOS=android GOARCH=arm64` build/vet ok |
| A2 android-test-compile | PASS | 测试编译通过（含 `tests/integration`） |
| A5 android-aar | PASS | 脚本当次测得 4,393,409 B / 7 条目；落盘 AAR 4,393,446 B |
| A8 android-emulator | PASS（模拟器） | `ci35` install → start → tunnel → traffic → disconnect → stream loss → reconnect → traffic → rebuild → stop 全部 PASS |
| A9 android-performance/Doze | **NOT RUN** | 需 arm64 真机、`taskset`/Perfetto 与 Doze 场景 |
| A10 android-real-device | **BLOCKED** | 无 `ANDROID_SERIAL`/`--android-serial`；arm64 真机未执行 |

| 产物 | 大小 | 关键字段 |
|---|---|---|
| `android/app/libs/tuncake.aar` | 4,393,446 B（落盘；脚本当次测得 4,393,409 B） | SHA-256 `02c3f997bd06f20a6b4f3c642933695cac9a5781bce7bd391131250ae6dd649b`；7 条目：`AndroidManifest.xml`、`proguard.txt`、`classes.jar`、`jni/arm64-v8a/libgojni.so`、`jni/x86_64/libgojni.so`、`R.txt`、`res/` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,623,497 B | SHA-256 `e6c06ba7dd53616998d803c4882590168287fc57bb8ae85fd69a11b4c685b766`；`versionCode=7`、`versionName=0.4.0`、包名 `com.medivhc.tuncake.demo`；`arm64-v8a` + `x86_64` |

模拟器阶段读数（同轮 `dist/android-emulator-report.md`）：

```text
start: around fd=110
tunnel: fd=110 rebuild=false reconnect=false running=true mtu=1500
traffic: sent=2000 send_errors=0 before_packets=0 packets=1718 bytes=1761316 forwarded=true
disconnect: disconnected engine running=true
stream loss: sent=2000 send_errors=0 before_packets=1718 packets=1718 bytes=1761316 forwarded=false
reconnect: around fd=117
reconnect traffic: sent=2000 send_errors=0 before_packets=0 packets=1957 bytes=2007008 forwarded=true
rebuild: around fd=120
stop: stopped engine running=false
e2e-android: PASS traffic_packets=1718 reconnect_traffic_packets=1957
```

首轮 `traffic_packets=1718` 与 stream-loss `before_packets=1718` 一致，
`send_errors=0`、`forwarded=true`、8 阶段全部 PASS；fd 路径为
110→117→120（start/reconnect/rebuild），stop 后 `running=false`。A8 只覆盖
x86_64 模拟器；不覆盖 arm64 真机、厂商 ROM/内核差异、屏幕授权弹窗和
Doze。模拟器 PASS 不升级为真机 PASS。

## 4. 与 P75 对比

P75 基线取自 [`p75-par-win-android-contract-bench.md`](p75-par-win-android-contract-bench.md)
（`2993d45` + 恢复提交 `b38242b`）。

| 指标 | P75 | P76 | 差异 / 判断 |
|---|---|---|---|
| 基线 | `2993d45` + 恢复 `b38242b` | `ce25132` + 恢复 `1e4d520` | 含 V05-03 trace export 与 P75 验收记录；恢复被 P75 squash 覆盖的 V05-03 文档条目 |
| Windows zip | 4,599,906 B / 115 条目 | 4,655,909 B / 117 条目 | +56,003 B（+1.22%）；条目 +2 为随包新增的 V05-03 与 P75 平台基线验收记录；`tun-cake.exe` 6,870,528→6,955,008 B（+84,480 B，V05-03 代码），`tunbench.exe` 2,497,024 B 不变；其余为文档更新 |
| Windows 测试二进制 | 24 | 25 | +1（新增 `internal/traceexport` 测试包）；单次共享宿主观测 |
| Windows 墙钟耗时 | 14.360 s | 11.242 s | -3.118 s（-21.71%），单次共享宿主观测，不作门禁 |
| Android AAR | 落盘 4,393,689 B / 脚本 4,393,768 B | 落盘 4,393,446 B / 脚本 4,393,409 B | 落盘 -243 B、脚本 -359 B；重建/归档元数据波动，7 条目/双 ABI 不变 |
| Android APK | 8,623,721 B | 8,623,497 B | -224 B；`versionCode=7`、`0.4.0`、双 ABI 不变 |
| 首次 `traffic_packets` | 561 | 1718 | 单次探针调度观测；stream-loss `before_packets=1718`，`send_errors=0`、`forwarded=true`，8 阶段全 PASS |
| `reconnect_traffic_packets` | 1998 | 1957 | -41 包（bytes 2,049,156→2,007,008）；`send_errors=0`、`forwarded=true` |
| Android fd 路径 | 110 → 110 → 119 | 110 → 117 → 120 | 重连与重建均分配新 fd；stop 后 `running=false`，无 fd 泄漏 |
| Android 墙钟耗时 | 113.277 s | 72.522 s | -40.755 s（-35.98%），单次共享宿主观测，不作门禁 |
| W7 / A9 / A10 | BLOCKED / NOT RUN / BLOCKED | BLOCKED / NOT RUN / BLOCKED | 未升级 |

判定：Windows 构建机/打包与 Android 模拟器关键路径均 PASS，无功能回退。
Windows zip 增量主要来自 V05-03 `tun-cake.exe` 代码增量与随包文档；APK/AAR
字节差来自重建元数据，不能宣称逐字节可复现。`traffic_packets=1718`、
`reconnect_traffic_packets=1957` 与 fd 分配是单次模拟器运行观测差异，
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

- `go list ./...`：29 个包；`go test -count=1 ./...` 26 个包 `ok`、3 个包
  无测试文件，全部通过。
- `tests/contract`：全部顶层 `--- PASS`，包含恢复后的
  `TestP75V0503TraceExportContract`、`TestP75ParWinAndroidContractBench` 与
  新增 `TestP76ParWinAndroidContractBench`。
- `make verify-version`：版本保持 `0.4.0`，Android `versionCode=7`、
  `versionName=0.4.0`。
- `docs/benchmarks.md` 新增 §30“P76 跨平台验收基线（含 V05-03 合并后复跑）”，
  记录 Windows/Android 单次墙钟、产物规模/条目、测试二进制与阶段计数；明确
  为验收基线观测而非吞吐基准，不替代 §26 的真实 TUN 数据面数字。
- 恢复 P75 合并时被覆盖的 V05-03 文档条目并同步 P75 平台基线的章节号
  断言（P75 平台基线顺延为 `RELEASE` §3.35 / `ROADMAP` §1.45）。

## 6. 本轮结论与边界

- 在 `ce25132` + 恢复提交 `1e4d520` 上复跑通过：Windows 构建机/打包冒烟
  `PASS_WITH_BLOCKED`（zip 4,655,909 B / 117 条目、25 个测试二进制、
  11.242 s）与 Android x86_64 模拟器 8 阶段 `PASS`（AAR 7 条目、APK
  8,623,497 B、双 ABI、`traffic_packets=1718`、
  `reconnect_traffic_packets=1957`、72.522 s）。
- **W7 仍 `BLOCKED`、A9 仍 `NOT RUN`、A10 仍 `BLOCKED`**；构建机/模拟器
  PASS 不升级为目标机 PASS。
- 版本、Android `versionCode=7`、CLI 默认值、指标名和配置 schema 未变；
  P76 没有运行时改动，也未重跑真实 TUN/soak（数据面证据沿用 P71 与
  `docs/benchmarks.md` §26/§27/§28/§29）。
- 生成文档记录的是运行时分支与基线提交；原始 JSON 与日志在 `dist/`，
  不提交。
