#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
[[ "${EUID:-$(id -u)}" -eq 0 ]] || { echo 'Run with sudo: sudo bash scripts/install-java-runtime.sh' >&2; exit 2; }
SOURCE="$ROOT/dist/java-runtime"
[[ -x "$SOURCE/bin/java" ]] || { echo 'Build the compact runtime first: bash scripts/build-java-runtime.sh' >&2; exit 2; }
DEST=/usr/lib/olfoxos/java-runtime
install -d -m 0755 /usr/lib/olfoxos
NEXT="${DEST}.new"
PREVIOUS="${DEST}.old"
rm -rf "$NEXT" "$PREVIOUS"
cp -a "$SOURCE" "$NEXT"
if [[ -d "$DEST" ]]; then mv "$DEST" "$PREVIOUS"; fi
if mv "$NEXT" "$DEST"; then
  rm -rf "$PREVIOUS"
else
  [[ ! -d "$PREVIOUS" ]] || mv "$PREVIOUS" "$DEST"
  exit 1
fi
echo 'Installed compact Java runtime at /usr/lib/olfoxos/java-runtime.'
