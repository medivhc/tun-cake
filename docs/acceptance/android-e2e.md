# Android VpnService E2E 验收（P27 / issue #11）

> 日期：2026-12-13 · 分支 `p27-android-e2e`
> 关联：[Issue #11 W-31 Android 支持：VpnService fd 接入](https://github.com/medivhc/tun-cake/issues/11)
>
> 目标：把「VPN service 启动 → 隧道建立 → 流量转发」固定成可复现的真机
> 冒烟，并说明当前执行环境为什么还不能给出真机 PASS。

## 1. 关键路径与判据

`scripts/e2e-android.sh` 通过 demo Activity 的导出 smoke action 驱动同一条
UI 路径，不依赖 `uiautomator` 坐标点击：

| 阶段 | 触发 | 稳定 logcat 证据 | 通过判据 |
|---|---|---|---|
| service start | `SMOKE_START` / Start 按钮 | `started engine around fd=...` | `Tuncake.start()` 返回且状态 `running:true` |
| tunnel attach | 同上 | `tunnel ready ... running=true mtu=1500` | supervisor 已接管 VpnService fd |
| traffic forwarding | `SMOKE_TRAFFIC` / Traffic 按钮 | `traffic probe complete ... forwarded=true` | `snapshot.global.packets` 比发送前增长 |
| status snapshot | `SMOKE_STATUS` | `smoke status {"running":true,...}` | 状态面板同源 JSON 可读 |
| fd rebuild | `SMOKE_REBUILD` / Rebuild fd 按钮 | `rebuilt engine around fd=...` + `tunnel ready ... rebuild=true` | 新代际 fd 接管，配置不丢 |
| clean stop | `SMOKE_STOP` / Stop 按钮 | `stopped engine running=false` | 前台服务停止、无残留错误 |

traffic 证据里的 `packets=` 是 tun-cake `snapshot.global.packets`，即引擎从
VpnService fd 读入并写回 TUN 的包数；`forwarded=true` 表示计数在探测窗口内
确实增长。它验证的是 in-place qdisc 数据路径，不是公网转发。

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
| `--no-rebuild` | 跳过 fd 重建代际 |
| `--no-stop` | 结束后保持 VPN 运行 |
| `--auto-grant` | 先尝试 `appops set <pkg> ACTIVATE_VPN allow`；并非所有 ROM 有效 |

成功时最后一行形如：

```text
e2e-android: PASS model=Pixel Android 14 sdk=34 traffic_packets=2000 ...
```

任一步失败都会以非零退出，并打印最近的 `TunCakeVpnService` /
`TunCakeDemo` logcat。首次授权仍未完成时，脚本会等待
`started engine around fd=` 直到 `--timeout`。

### 3.1 人工兜底

若 ROM 禁止 `am start` 注入 action，或授权弹窗无法自动化：

1. 手动打开 demo，点 **Start** 并授权；
2. 点 **Traffic**，确认状态面板 `snapshot.global.packets` 增长；
3. 点 **Rebuild fd**，确认 `last_error` 为空且计数从新代际开始；
4. 点 **Stop**，确认 `running:false`、前台通知消失；
5. 用 `adb logcat -s TunCakeVpnService TunCakeDemo` 和状态面板截图作为证据。

## 4. 主机侧可复现检查（CI 可执行）

没有设备时仍可在 Linux 主机复现同一条 Go 数据路径：

```bash
# facade + session + engine + fd 后端的关键路径
go test ./mobile/tuncake -run CriticalPath -v -count=1

# OpenFD -> engine -> OpenFD 的最小帧回环
go test ./tests/integration -run AndroidFD -v -count=1

# android/arm64 全量构建与测试编译（不能执行）
GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build ./...
GOOS=android GOARCH=arm64 CGO_ENABLED=0 go test -exec=true -count=1 ./...
```

`TestServiceCriticalPath` 覆盖 start、statusJSON、包回环、计数增长和 stop；
它使用 socketpair 代替 VpnService fd。这证明 Go 侧路径没有回归，但**不能
替代**真实 `VpnService.establish()`、VPN 授权和内核 TUN 行为。

### 4.1 critical_path 覆盖矩阵

| 关键路径阶段 | 主机侧测试（CI 可执行） | 真机脚本断言 | 主机侧未覆盖 |
|---|---|---|---|
| service start | `mobile/tuncake.TestServiceCriticalPath`：`Start` 后 `Running` 为真、`StatusJSON.running=true` | `started engine around fd=...` | 系统 VPN 授权弹窗、前台服务/通知 |
| tunnel attach | 同一测试通过 `OpenFD` 接入 socketpair，校验 `tun`/`mtu` | `tunnel ready ... running=true mtu=1500` | `VpnService.establish()` 返回的真实 fd |
| traffic forwarding | `TestServiceCriticalPath` 逐字节回环 + `snapshot.global.packets` 增长；`tests/integration.TestAndroidFDEngineSmoke` 覆盖 `OpenFD→engine→OpenFD` | `traffic probe complete ... forwarded=true packets=N` | 真实 TUN/驱动、路由、Doze/省电 |
| status snapshot | `TestServiceCriticalPath` 解析与 UI 同源的 `StatusJSON` | `smoke status {"running":true,...}` | Android UI 线程与状态面板 |
| fd rebuild | `mobile/tuncake.TestEngineForwardsAcrossRebuild`：新 fd 回环、旧代际关闭、`LastError` 清空 | `rebuilt engine around fd=...` + `rebuild=true` | Android 侧 fd 替换时机与系统生命周期 |
| clean stop | `TestServiceCriticalPath`：`Stop` 后 `Running()==false`、`LastError()==""` | `stopped engine running=false` | 前台服务/通知清理 |

结论：主机侧覆盖 **6 个阶段的 Go 数据路径**（其中 rebuild 由独立测试覆盖），
真机脚本覆盖 **6 个阶段的 Android 集成**；只有真机脚本能证明授权、
`VpnService.establish()`、真实 TUN/驱动和系统生命周期。当前设备环境缺失，
所以不能把上表的主机 PASS 当作真机 PASS。

## 5. 当前执行环境与阻塞点（2026-12-13）

本次 `cl-w08` 执行环境没有 Android 工具链，也没有 adb 设备：

```text
$ echo "$ANDROID_HOME" "$ANDROID_SDK_ROOT" "$ANDROID_NDK_HOME"
(empty)
$ command -v adb
(not found)
$ ls "$HOME/Android/Sdk"
(not found)
```

因此本轮只能完成：

- 真机脚本与关键路径自动化补强（traffic / status / stop 断言、稳定日志）；
- 主机侧等价 E2E 测试并通过；
- 构建与验收文档、阻塞点说明。

**未执行**：真实设备上的 VPN 授权、`VpnService.establish()`、隧道收发和
真机 logcat/截图。故当前不能把 Android 记为真机 PASS。

解除阻塞需要：提供 Android SDK + NDK 与一台 arm64 设备/模拟器（或带
self-hosted device 的 CI），然后执行 §3 并按下表回填 Evidence。

## 6. Evidence 模板

| 字段 | 值 |
|---|---|
| 设备/SoC | 型号、SoC、内存 |
| Android | 版本 / SDK / ROM/内核 |
| 构建 | commit、AAR/APK 构建命令、Go 版本 |
| VPN | 授权状态、Builder MTU、路由、是否 Doze |
| 命令 | `scripts/e2e-android.sh ...`（含选项） |
| 结果 | PASS/FAIL、`traffic_packets` |
| 证据 | `started engine around fd=`、`tunnel ready`、`traffic probe complete`、`rebuilt engine around fd=`、`stopped engine running=false`、状态面板截图 |
| 备注 | 重建后计数是否归零、是否复现授权弹窗 |

## 7. 排障

| 现象 | 检查 |
|---|---|
| 脚本超时等 `started engine` | 是否已授予 VPN 权限；`adb logcat` 是否有 `establish returned null` / 其他 VPN 占用 |
| `tunnel ready` 后 traffic 不增长 | Demo 是否路由 `10.8.0.0/24`；statusJSON 的 `last_error`；MTU 是否与 Builder 一致 |
| `traffic probe complete forwarded=false` | engine 是否真的在读 fd；检查 `last_error`、`snapshot.tun_frames` 和 `--traffic-timeout` |
| `am start` 注入 action 失败 | ROM 限制后台启动；改用 §3.1 手工步骤或 `--auto-grant` |
| rebuild 后计数归零 | 预期行为：flow/计数器按 Engine 代际重置 |
| 整机断网 | 示例只路由 `10.8.0.0/24`；生产默认路由必须先接 fwdstack 上游 |
