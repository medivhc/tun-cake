# Windows / Android 平台验收 Runbook（P25）

> 日期：2026-12-13 · 分支 `p25-contract-e2e`
> 关联：[Issue #10 Windows/wintun](https://github.com/medivhc/tun-cake/issues/10)、
> [Issue #11 Android VpnService fd](https://github.com/medivhc/tun-cake/issues/11)
>
> 用途：把 W-30 / W-31 的“目标环境验收”固定成可复述的步骤和证据格式。
> 本文是**验收准备**，不代表已在真实 Windows/Android 设备上执行。

## 1. 自动化覆盖与人工验收

| 层级 | 覆盖 | 入口 | 能否在 CI 运行 |
|---|---|---|---|
| 契约测试 | 平台矩阵、build tag、OpenFD、Wintun 名称校验、session 注入 | `go test ./tests/contract` | 是（Linux/Windows/Android 编译） |
| 主机数据面 | fd → engine → fd、Wintun fake ring、session 重建 | `go test ./...` | 是（无需驱动/设备） |
| 交叉编译 | windows/amd64、android/arm64 全量构建与测试编译 | `.github/workflows/ci.yml`、`android.yml` | 是 |
| **真实 Windows** | Wintun 适配器、DLL、包转发、指标增长 | `scripts/e2e-windows.ps1` | 否（需管理员 + DLL） |
| **真实 Android** | VpnService 授权、fd 切换、断流/重连、重建代际 | `scripts/e2e-android.sh` | 否（需 adb 设备） |

真实设备结果按 §5 的 Evidence 模板记录；CI 的交叉编译结果不能替代真实
数据面验收。

## 2. Windows / wintun 验收

前置条件见 [`docs/PLATFORMS.md` §9.1](../PLATFORMS.md#91-安装)：

- Windows 10/11 x64，管理员 PowerShell；
- `tun-cake.exe` 与同架构 `wintun.dll`；
- 未被占用的 `10.99.0.0/24` 网段。

### 2.1 一键冒烟

```powershell
# 仓库根目录，管理员 PowerShell
$env:GOOS = "windows"; $env:GOARCH = "amd64"; $env:CGO_ENABLED = "0"
go build -o bin\tun-cake.exe .\cmd\tun-cake
Copy-Item .\wintun.dll .\bin\wintun.dll
.\scripts\e2e-windows.ps1 -TunCakeExe .\bin\tun-cake.exe -WintunDll .\wintun.dll
```

脚本会创建/复用适配器、配置 `10.99.0.1/24`、发送 UDP 流量，并断言
`tun_cake_packets_total` 增长；成功行格式为：

```text
e2e-windows: PASS adapter=tun-cake0 packets=200/200 mtu=1500
```

失败时脚本会打印 daemon stderr 路径和退出码。常见原因：未以管理员运行、
`wintun.dll` 架构不匹配、网段被占用、驱动安装被策略拦截。清理使用
`-RemoveAdapter` 或按 PLATFORMS §9.1.4 手工删除地址/适配器。

### 2.2 手工复核

1. `Invoke-RestMethod http://127.0.0.1:19090/status` 能返回 JSON；
2. `tun_cake_packets_total` 与 `tun_cake_bytes_total` 在发送流量后增长；
3. `Ctrl+C` 后进程退出，适配器可再次被同名 daemon 复用；
4. 把 `-rate` 改成小值（如 `1000000`）后，`status` 的队列/丢包字段随负载变化。

## 3. Android / VpnService 验收

前置条件见 [`android/README.md`](../../android/README.md)：

- Android SDK + NDK、JDK 17、adb 可用的真机或模拟器（arm64）；
- 首次安装需要人工授予 VPN 权限；
- 示例只路由 `10.8.0.0/24`，不会劫持整机流量。

### 3.1 一键构建 + 启动观测

```bash
export ANDROID_HOME=$HOME/Android/Sdk
export ANDROID_NDK_HOME=$ANDROID_HOME/ndk/<version>
export ANDROID_SERIAL=<adb-serial>   # 多设备时必需

scripts/e2e-android.sh
```

脚本依次执行：`build-android-aar.sh`、Gradle 构建 debug APK、`adb install`、
启动 `MainActivity`，然后通过导出 smoke action 发送
Start/Traffic/Disconnect/Traffic/Reconnect/Traffic/Rebuild/Stop（首次安装只保留
VPN 授权弹窗为人工步骤）。关键日志：

```text
TunCakeVpnService: started engine around fd=...
TunCakeVpnService: tunnel ready ... running=true mtu=1500
TunCakeDemo:       traffic probe complete ... forwarded=true packets=...
TunCakeDemo:       smoke status {"running":true,...}
TunCakeVpnService: disconnected engine running=true last_error=...
TunCakeDemo:       traffic probe complete ... forwarded=false packets=...
TunCakeVpnService: reconnected engine around fd=...
TunCakeVpnService: tunnel ready ... reconnect=true running=true mtu=1500
TunCakeDemo:       traffic probe complete ... forwarded=true packets=...
TunCakeVpnService: rebuilt engine around fd=...
TunCakeVpnService: stopped engine running=false
```

`started` + `tunnel ready` 证明 fd 已交给 Go、supervisor 已接管；`traffic
probe complete ... forwarded=true` 证明 `snapshot.global.packets` 在探针期间
增长（真实转发路径）；断流阶段的 `disconnected` + `forwarded=false` 证明 fd
失效后计数不再增长；重连阶段的 `reconnected` + `reconnect=true` +
`forwarded=true` 证明新 fd 已接管；`rebuilt` 验证 fd 代际切换，`stopped`
验证干净退出。跳过构建可传 `--apk <path>` 或 `--skip-build`；不做转发/重连/
重建/停止可分别传 `--no-traffic` / `--no-reconnect` / `--no-rebuild` /
`--no-stop`。完整说明见 [`android-e2e.md`](android-e2e.md)。

### 3.2 手工复核

1. 在 Activity 状态面板确认 `"running": true`、`"mtu": 1500`；
2. 点 **Traffic** 后 `snapshot.global.packets` / `bytes` 增长；
3. 点 **Disconnect** 后 `running` 仍为 true、`last_error` 非空；再点 **Traffic**
   时 `snapshot.global.packets` 不再增长；
4. 点 **Reconnect** 后 `last_error` 清空；再点 **Traffic** 后计数恢复增长；
5. 点 **Rebuild fd** 后状态持续刷新，计数器从新代际重新开始，`last_error`
   为空；
6. 点 **Stop** 后 `running` 为 false，前台通知消失；
7. 若测试真机性能，按 [`docs/PLATFORMS.md` §6](../PLATFORMS.md#6-性能基线与省电评估)
   记录硬件、核绑定、包长、Doze/充电状态。

## 4. 与 fwdstack 的边界

Android 示例只验证 in-place qdisc（TUN fd 读入 → engine → 同一 fd 写回）。
生产转发需要 `session.Options.Source/Sink` 注入 fwdstack 的 sink；P25 的
`tests/contract/session_contract_test.go` 固定了“工厂收到当前代际 device、重建
后重新创建”的契约。详见
[`docs/PLATFORMS.md` §7](../PLATFORMS.md#7-与-fwdstack-的组合路径)。

## 5. Evidence 模板

每次真机/驱动验收复制下表到 issue 评论或 `docs/acceptance/` 报告：

| 字段 | Windows | Android |
|---|---|---|
| 设备/主机 | 型号、CPU、内存 | 型号、SoC、Android 版本/SDK |
| 系统/驱动 | Windows 版本、`wintun.dll` 版本 | ROM/内核、VPN 权限状态 |
| 构建 | commit、`tun-cake.exe` 架构、Go 版本 | commit、AAR/APK 构建命令 |
| 网络 | 适配器名、MTU、测试网段 | `Builder` MTU、路由、是否 Doze |
| 命令 | `scripts/e2e-windows.ps1 ...` | `scripts/e2e-android.sh ...` |
| 结果 | PASS/FAIL、packets、关键 metrics | PASS/FAIL、start/rebuild 日志、statusJSON |
| 证据 | 日志路径、截图、metrics 片段 | logcat、状态面板截图 |
| 备注 | 清理/复用适配器情况 | 重建后计数是否归零 |

判定：脚本 PASS 且关键计数/日志符合上表才算通过；只有交叉编译通过时，
结论写“CI 编译通过，真实数据面待验收”，不要写成真机 PASS。

## 6. 失败排查

- Windows 启动失败：先看 `%TEMP%\tun-cake-w30\daemon.err.log`，再对照
  [`docs/PLATFORMS.md` §8](../PLATFORMS.md#8-排障)；
- Android `invalid fd` / `running:false`：看 `TunCakeVpnService` logcat 的
  `lastError`，确认 VPN 授权、MTU 与 `Builder.setMtu` 一致；
- 契约测试失败：先跑 `go test ./tests/contract -run Platform -v` 定位是
  文档矩阵、CI 文件还是 build tag 漂移。
