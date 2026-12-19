# CLI 用法

入口：`cmd/tun-cake`。数据面使用普通 flag 参数；查询运行中的守护进程使用
`status` / `flows` 子命令。所有 flag 都是 Go 标准库 `flag` 语法。

```sh
tun-cake [daemon flags]
tun-cake status [flags]
tun-cake flows  [flags]      # 别名：connections、conntrack
tun-cake help [status|flows|version]
tun-cake version
```

- `-flag=value` 与 `-flag value` 等价；布尔开关用 `-ecn=false` 关闭。
- 不加 `-run` 时**只打印配置**，不打开设备，适合校验参数。
- 加 `-run` 才进入 TUN 数据面；同时默认监听控制 socket，供查询子命令使用。
- `tun-cake help`（或 `-h`）列出子命令与守护进程 flag；
  `tun-cake help status|flows|version` 查看查询 flag / 版本说明。
  `tun-cake version` 与 `tun-cake -version` 等价。
- 守护进程**不接受位置参数**；除 `status`/`flows`/`help`/`version` 外，
  `tun-cake <word>` 会报错并返回 2。

## 1. 参数速查（守护进程）

| 开关 | 类型 | 默认 | 作用 |
|---|---|---|---|
| `-tun` | string | `tun-cake0` | TUN 接口名 |
| `-mtu` | int | `0` | MTU；0 表示从设备读取 |
| `-rate` | uint64 | `0` | 整形速率，单位 **bit/s**；0=不限速 |
| `-interval` / `-rtt` | duration | `100ms` | CAKE RTT/控制律窗口；每 tin 由此推导 target/interval |
| `-target` | duration | `5ms` | 允许的持续 sojourn |
| `-rtt-auto` | bool | `false` | 用平滑 RTT 代理收紧每 tin target/interval（下限 target/4） |
| `-ecn` | bool | `true` | 对 ECN 可用包标记而非丢弃 |
| `-wash` | bool | `false` | 入队时清零 DSCP（保留 ECN） |
| `-limit` | int | `10240` | 全局包数上限；与 bufferLimit 一起执行，超限从最长队列丢包 |
| `-seed` | uint64 | `0` | hash/BLUE 种子；`0`=哈希随机、BLUE PRNG 回退为 `1` |
| `-run` | bool | `false` | 打开 TUN 并启动数据面 |
| `-config` | string | 空 | JSON 配置文件；优先级：默认值 < 文件 < 显式开关 |
| `-socket` | string | `./out/tun-cake.sock` | 控制 socket；空字符串禁用查询接口 |
| `-metrics-listen` | string | 空 | 指标/健康检查 HTTP 监听地址；空=禁用 |
| `-export-json` | string | 空 | 运行时指标 JSONL 文件路径；空=禁用；按行追加 |
| `-export-interval` | duration | `0` | JSONL 导出间隔；`0`=使用 `-stats-interval` |
| `-log-level` | string | `info` | 进程日志级别：`debug\|info\|warn\|error` |
| `-log-format` | string | `text` | 进程日志格式：`text\|json` |
| `-stats-interval` | duration | `1s` | 统计/连接表快照发布间隔 |
| `-conn-timeout` | duration | `30s` | 空闲连接在表中保留时长；0=不保留空闲项 |
| `-flow` | enum | `triple` | 流隔离模式，见下 |
| `-tin` | enum | `besteffort` | Diffserv tin 布局，见下 |
| `-ack-filter` | enum | `none` | ACK 过滤：`none\|filter\|aggressive`（别名见下） |
| `-trace-dir` | string | `./out` | tracekit NDJSON 目录；空=仅内存 |
| `-trace-level` | string | `info` | tracekit 最低级别：`trace\|debug\|info\|warn\|error\|fatal` |
| `-trace-capacity` | int | `32768` | tracekit ring 槽位；`0`=默认 `32768`；上限 `1048576`，正值由 tracekit 向上取整到 2 的幂 |
| `-trace-flush` | duration | `100ms` | tracekit 后台 drain/flush 周期；`0`=默认 `100ms`；合法范围 `1ms…10s`，非零 `<1ms` 钳到 `1ms` 并告警 |
| `-version` | bool | `false` | 打印版本后退出 |

`-flow` 取值：`none`、`src`、`dst`、`hosts`、`flows`、`dual-src`、`dual-dst`、
`triple`（另接受 `srcip`/`dstip`/`src-host`/`dst-host`/`dualsrc`/`dualdst`）。

