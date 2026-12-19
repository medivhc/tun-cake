# Pinned tracekit copy

This directory is a source copy of [`medivhc/tracekit`](https://github.com/medivhc/tracekit)
at **v0.5.0**, limited to the Go library package so the branch builds without
network access. The exact upstream baseline is recorded in `VERSION` (semantic
version) and `UPSTREAM` (the upstream commit that was copied).

`go.mod` consumes it through:

```
require medivhc/tracekit v0.0.0-00010101000000-000000000000
replace medivhc/tracekit => ./third_party/tracekit
```

`tests/contract/tracekit_vendored_version_test.go` asserts that
`tracekit.Version` equals `third_party/tracekit/VERSION`, that `go.mod` keeps the
local replace, and that this README names the same version. When a tracekit
checkout is available, `scripts/check-vendored-tracekit.sh` additionally compares
every vendored `.go` file byte-for-byte with the pinned upstream ref. It uses the
`v0.5.0` tag when it exists and otherwise falls back to the commit in `UPSTREAM`.

The vendored snapshot includes the root package (`query.go`, `scan.go`,
`ring.go`, `sink.go`, `backend.go`, `encode.go`, `export.go`, `index.go`,
`types.go`, `span.go`, `version.go`) plus the internal helpers required to
build it: `internal/tkwire`, `internal/tktext`, and `internal/agg`. It does
not include `cmd/tracekit`, the Go/Python SDKs, bridge, or documentation site
sources.

Once tracekit publishes a newer tagged module, either re-run the sync script
with the new version or delete this directory and the replace directive, then
`go get medivhc/tracekit@<version>`.
