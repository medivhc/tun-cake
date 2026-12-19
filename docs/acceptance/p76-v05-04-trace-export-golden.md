# P76 V05-04 trace export 格式与聚合 golden（2026-12-19）

> 分支：`p76-v05-04-trace-export-golden` · 基线：`origin/main` `ce25132`
> （P75 V05-03 trace export 与 P75 平台基线合入后）· 版本：`0.4.0`（未变更）
> 固定用例：`TestP76V0504TraceExportGoldenContract`
> (`tests/contract/p76_v05_04_trace_export_golden_contract_test.go`；本地语料
> harness：`TestP76LocalV0504GoldenCorpus`)
> 设计依据：[`docs/design/v05-m0.md`](../design/v05-m0.md) §4.1–§4.4、
> [`docs/ROADMAP.md`](../ROADMAP.md) §3.1 V05-04、issue #15
> 关联：[V05-03 记录](p75-v05-03-trace-export.md)、
> [CLI 手册](../manual/cli.md)、[可观测性手册](../manual/observability.md)、
> [已知问题](../known-issues.md)

P76 实现 v0.5 V05-04 **格式/聚合 golden**：在既有只读 `tun-cake trace export`
入口增加 `--agg count|sum|avg|p95`、`--agg-field KEY`（默认 `dur`）、
`--group-by level|event|trace|span|parent|kv:KEY` 与 `--top N`，固定
`json-array`/`csv`/`logfmt` 聚合输出与 v0.5 golden 语料；同时恢复被 P75
Windows/Android squash 合并覆盖的 P75 V05-03 文档条目。不实现 V05-05 运行时
JSONL 对齐，不修改数据面、事件词汇、NDJSON/运行时 JSONL schema 或版本。

**结论：V05-04 的聚合模式、校验/退出码、三种格式输出、nearest-rank p95、
排序/`--top` 截断、golden 清单与输入 SHA-256/版本守卫、归一化规则文档全部
通过；W7/A9/A10 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`，本轮未运行目标机。**
构建机单元/契约测试 PASS 不等于目标机 PASS。

## 1. 基线与范围

| 项 | 值 |
|---|---|
| `origin/main` | `ce25132`（P75 平台基线，P75 V05-03 已合入） |
| 分支 | `p76-v05-04-trace-export-golden` |
| 设计基线 | M0 定稿 §4.1 聚合用例、§4.2 输出契约、§4.3 归一化、§4.4 golden 流程 |
| 版本 | `0.4.0`；Android `versionName=0.4.0`、`versionCode=7` |
| 新增代码 | `internal/traceexport/agg.go` |
| 修改代码 | `internal/traceexport/traceexport.go`（Options/Plan/Build/Export）、`cmd/tun-cake/trace.go`（4 个聚合 flag） |
| 测试改动 | `tests/contract/p76_v05_04_golden_corpus_local_test.go`、`tests/contract/testdata/v05/{input,golden}/`、契约测试 |
| 文档改动 | CLI / observability / troubleshooting / RUNBOOK / contract / README，CHANGELOG / RELEASE / ROADMAP / known-issues / 验收与契约索引；恢复 P75 V05-03 文档条目 |
| 未触碰 | `third_party/tracekit`（vendored v0.3.0）、数据面分类/队列/整形/ACK 过滤/RTT、事件词汇、NDJSON 与运行时 JSONL schema、默认 trace 行为、版本号 |

## 2. 聚合命令表面

```text
tun-cake trace export --agg count|sum|avg|p95
  --agg-field KEY                 默认 dur（count 忽略；显式空值退出 2）
  --group-by level|event|trace|span|parent|kv:KEY
  --top N                         0=全部；非 0 必须配合 --group-by
```

- `--agg-field`/`--group-by`/`--top` 脱离 `--agg` 时退出 `2`；未知 `--agg`
  或 `--group-by`、负数 `--top`、`--top N` 无 `--group-by` 均退出 `2`。
- 仍复用 `tracekit.Files`/`QueryFilter`/`Scan` 单遍流式扫描；事件过滤器、
  `--limit`、`--skip-bad`、`-o` 重叠保护与只读边界不变。
- 聚合字段缺失或非数值（非 number、非数字字符串/Go duration）计入
  `skipped`；`count` 对每个匹配事件计数并忽略字段。

## 3. 输出契约与归一化

| 格式 | 聚合输出 |
|---|---|
| `json-array` | `aggResult` 行数组；字段 `agg,field,group_by,group,value,events,samples,skipped`，空 `group_by`/`group` 省略；空结果 `[]\n` |
| `csv` | 固定表头 `agg,field,group_by,group,value,events,samples,skipped`，`encoding/csv` 引号规则 |
| `logfmt` | `agg=... [field=...] [group_by=... group=...] value=... events=... samples=... skipped=...`，歧义值按 tracekit 规则引用 |

- `value` 使用最短十进制浮点文本 `FormatFloat('f', -1, 64)`；`p95` 为
  nearest-rank（升序后 `ceil(0.95*n)`，空样本 0，少样本即最大值）。
- 分组按 `value` 降序、同值按 `group` 升序；`--top N` 截断；`count` 的
  `field` 为空。
- golden 语料位于 `tests/contract/testdata/v05/golden/`：每例保存
  `<case>.<format>.golden` 与 `.cmd`，`manifest.json` 记录 tracekit
  `0.3.0` 与输入文件 SHA-256；普通 `go test` 只读比较，显式
  `V05_GOLDEN_UPDATE=1`/`-update-v05-golden` 才重写。
- 归一化仅允许设计 §4.3 的 LF/单个末尾换行等明列项，逐条写入 golden
  README；禁止忽略字段、数值四舍五入、丢弃 `parent`、归一化 level 大小写、
  忽略坏行或 `--limit` 差异。

## 4. 验证与证据

- `go build ./...`、`go vet ./...`、`go test -count=1 ./...` 全绿。
- golden 用例覆盖三格式事件流、空结果、`count`、按 `event` 的 `sum` CSV、
  按 `level` 的 `avg` logfmt、按 `kv:queue` 的 `p95` + `--top 2` logfmt
  （含缺失 kv 归入 `(missing)` 与输入顺序验证）。
- 恢复 P75 V05-03 被覆盖的 CHANGELOG/RELEASE/ROADMAP/known-issues/验收索引
  条目；契约 `TestP75V0503TraceExportContract` 与
  `TestP75ParWinAndroidContractBench` 同时保持通过。
- 版本保持 `0.4.0`、Android `versionCode=7`；W7/A9/A10 仍为
  `BLOCKED`/`NOT RUN`/`BLOCKED`；只推 `p76-v05-04-trace-export-golden`，
  不直接修改或推送 `main`。