`-tin` 取值：`besteffort`（别名 `be`）、`diffserv3`、`diffserv4`、
`diffserv8`、`precedence`。

`-ack-filter` 取值：`none`（别名 `no-ack-filter`）、`filter`（别名
`ack-filter`）、`aggressive`（别名 `ack-filter-aggressive`）。默认 `none`。

trace 缓存 flag 在 dry-run（不加 `-run`）和 `-run` 下都先于打开 TUN 校验；
`-trace-capacity` 为负、超过 `1048576`，或 `-trace-flush` 为负、超过 `10s`
时以退出码 `1` 失败。`-trace-dir ""` 只分配内存 ring，不建目录、不写文件、
不启动后台 flush；非空目录由 tracekit 按默认 `8 MiB` 分段轮转且不自动删除。
默认容量保持 0.4.0 的 `32768`；需要对齐 tracekit SDK 默认容量时显式传
`-trace-capacity 65536`。`-trace-capacity` / `-trace-flush` 也可由
`PLTN_TUNCAKE_TRACE_CAPACITY` / `PLTN_TUNCAKE_TRACE_FLUSH` 提供，显式 CLI
参数优先。磁盘预算与轮转细节见
[observability.md §5](observability.md#5-trace-缓存配置与磁盘预算)。

> `-rate` **只接受整数 bit/s**，不接受 `100mbit` 这类字符串；内部按
> `RateBits/8` 转为 B/s（与 iproute2 `tc` 一致）。`1..7 bit/s` 会被拒绝。
> 小于 512 bit/s 的值由 shaper 钳制到 64 B/s（内核 `MIN_RATE`）。

## 2. 典型调用

### 2.1 只校验配置（不碰设备）

```sh
tun-cake -rate 100000000 -flow triple -tin besteffort -ecn=true
```

输出示例：

```
tun-cake configuration: tun=tun-cake0 mtu=0 rate=100000000bit/s flow=triple tin=besteffort interval=100ms target=5ms ecn=true wash=false fwmark=0x0 priority=0 overhead=0 mpu=0 atm=none ackfilter=none memlimit=0 limit=10240 batch=64 ingress_queue=1024 seed=0 stats_interval=1s conn_timeout=30s
internal rate: 12500000 B/s (MIN_RATE clamped at 64 B/s)
control socket: ./out/tun-cake.sock
metrics listen:
```

也可以先用文件落配置，再用一个 CLI 开关临时覆盖：

```sh
tun-cake -config configs/tun-cake.example.json -rate 100000000
```

### 2.2 启动整形数据面

```sh
sudo tun-cake -run \
  -tun tun-cake0 \
  -rate 100000000 \
  -flow triple \
  -tin besteffort \
  -interval 100ms \
  -target 5ms \
  -limit 10240 \
  -seed 12345
```

启动后日志会打印实际挂载情况和控制面地址（下面是 text 格式；字段顺序可能随
`log/slog` 版本变化）：

```
time=2026-12-12T10:00:00.000+08:00 level=INFO msg=attached tun=tun-cake0 mtu=1500 rate_bits=100000000
time=2026-12-12T10:00:00.001+08:00 level=INFO msg="control socket ready" path=./out/tun-cake.sock
```

### 2.3 只做 AQM/DRR，不限速

```sh
sudo tun-cake -run -tun tun-cake0 -rate 0 -ecn=true
```

### 2.4 同时导出运行时 JSONL

```sh
sudo tun-cake -run -tun tun-cake0 -rate 100000000 \
  -export-json /var/lib/tun-cake/runtime.jsonl \
  -export-interval 5s
```

每 5 秒追加一行，包含队列深度/时延、丢弃归因、DRR 每 tin 分配和连接表规模；
字段与轮转说明见 [observability.md §3](observability.md#3-运行时-jsonl-导出)。

## 3. 状态与连接表查询

守护进程在 `-run` 期间每秒（`-stats-interval`）把一份只读快照发布到控制
socket；查询命令通过 Unix domain socket 读取这份快照，**不会进入数据面
goroutine，也不会阻塞收发包**。

默认 socket 为 `./out/tun-cake.sock`。守护进程与查询命令必须在同一路径上
达成一致；可用 `-socket /run/tun-cake.sock` 放到固定位置。socket 权限为
`0600`，父目录权限决定谁能访问。

查询子命令的 flag 可以用 `tun-cake status -h` / `tun-cake flows -h`，或
`tun-cake help status` / `tun-cake help flows` / `tun-cake help version` 查看。

### 3.1 `status`

```sh
tun-cake status                    # 表格（默认）
tun-cake status -json              # JSON
tun-cake status -format json       # 等价写法
tun-cake status -socket /run/tun-cake.sock
```

表格示例（字段随版本增加）：

```
tun-cake status
  version       0.4.0
  pid           4242
  uptime        1m30s
  snapshot      2026-12-13T10:01:30.000000000+08:00
  socket        ./out/tun-cake.sock
  tun           tun-cake0 (mtu=1500)
  rate          100.0 Mbit/s
  flow mode     triple
  tin mode      besteffort
  cobalt        interval=100ms target=5ms
  conn timeout  30s
  classify      98.43% hit (hits=1000 misses=16)
  packets       1016 (bytes=1.2 MiB)
  drops         3 (blue=1 overlimit=0 ack=0 buffer=0 ingress=0)
  ecn marks     7
  queues        active=2 flows=5 active_flows=2
  connections   new=5 closed=3 abnormal=0

tins
TIN  BACKLOG  SENT  BYTES    DROPS  ACKDROPS  ECN  HIT%    ACTIVE(S/B/D)  AVG DELAY
0    640 B    1016  1.2 MiB  3      0         7    98.43%  2/0/0          0s
```

`status` JSON 顶层字段：`version`、`pid`、`started_at`、`uptime_ns`、
`socket`、`snapshot_at`、`config`、`global`（全局计数器）、`tins`、
`active_queues`、`queue_depth_packets`、`queue_depth_bytes`、`rtt_histogram`、
`tun_frames`、`flow_count`、`active_flows`、`classify_hit_rate`、
`connections`（`new`/`closed`/`abnormal` 连接生命周期计数）、`trace`。
`trace` 对象与 `/metrics` 的 trace 指标同源，字段为 `capacity`、`emitted`、
`dropped`、`truncated`、`written`、`write_errors`、`rejected`、`ring_len`、
`segments`、`persist`、`closed`、`segment_files`、`segment_bytes`（均为
tracekit `Stats()` 对账值加宿侧只读目录扫描的磁盘计数；仅内存模式或扫描失败
时磁盘计数为 `0`）。status 表格在既有行后追加 `trace cache` 与 `trace disk`
两行，不改变原有字段或文本契约。分类命中率定义为
`classify_hits / (classify_hits + classify_misses) * 100`；命中表示包复用了
已有 flow-table 项，未命中表示新建了一项。嵌套字段与 `/status` HTTP 响应
完全一致，逐字段契约见 [CLI 与 HTTP 外部契约](../contract.md) §3.2。

### 3.2 `flows`（连接表）

```sh
tun-cake flows
tun-cake flows -tin 0 -active -sort qlen -limit 20
tun-cake flows -state bulk -sort drops -json
tun-cake flows -hash 0x89abcdef
```

| 开关 | 默认 | 作用 |
|---|---|---|
| `-socket` | `./out/tun-cake.sock` | 控制 socket 路径 |
| `-format` | `table` | `table\|json` |
| `-json` | false | 等价于 `-format=json` |
| `-tin` | `-1` | 只看指定 tin；`-1`=全部 |
| `-hash` | `-1` | 只看指定 flow hash；`-1`=全部 |
| `-state` | 空 | `idle\|sparse\|sparse_wait\|bulk\|decaying`；大小写不敏感，非法值返回 2 |
| `-active` | false | 只显示仍有排队包的连接 |
| `-min-qlen` | `0` | 最小排队包数；必须 `>= 0`，否则返回 2 |
| `-sort` | `qlen` | `tin\|qlen\|backlog\|drops\|bytes\|idle\|hash` |
| `-limit` | `0` | 最多显示行数；0=全部 |

表格列：tin、flow hash、DRR 状态、是否 active、队列长度、backlog、
丢包/ACK 丢弃/ECN 标记、累计包数/字节、空闲时长、协议与最近一次五元组。

示例：

```
TIN  HASH        STATE  ACT  QLEN  BACKLOG  DROPS  ACKDROPS  ECN  PKTS  BYTES    IDLE   PROTO  FLOW
0    0x89abcdef  bulk   *    3     4.2 KiB  1      0         0    120   180 KiB  1.2ms  tcp    10.0.0.1:1234 -> 10.0.0.2:80

showing 1 of 1 flows
```

连接表直接复用 CAKE 的 flow/queue 表，不额外维护第二个哈希表：

- `hash` 是分类器计算的 flow hash；在 `flows`/`triple` 模式下通常对应五元组。
- `FLOW` 显示该队列最近一个包的五元组。`hosts`/`src`/`dst` 等主机模式下，
  多个五元组可能共享同一个 hash，此时五元组只是描述性信息，不是查询键。
- 出队后队列变空的连接会保留 `-conn-timeout`（默认 30s），以便观察最近
  活跃连接；超时后从快照中消失。`-conn-timeout 0` 只显示活动连接。
- 同一 hash 的项被新 flow 复用（way collision）时，统计会随队列一起合并；
  这是与内核 set-associative 表一致的取舍。
- 连接的新建、正常关闭和异常替换分别计入 `connections.new` /
  `connections.closed` / `connections.abnormal`，并暴露为
  `tun_cake_connections_total{event=...}`；`abnormal` 指仍有排队包的行走廊
  被复用，不是 TCP RST 计数。

JSON 输出为：

```json
{
  "total": 1,
  "shown": 1,
  "flows": [
    {
      "tin": 0,
      "hash": 2309737967,
      "set": 2,
      "state": "bulk",
      "active": true,
      "qlen": 3,
      "backlog_bytes": 4300,
      "dropped": 1,
      "ack_drops": 0,
      "packets": 120,
      "bytes": 184320,
      "idle_ns": 1200000,
      "proto": "tcp",
      "src": "10.0.0.1",
      "dst": "10.0.0.2",
      "sport": 1234,
      "dport": 80
    }
  ]
}
```

## 4. 行为与退出语义

| 场景 | 行为 | 退出码 |
|---|---|---|
| `-h` / `tun-cake help` | 打印用法、子命令与 flag | 0 |
| `-version` / `tun-cake version` | 打印版本 | 0 |
| 参数语法错误 | `flag` 打印 usage | 2 |
| 守护进程收到多余位置参数 | stderr：`tun-cake: unexpected argument ...` | 2 |
| `config.Validate()` 失败 | stderr：`tun-cake: <原因>` | 1 |
| TUN 打开失败 | stderr：`tun-cake: open TUN: ...` | 1 |
| 控制 socket 创建失败 | stderr：`tun-cake: control: ...` | 1 |
| Engine 构造失败 | stderr：`tun-cake: engine: ...` | 1 |
| 运行期 Reader/Sink 错误 | stderr：`tun-cake: run: ...` | 1 |
| `status`/`flows` 连不上 socket | stderr 提示守护进程未运行 | 1 |
| 查询参数非法（含 `-state`/`-min-qlen`） | stderr 提示具体字段 | 2 |
| `SIGINT` / `SIGTERM` | 关闭设备与控制 socket，结束读协程 | 0 |
| `-run` 之外的正常配置打印 | 打印后结束 | 0 |

信号处理：`main` 注册 `SIGINT`/`SIGTERM`，收到后关闭 TUN 设备以解除
阻塞 `Read`；`Runner` 在 `ctx.Done()` 后归还缓冲并退出，控制 socket 文件
随进程删除。

## 5. 与环境/路由的配合

CLI 只负责 qdisc 进程，不负责：

- 创建 TUN（用 `ip tuntap add` 或 systemd-networkd）；
- 配置 IP/路由（用 `ip addr` / `ip route`）；
- 底层接口的 qdisc（应保持 `noqueue`/`fq_codel`）。

完整步骤见 [deployment.md](deployment.md)。

## 6. 仅配置文件可设置的字段

`internal/config.Config` 中以下字段**没有对应 CLI 开关**，但可以在 JSON 配置
文件中用同名键设置（见 [configuration.md](configuration.md)）：

| JSON 键 | `Config` 字段 | 说明 |
|---|---|---|
| `fwmark` | `FwMark` | 模拟 `skb->mark` |
| `priority` | `Priority` | 模拟 `skb->priority` |
| `overhead` | `Overhead` | 有符号计费修正字节 |
| `mpu` | `MPU` | 最小计费包长 |
| `atm_mode` | `ATMMode` | `none\|atm\|ptm` |
| `memory_limit` | `MemoryLimit` | 保留字段，当前未参与计算 |
| `batch_size` | `BatchSize` | 每次 Dequeue 批上限 |
| `ingress_queue` | `IngressQueue` | 入口 channel 容量 |

字段含义与实现状态见 [parameters.md](parameters.md)。

## 7. 性能脚手架

基准命令位于 `bench/cmd/tun-cake-bench`，与主程序分开构建：

```sh
go run ./bench/cmd/tun-cake-bench -mode engine -n 100000 -flows 100 -sizes 1500
```

用法与基线数字见 [../benchmarks.md](../benchmarks.md)。
