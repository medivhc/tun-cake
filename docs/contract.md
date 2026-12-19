# CLI 与 HTTP 外部契约

> 更新：2026-12-14 · 分支 `deepen-11-platform-release` · 基线 `cd1cf6e`
> 适用代码：`cmd/tun-cake`、`internal/control`
> 固定用例：[`cli_query_contract_test.go`](../tests/contract/cli_query_contract_test.go)、
> [`http_routes_contract_test.go`](../tests/contract/http_routes_contract_test.go)、
> [`cli_surface_contract_test.go`](../tests/contract/cli_surface_contract_test.go)、
> [`http_surface_contract_test.go`](../tests/contract/http_surface_contract_test.go)

本文只记录**进程边界之外**、运维脚本/探针/终端用户能观察到的行为：CLI 的
参数、退出码与输出流，以及 `-metrics-listen` HTTP 面的路由、状态码与 JSON
字段。进程内的 Go API 与错误语义见 [`contracts.md`](contracts.md)；完整
flag 与枚举拼写见 [`manual/cli.md`](manual/cli.md)。

## 1. 稳定性规则

| 变更 | 兼容性 |
|---|---|
| 新增 flag / 子命令 / JSON 字段 / HTTP 路径 | 兼容 |
| 删除或重命名 flag、子命令、JSON 字段、HTTP 路径 | **不兼容** |
| 改变退出码、stdout/stderr 归属、dry-run 行前缀 | **不兼容** |
| 改变 `/metrics` 的 Content-Type、`TYPE`、标签 | **不兼容** |
| 改变错误文案中的 `tun-cake <cmd>:` 前缀或关键 token | **不兼容** |

契约测试失败即视为破坏性变更；新增行为要同时更新本文与测试。

## 2. CLI 契约

入口：`cmd/tun-cake`。已有
[`cli_contract_test.go`](../tests/contract/cli_contract_test.go) 固定 dry-run
摘要、帮助、`-h`/未知 flag 与 bench JSON；本文列出的新增断言只补它未覆盖
的优先级、子命令别名与查询失败面。

对外可观察的子命令：

```text
tun-cake version
tun-cake status [flags]
tun-cake flows [flags]      # connections / conntrack
tun-cake trace export [flags]
tun-cake netlink check|demo [flags]
tun-cake help [status|flows|netlink|trace|version]
```

`tun-cake help` 打印守护进程全部 flag；`tun-cake help <cmd>` 打印对应子命令
的 flag。`tun-cake version` 与 `tun-cake -version` 逐字节一致。

### 2.1 参数与优先级

| 契约 | 行为 |
|---|---|
| 配置优先级 | 内置默认值 < `-config` JSON 文件 < 显式 flag（后者覆盖前者） |
| `-config <path>` | 文件不可读时退出 `1`，stderr 以 `tun-cake: config: read ` 开头 |
| `-socket ""` | 关闭控制 socket；dry-run 的 `control socket: ` 为空 |
| `-metrics-listen <addr>` | 仅回显监听地址，dry-run 不绑定端口 |
| `-ecn=false` | 布尔开关支持显式 `false`，dry-run 回显 `ecn=false` |
| `-version` | 与 `version` 子命令等价：退出 `0`，stdout 单行 `MAJOR.MINOR.PATCH` |
| 子命令别名 | `connections`、`conntrack` 等价于 `flows` |
| `-min-qlen N` | 只返回排队包数 `>= N` 的流；负数退出 `2` |
| `-sort <key>` | `tin\|qlen\|backlog\|drops\|bytes\|idle\|hash`；其他值退出 `2` |
| `help status\|flows\|version` | 退出 `0`；打印对应子命令 flag/版本说明 |
| `netlink check` | 读取 registry JSON（`-registry` 或 `PLTN_NETLINK_REGISTRY`）；链失败退出 `1`，参数错误退出 `2` |
| `netlink demo` | 自包含契约演练：真实 tun-cake + 五个契约替身；故障未检出或未重派发时退出 `1` |
| `help <unknown>` | 退出 `2`，stderr 含 `unknown command "<name>"` |
| 查询位置参数 | `status`/`flows` 不接受额外位置参数，退出 `2` |

`tun-cake help` 打印总览与全部 flag，`tun-cake version` 是版本子命令（与
`-version` 等价）。

