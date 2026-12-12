#!/usr/bin/env bash
# Compare third_party/tracekit with the tracekit tag recorded in VERSION.
#
# Usage:
#   scripts/check-vendored-tracekit.sh [TRACEKIT_SRC]
#
# TRACEKIT_SRC defaults to $TRACEKIT_SRC, then ../tracekit (a sibling checkout).
# The script verifies the pinned tag exists, then compares every vendored .go
# file byte-for-byte with that tag. It is intentionally read-only.
set -euo pipefail

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
vendor="$root/third_party/tracekit"
pin_file="$vendor/VERSION"

if [[ ! -f "$pin_file" ]]; then
  echo "missing $pin_file" >&2
  exit 1
fi
pin=$(tr -d '[:space:]' < "$pin_file")
if [[ ! "$pin" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "$pin_file = '$pin', want X.Y.Z" >&2
  exit 1
fi
tag="v$pin"

src=${1:-${TRACEKIT_SRC:-}}
if [[ -z "$src" ]]; then
  if [[ -d "$root/../tracekit/.git" ]]; then
    src="$root/../tracekit"
  else
    echo "SKIP: no tracekit checkout; set TRACEKIT_SRC to compare against $tag" >&2
    exit 0
  fi
fi
if ! git -C "$src" rev-parse --git-dir >/dev/null 2>&1; then
  echo "$src is not a git checkout" >&2
  exit 1
fi
if ! git -C "$src" rev-parse -q --verify "refs/tags/$tag" >/dev/null; then
  echo "$src has no tag $tag" >&2
  exit 1
fi

failed=0
shopt -s nullglob
for path in "$vendor"/*.go; do
  name=$(basename "$path")
  if [[ "$name" == *_test.go ]]; then
    continue
  fi
  if ! git -C "$src" cat-file -e "$tag:$name" 2>/dev/null; then
    echo "MISMATCH: $name is vendored but absent from $tag" >&2
    failed=1
    continue
  fi
  if ! diff -q <(git -C "$src" show "$tag:$name") "$path" >/dev/null; then
    echo "MISMATCH: third_party/tracekit/$name differs from $tag" >&2
    failed=1
  fi
done

if [[ "$failed" -ne 0 ]]; then
  exit 1
fi
echo "OK: third_party/tracekit matches tracekit $tag"
