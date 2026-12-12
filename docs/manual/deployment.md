# 部署模型（骨架）

> 对应设计：`docs/DESIGN.md` §1.2、§11、§15.2。
> 当前阶段：MVP（Linux TUN，单进程、单队列、单方向优先）。

## 1. tun-cake 在路径上的位置

`tun-cake` 是**用户态 qdisc**，不是内核 qdisc 的替代挂载点。它位于 TUN 设备
与真实链路之间：

```
   应用 / 内核路由
        │ write()
        ▼
  ┌───────────┐   read()   ┌─────────────────────────────────────┐
  │  TUN dev  │───────────►│ Runner                              │
  └───────────┘            │   Enqueue → classify → flow/hash    │
        ▲                  │          → flow queue               │
        │ write()          │   Dequeue → AQM(drop/ECN) → DRR++   │
        │                  │          → shaper pacing            │
        │                  └──────────────────┬──────────────────┘
        │                                     │ PacketSink
        │                                     ▼
        │                          ┌──────────────────────┐
        └──────────────────────────│ 物理链路 / UDP / raw │
                                   └──────────────────────┘
```

- **一个方向一个 Engine**。出方向与入方向的状态完全独立；MVP 先做出方向整形
  （bufferbloat 最常见的发生点）。
- `Engine` 由**单个 goroutine 独占**，不加锁。`Runner` 另有一个读协程把 TUN
  包送入有界 channel；channel 满时**丢弃新包并计数**，绝不阻塞 TUN 读。
- 时间使用单调时钟，不做墙钟换算。

### 1.1 当前 main 分支的接线

`cmd/tun-cake -run` 目前的 `PacketSource`/`PacketSink` 都指向**同一个 TUN
设备**（TUN→Engine→TUN 的 bring-up 回环），用于在没有真实出口时联调分类、
队列与 shaper。生产形态的出口 sink（UDP 封装、raw IP、独立 TUN）仍属于
阶段 2 的后续工作，见 `internal/linkio` 中的占位实现；真实 TUN 读写路径可用
`scripts/e2e-tun.sh` 验证（§7.1）。

> 因此：当前版本可以验证“包能进出、参数能生效”，但**不等于完整的转发网关**。

## 2. 前提条件

| 项 | 要求 | 说明 |
|---|---|---|
| 内核/系统 | Linux 或 Windows 10/11 x64 | Linux 需要 `/dev/net/tun`；Windows 使用 Wintun + `wintun.dll`，详见 [PLATFORMS](../PLATFORMS.md) |
| 权限 | root/`CAP_NET_ADMIN`（Linux）或管理员（Windows） | 打开/配置 TUN 或 Wintun 适配器需要 |
| 架构 | amd64/arm64 等 Go 支持平台 | 无 cgo，单二进制 |
| Go | 1.23.1+（仅构建时） | 与 `go.mod`、`wireguard/tun` 一致 |
| 底层链路 | `noqueue` 或仅 `fq_codel` | **禁止**再套一层整形 qdisc，否则时序被二次污染 |

