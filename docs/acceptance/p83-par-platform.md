# P83 Windows / Android 跨平台验收、契约与文档刷新（2026-12-19）

> 分支：`p83-par-platform` · 基线：`origin/main` `e38ebc3`（P82 平台 squash 合入后）
> · 重排提交：`17f0a45`（恢复被 P82 平台 squash 覆盖的 V05 文档/索引并统一规范编号）· 版本：`0.5.0`（`versionName=0.5.0`、`versionCode=8`，未变更）· 固定用例：`TestP83ParPlatformContract`
> (`tests/contract/p83_par_platform_contract_test.go`)
> 关联：[P82 平台验收与契约刷新](p82-par-platform.md)、
> [P82 V05-08 证据聚合与闭环报告](p82-v05-08-evidence-aggregation.md)、
> [性能基准 §38](../benchmarks.md)、[V05 设计平台矩阵](../design/v05-m0.md)、
> [覆盖台账](platform-coverage-ledger.md)、[已知问题](../known-issues.md)

P83 在 `origin/main` `e38ebc3`（P82 平台 squash 合入后，P82 V05-08 证据
聚合 `62e036e` 已在主线）上先以重排提交 `17f0a45` 修复 P82 平台 squash
留下的文档冲突：恢复被覆盖/重复的 P82 证据聚合与平台章节、P79/P80/P81
记录与全部索引，并把 V05 编号统一为 P79 V05-07 `RELEASE` §3.41 /
`ROADMAP` §1.51、P79 平台 §3.42 / §1.52、P80 V05-08 工具 §3.43 / §1.53、
P80 平台 §3.44 / §1.54、P81 V05-08 采集 §3.45 / §1.55、P81 平台 §3.46 /
§1.56、P82 证据聚合 §3.47 / §1.57、P82 平台 §3.48 / §1.58 与 P83 平台
§3.49 / §1.59；随后在重排后的干净工作区（`commit=17f0a45d8d4a`、Android
`dirty=false`）重跑 Windows 构建机/打包冒烟与 Android x86_64 模拟器 8 阶段
关键路径（清空 `android/app/build` 后重建），把本轮单次墙钟、产物规模/条目、
测试二进制与阶段计数写入 [`docs/benchmarks.md`](../benchmarks.md) §38；
同时复核 [`docs/design/v05-m0.md`](../design/v05-m0.md) §5/§6 平台矩阵，补齐
P82 `report` 聚合报告的固定状态边界、host-only §33–§38 观测口径与仍未关闭
的 V05-08 目标机证据轨道。本轮只改验收记录、文档、平台矩阵说明与契约测试，
不改运行时、CLI 默认值、指标名、配置 schema 或版本号。

**结论：Windows 构建机/打包与 Android x86_64 模拟器/产物在 0.5.0 上无
功能回归；W7、A9、A10 状态不变。** 构建机/模拟器 PASS 不等于目标机 PASS，
墙钟耗时只是单次构建/模拟器运行观测，不是吞吐承诺。

## 1. 基线与范围

| 项 | 值 |
|---|---|
| `origin/main` | `e38ebc3`（P82 平台 squash 合入后；P82 V05-08 证据聚合 `62e036e` 已在主线） |
| 重排提交 | `17f0a45`（恢复被 P82 平台 squash 覆盖的 P82 证据聚合/平台记录、P79/P80/P81 记录与索引；统一编号：P79 V05-07 §3.41/§1.51、P79 平台 §3.42/§1.52、P80 V05-08 §3.43/§1.53、P80 平台 §3.44/§1.54、P81 采集 §3.45/§1.55、P81 平台 §3.46/§1.56、P82 证据聚合 §3.47/§1.57、P82 平台 §3.48/§1.58） |
| 本轮分支 | `p83-par-platform`（从 `origin/main` `e38ebc3` 创建；验收在干净工作区执行；验收记录显示 `commit=17f0a45d8d4a`、Android `dirty=false`） |
| 版本 | `0.5.0`；Android `versionName=0.5.0`、`versionCode=8`、包名 `com.medivhc.tuncake.demo` |
| Go | `go1.23.1 linux/amd64` |
| 宿主 | Linux 5.15.0-139-generic x86_64 |
| JDK | OpenJDK 17.0.15 |
| Android SDK / NDK | build-tools 34.0.0/35.0.0；NDK 29.0.14206865 |
| 模拟器 | `ci35`（Google ATD x86_64 / Android 15 / SDK 35），1 GiB data image，`wipe=1`，`/dev/kvm` 可用 |
| 缺失 | Windows 10/11 主机、Wine、`wintun.dll`、管理员权限、arm64 真机/AVD |

