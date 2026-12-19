# tun-cake

Userspace CAKE qdisc (fq_codel + DRR shaper) implemented at the TUN layer.

Linux 是 GA（0.5.0）；Windows/Wintun 与 Android VpnService 是 preview；macOS
目前只提供可构建、可启动的发布包。`-run` 是 **in-place qdisc**：单个 Engine
goroutine 从 TUN 读包、排队/整形后再写回同一个 TUN，用于 bring-up、联调和
单机出口整形，还不是完整转发网关。生产转发请先读
[docs/manual/deployment.md](docs/manual/deployment.md) 与
[docs/RUNBOOK.md](docs/RUNBOOK.md) 的已知限制。

> **按用户旅程阅读**
> [1 安装](#install) → [2 首次运行](#first-run) → [3 核心场景与示例](#scenarios)
> → [4 Windows / Android / macOS 接入](#platforms) → [5 故障排查](#troubleshooting)
> → [6 长稳、发布与版本](#release) → [7 文档地图](#docs-map)
>
> 只想 5 分钟跑起来：[docs/manual/quickstart.md](docs/manual/quickstart.md)。

<a name="install"></a>
## 1. 安装

### 1.1 预编译包（Linux，推荐）

从 GitHub Releases 下载 `tun-cake-0.5.0-linux-amd64.tar.gz`（arm64 换
`linux-arm64`）与 `SHA256SUMS`，先校验再安装：

```bash
VERSION=0.5.0
sha256sum -c SHA256SUMS --ignore-missing
tar -xzf tun-cake-$VERSION-linux-amd64.tar.gz
sudo install -m 0755 tun-cake-$VERSION-linux-amd64/bin/tun-cake /usr/local/bin/tun-cake
sudo install -m 0755 tun-cake-$VERSION-linux-amd64/bin/tunbench /usr/local/bin/tunbench  # 仅基准脚本需要
tun-cake version          # 0.5.0
```

包内已带 `docs/`、`configs/` 和 `scripts/`，不需要 Go 工具链就能运行
`scripts/e2e-tun.sh`、`scripts/bench-tun.sh` 与 `scripts/user-acceptance.sh`。
完整打包与校验流程见 [docs/RELEASE.md](docs/RELEASE.md)。

### 1.2 从源码构建

```bash
git clone https://github.com/medivhc/tun-cake.git
cd tun-cake
go build -trimpath -o bin/tun-cake ./cmd/tun-cake
./bin/tun-cake version
./bin/tun-cake help        # 子命令与全部 flag
```

需要 Go 1.23.1+（与 `go.mod` 一致）。要一次产出 Linux/macOS/Windows/Android
发布件，用 `make dist`，见 [第 6 节](#release)。

### 1.3 Linux 前提

| 项 | 要求 |
|---|---|
| 系统 | Linux；`/dev/net/tun` 存在 |
| 权限 | 打开 TUN 需要 root 或 `CAP_NET_ADMIN`；`scripts/e2e-tun.sh` 自身要求 uid 0 |
| 工具 | `iproute2`；真实 TUN 脚本需要 Python 3 |
| 可选 | `iperf3`（吞吐自测）、`jq`（查看 JSON） |

第一次运行前先确认设备与权限：

```bash
ls -l /dev/net/tun
sudo true
ip -V
```

### 1.4 平台状态

| Platform | Arch | Status | TUN backend | Build / entry point |
|---|---|---|---|---|
| Linux | amd64 / arm64 | GA (0.5.0) | `wireguard/tun` + `/dev/net/tun` | `go build ./cmd/tun-cake` |
| macOS | amd64 / arm64 | W-32 package only | `tunio.Open` returns `ErrUnsupported` | `make dist` (cross-compiled) |
| Windows | amd64 | W-30 preview | Wintun session via `wintun.dll` | `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o bin/tun-cake.exe ./cmd/tun-cake` |
| Android | arm64 | W-31 preview | `VpnService.establish()` fd + `tunio.OpenFD` | `scripts/build-android-aar.sh` then `(cd android && ./gradlew :app:assembleDebug)` |
| Android | armv7 / x86 | unverified | same fd path | cross-compile only |
| Other | — | unsupported | `tunio.Open` returns `ErrUnsupported` | — |

- **Windows (W-30 preview)**：原生 Wintun 会话
  （`internal/tunio/wintun.go`），需要管理员进程，以及与 `tun-cake.exe`
  同架构、放在同目录的 `wintun.dll`。
- **Android (W-31 preview)**：通过 `tunio.OpenFD` 接入
  `VpnService.establish()` 返回的 fd；fd 路径没有 packet-info 头和 vnet
  header，`internal/session` 在 fd 被系统替换时重建 engine。
- **macOS (W-32 package)**：`make dist` 交叉编译 `darwin/amd64` 与
  `darwin/arm64`，CLI 和 tunbench 可以构建、启动，但尚无 utun 后端，不能承载
  流量。

目标机状态与已知阻塞以 [docs/known-issues.md](docs/known-issues.md) 为准：
Windows W7、Android A10 仍 `BLOCKED`，Android A9 `NOT RUN`。构建机 PASS
只代表交叉编译/打包/主机侧测试通过，不会被升级成目标机 PASS。

矩阵细节、帧边界、MTU 和 fwdstack 组合接口见
[docs/PLATFORMS.md](docs/PLATFORMS.md)；最小 Android demo 见
[android/README.md](android/README.md)；真机验收与证据模板见
[docs/acceptance/platform-acceptance.md](docs/acceptance/platform-acceptance.md)
与 [docs/acceptance/android-e2e.md](docs/acceptance/android-e2e.md)。

<a name="first-run"></a>
## 2. 首次运行

下面的顺序是：**先校验配置 → 再用脚本跑真实 TUN → 最后手工观察**。每一步
都可以单独停下来，不需要一次全部做完。

### 2.1 命令速查（先跑这几条）

守护进程用 flag 启动，运行期查询用 `status`/`flows` 子命令。下表按用户旅程
排列，完整开关、字段和退出码见 [docs/manual/cli.md](docs/manual/cli.md)。

| 想做什么 | 命令 | 说明 |
|---|---|---|
| 看版本 | `tun-cake version` | 等价 `tun-cake -version` |
| 校验配置（不碰设备、不用 root） | `./bin/tun-cake -config examples/edge-100mbit.json` | 只打印最终配置 |
| 临时覆盖一个值 | `./bin/tun-cake -config examples/edge-100mbit.json -rate 200000000` | 优先级：默认值 < 文件 < 显式开关 |
| 启动数据面 | `sudo ./bin/tun-cake -run -config examples/edge-100mbit.json -socket /run/tun-cake.sock -metrics-listen 127.0.0.1:9090` | 读写已存在的 TUN |
| 查运行快照 | `./bin/tun-cake status -socket /run/tun-cake.sock` | 加 `-json` 输出机器可读 |
| 查连接表 | `./bin/tun-cake flows -active -sort qlen -limit 20` | 支持 `-state`/`-hash`/`-json` |
| 只读导出 trace | `./bin/tun-cake trace export --dir ./out --event 'queue.*' --format logfmt` | 不启动 daemon；支持 `json-array`/`csv`/`logfmt` 与 `--agg count/sum/avg/p95 --group-by ... --top N`；`--runtime FILE` 单独导出 `tun-cake.runtime/v1` JSONL，不改输入 |
| 抓指标/健康检查 | `curl -fsS 127.0.0.1:9090/metrics`、`curl -fsS 127.0.0.1:9090/healthz` | 需 `-metrics-listen` |
| 真机 TUN 验收 | `sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/e2e-tun.sh acceptance` | 独立 netns，退出自动清理 |
| 用户故事验收 | `sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/user-acceptance.sh call bloat` | 报告写到 `dist/` |
| 长稳/发布门禁 | `sudo scripts/soak-tun.sh`（quick）、`sudo SOAK_PROFILE=full scripts/soak-tun.sh`（24 小时）、`sudo scripts/release-checklist.sh --full` | 默认 quick 约 2 分钟；发布前跑 full |
| 查帮助 | `tun-cake help`、`tun-cake help status` | 守护进程不接受位置参数 |

### 2.2 先校验配置（不打开设备）

不加 `-run` 时只打印最终配置，不碰 TUN，也不需要 root：

```bash
./bin/tun-cake -config examples/edge-100mbit.json
# 或者直接用 CLI 覆盖一个值
./bin/tun-cake -rate 100000000 -flow triple -tin besteffort
```

应看到类似输出：

```text
tun-cake configuration: tun=cake0 mtu=1500 rate=95000000bit/s flow=triple tin=diffserv4 interval=100ms target=5ms ...
internal rate: 11875000 B/s (MIN_RATE clamped at 64 B/s)
control socket: ./out/tun-cake.sock
metrics listen:
```

优先级是 **内置默认值 < JSON 文件 < 显式 CLI 开关**。`-rate` 的单位是
**bit/s**，`0` 表示不限速；完整键表见
[docs/manual/configuration.md](docs/manual/configuration.md)。

### 2.3 一条命令跑真实 TUN 验收（推荐先做）

`scripts/e2e-tun.sh` 在独立 network namespace 里创建 TUN、启动 daemon，默认
运行发布验收四场景：

- `shape`：UDP 过载时交付速率与 `-rate` 偏差 ±20%，队列建立/排空，入口不溢出；
- `rtt`：diffserv4 下低速率 tin 得到更大的 target/interval，且 `-interval`
  改变时整套 per-tin 参数跟着变；
- `ecn`：ECT(0) 过载时 CE 标记而非尾丢；
- `buffer`：AQM 关闭 + 小 `-limit` 时产生 buffer drops，队列不超过约 2× 包数
  限长，并在流量停止后排空。

```bash
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/e2e-tun.sh acceptance
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/e2e-tun.sh shape       # 只跑一个
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/e2e-tun.sh ackfilter   # 可选
```

成功时最后一行类似：

```text
e2e-tun: PASS [acceptance]: all scenarios (shape rtt ecn buffer) succeeded
```

脚本不会改宿主机路由，退出时清理 netns、TUN、socket 和临时文件。断言细节和
可调参数见
[docs/manual/deployment.md §7.1](docs/manual/deployment.md#71-真实-tun-冒烟--发布验收脚本)。

### 2.4 手工挂一个临时 TUN（可观察、可清理）

用一个 throw-away netns 看包怎么进出，不碰宿主机路由：

```bash
go build -trimpath -o bin/tun-cake ./cmd/tun-cake

sudo ip netns add cake-lab
sudo ip netns exec cake-lab ip link set lo up
sudo ip netns exec cake-lab ip tuntap add dev cake0 mode tun
sudo ip netns exec cake-lab ip link set cake0 mtu 1500 up
sudo ip netns exec cake-lab ip addr add 10.10.0.1/24 dev cake0

# 终端 1：daemon 读写 cake0；控制 socket 放在宿主机 /tmp
sudo ip netns exec cake-lab ./bin/tun-cake -run -tun cake0 \
  -rate 8000000 -socket /tmp/tun-cake-lab.sock -trace-dir ""

# 终端 2：向 TUN 灌 2000 个 UDP 包，再读计数器
sudo ip netns exec cake-lab python3 - <<'PY'
import socket, time
s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
payload = b"x" * 1200
for _ in range(2000):
    s.sendto(payload, ("10.10.0.2", 9999))
    time.sleep(0.0005)
PY
./bin/tun-cake status -socket /tmp/tun-cake-lab.sock
./bin/tun-cake flows -socket /tmp/tun-cake-lab.sock -active

# 清理：终端 1 按 Ctrl-C，然后
sudo ip netns del cake-lab
```

daemon 是 in-place qdisc：它从 `cake0` 读、写回 `cake0`，所以这个例子验证的是
分类、排队、整形和计数器，不是端到端转发。若 `status` 的包计数一直是 0，先
确认确实有流量写进这个 TUN（见 [5 故障排查](#troubleshooting)）。

### 2.5 用 JSON 配置启动

把站点默认值放进文件，CLI 只做一次性覆盖：

```bash
sudo ./bin/tun-cake -run -config /etc/tun-cake/config.json \
  -socket /run/tun-cake.sock \
  -metrics-listen 127.0.0.1:9090

# 临时把速率改成 200 Mbit/s，其他仍用文件
sudo ./bin/tun-cake -run -config /etc/tun-cake/config.json -rate 200000000
```

进程日志默认走 stderr，可切 JSON 便于采集：

```bash
sudo ./bin/tun-cake -run -log-level debug
sudo ./bin/tun-cake -run -log-format json
```

`-metrics-listen`、`-export-json` 和 trace 开关属于观测面，下一节的核心场景
会给出完整示例；键与优先级见
[docs/manual/configuration.md](docs/manual/configuration.md)。

### 2.6 停止与清理

- 前台运行时按 `Ctrl-C`；`SIGTERM` 会走同一套关闭流程。
- 手工创建 TUN 时，停止 daemon 后再删除设备或 netns。
- 控制 socket 文件由 daemon 管理；确认进程已退出后再清理残留文件。

<a name="scenarios"></a>
## 3. 核心场景与示例

每个场景都有可直接运行的 JSON 配置，位于
[`examples/`](examples/README.md)。先校验、再启动、最后用 `status` 或脚本
验收。所有命令都假设二进制在 `./bin/tun-cake`，控制 socket 在
`/run/tun-cake.sock`（没有写权限时换成 `./out/tun-cake.sock`）。

| 场景 | 示例配置 | 推荐验证 |
|---|---|---|
| 出口整形：把上行压到签约速率 | [`examples/edge-100mbit.json`](examples/edge-100mbit.json) | `scripts/e2e-tun.sh shape` |
| 语音/视频优先：低时延 tin | [`examples/low-latency-voice.json`](examples/low-latency-voice.json) | `scripts/user-acceptance.sh call` |
| 抑制 bufferbloat：纯 AQM | [`examples/bufferbloat-aqm-only.json`](examples/bufferbloat-aqm-only.json) | `scripts/user-acceptance.sh bloat` |
| 多主机公平：按主机分队列 | [`examples/fair-share-hosts.json`](examples/fair-share-hosts.json) | `scripts/user-acceptance.sh fair` |
| 观测与追踪：所有场景通用 | 无需单独配置 | `status` / `flows` / `/metrics` / tracekit |

### 3.1 出口整形：把上行压到签约速率

适用：家庭/分支出口、上游已经限速但仍想控制排队；或者需要把一条链路的
可用带宽稳定在签约速率的 95%。

```bash
sudo ./bin/tun-cake -run -config examples/edge-100mbit.json \
  -socket /run/tun-cake.sock -metrics-listen 127.0.0.1:9090

# 另一个终端
./bin/tun-cake status -socket /run/tun-cake.sock
curl -fsS 127.0.0.1:9090/metrics | grep -E 'tun_cake_(packets_total|drops_total|tin_backlog_bytes)'
```

关键点：

- `rate_bits` 取链路实测上行的约 95%，给突发和二层开销留余量；不要超过真实
  上行，否则队列会在上游而不是本机堆积。
- `overhead=-14` / `mpu=64` 是 TUN/以太网计费的常见起点，按实际封装校准。
- 用 `scripts/e2e-tun.sh shape` 做发布级断言；它使用自己的 netns 和参数，不会
  读取这个 JSON。

### 3.2 语音/视频优先：低时延 tin

适用：一条上行同时跑大文件下载和实时通话，希望语音/视频不被 bulk 流量拖慢。
配置使用 `diffserv4`、`target=2ms`、`interval=50ms`，并缩小队列预算。

```bash
sudo ./bin/tun-cake -run -config examples/low-latency-voice.json \
  -socket /run/tun-cake.sock -metrics-listen 127.0.0.1:9090

# 产品级验收：语音流 vs 饱和下载
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/user-acceptance.sh call
```

没有真实语音流时，可以用 EF 标记的 ping 观察 Voice tin：

```bash
# 0xB8 = DSCP EF(46) << 2；具体工具支持见发行版
ping -Q 0xB8 -c 50 10.10.0.2
./bin/tun-cake status -socket /run/tun-cake.sock
```

看 `status` 的每 tin `AVG DELAY` 和 `ECN`/`DROPS`：Voice tin 应保持低 sojourn，
bulk/best-effort tin 可以排队。若上游 DSCP 不可信，保持 `besteffort` 或加
`-wash`，不要仅靠标记做隔离。`target` 越小越激进，先确认业务能接受 ECN
标记或丢弃。

### 3.3 抑制 bufferbloat：纯 AQM

适用：上游已经限速（例如光猫/运营商 CPE），本机只想压排队时延，不再做令牌
整形：

```bash
sudo ./bin/tun-cake -run -config examples/bufferbloat-aqm-only.json \
  -socket /run/tun-cake.sock -metrics-listen 127.0.0.1:9090

sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/user-acceptance.sh bloat
curl -fsS 127.0.0.1:9090/metrics | \
  grep -E 'tun_cake_(drops_total|drop_reasons_total|tin_avg_delay_seconds|tin_backlog_bytes)'
```

`rate_bits=0` 表示不做令牌整形，只保留 AQM/DRR；此时不能用 `backlog/rate`
估算时延。看 `drop_reasons_total{reason="blue"}` 和
`tin_avg_delay_seconds`：目标是时延有界、丢包归因到 AQM，而不是 `buffer`
或 `ingress`。`buffer` 表示队列撞到包数/字节预算；`ingress` 表示入口
channel 满，且不会进入 `drops_total`，排障时要单独看。详见
[docs/RUNBOOK.md §2.4](docs/RUNBOOK.md#24-丢弃归因)。

### 3.4 多主机公平：按主机分队列

适用：一个出口后面有多台主机/客户端同时 backlog，希望每台主机拿到可比的
带宽，而不是被少数大流占满。`flow_mode=hosts` 把源/目的主机纳入哈希。

```bash
sudo ./bin/tun-cake -run -config examples/fair-share-hosts.json \
  -socket /run/tun-cake.sock -metrics-listen 127.0.0.1:9090

sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/user-acceptance.sh fair
./bin/tun-cake flows -socket /run/tun-cake.sock -active -sort backlog -limit 20
```

`hosts` 模式下多个五元组可能共享同一个 flow hash，`flows` 的 `FLOW` 列只是
描述性信息；需要精确过滤时用 `-hash`。如果要按连接而不是按主机公平，改用
`flow_mode=triple`（默认）。真实 TUN 部署里，进入同一个 TUN 的多主机流量才能
被这台 qdisc 看到；跨接口转发需要外围转发组件配合。

### 3.5 观测、指标与 trace（所有场景通用）

#### 3.5.1 `status` 与 `flows`

daemon 在 `-run` 期间按 `-stats-interval`（默认 1s）把只读快照发布到控制
socket；查询命令不会进入数据包路径：

```bash
./bin/tun-cake status
./bin/tun-cake status -json
./bin/tun-cake flows -active -sort qlen -limit 20
./bin/tun-cake flows -state bulk -json
./bin/tun-cake flows -hash 0x89abcdef
```

`status` 报告全局/每 tin 计数器、队列丢弃、ECN 标记和分类命中率。命中率是
`classify_hits / (classify_hits + classify_misses)`：命中表示包复用了已有
flow-table 项，未命中表示新建了一项。`flows` 复用 CAKE 的 set-associative
flow table，不额外维护 conntrack；行里显示 hash、DRR 状态、队列长度/backlog、
每流丢弃/ECN、包/字节总量、空闲时间和最近五元组。空闲行保留
`-conn-timeout`（默认 30s，`0` 表示不保留）。

两个命令都支持 `-format table|json` 与 `-json`；控制 socket 默认
`./out/tun-cake.sock`，空 `-socket` 关闭控制面。字段、排序键和退出码见
[docs/manual/cli.md](docs/manual/cli.md)。

#### 3.5.2 HTTP 指标与健康检查

```bash
sudo ./bin/tun-cake -run -config examples/edge-100mbit.json \
  -metrics-listen 127.0.0.1:9090
curl -fsS 127.0.0.1:9090/metrics | head
curl -fsS 127.0.0.1:9090/healthz
curl -fsS 127.0.0.1:9090/status | jq '.config, .global'
```

`/metrics` 导出全局/每 tin 计数器、队列深度、丢弃比例、RTT sojourn 直方图与
trace 缓存计数（`tun_cake_trace_*`，仅首份快照后出现）；
`/healthz` 在首份快照发布前返回 503；`/status` 与 `tun-cake status -json`
同源。`-rtt-auto` 会把每 tin sojourn 的 EWMA 反馈给 Cobalt
target/interval，在 `[target/4, target]` 内收紧/恢复；默认关闭，保持内核
静态行为。指标语义和告警阈值见
[docs/manual/observability.md](docs/manual/observability.md) 与
[docs/RUNBOOK.md](docs/RUNBOOK.md)。

#### 3.5.3 运行时 JSONL 导出

不接 Prometheus 时，按固定间隔追加结构化样本：

```bash
sudo ./bin/tun-cake -run -config examples/edge-100mbit.json \
  -export-json /var/lib/tun-cake/runtime.jsonl -export-interval 5s
tail -n 1 /var/lib/tun-cake/runtime.jsonl | jq .
```

每行包含累计计数器、区间增量、队列深度、入队到出队时延、丢弃原因、连接表
规模和每 tin DRR 分配。写盘在独立 goroutine，磁盘卡住时丢样本而不是阻塞
数据面；schema 与轮转见
[docs/manual/observability.md §3](docs/manual/observability.md#3-运行时-jsonl-导出)。
需要离线批量导出该文件时，用独立只读入口（不与 tracekit NDJSON 混扫）：

```bash
./bin/tun-cake trace export --runtime /var/lib/tun-cake/runtime.jsonl \
  --last 10m --format csv -o runtime.csv
```

<a name="tracing"></a>
#### 3.5.4 tracekit 事件

daemon 把 [tracekit](https://github.com/medivhc/tracekit) 接到数据面。`-run`
时默认把 NDJSON 写到 `./out`：

```bash
sudo ./bin/tun-cake -run -config examples/edge-100mbit.json
ls ./out/tracekit-*.ndjson

# 内置只读导出，无需外部 tracekit CLI
tun-cake trace export --dir ./out --event 'queue.*' --level warn
tun-cake trace export --dir ./out --last 10m --format csv -o recent.csv
tun-cake trace export --dir ./out --trace 0x10 --format logfmt
tun-cake trace export --dir ./out --agg p95 --agg-field dur --group-by event --top 5

# 运行时 JSONL（tun-cake.runtime/v1）单独选择输入并按 trace_id/时间窗对齐
tun-cake trace export --runtime /var/lib/tun-cake/runtime.jsonl --trace 0x10 --last 10m --format csv
tun-cake trace export --runtime /var/lib/tun-cake/runtime.jsonl --agg sum --agg-field queue.depth_bytes --group-by trace

# 也可用外部 tracekit CLI 查询（在 tracekit 仓库里构建）
(cd /path/to/tracekit && go build -o /tmp/tracekit ./cmd/tracekit)
/tmp/tracekit query --dir ./out --event 'queue.*' --level warn
/tmp/tracekit stats --dir ./out --by event --top 10
```

| flag | 默认 | 含义 |
| --- | --- | --- |
| `-trace-dir` | `./out` | NDJSON 目录；空字符串表示只留在内存 |
| `-trace-level` | `info` | 最低级别（`trace`/`debug`/`info`/`warn`/`error`/`fatal`） |
| `-trace-capacity` | `32768` | 内存 ring 槽位；`0`=32768，上限 1048576，正值向上取整到 2 的幂 |
| `-trace-flush` | `100ms` | 后台 drain/flush 周期；`0`=100ms，范围 1ms…10s，非零 `<1ms` 钳到 1ms 并告警 |

`-trace-dir ""` 仅保留内存 ring（不建目录、不写文件、不启动后台 flush），
`status` 的 `trace` 对象与 `/metrics` 的 `tun_cake_trace_*` 磁盘计数恒为 0；
非空目录按 tracekit 默认 8 MiB 分段轮转，但**不会自动删除旧段**，生产需外部
保留策略。ring 容量/已用/丢弃/写错误/分段与磁盘文件数/字节数从 `status`
（`trace` 对象）和 `/metrics` 可观测，口径见
[docs/manual/observability.md §5](docs/manual/observability.md#5-trace-缓存配置与磁盘预算)。默认容量 32768 保持 0.4.0 兼容行为，显式 `-trace-capacity 65536` 才
对齐 tracekit SDK 默认；非法值在打开 TUN 前直接失败。两个开关支持
`PLTN_TUNCAKE_TRACE_CAPACITY` / `PLTN_TUNCAKE_TRACE_FLUSH`，显式 CLI 优先。

每行带 `trace`、`span`、`parent` id；启动日志会打印
`msg="trace session started" trace_id=0x...`。事件类别：

| event | level | source |
| --- | --- | --- |
| `session.start`, `session.stop` | info | daemon lifecycle |
| `queue.enqueue` | info | engine ingress |
| `queue.dequeue` | info | engine egress (with sojourn) |
| `queue.drop` | warn | Cobalt/BLUE drop (with reason) |
| `queue.mark` | info | ECN CE marking |
| `queue.empty` | info | flow drained / Cobalt state transition |
| `tin.select` | debug | DRR++ tin selection |
| `flow.new` | info | connection entered the flow table |
| `flow.close` | info | connection queue drained |
| `ack.filter` | info | redundant TCP ACK filtered (drop accounting) |
| `runner.error` | error | TUN source read, sink write or dequeue failures |
| `session.error` | error | runner stopped with a non-cancel error |
| `engine.error` | error | engine construction failed at startup |
| `control.error` | error | control-plane listen/serve failed |
| `metrics.error` | error | metrics listener failed |
| `runtime.export` | debug/warn/error | runtime JSONL record written, the write failed, or startup failed |

字段全集（含纳秒 `sojourn`/`age` 与 `flow`/`tin` 标签）见
[docs/manual/troubleshooting.md §7](docs/manual/troubleshooting.md#7-trace-接入点核对)。
仓库内 vendored 的 `third_party/tracekit` 是 **library-only**，固定
tracekit **v0.5.0**（上游 tag `2b84863672e6506101ecdc40b175b30f8fccb9f3`，
见 `third_party/tracekit/VERSION`）；查询 CLI 请从 tracekit 仓库构建。tun-cake 内置只读 `tun-cake trace export` 子命令，可离线
导出 `json-array`/`csv`/`logfmt`（`--skip-bad` 跳过坏行，`--limit` 命中上限
即停止扫描，`-o` 拒绝覆盖输入分段），并支持 `--agg count|sum|avg|p95`、
`--agg-field`、`--group-by`、`--top` 聚合；golden 语料位于
`tests/contract/testdata/v05/golden/`。`--runtime FILE` 单独读取
`tun-cake.runtime/v1` JSONL，按 `trace_id` 与时间窗对齐，保留
`counter_reset` 并标注 `sequence_gap`/`sequence_missing`，golden 位于
`tests/contract/testdata/v05/golden-runtime/`。无外部依赖且不修改输入文件。
`tracekit.Emit` 使用预分配 ring 和后台 writer，ring 满时
事件会被丢弃并计入 `Tracer.Stats()`，不会阻塞 engine goroutine。NDJSON
分段不会自动删除，高 pps 链路请自行做容量/轮转。

<a name="platforms"></a>
## 4. Windows / Android / macOS 接入

> 统一安装、升级、回滚与卸载步骤见 [docs/install.md](docs/install.md)；
> issue #10/#11 的闭环判据与剩余 BLOCKED 项见
> [docs/platform-closure.md](docs/platform-closure.md)。

Linux 的安装、首次运行和核心场景见前两节；这一节只讲预览平台的差异。

### 4.1 Windows（W-30 preview）

```powershell
# 在仓库根目录，管理员 PowerShell
$env:GOOS = "windows"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "0"
go build -o bin\tun-cake.exe .\cmd\tun-cake

# 从 https://www.wintun.net/ 下载同架构 wintun.dll，放在 exe 同目录
Copy-Item .\wintun.dll .\bin\wintun.dll

# 启动 daemon；另一个管理员窗口配置接口地址
.\bin\tun-cake.exe -run -tun "tun-cake0" -mtu 1500 `
  -rate 100000000 -metrics-listen 127.0.0.1:9090

$if = Get-NetAdapter -Name "tun-cake0"
New-NetIPAddress -InterfaceIndex $if.ifIndex -IPAddress 10.99.0.1 -PrefixLength 24
Set-NetIPInterface -InterfaceIndex $if.ifIndex -NlMtu 1500
Invoke-RestMethod http://127.0.0.1:9090/status
```

先跑构建/打包冒烟，再上真机流量：

```powershell
.\scripts\smoke-windows.ps1          # 无驱动：build/vet/test/-version + 缺失 dll 的报错
.\scripts\e2e-windows.ps1            # 真实 Wintun 流量（目标机）
```

Wintun 适配器、地址和路由由 Windows/运维管理；daemon 只负责包读写、AQM 和
整形。安装、清理、时钟语义与验收证据见
[docs/PLATFORMS.md §9](docs/PLATFORMS.md#9-windows--wintunw-30-预览) 与
[docs/acceptance/platform-acceptance.md](docs/acceptance/platform-acceptance.md)。

### 4.2 Android（W-31 preview）

Android 不能打开 `/dev/net/tun`，必须由 `VpnService.establish()` 创建接口并把
`ParcelFileDescriptor` 交给 Go。示例工程只路由 `10.8.0.0/24`，避免把手机正常
流量黑洞掉。

```bash
export ANDROID_HOME=$HOME/Android/Sdk
export ANDROID_NDK_HOME=$ANDROID_HOME/ndk/<version>

# 仓库根目录：构建 arm64 AAR 到 app/libs/
scripts/build-android-aar.sh

# 构建并安装 demo
(cd android && ./gradlew :app:assembleDebug)
adb install -r android/app/build/outputs/apk/debug/app-debug.apk
```

App 内的按钮对应 `Tuncake.start(fd, configJSON)`、`rebuild(newFd)`、
`disconnect()`、`stop()` 与 `statusJSON()`；Kotlin 仍持有并关闭
`ParcelFileDescriptor`，Go 侧只对副本设置 `F_DUPFD_CLOEXEC` 并接管该副本，
不会把 fd 继承给宿主的 `exec`。真机 critical path 是
**服务启动 → 隧道挂接 → 流量 → 断流 → 重连 → 重建 fd → 停止**：

```bash
export ANDROID_SERIAL=<adb-serial>   # 多设备时指定
scripts/e2e-android.sh
```

脚本通过 logcat token 判定，不依赖屏幕坐标；前置条件、证据模板和当前设备
阻塞见 [android/README.md](android/README.md) 与
[docs/acceptance/android-e2e.md](docs/acceptance/android-e2e.md)。主机侧也可以
不接设备验证同一条 Go 路径：

```bash
go test ./mobile/tuncake -run 'CriticalPath|Reconnect' -v -count=1
go test ./tests/integration -run AndroidFD -v -count=1
```

### 4.3 macOS（W-32 仅打包）

```bash
make dist TARGETS="darwin/amd64 darwin/arm64"
```

产物可以启动 `bin/tun-cake -version` 和 CLI，但 `tunio.Open` 返回
`ErrUnsupported`，没有 utun 后端，不能承载流量。打包路径用于验证发布脚本和
跨平台构建；数据面支持需要后续 utun 迭代。

<a name="troubleshooting"></a>
## 5. 故障排查

先按症状定位，再跳到对应手册。多数“没有流量”不是 daemon 坏了，而是 in-place
qdisc 没有收到写进 TUN 的包。

| 症状 | 先检查 | 继续读 |
|---|---|---|
| `operation not permitted` / `no such device` | `/dev/net/tun` 是否存在；是否 root 或 `CAP_NET_ADMIN` | [ops-runbook](docs/manual/ops-runbook.md) |
| `address already in use` / socket 连接失败 | 是否已有 daemon；socket 是否残留；路径是否和查询命令一致 | [troubleshooting](docs/manual/troubleshooting.md) |
| `status` 包计数一直为 0 | TUN 是否 up、地址是否配好；是否真有流量写进这个 TUN | [quickstart §4](docs/manual/quickstart.md) |
| 时延高、队列堆积 | 每 tin `AVG DELAY`/`BACKLOG`、`rate_bits`、`target`/`interval` | [RUNBOOK §5.2](docs/RUNBOOK.md#52-时延高) |
| 丢包 | `drop_reasons_total`：`blue`/`overlimit`/`ack`/`buffer`/`ingress` | [RUNBOOK §5.3](docs/RUNBOOK.md#53-丢包) |
| `/healthz` 503 或指标陈旧 | 首份快照是否发布；`stats_interval`；engine 是否卡住 | [RUNBOOK §5.6](docs/RUNBOOK.md#56-指标陈旧--engine-卡住) |
| 配置启动即失败 | 未知键、类型、枚举或 duration 是否合法 | [configuration](docs/manual/configuration.md) |
| Windows 找不到 `wintun.dll` / 适配器打不开 | dll 是否与 exe 同架构并同目录；是否管理员 | [PLATFORMS §9](docs/PLATFORMS.md#9-windows--wintunw-30-预览) |
| Android `invalid fd` / 一直无流量 | VPN 授权；是否被其他 VPN 占用；fd 所有权与重建顺序 | [android/README.md](android/README.md) |
| trace 文件没生成 | `-trace-dir` 是否为空；目录权限；`-trace-level` 是否过滤 | [troubleshooting §7](docs/manual/troubleshooting.md#7-trace-接入点核对) |

常用日志/追踪命令：

```bash
# JSON 日志里只看 warn/error
sudo ./bin/tun-cake -run -config examples/edge-100mbit.json \
  -log-format json -log-level debug 2>&1 | \
  jq -c 'select(.level == "WARN" or .level == "ERROR")'

# 看控制面是否在发布快照
./bin/tun-cake status -json | jq '.snapshot_at, .global'

# 看某类 trace 事件
/tmp/tracekit query --dir ./out --event 'queue.drop' --level warn
```

更完整的启动失败、运行期症状、指标判读和 trace 事件核对见
[docs/manual/troubleshooting.md](docs/manual/troubleshooting.md)；TUN
权限/命名空间、缓冲预算和 AQM 调参见
[docs/manual/ops-runbook.md](docs/manual/ops-runbook.md)；值班分诊和决策树见
[docs/RUNBOOK.md](docs/RUNBOOK.md)。

<a name="release"></a>
## 6. 长稳、发布与版本

### 6.1 长稳与发布门禁

```bash
# 2 分钟快速 soak；full 是 24 小时发布门禁
sudo scripts/soak-tun.sh
sudo SOAK_PROFILE=full SOAK_DURATION=3600 scripts/soak-tun.sh   # 1 小时缩短版
sudo SOAK_PROFILE=full scripts/soak-tun.sh

# RUNBOOK 演练：坏配置、status/flows、HTTP、过载、stale socket、SIGTERM/重启
sudo scripts/runbook-drill.sh

# 机械发布检查；--full 追加真实 TUN 验收、演练和打包
scripts/release-checklist.sh
sudo scripts/release-checklist.sh --full
sudo scripts/release-checklist.sh --all
```

通过/失败判据、泄漏定位和发布清单见 [docs/SOAK.md](docs/SOAK.md)；报告写到
`dist/release-checklist-report.md` 与 `dist/runbook-drill-report.md`。

### 6.2 真实 TUN 冒烟与用户验收

```bash
# 发布验收四场景：shape rtt ecn buffer
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/e2e-tun.sh acceptance

# 三个产品故事：call / fair / bloat，报告写到 dist/user-acceptance-report.md
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/user-acceptance.sh
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/user-acceptance.sh call bloat

# 吞吐、p99、队列丢弃与内存基准
sudo BENCH_REPEATS=3 BENCH_DURATION=6 BENCH_LAT_DURATION=10 scripts/bench-tun.sh
```

方法与阈值见 [docs/acceptance/README.md](docs/acceptance/README.md)；基准数字和
复现说明见 [docs/benchmarks.md](docs/benchmarks.md)。时延是引擎内
enqueue→dequeue sojourn（RTT 代理），不是端到端 TCP RTT。

### 6.3 发布与打包

当前版本 **0.5.0**。发布说明和升级步骤见
[docs/release-notes/0.5.0.md](docs/release-notes/0.5.0.md)，版本排序与升级/回滚
见 [docs/migration-0.5.0.md](docs/migration-0.5.0.md)，完整变更见
[CHANGELOG.md](CHANGELOG.md)，打包与 clean-room 记录见
[docs/RELEASE.md](docs/RELEASE.md)。0.4.0 发布后的 P59–P62 只增加回归记录、
兼容矩阵、已知问题与 v0.5 规划，未改变版本、配置、CLI 默认值、指标名或
tracekit wire schema；P63 文档包同步 README、快速上手与平台说明的入口；
P64 为 Windows Wintun 适配器补确定性 GUID，使重启/升级/回滚复用同一网络
配置文件；P65 在 P64 合入后的 `main` 复跑 Windows 冒烟与 Android x86_64
模拟器 E2E，刷新发布核对和验收记录；P66 在 P65 合入后的 `main` 复跑发布
回归，并按用户旅程补 CLI 速查；P67 固定 CLI/HTTP 外部契约并回归 Wintun
适配器身份边界；P68 按新用户上手路径走查安装与 CLI 文档，修正版本号、
APK 路径、包名和 `status` 字段漂移；P69 复跑基准并整理 v0.5 已知问题索引；
P70 分开记录平台收尾与“安装到首次抓包”的产品走查；P71 在 `04b26a1` 上
重跑 Windows 构建机/打包、Android x86_64 模拟器 8 阶段、真实 TUN 四场景和
600 s quick soak，并与 P70 对比确认无功能回归。W-I5 在 `i5-netlink` 分支增加车队
健康/指标面、`PLTN_*` trace 串联和 `netlink check|demo` 链检查；真实跨仓库
E2E 与 platoon G-INT 注入仍为 `BLOCKED`。P72 复核 Windows 构建机/打包与
Android x86_64 模拟器验收并固定对比记录；P73 实现 v0.5 V05-01 的
`-trace-capacity` / `-trace-flush` 缓存配置面与启动校验，默认仍为
32768 槽 / 100ms；P74 实现 V05-02，把 trace 缓存容量/已用/丢弃/写错误/分段
与磁盘占用接入 `status` 和 `/metrics`；P75 实现 V05-03 只读 `trace export`，
P76 补齐 V05-04 聚合/golden，P77 增加 V05-05 `--runtime` 运行时 JSONL 对齐，
P78 完成 V05-06 性能/容量守卫；P79 完成 V05-07 文档、迁移与发布，并把
vendored tracekit 重新固定到上游 `v0.5.0`。0.5.0 为平台预览版本：W7/A9/A10
仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`。

```bash
make dist
# dist/tun-cake-0.5.0-linux-amd64.tar.gz
# dist/tun-cake-0.5.0-linux-arm64.tar.gz
# dist/tun-cake-0.5.0-darwin-amd64.tar.gz
# dist/tun-cake-0.5.0-darwin-arm64.tar.gz
# dist/tun-cake-0.5.0-windows-amd64.zip
# dist/tun-cake-0.5.0-android-arm64.aar   (ANDROID_HOME 可用时)
# dist/SHA256SUMS, dist/release-manifest.txt
```

`make dist` 包装 `scripts/release.sh`；`make release-check` 跑预发布门禁，
`make clean` 删除 `dist/` 和 `out/`。Linux/macOS tarball 和 Windows zip 包含
`bin/tun-cake[.exe]`、`bin/tunbench[.exe]`、`README.md`、`CHANGELOG.md`、
完整 `docs/`、示例配置、场景示例和
`scripts/{e2e-tun,bench-tun,soak-tun,runbook-drill,release-checklist,user-acceptance}.sh`。
Android 产物是给示例 App 用的 gomobile AAR。打包器会启动宿主机兼容的
daemon（`-version`），并用 `go version -m` 校验每个交叉构建后再写校验和。
版本通过 `-ldflags "-X main.version=..."` 注入，由 `tun-cake -version` 和
控制面 `/status` 报告；`VERSION`、`TARGETS`、`ANDROID=auto|1|0`、`OUT` 可
覆盖默认值。发布产物不提交，manifest 记录 commit、Go 版本和每个产物的
SHA-256。CI（`.github/workflows/release.yml`）在 `v*` tag 和手动触发时上传
同一套产物。

### 6.4 版本与升级

```bash
tun-cake version
tun-cake -version
./bin/tun-cake -config /etc/tun-cake/config.json   # 升级前先校验配置
```

0.5.0 是 0.4.0 之后的 minor release，汇总 v0.5 的 trace 缓存、可观测、只读
导出、运行时 JSONL 与性能/容量工作包（V05-01…V05-07）；配置 schema、既有
CLI 默认值、控制 socket、指标名和 tracekit 事件/NDJSON schema 保持兼容，
新增 `-trace-capacity`/`-trace-flush` 与 `trace export` 均可选。Linux 二进制
替换后重启即可，Android 重新消费 AAR（`versionCode=8`），Windows 替换 exe
和匹配的 `wintun.dll`。版本排序认知与 Android 降级安装按
[docs/migration-0.5.0.md](docs/migration-0.5.0.md) 处理：`0.5.0` 取代
1.2.0/1.3.0，但不要按 semver 数字自动比较。升级/回滚流程见
[docs/release-notes/0.5.0.md](docs/release-notes/0.5.0.md) 与
[docs/ops.md §3](docs/ops.md#3-升级流程)。

<a name="docs-map"></a>
## 7. 文档地图

| 目标 | 文档 |
|---|---|
| 5 分钟构建、配置校验、真实 TUN 冒烟 | [docs/manual/quickstart.md](docs/manual/quickstart.md) |
| 全部 CLI 开关、退出码、`status`/`flows` 字段 | [docs/manual/cli.md](docs/manual/cli.md) |
| JSON 配置、优先级、日志与指标 | [docs/manual/configuration.md](docs/manual/configuration.md) |
| 核心模块 Go API 与错误语义 | [docs/contracts.md](docs/contracts.md) |
| CLI/HTTP 外部契约（flag、退出码、路由、JSON 字段） | [docs/contract.md](docs/contract.md) |
| CLI 退出码、查询输出与 HTTP 端点契约 | [docs/contract.md](docs/contract.md) |
| 结构化日志、Prometheus、健康检查、JSONL 导出 | [docs/manual/observability.md](docs/manual/observability.md) |
| 启动失败、运行期症状、trace 事件核对 | [docs/manual/troubleshooting.md](docs/manual/troubleshooting.md) |
| 部署模型、systemd、验证与回滚 | [docs/manual/deployment.md](docs/manual/deployment.md) |
| TUN 权限、缓冲预算、AQM 调参 | [docs/manual/ops-runbook.md](docs/manual/ops-runbook.md) |
| 指标语义、告警阈值、故障决策树 | [docs/RUNBOOK.md](docs/RUNBOOK.md) |
| 长稳 24 小时门禁与判据 | [docs/SOAK.md](docs/SOAK.md) |
| 发布打包、版本注入、clean-room 记录 | [docs/RELEASE.md](docs/RELEASE.md) |
| 平台矩阵、Windows/Android 细节 | [docs/PLATFORMS.md](docs/PLATFORMS.md) |
| 跨平台安装、升级、回滚与卸载 | [docs/install.md](docs/install.md) |
| Windows/Android 安装、升级与回滚冒烟 | [docs/platform-install-smoke.md](docs/platform-install-smoke.md) |
| Windows/Android 冒烟测试矩阵（W1–W8 / A1–A11 + W-S/A-S 场景） | [docs/platform-smoke-matrix.md](docs/platform-smoke-matrix.md) |
| issue #10/#11 闭环判据与剩余阻塞 | [docs/platform-closure.md](docs/platform-closure.md) |
| 当前已知问题、阻塞项与关闭规则（KI-01…KI-14） | [docs/known-issues.md](docs/known-issues.md) |
| W-I5 车队接口、trace 串联与 `netlink` 链检查 | [docs/integration/i5-netlink.md](docs/integration/i5-netlink.md) |
| W-I5 tun-cake 侧验收与 `BLOCKED` 边界 | [docs/acceptance/i5-netlink.md](docs/acceptance/i5-netlink.md) |
| 0.5.0 迁移、升级与回滚 | [docs/migration-0.5.0.md](docs/migration-0.5.0.md) |
| 0.3.0 历史版本排序与破坏性变更 | [docs/migration-0.3.0.md](docs/migration-0.3.0.md) |
| 产品级用户验收方法、阈值与结果 | [docs/acceptance/README.md](docs/acceptance/README.md) |
| Windows/Android 真机验收与证据模板 | [docs/acceptance/platform-acceptance.md](docs/acceptance/platform-acceptance.md)、[docs/acceptance/android-e2e.md](docs/acceptance/android-e2e.md) |
| 性能基线、复现与已知限制 | [docs/benchmarks.md](docs/benchmarks.md) |
| 运维分诊、升级/回滚 | [docs/ops.md](docs/ops.md) |
| 集成与契约测试 | [tests/integration/w15_e2e_test.go](tests/integration/w15_e2e_test.go)、[tests/contract/README.md](tests/contract/README.md) |
| 场景配置与运行示例 | [examples/README.md](examples/README.md) |
