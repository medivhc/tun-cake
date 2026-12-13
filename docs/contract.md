# CLI 与 HTTP 对外契约

> 更新：2026-12-14 · 分支 `p67-contract-tests` · 版本 `0.4.0`
> 固定用例：[`tests/contract/p67_contract_surface_test.go`](../tests/contract/p67_contract_surface_test.go)、
> [`tests/contract/cli_http_contract_test.go`](../tests/contract/cli_http_contract_test.go)、
> [`tests/contract/cli_surface_contract_test.go`](../tests/contract/cli_surface_contract_test.go)、
> [`tests/contract/http_surface_contract_test.go`](../tests/contract/http_surface_contract_test.go)、
> [`tests/contract/p67_cli_contract_test.go`](../tests/contract/p67_cli_contract_test.go)、
> [`tests/contract/p67_http_contract_test.go`](../tests/contract/p67_http_contract_test.go)、
> [`tests/contract/p67_cli_http_contract_test.go`](../tests/contract/p67_cli_http_contract_test.go)、
> [`tests/contract/p67_extra_contract_test.go`](../tests/contract/p67_extra_contract_test.go)
> 相关文档：[`manual/cli.md`](manual/cli.md)、[`manual/observability.md`](manual/observability.md)、[`contracts.md`](contracts.md)

本文固定 `tun-cake` 进程对**操作者与外部监控**暴露的接口：命令行参数、退出码、
输出流、Unix 控制 socket 查询，以及 `-metrics-listen` 上的 HTTP 路由。这里的
行为一旦变化就是兼容性变更，必须同时更新契约测试和本文。

`internal/*` 的 Go API 错误语义见 [`contracts.md`](contracts.md)；本文只覆盖
用户实际调用的 CLI 与 HTTP 表面。

## 1. CLI 契约

### 1.1 退出码

| 退出码 | 含义 | 典型场景 |
|---|---|---|
| `0` | 成功 | dry-run、`-h`/`help`、`version`、`status`、`flows` 正常返回 |
| `1` | 运行期或配置错误 | 配置文件读不到、配置校验失败、日志/导出配置非法、TUN 打开失败、控制 socket 连不上 |
| `2` | 用法错误 | 未知 flag、枚举 flag 值非法（`-flow`/`-tin`/`-ack-filter`）、多余位置参数、`status`/`flows` 过滤参数非法、`help` 未知子命令 |

运行期错误在 stderr 上统一以 `tun-cake: ` 开头；查询子命令在 stderr 上以
`tun-cake status: ` 或 `tun-cake flows: ` 开头。成功路径只写 stdout。

### 1.2 命令与 flag

| 命令 / flag | 契约 |
|---|---|
| `tun-cake`（无 `-run`） | 打印生效配置并退出 `0`。stdout 含 `tun-cake configuration:`、`internal rate: <N> B/s`、`control socket:`、`metrics listen:`、`runtime export:` |
| `tun-cake -run` | 打开 TUN 并启动数据面；`-metrics-listen` 非空时同时启动 HTTP 服务 |
| `tun-cake -h` / `--help` | 打印完整 usage 到 stderr（Go `flag` 语义），退出 `0`；列出 daemon flags 与 `status`/`flows`/`version` 子命令提示 |
| `tun-cake help` | 同 `-h`，但写到 stdout，退出 `0` |
| `tun-cake help status\|flows\|version` | 打印对应子命令的 `Usage:` 与 flags，退出 `0` |
| `tun-cake help <unknown>` | stderr 含 `unknown command "<x>" (want status\|flows\|version)`，退出 `2` |
| `tun-cake version` / `-version` | stdout 打印版本号（当前 `0.4.0`）并退出 `0`，两者输出一致 |
| `tun-cake status` | 查询控制 socket；默认 table 输出，`-format json` 或 `-json` 输出 JSON |
| `tun-cake flows` | 查询连接表；别名 `connections`、`conntrack`；支持 `-tin`、`-hash`、`-state`、`-active`、`-min-qlen`、`-sort`、`-limit` |
| `-config <path>` | JSON 配置文件；优先级为内置默认值 < 文件 < 显式 flag |
| `-socket <path>` | 控制 socket 路径，默认 `./out/tun-cake.sock` |
| `-rate` / `-mtu` / `-interval`（别名 `-rtt`）/ `-target` | 数据面配置；解析后校验失败退出 `1`，错误含 `config: ` 与字段 token |
| `-flow` / `-tin` / `-ack-filter` | 枚举由 `flag.Func` 解析；未知名字是用法错误，退出 `2`，stderr 含 `invalid value "<x>" for flag -<name>` 与 usage |
| `-log-level` / `-log-format` / `-export-interval` | 日志与导出配置；非法值退出 `1`，stderr 以 `tun-cake: logging:` 或 `tun-cake: export-interval` 开头 |
| 未知 flag | stderr 含 `flag provided but not defined` 与 usage，退出 `2` |
| 多余位置参数 | stderr 含 `unexpected argument "<x>"`，退出 `2` |