`e38ebc3` 的 P82 平台 squash 合并重复了 P82 证据聚合/平台章节，并覆盖了
若干 V05 文档/索引条目（`CHANGELOG`、`RELEASE`、`ROADMAP`、known-issues、
验收/契约索引与 `docs/design/v05-m0.md` §5/§6 注记）。本轮先以 `17f0a45`
恢复文档、记录与规范编号并让既有契约测试通过，再执行验收；验收工作区干净，
`docs/acceptance-windows.md` / `docs/acceptance-android.md` 显示
`branch=p83-par-platform`、`commit=17f0a45d8d4a`、版本 `0.5.0`、
Android `dirty=false`。

## 2. Windows 构建机与打包

入口：

```bash
scripts/acceptance-windows.sh
```

结果：`PASS_WITH_BLOCKED`（W0–W6/W8 PASS，W7 `BLOCKED`，Wine `SKIP`）；
单次墙钟耗时 **14.18 s**。生成记录为
[`docs/acceptance-windows.md`](../acceptance-windows.md)。

| 检查 | 状态 | 证据 |
|---|---|---|
| W0 tools | PASS | `go1.23.1 linux/amd64`，`wines=no` |
| W1 platform-sources / cross-build / cross-vet | PASS | selected `open_windows.go` + `system_windows.go`，wintun linked；`windows/amd64` build/vet ok（含恢复后的 V05 文档与规范编号） |
| W2 test-compile | PASS | **25** 个 `windows/amd64` 测试二进制（与 P82 持平） |
| W3/W6 host-tests | PASS | host fake-ring + clock + contract tests（linux/amd64，含 P82 证据聚合与 P83 重排契约） |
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
| 大小 | **4,833,568 B** |
| SHA-256 | `a76ceccc7b154c6774328c2e41b11e52a1d32340f1256e29e8e2e848c0c7b281` |
| 条目 / 解压总量 | 134 条目；11,571,385 B |
| 关键成员 | `bin/tun-cake.exe` 7,046,656 B；`bin/tunbench.exe` 2,497,024 B |
| manifest | `commit=17f0a45d8d4a`、`go=go1.23.1`、`built_at_utc=2026-12-19T17:26:21Z` |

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
`NOT RUN`，A10 `BLOCKED`）；单次墙钟耗时 **68.92 s**（含清空后 AAR/APK
重建与 AVD 启动/清理）。生成记录为
[`docs/acceptance-android.md`](../acceptance-android.md)。

| 检查 | 状态 | 证据 |
|---|---|---|
| A1 android-cross-build / android-cross-vet | PASS | `GOOS=android GOARCH=arm64` build/vet ok |
| A2 android-test-compile | PASS | 测试编译通过（含 `tests/integration`） |
| A5 android-aar | PASS | 脚本当次测得 4,435,634 B / 7 条目；最终落盘 AAR 4,435,663 B |
| A8 android-emulator | PASS（模拟器） | `ci35` install → start → tunnel → traffic → disconnect → stream loss → reconnect → traffic → rebuild → stop 全部 PASS |
| A9 android-performance/Doze | **NOT RUN** | 需 arm64 真机、`taskset`/Perfetto 与 Doze 场景 |
| A10 android-real-device | **BLOCKED** | 无 `ANDROID_SERIAL`/`--android-serial`；arm64 真机未执行 |

