# tun-cake Windows / Android 兼容性收尾（P60）

> 日期：2026-12-13 · 分支 `p60-win-android-compat` · 基线提交 `8c3e1c1` · 版本 `0.4.0`
> 入口：`go test ./internal/tunio`、`go test ./mobile/tuncake ./tests/integration`、
> `scripts/acceptance-windows.sh`、`scripts/smoke-platforms.sh`、
> `scripts/build-android-aar.sh` + `gradlew :app:assembleDebug`
> 结果：构建机 **PASS_WITH_BLOCKED**；W7 `BLOCKED`、A9 `NOT RUN`、A10 `BLOCKED`

P60 在 0.4.0 基线上做 issue #10/#11 的平台路径收尾：只补 Windows/wintun 与
Android/VpnService fd 的边界处理和可执行证据，不改队列、整形、CLI 或版本号。
目标设备项没有升级；构建机、交叉编译和打包 PASS 都不等于真机 PASS。

## 1. Windows / wintun（issue #10）

### 1.1 本轮修复

| 项 | 问题 | 处理 | 测试 |
|---|---|---|---|
| W-C1 | 收到零长度 ring 包时 `Read` 会返回 `(0, nil)`，违反 `Device` 契约，空帧会进入 engine | 释放 ring slot、计 `RxErrors`、返回 `io.ErrNoProgress` | `TestWintunReadRejectsEmptyRingPacket` |
| W-C2 | `AllocateSendPacket` 若返回短 buffer，旧实现会发送截断帧并报告成功 | 校验 `len(packet) == len(p)`，短 slot 计 `TxErrors` 并返回 `errWintunShortRing`，不调用 `SendPacket` | `TestWintunWriteRejectsShortSendRing` |

两项都在 `internal/tunio/wintun.go`，用 `internal/tunio/wintun_test.go` 的 fake
session 在 Linux 主机执行，不需要 Wintun 驱动：

```bash
go test ./internal/tunio -run 'Wintun' -count=1 -v
```

结果：PASS（含既有包边界、短缓冲、满环、burst、事件与关闭用例）。

### 1.2 构建机与产物

```bash
scripts/acceptance-windows.sh
```

结果：**PASS_WITH_BLOCKED**，记录写入
[`../acceptance-windows.md`](../acceptance-windows.md)（分支
`p60-win-android-compat`、基线 `8c3e1c1`、版本 `0.4.0`）：

| 结果 | 检查 | 证据 |
|---|---|---|
| PASS | W0 tools | go1.23.1 linux/amd64；无 Wine |
| PASS | W1 platform-sources / cross-build / cross-vet | `open_windows.go` + `system_windows.go`，`windows/amd64` build/vet 退出码 0 |
| PASS | W2 test-compile | 23 个 `windows/amd64` 测试二进制 |
| PASS | W3/W6 host-tests | 主机侧 fake-ring + clock + contract 测试通过 |
| PASS | W4 daemon-pe / tunbench-pe | 两个 PE32+ amd64；daemon 内嵌 `0.4.0` |
| PASS | W5 package / package-zip / artifacts | zip 布局、双 exe、`WINDOWS.txt`；不含 `wintun.dll` |
| PASS | W6 wintun-module | `golang.zx2c4.com/wintun` pin 校验通过 |
| PASS | W8 windows-scripts | `smoke-windows.ps1` / `e2e-windows.ps1` 参数与断言存在 |
| SKIP | Wine tests | 本机未安装 Wine；原生执行仍由 `windows-latest` 覆盖 |
| BLOCKED | W7 real-wintun | 缺 Windows 10/11、管理员权限和匹配 `wintun.dll` |

W7 的手动验证入口保持为：

```powershell
# 在 Windows 10/11 x64 的管理员 PowerShell 中
.\scripts\e2e-windows.ps1 -TunCakeExe .\bin\tun-cake.exe -WintunDll .\wintun.dll
```

本机没有该环境，因此 W7 仍为 `BLOCKED`；只有目标机日志出现
`e2e-windows: PASS adapter=... packets=.../...` 才能回填为 PASS。

## 2. Android / VpnService fd（issue #11）

### 2.1 本轮修复