### 1.3 查询子命令

`status` 的 flag：

| flag | 默认 | 说明 |
|---|---|---|
| `-socket` | `./out/tun-cake.sock` | 控制 socket 路径 |
| `-format` | `table` | `table` 或 `json`；其他值退出 `2`，错误含 `unknown output format` |
| `-json` | `false` | `-format=json` 的简写 |

`flows` 除 `-socket`/`-format`/`-json` 外：

| flag | 默认 | 合法值 / 错误 |
|---|---|---|
| `-tin` | `-1`（全部） | `>= -1` |
| `-hash` | `-1`（全部） | `-1` 或 `0..0xffffffff` |
| `-state` | 空（全部） | `idle\|sparse\|sparse_wait\|bulk\|decaying` |
| `-active` | `false` | 仅排队中的流 |
| `-min-qlen` | `0` | `>= 0` |
| `-sort` | `qlen` | `tin\|qlen\|backlog\|drops\|bytes\|idle\|hash` |
| `-limit` | `0`（全部） | `>= 0` |

任一过滤参数非法时**不连接 socket**，stderr 打印具体规则并退出 `2`。
socket 不存在或 daemon 未运行时，连接失败，stderr 含
`control: connect <path>:`，退出 `1`。

### 1.4 示例

```sh
# 只打印生效配置，不打开 TUN
tun-cake -rate 100000000 -flow triple -tin besteffort

# 文件提供默认值，flag 覆盖文件
tun-cake -config /etc/tun-cake.json -rate 200000000

# 启动 daemon 并开放控制 socket 与 HTTP 指标
sudo tun-cake -run -tun tun-cake0 -rate 100000000 \
  -socket /run/tun-cake.sock -metrics-listen 127.0.0.1:9090

# 查询
tun-cake status -socket /run/tun-cake.sock
tun-cake status -socket /run/tun-cake.sock -json
tun-cake flows  -socket /run/tun-cake.sock -sort backlog -limit 20
tun-cake flows  -socket /run/tun-cake.sock -state bulk -json
```

### 1.5 控制 socket 协议

CLI 与服务端共用 `internal/control` 的 JSON 结构。客户端建立一条 Unix
stream 连接，发送**一行 JSON 请求**，读取**一行 JSON 响应**后关闭。

请求：

```json
{"op":"status"}
{"op":"flows","filter":{"tin":-1,"state":"sparse","active_only":true,"min_qlen":2},"sort":"backlog","limit":2}
```

响应：

```json
{"ok":true,"status":{...}}
{"ok":true,"flows":{"total":3,"shown":2,"flows":[...]}}
{"ok":false,"error":"no snapshot published yet"}
{"ok":false,"error":"unknown op \"bogus\" (want status|flows)"}
```

- `op` 大小写不敏感，只接受 `status` 和 `flows`；其他值返回 `ok:false`。
- `filter.tin` 在 JSON 中缺省为 0；CLI 未指定 `-tin` 时显式发送 `-1`。
- 首份快照发布前，两个 op 都返回
  `{"ok":false,"error":"no snapshot published yet"}`，CLI 映射为退出码 1。
