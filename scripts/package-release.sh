#!/usr/bin/env bash
set -euo pipefail
# Backward-compatible entry point. package-devkit.sh is the canonical builder.
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
exec "$ROOT/scripts/package-devkit.sh" "$@"