| 项 | 问题 | 处理 | 测试 |
|---|---|---|---|
| A-C1 | `OpenFD` 先 `dup` 再 `CloseOnExec`，中间存在 fd 被 `Runtime.exec` 子进程继承的窗口 | 改用 `F_DUPFD_CLOEXEC` 一次完成复制与 close-on-exec | `TestDupCloseOnExecSetsCloseOnExec`、`TestOpenFDDuplicateIsCloseOnExec`、`TestOpenFDDuplicateIsCloseOnExecContract` |
| A-C2 | fd 后端对空写返回 `(0, nil)`，与 Wintun 后端不一致 | 空写计 `TxErrors` 并返回 `io.ErrShortBuffer` | `TestOpenFDRejectsEmptyWrite` |

`OpenFD` 仍然只拥有自己的 duplicate：调用方的 `ParcelFileDescriptor` 不受
影响，`Close` 幂等并能解除阻塞中的 `Read`（既有
`TestOpenFDLifecycleContract` 继续覆盖）。

### 2.2 主机侧关键路径

```bash
go test ./mobile/tuncake ./tests/integration ./internal/tunio ./tests/contract -count=1
```

结果：全部 `ok`。覆盖：

| 范围 | 用例 | 结果 |
|---|---|---|
| fd 读写/所有权/CLOEXEC | `TestOpenFD*`、`TestDupCloseOnExecSetsCloseOnExec`、`TestOpenFDDuplicateIsCloseOnExecContract` | PASS |
| fd → engine → fd | `TestAndroidFDEngineSmoke` | PASS |
| 启动/状态/停止 | `TestServiceCriticalPath` | PASS |
| 断流/重连 | `TestReconnectAfterStreamLoss`、`TestDisconnectReconnectLifecycle` | PASS |
| fd 代际重建 | `TestEngineForwardsAcrossRebuild` | PASS |
| 平台契约 | `tests/contract` 全量 | PASS |

### 2.3 交叉编译与产物

```bash
export SMOKE_ANDROID_TARGETS=android/arm64,android/amd64
scripts/acceptance-android.sh
ANDROID_TARGETS=android/arm64,android/amd64 scripts/build-android-aar.sh
(cd android && ./gradlew :app:assembleDebug)
```

`scripts/acceptance-android.sh` 重新生成
[`../acceptance-android.md`](../acceptance-android.md)（P60 分支、基线 `8c3e1c1`、
`0.4.0`、`PASS_WITH_BLOCKED`；A8 SKIP、A10 BLOCKED）。双 ABI 产物由下面的
`ANDROID_TARGETS` 构建补齐：

结果：

| 项 | 结果 |
|---|---|
| A1 `android/arm64` build / vet | PASS（交叉编译） |
| A2 测试二进制编译 | PASS（交叉编译） |
| A5 AAR | PASS（4,379,529 B，双 ABI；`classes.jar` + `arm64-v8a`/`x86_64` `libgojni.so`） |
| A6 demo APK | PASS（12,506,689 B；`versionName=0.4.0`、`versionCode=7`、`arm64-v8a`+`x86_64`） |
| A8 x86_64 模拟器 | 本轮未重跑（构建机剩余磁盘不足以启动 1 GiB data image）；沿用 P47/P49 的 8 阶段 PASS，不升级为 arm64 证据 |
| A9 性能/Doze | **NOT RUN**（无 arm64 真机） |
| A10 arm64 真机授权与转发 | **BLOCKED**（无 arm64 设备/AVD） |

## 3. 状态与结论

| 项 | 状态 | 说明 |
|---|---|---|
| Windows 构建、测试编译、PE、zip | **PASS（交叉编译 + 打包）** | 本轮 `acceptance-windows.sh` 重新执行 |
| Windows 真实 Wintun（W7） | **BLOCKED** | 仍缺 Windows 主机、管理员和 DLL |
| Android 构建、fd 主机路径、AAR/APK | **PASS（主机/交叉编译/打包）** | 本轮新增 CLOEXEC 与空写保护 |
| Android 模拟器（A8） | **PASS（模拟器，沿用 P47/P49）** | 本轮未重跑，不作为 arm64 证据 |
| Android arm64 真机（A10） | **BLOCKED** | 无设备 |
| Android 性能/Doze（A9） | **NOT RUN** | 无设备与测量环境 |

issue #10/#11 仍保持 **open / preview**：P60 只收尾了可在构建机验证的平台
边界，没有把任何 `BLOCKED` / `NOT RUN` 写成 `PASS`。解除条件与回填位置见
[`../platform-closure.md`](../platform-closure.md) §5。

原始日志仅保存在 `/tmp/opencode/p60/`（不提交）：`platform-smoke.log`、
`win-accept.log`、`aar-build.log`、`apk-build.log`、
`android-accept-dual2.log`。
