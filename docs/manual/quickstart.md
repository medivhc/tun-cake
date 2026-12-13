# 快速上手（Quickstart）

> 目标：5 分钟内完成「构建 → 校验配置 → 真实 TUN 冒烟 → 观察指标」。
> 适用版本：`0.4.0`（`main` 已包含 P59–P62 的发布后回归、Windows/Android
> 兼容矩阵和已知问题清单；P63 文档包同步这些入口；P64–P67 补齐 Wintun
> 适配器身份、主线回归与 CLI/HTTP 契约；P68 走查新用户上手路径并修正安装与
> CLI 文档漂移。版本与数据面未变）。
> 生产部署前请继续读 [deployment.md](deployment.md) 与
> [../RUNBOOK.md](../RUNBOOK.md) 的已知限制。

## 0. 前提

| 项 | 要求 |
|---|---|
| 系统 | Linux；`/dev/net/tun` 存在 |
| 权限 | 手工打开 TUN 需要 root 或 `CAP_NET_ADMIN`；`scripts/e2e-tun.sh` 自身要求 uid 0 |
| 构建 | Go 1.23.1+（与 `go.mod` 一致） |
| 冒烟脚本 | `iproute2`、Python 3、root |
| 可选 | `iperf3`（自测吞吐）、`jq`（查看 JSON） |

> 本节是 **Linux TUN** 路径。Windows/wintun 与 Android VpnService 是
> preview，不走手工 `ip tuntap` 流程：Windows 用管理员 PowerShell +
> `wintun.dll`（`scripts/e2e-windows.ps1`），Android 用
> `scripts/build-android-aar.sh` + `scripts/e2e-android.sh`。真机判据、
> critical_path 主机覆盖和 Evidence 模板见
> [platform-acceptance.md](../acceptance/platform-acceptance.md) 与
> [android-e2e.md](../acceptance/android-e2e.md)。当前目标机状态以
> [../known-issues.md](../known-issues.md) 和
> [../platform-smoke-matrix.md](../platform-smoke-matrix.md) §2.1/§2.2 为准：
> W7、A10 仍 `BLOCKED`，A9 `NOT RUN`；构建机 PASS 不等于目标机 PASS。

当前仍是 MVP：**单个 Engine goroutine、单方向优先、TUN 读入后再写回同一个
TUN**。它是数据面 bring-up/联调形态，不是完整的转发网关；不要把生产流量直接
压到 `-run` 上。

## 1. 构建

```bash
git clone https://github.com/medivhc/tun-cake.git
cd tun-cake
go build -trimpath -o bin/tun-cake ./cmd/tun-cake
./bin/tun-cake -version
./bin/tun-cake help        # 子命令概览与全部 flag
```

目标机没有 Go 时，直接用发布 tarball（静态二进制，含完整 docs/configs/scripts）：

```bash
make dist                 # Linux/macOS/Windows 包 + 可选 Android AAR
cd dist
sha256sum -c SHA256SUMS
tar -xzf tun-cake-0.4.0-linux-amd64.tar.gz
cd tun-cake-0.4.0-linux-amd64
sudo install -m 0755 bin/tun-cake /usr/local/bin/tun-cake
sudo install -m 0755 bin/tunbench /usr/local/bin/tunbench   # 仅基准脚本需要
tun-cake -version          # 0.4.0
```

`bin/tun-cake` 与 `bin/tunbench` 都是静态链接；不需要 Go 工具链即可运行
`scripts/e2e-tun.sh` 和 `scripts/bench-tun.sh`。

## 2. 先校验配置（不碰设备）

不加 `-run` 时只打印最终配置，不打开 TUN，也不需要 root：

```bash
./bin/tun-cake -rate 100000000 -flow triple -tin besteffort
```

应看到类似输出：

