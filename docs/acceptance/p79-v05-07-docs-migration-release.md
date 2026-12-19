# P79 V05-07 文档、迁移、发布与 tracekit 重新固定验收记录（2026-12-19）

> 记录：`p79-v05-07-docs-migration-release` · 分支：`p79-next` · 基线：
> `origin/main` `2f58f0c`（V05-01…V05-06 合入后）· 版本：`0.5.0`
> （Android `versionCode=8`）
> 固定用例：`TestP79V0507DocsMigrationReleaseContract`
> (`tests/contract/p79_v05_07_docs_migration_release_contract_test.go`)
> 设计依据：[`docs/design/v05-m0.md`](../design/v05-m0.md) §5、
> [`docs/ROADMAP.md`](../ROADMAP.md) §3.1 V05-07、issue #15
> 关联：[V05-06 记录](p78-v05-06-performance-capacity.md)、
> [平台记录](p78-par-platform.md)、
> [可观测性手册](../manual/observability.md)、
> [迁移说明](../migration-0.5.0.md)、
> [0.5.0 发布说明](../release-notes/0.5.0.md)

P79 实现 v0.5 的 **V05-07 文档、迁移与发布**：在功能冻结后统一同步 trace
文档口径，切 0.5.0 的 release notes、迁移页与发布前清单，并把 vendored
tracekit 从预发布 `0.3.0` 库快照重新固定到上游 tag `v0.5.0`。本轮不修改
数据面分类/队列/整形/ACK 过滤/RTT、CLI 既有默认值、配置 schema、控制
socket、指标名、trace 事件词汇或 NDJSON/运行时 schema；新增 trace flag 与
`trace export` 子命令仍是 additive/opt-in。

**结论：README、`docs/manual/observability.md`、`docs/manual/troubleshooting.md`、
`docs/manual/cli.md`、manual 索引、`docs/PLATFORMS.md` 与
`docs/platform-install-smoke.md` 已统一到 0.5.0 口径；新增
`docs/release-notes/0.5.0.md` 与 `docs/migration-0.5.0.md` 并接入索引和发布
门禁；源码/mobile/Android 版本对齐 `0.5.0`（`versionCode=8`）；vendored
tracekit 与上游 `v0.5.0`
(`2b84863672e6506101ecdc40b175b30f8fccb9f3`) 一致，既有 V05-04 golden 与
V05-05 golden-runtime 输出不变。Linux 仍为 GA，Windows/Wintun 与 Android
VpnService 仍为 preview，W7/A9/A10 保持 `BLOCKED`/`NOT RUN`/`BLOCKED`，
不声明真机 GA。** 构建机单元/契约结果 PASS 不等于目标机 PASS。

## 1. 基线与范围

| 项 | 值 |
|---|---|
| `origin/main` | `2f58f0c`（V05-01…V05-06 已合入） |
| 分支 | `p79-next` |
| 设计基线 | M0 定稿 §5 V05-07 文档/迁移/发布/重新固定 vendored tracekit |
| 版本 | `0.5.0`（`0.4.0 → 0.5.0`）；Android `versionName=0.5.0`、`versionCode=8` |
| 文档改动 | `README.md`、`docs/manual/observability.md`、`docs/manual/troubleshooting.md`、`docs/manual/cli.md`、`docs/manual/README.md`、`docs/PLATFORMS.md`、`docs/platform-install-smoke.md`、`docs/install.md`；新增 `docs/release-notes/0.5.0.md`、`docs/migration-0.5.0.md` |
| 发布改动 | release-notes 索引、CHANGELOG `[0.5.0] - 2026-12-19`、0.5.0 发布前清单、RELEASE/ROADMAP/known-issues/验收与契约索引 |
| tracekit | `third_party/tracekit` 从预发布 `0.3.0` 快照重新固定到上游 `v0.5.0`（library-only） |
| 未触碰 | 数据面行为、CLI 既有默认值、配置 schema、控制 socket、指标名、事件词汇、NDJSON 与运行时 JSONL schema、目标机状态 |

> 编号修复：`2f58f0c` 的 P78 V05-06 squash 合入覆盖了 P78 Windows/Android
> 平台文档条目；本分支从干净提交 `079b1ef` 恢复 P78 平台记录到
> `docs/benchmarks.md` §32 / `RELEASE` §3.39 / `ROADMAP` §1.49，P78 V05-06
> 顺延为 §33 / §3.40 / §1.50，P79 使用 §3.41 / §1.51。恢复只涉及文档与
> 契约标题，不改变运行时、版本或平台状态。P80 恢复时曾把 V05-07 条目顺延为
> `RELEASE` §3.42 / `ROADMAP` §1.52；P81 在 `main` `131ce62` 统一 V05-08 与
> P80 平台 squash 的编号冲突后，V05-07 恢复为 `RELEASE` §3.41 / `ROADMAP`
> §1.51（P79 平台 §3.42 / §1.52，P80 V05-08 §3.43 / §1.53，P80 平台
> §3.44 / §1.54，P81 §3.45 / §1.55）。

