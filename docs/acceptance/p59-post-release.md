# tun-cake 0.4.0 发布后回归（P59）

> 日期：2026-12-13 · 分支 `p59-post-release` · 基线提交 `5a0628d`（0.4.0 已发布）
> · 版本 `0.4.0`
> 入口：`go test ./tests/contract -count=1 -v`、
> `scripts/smoke-platforms.sh --no-android-aar --no-release`、
> `scripts/smoke-windows-build.sh --no-release`
> 结果：契约测试 **109/109 PASS**；Windows/Android 构建机冒烟
> `PASS_WITH_BLOCKED`（W7 `BLOCKED`，A10 `BLOCKED`，Wine/AAR/模拟器 `SKIP`）

本记录回答 0.4.0 正式发布后的一个问题：**已发布基线在 Windows/Android 上
是否仍然可构建、契约是否仍然成立？** 本轮只复跑既有检查，不改数据面、不改
版本号，也不把构建机 PASS 升级为目标机 PASS。

## 1. 范围与环境

| 项 | 值 |
|---|---|
| 发布基线 | `main` `5a0628d`（P58 0.4.0 正式发布核对已合入） |
| 本轮分支 | `p59-post-release` |
| 源码版本 | `0.4.0`（daemon/mobile/Android 未改动） |
| 主机 | Linux 5.15 x86_64 |
| Go | go1.23.1 linux/amd64 |
| Windows 交叉工具链 | `GOOS=windows GOARCH=amd64` build/vet/test 编译可用；无 Wine |
| Android 交叉工具链 | `GOOS=android GOARCH=arm64` build/vet/test 编译可用；无 Android SDK/NDK、无 gomobile、无 adb 设备 |

复跑分两条证据链：

1. **契约测试**：在 Linux 主机运行 `tests/contract` 全量用例，覆盖构建入口、
   文档状态词、平台矩阵、验收记录和发布门禁的静态契约。
2. **构建机冒烟**：`scripts/smoke-windows-build.sh` 交叉编译 Windows 目标、
   检查 PE/脚本并运行主机侧契约；`scripts/smoke-platforms.sh` 交叉
   build/vet/test 编译 Android arm64，并按环境把 AAR、模拟器和真机项记为
   `SKIP`/`BLOCKED`。

> `tests/contract/tun_windows_contract_test.go`（`//go:build windows`）和
> `tests/contract/tun_android_contract_test.go`（`//go:build android`）不会
> 在 Linux 主机执行；它们由下面的 Windows/Android test-compile 覆盖编译，
> 真正运行仍依赖 `windows-latest` CI、Wine 或目标设备。

## 2. 契约测试：109/109 PASS

```bash
go test ./tests/contract -count=1 -v
```

结果：`ok github.com/medivhc/tun-cake/tests/contract 2.608s`，109 个顶层用例
全部 `PASS`，0 个 `FAIL`。提交本记录后新增
`TestP59PostReleaseContract`，全量套件为 **110/110 PASS**、0 FAIL。其中与
Windows/Android 直接相关的 27 个用例：

| 范围 | 用例 | 结果 |
|---|---|---|
| Windows 构建/CI | `TestPlatformMatrixContract`、`TestPlatformBuildTagContract`、`TestPlatformCIContract`、`TestWindowsBuildSmokeAssetsContract`、`TestWindowsSmokeImplContract`、`TestWindowsSmokeHostTestsUseHostToolchain`、`TestWindowsSmokeMetricContract`、`TestP48WindowsSmokeReviveRecord` | 8/8 PASS |
| Windows 冒烟清单 | `TestPlatformSmokeChecklistContract`、`TestPlatformSmokeReferencedAssetsContract`、`TestPlatformAcceptanceAssetsContract`、`TestPlatformAcceptanceReportContract` | 4/4 PASS |
| Android 契约/模拟器 | `TestAndroidContractMatrix`、`TestAndroidContractReferencedAssets`、`TestAndroidCriticalPathE2EAssetsContract`、`TestAndroidE2EStatusLedgerContract`、`TestAndroidEmulatorBootIsBounded`、`TestAndroidEmulatorDataImageUsesItsOwnFilesystemForDiskGuard`、`TestAndroidEmulatorE2EContract`、`TestAndroidEmulatorPreflightFailsFast`、`TestAndroidEmulatorReuseDoesNotRequireEmulatorBinary`、`TestAndroidStreamLossProbeReportsUnreachableRoute` | 10/10 PASS |
| 验收看板/安装冒烟 | `TestAcceptancePlatformBoardContract`、`TestPlatformInstallSmokeChecklistContract`、`TestPlatformInstallSmokeVersionContract`、`TestP56PlatformClosureContract`、`TestP56WinAndroidAcceptance` | 5/5 PASS |

