# CLI 用法

入口：`cmd/tun-cake`。数据面使用普通 flag 参数；查询运行中的守护进程使用
`status` / `flows` 子命令。所有 flag 都是 Go 标准库 `flag` 语法。

```sh
tun-cake [daemon flags]
tun-cake status [flags]
tun-cake flows  [flags]      # 别名：connections、conntrack
tun-cake trace export [flags]
tun-cake help [status|flows|trace|version]
tun-cake version
```

- `-flag=value` 与 `-flag value` 等价；布尔开关用 `-ecn=false` 关闭。
- 不加 `-run` 时**只打印配置**，不打开设备，适合校验参数。
- 加 `-run` 才进入 TUN 数据面；同时默认监听控制 socket，供查询子命令使用。
- `tun-cake help`（或 `-h`）列出子命令与守护进程 flag；
  `tun-cake help status|flows|trace|version` 查看查询/导出 flag 或版本说明，
  `tun-cake help trace export` 与 `tun-cake trace export -h` 输出导出完整
  flag（`-h` 写 stderr、退出 0）。`tun-cake version` 与 `tun-cake -version`
  等价。
- `tun-cake trace export` 是只读离线子命令：不启动守护进程、不打开 TUN，
  只扫描 tracekit NDJSON 分段并输出 `json-array`/`csv`/`logfmt`，不修改输入
  文件或 mtime。
- 守护进程**不接受位置参数**；除 `trace`/`status`/`flows`/`help`/`version`
  外，`tun-cake <word>` 会报错并返回 2。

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
默认容量与 0.4.0 相同，为 `32768`；需要对齐 tracekit SDK 默认容量时显式传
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
  version       0.5.0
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
`trace` 对象与 `/metrics` 的 `tun_cake_trace_*` 指标同源，字段为 `capacity`、`emitted`、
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

### 3.3 `trace export`（只读离线导出）

`tun-cake trace export` 复用 tracekit 的 `Files`/`QueryFilter`/`Scan` 语义，
按文件名顺序单遍流式读取 `tracekit-*.ndjson` 分段；`--runtime FILE` 则单独
选择 `tun-cake.runtime/v1` 运行时 JSONL 输入并按文件名单遍流式读取。它
**只读**输入，不修改文件内容或 mtime，不删除输入，也不启动守护进程或 TUN。
内存只保留当前行/事件与输出缓冲，不把全部数据收集到内存；运行时 JSONL 与
tracekit `.ndjson` 不会混入同一次扫描。

```sh
tun-cake trace export --dir ./out --event 'queue.*' --level warn
tun-cake trace export --dir ./out --last 10m --format csv -o recent.csv
tun-cake trace export --file ./out/tracekit-1.ndjson --kv 'reason=over limit' --format logfmt
tun-cake trace export --dir ./out --agg p95 --agg-field dur --group-by event --top 5
tun-cake trace export --dir ./out --agg count --group-by kv:queue --format csv
tun-cake trace export --runtime ./runtime.jsonl --trace 0x10 --from 2026-12-19T10:00:00Z --to 2026-12-19T10:05:00Z --format csv
tun-cake trace export --runtime ./runtime.jsonl --agg sum --agg-field queue.depth_bytes --group-by trace --format csv
```

| 开关 | 默认 | 作用 |
|---|---|---|
| `--dir` | `./out` | tracekit NDJSON 目录；显式提供 `--file` 且未显式 `--dir` 时不会混入默认 `./out`；与 `--runtime` 互斥 |
| `--file` | 空 | 分段文件或目录；可重复、逗号分隔，复用 tracekit 目录展开/去重/按名排序；不支持 stdin `-`；与 `--runtime` 互斥 |
| `--runtime` | 空 | `tun-cake.runtime/v1` JSONL 快照文件；可重复、逗号分隔、去重并按文件名排序；独立 schema，不与 `--dir`/`--file` 混扫，不支持 stdin `-` |
| `--event` | 空 | 事件名精确匹配或 glob（如 `queue.*`、`*drop*`） |
| `--level` | 空 | 最低级别：`trace\|debug\|info\|warn\|error\|fatal` |
| `--last` | 空 | 相对时间窗（duration 或浮点秒），等价 `--from now-D --to now`；与 `--from`/`--to` 互斥 |
| `--from` | 空 | 下界：RFC3339/日期/Unix/相对时长（`10m`、`now`、`today`、`yesterday`） |
| `--to` | 空 | 上界（含），形式同 `--from`；`from > to` 退出 2 |
| `--trace` / `--span` | 空 | trace/span id，十进制或 `0x` 十六进制 |
| `--kv` | 空 | 可重复、不按逗号拆分、按字面值解析：`k=v`、`k!=v`、`k~substr`、`k!~substr`、`k>=n`、`k<=n`、`k>n`、`k<n`、`k==v`、bare `k` 或 `k exists`（存在）、`!k`（不存在） |
| `--format` | `json-array` | 输出格式：`json-array\|csv\|logfmt` |
| `--limit` | `0` | 最多输出 N 条匹配事件；`0`=全部，命中达到上限即停止扫描 |
| `--skip-bad` | `false` | 跳过坏行；默认遇坏行失败并退出 1 |
| `-o` | 空 | 输出到文件（默认 stdout）；拒绝覆盖任一输入分段，且不会被重新扫入 |
| `--agg` | 空 | 聚合模式：`count\|sum\|avg\|p95`；空=不聚合，保持事件流输出 |
| `--agg-field` | trace=`dur`；runtime=`global.packets` | `sum`/`avg`/`p95` 使用的数值字段（count 忽略；显式空值退出 2）；runtime 支持 `queue.depth_bytes` 等点分路径 |
| `--group-by` | 空 | trace 聚合分组：`level\|event\|trace\|span\|parent\|kv:KEY`；runtime 聚合分组：`trace\|sequence\|version\|schema\|kv:KEY`；缺失字段归入 `(missing)` |
| `--top` | `0` | 仅保留 value 降序、group 升序的前 N 组；`0`=全部，非 0 需配合 `--group-by` |

