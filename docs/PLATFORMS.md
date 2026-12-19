# 平台支持（PLATFORMS）

> 更新：2026-12-19 · P79 V05-07 文档、迁移与发布（0.5.0）；
> 同步 P59–P78 的发布后回归、兼容矩阵、平台验收与 v0.5 trace 工作包
> 历史：2026-12-14 · P63 发布前文档包（同步 `main` 的 P59–P62 回归、兼容矩阵
> 与已知问题入口）；W-32 发布工程（macOS 打包 + `make dist`）；P47 桌面端打包清单

## 1. 支持矩阵

| 平台 | 架构 | 状态 | TUN 后端 |
|---|---|---|---|
| Linux | amd64 / arm64 | GA（0.5.0） | `wireguard/tun` + `/dev/net/tun` |
| macOS | amd64 / arm64 | W-32 仅打包 | `tunio.Open` 返回 `ErrUnsupported` |
| Android | arm64 | W-31 预览（P23 验收） | `VpnService.establish()` fd + `tunio.OpenFD` |
| Android | armv7 / x86 | 未验证 | 同上，需自行交叉编译 |
| Windows | amd64 | W-30 预览（P23 验收） | Wintun（`wintun.dll` 会话） |
| 其他 | — | 不支持 | `tunio.Open` 返回 `ErrUnsupported` |

当前源码/发布线为 **0.5.0**（Android `versionCode=8`），Linux 为 GA；
Windows/Wintun 与 Android VpnService 仍是 **preview**。0.5.0 的新增
`-trace-capacity`/`-trace-flush` 与只读 `trace export`（含 `--runtime`）不改变
平台支持矩阵；V05 的导出/golden 与 vendored tracekit `v0.5.0`
仍只影响可观测性/导出路径。

Android 只支持 **fd 路径**：应用不能打开 `/dev/net/tun`，必须由
`VpnService` 创建接口并把 `ParcelFileDescriptor` 交给 Go。Linux 的
`tunio.Open(name, mtu)` 在 Android 上会返回
`tunio: unsupported: Android uses VpnService.establish() + OpenFD`。

> 从发布产物安装/升级/回滚见 [install.md](install.md)；issue #10/#11 的
> 闭环判据与剩余阻塞见 [platform-closure.md](platform-closure.md)，逐项冒烟
> 状态见 [platform-smoke-matrix.md](platform-smoke-matrix.md)（19 项
> W1–W8/A1–A11 加 23 个 issue #10/#11 的 W-S/A-S 场景）。当前目标机阻塞与
> 关闭规则见 [known-issues.md](known-issues.md)：W7、A10 为 `BLOCKED`，A9 为
> `NOT RUN`。

macOS 目前**只提供发布产物**：`make dist` 交叉编译 `darwin/amd64` 与
`darwin/arm64` 包，`bin/tun-cake -version` 可在 macOS 启动，但
`tunio.Open` 仍返回 `ErrUnsupported`（尚无 utun 后端），因此不能承载流量。
打包路径用于验证发布脚本和 CLI/tunbench 的跨平台构建；数据面支持需要后续
utun 迭代。

桌面端可以单独打包并生成产物清单：

```bash
make desktop
scripts/build-desktop.sh --os windows
scripts/build-desktop.sh --os macos
scripts/build-desktop.sh --check
```

产物在 `dist/desktop/`，除 Windows zip 与 macOS `amd64`/`arm64` tar.gz 外，
还会写 `desktop-manifest.txt` / `desktop-manifest.json`，记录每个归档的
OS/架构、大小、SHA-256、可执行文件、PE/Mach-O 校验结果和说明。打包通过
仍不代表真实 Wintun 或 macOS 数据面通过；详见
[`desktop-packaging.md`](desktop-packaging.md)。

## 2. 数据路径

```text
Android app / kernel
        │  10.8.0.0/24 (demo) 或 0.0.0.0/0 (production)
        ▼
VpnService.Builder.establish() ──► ParcelFileDescriptor (raw IP, no PI header)
        │  fd (int, via gomobile)
        ▼
mobile/tuncake.Start(fd, configJSON)
        │
        ▼
tunio.OpenFD(fd, cfg) ── F_DUPFD_CLOEXEC + O_NONBLOCK ──► os.File
        │  Read: 1 read = 1 IP packet
        ▼
engine.TUNSource ─► Engine.Enqueue ─► classify / Cobalt / DRR / shaper
        │
        ▼
engine.TUNSink ─► fd Write ─► VpnService TUN (in-place qdisc)
```

