# P77 V05-05 运行时 JSONL 对齐验收记录（2026-12-19）

> 记录：`p77-v05-05-runtime-jsonl` · 分支：`p77-next` · 基线：`origin/main`
> `7ea2803`（P76 平台基线与 V05-04 聚合/golden 合入后）· 版本：`0.4.0`
> （未变更）
> 固定用例：`TestP77V0505RuntimeJSONLContract`
> (`tests/contract/p77_v05_05_runtime_jsonl_contract_test.go`)；
> 本地 golden harness：`TestP77LocalV0505RuntimeGoldenCorpus`
> 设计依据：[`docs/design/v05-m0.md`](../design/v05-m0.md) §3.4/§4/§5、
> [`docs/ROADMAP.md`](../ROADMAP.md) §3.1 V05-05、issue #15
> 关联：[V05-03 记录](p75-v05-03-trace-export.md)、
> [V05-04 记录](p76-v05-04-trace-export-golden.md)、
> [CLI 手册](../manual/cli.md)、[可观测性手册](../manual/observability.md)

P77 实现 v0.5 V05-05 **运行时 JSONL 对齐**：在既有只读
`tun-cake trace export` 入口上增加独立的 `--runtime FILE` 输入 schema，只读
批量导出 `tun-cake.runtime/v1` JSONL 快照；按 `trace_id` 与时间窗和 trace
事件对齐，覆盖 `counter_reset` 与 `sequence` 断档，并复用 V05-03/V05-04 的
`json-array`/`csv`/`logfmt` 格式与聚合层。运行时 JSONL 不会混入 tracekit
`.ndjson` 扫描。

**结论：V05-05 的独立 runtime schema 选择、流式只读导出、`trace_id`/时间窗
过滤、重置与序号断档标注、三格式字段顺序/CSV 表头、运行时聚合与 golden
SHA-256 守卫全部通过；W7/A9/A10 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`，版本
`0.4.0`、Android `versionCode=7` 未变更，本轮未运行目标机。**
构建机单元/契约测试 PASS 不等于目标机 PASS。

## 1. 基线与范围

| 项 | 值 |
|---|---|
| `origin/main` | `7ea2803`（P76 平台基线与 V05-04 聚合/golden 已合入） |
| 分支 | `p77-next` |
| 设计基线 | M0 定稿 §3.4 与运行时 JSONL 的关系、§4 格式/聚合、§5 兼容边界 |
| 版本 | `0.4.0`；Android `versionName=0.4.0`、`versionCode=7` |
| 新增代码 | `internal/traceexport/runtime.go`、`internal/traceexport/runtime_test.go` |
| 修改代码 | `internal/traceexport/traceexport.go`（Options/Plan/Build/Export/来源校验）、`internal/traceexport/agg.go`（复用 `addKV`）、`cmd/tun-cake/trace.go`（`--runtime` 与输出保护） |
| 测试改动 | `tests/contract/p77_v05_05_runtime_jsonl_contract_test.go`、`tests/contract/testdata/v05/runtime/input/runtime-1.jsonl`、`tests/contract/testdata/v05/golden-runtime/` |
| 文档改动 | CHANGELOG / RELEASE / ROADMAP / known-issues / 验收与契约索引；CLI / observability / troubleshooting / RUNBOOK / contract / README |
| 未触碰 | `third_party/tracekit`（vendored v0.3.0）、数据面分类/队列/整形/ACK 过滤/RTT、事件词汇、NDJSON 与运行时 JSONL schema、0.4.0 默认 trace 行为、CLI 默认值 |

## 2. 运行时输入与对齐契约

```text
tun-cake trace export --runtime FILE [--trace ID] [--from/--to/--last ...]
  [--format json-array|csv|logfmt] [--limit N] [--skip-bad] [-o OUT]
  [--agg count|sum|avg|p95 [--agg-field PATH] [--group-by ...] [--top N]]