输出契约：

- `json-array`：单个 JSON 数组，元素形状同 `Event.MarshalJSON`；空结果输出
  `[]\n`，无多余空白。
- `csv`：表头固定 `ts,ts_ns,level,event,trace,span,parent,kv`，使用
  `encoding/csv` 引号规则；`kv` 为紧凑 JSON（空 `{}`），`parent=0` 输出空串；
  空结果仍输出表头。
- `logfmt`：每行 `key=value`，顺序 `ts level event trace span [parent]
  [truncated=true] kv...`；`kv` 按 key 排序，`parent=0` 省略；空结果为空。
- 数值保持整数；trace/span/parent 为小写 `0x` 十六进制（0 输出 `0`）；`ts`
  为 UTC RFC3339Nano；`--from`/`--to` 只用于筛选，不改变输出时区。
- 聚合（`--agg`）：输出列/字段固定为
  `agg,field,group_by,group,value,events,samples,skipped`；`value` 以最短十进制
  浮点文本输出，`p95` 使用 nearest-rank（空/少样本为最大值或 0），`count`
  的 `field` 为空且每个匹配事件计 1 sample；`avg`/`sum`/`p95` 缺失或非数值
  的字段计入 `skipped`。`json-array` 输出聚合行数组（空 `[]`），`csv` 输出
  固定表头与行，`logfmt` 输出 `agg=... [field=...] [group_by=... group=...]
  value=... events=... samples=... skipped=...`。`--agg-field`/`--group-by`/
  `--top` 脱离 `--agg` 时报错退出 2。
- 运行时 JSONL（`--runtime`，V05-05）：每行必须为 `tun-cake.runtime/v1`，
  校验 `schema`/`ts`/`sequence`/`export_interval_ns`/`trace_id`；坏行报
  `FILE:LINE` 并退出 1（`--skip-bad` 跳过）。`--trace` 按规范化 `trace_id`
  对齐，`--from`/`--to`/`--last` 按时间窗对齐；不支持 `--event`/`--level`/
  `--span`/`--kv`，与 `--dir`/`--file` 混用或 stdin `-` 均退出 2。
- 运行时输出字段顺序固定为
  `schema,ts,ts_ns,sequence,version,trace_id,export_interval_ns,counter_reset,sequence_gap,sequence_missing,global,delta,queue,latency,drops,conntrack,drr,tins`；
  `json-array` 对象键顺序与 `csv` 表头一致，嵌套对象/数组列为紧凑 JSON，
  `logfmt` 同序输出。`ts` 为 UTC RFC3339Nano，`ts_ns` 为 Unix 纳秒，
  `trace_id` 为小写 `0x` hex（缺失为空串），`counter_reset` 原样保留。
- 连续性标注按 `trace_id` 跨文件在过滤前计算：`sequence > prev+1` 时
  `sequence_gap=true`、`sequence_missing=sequence-prev-1`；重复或倒退序号
  同样 `sequence_gap=true`（`sequence_missing=0`）。空结果仍按格式输出
  `[]\n`、CSV 表头或空 logfmt。
- 运行时聚合默认 `global.packets`，支持点分路径（如 `queue.depth_bytes`、
  `tins.0.sent_bytes`），布尔/缺失/非数值字段计入 `skipped`；`--group-by`
  接受 `trace`、`sequence`、`version`、`schema` 或 `kv:KEY`（按扁平化路径
  读取，例如 `kv:counter_reset` 分组值为 `true`/`false`）。输出列/格式与
  事件聚合同为 `agg,field,group_by,group,value,events,samples,skipped`。
- v0.5 golden 语料：事件导出固定在
  `tests/contract/testdata/v05/golden/`，运行时导出固定在
  `tests/contract/testdata/v05/golden-runtime/`；默认逐字节比较，只允许设计
  §4.3 与各 golden README 明列的 LF/单个末尾换行等归一化。事件 golden
  更新用 `-update-v05-golden`（或 `V05_GOLDEN_UPDATE=1`），runtime golden
  更新用 `-update-v05-runtime-golden`（或 `V05_RUNTIME_GOLDEN_UPDATE=1`）。

退出语义：用法/校验错误（含 `--format`、`--level`、`--kv`、时间窗、ID、
`--limit` 负数、`--runtime` 空路径/与其他输入或事件过滤混用、
`--agg`/`--agg-field`/`--group-by`/`--top` 组合、extra 参数、未知 flag）
退出 `2`；运行期错误（缺失 `--dir`/`--file`/`--runtime`、`--dir` 非目录、
`--runtime` 指向目录、坏行且未 `--skip-bad`、schema 不匹配、IO/解码或 `-o`
失败）退出 `1`；`tun-cake trace export -h` 退出 `0`。错误写 stderr，固定
前缀 `tun-cake trace export: `。空目录是合法输入，按各格式输出空结果；
`-o` 对 runtime 输入同样拒绝覆盖任一输入文件。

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
| `trace export` 用法/校验错误 | stderr：`tun-cake trace export: <原因>` | 2 |
| `trace export` 运行/IO/解码错误（含坏行未 `--skip-bad`） | stderr：`tun-cake trace export: <原因>` | 1 |
| `trace export -h` / `help trace export` | usage 输出（`-h` 写 stderr） | 0 |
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