`mobile/tuncake` 是 gomobile 绑定层，Kotlin 侧只看到
`com.medivhc.tuncake.Tuncake` 的 `start/rebuild/stop/statusJSON`。示例工程在
[`android/`](../android/)。

### 2.1 为什么不直接用 `wireguard/tun`

W-31 复核了当前锁定的依赖
`golang.zx2c4.com/wireguard v0.0.0-20211209221555-9c9e7e272434`：

- 该版本没有 `tun_android.go`。Linux 构建中的 `CreateTUNFromFile` 依赖
  netlink/ioctl 查询接口索引并设置 MTU；`VpnService` 应用拿到的是已建立的
  fd，通常不具备这些控制面的权限和接口语义，不能直接套用该构造路径。
- 上游后来也把 Android TUN 路径移出了 `wireguard-go` 的通用 `tun` 包，因此
  不能在这个版本上“直接复用” `wireguard/tun` 的 Android 实现。

本实现只复用设计中的边界：`tunio.Device` 接口和 `engine.TUNSource/TUNSink`。
`OpenFD` 是一个 ~150 行的原生 fd 后端，只依赖 `read(2)`/`write(2)`，不把
`wireguard/tun` 类型泄漏到 engine。以后升级依赖时，可以在 `tunio` 内替换
后端而不改 engine、mobile facade 或 Android 工程。

## 3. 帧边界与 MTU

Android TUN 与 Linux TUN 的适配层有几项关键差异：

1. **没有 4 字节 packet-info 头**。`wireguardDevice` 在 Linux 路径上会去掉
   `/dev/net/tun` 的 PI 前缀；`fdDevice` 直接读写裸 IP 包，绝不添加/删除
   前缀。测试 `TestOpenFDReadsRawFrameWithoutPacketInfo` 固定了这一点。
2. **没有 vnet header / GSO**。每次 `Read` 恰好返回一个 IP 包，
   `pkt.Meta.Segments` 保持 1。当前不做 TSO/GSO 拆包；不要给 TUN 打开
   `IFF_VNET_HDR`。
3. **MTU 由 `VpnService.Builder.setMtu()` 决定**。Android 没有
   `SIOCGIFMTU` 可读路径，`OpenFD` 在 `cfg.MTU == 0` 时回退 1500。生产配置
   必须显式写 `"mtu": 1500`（或实际值），并保证与 Builder 一致。
4. **短缓冲保护**：`Read` 的缓冲区小于配置 MTU 时直接返回
   `io.ErrShortBuffer`，不会让内核静默截断一个 IP 包。Runner 按
   `cfg.MTU` 分配 `pkt.Pool`，正常路径满足该约束。
5. **空写保护**：零长度 `Write` 返回 `io.ErrShortBuffer`，不会伪装成成功的
   no-op；这与 Wintun 后端和 engine “每次写入一个完整 IP 包”的不变量一致。

IPv4 和 IPv6 包都按原始 IP 帧处理；IPv6 扩展头的解析深度与 Linux 路径一致
（MVP 不追扩展头，非首片按无端口处理）。

## 4. 生命周期与重建

Android 的 VPN 会在以下场景更换 fd：

- 用户从系统设置重新授权、切换 always-on VPN；
- 应用调用 `VpnService.Builder.establish()` 重新建立接口；
- 系统 `onRevoke()`、网络切换或应用从后台恢复；
- 进程/服务被回收后重建。

`internal/session.Supervisor` 负责让 engine 跟随 fd 代际重建：

```text
Start(fd1) ─► Open(fd1) ─► Engine#1/Runner#1 ─► Read blocks
                                   │
                 Rebuild(fd2) ─────┘ 关闭 fd1，唤醒 Read
                                   ▼
                       Open(fd2) ─► Engine#2/Runner#2（同一份 Config）
```

- **配置不丢**：`Supervisor` 持有已校验的 `config.Config`，每次重建都用它
  调用 `engine.New`；`OnEngine` 测试断言每个代际的 `Engine.Config()` 与原配置
  逐字段一致。
- **状态会重置**：flow table、AQM 队列、计数器属于单个 Engine 代际；重建后
  从零开始。这是有意的：旧 fd 的队列已经不可写，继续保留会让包发往错误
  接口。需要跨代际累计统计时，在 Android 侧按代际累加 `statusJSON`。