| 产物 | 大小 | 关键字段 |
|---|---|---|
| `android/app/libs/tuncake.aar` | 4,435,663 B（最终落盘；A5 脚本当次测得 4,435,634 B） | SHA-256 `dd5120d606a4b4c4eafa8e5451c560ea1763cc0c244b3242dbb5a5c599b671cd`；7 条目：`AndroidManifest.xml`、`proguard.txt`、`classes.jar`、`jni/arm64-v8a/libgojni.so`、`jni/x86_64/libgojni.so`、`R.txt`、`res/` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,693,109 B | SHA-256 `da43ecbdba48b05045835c2b8adfb4f03461d191a69e8a6c48904e8abcb00c19`；`versionCode=8`、`versionName=0.5.0`、包名 `com.medivhc.tuncake.demo`；`arm64-v8a` + `x86_64` |

口径说明：A5 先构建一次 AAR 并由脚本记录字节数，A8 的模拟器入口会再构建
一次 AAR/APK，因此最终落盘 AAR 与 A5 当次报告值有元数据级差异，均保持
7 条目/双 ABI（KI-13 仍不能宣称逐字节可复现）。

模拟器阶段读数（同轮 `dist/android-emulator-report.md`）：

```text
start: around fd=110
tunnel: fd=110 rebuild=false reconnect=false running=true mtu=1500
traffic: sent=2000 send_errors=0 before_packets=5 packets=3991 bytes=4097960 forwarded=true
disconnect: disconnected engine running=true
stream loss: sent=2000 send_errors=0 before_packets=3991 packets=3991 bytes=4097960 forwarded=false
reconnect: around fd=117
reconnect traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
rebuild: around fd=119
stop: stopped engine running=false
e2e-android: PASS traffic_packets=3991 reconnect_traffic_packets=1998
```

首次 `traffic_packets=3991` 与 stream-loss `before_packets=3991` 一致；
stream-loss 阶段 `packets` 维持 3991、`forwarded=false`、`send_errors=0`
（流断开后无新包转发，脚本 8 阶段判定 PASS）；重连与重建流量
`send_errors=0`、`forwarded=true`。fd 路径为 110→117→119
（start/reconnect/rebuild 各自分配/记录；stop 后 `running=false`）。A8 只
覆盖 x86_64 模拟器；不覆盖 arm64 真机、厂商 ROM/内核差异、屏幕授权弹窗和
Doze。模拟器 PASS 不升级为真机 PASS。A9 仍 `NOT RUN`、A10 仍 `BLOCKED`。

## 4. V05 设计平台矩阵缺口复核

复核对象：[`docs/design/v05-m0.md`](../design/v05-m0.md) §5/§6“平台说明
（issue #10 / #11）”。P83 在 `e38ebc3`（P82 平台 squash 合入后）复核 V05
平台闭环轨道：P82 平台 squash 重复了 P82 证据聚合/平台章节并覆盖了部分
V05 文档/索引，P82 `report` 聚合报告的固定状态边界与 latest 验收基线 §38
尚未写入矩阵。发现并修正如下：

