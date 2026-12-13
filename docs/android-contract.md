# Android 关键路径契约 / 冒烟测试（P45）

> 日期：2026-12-13 · 分支 `p45-contract-android`
> 对照：[`android-e2e.md`](acceptance/android-e2e.md)（P27/P29 基线，P42 模拟器一键路径）
> 关联：[Issue #11 W-31 Android 支持：VpnService fd 接入](https://github.com/medivhc/tun-cake/issues/11)

本文把 Android 关键路径拆成 **8 个阶段**，逐阶段固定「触发 action → 稳定
logcat 证据 → 主机侧 Go 测试 → P42 模拟器结果 → arm64 真机状态」。真机脚本
仍以 [`scripts/e2e-android.sh`](../scripts/e2e-android.sh) 为准；本文只负责
契约矩阵、状态口径和可执行入口，不重复完整验收步骤。

## 1. 契约范围与状态口径

契约覆盖三层，避免「脚本 token 改了、Go 测试没改、文档仍写 PASS」：

1. **Android smoke action 契约**：demo Activity 导出的 7 个 `SMOKE_*`
   action 与 `TunCakeVpnService` 的稳定日志 token。
2. **主机侧数据路径冒烟**：用 socketpair 代替 `VpnService` fd，执行
   `Start/StatusJSON/Disconnect/Rebuild/Stop`，CI 无需 Android 设备。
3. **验收资产契约**：真机脚本、x86_64 模拟器包装脚本、文档和测试名称必须
   同时存在，任一侧改名都会让契约测试失败。

状态口径固定为以下四种，文档与矩阵只使用这些值：

| 状态 | 含义 |
|---|---|
| `PASS（主机/CI）` | 在 Linux 主机通过 Go 测试复现的数据路径，不含 Android 系统集成 |
| `PASS（模拟器）` | 在 x86_64 AVD 上由脚本断言完整 8 阶段；不替代 arm64 真机 |
| `NOT RUN（arm64 真机）` | 当前环境没有 arm64 设备，或尚未回填 Evidence |
| `BLOCKED` | 缺少必要环境/权限，连主机侧或模拟器路径都无法执行 |

## 2. 关键路径阶段矩阵

| # | 阶段 | 触发 action | 稳定 logcat 证据 | 主机侧契约/冒烟测试 | P42 模拟器 | arm64 真机 |
|---|---|---|---|---|---|---|
| S1 | service start | `SMOKE_START` | `started engine around fd=` | `mobile/tuncake.TestServiceCriticalPath` | `PASS（模拟器）` | `NOT RUN（arm64 真机）` |
| S2 | tunnel attach | `SMOKE_START` | `tunnel ready ... running=true mtu=1500` | `mobile/tuncake.TestServiceCriticalPath` | `PASS（模拟器）` | `NOT RUN（arm64 真机）` |
| S3 | traffic forwarding | `SMOKE_TRAFFIC` | `traffic probe complete ... forwarded=true` | `TestServiceCriticalPath` + `tests/integration.TestAndroidFDEngineSmoke` | `PASS（模拟器）` | `NOT RUN（arm64 真机）` |
| S4 | status snapshot | `SMOKE_STATUS` | `smoke status {"running":true,...}` | `mobile/tuncake.TestServiceCriticalPath` | `PASS（模拟器）` | `NOT RUN（arm64 真机）` |
| S5 | stream loss | `SMOKE_DISCONNECT` | `disconnected engine running=true last_error=...` | `mobile/tuncake.TestReconnectAfterStreamLoss` | `PASS（模拟器）` | `NOT RUN（arm64 真机）` |
| S6 | reconnect | `SMOKE_RECONNECT` | `reconnected engine around fd=` + `tunnel ready ... reconnect=true` | `mobile/tuncake.TestReconnectAfterStreamLoss` | `PASS（模拟器）` | `NOT RUN（arm64 真机）` |
| S7 | fd rebuild | `SMOKE_REBUILD` | `rebuilt engine around fd=` + `tunnel ready ... rebuild=true` | `mobile/tuncake.TestEngineForwardsAcrossRebuild` | `PASS（模拟器）` | `NOT RUN（arm64 真机）` |
| S8 | clean stop | `SMOKE_STOP` | `stopped engine running=false` | `TestServiceCriticalPath` + `TestDisconnectReconnectLifecycle` | `PASS（模拟器）` | `NOT RUN（arm64 真机）` |

补充判据：

- **S3/S5**：断流后再次 `SMOKE_TRAFFIC` 必须报告 `forwarded=false`，证明
  「supervisor 还活着」不等于「数据面还能转发」。
- **S4/S6/S7**：`StatusJSON` 必须与 UI 状态面板同源；断流时 `running:true`
  且 `last_error` 非空，重连/重建后 `last_error` 清空。
- **S7**：`TestEngineForwardsAcrossRebuild` 额外断言重建后 `status.fd` 指向
  新 fd、`tun`/`mtu` 配置不丢，新代际继续回环。
- **S8**：停止后 `StatusJSON.running=false`，且主动关闭 fd 产生的读错误不得
  残留到 `last_error`。

## 3. 主机侧契约/冒烟测试清单

| 测试 | 位置 | 固定的行为 |
|---|---|---|
| `TestServiceCriticalPath` | [`mobile/tuncake/critical_path_test.go`](../mobile/tuncake/critical_path_test.go) | S1/S2/S3/S4/S8：启动、fd/status 字段、逐字节回环、`snapshot.global.packets` 增长、停止后 `running=false` |
| `TestReconnectAfterStreamLoss` | [`mobile/tuncake/reconnect_test.go`](../mobile/tuncake/reconnect_test.go) | S5/S6：`Disconnect` 后 supervisor 存活、失效 fd 不再暴露、`Rebuild(newFd)` 清错并恢复回环 |
| `TestDisconnectReconnectLifecycle` | [`mobile/tuncake/reconnect_test.go`](../mobile/tuncake/reconnect_test.go) | S8 的显式 Stop → Start 干净重连，以及停止态 `Disconnect` 为 no-op |
| `TestEngineForwardsAcrossRebuild` | [`mobile/tuncake/tuncake_test.go`](../mobile/tuncake/tuncake_test.go) | S7：新 fd 接管、配置保留、旧代际关闭错误被新引擎清除 |
| `TestAndroidFDEngineSmoke` | [`tests/integration/android_fd_smoke_test.go`](../tests/integration/android_fd_smoke_test.go) | S3 的最小数据面：`OpenFD -> engine -> OpenFD` |
| `TestAndroidOpenContract` | [`tests/contract/tun_android_contract_test.go`](../tests/contract/tun_android_contract_test.go) | Android 上 `tunio.Open` 必须返回 `ErrUnsupported` 并提示 `VpnService.establish() + OpenFD` |
| `TestAndroidCriticalPathE2EAssetsContract` | [`tests/contract/platform_contract_test.go`](../tests/contract/platform_contract_test.go) | 真机脚本 7 个 action、日志 token、主机测试名称与文档同步 |
| `TestAndroidEmulatorE2EContract` | [`tests/contract/android_emulator_contract_test.go`](../tests/contract/android_emulator_contract_test.go) | P42 双 ABI、headless AVD、`--auto-grant`、报告路径与 Makefile 入口 |
| `TestAndroidContractMatrix` | [`tests/contract/android_contract_matrix_test.go`](../tests/contract/android_contract_matrix_test.go) | 本文 8 阶段矩阵、状态口径和 action/token 不得与脚本漂移 |
| `TestAndroidContractReferencedAssets` | [`tests/contract/android_contract_matrix_test.go`](../tests/contract/android_contract_matrix_test.go) | 本文引用的 Go 测试、脚本和报告路径必须真实存在 |

## 4. 执行入口

主机侧（无需 Android SDK/设备）：

```bash
make android-contract
# 等价于：
go test -count=1 ./mobile/tuncake ./tests/integration ./tests/contract
```

只跑关键路径：

```bash
go test ./mobile/tuncake -run 'CriticalPath|Reconnect|Rebuild' -v -count=1
go test ./tests/integration -run AndroidFD -v -count=1
```

x86_64 模拟器（需要 `ANDROID_HOME`、`ANDROID_NDK_HOME`、`/dev/kvm` 和已创建的
AVD）：

```bash
make android-emulator-e2e
# 等价于 scripts/e2e-android-emulator.sh
```

arm64 真机（当前环境未执行）：

```bash
ANDROID_SERIAL=<serial> scripts/e2e-android.sh
```

脚本参数、授权兜底和 Evidence 模板见
[`android-e2e.md`](acceptance/android-e2e.md)；平台整体状态见
[`platform-smoke.md`](platform-smoke.md)。

## 5. 当前状态与缺口

| 范围 | 状态 | 证据 / 原因 |
|---|---|---|
| 主机侧 8 阶段 Go 数据路径 | `PASS（主机/CI）` | `go test ./mobile/tuncake ./tests/integration` 全绿 |
| x86_64 模拟器 8 阶段 | `PASS（模拟器）` | P42 在 Google ATD x86_64 / Android 15 / SDK 35（sdk=35）跑通，报告 `dist/android-emulator-report.md` |
| arm64 真机 8 阶段 | `NOT RUN（arm64 真机）` | 当前没有 arm64 设备；厂商 ROM/内核、屏幕授权弹窗、Doze/省电未覆盖 |
| 真实公网转发 | `NOT RUN（arm64 真机）` | demo 只把 `10.8.0.0/24` 路由进 TUN，traffic probe 验证的是 fd 回环计数 |

P42 模拟器关键输出（摘自
[`android-e2e.md`](acceptance/android-e2e.md)）：

```text
PASS start: started engine around fd=110
PASS tunnel: tunnel ready ... running=true mtu=1500
PASS traffic: traffic probe complete ... packets=3980 ... forwarded=true
PASS statusJSON: running=true
PASS disconnect: disconnected engine running=true ...
PASS stream loss: traffic probe complete ... forwarded=false
PASS reconnect: reconnected engine around fd=117
PASS reconnect traffic: traffic probe complete ... packets=1997 ... forwarded=true
PASS rebuild: rebuilt engine around fd=119
PASS stop: stopped engine running=false
```

因此本契约的结论是：**8 个阶段的 Go 数据路径和 x86_64 模拟器集成路径已
固定并可复跑；arm64 真机仍为 `NOT RUN`，不能用模拟器结果替代。** 解除
arm64 阻塞需要一台设备或带 self-hosted device 的 CI，然后按
[`android-e2e.md`](acceptance/android-e2e.md) 回填 Evidence。

## 6. 维护规则

新增或修改 Android 关键路径阶段时，必须同时更新：

1. `android/app/src/main/java/com/medivhc/tuncake/demo/MainActivity.kt` 的
   `ACTION_SMOKE_*` 与 `TunCakeVpnService` 的 logcat token；
2. `scripts/e2e-android.sh` 的断言和本文第 2 节矩阵；
3. 主机侧等价测试（`mobile/tuncake/*_test.go` 或
   `tests/integration/android_fd_smoke_test.go`）；
4. 本文件第 3 节测试清单和 `tests/contract/android_contract_matrix_test.go`。

只改其中一层会让 `make android-contract` 失败，这是有意为之。