```text
tun-cake configuration: tun=tun-cake0 mtu=0 rate=100000000bit/s flow=triple tin=besteffort interval=100ms target=5ms rtt_auto=false ecn=true wash=false fwmark=0x0 priority=0 overhead=0 mpu=0 atm=none ackfilter=none memlimit=0 limit=10240 batch=64 ingress_queue=1024 seed=0 stats_interval=1s conn_timeout=30s
internal rate: 12500000 B/s (MIN_RATE clamped at 64 B/s)
control socket: ./out/tun-cake.sock
metrics listen:
runtime export:
```

要点：

- `-rate` 单位是 **bit/s**，`0` 表示不限速。写 `100000000` 才是 100 Mbit/s。
- `-limit` 是全局包数上限；与按 rate×interval 推导的字节上限
  （`bufferLimit`）共同构成队列预算，超限时从最长队列丢包（`buffer` 丢弃）。
- `-ack-filter` 默认 `none`；需要时用 `filter` 或 `aggressive`。
- `tun` 默认 `tun-cake0`，控制 socket 默认 `./out/tun-cake.sock`。

也可以先用 JSON 文件落配置：

```bash
cat >/tmp/tun-cake.json <<'JSON'
{
  "tun": "tun-cake0",
  "rate_bits": 100000000,
  "flow_mode": "triple",
  "tin_mode": "besteffort",
  "interval": "100ms",
  "target": "5ms",
  "ecn": true,
  "stats_interval": "1s",
  "conn_timeout": "30s"
}
JSON

./bin/tun-cake -config /tmp/tun-cake.json
```

优先级是 **内置默认值 < JSON 文件 < 显式 CLI 开关**。完整键表见
[configuration.md](configuration.md)。

## 3. 一条命令跑真实 TUN 验收（推荐先做）

`scripts/e2e-tun.sh` 会在**独立 netns** 里创建 TUN、启动守护进程，默认运行
发布验收四场景：

- `shape`：UDP 过载，断言交付速率与 `-rate` 偏差 ±20%、队列建立/排空、入口不溢出；
- `rtt`：diffserv4 下低速率 tin 必须得到更大的 target/interval，且 `-interval`
  改变时整套 per-tin 参数跟着变；
- `ecn`：ECT(0) 过载时必须 CE 标记而非尾丢；
- `buffer`：AQM 关闭 + 小 `-limit` 时必须产生 buffer drops，队列不超过约
  2× 包数限长，并在流量停止后排空。

```bash
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/e2e-tun.sh acceptance
```

> 脚本会在入口检查 `id -u`，必须是 root；仅有 `CAP_NET_ADMIN` 的用户不能
> 直接运行。手工启动守护进程时 root 或 `CAP_NET_ADMIN` 均可。

成功时最后一行类似：

```text
e2e-tun: PASS [acceptance]: all scenarios (shape rtt ecn buffer) succeeded
```

