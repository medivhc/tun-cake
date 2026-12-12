#!/usr/bin/env bash
# Compare third_party/tracekit with the upstream ref recorded in VERSION/UPSTREAM.
#
# Usage:
#   scripts/check-vendored-tracekit.sh [TRACEKIT_SRC]
#
# TRACEKIT_SRC defaults to $TRACEKIT_SRC, then ../tracekit (a sibling checkout).
# The script prefers the release tag v<VERSION>; when that tag is not published
# yet it falls back to the upstream commit recorded in UPSTREAM. It compares
# every vendored .go file byte-for-byte with that ref and checks that no library
# file from the pinned ref is missing. It is intentionally read-only.
set -euo pipefail

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
vendor="$root/third_party/tracekit"
pin_file="$vendor/VERSION"
upstream_file="$vendor/UPSTREAM"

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

ref=""
label=""
if git -C "$src" rev-parse -q --verify "refs/tags/$tag" >/dev/null; then
  ref="refs/tags/$tag"
  label="$tag"
elif [[ -f "$upstream_file" ]]; then
  commit=$(tr -d '[:space:]' < "$upstream_file")
  if [[ ! "$commit" =~ ^[0-9a-f]{40,64}$ ]]; then
    echo "$upstream_file = '$commit', want a commit hash" >&2
    exit 1
  fi
  if ! git -C "$src" cat-file -e "$commit^{commit}" 2>/dev/null; then
    echo "$src has no commit $commit (from $upstream_file)" >&2
    exit 1
  fi
  ref="$commit"
  label="$commit (from UPSTREAM; $tag is not published)"
else
  echo "$src has no tag $tag and $upstream_file is missing" >&2
  exit 1
fi

failed=0
shopt -s nullglob
while IFS= read -r -d '' path; do
  rel=${path#"$vendor/"}
  if [[ "$rel" == *_test.go ]]; then
    continue
  fi
  if ! git -C "$src" cat-file -e "$ref:$rel" 2>/dev/null; then
    echo "MISMATCH: $rel is vendored but absent from $label" >&2
    failed=1
    continue
  fi
  if ! diff -q <(git -C "$src" show "$ref:$rel") "$path" >/dev/null; then
    echo "MISMATCH: third_party/tracekit/$rel differs from $label" >&2
    failed=1
  fi
done < <(find "$vendor" -type f -name '*.go' -print0 | sort -z)

# The root package and internal/tkwire are vendored in full; catch a new
# upstream file that was not copied into the library-only snapshot.
while IFS= read -r rel; do
  if [[ ! -f "$vendor/$rel" ]]; then
    echo "MISSING: $rel is in $label but not vendored" >&2
    failed=1
  fi
done < <(git -C "$src" ls-tree -r --name-only "$ref" -- '*.go' \
  | grep -v '_test.go$' \
  | grep -E '^[^/]+\.go$|^internal/tkwire/[^/]+\.go$')

if [[ "$failed" -ne 0 ]]; then
  exit 1
fi
echo "OK: third_party/tracekit matches tracekit $label"
