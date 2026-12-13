# Windows / Android 冒烟测试矩阵（P56 / P58 / P60）

> 日期：2026-12-13 · 分支 `p60-win-android-compat`（P56 建立于
> `p56-platform-closure`，P58 复跑于 `p58-release-040`）· 基线 `origin/main` `8c3e1c1`
> 关联：[Issue #10 W-30 Windows/wintun](https://github.com/medivhc/tun-cake/issues/10)、
> [Issue #11 W-31 Android VpnService fd](https://github.com/medivhc/tun-cake/issues/11)
>
> 本页把散落在 `platform-smoke.md`、`platform-install-smoke.md` 与
> `release-checklist.md` 的检查项收敛成一张**可执行矩阵**：每一行都给出
> 平台、检查内容、当前真实状态和唯一复跑入口。矩阵是索引，不是新的证据；
> 证据仍以 `dist/platform-smoke-report.{md,json}`、`dist/artifact-verify-report.*`
> 和目标机回填为准。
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
| A8 | Android | x86_64 模拟器 VpnService 关键路径 | **PASS（模拟器）** | P47：Google ATD Android 15 / SDK 35，1 GiB data image，8 阶段 PASS；入口 `scripts/smoke-platforms.sh --android-emulator` |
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

矩阵与 `platform-smoke.md` 的 W/A 编号一一对应；若后续新增检查项，必须同时
更新本页、`platform-smoke.md`、`platform-closure.md` 和
`tests/contract/p56_platform_closure_contract_test.go`，否则契约测试失败。
