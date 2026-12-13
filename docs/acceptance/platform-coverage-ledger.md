# Windows / Android 验收覆盖台账（issue #10 / #11）

> 日期：2026-12-14 · 分支 `tc-next-platform` · 基线 `origin/main` `d3abb86`
> 版本 `0.4.0` · Android `versionCode=7`、`versionName=0.4.0`
> 关联：[Issue #10 W-30 Windows/wintun](https://github.com/medivhc/tun-cake/issues/10)、
> [Issue #11 W-31 Android VpnService fd](https://github.com/medivhc/tun-cake/issues/11)
>
> 本页把 issue #10/#11 的验收覆盖拆成三张**逐行台账**：
>
> 1. 19 项 canonical 接入冒烟（W1–W8、A1–A11）；
> 2. 23 个 issue #10/#11 场景行（W-S1–W-S9、A-S1–A-S14）；
> 3. 17 项安装/升级/回滚行（W-I1–W-I8、A-I1–A-I9）。
>
> 每行给出**执行入口、期望断言、证据落点、当前状态和解除条件**。本页是
> [`platform-smoke-matrix.md`](../platform-smoke-matrix.md)、
> [`platform-install-smoke.md`](../platform-install-smoke.md) 和
> [`platform-closure.md`](../platform-closure.md) 的逐行索引，不产生新的
> PASS 证据。构建机、交叉编译、打包或模拟器 PASS 都不能升级为目标机 PASS。
>
> 状态词与矩阵一致：`PASS（交叉编译）`、`PASS（主机）`、`PASS（打包）`、
> `PASS（模拟器）`、`CI`、`NOT RUN`、`BLOCKED`。

## 1. 证据落点与判定口径

| 证据 | 生成入口 | 可证明 | 不能证明 |
|---|---|---|---|
| `dist/acceptance-windows-smoke.{md,json}` | `scripts/acceptance-windows.sh` → `scripts/smoke-windows-build.sh` | Windows 构建、测试编译、PE、zip、脚本检查、主机 fake-ring | 真实 Wintun 适配器转发、管理员提权、升级/回滚 |
| `dist/acceptance-android-smoke.{md,json}` | `scripts/acceptance-android.sh` | Android arm64 build/vet/测试编译、AAR/APK、可选模拟器 | arm64 真机、人工 VPN 授权、Doze、厂商 ROM |
| `dist/android-emulator-report.md` | `scripts/e2e-android-emulator.sh` / `scripts/smoke-platforms.sh --android-emulator` | x86_64 AVD 上的 8 阶段关键路径 | arm64 真机、授权弹窗、系统撤销、Doze |
| `dist/platform-smoke-report.{md,json}` | `scripts/smoke-platforms.sh` | 构建机矩阵的机器可读状态 | 任何目标机结论 |
| `dist/artifact-verify-report.{md,json}` | `scripts/verify-release-artifacts.sh` | 发布包布局、SHA-256、内嵌 GOOS/GOARCH、`-version` | 目标机安装与运行 |
| 目标机回填 | `scripts/e2e-windows.ps1` / `scripts/e2e-android.sh` | W7、A9、A10 及依赖它们的场景行 | 未在设备上执行的其它平台 |

判定顺序：先看目标机原始日志，再看 `dist/` 机器报告，最后才看文档表格。
文档表格只做索引；行内状态必须能追溯到上表中的一个证据文件或一份目标机
回填记录。

## 2. Canonical 接入冒烟（19 行）

对应 [`platform-smoke-matrix.md`](../platform-smoke-matrix.md) §2。

| ID | 平台 | 执行入口 / 步骤 | 期望断言 | 证据落点 | 状态 | 解除条件 |
|---|---|---|---|---|---|---|
| W1 | Windows | `GOOS=windows GOARCH=amd64 go build/vet ./...`，并断言选中 `open_windows.go` + `system_windows.go` | build/vet 退出码 0；源文件选择正确；Wintun 包被链接 | `acceptance-windows-smoke.json` 的 `platform-sources`/`cross-build`/`cross-vet` | PASS（交叉编译） | 已满足 |
| W2 | Windows | `GOOS=windows GOARCH=amd64 go test -exec=true -count=1 ./...` | 23 个测试二进制全部编译 | `acceptance-windows-smoke.json` 的 `test-compile` | PASS（交叉编译） | 已满足 |
| W3 | Windows | GitHub Actions `windows-latest`；本机可选 Wine | 原生 Windows 测试退出码 0；Wine 缺失记 `SKIP` | `.github/workflows/ci.yml`；本机 `host-tests` | CI | 等远端 `windows-latest` 结果 |
| W4 | Windows | 读取 `tun-cake.exe`/`tunbench.exe` PE 头并执行版本检查 | PE32+ amd64；daemon 内嵌 `0.4.0` | `acceptance-windows-smoke.json` 的 `daemon-pe`/`tunbench-pe`；`dist/windows-smoke/release-manifest.txt` | PASS（打包） | 已满足 |
| W5 | Windows | `scripts/release.sh` 打 zip，校验布局与 SHA-256 | `bin/`、`docs/`、`scripts/`、`WINDOWS.txt` 齐全；两个 exe 为 PE32+；`SHA256SUMS` 匹配 | `dist/windows-smoke/tun-cake-0.4.0-windows-amd64.zip`（4,215,490 B，SHA-256 `f479af…1c28`） | PASS（打包） | 已满足 |
| W6 | Windows | `go test ./internal/tunio ./internal/clock` + `go mod verify` | Wintun pin 不变；fake-ring 读写、包边界、突发、空包、短 send-ring 全 PASS | `acceptance-windows-smoke.json` 的 `wintun-module`/`host-tests` | PASS（主机） | 已满足 |
| W7 | Windows | 管理员 PowerShell + 匹配 `wintun.dll` + 空闲 `10.99.0.0/24`，执行 `scripts/e2e-windows.ps1` | 适配器创建、路由、双向包计数、停止清理全部通过 | 目标机原始日志回填 `platform-smoke.md` W7 | BLOCKED | Windows 10/11 x64 + 管理员 + `wintun.dll` |
| W8 | Windows | `scripts/smoke-windows.ps1` / `scripts/e2e-windows.ps1` 参数与 token 检查 | 脚本参数、错误提示、DLL/提权说明存在；zip 内 `WINDOWS.txt` 一致 | `acceptance-windows-smoke.json` 的 `windows-scripts`；zip 内 `WINDOWS.txt` | PASS | 已满足 |
| A1 | Android | `GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build/vet ./...` | build/vet 退出码 0 | `acceptance-android-smoke.json` 的 `android-cross-build`/`android-cross-vet` | PASS（交叉编译） | 已满足 |
| A2 | Android | `GOOS=android GOARCH=arm64 CGO_ENABLED=0 go test -exec=true -count=1 ./...` | 24 个包编译通过 | `acceptance-android-smoke.json` 的 `android-test-compile` | PASS（交叉编译） | 已满足 |
| A3 | Android | `TestServiceCriticalPath`、`TestAndroidFDEngineSmoke`、`TestOpenFD*` | `OpenFD` → engine → `OpenFD` 回环；裸 L3 包；fd 所有权正确 | `go test ./mobile/tuncake ./tests/integration ./internal/tunio` | PASS（主机） | 已满足 |
| A4 | Android | `TestReconnectAfterStreamLoss`、`TestDisconnectReconnectLifecycle`、`TestEngineForwardsAcrossRebuild` | 断流后 supervisor 存活；新 fd 重建；旧代际关闭 | 同上 | PASS（主机） | 已满足 |
| A5 | Android | `ANDROID_TARGETS=android/arm64,android/amd64 scripts/build-android-aar.sh` | AAR 含 `classes.jar`、`AndroidManifest.xml` 与两个 ABI 的 `libgojni.so` | `android/app/libs/tuncake.aar`（4,393,777 B，7 条目） | PASS（打包） | 已满足 |
| A6 | Android | `(cd android && ./gradlew :app:assembleDebug)` | `versionName=0.4.0`、`versionCode=7`、`arm64-v8a`+`x86_64` | `android/app/build/outputs/apk/debug/app-debug.apk`（12,576,385 B）；`aapt2 dump badging` | PASS（打包） | 已满足 |
| A7 | Android | `go test -count=1 ./tests/contract` | 平台矩阵、OpenFD、E2E 资产契约全 PASS | `go test ./tests/contract` 输出 | PASS（主机） | 已满足 |
| A8 | Android | `scripts/smoke-platforms.sh --android-emulator`（或 `scripts/acceptance-android.sh --emulator`） | x86_64 AVD 上首次授权快捷路径、启动、收发、断流、重连、重建、停止 8 阶段全 PASS | `dist/android-emulator-report.md` | PASS（模拟器） | 已满足 |
| A9 | Android | arm64 真机 `taskset` + Perfetto + `dumpsys deviceidle force-idle` + `cmd power set-mode 1` | 单核 pps、队列时延、Doze/省电基线可解释并记录硬件/ROM/内核 | 性能报告回填 `PLATFORMS.md` §6 | NOT RUN | arm64 真机/AVD + 性能与 Doze 场景 |
| A10 | Android | arm64 真机或 arm64 AVD，执行 `scripts/e2e-android.sh --serial <arm64>` | 人工 VPN 授权、arm64 隧道收发、停止清理全 PASS | 目标机日志回填 `android-e2e.md` §6 | BLOCKED | arm64 设备/AVD + 可人工确认的授权 |
| A11 | Android | 核对 `PLATFORMS.md` §2–8、`acceptance/android-e2e.md`、`android-e2e.md` 与两个 E2E 脚本 | 文档入口、命令、判据与脚本一致 | 文档自身 + `TestPlatformSmokeChecklistContract` | PASS | 已满足 |

## 3. issue #10/#11 场景行（23 行）

对应 [`platform-smoke-matrix.md`](../platform-smoke-matrix.md) §2.1/§2.2。
场景行把“有主机测试”和“必须在目标机执行”分开；目标机行继续保持原状态。

### 3.1 issue #10 Windows/wintun（9 行）

| ID | 场景 | 执行入口 / 步骤 | 期望断言 | 证据落点 | 状态 | 解除条件 |
|---|---|---|---|---|---|---|
| W-S1 | 缺少 `wintun.dll` | Windows 上删除/改名 DLL 后执行 `bin\tun-cake.exe -run ...` | 非零退出，错误文本含 `wintun`，不静默降级为无 TUN | `scripts/smoke-windows.ps1` 的 DLL 缺失断言 + 目标机退出码 | BLOCKED（目标机） | Windows 10/11 主机 |
| W-S2 | 非管理员权限 | 普通 PowerShell 启动 `-run` | 明确提权错误；不创建或残留半初始化适配器 | 目标机 stderr + `Get-NetAdapter` 复查 | BLOCKED（目标机） | 管理员权限对照执行（同 W7） |
| W-S3 | 适配器生命周期 | 同名适配器启动/停止/再启动，检查句柄与设备 | 幂等创建/复用；重复启动不重复建设备；停止后句柄释放 | `scripts/e2e-windows.ps1` 启动/停止与残留检查 | BLOCKED（目标机） | `e2e-windows.ps1` 在 Windows 10/11 通过 |
| W-S4 | 关闭/唤醒 | `TestWintunReadWakesAndCloses`、`TestWintunMetaAndEvents` | `Close` 唤醒阻塞 `Read`；fake ring 不泄漏 slot | `go test ./internal/tunio` 的 `TestWintunReadWakesAndCloses` + `TestWintunMetaAndEvents` | PASS（主机） | 已满足 |
| W-S5 | 包边界 / MTU | `TestWintunRead*`、`TestWintunWrite*`、`-mtu` 同步检查 | 一次一个 L3 包；零长 ring 包返回 `io.ErrNoProgress`；短 slot 不截断；MTU 同步 | `go test ./internal/tunio`；`PLATFORMS.md` §9 | PASS（主机） | 已满足 |
| W-S6 | 单调时钟 | `TestQPCTimestampConversion`、`TestSystemClockUsesMonotonicQPC` | 墙钟跳变不倒退；定时器按 QPC 差值换算 | `go test ./internal/clock` | PASS（主机） | 已满足 |
| W-S7 | 控制面 | `tun-cake.exe -version` + 主机 `/status`、`/metrics` 检查 | `0.4.0`；`tun_cake_build_info` 可读 | PE 版本 + `tun_cake_build_info` 主机测试 | PASS（打包 + 主机） | 目标机 W-I7 仍依赖 W7 |
| W-S8 | 升级 / 回滚 | 0.4.0 覆盖安装/替换 exe 后启动，检查配置与适配器残留 | 配置保留；无适配器/服务残留；`-version` 正确 | `platform-install-smoke.md` W-I8 + 目标机日志 | BLOCKED（目标机） | 已安装旧版的 Windows 主机 |
| W-S9 | 真实转发 | `scripts/e2e-windows.ps1` 全流程 | 适配器、路由、双向流量计数与清理全部通过 | 目标机 `dist/windows-e2e-report.md` | BLOCKED（W7） | W7 在 Windows 10/11 PASS |

### 3.2 issue #11 Android/VpnService（14 行）

| ID | 场景 | 执行入口 / 步骤 | 期望断言 | 证据落点 | 状态 | 解除条件 |
|---|---|---|---|---|---|---|
| A-S1 | fd 接入 | `TestOpenFDReadsRawFrameWithoutPacketInfo`、`TestOpenFDWritesRawFrame`；模拟器 E2E | `establish()` fd → `OpenFD`；裸 L3 包无 packet-info 前缀 | 主机测试 + `dist/android-emulator-report.md` | PASS（主机 + 模拟器） | 已满足 |
| A-S2 | fd 所有权 | `TestOpenFDDuplicatesDescriptor`、`TestOpenFDDuplicateIsCloseOnExec*` | 只关闭自己的 duplicate；调用方 fd 保留；`FD_CLOEXEC` | `go test ./internal/tunio` | PASS（主机） | 已满足 |
| A-S3 | 缓冲边界 | `TestOpenFDShortBufferDoesNotConsumePacket`、`TestOpenFDRejectsEmptyWrite` | 短读不消费包；短写不丢帧；空写返回 `io.ErrShortBuffer` | 同上 | PASS（主机） | 已满足 |
| A-S4 | 启停 | `TestServiceCriticalPath`；模拟器 `Start`/`StatusJSON`/`Stop` | 状态与计数一致；重复 `Stop` 幂等 | 主机测试 + `stopped engine running=false` | PASS（主机 + 模拟器） | 已满足 |
| A-S5 | 断流 | `TestReconnectAfterStreamLoss`；模拟器 `disconnect()` | supervisor 存活；`last_error` 暴露；Traffic `forwarded=false` | 主机测试 + `disconnected engine running=true` | PASS（主机 + 模拟器） | 已满足 |
| A-S6 | 重连 | 新 fd `rebuild` 后重跑流量 | `last_error` 清空；计数新代际；Traffic 恢复；路由探测有界重试 | `reconnect_traffic_packets` 断言 | PASS（主机 + 模拟器） | 已满足 |
| A-S7 | fd 代际 | `TestEngineForwardsAcrossRebuild`、`TestDisconnectReconnectLifecycle` | Rebuild 保留配置并关闭旧代际；Stop 后无残留错误 | `go test ./mobile/tuncake` | PASS（主机 + 模拟器） | 已满足 |
| A-S8 | 授权快捷路径 | `scripts/e2e-android-emulator.sh` + `appops set ... ACTIVATE_VPN allow` | `prepare()`/`establish()` 自动执行 | 模拟器报告；不代替真机授权弹窗 | PASS（模拟器） | 已满足 |
| A-S9 | 系统撤销 | arm64 设备上触发 `onRevoke()`、Always-on、锁定 VPN | 能停止/重建；无 fd/会话泄漏 | 目标机 logcat + `android-e2e.md` §3 回填 | NOT RUN | 目标设备覆盖 `onRevoke` |
| A-S10 | 后台/Doze | `adb shell dumpsys deviceidle force-idle`、`cmd power set-mode 1` | 后台冻结、Doze、省电模式下隧道与重连行为可解释 | 性能/Doze 报告 | NOT RUN | 真机 + Doze/省电场景 |
| A-S11 | arm64 真机 | `scripts/e2e-android.sh --serial <arm64>` | 首次 VPN 屏幕授权、arm64 隧道转发、厂商 ROM/内核差异记录 | 目标机日志回填 `android-e2e.md` §6 | BLOCKED | arm64 真机/AVD（对应 A10） |
| A-S12 | 升级/回滚 | 旧版覆盖升级 → `adb install -d` 回滚 → 卸载清理 | 版本字段正确；回滚后重新授权；卸载无残留 | `platform-install-smoke.md` A-I6/A-I7/A-I8 | BLOCKED | 已安装旧版的 arm64 设备 |
| A-S13 | 产物 | `scripts/build-android-aar.sh` + `./gradlew :app:assembleDebug` + `aapt2 dump badging` | AAR/APK 双 ABI；`versionName=0.4.0`、`versionCode=7`；`libgojni.so` 完整 | AAR 4,393,777 B / APK 12,576,385 B；`aapt2 dump badging` | PASS（打包） | 已满足 |
| A-S14 | 模拟器 E2E | `scripts/smoke-platforms.sh --android-emulator` | 8 阶段关键路径自动断言全 PASS | `dist/android-emulator-report.md` | PASS（模拟器） | 已满足 |

## 4. 安装/升级/回滚（17 行）

对应 [`platform-install-smoke.md`](../platform-install-smoke.md) §2。安装行只
回答“从发布产物能否装上并启动”，不重复数据面验收。

### 4.1 Windows（8 行）

| ID | 检查 | 执行入口 / 步骤 | 期望断言 | 证据落点 | 状态 | 解除条件 |
|---|---|---|---|---|---|---|
| W-I1 | 发布 zip 可下载且 SHA-256 匹配 | 下载 `tun-cake-0.4.0-windows-amd64.zip`，核对 `SHA256SUMS` | 大小/摘要一致；无截断 | `dist/windows-smoke/release-manifest.txt`；4,215,490 B / `f479af…1c28` | PASS（打包） | 已满足 |
| W-I2 | zip 布局 | `Expand-Archive` 后检查 `bin/`、`docs/`、`scripts/`、`WINDOWS.txt` | 两个 exe 为 PE32+ amd64；目录齐全 | `package-zip` 检查 | PASS（打包） | 已满足 |
| W-I3 | DLL 与提权说明 | 阅读 zip 内 `WINDOWS.txt` | 说明 `wintun.dll` 放置、架构匹配与提权 | `WINDOWS.txt`；`PLATFORMS.md` §9.1 | PASS（打包） | 已满足 |
| W-I4 | `-version` | 目标机执行 `bin\tun-cake.exe -version` | 精确输出 `0.4.0` | PE 资源 + 目标机 stdout | PASS（打包） | 目标机仍应复核 |
| W-I5 | 无驱动 smoke | `powershell -ExecutionPolicy Bypass -File scripts\smoke-windows.ps1` | 退出码 0；缺 DLL 时给出文档化提示 | `scripts/smoke-windows.ps1`；目标机日志 | BLOCKED | Windows 10/11 主机 |
| W-I6 | 管理员启动 | 提权 PowerShell 执行 `-run -tun tun-cake0 -mtu 1500` | 创建/复用 Wintun 适配器；`running=true` | 目标机日志 + `Get-NetAdapter` | BLOCKED | 管理员 + 匹配 `wintun.dll` |
| W-I7 | 控制面 | `Invoke-RestMethod http://127.0.0.1:9090/status`、`/metrics` | `version=0.4.0`；`tun_cake_build_info` 可读 | 目标机 HTTP 响应 | BLOCKED | 依赖 W-I6 |
| W-I8 | 升级/回滚 | 0.3.0 → 0.4.0 覆盖安装，再换回 0.3.0 | 配置保留；无适配器/服务残留；`-version` 正确 | 目标机日志与 `Get-NetAdapter` | BLOCKED | 已安装 0.3.0 的 Windows 主机 |

### 4.2 Android（9 行）

| ID | 检查 | 执行入口 / 步骤 | 期望断言 | 证据落点 | 状态 | 解除条件 |
|---|---|---|---|---|---|---|
| A-I1 | AAR 生成 | `ANDROID_TARGETS=android/arm64,android/amd64 scripts/build-android-aar.sh` | `classes.jar` + 两个 ABI 的 `libgojni.so` | `android/app/libs/tuncake.aar`（4,393,777 B，7 条目） | PASS（打包） | 已满足 |
| A-I2 | APK 版本/ABI | `./gradlew :app:assembleDebug` + `aapt2 dump badging` | `versionName=0.4.0`、`versionCode=7`、`arm64-v8a,x86_64` | `app-debug.apk`（12,576,385 B） | PASS（打包） | 已满足 |
| A-I3 | `adb install -r` | `adb install -r android/app/build/outputs/apk/debug/app-debug.apk` | 返回 `Success` | 模拟器 `adb` 输出 | PASS（模拟器） | arm64 真机仍需回填 |
| A-I4 | 首次 VPN 授权 | App 首次 Start，人工确认 `VpnService.prepare()` 弹窗 | 授权后 `establish()` 成功 | 设备屏幕/截图 + logcat | BLOCKED | 可人工确认的 arm64 设备 |
| A-I5 | 启动/隧道/停止 | `scripts/e2e-android.sh` | `started engine` → `tunnel ready` → Traffic `forwarded=true` → `stopped engine running=false` | 模拟器报告 | PASS（模拟器） | 已满足 |
| A-I6 | 升级 | 已装 0.3.0 的设备覆盖安装 0.4.0（`versionCode 6 → 7`） | 覆盖安装成功；数据/VPN 状态可解释 | 设备 `dumpsys package` + logcat | BLOCKED | 已安装 0.3.0 的 arm64 设备 |
| A-I7 | 回滚 | `adb install -d` 安装旧版 | 允许降级；降级后重新授权 | 设备 `adb` 输出 | BLOCKED | 目标设备 |
| A-I8 | 卸载/清数据 | `adb uninstall com.medivhc.tuncake.demo` 后重装 | 无残留；下次启动重新弹授权 | 设备 `dumpsys`/截图 | BLOCKED | 目标设备 |
| A-I9 | 模拟器复跑 | `scripts/e2e-android-emulator.sh` | 安装/启动关键路径一键 PASS | `dist/android-emulator-report.md` | PASS（模拟器） | 已满足 |

## 5. 目标机缺口与解除条件

只有下面三行能把 issue #10/#11 从 preview 推向关闭；其余行的 PASS 不改变
它们的状态。

| 缺口 | 当前状态 | 解除条件 | 执行入口 | 回填位置 |
|---|---|---|---|---|
| W7 / W-S9 | BLOCKED | Windows 10/11 x64、管理员 PowerShell、匹配 `wintun.dll`、空闲 `10.99.0.0/24` | `scripts/e2e-windows.ps1` | `platform-smoke.md` W7；`p29-windows-e2e.md` |
| A9 / A-S9 / A-S10 | NOT RUN | arm64 真机/AVD、`taskset`、Perfetto、Doze/省电场景 | `PLATFORMS.md` §6 | 性能报告 + 硬件/ROM/内核 |
| A10 / A-S11 / A-S12 | BLOCKED | arm64 真机或 arm64 AVD、adb、可人工确认的 VPN 授权 | `scripts/e2e-android.sh --serial <arm64>` | `android-e2e.md` §6 |

安装行中的 W-I5–W-I8、A-I4、A-I6–A-I8 依赖上述设备缺口；构建机侧只能
保持 `BLOCKED`，不得用打包 PASS 替代。

## 6. 与本轮基线绑定的产物快照

| 产物 | 值 | 复核命令 |
|---|---|---|
| 基线 | `origin/main` `d3abb86` | `git rev-parse HEAD` |
| 版本 | `0.4.0` | `bin/tun-cake -version` / `cmd/tun-cake/main.go` |
| Windows zip | 4,215,490 B；SHA-256 `f479af39d4e5a6fffa3ddefb40cd9ce8ecb2c3404c4131151b502c9edcc81c28` | `sha256sum dist/windows-smoke/tun-cake-0.4.0-windows-amd64.zip` |
| Android AAR | 4,393,777 B；7 条目；arm64 + x86_64 | `unzip -Z1 android/app/libs/tuncake.aar` |
| Android APK | 12,576,385 B；`versionCode=7`；`versionName=0.4.0` | `aapt2 dump badging ...` |

这些数字是本节基线的快照；产物重建后允许字节数变化，但 `versionName`、
`versionCode`、ABI 集合与包名 `com.medivhc.tuncake.demo` 必须保持不变。
Windows zip 内含 `docs/`，任何文档改动后重新打包都会改变大小与 SHA-256；
以 `dist/windows-smoke/release-manifest.txt` 的 `artifact_bytes`/
`artifact_sha256` 为准。
AAR 的字节数会随 gomobile/zip 时间戳轻微变化：本轮验收脚本测得
4,393,821 B，Gradle 复建后为 4,393,777 B，条目与 ABI 不变。

## 7. 维护规则

- 新增 canonical 行：同步 `platform-smoke-matrix.md` §2、`platform-smoke.md`
  §2、本页 §2 和 `p62_platform_compat_snapshot.json`。
- 新增场景行：同步矩阵 §2.1/§2.2、本页 §3 和快照；目标机行必须写解除条件。
- 新增安装行：同步 `platform-install-smoke.md` §2/§3/§4、本页 §4 和 D5 映射。
- 任何目标机状态变化：必须附原始日志/截图链接，并同时更新
  `platform-closure.md` §4 与 release checklist；只重跑构建机脚本不算解除。
