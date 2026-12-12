# Pinned tracekit copy

This directory is a source copy of [`medivhc/tracekit`](https://github.com/medivhc/tracekit)
at tag **v0.2.0**, limited to the library package so the branch builds without
network access. The exact upstream baseline is recorded in `VERSION`.

`go.mod` consumes it through:

```
require medivhc/tracekit v0.0.0-00010101000000-000000000000
replace medivhc/tracekit => ./third_party/tracekit
```

`tests/contract/tracekit_vendored_version_test.go` asserts that
`tracekit.Version` equals `third_party/tracekit/VERSION`, that `go.mod` keeps the
local replace, and that this README names the same tag. When a tracekit checkout
is available, `scripts/check-vendored-tracekit.sh` additionally compares every
vendored `.go` file byte-for-byte with the pinned tag.

Once tracekit publishes a newer tagged module, either re-run the sync script
with the new tag or delete this directory and the replace directive, then
`go get medivhc/tracekit@<version>`.
