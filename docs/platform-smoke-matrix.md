# Windows / Android 冒烟测试矩阵（P56 / P58 / P60 / P62 / P70）

> 日期：2026-12-14 · P70 收尾于 `p70-platform-closure`（基线 `origin/main`
> `d09da8e`）；覆盖复核于 `tc-next-platform`（基线 `d3abb86`；P62 建立于
> `p62-compat-roadmap`/`63b42be`，P56 建立于 `p56-platform-closure`，P58 复跑于
> `p58-release-040`，P60 收尾于 `p60-win-android-compat`）
> 关联：[Issue #10 W-30 Windows/wintun](https://github.com/medivhc/tun-cake/issues/10)、
> [Issue #11 W-31 Android VpnService fd](https://github.com/medivhc/tun-cake/issues/11)
>
> 本页把散落在 `platform-smoke.md`、`platform-install-smoke.md` 与
> `release-checklist.md` 的检查项收敛成一张**可执行矩阵**：每一行都给出
> 平台、检查内容、当前真实状态和唯一复跑入口。矩阵是索引，不是新的证据；
> 证据仍以 `dist/platform-smoke-report.{md,json}`、`dist/artifact-verify-report.*`
> 和目标机回填为准。
>
> 逐行步骤、期望断言、证据字段与解除条件见
> [`acceptance/platform-coverage-ledger.md`](acceptance/platform-coverage-ledger.md)；
> 本页 §2、§2.1/§2.2 与台账 §2、§3 一一对应。
>
> 两个待闭合 issue：issue #10 负责 Windows/wintun，issue #11 负责 Android
> VpnService fd。闭环判据见 [`platform-closure.md`](platform-closure.md)；从发布
> 产物安装见 [`install.md`](install.md)。

## 1. 状态口径

| 标记 | 含义 |
|---|---|
| **PASS（交叉编译）** | `GOOS=windows` / `GOOS=android` 的 build/vet/测试编译通过，未在目标平台运行 |
| **PASS（主机）** | 在当前 Linux 构建机实际执行并通过；使用 fake ring / socketpair / host fd 等替身 |
| **PASS（打包）** | 产物已生成，并通过布局、PE/ELF、ABI、版本和 SHA-256 等静态检查 |
| **PASS（模拟器）** | x86_64 AVD 上实际安装并执行关键路径；不覆盖 arm64 真机/ROM/Doze |
| **CI** | 仓库 workflow 覆盖；本机本轮未等待远端结果 |
| **NOT RUN** | 需要目标环境，本轮未执行，也不声称通过 |
| **BLOCKED** | 缺少设备/驱动/权限；必须在 `platform-closure.md` 写明解除条件 |

**总原则：构建机 PASS、交叉编译 PASS、打包 PASS 都不能升级为目标机 PASS。**
只有 `scripts/e2e-windows.ps1` 或 `scripts/e2e-android.sh` 在对应设备上通过，
才允许把 W7 / A10 改为 PASS。

## 2. 冒烟矩阵

| ID | 平台 | 检查 | 状态 | 证据 / 复跑入口 |
|---|---|---|---|---|
| W1 | Windows | `windows/amd64` 全量 build / vet，且选中 Wintun 源文件 | **PASS（交叉编译）** | `scripts/smoke-windows-build.sh` 的 `platform-sources` + `cross-build` + `cross-vet`；由 `scripts/smoke-platforms.sh` 串联 |
| W2 | Windows | Windows 测试二进制编译 | **PASS（交叉编译）** | `test-compile`：23 个 `windows/amd64` 测试二进制 |
| W3 | Windows | Windows 原生测试执行 | **CI（`p*` 触发）** | `.github/workflows/ci.yml` 的 `windows-latest` job；P58 本机 `host-tests` PASS，Wine 缺失记为 SKIP |
| W4 | Windows | `tun-cake.exe` / `tunbench.exe` PE 头与版本 | **PASS（打包）** | `daemon-pe` + `tunbench-pe`；P58 复跑确认 daemon 嵌入 `0.4.0` |
| W5 | Windows | 发布 zip 布局与 SHA-256 | **PASS（打包）** | `package` + `package-zip` + `artifacts`；P58 用 `scripts/verify-release-artifacts.sh` 复核 0.4.0 zip |
| W6 | Windows | Wintun 依赖 pin + fake-ring 数据路径 | **PASS（主机）** | `wintun-module` + `host-tests`；`internal/tunio` 读写/边界/突发用例；P60 新增空包与短 send-ring 防御 |
| W7 | Windows | 真实 Wintun 适配器包转发 | **BLOCKED** | 需要 Windows 10/11 + 管理员 + 匹配 `wintun.dll`；入口 `scripts/e2e-windows.ps1` |
| W8 | Windows | Windows 文档与 PowerShell 操作脚本 | **PASS** | `windows-scripts` 校验参数/断言；zip 内 `WINDOWS.txt` 说明 DLL 与提权 |
| A1 | Android | `android/arm64` 全量 build / vet | **PASS（交叉编译）** | `GOOS=android GOARCH=arm64 go build/vet ./...`；由 `smoke-platforms.sh --android` 串联 |
| A2 | Android | Android 测试二进制编译 | **PASS（交叉编译）** | `go test -exec=true -count=1 ./...`：24 包编译通过 |
| A3 | Android | 主机侧 fd → engine → fd 关键路径 | **PASS（主机）** | `TestServiceCriticalPath`、`TestAndroidFDEngineSmoke`、`TestOpenFD*`；P60 新增 CLOEXEC 与空写用例 |
| A4 | Android | 断流 / 重连 / fd 代际重建 | **PASS（主机）** | `TestReconnectAfterStreamLoss`、`TestDisconnectReconnectLifecycle`、`TestEngineForwardsAcrossRebuild` |
| A5 | Android | AAR 产物（gomobile，arm64 + amd64） | **PASS（打包）** | `scripts/build-android-aar.sh`；AAR 含 `classes.jar` 与对应 ABI 的 `libgojni.so` |
| A6 | Android | demo APK 构建（通用 ABI） | **PASS（打包）** | `(cd android && ./gradlew :app:assembleDebug)`；检查 `versionName`/`versionCode`/ABI |
| A7 | Android | 契约测试（平台矩阵 / OpenFD / E2E 资产） | **PASS（主机）** | `go test -count=1 ./tests/contract` |
| A8 | Android | x86_64 模拟器 VpnService 关键路径 | **PASS（模拟器）** | P70 在 `d09da8e` 重跑：Google ATD Android 15 / SDK 35，1 GiB data image，8 阶段 PASS，`traffic_packets=1998`、`reconnect_traffic_packets=1998`；`tc-next-platform` 为 1998/3992；入口 `scripts/smoke-platforms.sh --android-emulator` |
| A9 | Android | 单核 pps / Doze 省电基线 | **NOT RUN** | 需要 arm64 真机、`taskset`/Perfetto 与 Doze 场景；口径见 `PLATFORMS.md` §6 |
| A10 | Android | arm64 真机授权与隧道转发 | **BLOCKED** | 需要 arm64 设备或 arm64 AVD；入口 `scripts/e2e-android.sh --serial <arm64>` |
| A11 | Android | Android 文档与真机脚本 | **PASS** | `docs/PLATFORMS.md` §2–8、`acceptance/android-e2e.md`、`android-e2e.md`、两个 Android E2E 脚本 |

> P58 复跑（`p58-release-040`，基线 `082203b`）：W1/W2/W4/W5/W6/W8 PASS，
> W3 本机 host-tests PASS、原生执行仍由 `windows-latest` 覆盖、Wine SKIP；
> W7 保持 **BLOCKED**。A9/A10 本轮未重跑，仍为 **NOT RUN** / **BLOCKED**。
> 记录见 [`acceptance-windows.md`](acceptance-windows.md)、
> [`acceptance/p58-release-040.md`](acceptance/p58-release-040.md)。

> P60 兼容性收尾（`p60-win-android-compat`，基线 `8c3e1c1`）：新增 Wintun
> 空包/短 send-ring 防御与 Android fd CLOEXEC/空写保护；Windows
> `acceptance-windows.sh` 为 `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 BLOCKED、
> Wine SKIP），A1/A2 与 AAR/APK 打包 PASS。A8 本轮未重跑（沿用 P47/P49
> 模拟器证据），A9/A10 仍为 **NOT RUN** / **BLOCKED**。记录见
> [`acceptance/p60-win-android-compat.md`](acceptance/p60-win-android-compat.md)。

> P62 矩阵扩展（`p62-compat-roadmap`，基线 `63b42be`）：在 19 项接入冒烟
> 之上拆出 23 个 issue #10/#11 场景行（W-S1…W-S9、A-S1…A-S14），覆盖 DLL
> 缺失、提权、适配器生命周期、包边界/MTU、单调时钟、控制面、升级回滚、
> 真实转发、fd 所有权/CLOEXEC、断流重连、系统撤销、Doze、真机授权与
> AAR/APK。状态仍按证据分级：W7/A9/A10 没有升级，`W-S2/W-S3/W-S8/W-S9`、
> `A-S11/A-S12` 保持目标机阻塞。契约快照见
> `tests/contract/testdata/p62_platform_compat_snapshot.json` 与
> `TestP62CompatRoadmapContract`。

> P64 适配器身份（`p64-next`，基线 `5cf0e9b`）：Windows 后端把适配器名派生
> 成确定性 RFC 4122 v5 GUID 传给 `wintun.CreateAdapter`，使重启/升级/回滚
> 复用同一 NLA 网络配置文件。该改动只补 W-S3/W-S8 的主机侧前置条件，行状态
> 仍是 **BLOCKED（目标机）**；真实创建/复用/清理必须由 Windows 10/11 管理员
> 主机日志解除。

> P65 主线续段（`p65-mainline-refresh`，基线 `6b02bff`）：在 P64 合入后的最新
> `main` 上复跑 Windows 验收（`PASS_WITH_BLOCKED`，W7 BLOCKED、Wine SKIP）与
> Android x86_64 模拟器 8 阶段 E2E（A8 PASS，`traffic_packets=3196`、
> `reconnect_traffic_packets=1998`）。A9/A10、W-S3/W-S8 等目标机行状态不变。
> 记录见 [`acceptance/p65-mainline-refresh.md`](acceptance/p65-mainline-refresh.md)。

> P70 收尾（`p70-platform-closure`，基线 `d09da8e`）：Windows 构建机/打包
> `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 BLOCKED、Wine SKIP，zip 4,225,500 B）；
> Android x86_64 模拟器 A8 再次 8 阶段 PASS（`traffic_packets=1998`、
> `reconnect_traffic_packets=1998`），AAR 4,393,360 B / APK 8,623,457 B。
> GitHub issue #10/#11 已于 2026-12-12 关闭（`completed`），但 W7/A9/A10 与
> W-S/A-S 目标机行状态不变；仓库证据口径仍以本矩阵为准。记录见
> [`acceptance/p70-platform-closure.md`](acceptance/p70-platform-closure.md)。

### 2.1 issue #10 Windows/wintun 回归场景

| ID | 平台 / 范围 | 场景与断言 | 状态 | 证据 / 复跑入口 |
|---|---|---|---|---|
| W-S1 | Windows · 安装前置 | 缺少 `wintun.dll` 时 `-run` 非零退出且错误文本含 `wintun`，不静默降级为无 TUN | **BLOCKED（目标机）** | `scripts/smoke-windows.ps1` 的 `wintun.dll` 缺失断言；需 Windows 10/11 执行 |
| W-S2 | Windows · 权限 | 非管理员启动给出明确提权错误，且不创建或残留半初始化适配器 | **BLOCKED（目标机）** | 非管理员 PowerShell 手动执行；解除条件同 W7 |
| W-S3 | Windows · 适配器生命周期 | 同名适配器创建/复用、重复启动不重复建设备、停止后句柄释放 | **BLOCKED（目标机）** | `scripts/e2e-windows.ps1` 的启动/停止与残留检查 |
| W-S4 | Windows · 关闭/唤醒 | `Close` 关闭会话并唤醒阻塞中的 `Read`，fake ring 不泄漏 slot | **PASS（主机）** | `TestWintunReadWakesAndCloses`、`TestWintunMetaAndEvents` |
| W-S5 | Windows · 包边界 / MTU | 一次读写一个 L3 包；零长 ring 包返回 `io.ErrNoProgress`；短 send slot 报错不截断；`-mtu` 与系统 MTU 同步 | **PASS（主机）** | P60 用例 `TestWintunRead*`、`TestWintunWrite*`；MTU 同步见 `PLATFORMS.md` §9 |
| W-S6 | Windows · 单调时钟 | QPC/单调时钟在墙钟跳变时不倒退，定时器按 QPC 差值换算 | **PASS（主机）** | `TestQPCTimestampConversion`、`TestSystemClockUsesMonotonicQPC` |
| W-S7 | Windows · 控制面 | `/status`、`/metrics`、`tun_cake_build_info` 可读，`-version` 报告 `0.4.0` | **PASS（打包 + 主机）** | W4 PE 内嵌版本 + `/metrics` 的 `tun_cake_build_info` 主机测试；目标机 W-I7 仍依赖 W7 |
| W-S8 | Windows · 升级 / 回滚 | 0.4.0 覆盖升级与回滚保留配置、无适配器/服务残留 | **BLOCKED（目标机）** | `platform-install-smoke.md` W-I8；需已安装旧版的 Windows 主机 |
| W-S9 | Windows · 真实转发 | 适配器、路由、双向流量计数与清理全部通过 | **BLOCKED（W7）** | `scripts/e2e-windows.ps1`；只有目标机日志可解除 |

### 2.2 issue #11 Android/VpnService 回归场景

| ID | 平台 / 范围 | 场景与断言 | 状态 | 证据 / 复跑入口 |
|---|---|---|---|---|
| A-S1 | Android · fd 接入 | `VpnService.establish()` fd → `OpenFD`，裸 L3 包无 packet-info 前缀 | **PASS（主机 + 模拟器）** | `TestOpenFDReadsRawFrameWithoutPacketInfo`、`TestOpenFDWritesRawFrame`；P47/P49 模拟器 |
| A-S2 | Android · fd 所有权 | `OpenFD` 只关闭自己的 duplicate；调用方 fd 保留；duplicate 带 `FD_CLOEXEC` | **PASS（主机）** | P60 `TestOpenFDDuplicatesDescriptor`、`TestOpenFDDuplicateIsCloseOnExec*` |
| A-S3 | Android · 缓冲边界 | 短读不消费包；短写不丢帧；空写返回 `io.ErrShortBuffer` | **PASS（主机）** | `TestOpenFDShortBufferDoesNotConsumePacket`、`TestOpenFDRejectsEmptyWrite` |
| A-S4 | Android · 启停 | `Start`/`StatusJSON`/`Stop` 状态与计数一致，重复 `Stop` 幂等 | **PASS（主机 + 模拟器）** | `TestServiceCriticalPath`；模拟器 `stopped engine running=false` |
| A-S5 | Android · 断流 | app `disconnect()` 后 supervisor 存活、`last_error` 暴露、Traffic `forwarded=false` | **PASS（主机 + 模拟器）** | `TestReconnectAfterStreamLoss`；模拟器 `disconnected engine running=true` |
| A-S6 | Android · 重连 | 新 fd `rebuild` 后 `last_error` 清空、计数新代际、Traffic 恢复、路由探测有界重试 | **PASS（主机 + 模拟器）** | 同上 + P49 重连流量断言；`reconnect_traffic_packets=1998` |
| A-S7 | Android · fd 代际 | Rebuild 保留配置并关闭旧代际；Stop 后无残留错误 | **PASS（主机 + 模拟器）** | `TestEngineForwardsAcrossRebuild`、`TestDisconnectReconnectLifecycle` |
| A-S8 | Android · 授权快捷路径 | `appops set ... ACTIVATE_VPN allow` 后 `prepare()`/`establish()` 可自动执行 | **PASS（模拟器）** | `scripts/e2e-android-emulator.sh`；不代替真机授权弹窗 |
| A-S9 | Android · 系统撤销 | `onRevoke()`、Always-on、锁定 VPN 场景能停止/重建且无泄漏 | **NOT RUN** | 需目标设备覆盖 `onRevoke()`；`android-e2e.md` §3 未覆盖清单 |
| A-S10 | Android · 后台/Doze | 后台冻结、Doze、省电模式下隧道与重连行为可解释 | **NOT RUN** | 需真机 + `dumpsys deviceidle force-idle`、`cmd power set-mode 1` |
| A-S11 | Android · arm64 真机 | 首次 VPN 屏幕授权、arm64 隧道转发、厂商 ROM/内核差异 | **BLOCKED** | `scripts/e2e-android.sh --serial <arm64>`；对应 A10 |
| A-S12 | Android · 升级/回滚 | 旧版覆盖升级、`adb install -d` 回滚、卸载清理 | **BLOCKED** | 需旧版设备；`adb install -d` 回滚与 `platform-install-smoke.md` A-I 清单 |
| A-S13 | Android · 产物 | AAR/APK 双 ABI、`versionName=0.4.0`、`versionCode=7`、`libgojni.so` 完整 | **PASS（打包）** | `tc-next-platform` AAR 4,393,777 B / APK 12,576,385 B；P70 复跑 AAR 4,393,360 B / APK 8,623,457 B；`aapt2 dump badging` |
| A-S14 | Android · 模拟器 E2E | 8 阶段关键路径（启动/收发/断流/重连/重建/停止）自动断言 | **PASS（模拟器）** | P70 在 `d09da8e` 重跑 `dist/android-emulator-report.md`：`traffic_packets=1998`、`reconnect_traffic_packets=1998`；`tc-next-platform` 为 1998/3992；入口 `scripts/smoke-platforms.sh --android-emulator` |

## 3. 一键复跑与证据落点

构建机可执行项：

```bash
# Windows 构建机 + Android arm64 build/vet/测试编译/AAR
scripts/smoke-platforms.sh

# 只跑一侧
scripts/smoke-platforms.sh --windows
scripts/smoke-platforms.sh --android --no-android-aar

# 额外启动 x86_64 模拟器关键路径
scripts/smoke-platforms.sh --android-emulator

# 发布产物独立复核（当前 0.x 或 legacy 1.x）
scripts/verify-release-artifacts.sh
scripts/verify-release-artifacts.sh --version 1.2.0
```

目标机项（矩阵中的 W7、A9、A10）只能由持有设备的人执行并回填：

```bash
# Windows 10/11，管理员 PowerShell，匹配架构的 wintun.dll
powershell -ExecutionPolicy Bypass -File scripts/e2e-windows.ps1

# Android arm64 真机
scripts/e2e-android.sh --serial <arm64-serial>
```

证据落点：

| 产物 | 由谁生成 | 用途 |
|---|---|---|
| `dist/platform-smoke-report.md` / `.json` | `scripts/smoke-platforms.sh` | 构建机矩阵的机器可读状态 |
| `dist/windows-smoke-report.md` / `.json` | `scripts/smoke-windows-build.sh` | Windows W1–W6/W8 明细 |
| `dist/artifact-verify-report.md` / `.json` | `scripts/verify-release-artifacts.sh` | 发布包布局、摘要、内嵌版本 |
| `docs/acceptance/p56-platform-closure.md` | P56 | 本轮收敛记录与 1.x 复核 |
| `docs/acceptance/android-e2e.md` / `p29-windows-e2e.md` | 目标机执行者 | 真机 Evidence 回填 |

## 4. 与发布门禁的关系

`release-checklist.md` 的 Gate 2 要求本矩阵中所有可在构建机执行的项为
PASS，并显式列出 W7 / A9 / A10 的 BLOCKED / NOT RUN。任何一项 FAIL 都
阻断发布；BLOCKED 不阻断“构建机可交付”，但阻断“真机 GA”声明。

矩阵与 `platform-smoke.md` 的 W/A 编号一一对应；P62 起额外维护 §2.1/§2.2 的
23 个 issue #10/#11 场景行（W-S1…W-S9、A-S1…A-S14），用于把“有主机测试”
和“必须在目标机执行”分开。`tc-next-platform` 起，19 个 canonical 行、
23 个场景行与 `W-I`/`A-I` 安装行的逐行步骤见
[`acceptance/platform-coverage-ledger.md`](acceptance/platform-coverage-ledger.md)。
若后续新增检查项，必须同时更新本页、§2.1/§2.2、台账、
`platform-smoke.md`、`platform-closure.md`、
`tests/contract/testdata/p62_platform_compat_snapshot.json` 和
`tests/contract/p56_platform_closure_contract_test.go`，否则契约测试失败。
