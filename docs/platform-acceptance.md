# 平台验收报告（P45 / P55 / P56 / P65 / 深化-11 / P70 · Windows / Android）

> 日期：2026-12-14 · P70 收尾于 `p70-platform-closure`（基线 `d09da8e`）；
> 覆盖复核于 `tc-next-platform`（基线 `d3abb86`；深化-11 复跑于 `cd1cf6e`；
> P65 复跑于 `6b02bff`；P56 收敛于 `p56-platform-closure`；P55 复核于
> `p55-release-prep`；P45 报告于 `p45-platform-acceptance`）· 历史基线
> `59fa63c`（0.3.0）；P45 基线 `ccf7fcf`
> 关联：[Issue #10 W-30 Windows/wintun](https://github.com/medivhc/tun-cake/issues/10)、
> [Issue #11 W-31 Android VpnService fd](https://github.com/medivhc/tun-cake/issues/11)
> 闭环判据：[platform-closure.md](platform-closure.md)
> 冒烟矩阵：[platform-smoke-matrix.md](platform-smoke-matrix.md)
> 上游清单：[platform-smoke.md](platform-smoke.md)（接入冒烟）、
> [platform-install-smoke.md](platform-install-smoke.md)（安装/升级冒烟）
> 0.4.0 发布门禁：[release-checklist.md](release-checklist.md)
> 验收步骤与 Evidence 模板：[acceptance/platform-acceptance.md](acceptance/platform-acceptance.md)

本页是 P45 的平台验收汇总：把 Windows/wintun 与 Android/VpnService 的每个检查项、
本轮状态和可复现证据收在一页。判定口径沿用
[platform-smoke.md §1](platform-smoke.md)：**构建机、CI、交叉编译或打包 PASS
都不等于目标机 PASS**。真实适配器转发、真机授权、Doze 和省电基线只有在目标
设备上执行后才升级为 `PASS`。

## 1. 结论

| 平台 | 构建机 / 产物 | 目标机 | 结论 |
|---|---|---|---|
| Windows amd64 | build/vet、测试编译、PE 检查、zip 打包 **PASS（P65 / 深化-11 复跑）** | 真实 Wintun 转发 **BLOCKED** | 安装包可交付；数据面待在 Windows 10/11 主机上执行 |
| Android arm64 / x86_64 | build/vet、测试编译、AAR/APK **PASS（P65 / 深化-11 复跑）** | 模拟器 **PASS（P65 / 深化-11 重跑）**；arm64 真机 **BLOCKED** | AAR/APK 可交付；x86_64 数据面已复跑，真机仍待目标设备 |

本轮没有把任何 `BLOCKED` / `NOT RUN` 项写成 `PASS`。P47 在磁盘受限的构建机上
用 1 GiB data image 实际复跑了 x86_64 模拟器关键路径，A8 升级为 `PASS`；A9/A10
仍保持 `NOT RUN` / `BLOCKED`，见 §4.2。P65 在 P64 合入后的 `6b02bff` 上再次
复跑 Windows 冒烟与同一 AVD 的 8 阶段 E2E，A8 仍为 `PASS（模拟器）`，
`traffic_packets=3196`、`reconnect_traffic_packets=1998`；W7/A9/A10 未升级。

深化-11 在 P67 合入后的 `cd1cf6e` 上再次复跑同一套 Windows/Android 冒烟：
Windows 构建机仍为 `PASS_WITH_BLOCKED`（W7 BLOCKED、Wine SKIP），Android
A8 在 Google ATD x86_64 / Android 15 / SDK 35 上再次 8 阶段 PASS
（`traffic_packets=1998`、`reconnect_traffic_packets=1998`），A10 仍为
`BLOCKED`；同轮 TUN `acceptance` 与 quick soak 通过，记录见
[`acceptance/deepen-11-platform-release.md`](acceptance/deepen-11-platform-release.md)。

`tc-next-platform` 在 `d3abb86` 上做覆盖复核：Windows 构建机/打包仍为
`PASS_WITH_BLOCKED`（W7 BLOCKED、Wine SKIP）；Android x86_64 模拟器 8 阶段
再次 PASS（`traffic_packets=1998`、`reconnect_traffic_packets=3992`），
AAR/APK 双 ABI 重建（AAR 4,393,777 B、APK 12,576,385 B、`versionCode=7`）。
新增 [`acceptance/platform-coverage-ledger.md`](acceptance/platform-coverage-ledger.md)
逐行台账；W7/A9/A10 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`。记录见
[`acceptance/tc-next-platform.md`](acceptance/tc-next-platform.md)。

P70 在 P69 合入后的 `d09da8e` 上复跑平台与数据面门禁：Windows 构建机/打包仍为
`PASS_WITH_BLOCKED`（W7 BLOCKED、Wine SKIP，zip 4,225,500 B）；Android
x86_64 模拟器 8 阶段再次 PASS（`traffic_packets=1998`、
`reconnect_traffic_packets=1998`），AAR 4,393,360 B / APK 8,623,457 B；
真实 TUN `shape`/`rtt`/`ecn`/`buffer` 与 600 s quick soak 通过。GitHub
issue #10/#11 已于 2026-12-12 关闭（`completed`），但 A9/A10 与 W7 的
目标机状态没有变化。记录见
[`acceptance/p70-platform-closure.md`](acceptance/p70-platform-closure.md)。

P55 复核 issue #10/#11 的当前状态，并把可执行入口收敛到
`scripts/smoke-platforms.sh`：Windows 构建机检查（W1–W6/W8）、Android
`arm64` build/vet/test 编译与 AAR 检查可一条命令复跑，报告写入
`dist/platform-smoke-report.{md,json}`。本轮 W7、A10 仍为 `BLOCKED`，A8 继续
引用 P47 的模拟器 PASS（P55 未重启 AVD），A9 仍为 `NOT RUN`。上述状态与
[`release-checklist.md`](release-checklist.md) 的 0.4.0 门禁一致。

P56 不升级任何设备项，只把闭环条件写成可执行清单：
[`platform-closure.md`](platform-closure.md) 明确 D1–D8 的 Definition of Done，
[`platform-smoke-matrix.md`](platform-smoke-matrix.md) 固定 19 项状态与入口，
`scripts/verify-release-artifacts.sh` 独立复核发布包（含 legacy 1.x）。W7、
A9、A10 仍为 `BLOCKED` / `NOT RUN` / `BLOCKED`；构建机与模拟器 PASS 不被
写成真机 PASS。

## 2. 验收总表

| ID | 平台 | 检查项 | 状态 | 证据 |
|---|---|---|---|---|
| W1 | Windows | `windows/amd64` 全量 build / vet，且选中 Wintun 源文件 | PASS（交叉编译） | `smoke-windows-build.sh` 的 `platform-sources` + `cross-build` + `cross-vet` |
| W2 | Windows | Windows 测试二进制编译 | PASS（交叉编译） | `test-compile` 编译出 23 个 `windows/amd64` 测试二进制 |
| W3 | Windows | Windows 原生测试执行 | PASS（主机）+ SKIP（Wine） | `host-tests` 以 `GOHOSTOS/GOHOSTARCH` 跑主机侧 fake-ring/clock/contract；Wine 缺失记为 SKIP；原生执行由 CI `windows-latest` 承担 |
| W4 | Windows | `tun-cake.exe` / `tunbench.exe` PE 头与版本 | PASS（打包） | `daemon-pe` + `tunbench-pe`：两个 PE32+ amd64，daemon 嵌入版本 `0.3.0` |
| W5 | Windows | 发布 zip 布局与 SHA-256 | PASS（打包） | `package` + `package-zip` + `artifacts`；zip 的摘要与校验方式见 §3.1 |
| W6 | Windows | Wintun 依赖 pin + fake-ring 数据路径 | PASS（主机） | `wintun-module` 校验 `go.mod`/`go.sum` pin；`host-tests` 跑 `internal/tunio` 读写/边界/突发用例 |
| W7 | Windows | 真实 Wintun 适配器包转发 | BLOCKED | 无 Windows 主机、`wintun.dll`、管理员权限；需执行 `scripts/e2e-windows.ps1` |
| W8 | Windows | Windows 文档与 PowerShell 操作脚本 | PASS | `windows-scripts` 校验 `smoke-windows.ps1`/`e2e-windows.ps1` 参数与指标断言；zip 内含 `WINDOWS.txt` |
| A1 | Android | `android/arm64` 全量 build / vet | PASS（交叉编译） | `GOOS=android GOARCH=arm64` build/vet |
| A2 | Android | Android 测试二进制编译 | PASS（交叉编译） | `go test -exec=true`：24 包编译通过 |
| A3 | Android | 主机侧 fd → engine → fd 关键路径 | PASS（主机） | `TestServiceCriticalPath`、`TestAndroidFDEngineSmoke`、`TestOpenFD*` |
| A4 | Android | 断流 / 重连 / fd 代际重建 | PASS（主机） | `TestReconnectAfterStreamLoss`、`TestDisconnectReconnectLifecycle`、`TestEngineForwardsAcrossRebuild` |
| A5 | Android | AAR 产物（gomobile，arm64 + amd64） | PASS（打包） | 见 §4.1：发布用 arm64 AAR 与模拟器用双 ABI AAR 均重建成功 |
| A6 | Android | demo APK 构建（通用 ABI） | PASS（打包） | 见 §4.1：`versionName=0.4.0`、`versionCode=7`、`arm64-v8a` + `x86_64` |
| A7 | Android | 契约测试（平台矩阵 / OpenFD / E2E 资产） | PASS（主机） | `go test ./tests/contract` 全部通过 |
| A8 | Android | x86_64 模拟器 VpnService 关键路径 | PASS（模拟器） | P70 在 `d09da8e` 上重跑 `ci35`：8 阶段 PASS，`traffic_packets=1998`、`reconnect_traffic_packets=1998`；`tc-next-platform` 为 1998/3992，P65 为 3196/1998；见 §4.2 |
| A9 | Android | 单核 pps / Doze 省电基线 | NOT RUN | 需要 arm64 真机、`taskset` / Perfetto 与 Doze 场景；口径见 `PLATFORMS.md` §6 |
| A10 | Android | arm64 真机授权与隧道转发 | BLOCKED | 需要 arm64 设备或 arm64 AVD；`adb devices` 当前没有可用设备 |
| A11 | Android | Android 文档与真机脚本 | PASS | `docs/PLATFORMS.md` §2–8、`acceptance/android-e2e.md`、`scripts/e2e-android.sh`、`scripts/e2e-android-emulator.sh` |

## 3. Windows / wintun 明细

### 3.1 本轮可自动执行项

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  SMOKE_REPORT=dist/windows-smoke-report.md \
  SMOKE_JSON=dist/windows-smoke-report.json \
  scripts/smoke-windows-build.sh
```

P45 在 Linux 构建机上复跑该脚本，结果为 `PASS (with 1 warning/blocked item(s))`：

| 检查 | 结果 | 证据 |
|---|---|---|
| `platform-sources` | PASS | 选中 `open_windows.go` + `system_windows.go`，链接 `golang.zx2c4.com/wintun` |
| `wintun-module` | PASS | `golang.zx2c4.com/wintun v0.0.0-20211104114900-415007cec224` 已 pin；DLL 由操作者提供 |
| `cross-build` / `cross-vet` | PASS | `go build ./...` / `go vet ./...`（`windows/amd64`） |
| `test-compile` | PASS | 23 个 Windows 测试二进制 |
| `host-tests` | PASS | 主机侧 fake-ring + clock + contract，`host=linux/amd64` |
| `daemon-pe` / `tunbench-pe` | PASS | 两个 PE32+ amd64，daemon 嵌入 `0.3.0` |
| `windows-scripts` | PASS | PowerShell 参数、断言和 `tun_cake_packets_total` 均存在 |
| `package` / `package-zip` / `artifacts` | PASS | zip 布局、`SHA256SUMS`、`release-manifest.txt` 校验通过；不捆绑 `wintun.dll` |
| `wine-tests` | SKIP | 本机无 Wine；原生测试仍由 CI `windows-latest` 执行 |
| `real-wintun` | BLOCKED | 需要 Windows 10/11 + 管理员 + 匹配的 `wintun.dll` |

产物（P45 本轮重建）：

| 文件 | 校验 |
|---|---|
| `tun-cake-0.3.0-windows-amd64.zip` | 发布目录的 `SHA256SUMS`；本报告位于 zip 的 `docs/` 内，编辑报告会改变归档，因此不在此处写死摘要 |
| `dist/windows-smoke-report.json` | 每个检查的 `status` / `detail`，便于机器读取 |

> 同一棵源码树连续两次运行 `scripts/release.sh` 会得到相同的归档摘要；跨运行
> 承诺的只是归档文件，`release-manifest.txt` 仍记录 `built_at_utc`。

### 3.2 目标机待执行项与解除条件

| 项 | 解除条件 | 执行入口 |
|---|---|---|
| W7 真实 Wintun 转发 | Windows 10/11、管理员 PowerShell、与架构匹配的 `wintun.dll` | `scripts/e2e-windows.ps1` |
| 安装 / 升级（W-I1–W-I8） | 目标 Windows 主机；升级项还需已安装 0.2.2 | [platform-install-smoke.md](platform-install-smoke.md) §3 |

## 4. Android / VpnService 明细

### 4.1 构建机证据

交叉编译与测试编译：

```bash
GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build ./...
GOOS=android GOARCH=arm64 CGO_ENABLED=0 go vet ./...
GOOS=android GOARCH=arm64 CGO_ENABLED=0 go test -exec=true -count=1 ./...
```

结果：build/vet PASS；24 个包通过 `-exec=true` 编译。主机侧关键路径：

```bash
go test -count=1 -run \
  'TestServiceCriticalPath|TestAndroidFDEngineSmoke|TestReconnectAfterStreamLoss|TestDisconnectReconnectLifecycle|TestEngineForwardsAcrossRebuild|TestOpenFD' \
  ./mobile/tuncake ./internal/tunio
```

结果：`ok github.com/medivhc/tun-cake/mobile/tuncake`、
`ok github.com/medivhc/tun-cake/internal/tunio`。

AAR（发布用单 ABI 与模拟器用双 ABI 都重新构建）：

```bash
ANDROID_HOME=/home/appen/android-sdk \
ANDROID_NDK_HOME=/home/appen/android-sdk/ndk/29.0.14206865 \
  scripts/build-android-aar.sh

# 模拟器/通用 ABI
ANDROID_HOME=/home/appen/android-sdk \
ANDROID_NDK_HOME=/home/appen/android-sdk/ndk/29.0.14206865 \
ANDROID_TARGETS=android/arm64,android/amd64 \
  scripts/build-android-aar.sh

(cd android && ./gradlew :app:assembleDebug --no-daemon)
```

| 产物 | 大小 | 内容 |
|---|---|---|
| `android/app/libs/tuncake.aar`（单 ABI） | 2,149,760 B | `classes.jar` + `jni/arm64-v8a/libgojni.so` |
| `tuncake.aar`（`ANDROID_TARGETS=android/arm64,android/amd64`） | 4,379,938 B | `classes.jar` + `jni/arm64-v8a` + `jni/x86_64/libgojni.so` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 12,441,465 B | `versionName=0.3.0`、`versionCode=6`、`arm64-v8a` + `x86_64` |

摘要（本轮实测）：

```text
45eeb815935180503ca248ff2b622868b0f82b83540301bf90ac6a3cfa9c682d  tuncake.aar (arm64)
7636c4d78489179530e33403fd0b9e1bef0edf92913801a44fc168b253493a99  tuncake.aar (arm64+amd64)
f1ed30685305c8737d6e72104de58ff3a54cbe2148c79af5dc12cca7d67e7c2b  app-debug.apk
```

`aapt2 dump badging` 确认：`package: name='com.medivhc.tuncake.demo'
versionCode='6' versionName='0.3.0'`、`native-code: 'arm64-v8a' 'x86_64'`。

> 双 ABI AAR 与 APK 由 P42 引入的同一条 `ANDROID_TARGETS` 命令重建；P45 只
> 重建并核对布局，未改变 Android 代码。单 ABI AAR 是 `scripts/release.sh`
> 发布的 `tun-cake-<version>-android-arm64.aar` 来源。debug APK 含两个 ABI，
> 尺寸随 AGP/AAR 内容变化，以本轮实测为准。

### 4.2 目标机 / 模拟器项

| 项 | 状态 | 说明 |
|---|---|---|
| A8 x86_64 模拟器关键路径 | PASS（模拟器） | `tc-next-platform` 在 Google ATD Android 15 / SDK 35 上重跑，用 1 GiB data image 绕过默认 7.4 GB userdata 需求，8 阶段全部 PASS，`traffic_packets=1998`、`reconnect_traffic_packets=3992`；P65 为 `3196` / `1998` |
| A9 单核 pps / Doze | NOT RUN | 需要 arm64 真机；`adb devices` 没有目标设备 |
| A10 arm64 真机授权与转发 | BLOCKED | 需要 arm64 设备或 arm64 AVD |
| 安装 / 升级（A-I1–A-I9） | PASS（打包）/ BLOCKED（真机） | AAR、APK 与 `adb install` 的输入已重建；授权弹窗、升级和回滚仍需目标设备，见 [platform-install-smoke.md](platform-install-smoke.md) §4 |

A8 的复跑命令：

```bash
# 默认 AVD：需要约 7.4 GiB 空闲磁盘
ANDROID_HOME=/home/appen/android-sdk \
ANDROID_NDK_HOME=/home/appen/android-sdk/ndk/29.0.14206865 \
  scripts/e2e-android-emulator.sh --report dist/android-emulator-report.md

# 小磁盘构建机（P47 实测）：1 GiB data image，磁盘下限自动降为 1524 MB
ANDROID_HOME=/home/appen/android-sdk \
ANDROID_NDK_HOME=/home/appen/android-sdk/ndk/29.0.14206865 \
  scripts/e2e-android-emulator.sh \
    --data-image /tmp/p47-userdata.img \
    --partition-size 1024 --sdcard-size 64 \
    --report dist/android-emulator-report.md
```

## 5. 本轮修复（P45 / P47）

### 5.1 发布产物不可复现

问题：同一棵源码树连续执行两次 `scripts/release.sh`，Windows zip 和 Linux
tarball 的 SHA-256 都不同。解包后文件内容一致，差异只来自 zip/tar 记录的文件
mtime（以及 zip 的 uid/gid extra field），与
[RELEASE.md](RELEASE.md) 里 “static, reproducible” 的描述不符。

修复（`scripts/release.sh`）：

- 固定 `TZ=UTC`，避免 zip 的 DOS 时间随构建机时区变化；
- 用 `SOURCE_DATE_EPOCH`（默认 `315532800`，即 zip epoch）统一 stamp 所有待打包
  文件的 mtime；
- Windows 使用 `zip -qrX`，去掉 uid/gid extra field；
- GNU tar 使用 `--sort=name --mtime=@$STAMP_EPOCH --owner=0 --group=0
  --numeric-owner`。

验证：

```bash
TARGETS="linux/amd64 windows/amd64" ANDROID=0 OUT=/tmp/r1 scripts/release.sh
TARGETS="linux/amd64 windows/amd64" ANDROID=0 OUT=/tmp/r2 scripts/release.sh
sha256sum /tmp/r1/*.tar.gz /tmp/r1/*.zip /tmp/r2/*.tar.gz /tmp/r2/*.zip
```

两次运行的两个归档摘要完全一致。契约测试
`TestReleaseArtifactsAreReproducible` 固定上述参数。

### 5.2 模拟器启动失败时无限等待

问题：`scripts/e2e-android-emulator.sh` 用 `adb wait-for-device` 等待设备。
当 emulator 因磁盘、KVM 或 AVD 配置直接退出时，`wait-for-device` 会永久阻塞，
`--boot-timeout` 完全失效，CI 只能等外层超时。

修复：改为在有界循环里轮询 `adb get-state`，同时检查 emulator 进程是否还活着；
超时或提前退出时打印 `EMU_LOG` 尾部并以非零退出。契约测试
`TestAndroidEmulatorBootIsBounded` 固定该行为。

验证：用一个立即失败的假 emulator 运行脚本，得到
`emulator exited before attaching; log: ...` 且退出码为 2，不再挂起。

### 5.3 小磁盘构建机无法启动默认 AVD（P47）

问题：AVD 默认的 `<temp>` userdata 需要约 7.4 GB，而本轮构建机只有约 3–4 GB
可用，P46 的 preflight 会按设计判定 `BLOCKED`。直接缩小 `config.ini` 的
`disk.dataPartition.size` 无效，emulator 启动时仍按 6 GiB 创建。

修复：`scripts/e2e-android-emulator.sh` 新增 `--data-image <path>`（及
`--partition-size`、`--sdcard-size`，对应 `ANDROID_EMULATOR_DATA_IMAGE` /
`ANDROID_EMULATOR_PARTITION_MB` / `ANDROID_EMULATOR_SDCARD_MB`）。指定 data
image 时脚本把 `-data`、`-partition-size`、`-sdcard` 传给 emulator，并把默认
磁盘下限自动降为 `partition + 500 MB`；显式 `--min-free-mb` 仍优先。契约测试
`TestAndroidEmulatorPreflightFailsFast` 固定这些选项。

P47 第一次脚本内全新启动时，`VpnService.establish()` 之后的第一次重连流量探测
出现一次 `forwarded=false`；同一 AVD 复跑后恢复。为避免把短暂的接口/路由 settle
误判为回归，`scripts/e2e-android.sh` 对重连后的流量探测做最多 3 次、每次间隔
2 秒的有限重试，三次都失败仍然报错；`TestAndroidEmulatorE2EContract` 固定该行为。

验证：`ci35`（Google ATD x86_64 / Android 15 / SDK 35）用 1 GiB data image
全新安装，8 个阶段全部 PASS（`traffic_packets=3753`、
`reconnect_traffic_packets=1998`）。这只是构建机上的磁盘绕过，不改变默认
7.4 GB AVD 路径和 arm64 真机要求。

## 6. 复现命令

```bash
# 1. 主机侧全绿
gofmt -l .
go build ./...
go vet ./...
go test -count=1 ./...

# 2. Windows 冒烟（Linux 构建机）
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
  SMOKE_REPORT=dist/windows-smoke-report.md \
  SMOKE_JSON=dist/windows-smoke-report.json \
  scripts/smoke-windows-build.sh

# 3. Android 交叉编译与主机侧关键路径
GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build ./...
GOOS=android GOARCH=arm64 CGO_ENABLED=0 go vet ./...
GOOS=android GOARCH=arm64 CGO_ENABLED=0 go test -exec=true -count=1 ./...

# 4. 发布产物可复现
TARGETS="linux/amd64 windows/amd64" ANDROID=0 OUT=/tmp/release-a scripts/release.sh
TARGETS="linux/amd64 windows/amd64" ANDROID=0 OUT=/tmp/release-b scripts/release.sh
sha256sum /tmp/release-a/*.{tar.gz,zip} /tmp/release-b/*.{tar.gz,zip}
```

## 7. 剩余风险与解除条件

- **Windows 数据面未验证**：W7 与安装清单的 W-I5–W-I8 仍是 `BLOCKED`。交叉编译
  和 PE 检查只能证明“能构建、能打包”，不能证明 Wintun 适配器能创建、能转发。
- **Android 真机未验证**：A9/A10 与安装清单的 A-I4/A-I6–A-I8 仍是
  `NOT RUN` / `BLOCKED`。模拟器结果也不能替代 arm64 真机的授权、Doze 和
  升级/回滚。
- **默认 AVD 仍受磁盘限制**：默认 `<temp>` userdata 需要约 7.4 GiB。P47 已用
  `--data-image` / `--partition-size` / `--sdcard-size` 在约 4 GiB 空闲的构建机
  上完成模拟器复跑；没有 KVM 或磁盘更小的环境仍可能 `BLOCKED`，按 §4.2 的命令
  选择默认或小镜像路径。
- **Wine 未安装**：`wine-tests` 为 SKIP；Windows 原生测试以 CI `windows-latest`
  为准。

## 8. 相关文档

- 接入冒烟清单：[platform-smoke.md](platform-smoke.md)
- 安装 / 升级冒烟：[platform-install-smoke.md](platform-install-smoke.md)
- 人工验步骤与 Evidence：[acceptance/platform-acceptance.md](acceptance/platform-acceptance.md)
- 用户验收看板与结果索引：[acceptance/README.md](acceptance/README.md)
- 发布流程与产物：[RELEASE.md](RELEASE.md)
- 平台支持矩阵：[PLATFORMS.md](PLATFORMS.md)
- 变更记录：[../CHANGELOG.md](../CHANGELOG.md)
