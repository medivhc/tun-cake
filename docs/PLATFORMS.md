# 平台支持（PLATFORMS）

> 更新：2026-12-12 · W-31 Android 支持

## 1. 支持矩阵

| 平台 | 架构 | 状态 | TUN 后端 |
|---|---|---|---|
| Linux | amd64 / arm64 | GA（1.2.0） | `wireguard/tun` + `/dev/net/tun` |
| Android | arm64 | W-31 预览 | `VpnService.establish()` fd + `tunio.OpenFD` |
| Android | armv7 / x86 | 未验证 | 同上，需自行交叉编译 |
| 其他 | — | 不支持 | `tunio.Open` 返回 `ErrUnsupported` |

Android 只支持 **fd 路径**：应用不能打开 `/dev/net/tun`，必须由
`VpnService` 创建接口并把 `ParcelFileDescriptor` 交给 Go。Linux 的
`tunio.Open(name, mtu)` 在 Android 上会返回
`tunio: unsupported: Android uses VpnService.establish() + OpenFD`。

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
tunio.OpenFD(fd, cfg) ── dup(2) + O_NONBLOCK ──► os.File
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

- 该版本没有 `tun_android.go`，也没有 `CreateTUNFromFile`/fd 构造入口；
  上游后来把 Android TUN 路径移出了 `wireguard-go` 的通用 `tun` 包。
- 因此不能在这个版本上“直接复用” `wireguard/tun` 的 Android 实现。

本实现只复用设计中的边界：`tunio.Device` 接口和 `engine.TUNSource/TUNSink`。
`OpenFD` 是一个 ~150 行的原生 fd 后端，只依赖 `read(2)`/`write(2)`，不把
`wireguard/tun` 类型泄漏到 engine。以后升级依赖时，可以在 `tunio` 内替换
后端而不改 engine、mobile facade 或 Android 工程。

## 3. 帧边界与 MTU

Android TUN 与 Linux TUN 的适配层有两点关键差异：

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
- **fd 所有权**：`OpenFD` 对传入 fd 做 `dup(2)`，只关闭自己的副本。Kotlin
  必须保留并关闭 `ParcelFileDescriptor`；重建时在新 fd 接入后再关闭旧 PFD。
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
编译”，真正的断言在主机 `go test ./...` 中运行。`.github/workflows/android.yml`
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

`build-android-aar.sh` 固定了 `golang.org/x/mobile` 版本，并通过临时模块
把 gomobile 的 JNI 依赖与仓库 `go.mod` 隔离；不需要把 `x/mobile` 加进
tun-cake 的依赖图。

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