### 2.2 退出码与输出流

| 退出码 | 场景 | 输出 |
|---|---|---|
| `0` | dry-run、`version`、`help`、查询成功 | 结果写 **stdout** |
| `1` | 配置读取/校验失败、TUN/控制面启动失败、查询连不上 socket | 诊断写 **stderr**，前缀 `tun-cake: ` 或 `tun-cake <cmd>: ` |
| `2` | 未知 flag、未知 help 主题、多余位置参数、查询 filter 非法 | 用法/诊断写 **stderr** |

查询失败的两条稳定文案：

```text
tun-cake status: control: connect <path>: ... (is `tun-cake -run` active?)
tun-cake flows: -sort must be one of tin|qlen|backlog|drops|bytes|idle|hash
```

`status`/`flows` 的 `-format` 只接受 `table|json`；非法值退出 `2`，文案含
`unknown output format "<value>" (want table|json)`。`flows` 的 filter 在
**拨号之前**校验，因此非法 `-sort/-limit/-tin/-hash/-min-qlen` 不会先尝试连接 socket。

### 2.3 测试映射

`cli_query_contract_test.go` 使用 `TestMain` 构建的真实二进制，断言编号：

| 编号 | 契约 | 测试 |
|---|---|---|
| C1 | 配置文件成为 flag 默认值（`rate=8000bit/s`、`1000 B/s`） | `TestCLIConfigPrecedenceContract/config_file_becomes_the_flag_default` |
| C2 | 显式 `-rate` 覆盖文件值（`16000bit/s`、`2000 B/s`） | `TestCLIConfigPrecedenceContract/explicit_flag_overrides_the_file` |
| C3 | `-ecn=false` 被接受并回显 | `TestCLIConfigPrecedenceContract/explicit_false_boolean` |
| C4 | `-socket ""` 关闭控制面 | `TestCLIConfigPrecedenceContract/empty_socket_disables_control_plane` |
| C5 | `-metrics-listen` 原样回显 | `TestCLIConfigPrecedenceContract/metrics_listen_is_echoed` |
| C6 | 缺失配置文件退出 `1` 且带 `config: read` 前缀 | `TestCLIConfigPrecedenceContract/missing_config_file_is_a_config_error` |
| C7 | `-version` 与 `version` 输出一致且为语义版本 | `TestCLISubcommandSurfaceContract/version_flag_equals_version_subcommand` |
| C8 | `connections` 别名等价 `flows` | `TestCLISubcommandSurfaceContract/connections_aliases_flows` |
| C9 | `conntrack` 别名等价 `flows` | `TestCLISubcommandSurfaceContract/conntrack_aliases_flows` |
| C10 | `help status` / `help version` 的 flag 与写法说明 | `TestCLISubcommandSurfaceContract/scoped_help_for_status_and_version` |
| C11 | 未知 help 主题退出 `2` | `TestCLISubcommandSurfaceContract/unknown_help_topic` |
| C12 | 查询子命令拒绝位置参数，退出 `2` | `TestCLISubcommandSurfaceContract/query_subcommands_reject_positional_arguments` |
| C13 | 无 daemon 时 `status`/`flows` 退出 `1`、带命令前缀与 `-run` 提示 | `TestCLIQueryErrorContract/<cmd>_reports_a_missing_daemon` |
| C14 | `status`/`flows` 拒绝未知 `-format`，退出 `2` | `TestCLIQueryErrorContract/<cmd>_rejects_unknown_format` |
| C15 | 非法 `-sort` 退出 `2` | `TestCLIQueryErrorContract/flows_rejects_sort_key` |
| C16 | 非法 `-limit`/`-tin`/`-hash` 退出 `2` | `TestCLIQueryErrorContract/flows_rejects_negative_limit`、`flows_rejects_tin_below_all`、`flows_rejects_hash_above_uint32` |

CLI 外部表面的总表另由 `tests/contract/cli_surface_contract_test.go` 固定。

### 2.4 `trace export`（只读离线导出）

