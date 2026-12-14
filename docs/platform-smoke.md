# Windows / Android 接入冒烟清单（P38 / P39 / P42 / P43 / P44 / P48 / P55 / P56 / P58 / P60 / P65 / 深化-11 / P70 复跑）

> 日期：2026-12-14 · P70 复跑于 `p70-platform-closure`（基线 `origin/main`
> `d09da8e`）；覆盖复核于 `tc-next-platform`（基线 `d3abb86`）；深化-11 复跑于
> `cd1cf6e`；P65 复跑于 `6b02bff`；P60 复跑于
> `p60-win-android-compat`；P58 复跑于
> `p58-release-040`；P56 收敛于 `p56-platform-closure`；P55 复跑于
> `p55-release-prep`；P48 复跑于 `p48-win-smoke-revive`；P43 复跑于
> `p43-win-smoke-impl`，P44 修复于 `p44-win-smoke-fix`；P38 清单建立于
> `p38-win-android-smoke`，基线 `a26a823`；P39 复跑于 `p39-release-prep`）
> 版本：`0.4.0`（P70/tc-next/深化-11/P65/P60/P58 复跑，P70 基线
> `d09da8e`，tc-next 基线 `d3abb86`，深化-11 与 P65 基线分别为
> `cd1cf6e`/`6b02bff`，P60 基线 `8c3e1c1`；P56/P55 复跑时为 `0.3.0`）；
> P39 基线为 `0.2.2`，P38 基线为 `0.2.1`
> 关联：[Issue #10 W-30 Windows/wintun](https://github.com/medivhc/tun-cake/issues/10)、
> [Issue #11 W-31 Android VpnService fd](https://github.com/medivhc/tun-cake/issues/11)
>
> 用途：把 W-30 / W-31 的接入冒烟拆成可执行检查项，并标注 **本轮实际
> 验证状态**。本页是清单与证据索引，不替代
> [`platform-acceptance.md`](acceptance/platform-acceptance.md) 的验收步骤和
> Evidence 模板。从发布产物安装、升级和回滚的门禁见
> [`platform-install-smoke.md`](platform-install-smoke.md)（P41 契约）。

P43 把 Windows/wintun 路径中**不需要 Windows 主机或驱动**的检查全部收进
`scripts/smoke-windows-build.sh`，并把结果同时写成 Markdown 和
`dist/windows-smoke-report.json`。脚本新增了 Windows 源文件选择、wintun
模块 pin、主机侧 fake-ring/clock/contract 测试、`tunbench.exe` PE、PowerShell
操作脚本静态检查；真实适配器转发仍显式记为 `BLOCKED`，不会因为交叉编译
通过而升级为平台 PASS。P42 的 Android x86_64 模拟器路径保持不变。

P44 修复了该脚本在 CI `windows/amd64 cross-compile` job 中的失败：该 job 为
整个步骤导出 `GOOS=windows`，`host-tests` 原先会继承它并尝试在 Linux runner
上执行 Windows 测试二进制（`exec format error`，对外表现为 `tests/contract`
构建失败）。现在 `host-tests` 用 `go env GOHOSTOS/GOHOSTARCH` 显式固定回构建
主机，并在检查失败时打印日志尾部，便于 CI 注解直接显示原因。

P48 以 `origin/main`（`d2216df`）为基重做 P43/P44。两者的脚本、契约测试和
文档入口此前已通过合并进入主干，本轮不重复改脚本，而是在当前构建机实际执行
`scripts/smoke-windows-build.sh`，把新的检查结果与产物摘要写回本页。这样即使
旧的 `p43-win-smoke-impl` / `p44-win-smoke-fix` 分支被禁合，Windows 自动冒烟
仍有一条可复现、可核对的最新证据。

P55 为 0.4.0 发布准备增加统一入口 `scripts/smoke-platforms.sh`（`make
smoke-platforms`）：它串起本页的 Windows 构建机检查与 Android `arm64`
build/vet、测试编译、AAR 检查，写出 `dist/platform-smoke-report.md` /
`dist/platform-smoke-report.json`。设备项仍按本页口径记录：W7 与 A10 为
`BLOCKED`，模拟器仅在被显式要求时启动；交叉编译和打包不会升级为目标平台
PASS。发布门禁见 [`release-checklist.md`](release-checklist.md)。

P56 把 W1–W8 / A1–A11 收敛成一张可执行矩阵
[`platform-smoke-matrix.md`](platform-smoke-matrix.md)，并新增
[`platform-closure.md`](platform-closure.md) 定义 issue #10/#11 的关闭判据：
W7、A9、A10 仍分别为 `BLOCKED`、`NOT RUN`、`BLOCKED`，构建机与模拟器
PASS 不被写成真机 PASS。发布包另由
`scripts/verify-release-artifacts.sh` 独立复核（含 legacy 1.x）。

P58 在正式发布前复跑同一套 Windows 检查，并把版本对齐到 `0.4.0`：
`docs/acceptance-windows.md` 由 `scripts/acceptance-windows.sh` 重新生成，
W0–W6/W8 PASS、W7 `BLOCKED`、Wine `SKIP`，总结果 `PASS_WITH_BLOCKED`；
`scripts/verify-release-artifacts.sh --version 0.4.0` 独立复核发布包。
本轮只补构建机可执行项，W7 仍未在真实 Windows/Wintun 上运行。

P60 在 0.4.0 基线上继续收尾 issue #10/#11 的边界行为：Wintun 后端拒绝零长度
receive packet（`io.ErrNoProgress`）和短 send-ring buffer（`errWintunShortRing`），
Android `OpenFD` 改用 `F_DUPFD_CLOEXEC` 原子复制并对空写返回
`io.ErrShortBuffer`。Windows 构建机与 PE/zip 重新通过 `scripts/acceptance-windows.sh`
执行，Android 主机 fd/断流/重连用例与 AAR/APK 打包保持 PASS；W7/A9/A10 状态
不变，逐项证据见 [`acceptance/p60-win-android-compat.md`](acceptance/p60-win-android-compat.md)。

P62 在 0.4.0 基线上扩展 [`platform-smoke-matrix.md`](platform-smoke-matrix.md)：
保留下面的 19 项 W/A 接入冒烟，另加 §2.1/§2.2 的 23 个 issue #10/#11 场景
（W-S1…W-S9、A-S1…A-S14），覆盖 DLL 缺失、提权、适配器生命周期、包边界/
MTU、QPC 时钟、控制面、升级回滚、fd 所有权/CLOEXEC、断流重连、系统撤销、
Doze、arm64 真机与 AAR/APK。W7/A9/A10 的状态不变，场景证据与 v0.5 拆解见
[`acceptance/p62-compat-roadmap.md`](acceptance/p62-compat-roadmap.md)。

P65 在 P64 合入后的最新 `main`（`6b02bff`）上复跑主线回归：
`scripts/acceptance-windows.sh` 为 `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、
W7 BLOCKED、Wine SKIP），`scripts/acceptance-android.sh --emulator` 在
Google ATD x86_64 / Android 15 / SDK 35 上重新跑通 8 阶段
（`traffic_packets=3196`、`reconnect_traffic_packets=1998`）。A8 保持
**PASS（模拟器）**，W7/A9/A10 仍为 **BLOCKED / NOT RUN / BLOCKED**；
记录见 [`acceptance/p65-mainline-refresh.md`](acceptance/p65-mainline-refresh.md)。

深化-11 在 P67 合入后的最新 `main`（`cd1cf6e`）上再次复跑：Windows 仍为
`PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 BLOCKED、Wine SKIP、23 个
`windows/amd64` 测试二进制、zip 打包 PASS）；Android 为
`PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 在 Google ATD x86_64 / Android 15 /
SDK 35 上 8 阶段 PASS，`traffic_packets=1998`、
`reconnect_traffic_packets=1998`，A10 BLOCKED）。同轮
`scripts/e2e-tun.sh acceptance` 与 quick soak 通过，记录见
[`acceptance/deepen-11-platform-release.md`](acceptance/deepen-11-platform-release.md)。

`tc-next-platform` 覆盖复核（2026-12-14，基线 `d3abb86`）：Windows 仍为
`PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 BLOCKED、Wine SKIP）；
Android 为 `PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 在 Google ATD x86_64 /
Android 15 / SDK 35 上 8 阶段 PASS，`traffic_packets=1998`、
`reconnect_traffic_packets=3992`，A10 BLOCKED）。新增
[`acceptance/platform-coverage-ledger.md`](acceptance/platform-coverage-ledger.md)，
把 19 个 canonical 行、23 个场景行和 W-I/A-I 安装行逐行落到命令、断言、
证据与解除条件；W7/A9/A10 状态不变。记录见
[`acceptance/tc-next-platform.md`](acceptance/tc-next-platform.md)。

P70 在 P69 合入后的最新 `main`（`d09da8e`）上做平台收尾复跑：
`scripts/acceptance-windows.sh` 仍为 `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、
W7 BLOCKED、Wine SKIP、23 个测试二进制、zip 4,225,500 B）；
`scripts/acceptance-android.sh --emulator` 为 `PASS_WITH_BLOCKED`（A1/A2/A5
PASS，A8 在 Google ATD x86_64 / Android 15 / SDK 35 上 8 阶段 PASS，
`traffic_packets=1998`、`reconnect_traffic_packets=1998`，A10 BLOCKED）。
同轮真实 TUN `acceptance`（shape/rtt/ecn/buffer）与 600 s quick soak 通过；
GitHub issue #10/#11 虽已 `closed`（2026-12-12），W7/A9/A10 仍未升级。记录见
[`acceptance/p70-platform-closure.md`](acceptance/p70-platform-closure.md)。

## 1. 状态口径

| 标记 | 含义 |
|---|---|
| **PASS（主机）** | 在当前 Linux 构建机实际执行并通过；可能使用 fake ring / socketpair 等主机侧替身 |
| **PASS（模拟器）** | 在 x86_64 Android AVD 上实际安装并执行关键路径；不覆盖 arm64 真机/ROM/Doze |
| **PASS（交叉编译）** | `GOOS=windows` 或 `GOOS=android` 的 build/vet/测试编译通过，未在目标平台运行 |
| **PASS（打包）** | 产物已生成并通过内容/PE/版本/SHA-256 等静态检查 |
| **CI** | 仓库 workflow 覆盖，本轮未在本机等待结果 |
| **NOT RUN** | 需要 Windows 或 Android 目标环境，本轮未执行 |
| **BLOCKED** | 当前环境缺少必要设备/驱动/权限，无法执行；已注明解除条件 |
| **N/A** | 超出本轮接入冒烟范围 |

原则：交叉编译、测试编译和打包都不能替代目标平台上的真实数据面运行。只有
`scripts/e2e-windows.ps1` / `scripts/e2e-android.sh` 在目标环境通过，才能把对应
平台记为真机 PASS。

## 2. 总览

| # | 平台 | 检查项 | 状态 | 证据 |
|---|---|---|---|---|
| W1 | Windows | `windows/amd64` 全量 build / vet，且选中 Wintun 源文件 | **PASS（交叉编译）** | `scripts/smoke-windows-build.sh` 的 `platform-sources` + cross-build / cross-vet |
| W2 | Windows | Windows 测试二进制编译 | **PASS（交叉编译）** | 23 个 `windows/amd64` 测试二进制 |
| W3 | Windows | Windows 原生测试执行 | **CI（`p*` 触发）** | `.github/workflows/ci.yml` 的 `windows-latest` job；本机 `host-tests` 固定用 `GOHOSTOS/GOHOSTARCH` 跑 Linux 主机侧 fake-ring/clock/contract，Wine 缺失记为 SKIP |
| W4 | Windows | `tun-cake.exe` / `tunbench.exe` PE 头与版本 | **PASS（打包）** | 两个 PE32+ amd64；daemon 嵌入版本 `0.4.0`（P58 复跑） |
| W5 | Windows | 发布 zip 布局与 SHA-256 | **PASS（打包）** | `tun-cake-0.4.0-windows-amd64.zip`（P58 复跑；大小/摘要见 `dist/windows-smoke/release-manifest.txt`） |
| W6 | Windows | Wintun 依赖 pin + fake-ring 数据路径 | **PASS（主机）** | `wintun-module` 校验 go.mod/go.sum pin；`host-tests` 跑 `internal/tunio` 读写/边界/突发用例（P60 新增空包与短 send-ring） |
| W7 | Windows | 真实 Wintun 适配器包转发 | **BLOCKED** | 无 Windows 主机、`wintun.dll`、管理员权限；报告写为 `real-wintun: BLOCKED` |
| W8 | Windows | Windows 文档与 PowerShell 操作脚本 | **PASS** | `windows-scripts` 校验 `smoke-windows.ps1`/`e2e-windows.ps1` 参数与断言；zip 内含 `WINDOWS.txt` |
| A1 | Android | `android/arm64` 全量 build / vet | **PASS（交叉编译）** | `GOOS=android GOARCH=arm64` build/vet |
| A2 | Android | Android 测试二进制编译 | **PASS（交叉编译）** | `go test -exec=true`：24 包编译通过 |
| A3 | Android | 主机侧 fd → engine → fd 关键路径 | **PASS（主机）** | `TestServiceCriticalPath`、`TestAndroidFDEngineSmoke`、OpenFD 用例（P60：CLOEXEC + 空写） |
| A4 | Android | 断流 / 重连 / fd 代际重建 | **PASS（主机）** | `TestReconnectAfterStreamLoss`、`TestDisconnectReconnectLifecycle`、`TestEngineForwardsAcrossRebuild` |
| A5 | Android | AAR 产物（gomobile，arm64+amd64） | **PASS（打包）** | `tc-next-platform` 4,393,777 B；P70 复跑 4,393,360 B（脚本同轮测得 4,393,441 B），均含 `classes.jar` 与 `arm64-v8a`/`x86_64` 的 `libgojni.so` |
| A6 | Android | demo APK 构建（通用 ABI） | **PASS（打包）** | `tc-next-platform` 12,576,385 B；P70 复跑 8,623,457 B；`versionName=0.4.0` / `versionCode=7`；`arm64-v8a`+`x86_64`（native libs 未压缩） |
| A7 | Android | 契约测试（平台矩阵 / OpenFD / E2E 资产） | **PASS（主机）** | `tests/contract` 相关用例全部通过（含新增模拟器契约） |
| A8 | Android | x86_64 模拟器 VpnService 关键路径 | **PASS（模拟器）** | P70 在 `d09da8e` 重跑：Google ATD Android 15 / SDK 35，1 GiB data image，`adb devices` 可见，8 阶段 PASS，`traffic_packets=1998`、`reconnect_traffic_packets=1998`；`tc-next-platform` 为 1998/3992，P65 为 3196/1998，P47 为 3753/1998 |
| A9 | Android | 单核 pps / Doze 省电基线 | **NOT RUN** | 需要目标 arm64 设备；测量口径见 `PLATFORMS.md` §6 |
| A10 | Android | arm64 真机授权与隧道转发 | **BLOCKED** | 需要 arm64 设备或 arm64 AVD；`adb devices` 当前只有 x86_64 模拟器 |
| A11 | Android | Android 文档与真机脚本 | **PASS** | `PLATFORMS.md` §2–8、`acceptance/android-e2e.md`、`android-e2e.md`（issue #11 覆盖清单）、`scripts/e2e-android.sh`、`scripts/e2e-android-emulator.sh` |

## 3. Windows / wintun（对照 issue #10）

Issue #10 的范围是 tunio Wintun 设备、Windows 单调时钟、engine 包边界、
调度逻辑平台无关性、`windows/amd64` 构建/冒烟和文档。逐项状态如下。

### 3.1 检查清单

| Issue #10 范围 | 检查项 | 入口 / 命令 | 本轮状态 | 说明 |
|---|---|---|---|---|
| 1. `tunio` Wintun 设备 | DLL 加载、ring 读写、session 生命周期 | `internal/tunio/wintun.go`、`open_windows.go`；`go test ./internal/tunio` | **PASS（主机，fake ring）** | 读写边界、短缓冲、满环、burst 保序、事件/关闭均已覆盖；`platform-sources` 证明 windows 构建选中 `open_windows.go`，真实 DLL 加载未执行 |
| 2. Windows 单调时钟 | QPC → `Timestamp` ns | `internal/clock/system_windows.go`；`go test ./internal/clock` | **CI**（Windows 侧编译/运行） | 主机侧 VirtualClock 用例通过；`platform-sources` 证明 windows 构建选中 `system_windows.go`；Windows-only 分支由 `windows-latest` 执行 |
| 3. engine / Runner 包边界 | 无 `IFF_NO_PI`、无 GSO/vnet 头，每 Read/Write 一个 L3 包 | `internal/engine/tun.go`；`TestWintunReadPreservesPacketBoundaries`、`TestWintunBurstLoopPreservesPackets` | **PASS（主机）** | 逐字节比对，确认没有隐式添加/移除头 |
| 4. shaper / Cobalt / DRR | 平台无关逻辑不因 Windows 变化 | `go test ./internal/...` | **PASS（主机）** | Linux 主机全量包测试通过；Windows 侧由 CI 再跑 |
| 5. 构建与冒烟 | `windows/amd64` build/vet、测试编译、PE、zip、JSON 报告 | `scripts/smoke-windows-build.sh` | **PASS（交叉编译 + 打包）** | `platform-sources`/`wintun-module`/`host-tests`/`windows-scripts`/`tunbench-pe` 全部 PASS；23 个测试二进制；PE32+ amd64；zip 布局通过；W7 显式 BLOCKED |
| 5. VirtualClock 全量测试 | 无驱动环境下 `go test ./...` | `windows-latest` job | **CI（`p*` 触发）** | `ci.yml` 在 `main` / `w*-*` / `p*-*` 的 push 和 PR 上运行；本机没有 Windows/Wine，未在本轮执行原生测试 |
| 5. 真实 Wintun 集成 | 适配器、DLL、包转发、指标增长 | `scripts/e2e-windows.ps1` | **BLOCKED** | 无 Windows 10/11、`wintun.dll`、管理员权限；脚本与 Evidence 模板已就绪 |
| 6. 文档 | Windows 安装、DLL、限制、排障 | `docs/PLATFORMS.md` §9；zip 内 `WINDOWS.txt` | **PASS** | 安装、构建、提权、DLL 不打包、清理与排障均有说明 |

> CI 触发说明：`ci.yml` 的 push 过滤是 `main` / `w*-*` / `p*-*`，PR 都会触发
> 完整 job。`p39-release-prep` 的推送会触发 Windows `windows-latest` job；
> 本页的 Windows 结论仍以构建机交叉编译与打包为主，CI 结果需在推送后查看，
> 不把“已配置”当成“已执行”。

### 3.2 Windows 本轮实际结果

`scripts/smoke-windows-build.sh`（P43 首次把每项映射到 W1–W8；P44 修复 CI
`GOOS=windows` 泄漏到 `host-tests` 的问题）：

| 清单项 | 脚本 check | 本轮结果 |
|---|---|---|
| W1 | `platform-sources` + `cross-build` + `cross-vet` | PASS |
| W2 | `test-compile` | PASS（23 个测试二进制） |
| W3 | `host-tests`（固定 `linux/amd64` 主机侧）、`wine-tests`（Wine 缺失） | PASS（主机）+ SKIP（Wine） |
| W4 | `daemon-pe` + `tunbench-pe` | PASS（两个 PE32+ amd64） |
| W5 | `package` + `package-zip` + `artifacts` | PASS |
| W6 | `wintun-module` + `host-tests` | PASS |
| W7 | `real-wintun` | **BLOCKED** |
| W8 | `windows-scripts` + zip `WINDOWS.txt` | PASS |

```text
win-smoke: PASS tools              go version go1.23.1 linux/amd64, wines=no
win-smoke: PASS platform-sources   selected open_windows.go + system_windows.go, wintun linked
win-smoke: PASS wintun-module      golang.zx2c4.com/wintun v0.0.0-20211104114900-415007cec224 pinned (DLL supplied by operator)
win-smoke: PASS cross-build        go build ./... (windows/amd64) ok
win-smoke: PASS cross-vet          go vet ./... (windows/amd64) ok
win-smoke: PASS test-compile       compiled 23 windows/amd64 test binaries
win-smoke: PASS host-tests         host fake-ring + clock + contract tests ok (linux/amd64)
win-smoke: PASS windows-scripts    smoke-windows.ps1 + e2e-windows.ps1 flags/tokens present
win-smoke: PASS daemon-pe          PE32+ amd64, version 0.3.0 embedded
win-smoke: PASS tunbench-pe        PE32+ amd64
win-smoke: SKIP wine-tests         wine not installed; native run stays on windows-latest
win-smoke: PASS package            scripts/release.sh built tun-cake-0.3.0-windows-amd64.zip
win-smoke: PASS package-zip        zip layout ok, both exe PE32+ amd64, WINDOWS.txt notes DLL/elevation
win-smoke: PASS artifacts          artifacts copied to dist/windows-smoke
win-smoke: BLOCKED real-wintun     needs Windows 10/11 + administrator + matching wintun.dll; run scripts/e2e-windows.ps1
win-smoke: report: dist/windows-smoke-report.md
win-smoke: json: dist/windows-smoke-report.json
win-smoke: PASS
```

Markdown 报告写入 `dist/windows-smoke-report.md`，同目录/同名的
`dist/windows-smoke-report.json` 是机器可读版本（`result`、`checks[].id`、
`checks[].status`、`blocked[]`）。W7 在 JSON 中保持 `BLOCKED`，脚本退出码仍为
0；`FAIL` 只表示自动检查失败。该结果在 `GOOS=windows GOARCH=amd64
CGO_ENABLED=0` 环境下同样通过，复现了 CI cross-compile job 的调用方式。

产物：

| 字段 | 值 |
|---|---|
| 文件 | `dist/windows-smoke/tun-cake-0.3.0-windows-amd64.zip` |
| 大小 | 4,046,546 B |
| SHA-256 | `259964d7d624c535c3c211eb926a95bbc4d357725154864a9746b11a9f7fc37d` |
| 关键内容 | `bin/tun-cake.exe`、`bin/tunbench.exe`、`WINDOWS.txt`、`scripts/smoke-windows.ps1`、`scripts/e2e-windows.ps1` |
| `wintun.dll` | 不在 zip 内（按 `WINDOWS.txt` 由操作者放入同架构 DLL） |
| manifest | `version=0.3.0`、`commit=71608d7ddd4d+dirty`、`go=go1.23.1` |

P39 baseline（0.2.2）：`tun-cake-0.2.2-windows-amd64.zip`，4,004,212 B，
SHA-256 `2a044d9727d53ff4d692066d01c1681a778e2a958b407b90cb0262e915ef2d2a`。
P38 baseline（0.2.1）：`tun-cake-0.2.1-windows-amd64.zip`，3,992,400 B，
SHA-256 `8bd0b6b1973ecf10f5d30495ebf251d7391a5b29a772831bcc60d2553c20e588`。
P41–P44 的尺寸变化来自版本字符串、文档内容和构建时间戳，不涉及 zip 布局或
载荷语义变化。

`wine-tests` 为 SKIP，不代表 Windows 测试通过；Windows 原生测试仍以
`windows-latest` CI 和目标机 `scripts/smoke-windows.ps1` 为准。

#### 3.2.1 P48 复跑结果（`origin/main` `d2216df`）

2026-12-13 在 Linux 构建机上以 `p48-win-smoke-revive` 分支执行：

```bash
scripts/smoke-windows-build.sh \
  --artifacts /tmp/opencode/p48-win-smoke \
  --report /tmp/opencode/p48-win-smoke-report.md \
  --json /tmp/opencode/p48-win-smoke-report.json
```

结果 `PASS_WITH_BLOCKED`（退出码 0）：

```text
win-smoke: PASS tools              go version go1.23.1 linux/amd64, wines=no
win-smoke: PASS platform-sources   selected open_windows.go + system_windows.go, wintun linked
win-smoke: PASS wintun-module      golang.zx2c4.com/wintun v0.0.0-20211104114900-415007cec224 pinned (DLL supplied by operator)
win-smoke: PASS cross-build        go build ./... (windows/amd64) ok
win-smoke: PASS cross-vet          go vet ./... (windows/amd64) ok
win-smoke: PASS test-compile       compiled 23 windows/amd64 test binaries
win-smoke: PASS host-tests         host fake-ring + clock + contract tests ok (linux/amd64)
win-smoke: PASS windows-scripts    smoke-windows.ps1 + e2e-windows.ps1 flags/tokens present
win-smoke: PASS daemon-pe          PE32+ amd64, version 0.3.0 embedded
win-smoke: PASS tunbench-pe        PE32+ amd64
win-smoke: SKIP wine-tests         wine not installed; native run stays on windows-latest
win-smoke: PASS package            scripts/release.sh built tun-cake-0.3.0-windows-amd64.zip
win-smoke: PASS package-zip        zip layout ok, both exe PE32+ amd64, WINDOWS.txt notes DLL/elevation
win-smoke: PASS artifacts          artifacts copied to /tmp/opencode/p48-win-smoke
win-smoke: BLOCKED real-wintun     needs Windows 10/11 + administrator + matching wintun.dll; run scripts/e2e-windows.ps1
win-smoke: PASS
```

产物：

| 字段 | 值 |
|---|---|
| 文件 | `/tmp/opencode/p48-win-smoke/tun-cake-0.3.0-windows-amd64.zip` |
| 大小 | 4,072,394 B |
| SHA-256 | `04c840ccce5afbb44e31719765e41e34977deeb6b0f4d05bf577877ebd1a8a7c` |
| manifest | `version=0.3.0`、`commit=d2216df8c856`、`go=go1.23.1` |
| 报告 | `/tmp/opencode/p48-win-smoke-report.json`（`result=PASS_WITH_BLOCKED`、`checks[].status`、`blocked[]`） |

与 P43/P44 一致，`wine-tests` 为 SKIP，W7 保持 BLOCKED；P48 没有把交叉编译或
打包结果升级为真实 Wintun PASS。

#### 3.2.2 P55 统一入口复跑

P55 增加 `scripts/smoke-platforms.sh`，把 Windows 构建机检查与 Android
build/vet、测试编译、AAR 检查串成一条命令，并写
`dist/platform-smoke-report.md` / `.json`。默认结果：

```text
platform-smoke: PASS     windows-host             win-smoke: PASS
platform-smoke: BLOCKED  windows-real-wintun      needs Windows 10/11 + administrator + matching wintun.dll
platform-smoke: PASS     android-cross-build      ok
platform-smoke: PASS     android-cross-vet        ok
platform-smoke: PASS     android-test-compile     ok
platform-smoke: PASS     android-aar              <bytes>; <entries> entries
platform-smoke: SKIP     android-emulator         not requested
platform-smoke: BLOCKED  android-real-device      no ANDROID_SERIAL/--android-serial
platform-smoke: result: PASS_WITH_BLOCKED
```

具体产物大小与 SHA-256 见 `dist/platform-smoke-report.json` 和
`dist/windows-smoke/release-manifest.txt`；它们随源码树和构建时间变化，不在
本页固定。W7/A10 的解除条件不变，A8 仍引用 P47 的模拟器证据。

### 3.3 Windows 待执行项

真实 Wintun 包转发（`BLOCKED`）需要在管理员 PowerShell 中执行：

```powershell
$env:GOOS = "windows"; $env:GOARCH = "amd64"; $env:CGO_ENABLED = "0"
go build -o bin\tun-cake.exe .\cmd\tun-cake
Copy-Item .\wintun.dll .\bin\wintun.dll
.\scripts\e2e-windows.ps1 -TunCakeExe .\bin\tun-cake.exe -WintunDll .\wintun.dll
```

通过判据：脚本退出码 0，且输出 `e2e-windows: PASS adapter=... packets=.../... mtu=...`，
`tun_cake_packets_total` 在发送流量后增长。Evidence 模板见
[`acceptance/platform-acceptance.md` §5](acceptance/platform-acceptance.md#5-evidence-模板)。

### 3.4 P58 0.4.0 正式发布复跑

入口：`scripts/acceptance-windows.sh`（内部调用
`scripts/smoke-windows-build.sh --release`），记录写入
[`acceptance-windows.md`](acceptance-windows.md) 与
`dist/windows-smoke-report.{md,json}`。

| ID | 检查 | P58 状态 | 证据 |
|---|---|---|---|
| W0 | 构建工具 | **PASS** | `go version go1.23.1 linux/amd64`；`wines=no` |
| W1 | 源文件选择 + `windows/amd64` build/vet | **PASS（交叉编译）** | `platform-sources` 选中 `open_windows.go` + `system_windows.go`；cross-build/cross-vet 退出码 0 |
| W2 | Windows 测试二进制编译 | **PASS（交叉编译）** | 23 个 `windows/amd64` 测试二进制 |
| W3 | 原生 Windows 测试 | **CI / 主机 PASS / Wine SKIP** | 本机 `host-tests` PASS；原生执行由 `windows-latest` 覆盖；Wine 未安装 |
| W4 | PE 头与内嵌版本 | **PASS（打包）** | 两个 PE32+ amd64；daemon 嵌入 `0.4.0` |
| W5 | zip 布局与 SHA-256 | **PASS（打包）** | 两个 exe + `WINDOWS.txt`，无 `wintun.dll`；`verify-release-artifacts.sh` 复核 |
| W6 | Wintun pin + fake-ring | **PASS（主机）** | `wintun-module` pin 与 `host-tests` 通过 |
| W7 | 真实 Wintun 包转发 | **BLOCKED** | 缺 Windows 10/11、管理员与匹配 `wintun.dll`；入口 `scripts/e2e-windows.ps1` |
| W8 | 文档与 PowerShell 脚本 | **PASS** | `windows-scripts` 静态检查通过；zip 内 `WINDOWS.txt` |

可本机执行项已全部复跑；W7 需要目标机，不能由本轮交叉编译/打包升级。

## 4. Android / VpnService（对照 issue #11）

Issue #11 的范围是 VpnService fd 接入、包边界/MTU、生命周期重建、性能基线、
示例工程与 CI、文档。逐项状态如下。

### 4.1 检查清单

| Issue #11 范围 | 检查项 | 入口 / 命令 | 本轮状态 | 说明 |
|---|---|---|---|---|
| 1. VpnService fd 接入 | `establish()` fd → gomobile → `tunio.OpenFD` | `scripts/build-android-aar.sh`；`TestOpenFD*`；AAR 内容检查 | **PASS（打包 + 主机）** | AAR 含 `classes.jar`、`jni/arm64-v8a/libgojni.so`；真实 `establish()` 未执行 |
| 2. 包边界 / MTU | 无 PI 头、每次读写一个 IP 包、短缓冲保护 | `TestOpenFDReadsRawFrameWithoutPacketInfo`、`TestOpenFDWritesRawFrame`、`TestOpenFDShortBufferDoesNotConsumePacket` | **PASS（主机）** | 真实 VpnService MTU/分片行为仍需真机确认 |
| 3. 生命周期 | VPN 挂起/恢复、fd 重建、配置不丢 | `TestServiceCriticalPath`、`TestReconnectAfterStreamLoss`、`TestEngineForwardsAcrossRebuild` | **PASS（主机）** | socketpair 替身覆盖断流/重连/代际切换；系统 `onRevoke()` 未执行 |
| 4. 性能基线 | 单核 pps、Doze/省电影响 | `PLATFORMS.md` §6 的测量口径 | **NOT RUN** | 需要 arm64 真机、`taskset`/Perfetto、Doze 场景 |
| 5. 示例工程 | AAR + demo APK 构建（arm64+amd64） | `scripts/build-android-aar.sh`；`(cd android && ./gradlew :app:assembleDebug)` | **PASS（打包）** | AAR 4,379,914 B；APK 8,587,153 B；`versionName=0.3.0`、`versionCode=6`、`native-code=arm64-v8a,x86_64` |
| 5. CI 交叉编译 | `android/arm64` build/vet/test 编译 | `GOOS=android GOARCH=arm64 CGO_ENABLED=0 ...` | **PASS（交叉编译）** | build/vet PASS；24 包测试编译通过 |
| 5. 模拟器关键路径 | 授权、VpnService、隧道收发、断流/重连/重建/停止 | `scripts/e2e-android-emulator.sh`（复用 `scripts/e2e-android.sh`） | **PASS（模拟器）** | P65：Google ATD x86_64 / Android 15 / SDK 35；1 GiB data image，8 个阶段全部 PASS，`traffic_packets=3196`、`reconnect_traffic_packets=1998`；报告 `dist/android-emulator-report.md` |
| 5. 真机安装/转发 | arm64 授权、VpnService、隧道收发、logcat | `scripts/e2e-android.sh --serial <arm64>` | **BLOCKED** | `adb devices` 只有 x86_64 模拟器；需要 arm64 真机或 arm64 AVD |
| 6. 文档 | Android 章节、E2E 判据、Evidence、覆盖清单 | `docs/PLATFORMS.md` §2–8；`acceptance/android-e2e.md`；`android-e2e.md` | **PASS** | 启动/转发/断流/重连/重建/停止判据与 issue #11 已覆盖/未覆盖清单齐全 |
| fwdstack 组合 | `session.Options.Source/Sink` 注入点 | `PLATFORMS.md` §7 | **N/A（接口预留）** | 跨仓库上游转发未实现，示例只做 in-place qdisc |

### 4.2 Android 本轮实际结果

构建 AAR：

```bash
export ANDROID_HOME=/home/appen/android-sdk
export ANDROID_NDK_HOME=/home/appen/android-sdk/ndk/29.0.14206865
scripts/build-android-aar.sh
```

```text
==> installing pinned gomobile (v0.0.0-20240520174638-fa72addaaa1b)
==> gomobile bind android/arm64
==> wrote /tmp/opencode/p41-release-030/android/app/libs/tuncake.aar
```

AAR：

| 字段 | 值 |
|---|---|
| 文件 | `android/app/libs/tuncake.aar` |
| 大小 | 4,379,914 B |
| SHA-256 | `80749844cb45021656c4b668a43e2d69f1cfc11fbe2dda5af02231f6d8e3cf72` |
| 内容 | `AndroidManifest.xml`、`classes.jar`（10,102 B）、`jni/arm64-v8a/libgojni.so`（3,845,320 B）、`jni/x86_64/libgojni.so`（3,916,536 B） |

P41 baseline（0.3.0，仅 arm64）：2,149,411 B，SHA-256
`6f10f3ec40c7f1b7b78bba7f8624b2adf7314a0a80f0403e5bddd6cbbaefdbc7`。
P39 baseline（0.2.2）：2,149,599 B，SHA-256
`402a85a22c0a5e01fd99a67739ab4d2b1e3e43a0774361970ad9a44013a30253`。
P38 baseline（0.2.1）：2,149,470 B，SHA-256
`451bd11c625b81a0ca23b0df9380b54c4eefab3a1f04970de414dac24d2d6058`。

构建 demo APK：

```bash
cd android
./gradlew :app:assembleDebug --no-daemon
```

```text
> Task :app:packageDebug
> Task :app:createDebugApkListingFileRedirect
> Task :app:assembleDebug

BUILD SUCCESSFUL in 1m 3s
38 actionable tasks: 38 executed
```

APK：

| 字段 | 值 |
|---|---|
| 文件 | `android/app/build/outputs/apk/debug/app-debug.apk` |
| 大小 | 8,587,153 B |
| SHA-256 | `851129db5988695137dbb23ac4f968d1c8cbc60ee89ade9d3ba72f129a638e39` |
| package | `com.medivhc.tuncake.demo` |
| 版本 | `versionName=0.3.0`、`versionCode=6` |
| SDK | `minSdk=26`、`targetSdk=34`、`compileSdk=34` |
| ABI | `arm64-v8a` + `x86_64`（两个 `libgojni.so`） |

P41 baseline（0.3.0，仅 arm64）：4,665,213 B，SHA-256
`751b8c04b67ddb4f5ff6b64232569a0358130ca7a09ae7739e42381fe039cc2f`。

P39 baseline（0.2.2）：4,665,277 B，SHA-256
`06cebda58f89f16932f33fa393b589bf57e8e2c7593adf631b123cd8689b99b6`。
P38 baseline（0.2.1）：4,665,181 B，SHA-256
`358af83b3ecad9bf464bd8a6e2653723a795e377b52552444b263f72498963c5`，
`versionName=0.2.1`、`versionCode=4`。

主机侧关键路径与契约测试：

```text
--- PASS: TestServiceCriticalPath
--- PASS: TestReconnectAfterStreamLoss
--- PASS: TestDisconnectReconnectLifecycle
--- PASS: TestEngineForwardsAcrossRebuild
--- PASS: TestAndroidFDEngineSmoke
--- PASS: TestOpenFDReadsRawFrameWithoutPacketInfo
--- PASS: TestOpenFDWritesRawFrame
--- PASS: TestOpenFDShortBufferDoesNotConsumePacket
--- PASS: TestOpenFDDuplicatesDescriptor
--- PASS: TestOpenFDCloseUnblocksRead
--- PASS: TestPlatformMatrixContract
--- PASS: TestPlatformCIContract
--- PASS: TestPlatformBuildTagContract
--- PASS: TestPlatformAcceptanceAssetsContract
--- PASS: TestAndroidCriticalPathE2EAssetsContract
--- PASS: TestAndroidEmulatorE2EContract
--- PASS: TestWintunBurstLoopPreservesPackets
```

x86_64 模拟器关键路径（P42）：

```text
$ emulator -avd ci35 -no-window -no-audio -no-boot-anim \
    -gpu swiftshader_indirect -no-snapshot -wipe-data -accel on
$ scripts/e2e-android-emulator.sh --skip-build --timeout 120 --traffic-timeout 60
==> device: Google ATD built for x86_64 Android 15 (SDK 35, x86_64)
PASS start: started engine around fd=110
PASS tunnel: tunnel ready fd=110 rebuild=false reconnect=false running=true mtu=1500
PASS traffic: traffic probe complete sent=2000 before_packets=5 packets=3980 bytes=4086652 forwarded=true
PASS statusJSON: running=true
PASS disconnect: disconnected engine running=true last_error=runner.run: read tun:android0: file already closed
PASS stream loss: traffic probe complete sent=2000 before_packets=3980 packets=3980 bytes=4086652 forwarded=false
PASS reconnect: reconnected engine around fd=117
PASS reconnect traffic: traffic probe complete sent=2000 before_packets=0 packets=1997 bytes=2044928 forwarded=true
PASS rebuild: rebuilt engine around fd=119
PASS stop: stopped engine running=false
e2e-android: PASS model=Google ATD built for x86_64 android=15 sdk=35 traffic_packets=3980 reconnect_traffic_packets=1997
```

小磁盘构建机复跑（P47，同一 AVD，1 GiB data image）：

```text
$ scripts/e2e-android-emulator.sh --skip-build \
    --apk android/app/build/outputs/apk/debug/app-debug.apk \
    --data-image /tmp/p47-userdata.img --partition-size 1024 --sdcard-size 64
==> preflight: APK has the x86_64 slice
==> preflight: 4121 MB free on /home/appen/.android/avd (floor 1524 MB)
PASS start: started engine around fd=110
PASS tunnel: tunnel ready fd=110 rebuild=false reconnect=false running=true mtu=1500
PASS traffic: traffic probe complete sent=2000 before_packets=5 packets=3753 bytes=3853296 forwarded=true
PASS statusJSON: running=true
PASS disconnect: disconnected engine running=true last_error=runner.run: read tun:android0: file already closed
PASS disconnected statusJSON: running=true
PASS stream loss: traffic probe complete sent=2000 before_packets=3753 packets=3753 bytes=3853296 forwarded=false
PASS reconnect: reconnected engine around fd=117
PASS reconnect traffic: traffic probe complete sent=2000 before_packets=0 packets=1998 bytes=2049156 forwarded=true
PASS rebuild: rebuilt engine around fd=119
PASS stop: stopped engine running=false
e2e-android: PASS model=Google ATD built for x86_64 android=15 sdk=35 traffic_packets=3753 reconnect_traffic_packets=1998
```

这是模拟器 PASS：覆盖 Android 15 上的 VPN app-op、`establish()`、fd 收发、
断流/重连、代际重建和停止；不覆盖 arm64 真机的厂商 ROM/内核差异、屏幕授权
弹窗和 Doze/绝对性能。

### 4.3 Android 待执行项

arm64 真机验收（`BLOCKED`）需要一台 arm64 设备或 arm64 模拟器：
`adb devices` 能找到设备，且 APK ABI 与设备匹配。执行：

```bash
export ANDROID_HOME=/home/appen/android-sdk
export ANDROID_NDK_HOME=/home/appen/android-sdk/ndk/29.0.14206865
export ANDROID_SERIAL=<adb-serial>
scripts/e2e-android.sh
```

通过判据：脚本退出码 0，最后输出 `e2e-android: PASS model=... sdk=...`，并且
logcat 中依次出现：

```text
started engine around fd=...
tunnel ready ... running=true mtu=1500
traffic probe complete ... forwarded=true packets=...
smoke status {"running":true,...}
disconnected engine running=true last_error=...
traffic probe complete ... forwarded=false packets=...
reconnected engine around fd=...
tunnel ready ... reconnect=true running=true mtu=1500
traffic probe complete ... forwarded=true packets=...
rebuilt engine around fd=...
stopped engine running=false
```

首次安装需要人工授予 VPN 权限。完整判据与 Evidence 模板见
[`acceptance/android-e2e.md`](acceptance/android-e2e.md)。

本轮环境只有 x86_64 AVD（`ci35`），没有 arm64 设备/镜像；没有把 x86_64
模拟器启动后强行安装 arm64 APK，因此真机项保持 `BLOCKED`，不记 PASS。

## 5. 本轮执行环境

| 项 | 值 |
|---|---|
| 主机 | Linux 5.15.0-139-generic x86_64 |
| 本轮复跑 | `p48-win-smoke-revive` @ `d2216df`；`scripts/smoke-windows-build.sh`，报告写入 `/tmp/opencode/p48-win-smoke-report.{md,json}` |
| P55 统一入口 | `p55-release-prep` @ `0ac5ecd`；`scripts/smoke-platforms.sh`，报告写入 `dist/platform-smoke-report.{md,json}` |
| Go | `go1.23.1 linux/amd64` |
| JDK | OpenJDK 17.0.15 |
| Android SDK | `/home/appen/android-sdk`（platforms 34/35，build-tools 34.0.0/35.0.0） |
| Android NDK | `/home/appen/android-sdk/ndk/29.0.14206865` |
| Gradle | wrapper 8.9（首次下载），Android Gradle Plugin 8.5.2 |
| adb | `/home/appen/android-sdk/platform-tools/adb`；`adb devices` 可见 `emulator-5554`（Google ATD x86_64，Android 15 / SDK 35） |
| 模拟器 | `~/.android/avd/ci35.avd`（x86_64，`/dev/kvm` 可用），P42 用 headless + `-wipe-data` 启动 |
| 缺失 | Windows 主机、Wine、PowerShell、`wintun.dll`、管理员权限、arm64 设备/模拟器 |

## 6. 复现命令与全量结果

```bash
export PATH=/usr/local/go/bin:$PATH
export ANDROID_HOME=/home/appen/android-sdk
export ANDROID_NDK_HOME=/home/appen/android-sdk/ndk/29.0.14206865
export GOPROXY=https://goproxy.cn,direct

# 主机通用门禁
gofmt -l .                       # 无输出
go build ./...                   # ok
go vet ./...                     # ok
go test ./... -count=1           # 24 packages ok, 0 FAIL

# Windows 自动可执行项（build/vet/测试编译/PE/zip/JSON 报告）
scripts/smoke-windows-build.sh
# 或只跑编译/PE/主机侧测试：scripts/smoke-windows-build.sh --no-release   # PASS

# P55 统一入口：Windows 构建机 + Android build/vet/测试编译/AAR
scripts/smoke-platforms.sh
# 只跑一侧：scripts/smoke-platforms.sh --windows / --android
# 需要模拟器/真机时显式选择：--android-emulator / --android-serial <serial>

# Android 交叉编译与测试编译
GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build ./...
GOOS=android GOARCH=arm64 CGO_ENABLED=0 go vet ./...
GOOS=android GOARCH=arm64 CGO_ENABLED=0 go test -exec=true -count=1 ./...

# Android 产物（arm64+amd64）
ANDROID_TARGETS=android/arm64,android/amd64 scripts/build-android-aar.sh
(cd android && ./gradlew :app:assembleDebug --no-daemon)

# Android x86_64 模拟器关键路径（启动/复用 AVD → 安装 → 8 阶段断言）
scripts/e2e-android-emulator.sh --timeout 120 --traffic-timeout 60
```

结果汇总：

| 检查 | 结果 |
|---|---|
| `gofmt -l .` | PASS（无输出） |
| `go build ./...` | PASS |
| `go vet ./...` | PASS |
| `go test ./... -count=1` | PASS（24 包，0 FAIL） |
| `scripts/smoke-windows-build.sh` | PASS（P65 复跑：W1–W6/W8；W7 BLOCKED；Wine SKIP；zip 打包 PASS） |
| `scripts/smoke-platforms.sh`（P55 / P65） | PASS_WITH_BLOCKED（Windows W1–W6/W8；W7 BLOCKED；Android A1/A2/A5/A8；A10 BLOCKED） |
| `GOOS=android GOARCH=arm64 go build ./...` | PASS |
| `GOOS=android GOARCH=arm64 go vet ./...` | PASS |
| `GOOS=android GOARCH=arm64 go test -exec=true ./...` | PASS（24 包测试编译） |
| AAR 构建（双 ABI） | PASS |
| demo APK 构建（双 ABI） | PASS |
| `scripts/e2e-android-emulator.sh` | PASS（x86_64 模拟器 8 阶段） |

## 7. 当前结论与解除条件

### 7.1 可以确认

- Windows 的构建、静态检查、测试编译、PE 头、版本嵌入和发布 zip 布局在
  当前构建机通过；Wintun fake-ring 数据路径和包边界有主机侧测试。
- P43 额外证明 windows/amd64 构建确实选中 `open_windows.go` 与
  `system_windows.go`、链接了 pinned 的 `golang.zx2c4.com/wintun`，并把
  PowerShell 操作脚本的参数/断言纳入静态检查；结果同时写入
  `dist/windows-smoke-report.json`。
- P48 在 `origin/main` `d2216df` 上重新执行同一脚本，W1–W6/W8 仍 PASS，
  W7 仍 BLOCKED、Wine 仍 SKIP；新 zip 为 4,072,394 B、SHA-256
  `04c840ccce5afbb44e31719765e41e34977deeb6b0f4d05bf577877ebd1a8a7c`，
  证明 P43/P44 的自动冒烟在主干基线上仍可复现。
- P55 用 `scripts/smoke-platforms.sh` 把 Windows 与 Android 构建机检查收敛到
  一个可执行入口：Windows W1–W6/W8 PASS、W7 BLOCKED，Android `arm64`
  build/vet、测试编译和 AAR PASS，A8 未重跑、A10 仍 BLOCKED。0.4.0 门禁见
  [`release-checklist.md`](release-checklist.md)。
- P65 在 P64 合入后的 `origin/main` `6b02bff` 上复跑主线：Windows 验收为
  `PASS_WITH_BLOCKED`（W7 BLOCKED），Android x86_64 模拟器 8 阶段重新 PASS
  （`traffic_packets=3196`、`reconnect_traffic_packets=1998`）；A8 PASS，
  A9/A10 仍 `NOT RUN` / `BLOCKED`。记录见
  [`acceptance/p65-mainline-refresh.md`](acceptance/p65-mainline-refresh.md)。
- Android 的 `arm64` 构建、静态检查、测试编译、双 ABI AAR、demo APK 和主机侧
  fd/断流/重连关键路径通过；APK 版本与 ABI 符合预期。
- Android x86_64 模拟器（Android 15 / SDK 35）上的安装、VPN app-op、
  `VpnService.establish()`、隧道转发、断流/重连、fd 重建与停止在 P65 复跑中
  再次通过。
- 两个平台的相关文档、验收脚本和 Evidence 模板已齐备。

### 7.2 不能确认

- Windows 真实 Wintun 适配器上的包转发、指标增长和驱动/提权行为。
- Windows 原生 `go test ./...` / `smoke-windows.ps1` 的本机结果（由 CI 覆盖）。
- Android arm64 真机/厂商 ROM 上的 `VpnService.establish()`、屏幕授权弹窗、
  真机 TUN 收发、`onRevoke()`/Doze 生命周期和绝对性能。
- 与 fwdstack 的跨仓库上游转发（接口已预留，未实现）。

### 7.3 解除阻塞

| 待执行项 | 需要 | 执行入口 | 通过后回填 |
|---|---|---|---|
| Windows 真实 Wintun | Windows 10/11 x64、管理员、匹配架构的 `wintun.dll`、空闲 `10.99.0.0/24` | `scripts/e2e-windows.ps1` | `acceptance/platform-acceptance.md` §5 Evidence |
| Windows 原生测试 | Windows 主机（或 Wine） | `scripts/smoke-windows.ps1` / CI | 本页 W3、`acceptance/p29-win-smoke.md` |
| Android 真机 E2E | arm64 真机/模拟器、adb、VPN 授权 | `scripts/e2e-android.sh --serial <arm64>` | `acceptance/android-e2e.md` §6 Evidence |
| Android 性能 | 目标 arm64 设备、`taskset`/Perfetto、Doze 场景 | `PLATFORMS.md` §6 | 性能报告 + 硬件/ROM 信息 |

## 8. 相关文档

- 平台矩阵与安装/限制：[`docs/PLATFORMS.md`](PLATFORMS.md)
- Windows / Android 通用验收 Runbook：[`docs/acceptance/platform-acceptance.md`](acceptance/platform-acceptance.md)
- Android VpnService E2E 判据：[`docs/acceptance/android-e2e.md`](acceptance/android-e2e.md)
- Windows 构建/打包冒烟（P29）：[`docs/acceptance/p29-win-smoke.md`](acceptance/p29-win-smoke.md)
- Windows/Wintun 关键路径（P29）：[`docs/acceptance/p29-windows-e2e.md`](acceptance/p29-windows-e2e.md)
- 安装/升级/回滚冒烟：[`docs/platform-install-smoke.md`](platform-install-smoke.md)
- Windows/macOS 桌面端打包与产物清单：[`docs/desktop-packaging.md`](desktop-packaging.md)
- 发布门禁与产物：[`docs/RELEASE.md`](RELEASE.md)
