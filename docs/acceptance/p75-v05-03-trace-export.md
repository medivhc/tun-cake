# P75 V05-03 trace export（2026-12-19）

> 分支：`p75-v05-03-trace-export` · 基线：`origin/main` `2993d45`
> （P74 Windows/Android 验收基线合入后）· 版本：`0.4.0`（未变更）
> 固定用例：`TestP75V0503TraceExportContract`
> 设计依据：[`docs/design/v05-m0.md`](../design/v05-m0.md) §3/§4.2、
> [`docs/ROADMAP.md`](../ROADMAP.md) §3.1 V05-03、issue #15
> 关联：[V05-02 记录](p74-v05-02-trace-cache-observability.md)、
> [CLI 手册](../manual/cli.md)、[可观测性手册](../manual/observability.md)、
> [已知问题](../known-issues.md)

P75 实现 v0.5 V05-03 **只读导出入口与流式扫描**：新增 `tun-cake trace export`
子命令（`internal/traceexport` + `cmd/tun-cake/trace.go`），复用 tracekit
`Files`/`QueryFilter` 语义，通过单遍 `tracekit.Scan` 流式读取 tracekit
NDJSON 分段并输出 `json-array`、`csv` 或 `logfmt`。不启动数据面、不打开
TUN，不修改输入文件内容或 mtime；不同时实现 V05-04 聚合/golden 或 V05-05
运行时 JSONL 导出。

**结论：V05-03 的 `trace export` 命令表面、过滤/时间窗/KV 解析、三种输出
格式、`--limit`/`--skip-bad`/`-o`、只读与自覆盖保护、退出码和文档索引全部
通过；W7/A9/A10 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`，本轮未运行目标机。**
构建机单元/契约测试 PASS 不等于目标机 PASS。

## 1. 基线与范围

| 项 | 值 |
|---|---|
| `origin/main` | `2993d45`（P74 Windows/Android 契约与验收基线） |
| 分支 | `p75-v05-03-trace-export` |
| 设计基线 | M0 定稿 §3 V05-03 入口 ADR 与 §4.2 输出契约 |
| 版本 | `0.4.0`；Android `versionName=0.4.0`、`versionCode=7` |
| 新增代码 | `internal/traceexport/{traceexport.go,format.go}`、`cmd/tun-cake/trace.go` |
| 修改代码 | `cmd/tun-cake/main.go`（`trace` 分发/用法）、`cmd/tun-cake/query.go`（`help trace`/`help trace export` 路由） |
| 测试改动 | `internal/traceexport/traceexport_test.go`、`cmd/tun-cake/trace_test.go`、`tests/contract/p75_v05_03_trace_export_contract_test.go` |
| 文档改动 | cli / observability / troubleshooting / RUNBOOK / contract / README，CHANGELOG / RELEASE / ROADMAP / known-issues / 验收索引 / 契约测试索引；恢复被 P74 平台 squash 覆盖的 P74 V05-02 文档条目 |
| 未触碰 | `third_party/tracekit`（vendored v0.3.0）、数据面分类/队列/整形/ACK 过滤/RTT、事件词汇、NDJSON 与运行时 JSONL schema、版本号 |

## 2. 命令表面

```text
tun-cake trace export [flags]
  --dir DIR        tracekit NDJSON 目录（默认 ./out）
  --file FILE      分段文件或目录，可重复/逗号分隔（不支持 stdin -）
  --event NAME     事件名精确或 glob
  --level LEVEL    最低级别：trace|debug|info|warn|error|fatal
  --last D         相对时间窗（与 --from/--to 互斥）
  --from TIME      下界：RFC3339/日期/Unix/相对时长（now/today/yesterday/duration）
  --to TIME        上界（含）；from > to 报错
  --trace ID       trace id（十进制或 0x 十六进制）
  --span ID        span id
  --kv FILTER      可重复、不按逗号拆分、按字面值解析
  --format FORMAT  json-array|csv|logfmt（默认 json-array）
  --limit N        最多输出 N 条匹配事件；0=全部，命中达上限停止扫描
  --skip-bad       跳过坏行（默认坏行失败）
  -o FILE          输出到文件（默认 stdout）