`tun-cake trace export [flags]` 是只读子命令：不启动数据面、不打开 TUN、
不修改输入文件内容或 mtime；复用 tracekit `Files`/`QueryFilter`/`Scan` 语义
单遍流式扫描 NDJSON 分段。`--dir` 默认 `./out`；显式 `--file` 且未显式
`--dir` 时不混入默认 `./out`。`--file` 可重复/逗号分隔，不支持 stdin `-`。
`--format` 接受 `json-array|csv|logfmt`（默认 `json-array`）；`--limit N`
（`0`=全部，命中达上限停止扫描）；`--skip-bad` 跳过坏行（默认坏行失败）；
`-o FILE` 默认 stdout，拒绝覆盖任一输入分段且不会被扫入。时间/KV/事件/
级别/ID 过滤复用 tracekit 语义；`--last` 与 `--from`/`--to` 互斥。
聚合选项：`--agg count|sum|avg|p95`、`--agg-field KEY`（trace 默认 `dur`；
runtime 默认 `global.packets`）、
`--group-by level|event|trace|span|parent|kv:KEY`（runtime 为
`trace|sequence|version|schema|kv:KEY`）、`--top N`；行字段固定
`agg,field,group_by,group,value,events,samples,skipped`，`p95` 为
nearest-rank，分组按 value 降序、group 升序。`--agg-field`/`--group-by`/
`--top` 未配合 `--agg` 时退出 `2`。

运行时 JSONL（V05-05）：`--runtime FILE` 单独选择 `tun-cake.runtime/v1`
只读输入（可重复/逗号分隔、去重排序，不支持 stdin `-`），与
`--dir`/`--file` 互斥，也不接受 `--event`/`--level`/`--span`/`--kv`；
缺失文件/目录来源、坏行（未 `--skip-bad`）或 schema 不匹配退出 `1`。复用
`--trace`/`--from`/`--to`/`--last`/`--limit`/`--skip-bad`/`-o`（`-o` 拒绝
覆盖任一输入 runtime 文件，输入内容与 mtime 只读）以及三格式输出与聚合。
输出字段顺序与 CSV 表头固定为
`schema,ts,ts_ns,sequence,version,trace_id,export_interval_ns,counter_reset,sequence_gap,sequence_missing,global,delta,queue,latency,drops,conntrack,drr,tins`；
`counter_reset` 原样保留，`sequence_gap`/`sequence_missing` 按 `trace_id`
跨文件在过滤前标注断档；raw runtime JSONL 不混入 tracekit `.ndjson` 扫描。

- 退出码：用法/校验错误退出 `2`；运行/IO/解码错误退出 `1`；`-h` /
  `help trace export` 退出 `0`。诊断写 stderr，固定前缀
  `tun-cake trace export: <原因>`。
- 空结果：`json-array` 输出 `[]\n`，`csv` 仍输出固定表头
  `ts,ts_ns,level,event,trace,span,parent,kv`，`logfmt` 输出为空。
- 契约测试：`tests/contract/p75_v05_03_trace_export_contract_test.go` 的
  `TestP75V0503TraceExportContract`；V05-04 聚合与 golden 由
  `tests/contract/p76_v05_04_trace_export_golden_contract_test.go` 的
  `TestP76V0504TraceExportGoldenContract` 固定；V05-05 runtime JSONL 由
  `tests/contract/p77_v05_05_runtime_jsonl_contract_test.go` 的
  `TestP77V0505RuntimeJSONLContract` 与
  `TestP77LocalV0505RuntimeGoldenCorpus` 固定。
- golden：`tests/contract/testdata/v05/golden/` 与
  `tests/contract/testdata/v05/golden-runtime/` 逐字节比较，普通 `go test`
  只读（runtime manifest 校验输入 SHA-256）；只允许显式
  `-update-v05-golden`/`-update-v05-runtime-golden` 更新，归一化仅限设计
  §4.3 明列项并在 golden README 记录。

## 3. HTTP 契约

`-metrics-listen <addr>` 启动只读 HTTP 面，实现见
[`../internal/control/http.go`](../internal/control/http.go)。它读取已发布的
不可变快照，不进入数据面 goroutine；指标族清单与语义见
[`manual/observability.md`](manual/observability.md)。

快速索引：`GET /metrics`、`GET /healthz`、`GET /status`；三者都支持
`HEAD`，其他方法返回 `405`，未知路径返回 `404`。三个端点都带
`Cache-Control: no-store`，且不依赖 TUN 设备或外部服务。

### 3.1 路由矩阵