- **fd 所有权**：`OpenFD` 用 `F_DUPFD_CLOEXEC` 原子复制并设置 close-on-exec，
  只关闭自己的副本；副本不会泄漏给宿主的 `exec`。Kotlin 必须保留并关闭
  `ParcelFileDescriptor`；重建时在新 fd 接入后再关闭旧 PFD。
- **非阻塞**：副本设置 `O_NONBLOCK` 并接入 Go poller，`Close` 能唤醒阻塞中的
  `Read`。`TestOpenFDCloseUnblocksRead` 覆盖该行为。
- **事件**：Android 没有 netlink 链路事件；`OpenFD` 在打开时投递一次
  `EventUp`，`Close` 关闭事件通道。

示例的 `TunCakeVpnService` 使用前台服务（`specialUse` 类型）保持进程存活，
`onRevoke()`/`onDestroy()` 调用 `Tuncake.stop()`。应用重新 `establish()` 后
调用 `Tuncake.rebuild(newFd)`，不需要重建 Activity 或重新解析配置。

## 5. 交叉编译、测试与 CI

不需要 Android SDK/NDK 就能验证纯 Go 数据面：

```bash
GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build ./...
GOOS=android GOARCH=arm64 CGO_ENABLED=0 go test -exec=/bin/true ./...
```

第二条命令会为 android/arm64 编译所有测试二进制，用 `/bin/true` 作为执行器
（交叉编译的测试不能在 x86 主机上直接执行）；因此它验证的是“测试代码可
编译”，真正的断言在主机 `go test ./...` 中运行。主机侧的
`TestAndroidFDEngineSmoke` 用 socketpair 模拟 `VpnService` fd，走
`OpenFD → engine.Runner → OpenFD` 并断言帧原样返回；`mobile/tuncake` 的
`TestEngineForwardsAcrossRebuild` 再覆盖重建代际。`.github/workflows/android.yml`
同时执行：

1. 主机 `go test ./...`、`go vet ./...`、`gofmt` 检查；
2. `GOOS=android GOARCH=arm64` 全量 build；
3. android/arm64 全量测试编译。

### 5.1 示例 APK

```bash
export ANDROID_HOME=$HOME/Android/Sdk
export ANDROID_NDK_HOME=$ANDROID_HOME/ndk/<version>
scripts/build-android-aar.sh              # 生成 android/app/libs/tuncake.aar
(cd android && ./gradlew :app:assembleDebug)  # 或 Android Studio 打开 android/
adb install -r android/app/build/outputs/apk/debug/app-debug.apk
```

安装/升级/回滚门禁见
[`platform-install-smoke.md`](platform-install-smoke.md) §4。

`build-android-aar.sh` 固定了 `golang.org/x/mobile` 版本，并通过临时模块
把 gomobile 的 JNI 依赖与仓库 `go.mod` 隔离；不需要把 `x/mobile` 加进
tun-cake 的依赖图。

真机验收使用 `scripts/e2e-android.sh`：它构建 AAR/APK、安装到 adb 设备、
启动 demo，并通过导出 smoke action 依次验证 `started engine around fd=`、
`tunnel ready`、`traffic probe complete ... forwarded=true`、断流后的
`disconnected engine running=true` 与 `forwarded=false`、重连后的
`reconnected engine around fd=` 与 `reconnect=true`、`rebuilt engine around fd=`
和 `stopped engine running=false`。首次 VPN 授权仍需人工确认；其余阶段不再
依赖坐标点击。完整判据、Evidence 模板、主机侧等价测试和当前环境阻塞点见
[`docs/acceptance/android-e2e.md`](acceptance/android-e2e.md)（入口清单也保留在
[`platform-acceptance.md`](acceptance/platform-acceptance.md)）。

没有 arm64 真机时，`scripts/e2e-android-emulator.sh` 在 x86_64 AVD 上执行
同一条关键路径：默认构建 `android/arm64,android/amd64` 双 ABI、启动或复用
headless 模拟器、授予 VPN app-op，然后调用 `scripts/e2e-android.sh`。报告写入
`dist/android-emulator-report.md`。P42 已在 Google ATD Android 15 / SDK 35 上
跑通全部 8 个阶段，但这只覆盖模拟器，不替代 arm64 真机、授权弹窗和 Doze。
issue #11 的逐项已覆盖/未覆盖清单与下一步见
[`docs/android-e2e.md`](android-e2e.md)。

