# Release notes

Human-readable notes for each tagged tun-cake release. The authoritative
change list is [CHANGELOG.md](../../CHANGELOG.md); packaging and clean-room
verification records are in [docs/RELEASE.md](../RELEASE.md).

| Version | Date | Type | Notes | Verification |
|---|---|---|---|---|
| [0.3.0](0.3.0.md) (draft) | 2026-12-13 | minor | P40/P41 platform smoke + install-smoke contracts, 0.3.0 prep and migration notes | [RELEASE.md §3.13](../RELEASE.md#313-p41-030-release-prep-and-install-smoke-contract-2026-12-13) |
| [0.2.2](0.2.2.md) (draft) | 2026-12-13 | patch | P38 platform smoke checklist, 0.2.2 prep and local re-run, tag rehearsal | [RELEASE.md §3.12](../RELEASE.md#312-p39-022-release-prep-and-tag-flow-rehearsal-2026-12-13) |
| [0.2.1](0.2.1.md) | 2026-12-13 | patch | Android reconnect, Windows smoke, P30 baseline, tracekit v0.3.0 | [RELEASE.md §3.9](../RELEASE.md#39-p32-021-patch-release-drill-2026-12-13) |

Add a new row and file when a version is cut. Keep the version string in the
file name and body identical to `cmd/tun-cake/main.go`; the release checklist
and `tests/contract` reject drift.
