# Release notes

Human-readable notes for each tagged tun-cake release. The authoritative
change list is [CHANGELOG.md](../../CHANGELOG.md); packaging and clean-room
verification records are in [docs/RELEASE.md](../RELEASE.md).

| Version | Date | Type | Notes | Verification |
|---|---|---|---|---|
| [0.5.0](0.5.0.md) | 2026-12-19 | minor | V05-01…V05-07 trace cache/observability/export/runtime/capacity work packages, 0.5.0 docs/migration + tracekit v0.5.0 re-pin | [RELEASE.md §3.41](../RELEASE.md#341-p79-v05-07-docs-migration-release-and-tracekit-re-pin-2026-12-19) |
| [0.4.0](0.4.0.md) | 2026-12-13 | minor | P42–P56 platform smoke, Windows/Android acceptance records, 0.4.0 release finalize | [RELEASE.md §3.18](../RELEASE.md#318-p57-040-release-candidate-finalize-2026-12-13) |
| [0.3.0](0.3.0.md) (draft) | 2026-12-13 | minor | P40/P41 platform smoke + install-smoke contracts, 0.3.0 prep and migration notes | [RELEASE.md §3.13](../RELEASE.md#313-p41-030-release-prep-and-install-smoke-contract-2026-12-13) |
| [0.2.2](0.2.2.md) (draft) | 2026-12-13 | patch | P38 platform smoke checklist, 0.2.2 prep and local re-run, tag rehearsal | [RELEASE.md §3.12](../RELEASE.md#312-p39-022-release-prep-and-tag-flow-rehearsal-2026-12-13) |
| [0.2.1](0.2.1.md) | 2026-12-13 | patch | Android reconnect, Windows smoke, P30 baseline, tracekit v0.3.0 | [RELEASE.md §3.9](../RELEASE.md#39-p32-021-patch-release-drill-2026-12-13) |

> 当前代码版本仍是 **0.5.0**。0.5.0 完成 v0.5 的 V05-01…V05-07 trace 工作包：
> `-trace-capacity`/`-trace-flush` 缓存配置、`status.trace`/`tun_cake_trace_*`
> 可观测、只读 `trace export`（含 `--runtime` 运行时 JSONL 与 golden）、
> 性能/容量守卫，以及文档/迁移/发布收尾和 vendored tracekit 到上游
> `v0.5.0` 的重新固定。0.4.0 的配置 schema、CLI 默认值、控制 socket、
> 指标名和 trace 事件词汇保持兼容；新增 flag 与导出子命令均可选。
> Linux 为 GA；W7（Windows 真实 Wintun）、A9（Android 性能/Doze）、A10
> （Android arm64 真机）仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`，因此 0.5.0 是
> **平台预览**发布，不声明真机 GA。tag 与发布后回填仍由
> [release-checklist.md](../release-checklist.md) 的 Gate 6/7 控制。
>
> 0.4.0 的深化-11 与 P70 复跑记录仍保留在
> [`0.4.0.md`](0.4.0.md) 与
> [`docs/acceptance/deepen-11-platform-release.md`](../acceptance/deepen-11-platform-release.md)，
> 历史版本号不改写。

Add a new row and file when a version is cut. Keep the version string in the
file name and body identical to `cmd/tun-cake/main.go`; the release checklist
and `tests/contract` reject drift.