同一轮全量套件还覆盖 `TestP55ReleasePrepContract` 和
`TestP58ReleaseVerificationContract`，确认 0.4.0 的发布门禁、验收记录与
版本一致性没有被本轮文档改动破坏。

## 3. Windows 构建机回归

```bash
scripts/smoke-windows-build.sh --no-release \
  --report /tmp/opencode/p59/windows-smoke.md \
  --json /tmp/opencode/p59/windows-smoke.json
```

结果：**PASS**（1 个 BLOCKED 项；本机无 Wine）。逐项状态：

| 结果 | 检查项 | 证据 |
|---|---|---|
| PASS | W0 tools | go1.23.1 linux/amd64；`wine` 未安装 |
| PASS | W1 platform-sources | 选中 `open_windows.go` + `system_windows.go`，链接 wintun |
| PASS | W6 wintun-module | `golang.zx2c4.com/wintun` 版本固定，DLL 由运维提供 |
| PASS | W1 cross-build | `GOOS=windows GOARCH=amd64 go build ./...` |
| PASS | W1 cross-vet | `GOOS=windows GOARCH=amd64 go vet ./...` |
| PASS | W2 test-compile | 交叉编译 23 个 windows/amd64 测试二进制 |
| PASS | W3/W6 host-tests | 主机侧 fake-ring/clock/契约测试通过（linux/amd64） |
| PASS | W8 windows-scripts | `smoke-windows.ps1`、`e2e-windows.ps1` 关键 flag/token 存在 |
| PASS | W4 daemon-pe | PE32+ amd64，内嵌版本 `0.4.0` |
| PASS | W4 tunbench-pe | PE32+ amd64 |
| SKIP | W3/W6 wine-tests | 本机无 Wine；原生执行由 `windows-latest` CI 负责 |
| SKIP | W5 package / package-zip / artifacts | 本轮 `--no-release`，不重打发布物 |
| BLOCKED | W7 real-wintun | 需要 Windows 10/11 + 管理员 + 匹配的 `wintun.dll` |

W7 仍以 `scripts/e2e-windows.ps1` 在真实提升权限的 Windows 主机上运行；本轮
没有设备环境，保持 `BLOCKED`。

## 4. Android 构建机回归

```bash
scripts/smoke-platforms.sh --no-android-aar --no-release \
  --report /tmp/opencode/p59/platform-smoke.md \
  --json /tmp/opencode/p59/platform-smoke.json
```

结果：**`PASS_WITH_BLOCKED`**。逐项状态：

| 结果 | 检查项 | 证据 |
|---|---|---|
| PASS | A1 android-cross-build | `GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build ./...` |
| PASS | A1 android-cross-vet | `GOOS=android GOARCH=arm64 CGO_ENABLED=0 go vet ./...` |
| PASS | A2 android-test-compile | `go test -exec=true -count=1 ./...` 编译并装载全部测试二进制（含 `tun_android_contract_test.go`） |
| SKIP | A5 android-aar | 本机无 `ANDROID_HOME`/`ANDROID_SDK_ROOT` 与 gomobile；AAR 构建未执行 |
| SKIP | A8 android-emulator | 未传 `--android-emulator`；x86_64 AVD 未启动 |
| BLOCKED | A10 android-real-device | 无 `ANDROID_SERIAL`/真机；arm64 设备验收保持 `BLOCKED` |
| NOT RUN | A9 install/upgrade | 目标机安装/升级/回滚不在本轮范围，沿用 P58 的 `NOT RUN` |

`tun_fd`（`//go:build linux || android`）在主机契约套件中实际执行；Android
arm64 的 AAR、模拟器 8 阶段关键路径和真机性能不在本轮结论内，仍以
[`android-e2e.md`](../android-e2e.md) 与
[`platform-smoke-matrix.md`](../platform-smoke-matrix.md) 的既有证据为准。

## 5. 结论

- 0.4.0 发布后，Windows/Android 的构建、交叉编译和契约测试**没有回归**：
  主机契约 109/109 PASS，Windows 构建机 PASS，Android 构建机
  `PASS_WITH_BLOCKED`。
- 目标设备项没有被升级：W7、A10 仍 `BLOCKED`，Wine、AAR、模拟器在本机
  `SKIP`/未执行；需要对应环境时按入口脚本复跑并附证据。
- 本轮不修改引擎、队列、整形、CLI flag 或版本号；发布物仍以 P58 的
  `dist/` 核对结果为准。
- 原始日志与机器报告仅保存在 `/tmp/opencode/p59/`（不提交）：
  `contract.log`、`windows-smoke.md`、`windows-smoke.json`、
  `platform-smoke.log`。