| 方法 | 路径 | 状态码 | Content-Type | Cache-Control | 响应 |
|---|---|---|---|---|---|
| GET/HEAD | `/metrics` | `200`（无快照也 `200`） | `text/plain; version=0.0.4; charset=utf-8` | `no-store` | Prometheus 文本；无快照时 `tun_cake_up 0` |
| GET/HEAD | `/healthz` | 有快照 `200`，无快照 `503` | `text/plain; charset=utf-8` | `no-store` | `ok\n` / `no snapshot published yet\n` |
| GET/HEAD | `/healthz?format=json` 或 `Accept: application/json` | 有快照 `200`，无快照 `503` | `application/json` | `no-store` | `{"ok","status","uptime","uptime_ns","version","service","pid","snapshot","snapshot_age_seconds"}` |
| GET/HEAD | `/health` | 有快照 `200`，无快照 `503` | `application/json` | `no-store` | 与 JSON `/healthz` 相同的车队健康形状 |
| GET/HEAD | `/version` | `200` | `application/json` | `no-store` | `{"service":"tun-cake","version","pid"}` |
| GET/HEAD | `/status` | 有快照 `200`，无快照 `503` | `application/json` | `no-store` | 与 `tun-cake status -json` 相同的 JSON 对象 |
| 其他方法 | 上述端点 | `405` | `text/plain; charset=utf-8` | — | `method not allowed\n` + `Allow: GET, HEAD` |
| GET/HEAD | 其他路径 | `404` | 标准库默认 | — | 标准 `404 page not found` |

三条只读路由都返回 `Cache-Control: no-store`。

补充不变式：

- `/metrics` 在首份快照发布前仍返回 `200`，只暴露 `tun_cake_build_info` 与
  `tun_cake_up 0`，不暴露计数器族（包括 `tun_cake_trace_*`，由
  `metrics_contract_test.go` 固定）。
- `/healthz` 的 `503` 只表示**还没有快照**，不是进程存活探针的替代品。
- `/status` 的 `503` 是错误信封：`{"ok":false,"error":"no snapshot published yet"}`。
- `/status` 成功响应不使用 `ok` 信封，顶层直接是 `control.Status` 对象。
- `GET /status`、`GET /metrics` 与 `GET /healthz` 都只读已发布快照；`HEAD`
  与 `GET` 同等放行，响应体按协议丢弃。
- `HEAD` 与 `GET` 同等放行；真实 `net/http` 服务按协议丢弃 HEAD 响应体。

W-I5 车队面（`docs/integration/i5-netlink.md`）：

- `/healthz` 默认正文仍是 `ok\n`；只有显式 `?format=json` 或
  `Accept: application/json` 才返回 JSON。已有探针不需要改。
- `/health` 是 JSON 健康别名，`/version` 只返回服务身份，二者都不要求
  解析 `/status` 的完整快照。
- `/metrics` 新增三个无标签别名：`tun_cake_requests_total`（=
  `packets_total`）、`tun_cake_errors_total`（= `drops+ingress_drops+TUN
  rx/tx errors`）、`tun_cake_latency_ms_p99`（RTT 直方图 p99，毫秒，取桶
  上界）。它们只做投影，不改变原有 `tun_cake_*` 指标语义。

### 3.2 `/status` JSON 字段

必需顶层字段：

`version`、`pid`、`started_at`、`uptime_ns`、`socket`、`snapshot_at`、
`config`、`global`、`connections`、`tins`、`active_queues`、
`queue_depth_packets`、`queue_depth_bytes`、`rtt_histogram`、`tun_frames`、
`flow_count`、`active_flows`、`classify_hit_rate`、`trace`。

嵌套字段：

| 对象 | 必需字段 |
|---|---|
| `config` | `tun`、`mtu`、`rate_bits`、`flow_mode`、`tin_mode`、`interval_ns`、`target_ns`、`rtt_auto`、`ecn`、`wash`、`limit`、`conn_timeout_ns`、`stats_interval_ns` |
| `global` | `packets`、`bytes`、`drops`、`ecn_marks`、`overlimits`、`ack_drops`、`ack_drop_bytes`、`blue_drops`、`buffer_drops`、`ingress_drops`、`classify_hits`、`classify_misses` |
| `connections` | `new`、`closed`、`abnormal` |
| `trace` | `capacity`、`emitted`、`dropped`、`truncated`、`written`、`write_errors`、`rejected`、`ring_len`、`segments`、`persist`、`closed`、`segment_files`、`segment_bytes` |