Android 不使用本文的 daemon/systemd/`ip` 部署路径：应用通过
`VpnService.establish()` 取得 fd，再交给 `mobile/tuncake` 的
`tuncake.Start`。构建、生命周期和真机验收见
[PLATFORMS §5](../PLATFORMS.md#5-交叉编译测试与-ci)、
[android/README.md](../../android/README.md) 和
[`docs/acceptance/android-e2e.md`](../acceptance/android-e2e.md)（关键路径、
Evidence 与当前环境阻塞点）。

检查 TUN 是否可用：

```sh
ls -l /dev/net/tun
# crw-rw-rw- 1 root root 10, 200 ... /dev/net/tun
```

## 3. 构建与安装

```sh
git clone https://github.com/medivhc/tun-cake.git
cd tun-cake
go build -trimpath -o bin/tun-cake ./cmd/tun-cake
sudo install -m 0755 bin/tun-cake /usr/local/bin/tun-cake
```

只检查配置、不碰设备（默认行为）：

```sh
tun-cake -rate 100000000 -flow triple -tin besteffort
# tun-cake configuration: tun=tun-cake0 mtu=0 rate=100000000bit/s flow=triple ...
# internal rate: 12500000 B/s (MIN_RATE clamped at 64 B/s)
```

## 4. 首次部署（手工）

```sh
# 1) 创建 TUN（持久化由 systemd-networkd/ip 配置负责，本示例为临时）
sudo ip tuntap add dev tun-cake0 mode tun
sudo ip link set dev tun-cake0 mtu 1500 up
sudo ip addr add 10.99.0.1/30 dev tun-cake0

# 2) 启动守护进程
sudo tun-cake -run \
  -tun tun-cake0 \
  -rate 100000000 \
  -flow triple \
  -tin besteffort \
  -ecn=true \
  -interval 100ms -target 5ms \
  -socket /run/tun-cake.sock
```

启动成功时日志会显示（text 格式，字段顺序可能随版本变化）：

```
time=2026-12-12T10:00:00.000+08:00 level=INFO msg=attached tun=tun-cake0 mtu=1500 rate_bits=100000000
time=2026-12-12T10:00:00.001+08:00 level=INFO msg="control socket ready" path=/run/tun-cake.sock
```

停止：`Ctrl-C` 或 `SIGTERM`。收到信号后 `main` 会关闭设备以解除阻塞读，
`Runner` 退出；正常关闭返回 0。

## 5. systemd 示例

`/etc/systemd/system/tun-cake.service`：

```ini
[Unit]
Description=tun-cake userspace CAKE qdisc
After=network-pre.target
Before=network.target
Wants=network-pre.target

[Service]
Type=simple
# TUN 设备需由独立的 networkd/脚本预先创建；本单元只负责进程
ExecStart=/usr/local/bin/tun-cake -run -tun tun-cake0 -rate 100000000 -flow triple \
  -socket /run/tun-cake.sock -metrics-listen 127.0.0.1:9090
Restart=on-failure
RestartSec=2s
AmbientCapabilities=CAP_NET_ADMIN
CapabilityBoundingSet=CAP_NET_ADMIN
NoNewPrivileges=true
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
```

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now tun-cake
journalctl -u tun-cake -f
```

## 6. 部署检查清单

- [ ] 底层接口是 `noqueue`/`fq_codel`，没有额外的 `tbf`/`htb`/`cake` 整形。
- [ ] TUN 的 MTU 与实际路径 MTU 一致；需要计费修正时通过配置文件设置
      `overhead`/`mpu`（见 [configuration.md](configuration.md)）。
- [ ] 每个方向只启动一个 Engine，避免对同一队列重复整形。
- [ ] 入口 channel 容量与读协程节奏匹配；过小会持续 `IngressDrops`。
- [ ] `-rate 0` 表示只做 AQM/DRR、不整形；需要限速时必须显式给 bit/s。
- [ ] 记录 `-seed`（测试/复现需要；`0` 表示哈希随机，BLUE PRNG 回退为 `1`）。
- [ ] 需要监控时开启 `-metrics-listen`，并确认 `/healthz`、`/metrics` 可抓取
      （见 [observability.md](observability.md)）。

## 7. 验证

```sh
# 设备与计数
ip -s link show tun-cake0

# 配置回显（不启动数据面）
tun-cake -rate 50000000 -flow dual-dst -tin diffserv4

# 真实流量（示例，需自行配置路由）
ping -f -c 10000 10.99.0.2
iperf3 -c <peer> -t 30 -P 4
```

运行中的守护进程可查：

```sh
tun-cake status
tun-cake flows -active
curl -s 127.0.0.1:9090/metrics | grep tun_cake_packets_total
```

### 7.1 真实 TUN 冒烟 / 发布验收脚本

`scripts/e2e-tun.sh` 在**独立网络命名空间**内创建 TUN、启动守护进程并注入
真实报文。发布验收默认依次运行 `shape`、`rtt`、`ecn`、`buffer`，每个场景
使用自己的 netns；`acceptance` 是这四者的别名：

| 场景 | 注入 | 断言 |
|---|---|---|
| `shape` | UDP，约 2 倍配置速率 | 交付速率与 `-rate` 偏差 ±20%；队列建立并排空；无入口溢出、无异常丢包 |
| `rtt` | diffserv4，8 Mbit，分别用 100ms/40ms interval | 低速率 tin 的 target/interval 大于全速 tin；`-interval`/`-rtt` 改变时 per-tin 值同步变化 |
| `ecn` | ECT(0) UDP 过载 | `ecn_marks > 0`（CE 标记而非尾丢）；无入口溢出；队列排空 |
| `buffer` | AQM 关闭（`-interval/-target 1h`）+ `-limit 100`，UDP 过载 | `buffer_drops > 0`；peak backlog 不超过约 2× 包数限长；队列排空；无入口溢出 |
| `ackfilter`（可选） | 同一 5 元组、递增累计 ACK 的构造纯 ACK | `ack_drops > 0`，且交付 ACK 数少于发送数 |

使用：

```sh
# 先构建一次，避免 sudo 环境下找不到 Go 工具链
go build -o bin/tun-cake ./cmd/tun-cake
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/e2e-tun.sh acceptance  # shape rtt ecn buffer
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/e2e-tun.sh buffer      # 只跑 limit 断言
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/e2e-tun.sh ackfilter   # 可选场景
sudo E2E_SCENARIOS="shape ackfilter" \
  TUNCAKE_BIN=$PWD/bin/tun-cake scripts/e2e-tun.sh
```

脚本入口会检查 `id -u`，**必须用 root 运行**；`CAP_NET_ADMIN` 不足以通过
该检查（手工启动守护进程时二者皆可）。不需要预先建 TUN 或改宿主机路由；
脚本退出时会删除 netns、设备、socket 和临时文件。可覆盖的参数：

| 环境变量 | 默认 | 说明 |
|---|---|---|
| `E2E_SCENARIOS` | `shape rtt ecn buffer` | 未给出位置参数时运行的场景 |
| `E2E_RATE_BITS` | `8000000` | `shape` 整形速率，bit/s |
| `E2E_PACKET_BYTES` | `1200` | `shape` 每个 IP 包字节数 |
| `E2E_INJECT_COUNT` | `2500` | `shape` 注入包数 |
| `E2E_INJECT_PPS` | `1667` | `shape` 注入速率；必须高于整形速率 |
| `E2E_RTT_RATE_BITS` | `8000000` | `rtt` 整形速率，bit/s |
| `E2E_RTT_TARGET_MS` | `5` | `rtt` 配置的 target，毫秒 |
| `E2E_RTT_INTERVAL_MS` | `100` | `rtt` 第一轮 interval，毫秒 |
| `E2E_RTT_SHORT_INTERVAL_MS` | `40` | `rtt` 第二轮 interval，毫秒 |
| `E2E_ECN_RATE_BITS` | `8000000` | `ecn` 整形速率 |
| `E2E_ECN_PACKET_BYTES` | `1000` | `ecn` 每个 IP 包字节数 |
| `E2E_ECN_INJECT_COUNT` | `2000` | `ecn` 注入包数 |
| `E2E_ECN_INJECT_PPS` | `12000` | `ecn` 注入速率 |
| `E2E_BUFFER_RATE_BITS` | `8000000` | `buffer` 整形速率 |
| `E2E_BUFFER_PACKET_BYTES` | `1200` | `buffer` 每个 IP 包字节数 |
| `E2E_BUFFER_INJECT_COUNT` | `2000` | `buffer` 注入包数 |
| `E2E_BUFFER_INJECT_PPS` | `12000` | `buffer` 注入速率 |
| `E2E_BUFFER_LIMIT` | `100` | `buffer` 的 `-limit`（包数） |
| `E2E_ACK_RATE_BITS` | `32000` | `ackfilter` 整形速率 |
| `E2E_ACK_COUNT` | `400` | `ackfilter` 构造的纯 ACK 数 |

典型输出（本机实测，单次运行；具体计数/字节会随机器和时序波动）：

```
e2e-tun: [shape] injected=2500 in 1.50s (1667 pps), delivered=2500 packets/3000000 bytes
e2e-tun: [shape] shaped=1000486 B/s (configured 1000000 B/s, +0.0%), peak backlog=1465200 B, drops=0, ingress_drops=0
e2e-tun: PASS [shape]: shaper honoured the configured rate and the queue drained
e2e-tun: [rtt] interval=100ms: tin0 target=5.0ms interval=100.0ms; tin1 target=36.0ms interval=131.0ms
e2e-tun: [rtt] interval=40ms: tin0 target=5.0ms interval=40.0ms; tin1 target=36.0ms interval=72.0ms
e2e-tun: PASS [rtt]: per-tin target/interval derive from rate and follow -interval/-rtt
e2e-tun: [ecn] injected=2000 delivered=2000 ecn_marks=124 drops=0
e2e-tun: PASS [ecn]: ECT(0) overload was CE-marked instead of tail-dropped
e2e-tun: [buffer] injected=2000 delivered=239 buffer_drops=1758 drops=1761 peak_backlog=120000 B limit=100 packets
e2e-tun: PASS [buffer]: -limit enforced buffer drops and the queue drained
e2e-tun: PASS [acceptance]: all scenarios (shape rtt ecn buffer) succeeded
```

发布前一键门禁（build/vet/test + 版本一致性 + tarball + 真实 TUN 验收 +
RUNBOOK 演练）：

```sh
scripts/release-checklist.sh                 # 静态 + 打包
sudo scripts/release-checklist.sh --full     # 加 acceptance + drill
sudo scripts/release-checklist.sh --all      # 再加 quick soak
```

报告写入 `dist/release-checklist-report.md` 与
`dist/runbook-drill-report.md`。`scripts/runbook-drill.sh` 单独运行时覆盖配置
拒绝、status/flows、HTTP 观测、过载计数、陈旧 socket 恢复、SIGTERM 退出和
带配置重启。

> 这是墙钟测试，用于验证真实 TUN 读写 + Runner 接线 + 整形/AQM/ACK filter，
> 不是容量基准。吞吐/时延/分配回归仍以
> [`../benchmarks.md`](../benchmarks.md) 的虚拟时钟数字为准。

## 8. 回滚

```sh
sudo systemctl disable --now tun-cake
sudo ip link del tun-cake0
# 恢复原有 qdisc（若之前手工改过）
sudo tc qdisc replace dev <iface> root noqueue
```

## 9. 常见故障

更完整的启动/运行期/日志/metrics/trace 排查见
[troubleshooting.md](troubleshooting.md)。

| 现象 | 可能原因 | 处理 |
|---|---|---|
| `open TUN: operation not permitted` | 缺 root/`CAP_NET_ADMIN` | 用 root 或补 capability |
| `open TUN: no such file or directory` | 设备未创建或名字不符 | 先 `ip tuntap add`，核对 `-tun` |
| 启动即退出、配置校验失败 | `target > interval`、`rate` 在 1..7 bit/s 等 | 按报错修正，见参数表 |
| `metrics listen ...: address already in use` | 端口被占用 | 换端口；确认没有重复实例 |
| `tracekit: invalid level` | `-trace-level` 拼写错误 | 用 `trace\|debug\|info\|warn\|error\|fatal` |
| `control: connect ... is tun-cake -run active?` | 守护进程未开或 `-socket` 不一致 | 先 `-run`；核对 `-socket` 与运行用户 |
| `/healthz` 返回 503 | 首份快照未发布（`-stats-interval` 未到） | 等一个间隔；看 `snapshot_age_seconds` |
| `/metrics` 连不上 | `-metrics-listen` 为空或 bind 失败 | 看日志 `metrics listener ready`/`metrics server` |
| 吞吐远高于 `-rate` | 内部单位误用或底层另有整形 | 检查 `RateBytes()` 与底层 qdisc |
| 延迟抖动大 | 底层还有队列 / Go timer 抖动 | 底层改 `noqueue`；关注 G1 基准 |
| 大量丢包但 AQM 计数为 0 | 入口 channel 满（`IngressDrops`） | 配置文件调大 `ingress_queue` 或降低上游突发 |
| `runner error` stage=`source.read`/`sink.write` | TUN 设备被删、权限、MTU/帧长 | 看设备与内核日志；核对 MTU |
