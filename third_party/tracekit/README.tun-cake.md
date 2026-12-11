# Pinned tracekit copy

This directory is a source copy of [`medivhc/tracekit`](https://github.com/medivhc/tracekit)
at commit `440a926` (T-01 core + P1 query/tail extras), limited to the library
package so the branch builds without network access.

`go.mod` consumes it through:

```
require medivhc/tracekit v0.0.0-00010101000000-000000000000
replace medivhc/tracekit => ./third_party/tracekit
```

Once tracekit publishes a tagged module, delete this directory and the replace
directive, then `go get medivhc/tracekit@<version>`.
