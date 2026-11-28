#!/usr/bin/env bash
set -euo pipefail
helper="$1"
image="$2"
log="$(mktemp)"
trap 'rm -f "$log"' EXIT
if "$helper" --device /dev/null --image "$image" --confirm /dev/null --verify >"$log" 2>&1; then
  echo 'FAIL: helper accepted a character device.' >&2
  exit 1
fi
if ! grep -q 'not a whole block device' "$log"; then
  cat "$log" >&2
  echo 'FAIL: helper refused the target for an unexpected reason.' >&2
  exit 1
fi
echo 'PASS: helper rejected /dev/null before any write.'
