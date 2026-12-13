# Android VpnService E2E 验收（P27 / P29 / P42 / P44 / issue #11）

> 日期：2026-12-13 · 分支 `p53-android-regression`（P27 基线，P29 补断流/重连，
> P42 增加 x86_64 AVD 一键执行，P44 整理 issue #11 覆盖清单，
> P46/P47 加固模拟器前置检查与小磁盘实跑，P53 做回归汇总，P49 在 `main`
> 复跑并修复断流探测的路由失效边界）
> 关联：[Issue #11 W-31 Android 支持：VpnService fd 接入](https://github.com/medivhc/tun-cake/issues/11)
> issue #11 的已覆盖/未覆盖清单与下一步：
> [`docs/android-e2e.md`](../android-e2e.md)
>
> 目标：把「VPN service 启动 → 隧道建立 → 流量转发 → 断流 → 重连」固定成
> 可复现的冒烟，并区分 x86_64 模拟器 PASS 与 arm64 真机待验收。P27 先固定
> 启动/转发/重建/停止，P29 补上断流与重连，P42 增加 x86_64 AVD 一键执行。

## 1. 关键路径与判据

`scripts/e2e-android.sh` 通过 demo Activity 的导出 smoke action 驱动同一条
UI 路径，不依赖 `uiautomator` 坐标点击：

| 阶段 | 触发 | 稳定 logcat 证据 | 通过判据 |
|---|---|---|---|
| service start | `SMOKE_START` / Start 按钮 | `started engine around fd=...` | `Tuncake.start()` 返回且状态 `running:true` |
| tunnel attach | 同上 | `tunnel ready ... running=true mtu=1500` | supervisor 已接管 VpnService fd |
| traffic forwarding | `SMOKE_TRAFFIC` / Traffic 按钮 | `traffic probe complete ... forwarded=true` | `snapshot.global.packets` 比发送前增长 |
| status snapshot | `SMOKE_STATUS` | `smoke status {"running":true,...}` | 状态面板同源 JSON 可读 |
| stream loss | `SMOKE_DISCONNECT` / Disconnect 按钮 | `disconnected engine running=true last_error=...` | supervisor 仍存活、当前 fd 失效；再次 Traffic 必须 `forwarded=false` |
| reconnect | `SMOKE_RECONNECT` / Reconnect 按钮 | `reconnected engine around fd=...` + `tunnel ready ... reconnect=true` | 新 fd 接管，`last_error` 清空，Traffic 恢复 `forwarded=true` |
| fd rebuild | `SMOKE_REBUILD` / Rebuild fd 按钮 | `rebuilt engine around fd=...` + `tunnel ready ... rebuild=true` | 新代际 fd 接管，配置不丢 |
| clean stop | `SMOKE_STOP` / Stop 按钮 | `stopped engine running=false` | 前台服务停止、无残留错误 |

traffic 证据里的 `packets=` 是 tun-cake `snapshot.global.packets`，即引擎从
VpnService fd 读入并写回 TUN 的包数；`forwarded=true` 表示计数在探测窗口内
确实增长。它验证的是 in-place qdisc 数据路径，不是公网转发。

`running` 表示 **supervisor 仍存活**，不等于数据面可用。断流阶段
`Tuncake.disconnect()` 会关闭当前 device、把存的 fd 置为无效；supervisor
继续重试 Open，所以 `running:true` 且 `last_error` 非空。此时 Traffic 探针
必须报告 `forwarded=false`；重连阶段由 `VpnService.establish()` 生成新 fd 并
调用 `Tuncake.rebuild(newFd)`，新引擎建立后 `last_error` 清空、计数从新代际
重新开始。

## 2. 前置条件

- Android SDK + NDK、JDK 17、可用的 Gradle（仓库自带 wrapper）。
- `adb` 可访问的 arm64 真机或模拟器；多设备时设置 `ANDROID_SERIAL`。
- 首次安装需要人工授予 VPN 权限（系统弹窗）。授权在应用内持久化，后续
  自动化运行通常不再弹窗。
- 示例只把 `10.8.0.0/24` 路由进 TUN，不会劫持整机流量。

构建步骤详见 [`android/README.md`](../../android/README.md)：先跑
`scripts/build-android-aar.sh` 生成 AAR，再 `(cd android &&
./gradlew :app:assembleDebug)`。`e2e-android.sh` 默认会执行这两步。

## 3. 一键执行

```bash
export ANDROID_HOME=$HOME/Android/Sdk
export ANDROID_NDK_HOME=$ANDROID_HOME/ndk/<version>
export ANDROID_SERIAL=<adb-serial>        # 多设备时必需

scripts/e2e-android.sh
```

常用选项：

| 选项 | 用途 |
|---|---|
| `--apk <path>` | 安装已有 debug APK，跳过构建 |
| `--skip-build` | 不构建，但要求 APK 已存在 |
| `--traffic-timeout <s>` | 等待转发票数增长的超时（默认 60s） |
| `--no-traffic` | 只验证启动/隧道，不验证转发 |
| `--no-reconnect` | 跳过断流/重连阶段（默认执行） |
| `--no-rebuild` | 跳过 fd 重建代际 |
| `--no-stop` | 结束后保持 VPN 运行 |
| `--auto-grant` | 先尝试 `appops set <pkg> ACTIVATE_VPN allow`；并非所有 ROM 有效 |

成功时最后一行形如：

```text
e2e-android: PASS model=Pixel Android 14 sdk=34 traffic_packets=2000 \
reconnect_traffic_packets=2000 ...
```

任一步失败都会以非零退出，并打印最近的 `TunCakeVpnService` /
`TunCakeDemo` logcat。首次授权仍未完成时，脚本会等待
`started engine around fd=` 直到 `--timeout`。

### 3.1 断流与重连

P29 在关键路径中增加两段可脚本化阶段：

```text
SMOKE_DISCONNECT -> disconnected engine running=true last_error=...
                 -> SMOKE_TRAFFIC 必须 traffic probe complete ... forwarded=false
SMOKE_RECONNECT  -> reconnected engine around fd=...
                 -> tunnel ready ... reconnect=true
                 -> SMOKE_TRAFFIC 必须 traffic probe complete ... forwarded=true
```

断流由 `TunCakeVpnService.ACTION_DISCONNECT` 触发：`Tuncake.disconnect()` 关闭
当前 device、把 fd 置为无效，但保留 supervisor 和前台服务。脚本随后读取
`SMOKE_STATUS`，要求 `"running":true`（supervisor 仍在重试），并发送一次
Traffic；因为 fd 已失效，探针必须在 8 秒窗口后报告 `forwarded=false`。
这证明断流不是“看起来断了但计数还在涨”。

重连由 `ACTION_RECONNECT` 触发：`VpnService.establish()` 重新取得 fd，
`Tuncake.rebuild(newFd)` 接管新代际。脚本等待 `reconnected engine around fd=`
和 `tunnel ready ... reconnect=true`，再发送一次 Traffic 并要求
`forwarded=true` 且 `packets>0`。最后仍执行 Rebuild fd 与 Stop，覆盖代际替换
和干净退出。

### 3.2 人工兜底

若 ROM 禁止 `am start` 注入 action，或授权弹窗无法自动化：

1. 手动打开 demo，点 **Start** 并授权；
2. 点 **Traffic**，确认状态面板 `snapshot.global.packets` 增长；
3. 点 **Disconnect**，确认 `running:true`、`last_error` 非空；再点 **Traffic**，
   确认计数不再增长（`forwarded=false`）；
4. 点 **Reconnect**，确认 `last_error` 清空；再点 **Traffic**，确认计数恢复增长；
5. 点 **Rebuild fd**，确认 `last_error` 为空且计数从新代际开始；
6. 点 **Stop**，确认 `running:false`、前台通知消失；
7. 用 `adb logcat -s TunCakeVpnService TunCakeDemo` 和状态面板截图作为证据。

### 3.3 x86_64 模拟器一键路径（P42）

没有 arm64 真机时，可以用 x86_64 AVD 跑同一条关键路径。包装脚本会构建
`android/arm64,android/amd64` 双 ABI AAR/APK、启动 headless 模拟器、授予
VPN app-op，然后复用 `scripts/e2e-android.sh` 的断言：

```bash
export ANDROID_HOME=$HOME/Android/Sdk
export ANDROID_NDK_HOME=$ANDROID_HOME/ndk/<version>
export ANDROID_AVD=ci35                 # 默认值；需要已创建的 x86_64 AVD

scripts/e2e-android-emulator.sh
make android-emulator-e2e                # 等价入口
```

脚本要求 `/dev/kvm`（缺失时会降级为软件模拟并显著变慢），默认执行
`-wipe-data` 以保证全新安装，并在结束时关闭它启动的模拟器；用
`--keep-emulator` 或 `--no-wipe` 可保留现场。报告写入
`dist/android-emulator-report.md`，同目录保留 `.emulator.log` 与 `.e2e.log`。

启动模拟器之前脚本先做两项 preflight：构建/检查 APK 是否含
`lib/x86_64/libgojni.so`，并检查 AVD 所在文件系统的可用空间。磁盘下限默认
`7400 MB`（AVD 首次创建 userdata 的实测需求约 `7.4 GB`），可用
`--min-free-mb <mb>` 或 `ANDROID_EMULATOR_MIN_FREE_MB` 调整，传 `0` 可关闭。
因此缺 ABI 或磁盘不足会在几秒内失败并打印实际可用 MB，不会留下半初始化的
AVD；低于下限时仍应把模拟器复跑记录为 `BLOCKED`，而不是 `PASS`。

P47（2026-12-13）在只有约 4 GB 空闲磁盘的构建机上实际复跑了关键路径。默认
AVD 的 `<temp>` userdata 需要约 7.4 GB，因此改用显式 1 GiB userdata 镜像和
64 MiB sdcard；脚本在指定 `--data-image` 时把默认磁盘下限自动降到
`partition + 500 MB`：

```bash
scripts/e2e-android-emulator.sh \
  --data-image /tmp/p47-userdata.img \
  --partition-size 1024 \
  --sdcard-size 64 \
  --skip-build \
  --apk android/app/build/outputs/apk/debug/app-debug.apk
```

`--data-image` 会把 `-data`、`-partition-size` 和 `-sdcard` 传给 emulator；
显式 `--min-free-mb` 仍优先。小分区只是构建机绕过，不改变目标机验收；默认的
`7400 MB` 下限和真实 arm64 设备要求不变。

2026-12-13 在 Google ATD x86_64 / Android 15 / SDK 35 上的实际结果：

```text
==> device: Google ATD built for x86_64 Android 15 (SDK 35, x86_64)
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
e2e-android: PASS model=Google ATD built for x86_64 android=15 sdk=35 \
traffic_packets=3980 reconnect_traffic_packets=1997
```

P47 在同一个 AVD 上用 1 GiB data image 全新安装复跑（`-wipe-data`）：

```text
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
e2e-android: PASS model=Google ATD built for x86_64 android=15 sdk=35 \
traffic_packets=3753 reconnect_traffic_packets=1998
```

P47 第一次脚本内全新启动时，重连后的第一次流量探测没有看到计数增长
（`packets=2001` 且 `forwarded=false`），同一 AVD 重新执行后即恢复为
`forwarded=true`。为避免把 `VpnService.establish()` 之后的短暂路由/接口
settle 误判为回归，`scripts/e2e-android.sh` 对重连后的流量探测做最多 3 次、
每次间隔 2 秒的有限重试；三次都失败仍然报错。该重试已由
`TestAndroidEmulatorE2EContract` 固定。

P53（2026-12-13）对上述结果做回归汇总，并补两条 preflight 边界：
`--serial` 复用已连接设备时不再要求 emulator 二进制/AVD；指定
`--data-image` 时磁盘守卫改为检查镜像所在文件系统，而不是默认 AVD home。
两条用例见 `tests/contract/android_emulator_boundaries_test.go`，本轮未重跑
设备，模拟器 PASS 证据沿用 P47，arm64 真机仍为 `BLOCKED`；完整结论见
[`p53-android-regression.md`](p53-android-regression.md)。

P49（2026-12-13）在 `main` `d2216df` 上按同一小磁盘路径复跑。第一次运行时
断流后的负向流量探测复现了一个新边界：`Disconnect()` 关闭 fd 后，Android
有时会同时移除 demo 的 `10.8.0.0/24` 路由，`sendto` 直接返回
`ENETUNREACH`，旧 demo 只记录 `traffic probe failed`，脚本等不到
`traffic probe complete ... forwarded=false` 而超时。修复后 demo 对每个
datagram 的发送错误计数，失败也继续读取全局计数并输出
`traffic probe complete ... send_errors=N ... forwarded=...`；脚本仍要求
`forwarded=false`，所以“路由已拆、计数未增长”能被判定为断流成功，而不是
把发送失败误报成数据面回归。修复后的两次复跑均 PASS：

```text
PASS start: started engine around fd=110
PASS tunnel: tunnel ready fd=110 rebuild=false reconnect=false running=true mtu=1500
PASS traffic: traffic probe complete sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
PASS statusJSON: running=true
PASS disconnect: disconnected engine running=true last_error=device.open: tuncake: disconnected, waiting for Rebuild
PASS disconnected statusJSON: running=true
PASS stream loss: traffic probe complete sent=2000 send_errors=0 before_packets=1998 packets=1998 bytes=2049156 forwarded=false
PASS reconnect: reconnected engine around fd=115
PASS reconnect traffic: traffic probe complete sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
PASS rebuild: rebuilt engine around fd=119
PASS stop: stopped engine running=false
e2e-android: PASS model=Google ATD built for x86_64 android=15 sdk=35 \
traffic_packets=1998 reconnect_traffic_packets=1998
```

修复前失败轮次的 logcat 关键行（`fd=110`、`before_packets=2020`）：

```text
E/TunCakeDemo: traffic probe failed
E/TunCakeDemo: java.io.IOException: sendto failed: ENETUNREACH (Network is unreachable)
e2e-android: stream-loss traffic probe did not finish within 60s
```

这说明失败不是 VPN 数据面回退，而是负向探测把“路由已消失”当成了未完成；
修复后用 `send_errors` 保留这一证据。`TestAndroidStreamLossProbeReportsUnreachableRoute`
固定了日志契约。断流阶段其余断言、默认 7.4 GB AVD 路径和 arm64 真机要求不变。

这是**模拟器 PASS**：它证明 VpnService fd、系统 VPN 授权（app-op）、
`establish()`、引擎收发、断流/重连和代际重建在 Android 15 上可自动执行；
它不覆盖 arm64 真机、厂商 ROM/内核、真实 Doze/省电和屏幕授权弹窗。

## 4. 主机侧可复现检查（CI 可执行）

没有设备时仍可在 Linux 主机复现同一条 Go 数据路径：

```bash
# facade + session + engine + fd 后端的关键路径 + 断流/重连
go test ./mobile/tuncake -run 'CriticalPath|Reconnect' -v -count=1

# OpenFD -> engine -> OpenFD 的最小帧回环
go test ./tests/integration -run AndroidFD -v -count=1

# android/arm64 全量构建与测试编译（不能执行）
GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build ./...
GOOS=android GOARCH=arm64 CGO_ENABLED=0 go test -exec=true -count=1 ./...
```

`TestServiceCriticalPath` 覆盖 start、statusJSON、包回环、计数增长和 stop；
`TestReconnectAfterStreamLoss` 覆盖断流后 supervisor 存活、`LastError` 暴露
故障、`Rebuild(newFd)` 后恢复回环；`TestDisconnectReconnectLifecycle` 覆盖
Stop → Start 的干净重连。它们使用 socketpair 代替 VpnService fd。这证明 Go
侧路径没有回归，但**不能替代**真实 `VpnService.establish()`、VPN 授权和内核
TUN 行为。

### 4.1 critical_path 覆盖矩阵

逐阶段的契约矩阵、状态口径和可执行入口见
[`android-contract.md`](../android-contract.md)；下表保留 P29/P42 的覆盖对照。

| 关键路径阶段 | 主机侧测试（CI 可执行） | 真机脚本断言 | 主机侧未覆盖 |
|---|---|---|---|
| service start | `mobile/tuncake.TestServiceCriticalPath`：`Start` 后 `Running` 为真、`StatusJSON.running=true` | `started engine around fd=...` | 系统 VPN 授权弹窗、前台服务/通知 |
| tunnel attach | 同一测试通过 `OpenFD` 接入 socketpair，校验 `tun`/`mtu` | `tunnel ready ... running=true mtu=1500` | `VpnService.establish()` 返回的真实 fd |
| traffic forwarding | `TestServiceCriticalPath` 逐字节回环 + `snapshot.global.packets` 增长；`tests/integration.TestAndroidFDEngineSmoke` 覆盖 `OpenFD→engine→OpenFD` | `traffic probe complete ... forwarded=true packets=N` | 真实 TUN/驱动、路由、Doze/省电 |
| status snapshot | `TestServiceCriticalPath` 解析与 UI 同源的 `StatusJSON` | `smoke status {"running":true,...}` | Android UI 线程与状态面板 |
| stream loss | `TestReconnectAfterStreamLoss`：`Disconnect()` 后 `Running()==true`、`LastError()!=""`、状态不暴露失效 fd | `disconnected engine running=true`；再次 Traffic `forwarded=false` | 系统撤销 VPN、Doze/省电、真实 fd 失效时机 |
| reconnect | `TestReconnectAfterStreamLoss`：`Rebuild(newFd)` 后 `LastError()==""` 并再次回环；`TestDisconnectReconnectLifecycle` 覆盖 Stop→Start | `reconnected engine around fd=...` + `reconnect=true` + `forwarded=true` | `VpnService.establish()` 时机、系统重连策略 |
| fd rebuild | `mobile/tuncake.TestEngineForwardsAcrossRebuild`：新 fd 回环、旧代际关闭、`LastError` 清空 | `rebuilt engine around fd=...` + `rebuild=true` | Android 侧 fd 替换时机与系统生命周期 |
| clean stop | `TestServiceCriticalPath`：`Stop` 后 `Running()==false`、`LastError()==""` | `stopped engine running=false` | 前台服务/通知清理 |

结论：主机侧覆盖 **8 个阶段的 Go 数据路径**（其中 stream loss/reconnect 与
rebuild 由独立测试覆盖），真机脚本覆盖 **8 个阶段的 Android 集成**；P42 又用
同一脚本在 x86_64 Android 15 模拟器上跑通了这 8 个阶段。模拟器能证明授权
app-op、`VpnService.establish()`、fd 收发和系统生命周期，但仍不能替代 arm64
真机的驱动/ROM、屏幕授权弹窗和 Doze 行为。当前没有 arm64 设备，所以不能把
模拟器 PASS 当作 arm64 真机 PASS。

## 5. 当前执行环境与阻塞点（2026-12-13）

P44（`cl-w08`）只做 issue #11 覆盖清单整理；尝试复用 P42 APK 复跑时，构建机
可用磁盘约 4.9 GB，低于 AVD 首次创建 userdata 所需的 7.4 GB，模拟器在 boot
前退出，因此没有形成新的执行轮次。复跑空间要求与 `wait-for-device` 超时
问题见 [`docs/android-e2e.md`](../android-e2e.md) §1.1 / §4。

P42（`cl-w02`）执行环境已具备 Android SDK/NDK、`/dev/kvm` 与 x86_64 ATD
模拟器，并跑通了 §3.3 的完整关键路径：

```text
$ emulator -avd ci35      # x86_64, Android 15 / SDK 35, headless + KVM
$ scripts/e2e-android-emulator.sh --timeout 120 --traffic-timeout 60
...
e2e-android: PASS model=Google ATD built for x86_64 android=15 sdk=35 \
traffic_packets=3980 reconnect_traffic_packets=1997
```

因此 P42 把 Android 的**模拟器集成路径**从 `BLOCKED` 推进到可自动复跑：
安装、VPN app-op、`VpnService.establish()`、隧道转发、断流、重连、fd 重建
和停止都由脚本断言。剩余阻塞只针对 **arm64 真机**（厂商 ROM/内核、屏幕授权
弹窗、Doze/省电和绝对性能）。下表保留 P29 `cl-w13` 的历史环境记录与主机侧
证据，便于对照当时为什么只能给出主机 PASS。

### 5.1 P29 历史环境（cl-w13）

P29 执行环境没有 Android 工具链，也没有 adb 设备或模拟器：

```text
$ echo "$ANDROID_HOME" "$ANDROID_SDK_ROOT" "$ANDROID_NDK_HOME"
(empty)
$ command -v adb
(not found)
$ command -v emulator
(not found)
$ ls "$HOME/Android/Sdk"
(not found)
```

本轮实际执行并通过的主机侧命令：

```text
$ go test ./mobile/tuncake -run 'CriticalPath|Reconnect' -v -count=1
--- PASS: TestServiceCriticalPath (0.01s)
--- PASS: TestReconnectAfterStreamLoss (0.01s)
--- PASS: TestDisconnectReconnectLifecycle (0.00s)

$ go test ./tests/integration -run 'AndroidFD|Reconnect' -v -count=1
--- PASS: TestAndroidFDEngineSmoke (0.01s)
--- PASS: TestClientReconnect (0.00s)

$ go test ./... -count=1
ok  github.com/medivhc/tun-cake/...            （全部包通过）

$ CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build ./...
$ CGO_ENABLED=0 GOOS=android GOARCH=arm64 go vet ./...
$ CGO_ENABLED=0 GOOS=android GOARCH=arm64 go test -exec=true -count=1 ./...
（android/arm64 构建、vet 与测试编译全部通过；测试不能执行）
```

因此本轮完成的是：

- 真机脚本与关键路径自动化补强（断流/重连阶段、负向 traffic 断言、稳定日志）；
- Go facade/session 的断流与重连支持及主机侧等价 E2E 测试；
- `GOOS=android GOARCH=arm64` 全量构建与测试编译、契约测试与文档同步。

**未执行**：真实设备上的 VPN 授权、`VpnService.establish()`、隧道收发和
真机 logcat/截图；Android APK 也因缺少 SDK 未构建。故当前不能把 Android
记为真机 PASS。

解除阻塞需要：提供一台 arm64 Android 设备（或带 self-hosted device 的 CI），
然后按 §3 执行同一路径并回填 Evidence。P42 的 x86_64 模拟器结果不能替代
该项。

## 6. Evidence 模板

| 字段 | 值 |
|---|---|
| 设备/SoC | 型号、SoC、内存 |
| Android | 版本 / SDK / ROM/内核 |
| 构建 | commit、AAR/APK 构建命令、Go 版本 |
| VPN | 授权状态、Builder MTU、路由、是否 Doze |
| 命令 | `scripts/e2e-android.sh ...`（含选项） |
| 结果 | PASS/FAIL、`traffic_packets`、`reconnect_traffic_packets` |
| 证据 | `started engine around fd=`、`tunnel ready`、`traffic probe complete`、`disconnected engine running=true`、断流时 `forwarded=false`、`reconnected engine around fd=`、`tunnel ready ... reconnect=true`、重连后 `forwarded=true`、`rebuilt engine around fd=`、`stopped engine running=false`、状态面板截图 |
| 备注 | 重建后计数是否归零、断流时 `last_error` 内容、是否复现授权弹窗 |

## 7. 排障

| 现象 | 检查 |
|---|---|
| 脚本超时等 `started engine` | 是否已授予 VPN 权限；`adb logcat` 是否有 `establish returned null` / 其他 VPN 占用 |
| `tunnel ready` 后 traffic 不增长 | Demo 是否路由 `10.8.0.0/24`；statusJSON 的 `last_error`；MTU 是否与 Builder 一致 |
| `traffic probe complete forwarded=false` | 正常阶段：engine 是否真的在读 fd，检查 `last_error`、`snapshot.tun_frames` 和 `--traffic-timeout`；断流阶段出现 `forwarded=false` 才是预期 |
| 断流后 `forwarded=true` | fd 没有被真正关闭或 supervisor 仍指向旧 device；检查 `Tuncake.disconnect()` 与 `pfd.close()` |
| 重连后 `last_error` 不清空 | 检查 `Tuncake.rebuild(newFd)` 是否收到新 fd、`tunnel ready ... reconnect=true`；旧代际关闭错误不应覆盖新代际 |
| `am start` 注入 action 失败 | ROM 限制后台启动；改用 §3.2 手工步骤或 `--auto-grant` |
| rebuild 后计数归零 | 预期行为：flow/计数器按 Engine 代际重置；重连同样从新代际重新计数 |
| 整机断网 | 示例只路由 `10.8.0.0/24`；生产默认路由必须先接 fwdstack 上游 |
