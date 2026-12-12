#!/bin/sh
# bench-matrix.sh runs the deterministic benchmark matrix from one tree:
# unlimited engine, shaped engine, multi-client fairness, and an optional soak.
# It never opens a TUN device and is safe in CI.
#
# Usage:
#   scripts/bench-matrix.sh
#   BENCH_SOAK=300 BENCH_OUT=/tmp/tun-cake-bench scripts/bench-matrix.sh
#
# Environment:
#   GO          go binary (default: go)
#   BENCH_N     packets per engine/multiclient scenario (default: 300000)
#   BENCH_SOAK  soak seconds; 0 disables the long run (default: 0)
#   BENCH_OUT   output directory (default: <repo>/bench-results)
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$ROOT"

GO=${GO:-go}
N=${BENCH_N:-300000}
SOAK=${BENCH_SOAK:-0}
OUT=${BENCH_OUT:-"$ROOT/bench-results"}
mkdir -p "$OUT"

run() {
	name=$1
	shift
	printf '== %s\n' "$name"
	"$GO" run ./bench/cmd/tun-cake-bench -json "$@" >"$OUT/$name.json"
}

printf 'tree: %s\n' "$(git rev-parse --short HEAD 2>/dev/null || echo unknown)"
printf 'go:   %s\n' "$("$GO" version)"

run engine-unlimited \
	-mode engine -n "$N" -flows 100 -sizes 64,512,1500 \
	-interval 10us -rate 0

run engine-shaped \
	-mode engine -n "$N" -flows 100 -sizes 64,512,1500 \
	-interval 10us -rate 100000000 -target 5ms -limit 10240

run multiclient \
	-mode multiclient -n 90000 -clients 1,4,2 -sizes 512 \
	-interval 10us -rate 50000000 -target 90ms -limit 200000

run multiclient-drop \
	-mode multiclient -n 90000 -clients 1,4,2 -sizes 512 \
	-interval 10us -rate 10000000 -target 5ms -limit 10240 -ecn=false

if [ "$SOAK" -gt 0 ] 2>/dev/null; then
	run soak \
		-mode soak -duration "${SOAK}s" -flows 256 -sizes 64,512,1500 \
		-interval 100us -rate 0
fi

printf 'results: %s\n' "$OUT"