## 2. 文档口径（V05-07）

统一后的 trace 叙事：

- **配置**：`-trace-capacity` 默认 `32768`（`0`=默认、`1…1048576`、向上取整到
  2 的幂）、`-trace-flush` 默认 `100ms`（`1ms…10s`，非零 `<1ms` 钳到
  `1ms` 并告警）；环境变量 `PLTN_TUNCAKE_TRACE_CAPACITY`/
  `PLTN_TUNCAKE_TRACE_FLUSH`，显式 CLI 优先。
- **可观测**：`status` 的 `trace` 对象与 `/metrics` 的 `tun_cake_trace_*`
  冻结自 `tracekit.Stats()`；`segment_files`/`segment_bytes` 是宿侧只读扫描。
- **导出**：`tun-cake trace export` 支持 `json-array`/`csv`/`logfmt`、
  事件/级别/时间/trace/span/KV 过滤、`--limit`/`--skip-bad`、`-o` 输入重叠
  保护与 `count/sum/avg/p95` 聚合；`--runtime FILE` 单独读取
  `tun-cake.runtime/v1` JSONL，按 `trace_id`/时间窗对齐，保留
  `counter_reset` 并标注 `sequence_gap`/`sequence_missing`。
- **容量/内存**：固定槽位 360 B（linux/amd64 实测），32768≈11.25 MiB、
  65536≈22.5 MiB、上限 `1<<20`≈360 MiB；`-trace-dir ""` 零磁盘且不启动
  后台 flush goroutine。
- **tracekit**：vendored 副本为 library-only，固定上游 tag `v0.5.0`；不含
  `cmd/tracekit`，查询 CLI 从上游构建；既有 V05-04/V05-05 golden 输出不变。

README、手册、CHANGELOG、release notes、migration 与 known-issues 对上述
字段/命令/版本使用同一套名称，避免两套口径。

## 3. 版本与发布

| 位置 | 0.5.0 值 |
|---|---|
| `cmd/tun-cake/main.go` | `var version = "0.5.0"` |
| `mobile/tuncake/tuncake.go` | `const Version = "0.5.0"` |
| `android/app/build.gradle.kts` | `versionName = "0.5.0"`、`versionCode = 8` |
| `CHANGELOG.md` | `## [0.5.0] - 2026-12-19` |
| `docs/RELEASE.md` | `Current release: **0.5.0**` |
| release-notes / migration | `docs/release-notes/0.5.0.md`、`docs/migration-0.5.0.md` |
| tag | `NOT RUN`（合入后按 Gate 6 执行） |

Android `versionCode` 从 7 升到 8，`adb install -r` 可原地升级；回滚到
0.4.0 需 `adb install -d`。0.5.0 的构建机产物与目标机安装/升级/回滚本轮
为 `NOT RUN`/`BLOCKED`，需在 clean release-cut 上重跑，不在本记录中声明
目标平台 GA。

## 4. tracekit 重新固定

| 项 | 值 |
|---|---|
| 上游 tag | `v0.5.0` |
| 上游 commit | `2b84863672e6506101ecdc40b175b30f8fccb9f3` |
| 形态 | library-only（无 `cmd/tracekit`） |
| `VERSION` / `UPSTREAM` | `0.5.0` / `2b8486…b9f3` |
| 漂移门禁 | `scripts/check-vendored-tracekit.sh` |
| golden | V05-04 `tests/contract/testdata/v05/golden/` 与 V05-05 `golden-runtime/` 输出不变 |

## 5. 验证

| 项 | 结果 |
|---|---|
| `gofmt -l .` | PASS |
| `go build ./...` | PASS |
| `go vet ./...` | PASS |
| `go test -count=1 ./...` | PASS |
| `go test ./tests/contract -count=1 -v` | PASS |
| `scripts/check-vendored-tracekit.sh` | PASS（`OK: third_party/tracekit matches tracekit v0.5.0`） |
| `scripts/verify-release-version.sh` | PASS（源码/CHANGELOG/release notes/checklist 对齐 `0.5.0`；产物项 SKIP） |
| V05-04 / V05-05 golden | PASS（输出不变） |
| W7 / A9 / A10 | **BLOCKED / NOT RUN / BLOCKED**（没有升级） |

> 具体命令输出以提交前最后一次本地运行为准；本记录由
> `TestP79V0507DocsMigrationReleaseContract` 固定结构与关键断言。