`trace` 的 ring/sink 计数与 `tracekit.Stats()` 逐字段一致，`write_errors`
覆盖 `WriteLine` 与 `Flush` 失败；`segment_files`/`segment_bytes` 由宿侧只读
扫描 `-trace-dir` 下 `tracekit-*.ndjson` 得到，仅内存模式（`-trace-dir ""`）
或扫描失败时为 `0`。`/metrics` 对应追加 13 个无标签 `tun_cake_trace_*`
指标（`persist`/`closed` 以 1/0 gauge 暴露），只在首份快照后出现。

`classify_hit_rate` 是**百分比**（0–100），不是 0–1 比例；`/metrics` 的
`tun_cake_classify_hit_ratio` 才是 0–1 比例，两者不要混用。

### 3.3 测试映射

`http_routes_contract_test.go` 直接驱动 `control.NewHTTPHandler` +
`httptest.ResponseRecorder`，不监听 TCP、不访问外网；
`tests/contract/http_surface_contract_test.go` 固定路由/方法/头部的总表：

| 编号 | 契约 | 测试 |
|---|---|---|
| H1 | 首份快照前 `/healthz` 503、`text/plain`、`no-store`、固定文案 | `TestHTTPHealthAndStatusContract/healthz_before_first_snapshot` |
| H2 | 首份快照前 `/status` 503、JSON 错误信封、`no-store` | `TestHTTPHealthAndStatusContract/status_before_first_snapshot` |
| H3 | 首份快照后 `/healthz` 200、正文严格 `ok\n` | `TestHTTPHealthAndStatusContract/healthz_after_first_snapshot` |
| H4 | `/status` 200、`application/json`、`no-store` | `TestHTTPHealthAndStatusContract/status_serves_the_documented_JSON_object` |
| H5 | `/status` 18 个必需顶层字段 | 同上 |
| H6 | `config`/`global`/`connections` 嵌套字段 | 同上 |
| H7 | 身份、时间戳、计数器、`classify_hit_rate=90` 来自已发布快照 | 同上 |
| H8 | `/metrics` 200、精确 Content-Type、`no-store`、`build_info`/`up` | `TestHTTPHealthAndStatusContract/metrics_keeps_its_content_type_and_build_info` |
| H9 | 未知路径 404 | `TestHTTPHealthAndStatusContract/unknown_route_is_404` |
| H10 | `/metrics`、`/healthz`、`/status` 对 POST 返回 405 + `Allow: GET, HEAD` | `TestHTTPMethodContract/POST_/metrics` 等 3 个子测试 |
| H11 | 三个端点均接受 HEAD 且返回 200 | `TestHTTPMethodContract/HEAD_/metrics` 等 3 个子测试 |
| H12 | W-I5 JSON `/healthz`、`/health`、`/version` 与三个车队指标别名；默认 `/healthz` 仍是 `ok\n` | `TestI5HTTPFleetSurfaceContract` |

## 4. 运行方式

```sh
# 只跑本次新增的两组契约
go test ./tests/contract -run 'TestCLI|TestHTTP' -count=1 -v

# 全量契约（含指标、平台矩阵、文档链接）
go test ./tests/contract -count=1

# 仓库门禁
go build ./...
go vet ./...
go test ./...
```

CLI 用例由 `TestMain` 一次性构建 `cmd/tun-cake` 与
`bench/cmd/tun-cake-bench`；HTTP 用例使用内存快照。二者都不依赖 TUN 设备、
真实证书、外部服务或固定端口。更完整的命令/路由表面另由
`tests/contract/cli_surface_contract_test.go` 和
`tests/contract/http_surface_contract_test.go` 固定。

## 5. 变更流程

1. 先改契约测试，再改实现；测试与本文同一次提交更新。
2. 新增 flag/端点时补一行文档与至少一条断言；删除或重命名按不兼容变更处理。
3. 调整错误文案时保留 `tun-cake <cmd>: ` 前缀与可检索 token，例如
   `config:`、`control: connect`、`-sort must be one of`。
4. 提交前运行 §4 的全部命令，`go build`、`go vet`、`go test ./...` 必须全绿。
