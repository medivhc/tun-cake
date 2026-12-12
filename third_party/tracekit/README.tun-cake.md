# Pinned tracekit copy

This directory is a source copy of [`medivhc/tracekit`](https://github.com/medivhc/tracekit)
at **v0.3.0**, limited to the library package so the branch builds without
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
every vendored `.go` file (including `internal/tkwire`) byte-for-byte with the
pinned upstream ref. It uses the `v0.3.0` tag when it exists and otherwise falls
back to the commit in `UPSTREAM`; v0.3.0 was synced from `main` before the tag
was published.

Once tracekit publishes a newer tagged module, either re-run the sync script
with the new version or delete this directory and the replace directive, then
`go get medivhc/tracekit@<version>`.