| 缺口 | P83 修正 |
|---|---|
| `e38ebc3` 重复 P82 `RELEASE`/`ROADMAP` 章节并覆盖 P79/P80/P81/P82 记录、schema/closure/known-issues/验收与契约索引、设计 §5/§6 注记 | 重排提交 `17f0a45` 恢复 `p82-v05-08-evidence-aggregation.md`、`p82-par-platform.md`、`p81-v05-08-evidence-capture.md` 等记录与全部索引；统一为 P79 V05-07 §3.41/§1.51、P79 平台 §3.42/§1.52、P80 V05-08 §3.43/§1.53、P80 平台 §3.44/§1.54、P81 采集 §3.45/§1.55、P81 平台 §3.46/§1.56、P82 证据聚合 §3.47/§1.57、P82 平台 §3.48/§1.58（P83 平台 §3.49/§1.59） |
| V05-08 `report` 聚合报告的边界未在平台矩阵中明确为“只聚合、不升级” | §5/§6 明确 `scripts/v05-platform-evidence.py report`（`scripts/v05-platform-evidence.sh report`）复用 `validate_bundle` 校验多个 `--bundle`/`--directory` bundle，输出 `tun-cake.v05-platform-evidence-report/v1` JSON/Markdown，只派生 `evidence_status`/`closure_ready`；`platform_status` 固定为 W7 `BLOCKED` / A9 `NOT RUN` / A10 `BLOCKED`，`upgrades_status=false`，默认拒绝 synthetic PASS，不自动回填矩阵/台账 |
| V05-08 采集/校验/报告工具与 AAR/CLI、`OpenFD`、fd CLOEXEC 的边界需保持 | 明确 `emit`/`validate`/`report` 与 e2e `-EvidenceJson`/`--evidence-json` 只是宿主/目标机脚本，不进入 AAR/APK，不打包 CLI/`trace export`/`--runtime`/聚合/golden，不改 `OpenFD`、fd CLOEXEC、session 重建或数据面；Linux GA，Windows/Wintun 与 Android VpnService preview |
| 验收基线容易被混为目标机性能/容量/Doze 证据 | 明确 `docs/benchmarks.md` §33（V05-06 trace host 基准）与 §34/§35/§36/§37/§38（平台验收基线观测）均为主机侧/模拟器单次观测，不是 Windows/Android 目标机吞吐、容量或 Doze 承诺，也不替代 §26 真实 TUN 数字 |
| V05-08 平台闭环轨道与 W7/A9/A10 状态未随本轮刷新 | 保留并更新 V05-08 缺口说明：Windows 真实 Wintun（W7）仍 `BLOCKED`、Android arm64 真机 A10 仍 `BLOCKED`、Doze/性能 A9 仍 `NOT RUN`；只有目标机原始日志通过 `validate` 并人工回填矩阵/台账才可升级；主机 `preflight`、`emit`、`report` 或构建机/模拟器 PASS 均不解除 |
| §5/§6 注记未覆盖 P83 重排/验收口径 | 保留 P82 证据聚合/平台矩阵注记并追加 P83 重排与平台矩阵复核注记，统一指向 §33–§38 与 §3.41–§3.49 / §1.51–§1.59 |

平台状态不变：W7 `BLOCKED`、A9 `NOT RUN`、A10 `BLOCKED`，KI-01…KI-14
保持原状；只有目标机原始日志可解除阻塞。V05-08 的 preflight/validator/
`emit`/`report` 工具已由 `TestP80V0508PlatformEvidenceContract`、
`TestP81V0508EvidenceCaptureContract` 与
`TestP82V0508EvidenceAggregationContract` 在 Linux 构建机固定；本轮未改
运行时，也未把构建机/模拟器证据升级为 Android 真机或 Windows Wintun 证据。

## 5. 与 P82 对比

P82 基线取自 [`p82-par-platform.md`](p82-par-platform.md)（`5970d31` +
重排提交 `ebfb4a2`，版本 `0.5.0` / `versionCode=8`；随后 P82 平台
`e38ebc3` 与 P82 V05-08 聚合 `62e036e` 合入）。

| 指标 | P82 | P83 | 差异 / 判断 |
|---|---|---|---|
| 基线 | `5970d31` + 重排 `ebfb4a2` | `e38ebc3` + 重排 `17f0a45` | 恢复被 P82 平台 squash 覆盖/重复的 V05 文档与索引并统一规范编号；版本仍 0.5.0 / versionCode=8 |
| Windows 版本 | 0.5.0 | 0.5.0 | 不变；`daemon-pe` 内嵌 0.5.0 |
| Windows zip | 4,815,060 B / 132 条目 | 4,833,568 B / 134 条目 | +18,508 B（+0.38%）；条目 +2（P83 记录/文档与索引随包）；`tun-cake.exe` 7,046,656 B 不变，`tunbench.exe` 2,497,024 B 不变 |
| Windows 解压总量 | 11,506,262 B | 11,571,385 B | +65,123 B（+0.57%）；文档恢复/更新增量 |
| Windows 测试二进制 | 25 | 25 | 持平 |
| Windows 墙钟耗时 | 12.910 s | 14.18 s | +1.270 s（+9.84%），单次共享宿主观测，不作门禁 |
| Android 版本 | 0.5.0 / versionCode=8 | 0.5.0 / versionCode=8 | 不变；APK `versionName=0.5.0`、`versionCode=8` |
| Android AAR | 落盘 4,435,624 B / 脚本 4,435,638 B | 落盘 4,435,663 B / 脚本 4,435,634 B | 落盘 +39 B / 脚本当次 -4 B（重建/归档元数据波动）；仍 7 条目/双 ABI，不能宣称逐字节可复现（KI-13） |
| Android APK | 8,693,085 B | 8,693,109 B | +24 B；重建后 SHA-256 变化，`versionCode=8`、`0.5.0`、双 ABI 不变 |
| 首次 `traffic_packets` | 1998 | 3991 | +1993（bytes 2,049,156→4,097,960，`before_packets=5`）；单次模拟器探针观测，8 阶段全 PASS |
| stream-loss `send_errors` | 0 | 0 | 持平；`before_packets=3991`、`packets=3991`、`forwarded=false`，8 阶段判定 PASS |
| `reconnect_traffic_packets` | 1998 | 1998 | 持平（bytes 2,049,156）；`send_errors=0`、`forwarded=true` |
| Android fd 路径 | 112 → 117 → 120 | 110 → 117 → 119 | 重连/重建分配新数值 fd；stop 后 `running=false`，按脚本无残留断言 |
| Android 墙钟耗时 | 230.350 s | 68.92 s | -161.430 s（-70.08%）；清空 `android/app/build` 在干净工作区（`dirty=false`）重建并含 AVD 启动/清理，单次共享宿主观测，不作门禁 |
| W7 / A9 / A10 | BLOCKED / NOT RUN / BLOCKED | BLOCKED / NOT RUN / BLOCKED | 未升级 |