## 6. 性能基线与省电评估

Android 单核 pps 不能直接沿用 Linux 服务器数字：CPU 大小核调度、Doze、
后台限制和 VPN 数据路径都会影响结果。建议按下面口径测量，报告中同时给出
**硬件、Android 版本、核编号、包长分布、速率、是否充电/Doze**：

1. 固定单核：`adb shell taskset -c 0 <cmd>`（需要可用的 taskset/permissions）
   或用 `simpleperf`/Perfetto 绑定到同一 CPU；记录频率。
2. 基线：先测“无 VPN 直连”，再测“VPN + tun-cake rate=0”（只走 engine），
   最后测“VPN + 目标整形速率”。每个场景至少 3 次，报告 pps、吞吐、p99
   队列时延和 `tun_cake` 的 drop/ECN 计数。
3. 包长矩阵：64/512/1500 B 混合，至少 10k pps 和 50k pps 两档；使用 UDP
   压测避免 TCP 拥塞控制干扰 pps。
4. 省电：分别在屏幕点亮、`adb shell dumpsys deviceidle force-idle`、以及
   省电模式（`cmd power set-mode 1`，视 ROM）下重复；记录 pps 下降和
   `stats_interval` 相关开销。Doze 会冻结后台网络，VPN 必须使用前台服务
   并申请相应豁免/白名单，否则数字没有意义。
5. 观测入口：示例的 `Tuncake.statusJSON()` 每秒返回 engine 全局/tin 计数；
   真机 demo 可用 `adb logcat -s TunCakeVpnService TunCakeDemo` 和状态面板
   截图记录。

当前仓库的确定性基准（`bench/`、`docs/benchmarks.md`）测的是 engine 在
虚拟时钟下的调度上限，不是 Android 硬件基线。W-31 交付了可重复的测量路径，
真机数字需要在目标设备上补录；不要在未注明硬件的 PR 中声称 pps。

## 7. 与 fwdstack 的组合路径

`tun-cake` 本身是 **in-place qdisc**：从 TUN 读出的包经过调度后写回同一个
TUN，不做上游转发。Android 生产 VPN 需要“TUN fd → tun-cake → fwdstack →
物理网络”的组合。

`internal/session.Options` 已经预留了注入点：

```go
type SourceFactory func(tunio.Device) engine.PacketSource
type SinkFactory   func(tunio.Device) engine.PacketSink
```

默认分别是 `engine.TUNSource`/`engine.TUNSink`；组合层可以传入自定义
`PacketSink`，把调度后的包交给 fwdstack，而不是写回 TUN。当前跨仓库组合的
**阻塞点**是 Go 的 `internal` 规则：fwdstack 不能 import
`internal/engine`/`internal/pkt`。需要按 fwdstack DESIGN §8.5 的约定，先由
tun-cake 导出公共 facade（`pkg/queue`/`pkg/tuncake`），再由
`fwdstack/internal/queue/tuncake` 实现适配器。W-31 不复制算法、不改变
engine 热路径。

示例 app 因此只把 `10.8.0.0/24` 路由进 TUN，用于验证 fd/engine/重建和
整形计数，不会劫持整机流量。生产配置改为 `addRoute("0.0.0.0", 0)` +
`addRoute("::", 0)` 前，必须先把 fwdstack 上游转发接好。

## 8. 排障

| 现象 | 检查 |
|---|---|
| `tuncake: invalid fd -1` | `establish()` 返回 null 或 PFD 已关闭；先看 VPN 授权/其他 VPN 占用 |
| 启动后 status 一直 `running:false` | `lastError` 里应有 `device.open`/`runner.run`；确认 config JSON 合法 |
| 有 ingress 但 `bytes` 不增长 | 检查 MTU 是否与 Builder 一致；短缓冲会返回 `ErrShortBuffer` |
| 重启 VPN 后统计归零 | 正常：flow/计数器按 Engine 代际重置 |
| 整机断网 | 示例只路由 10.8.0.0/24；若改成默认路由，必须先接 fwdstack 上游 |
| 后台被冻结 | 确认前台服务通知、电池优化白名单和 Android 版本限制 |

## 9. Windows / wintun（W-30 预览）

### 9.1 安装

#### 9.1.1 前置条件