- socket 权限为 `0600`；每个连接有 5 秒读写 deadline，请求体上限 1 MiB。
- 客户端查询超时为 3 秒；连接失败时错误包含
  `control: connect <path>: ... (is \`tun-cake -run\` active?)`。

该协议由 [`p67_contract_surface_test.go`](../tests/contract/p67_contract_surface_test.go)
的 live socket 用例和
[`cli_http_contract_test.go`](../tests/contract/cli_http_contract_test.go)
的不可达 socket 用例共同固定。

### 1.6 `flows -json` 字段

`flows -json` 返回单个对象，`total` 是过滤后、截断前的行数，`shown` 是实际
返回行数：

```json
{
  "total": 3,
  "shown": 2,
  "flows": [
    {
      "tin": 0,
      "hash": 10,
      "state": "bulk",
      "active": true,
      "qlen": 4,
      "backlog_bytes": 4096,
      "dropped": 2,
      "ack_drops": 0,
      "ecn_marked": 0,
      "packets": 10,
      "bytes": 14000,
      "idle_ns": 2000000,
      "proto": "tcp",
      "src": "10.0.0.1",
      "dst": "10.0.0.2",
      "sport": 12345,
      "dport": 443
    }
  ]
}
```

行对象还包含 `set`、`deficit`、`ack_drop_bytes`、`first_seen_ns`、
`last_seen_ns`、`age_ns`、`cobalt_count`、`rec_inv_sqrt`、`dropping`、
`drop_next_ns`、`p_drop`、`ip_version`。`sport`/`dport` 只在非零时出现；
ICMP 等无端口协议省略。`-sort` 均为降序，`hash` 为升序；计数相同的行按
hash 升序兜底，保证输出确定。

## 2. HTTP 契约

HTTP 服务由 `-metrics-listen <addr>` 启用，监听地址由操作者指定（空值关闭）。
handler 只读，不接触数据面状态；所有响应带 `Cache-Control: no-store`。

| 方法 | 路径 | 状态码 | Content-Type | 说明 |
|---|---|---|---|---|
| `GET` / `HEAD` | `/metrics` | `200` | `text/plain; version=0.0.4; charset=utf-8` | Prometheus 文本暴露；首份快照前也可抓取 |
| `GET` / `HEAD` | `/healthz` | `200` | `text/plain; charset=utf-8` | 已发布过快照，body 为 `ok\n` |
| `GET` / `HEAD` | `/healthz` | `503` | `text/plain; charset=utf-8` | 尚未发布快照，body 为 `no snapshot published yet\n` |
| `GET` / `HEAD` | `/status` | `200` | `application/json` | 与 `tun-cake status -json` 相同的 `Status` 对象 |
| `GET` / `HEAD` | `/status` | `503` | `application/json` | `{"ok":false,"error":"no snapshot published yet"}` |
| 其他方法（`POST`/`PUT`/`PATCH`/`DELETE`…） | `/metrics`、`/healthz`、`/status` | `405` | `text/plain` | `Allow: GET, HEAD`，body 含 `method not allowed` |
| 任意方法 | 其他路径 | `404` | `text/plain` | 标准 `404 page not found` |

固定只读路由是 `GET /metrics`、`GET /healthz`、`GET /status`；`HEAD` 与
`GET` 等价，但按 HTTP 语义不返回响应正文。路由按精确路径匹配，未知路径
（包括多余的后缀）返回 `404`；查询字符串不参与匹配。

### 2.1 `/status` JSON 字段

