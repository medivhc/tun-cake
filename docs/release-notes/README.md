# Release notes

Human-readable notes for each tagged tun-cake release. The authoritative
change list is [CHANGELOG.md](../../CHANGELOG.md); packaging and clean-room
verification records are in [docs/RELEASE.md](../RELEASE.md).

| Version | Date | Type | Notes | Verification |
|---|---|---|---|---|
| [0.4.0](0.4.0.md) | 2026-12-13 | minor | P42–P56 platform smoke, Windows/Android acceptance records, 0.4.0 release finalize | [RELEASE.md §3.18](../RELEASE.md#318-p57-040-release-candidate-finalize-2026-12-13) |
| [0.3.0](0.3.0.md) (draft) | 2026-12-13 | minor | P40/P41 platform smoke + install-smoke contracts, 0.3.0 prep and migration notes | [RELEASE.md §3.13](../RELEASE.md#313-p41-030-release-prep-and-install-smoke-contract-2026-12-13) |
| [0.2.2](0.2.2.md) (draft) | 2026-12-13 | patch | P38 platform smoke checklist, 0.2.2 prep and local re-run, tag rehearsal | [RELEASE.md §3.12](../RELEASE.md#312-p39-022-release-prep-and-tag-flow-rehearsal-2026-12-13) |
| [0.2.1](0.2.1.md) | 2026-12-13 | patch | Android reconnect, Windows smoke, P30 baseline, tracekit v0.3.0 | [RELEASE.md §3.9](../RELEASE.md#39-p32-021-patch-release-drill-2026-12-13) |

> 当前代码版本仍是 **0.4.0**。0.4.0 已在 `p57-rc-finalize` 完成版本对齐、
> CHANGELOG 和 release notes，并在 `p58-release-040` 完成正式发布核对
> （源码/CHANGELOG/产物三处一致、Windows 冒烟复跑）；W7（Windows 真实
> Wintun）、A9（Android 性能/Doze）、A10（Android arm64 真机）仍为
> `BLOCKED`/`NOT RUN`/`BLOCKED`，因此 0.4.0 是**构建机与模拟器可交付**的
> release candidate，不是目标平台 GA。tag 与发布后回填仍由
> [release-checklist.md](../release-checklist.md) 的 Gate 6/7 控制。
>
> 深化-11 在 `origin/main` `cd1cf6e` 上复跑 Windows/Android 冒烟与 TUN
> 数据面（`e2e-tun` acceptance + quick soak），0.4.0 的文件内容与版本不变；
> 复跑证据见 [`docs/acceptance/deepen-11-platform-release.md`](../acceptance/deepen-11-platform-release.md)。

Add a new row and file when a version is cut. Keep the version string in the
file name and body identical to `cmd/tun-cake/main.go`; the release checklist
and `tests/contract` reject drift.