- Windows 10/11 x64（与二进制架构一致）。
- 管理员权限：创建/打开 Wintun 适配器、配置接口地址和路由。
- `wintun.dll`：从 <https://www.wintun.net/> 下载与 `tun-cake.exe` 相同架构的
  版本，放在 `tun-cake.exe` 同一目录（或确保它在 `PATH`/DLL 搜索路径中）。
  Wintun 驱动由该 DLL 在首次创建适配器时安装/加载。
- 建议在测试机或专用网关上运行；接口地址/路由由运维显式配置。

#### 9.1.2 构建

```powershell
# 在仓库根目录
$env:GOOS = "windows"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "0"
go build -o bin\tun-cake.exe .\cmd\tun-cake
Copy-Item .\wintun.dll .\bin\wintun.dll
```

`CGO_ENABLED=0` 可生成单文件静态二进制；`wintun.dll` 仍是运行时依赖，
不会被打进 exe。

发布 zip（`tun-cake-<version>-windows-amd64.zip`）额外包含
`scripts/smoke-windows.ps1`、`scripts/e2e-windows.ps1` 和根目录的
`WINDOWS.txt` 快速说明；`wintun.dll` 因许可证/架构匹配原因不打包。

#### 9.1.3 创建接口并启动

以管理员身份打开 PowerShell：

```powershell
# 1. 启动 daemon：指定适配器名、MTU 和整形速率
.\bin\tun-cake.exe -run -tun "tun-cake0" -mtu 1500 `
  -rate 100000000 -metrics-listen 127.0.0.1:9090

# 2. 另一个管理员窗口配置接口地址（示例）
$if = Get-NetAdapter -Name "tun-cake0"
New-NetIPAddress -InterfaceIndex $if.ifIndex -IPAddress 10.99.0.1 -PrefixLength 24
Set-NetIPInterface -InterfaceIndex $if.ifIndex -NlMtu 1500