| 字段 | 类型 | 说明 |
|---|---|---|
| `version` | string | daemon 版本 |
| `pid` | int | 进程号 |
| `started_at` | RFC3339 timestamp | 进程启动时间 |
| `uptime_ns` | int64 | 运行时长（纳秒） |
| `socket` | string | 控制 socket 路径（空值省略） |
| `snapshot_at` | RFC3339 timestamp | 最近一次快照时间 |
| `config` | object | `tun`、`mtu`、`rate_bits`、`flow_mode`、`tin_mode`、`interval_ns`、`target_ns`、`rtt_auto`、`ecn`、`wash`、`limit`、`conn_timeout_ns`、`stats_interval_ns` |
| `global` | object | `packets`、`bytes`、`drops`、`ecn_marks`、`overlimits`、`ack_drops`、`ack_drop_bytes`、`blue_drops`、`buffer_drops`、`ingress_drops`、`classify_hits`、`classify_misses` |
| `connections` | object | `new`、`closed`、`abnormal` |
| `tins` | array | 每个 tin 的计数、队列、延迟与分类统计 |
| `active_queues` | int | 有排队的 flow 数 |
| `queue_depth_packets` | int | 当前排队包数 |
| `queue_depth_bytes` | int | 当前排队字节数 |
| `rtt_histogram` | object | `bounds_ns`、`buckets`、`sum_ns`、`count` |
| `tun_frames` | object | `rx_packets`、`rx_bytes`、`tx_packets`、`tx_bytes`、`rx_errors`、`tx_errors` |
| `flow_count` | int | 连接表行数 |
| `active_flows` | int | 活跃连接行数 |
| `classify_hit_rate` | float | 分类命中率，百分比 `0..100` |

### 2.2 `/metrics` 关键指标族

只列契约测试直接断言的族；完整清单见
[`manual/observability.md`](manual/observability.md)。

| 指标 | 类型 | 说明 |
|---|---|---|
| `tun_cake_build_info{version="..."}` | gauge | 恒为 `1` |
| `tun_cake_up` | gauge | 首份快照前 `0`，之后 `1` |
| `tun_cake_packets_total` / `tun_cake_bytes_total` | counter | 引擎交付计数 |
| `tun_cake_drops_total` | counter | AQM/队列丢弃 |
| `tun_cake_queue_depth_packets` / `tun_cake_queue_depth_bytes` | gauge | 当前排队深度 |
| `tun_cake_connections_total{event="new\|closed\|abnormal"}` | counter | 连接生命周期 |
| `tun_cake_tin_sent_packets_total{tin="N"}` | gauge | 每 tin 计数（历史命名，值语义为累计） |
| `tun_cake_tun_rx_packets_total` / `tun_cake_tun_tx_errors_total` | counter | TUN 帧计数与错误 |
| `tun_cake_rtt_seconds` / `tun_cake_tin_rtt_seconds` | histogram | 引擎内排队时延（sojourn），非端到端 RTT |

### 2.3 示例

```sh
curl -i http://127.0.0.1:9090/healthz
curl -s http://127.0.0.1:9090/status | jq .
curl -s http://127.0.0.1:9090/metrics | grep -E 'tun_cake_(up|packets_total|rtt_seconds_count)'

# 错误路径：405 + Allow
curl -i -X POST http://127.0.0.1:9090/metrics
```

## 3. 错误行为汇总

| 场景 | 表现 |
|---|---|
| 首份快照尚未发布 | `/healthz` → `503 no snapshot published yet`；`/status` → `503 {"ok":false,...}`；`/metrics` → `200`，仅 `tun_cake_build_info` 与 `tun_cake_up 0` |
| 使用非 GET/HEAD 方法 | `405`，`Allow: GET, HEAD`，body 含 `method not allowed` |
| 请求未知路径 | `404` |
| 配置文件不存在 | CLI exit `1`，stderr `tun-cake: config: read <path>: ...` |
| 配置值非法 | CLI exit `1`，stderr `tun-cake: config: <原因>`（如 `below the IPv4 minimum 68`） |
| 日志级别/格式非法 | CLI exit `1`，stderr `tun-cake: logging: unknown level/format ...` |
| 导出间隔为负 | CLI exit `1`，stderr `tun-cake: export-interval must be >= 0` |
| 枚举 flag 值非法 | CLI exit `2`，stderr 含 `invalid value "<x>" for flag -flow/-tin/-ack-filter:` 与 usage |
| 未知 flag / 多余参数 | CLI exit `2`，stderr 含 flag 包或 `unexpected argument` 文案 |
| `status`/`flows` 过滤参数非法 | CLI exit `2`，不发起 socket 连接，stderr 指出具体规则 |
| daemon 未运行 | CLI exit `1`，stderr `tun-cake status: control: connect <path>: ...` |
| HTTP 监听地址被占用 | daemon 启动失败，stderr `tun-cake: metrics listen <addr>: ...`，exit `1` |

