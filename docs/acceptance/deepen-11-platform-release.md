# Deepen-11：平台适配收尾与 TUN 数据面稳定性回归

> 分支：`deepen-11-platform-release` · 基线：`origin/main` `cd1cf6e`
> （P67 已合入）· 版本：`0.4.0`（未变更）
> 固定用例：`TestDeepen11PlatformReleaseContract`
> 关联：[Issue #10 W-30 Windows/wintun](https://github.com/medivhc/tun-cake/issues/10)、
> [Issue #11 W-31 Android VpnService fd](https://github.com/medivhc/tun-cake/issues/11)
> 证据：[Windows 冒烟](../acceptance-windows.md)、[Android 冒烟](../acceptance-android.md)、
> [TUN 验收脚本](../../scripts/e2e-tun.sh)、[长稳脚本](../../scripts/soak-tun.sh)

深化-11 在 P67 合入后的最新 `origin/main` 上重跑 Windows/Android 平台冒烟、
TUN 数据面验收与 quick soak，并修正 `docs/contract.md` 在 P67 合入后遗留的
外部契约文档漂移。只改文档、验收记录与契约测试，不改数据面、配置 schema、
CLI 默认值、指标名或版本号。

## 1. 基线

| 项 | 值 |
|---|---|
| `origin/main` | `cd1cf6e`（`merge: origin/p67-mainline-iter into main`） |
| 分支 | `deepen-11-platform-release` |
| 版本 | `0.4.0`（`cmd/tun-cake/main.go`、`mobile/tuncake`、Android `versionName`） |
| 宿主 | Linux 5.15.0-139-generic x86_64 |
| Go | go1.23.1 |
| 被验证的主机 | Linux 构建机 + x86_64 模拟器；**不是** Windows/arm64 目标机 |

## 2. 先修复 P67 合入后的契约文档漂移

在干净的 `origin/main` `cd1cf6e` 上先跑契约套件，`TestContractDocCoversSurface`
与 `TestP67ContractDocumented` 失败：`docs/contract.md` 没有列出
`tests/contract/cli_surface_contract_test.go`、`tests/contract/http_surface_contract_test.go`
和 `GET /metrics`、`GET /healthz`、`GET /status`。这不是运行时回归，而是
P67 契约测试要求的文档表面没有随代码入库。

修复只补文档表面：

| 漂移 | 修正 |
|---|---|
| 缺少子命令总览 | 增加 `version` / `status` / `flows` / `help` 的可观察入口 |
| 缺少 `-min-qlen`、`-sort` 契约 | 在查询参数表补退出码与枚举 |
| 缺少 HTTP 快速索引 | 明确 `/metrics`、`/healthz`、`/status`、`HEAD`、`405`、`404` 与 `no-store` |
| 缺少 surface 测试链接 | 指向 `cli_surface_contract_test.go`、`http_surface_contract_test.go` |

修复后 `TestContractDocCoversSurface` 与 `TestP67ContractDocumented` 均 PASS。
`docs/acceptance-windows.md` / `acceptance-android.md` 是每次验收重新生成的
文件，因此 `TestP65MainlineRefreshContract` 改为只固定生成记录的版本与状态
行；P65 的分支/提交与流量数字仍固定在
[`p65-mainline-refresh.md`](p65-mainline-refresh.md) 中。

## 3. Windows / wintun 验收（构建机）

命令：`scripts/acceptance-windows.sh`。记录：
[`docs/acceptance-windows.md`](../acceptance-windows.md)。结果
**PASS_WITH_BLOCKED**。

| 状态 | 项 | 证据 |
|---|---|---|
| PASS | W0 tools | go1.23.1 linux/amd64；Wine 未安装 |
| PASS | W1 platform-sources | `open_windows.go` + `system_windows.go`；wintun 已链接 |
| PASS | W1 cross-build / cross-vet | `windows/amd64` build/vet ok |
| PASS | W2 test-compile | 编译 23 个 `windows/amd64` 测试二进制 |
| PASS | W3/W6 host-tests | fake-ring + clock + contract（linux/amd64） |
| PASS | W8 windows-scripts | `smoke-windows.ps1` + `e2e-windows.ps1` 标志/令牌齐全 |
| PASS | W4 daemon-pe / tunbench-pe | PE32+ amd64；`0.4.0` 已内嵌 |
| SKIP | W3/W6 wine-tests | Wine 未安装；原生执行留给 `windows-latest` |
| PASS | W5 package / package-zip / artifacts | `tun-cake-0.4.0-windows-amd64.zip` 布局与 PE 检查通过 |
| **BLOCKED** | W7 real-wintun | 需要 Windows 10/11 + 管理员 + 匹配 `wintun.dll`；入口 `scripts/e2e-windows.ps1` |

## 4. Android / VpnService 验收（构建机 + x86_64 模拟器）

命令：

```sh
ANDROID_HOME="$HOME/android-sdk" \
ANDROID_AVD_HOME="$HOME/.android/avd" \
ANDROID_EMULATOR_DATA_IMAGE=/tmp/opencode/p65-avd-data.img \
ANDROID_EMULATOR_PARTITION_MB=1024 \
ANDROID_EMULATOR_MIN_FREE_MB=500 \
scripts/acceptance-android.sh --emulator
```

记录：[`docs/acceptance-android.md`](../acceptance-android.md)。结果
**PASS_WITH_BLOCKED**。

| 状态 | 项 | 证据 |
|---|---|---|
| PASS | A1 android-cross-build / cross-vet | `android/arm64` ok |
| PASS | A2 android-test-compile | ok |
| PASS | A5 android-aar | 2,155,631 B；6 个成员 |
| PASS | A8 android-emulator | Google ATD x86_64 / Android 15 / SDK 35，8 阶段全 PASS |
| **BLOCKED** | A10 android-real-device | 无 arm64 真机 / arm64 AVD；入口 `scripts/e2e-android.sh` |

模拟器关键路径：安装 → 启动 → 隧道 → 流量 → 断流 → 重连 → 流量 → 重建 →
停止。`traffic_packets=1998`、`reconnect_traffic_packets=1998`，
`bytes=2049156`，断流阶段 `forwarded=false`，重连后 `forwarded=true`。
这些数字来自 `dist/android-emulator-report.md`，模拟器 PASS 不升级为 A10。

## 5. TUN 数据面稳定性回归

### 5.1 真实 TUN 验收（`scripts/e2e-tun.sh acceptance`）

| 场景 | 结果 | 关键数字 |
|---|---|---|
| `shape` | **PASS** | 注入 2500 包；交付 2500 包 / 3,000,000 B；整形 1,003,861 B/s（配置 1,000,000 B/s，+0.4%）；peak backlog 1,486,800 B；`drops=0`、`ingress_drops=0` |
| `rtt` | **PASS** | `-interval 100ms`：tin0 5.0/100.0 ms，tin1 36.0/131.0 ms；`-interval 40ms`：tin0 5.0/40.0 ms，tin1 36.0/72.0 ms |
| `ecn` | **PASS** | ECT(0) 注入/交付 2000/2000；`ecn_marks=124`；`drops=0` |
| `buffer` | **PASS** | `-limit 100`：注入 2000，交付 240；`buffer_drops=1758`；`drops=1761`；peak backlog 120,000 B（=100 包）后 drain |

所有场景都在一次性 network namespace 中运行，未修改宿主路由表。

### 5.2 quick soak（`scripts/soak-tun.sh`，默认 profile）

| 指标 | 结果 | 门禁 |
|---|---|---|
| 时长 / 采样 | 114 s / 115 samples | quick |
| 代际 / 重连 | 4 generations / 147 reconnects | — |
| 发送包 | 271,554 | — |
| RSS | min 10,792 KiB / max 71,452 KiB / growth 43,600 KiB | budget 65,536 KiB，**PASS** |
| fd | 10，最大增长 0 | **PASS** |
| 线程 | max 19，最大增长 10 | **PASS** |
| 计数 | packets=85,643；bytes=102,764,688；drops=170,543；buffer=163,736；blue=2,280 | 无异常 |
| 流表 | final/active/idle = 0/0/0；peak=1024；peak_backlog=12,288,000 | 队列已排空 |

结论：`PASS: no memory, fd, thread, connection or queue-growth anomaly`。
quick soak 不是 24 小时门禁；24 小时证据仍需 `SOAK_PROFILE=full`。

## 6. Release notes 核对

`VERSION` 与三处版本引用保持 `0.4.0`，不新增 release-notes 文件。核对
[`docs/release-notes/0.4.0.md`](../release-notes/0.4.0.md) 的现状声明仍成立：

- 0.4.0 的产物布局、`versionCode=7`、升级/回滚说明未变化；
- W7（真实 Wintun）、A9（Android 性能/Doze）、A10（arm64 真机）仍未覆盖；
- 本轮只新增“deepen-11 复跑”附注与证据链接，不改写已发布内容。

## 7. 状态矩阵（未升级）

| 项 | 状态 | 说明 |
|---|---|---|
| Windows 构建机 / 打包 | PASS | 交叉 build/vet/test-compile、PE、zip |
| W7 真实 Wintun 转发 | **BLOCKED** | 缺 Windows 10/11 管理员主机与匹配 DLL |
| Android 构建机 / AAR | PASS | arm64 build/vet/test-compile、AAR 6 成员 |
| A8 x86_64 模拟器关键路径 | PASS | 8 阶段、`traffic_packets=1998` |
| A9 性能 / Doze | **NOT RUN** | 缺 arm64 真机与性能基线 |
| A10 arm64 真机 | **BLOCKED** | 缺 arm64 设备/AVD |
| 版本 | `0.4.0` | 未升级 |

## 8. 复现

```sh
scripts/acceptance-windows.sh
scripts/acceptance-android.sh --emulator   # 需要 Android SDK + AVD
scripts/e2e-tun.sh acceptance              # 需要 root/netns
scripts/soak-tun.sh                        # quick；24h 用 SOAK_PROFILE=full
go test ./tests/contract -run TestDeepen11PlatformReleaseContract -count=1
```

## 9. 非声明

- 构建机交叉编译、测试编译、打包、模拟器 PASS 都不等于 Windows/arm64
  目标机 PASS。
- 本记录不把 W7/A9/A10 的任何一项升级为 PASS，也不改变 `0.4.0` 的发布
  状态。