# 3. 查看统计
Invoke-RestMethod http://127.0.0.1:9090/status
(Invoke-WebRequest http://127.0.0.1:9090/metrics -UseBasicParsing).Content
```

接口地址、路由、DNS 和 Windows 防火墙策略不属于 tun-cake 数据面；daemon
只负责 TUN/Wintun 的包读写、AQM 与整形。`-mtu` 用于引擎的包缓冲和
`mtu_time` 计算，Wintun 适配器的系统 MTU 请用 `Set-NetIPInterface` 同步设置。

#### 9.1.4 停止与清理

`Ctrl+C` 或 `Stop-Process` 会关闭 Wintun 会话并释放适配器。适配器和接口
地址由 Windows 保留；需要彻底清理时：

```powershell
Remove-NetIPAddress -IPAddress 10.99.0.1 -Confirm:$false
Remove-NetAdapter -Name "tun-cake0" -Confirm:$false   # 或设备管理器卸载
```

Wintun 适配器是持久设备，重复启动同名 daemon 会复用已有适配器。P64 起
`tunio` 用固定的 tun-cake 命名空间把适配器名派生成确定性 UUID（RFC 4122
v5，名称大小写不敏感）并传给 `wintun.CreateAdapter`，因此重启、覆盖升级或
回滚后 Windows 仍复用同一个 NLA/网络配置文件；传入 `nil` 会让系统每次随机
生成 GUID，从而留下重复的网络配置。该身份保证由
`TestWintunAdapterGUIDDeterministic` / `TestWintunAdapterGUIDKnownValue`
在主机侧固定，真实适配器创建仍以 W7/W-S3/W-S8 目标机证据为准。

### 9.2 包边界与时钟语义

#### 9.2.1 包边界

- `wintun.Session.ReceivePacket` 返回一个完整的三层 IP 包；`tunio` 在
  `ReleaseReceivePacket` 前把数据复制到调用方缓冲区。零长度接收包被视为
  驱动异常：释放 slot 后返回 `io.ErrNoProgress`，不再返回 `(0, nil)`。
- `wintun.Session.AllocateSendPacket` 分配的 ring slot 只容纳一个包；
  `tunio` 原样复制，不加 Linux 的 4 字节 packet-info 前缀。若驱动返回的
  slot 短于请求长度，写入返回 `errWintunShortRing`，绝不发送截断帧。
- 发送 ring 满时 Wintun 返回 `ERROR_BUFFER_OVERFLOW`。与 WireGuard 的
  Windows 后端一致，`tunio` 把这次写入视为**静默丢弃**（返回 `len(p), nil`），
  避免瞬时的驱动背压导致 Runner 退出。上游 AQM 的丢弃/ECN 计数仍然有效。
- 不支持 GSO/TSO/vnet header；每个 `Read`/`Write` 都按一个 IP 包计费。
  超过 65535 字节的写请求会返回错误，不会被截断。

#### 9.2.2 单调时钟

Windows 的 `clock.SystemClock` 使用
`QueryPerformanceCounter`/`QueryPerformanceFrequency` 映射到
`clock.Timestamp` 纳秒：

- QPC 不随墙钟调整，满足 engine 对单调 deadline 的要求；
- 定时器仍由 Go 的 `time.Timer` 驱动，`Reset` 使用 QPC 差值换算；
- 虚拟化 Windows（Hyper-V/Azure 等）的 QPC 粒度可能粗到约 1 ms；短于一个
  tick 的墙钟测量会得到 0，此时 `bench` 的 `delivered_pps` 也报告 0，而
  `virtual_pps`（虚拟时钟）仍然精确。engine 的 deadline 是 100 ms 量级，
  不受该粒度影响；
- `VirtualClock` 在所有平台行为一致，是 CI 中无驱动环境的主要测试时钟。

### 9.3 验证

#### 9.3.1 Linux（当前开发机）

```bash
gofmt -l .
go build ./...
go vet ./...
go test -count=1 ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./...
```

#### 9.3.2 Windows（无驱动环境）

GitHub Actions 的 `windows-latest` job 会执行：

```powershell
go build ./...
go vet ./...
go test -count=1 -v ./internal/clock ./internal/tunio
go test -count=1 ./...
```

本机或 CI 也可以用同一入口做完整构建/运行冒烟：

```powershell
pwsh -File scripts\smoke-windows.ps1              # 构建、vet、测试、-version、缺 DLL 提示
pwsh -File scripts\smoke-windows.ps1 -E2E         # 已提权且 wintun.dll 就绪时追加真实冒烟
```

`smoke-windows.ps1` 不需要管理员或 `wintun.dll`：它验证 `tun-cake.exe
-version`，并断言缺少 `wintun.dll` 时 `-run` 以非零退出且错误文本包含
`wintun`。报告默认写入 `dist\windows-smoke-report.md`。

`internal/tunio` 的 Wintun 测试使用 fake session，因此不需要安装驱动，也不会
在 CI 中创建真实适配器。`TestWintunPacketLoopSmoke` 覆盖 receive ring →
`Device.Read` → `Device.Write` → send ring 的最小闭环，逐字节断言没有
packet-info/vnet 头。真实适配器验证走下面的 `scripts/e2e-windows.ps1`
（需要管理员权限和 `wintun.dll`）；Go 测试套件里没有会隐式加载驱动的用例。

#### 9.3.3 构建机打包冒烟（Linux/macOS）

没有 Windows 机器时，`scripts/smoke-windows-build.sh` 在构建机上验证可验证的
全部环节：

```bash
scripts/smoke-windows-build.sh                  # 交叉编译 + 测试编译 + release zip
make windows-smoke                              # 同上，经 Makefile
scripts/smoke-windows-build.sh --no-release     # 只做编译/PE/测试编译
scripts/smoke-windows-build.sh --json /tmp/w.json  # 覆盖机器可读报告路径
```

它执行 `windows/amd64` 全量 `go build`/`go vet`，并用 `platform-sources`
断言构建确实选中 `open_windows.go` 与 `system_windows.go`、链接了
`golang.zx2c4.com/wintun`；`wintun-module` 校验 `go.mod`/`go.sum` 的 pin。
随后为每个包编译测试二进制（有 Wine 时还会执行 clock/tunio/contract），并在
构建机上运行 `host-tests`（fake-ring + clock + contract，GOOS/GOARCH 固定为
`go env GOHOSTOS/GOHOSTARCH`，不会继承 CI 的 `GOOS=windows`）；检查
`tun-cake.exe`/`tunbench.exe` 的 PE32+/amd64 头与 daemon 内嵌版本；用
`windows-scripts` 静态校验 PowerShell 操作脚本的参数和
`tun_cake_packets_total` 断言；最后调用 `scripts/release.sh` 生成 Windows
zip，校验 `SHA256SUMS`、`release-manifest.txt`、`bin/*.exe` 的 PE 头、Windows
脚本、`WINDOWS.txt`，并确认 zip 没有捆绑 `wintun.dll`。报告写入
`dist/windows-smoke-report.md`，同一路径的 `dist/windows-smoke-report.json`
是机器可读结果（`checks[]`、`blocked[]`）。

#### 9.3.4 真实 Wintun 冒烟（可选）

仓库提供 `scripts/e2e-windows.ps1`，它要求：

- 管理员 PowerShell；
- 已构建的 `tun-cake.exe` 和匹配的 `wintun.dll`；
- 空闲的 `10.99.0.0/24` 地址段。

脚本会启动 daemon、配置测试接口、发送 UDP 包，并断言
`tun_cake_packets_total` 增长。示例：

```powershell
.\scripts\e2e-windows.ps1 -TunCakeExe .\bin\tun-cake.exe -WintunDll .\wintun.dll
```

若环境不支持 Wintun（无驱动签名、非管理员、DLL 缺失），脚本会明确失败并
打印所需条件；CI 默认不运行该脚本。

### 9.4 已知限制

- Windows 只验证 `windows/amd64`；`windows/arm64` 未纳入发布矩阵。
- 适配器名称最长 128 个字符；重名会复用已有 Wintun 适配器，同名（大小写
  不敏感）始终得到同一个网络配置 GUID；改名会创建新的网络配置文件。
- 没有 Wintun 链接状态回调，`tunio` 在会话启动时发布一次 `EventUp`；
  MTU 变化不会自动上报。
- 接口地址/路由/防火墙需外部配置；daemon 不修改 Windows 网络配置。
- `wintun.dll` 版本必须与进程架构一致；缺失时启动错误会提示检查 DLL。
- 仅支持单队列；多队列配置返回 `tunio.ErrUnsupported`。
- 控制面使用 Unix domain socket；需要 Windows 10 1803+ 的 AF_UNIX 支持。
  不需要查询接口时可用 `-socket ""` 关闭控制面；`-metrics-listen` 的 HTTP
  指标不受影响。
- 接收 ring 空包和发送 ring 短槽按驱动异常处理（`io.ErrNoProgress` /
  `errWintunShortRing`，计入 frame error）；只有发送 ring 满保留为有意的
  静默丢弃。

## 10. 平台验收准备（P25）

CI 只覆盖 Linux 主机测试、windows/amd64 和 android/arm64 的构建/测试编译；
真实 Wintun 驱动和 Android VpnService 必须在目标环境验收。P25 把入口和证据
格式固定为：

| 平台 | 一键入口 | 人工步骤 | 证据 |
|---|---|---|---|
| Windows | `scripts/e2e-windows.ps1` | 管理员 PowerShell、`wintun.dll`、网段 | daemon 日志、`tun_cake_packets_total`、适配器清理 |
| Windows 构建机 | `scripts/smoke-windows-build.sh` | 无（Linux/macOS 构建机） | 报告、zip 布局、PE32+/amd64、SHA256SUMS |
| Android | `scripts/e2e-android.sh` | 首次安装授权 VPN（其余由脚本驱动 Start/Traffic/Disconnect/Reconnect/Rebuild/Stop） | logcat、`statusJSON`、状态面板截图 |
| Android 模拟器 | `scripts/e2e-android-emulator.sh` | 无屏幕操作（app-op 授权；需 `/dev/kvm` 与 x86_64 AVD） | `dist/android-emulator-report.md`、`.e2e.log`、`.emulator.log` |

完整前置条件、判定标准和 Evidence 模板见
[`docs/acceptance/platform-acceptance.md`](acceptance/platform-acceptance.md)；
Android 关键路径的自动化细节、主机侧等价测试和当前阻塞点见
[`docs/acceptance/android-e2e.md`](acceptance/android-e2e.md)；Windows 构建/
打包冒烟和产物清单见
[`docs/acceptance/p29-win-smoke.md`](acceptance/p29-win-smoke.md)；从发布产物
安装和升级的契约清单见
[`docs/platform-install-smoke.md`](platform-install-smoke.md)。
P62 起 [`platform-smoke-matrix.md`](platform-smoke-matrix.md) §2.1/§2.2 还把
issue #10/#11 拆成 23 个可逐项复跑的场景（W-S1…W-S9、A-S1…A-S14）；目标机
行继续保持 `BLOCKED`/`NOT RUN`，不会因构建机或模拟器 PASS 而升级。
契约测试 `tests/contract/platform_contract_test.go` 会检查平台矩阵、CI 文件、
build tag 和这些验收资产是否仍然存在，防止文档与构建路径再次漂移。