## 4. 如何运行契约测试

测试在 `TestMain` 中构建一次真实 daemon 二进制，使用临时目录、临时 Unix socket
和 `httptest`，不依赖外网、固定端口或 root 权限；Unix socket 不可用的平台会
跳过 live-query 子测试。

```sh
# 只跑本契约（CLI + HTTP + 文档一致性）
go test ./tests/contract -run 'TestP67' -count=1 -v

# 进程级 CLI/HTTP 补充契约（随机 loopback 端口，不需要真实 TUN）
go test ./tests/contract -run 'TestDaemonCLIConfigAndErrorContract|TestHTTPEndpointContract' -count=1 -v

# 实时 Unix socket 上的 query 契约 + HTTP 状态码/JSON 字段契约
go test ./tests/contract -run 'TestCLIContractQueries|TestCLIContractErrors|TestHTTPContract' -count=1 -v

# 跑全部契约测试
go test ./tests/contract -count=1

# 全仓库门禁
go build ./...
go vet ./...
go test ./...
```

测试覆盖范围：

- **CLI**：dry-run 输出、`-version`/`version` 一致性、`help` 各子命令与退出码、
  未知 flag/多余参数、配置文件优先级与 flag 覆盖、配置错误、查询参数错误、
  无 daemon 时的连接错误，以及通过临时 Unix socket 对真实 `status`/`flows`
  的 table 与 JSON 成功路径。
- **HTTP**：首份快照前/后的 `/healthz`、`/status`、`/metrics`，JSON 字段与
  关键指标值，`Content-Type`/`Cache-Control`，`405` + `Allow`，未知路由 `404`，
  以及 `HEAD /status`。
- **守护进程 flag 退出码分层**：`-log-level`/`-log-format`/`-export-interval`
  与解析后校验失败（MTU/rate/interval/target）退出 `1`；`-flow`/`-tin`/
  `-ack-filter` 的未知枚举由 `flag` 包拒绝并退出 `2`，且打印 usage。
- **真实 HTTP 传输语义**：`HEAD /metrics`、`HEAD /healthz`、`HEAD /status`
  都只返回 headers；所有已注册路由对 `POST`/`PUT`/`DELETE` 统一返回
  `405` + `Allow: GET, HEAD`；成功 `/status` 不包含 `flows` 表，也不混用
  错误 envelope 的 `ok`/`error` 字段。
- **进程级补充用例**：`cli_http_contract_test.go` 复用 `TestMain` 构建的真实
  二进制，独立断言 `version`/`-version` 输出一致、配置文件 < 显式 flag、
  出错时 stdout 为空、配置/日志错误退出 1、help 误用退出 2、不可达 socket
  查询退出 1；HTTP 侧用 `httptest.NewServer` 随机端口验证
  `/healthz`/`/status`/`/metrics`、`HEAD`、`405 Allow`、`404`、
  `Cache-Control` 与 JSON 顶层字段。
- **CLI 补充面**（`cli_surface_contract_test.go`）：`version`/`-version` 输出
  完全一致、`connections`/`conntrack` 别名、`-h` 走 stderr 而 `help` 走
  stdout、`-json` 覆盖非法 `-format`、`flows` 各过滤 flag 的边界与错误前缀、
  `-state` 大小写不敏感、`-socket` 反映在 dry-run 输出、缺失配置文件 exit 1。
- **HTTP 补充面**（`http_surface_contract_test.go`）：三个端点精确匹配
  （带尾斜杠也 404）、四个写方法统一 `405` + `Allow: GET, HEAD`、`/status`
  顶层字段逐项校验、`/metrics` 首快照前后族差异、查询串被忽略、真实
  `httptest.Server` 下 `HEAD` 无正文，以及服务端超时与 16 KiB 头上限。