```

- `--runtime FILE` 可重复、逗号分隔、去重并按文件名排序；不支持 stdin `-`，
  缺失文件或目录来源退出 `1`。`--runtime` 不能与 `--dir`/`--file` 组合，
  否则退出 `2`；`--event`/`--level`/`--span`/`--kv` 对 runtime 输入不支持
  （退出 `2`），避免把事件过滤语义误套到快照行。
- 每行必须是 `tun-cake.runtime/v1`：校验 `schema`、`ts`、`sequence`、
  `export_interval_ns` 与 `trace_id` 格式；坏行默认报 `FILE:LINE` 并退出
  `1`，`--skip-bad` 跳过坏行。`--limit` 命中上限即停止扫描。
- 对齐：`--trace` 按规范化小写 `0x` `trace_id` 过滤，`--from`/`--to`
  为含端点时间窗，`--last` 与 `--from`/`--to` 互斥；输入内容与 mtime 不被
  修改，`-o` 拒绝覆盖任一 runtime 输入文件。
- 连续性：按 `trace_id` 跨文件维护上一 `sequence`（在过滤前计算，过滤视图
  仍能看到真实断档）。`sequence > prev+1` 时设置 `sequence_gap=true` 与
  `sequence_missing=sequence-prev-1`；重复或倒退序号同样设置
  `sequence_gap=true`（`sequence_missing=0`）。源记录的 `counter_reset` 原样
  保留，不重写累计/区间数值。

## 3. 输出字段顺序与 golden

导出器归一化后的固定字段顺序（`json-array` 对象键顺序与 `csv` 表头一致）：

```text
schema,ts,ts_ns,sequence,version,trace_id,export_interval_ns,counter_reset,sequence_gap,sequence_missing,global,delta,queue,latency,drops,conntrack,drr,tins
```

- `ts` 固定 UTC RFC3339Nano，`ts_ns` 为 Unix 纳秒；`trace_id` 为小写 `0x`
  hex（缺失时为空串）；`counter_reset`/`sequence_gap` 始终输出布尔值。
- `json-array` 为单个紧凑数组（空 `[]\n`）；`csv` 固定上述表头并内嵌紧凑
  JSON 列（空结果仍输出表头）；`logfmt` 按上述顺序输出 `key=value`，JSON
  对象值加引号（空结果为空）。
- 聚合复用 V05-04 累加器与三种输出：固定列
  `agg,field,group_by,group,value,events,samples,skipped`，`p95` 为
  nearest-rank，按 value 降序、group 升序并支持 `--top`。runtime 默认
  `--agg-field` 为 `global.packets`；字段支持点分路径与数组下标（如
  `queue.depth_bytes`、`tins.0.sent_bytes`），非数值/缺失字段计入
  `skipped`；`--group-by` 接受 `trace|sequence|version|schema|kv:KEY`，
  其中 `kv:KEY` 按键路径读取扁平化字段（缺失归入 `(missing)`）。
- golden 语料固定在 `tests/contract/testdata/v05/golden-runtime/`：
  `manifest.json` 记录 schema 与输入文件 SHA-256，每例保存
  `.golden` 与 `.cmd`（`runtime-events.{json-array,csv,logfmt}`、
  `runtime-filter-trace-time.logfmt`、`runtime-empty.json-array`、
  `runtime-agg-sum-queue.csv`、`runtime-agg-p95-reset.logfmt`、
  `runtime-agg-count-version.json-array`）。普通 `go test` 只读比较，
  更新须显式设置 `V05_RUNTIME_GOLDEN_UPDATE=1` 或传
  `-update-v05-runtime-golden`；归一化规则仅限 golden README 明列的
  LF/单个末尾换行。

## 4. 验证与证据

- `gofmt` 无差异，`go build ./...`、`go vet ./...`、
  `go test -count=1 ./...` 全绿（Linux 构建机）。
- 单元测试 `internal/traceexport/runtime_test.go` 覆盖 Build 校验/互斥、
  `--runtime` 默认字段与 group-by、坏行/跳过、字段顺序、空结果、过滤/
  `--limit`、`--last`、聚合、只读/mtime 与 writer 错误、顺序断档与
  `counter_reset`。
- 契约测试 `TestP77V0505RuntimeJSONLContract` 用真实二进制验证帮助/错误
  前缀与退出码 `2/1/0`、三格式与重置/断档行、`trace_id`/时间窗/`--last`、
  坏行/`--skip-bad`/schema 错误、聚合、`-o` 只读保护、版本与文档索引。
- golden harness `TestP77LocalV0505RuntimeGoldenCorpus` 校验 manifest
  输入 SHA-256 后逐字节比较 `.cmd` 产生的输出。
- 既有 V05-03/V05-04、P75/P76/P77 平台与文档契约保持通过；版本仍为
  `0.4.0`、Android `versionCode=7`；W7/A9/A10 仍为
  `BLOCKED`/`NOT RUN`/`BLOCKED`。只推 `p77-next`，不直接修改或推送
  `main`。