判定：Windows 构建机/打包与 Android 模拟器关键路径在 0.5.0 上均 PASS，无
功能回退。Windows zip 增量来自恢复/更新的 V05 文档与 P83 记录随包；
APK/AAR 字节差来自重建/归档元数据，不能宣称逐字节可复现。
`traffic_packets`、fd 数值与单次墙钟是模拟器/宿主观测差异，所有阶段断言保持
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
  `TestP83ParPlatformContract`，并保留 `TestP82ParPlatformContract`、
  `TestP82V0508EvidenceAggregationContract`、
  `TestP81V0508EvidenceCaptureContract`、`TestP81ParPlatformContract`、
  `TestP80V0508PlatformEvidenceContract`、`TestP80ParPlatformContract`、
  `TestP79V0507DocsMigrationReleaseContract`、`TestP79ParPlatformContract`、
  `TestP78V0506PerformanceCapacityContract` 与 `TestP78ParPlatformContract`。
- `make verify-version`：版本保持 `0.5.0`，Android `versionCode=8`、
  `versionName=0.5.0`。
- `docs/benchmarks.md` 新增 §38“P83 跨平台验收基线”，记录 Windows/Android
  单次墙钟、产物规模/条目、测试二进制与阶段计数；明确为验收基线观测而非
  吞吐基准，不替代 §26 的真实 TUN 数据面数字或 §33 的 V05-06 host 基准。
- `docs/design/v05-m0.md` §5/§6 已按 §4 的缺口表刷新；W7/A9/A10 未升级。

## 7. 本轮结论与边界

- 在 `origin/main` `e38ebc3` + 重排提交 `17f0a45` 上复跑通过：Windows
  构建机/打包冒烟 `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、Wine
  `SKIP`，zip 4,833,568 B / 134 条目、25 个测试二进制、14.18 s）与
  Android x86_64 模拟器 8 阶段 `PASS`（AAR 7 条目、最终落盘 4,435,663 B /
  脚本 4,435,634 B、APK 8,693,109 B、双 ABI、`versionCode=8`、
  `traffic_packets=3991`、`reconnect_traffic_packets=1998`、fd
  110→117→119、68.92 s；A9 `NOT RUN`、A10 `BLOCKED`）。
- **W7 仍 `BLOCKED`、A9 仍 `NOT RUN`、A10 仍 `BLOCKED`**；构建机/模拟器
  PASS 不升级为目标机 PASS。
- 版本保持 `0.5.0`、Android `versionCode=8`，CLI 默认值、指标名和配置
  schema 未变；V05 文档/索引与编号已恢复统一，P83 没有运行时改动，也未
  重跑真实 TUN/soak（数据面证据沿用 P71 与 `docs/benchmarks.md` §26–§30，
  V05-06 host 基准沿用 §33）。
- 生成文档记录的是运行时分支与基线提交；原始 JSON 与日志在 `dist/`，
  不提交。验收记录不泄漏宿主用户目录路径。