- **实时 query 用例**：`p67_cli_contract_test.go` 在临时 Unix socket 上发布
  可区分的快照，逐字段断言 `status -json`/`status -format table`、`flows`
  的 `-limit`/`-sort`/`-tin`/`-state`/`-active`/`-min-qlen`、`connections`/
  `conntrack` 别名，以及版本一致性、配置缺失、不可达 socket、非法格式/排序、
  多余位置参数和 `help` 未知命令的退出码与 stderr 前缀。
- **HTTP 精确用例**：`p67_http_contract_test.go` 用真实 `httptest` server
  断言首份快照前 `/healthz`/`/status` 的 `503` 与错误 body、`/metrics` 的
  `200` + `up 0`，三个端点的 `405`/`Allow`/错误 body、未知路由 `404`；发布
  快照后断言 `/status` 顶层键与字段值、`/metrics` 计数/tin/直方图，以及
  `HEAD /status` 的空 body 与 `Content-Type`。
- **控制 socket / `flows -json`**：live socket 用例固定 `op=status|flows`、
  `ok/error/status/flows` 响应包装、首快照前 `no snapshot published yet`、
  `total`/`shown` 语义与行字段；`cli_surface_contract_test.go` 固定别名、
  过滤与排序参数，二者共同覆盖 §1.5、§1.6。

## 5. 表驱动补充断言

[`tests/contract/p67_cli_http_contract_test.go`](../tests/contract/p67_cli_http_contract_test.go)
在上述用例之外，用表驱动方式逐项固定容易回归的边界：

| 测试 | 固定内容 |
|---|---|
| `TestP67CLIVersionContract` | `version` 与 `-version` 逐字节一致、单行裸 semver；`help status\|flows\|version` 写 stdout，`status -h`/`flows -h` 按 `flag` 语义写 stderr，均退出 `0` |
| `TestP67CLIErrorContract` | 8 组用例：未知子命令、非法 format/sort/limit、多余位置参数、未知 flag、socket 不可达；断言退出码、stderr 前缀与 **stdout 为空** |
| `TestP67CLIQueryContract/status` | 表格关键 token、`status -json` 顶层与 `config` 子字段集合、计数器/时间戳、禁止 `ok`/`error`/`flows` 包络 |
| `TestP67CLIQueryContract/json shorthand` | `-json` 与 `-format json` 字节一致，且 `-json` 覆盖非法的 `-format yaml` |
| `TestP67CLIQueryContract/flows` | 8 组过滤/排序：`-limit` 保留 `total`、`-tin`、`-active`、`-state`、`-hash`、`-min-qlen`、`-sort hash`；`flows` 单行字段集合；表尾 `showing N of M flows` |
| `TestP67CLIQueryContract/aliases` | `connections`、`conntrack` 与 `flows -json` 输出完全一致 |
| `TestP67CLIQueryContract/status json matches http status` | CLI `status -json` 与 HTTP `GET /status` 响应体逐字节一致 |
| `TestP67HTTPRouteContract` | 3 条路由 × `GET`/`HEAD`/`POST`/`PUT`/`PATCH`/`DELETE`/`OPTIONS` 的状态码、`Allow: GET, HEAD`、405 body；`/`、`/metrics/` 等 5 个未知/尾斜杠路径 `404` |
| `TestP67HTTPReadinessContract` | 首快照前 `/healthz`、`/status` 的 503 body、`Content-Type`、`Cache-Control`；`/metrics` 仍为 200 且只暴露 `build_info` + `up 0` |
| `TestP67HTTPPayloadContract` | `/status` 200 与 JSON 字段、无 `flows`；`/metrics` 的全局/TUN/连接/tin/RTT 样本、无 `NaN`；版本含引号时标签正确转义 |
| `TestP67HTTPNoExternalDependency` | 不启动监听器，直接调用 handler 即可返回 200，保证 CI 无外网/端口依赖 |

这些用例与主契约共用 `TestMain` 构建的二进制和 `httptest`，临时 Unix socket
在 `t.Cleanup` 中关闭；Windows 跳过 Unix socket 用例。