```

- 显式提供 `--file` 且未显式 `--dir` 时不会混入默认 `./out`；显式 `--dir`
  与 `--file` 由 tracekit `Files` 组合（目录展开、去重、按名排序）。
- `--kv` 覆盖 `k=v`、`k!=v`、`k~substr`、`k!~substr`、`k>=n`、`k<=n`、
  `k>n`、`k<n`、`k==v`、bare `k` 或 `k exists`（存在）、`!k`（不存在）；
  空 key、空 filter 与空 `~` 子串报错。
- 空目录是合法输入，按格式输出空结果；缺失 `--dir`/`--file` 或 `--dir`
  非目录属于运行期错误。
- 校验/用法错误退出 `2`，运行/IO/解码错误退出 `1`，`trace export -h`
  写 stderr 且退出 `0`；错误前缀固定为 `tun-cake trace export: `。
- `-o` 先用 `tracekit.Files` 固定输入列表并拒绝与任一输入同路径（绝对路径
  或 `os.SameFile`），随后清空 `Filter.Dir`、写回 `Filter.Files` 再创建输出，
  避免输出文件被重新扫入或覆盖输入分段。

## 3. 输出契约与只读边界

`internal/traceexport` 只读实现三种格式（未修改 vendored tracekit）：

| 格式 | 稳定内容 |
|---|---|
| `json-array` | 单个紧凑 JSON 数组，元素形状同 `Event.MarshalJSON`；空结果 `[]\n`，无多余空白 |
| `csv` | 固定表头 `ts,ts_ns,level,event,trace,span,parent,kv`；`encoding/csv` 引号规则；`kv` 为紧凑 JSON（空 `{}`）；`parent=0` 输出空串；空结果仍输出表头 |
| `logfmt` | 每行 `key=value`，顺序 `ts level event trace span [parent] [truncated=true] kv...`；`kv` 按 key 排序；`parent=0` 省略；空结果为空 |

- 数值保持整数；trace/span/parent 为小写 `0x` 十六进制（0 输出 `"0"`，同
  `tkwire.FormatID`）；`ts` 为 UTC RFC3339Nano；`--from`/`--to` 不改变输出
  时区。
- `logfmt` 的 `kv` 值复用 tracekit 的 `quoteIfAmbiguous`/`formatKVValue` 规则。
- 流式要求：单遍 `tracekit.Scan`，内存只保留当前事件与缓冲；`--limit`
  达到命中上限即停止扫描（不会继续读入后续损坏分段）。
- 只读边界：输入分段只以只读方式打开，不写回、不删除、不改 mtime；
  `--skip-bad` 仅跳过坏行，默认坏行导致退出 `1`。扫描失败时不补写 JSON
  数组结束符，避免把不完整输出伪装成完整导出。
- CSV 在写表头后及每行后即 `Flush()` 并检查 `Error()`，确保写错误定位到行。

## 4. 测试与验证

- `internal/traceexport/traceexport_test.go`：`Build` 校验矩阵（格式、负数
  limit、stdin、glob、ID、时间窗/互斥/相对时长、级别、KV 语法）、时间/ID
  映射、KV 过滤匹配、三种格式精确输出与空结果、大流写入错误、`--limit`
  提前停止与 `--skip-bad`、只读源校验。
- `cmd/tun-cake/trace_test.go`：`trace`/`help trace`/`help trace export`/
  `trace export -h` 输出归属与退出码、历史 help 精确文案不变、三种格式、
  坏行与 `--limit`/`--skip-bad`、显式 `--file` 不混入 `./out`、`-o`
  自覆盖与嵌套输出保护、源缺失/非目录错误前缀与退出码。
- `tests/contract/p75_v05_03_trace_export_contract_test.go`：真实二进制验证
  帮助、退出码 `2/1/0` 与错误前缀、过滤与时间窗、KV 语法、`json-array`/
  `csv`/`logfmt` 精确字符串与空结果、去重/排序、`--limit`/`--skip-bad`、
  输入只读（内容与 mtime 不变）、`-o` 拒绝覆盖输入、文档/索引/版本 `0.4.0`
  与 W7/A9/A10 不变式。

验证命令与结果：

```sh
gofmt -l .
go build ./...
go vet ./...
go test -count=1 ./...
make verify-version
```

- `gofmt -l .`：空输出。
- `go build ./...`、`go vet ./...`：通过。
- `go test -count=1 ./...`：全包通过（含 `internal/traceexport`、
  `cmd/tun-cake`、`tests/contract`）。
- `go test -count=1 ./tests/contract`：通过（含
  `TestP75V0503TraceExportContract`、`TestP74V0502TraceCacheObservabilityContract`、
  既有 `TestP73V0501TraceCacheConfigContract` 与
  `TestP73PlatformContractsBenchContract`）。
- 跨平台编译：`GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./...` 与
  `GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build ./...` 通过。
- `make verify-version`：版本保持 `0.4.0`，Android `versionCode=7`、
  `versionName=0.4.0`。

## 5. 边界与后续

- 本轮只交付 V05-03；V05-04（聚合/golden）、V05-05（运行时 JSONL 对齐）、
  V05-06（性能与容量守卫）、V05-07（文档/迁移/发布）、V05-08（平台闭环
  证据）尚未开始。
- 数据面分类、队列、整形、ACK 过滤、RTT、tracekit vendored 副本、事件词汇、
  NDJSON/JSONL 字段与 0.4.0 默认 trace 行为未改动；`third_party/tracekit`
  仍受 vendored 双 ref 校验与 `TestVendorPinGates` 保护。
- 不新增私有导出格式；不修改运行时 JSONL `tun-cake.runtime/v1`；不把
  shell 包装或外部 tracekit CLI 作为入口。
- Windows/wintun（issue #10）与 Android/VpnService（issue #11）支持未被
  修改；W7/A9/A10 保持 `BLOCKED`/`NOT RUN`/`BLOCKED`，不把构建机/模拟器
  PASS 写成目标机 PASS；本轮未重跑真实 TUN/soak。
- 版本仍为 `0.4.0`；KI-09 的“不自动删除旧段”仍是运维限制。