`scripts/e2e-tun.sh ackfilter` 仍可单独验证 ACK 过滤。脚本不会改宿主机路由，
退出时会清理 netns、TUN、socket 和临时文件。可调参数（完整表见
[deployment.md](deployment.md#71-真实-tun-冒烟--发布验收脚本)）：

| 环境变量 | 默认 | 说明 |
|---|---|---|
| `E2E_RATE_BITS` | `8000000` | 整形速率，bit/s |
| `E2E_PACKET_BYTES` | `1200` | 每个 IP 包字节数 |
| `E2E_INJECT_COUNT` | `2500` | 注入包数 |
| `E2E_INJECT_PPS` | `1667` | 注入速率；字节率需高于整形速率 |

## 4. 手工挂 TUN 并观察

先创建一个临时 TUN（由 systemd-networkd/脚本持久化时不要重复创建）：

```bash
sudo ip tuntap add dev tun-cake0 mode tun
sudo ip link set dev tun-cake0 mtu 1500 up
sudo ip addr add 10.99.0.1/30 dev tun-cake0
```

前台启动守护进程（终端 1）：

```bash
sudo ./bin/tun-cake -run \
  -tun tun-cake0 \
  -rate 100000000 \
  -flow triple \
  -tin besteffort \
  -ecn=true \
  -interval 100ms -target 5ms \
  -socket /run/tun-cake.sock \
  -metrics-listen 127.0.0.1:9090
```

> `-socket /run/tun-cake.sock` 需要 `/run` 可写；如果没有权限，省略该开关，
> 使用默认的 `./out/tun-cake.sock`，并在查询命令里传同样的路径。

另开终端（终端 2）查询：

```bash
./bin/tun-cake status -socket /run/tun-cake.sock
./bin/tun-cake flows -active -sort backlog -limit 20 -socket /run/tun-cake.sock
./bin/tun-cake status -json -socket /run/tun-cake.sock | jq '.config, .global'

curl -fsS 127.0.0.1:9090/healthz
curl -fsS 127.0.0.1:9090/metrics | grep -E 'tun_cake_(up|packets_total|drops_total|tin_backlog_bytes)'
```

停止与清理：

```bash
# 终端 1 按 Ctrl-C，或
sudo pkill -f 'tun-cake -run'
sudo ip link del tun-cake0
```

> 当前 `PacketSink` 写回的是同一个 TUN，适合验证「包能进出、参数能生效」，
> 不等于完整转发。真实转发/出口 sink 仍属于后续工作。

## 5. 先看哪些指标

| 指标 | 用途 |
|---|---|
| `tun_cake_up` | 是否已发布首份快照；启动初期 `0` 正常 |
| `tun_cake_packets_total` / `tun_cake_bytes_total` | 已交付包/字节 |
| `tun_cake_drops_total` | AQM/入队错误等聚合丢弃；**不含 `ingress`** |
| `tun_cake_drop_reasons_total{reason=...}` | `blue\|overlimit\|ack\|buffer\|ingress` |
| `tun_cake_tin_backlog_bytes` | 每 tin 当前排队字节 |
| `tun_cake_snapshot_age_seconds` | 快照是否陈旧 |

三个最容易误判的点：

- `ingress` 是入口 channel 满导致的隐性丢包，**不进入 `drops_total`**。
- `tun_cake_tin_avg_delay_seconds` / `peak` 与 `tun_cake_rtt_seconds` 都是
  **引擎内 sojourn（RTT 代理）**，不是端到端 TCP RTT；`peak` 重启归零。
- `buffer` 丢弃从 P11 起真实生效：backlog 超过 `limit` 包数或 `bufferLimit`
  字节上限时从最长队列丢包，可据此判断队列是否到达预算上界。

更多指标语义、告警阈值和排障决策树见 [observability.md](observability.md) 与
[../RUNBOOK.md](../RUNBOOK.md)。

## 6. 下一步

- 部署模型、systemd、验证与回滚：[deployment.md](deployment.md)
- TUN 权限、缓冲预算与 AQM 调参：[ops-runbook.md](ops-runbook.md)
- 全部 CLI 开关、`status`/`flows` 字段与退出码：[cli.md](cli.md)
- JSON 配置键、日志与优先级：[configuration.md](configuration.md)
- 参数单位、默认值与实现状态：[parameters.md](parameters.md)
- 核心模块 Go API 与错误语义：[../contracts.md](../contracts.md)
- 当前已知问题、目标机阻塞与关闭规则：[../known-issues.md](../known-issues.md)
- 指标、告警与故障排查：[observability.md](observability.md)、[../RUNBOOK.md](../RUNBOOK.md)
- 合成流量基准与基线数字：[../benchmarks.md](../benchmarks.md)
- Windows/Android 19 项接入冒烟 + 23 个 issue #10/#11 场景：
  [../platform-smoke-matrix.md](../platform-smoke-matrix.md)
- Windows/Android 平台验收与 critical_path 覆盖：
  [platform-acceptance.md](../acceptance/platform-acceptance.md)、
  [android-e2e.md](../acceptance/android-e2e.md)
