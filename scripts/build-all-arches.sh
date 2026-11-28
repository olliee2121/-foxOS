#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
command -v go >/dev/null 2>&1 || { echo "Go 1.23+ is required" >&2; exit 2; }
cd "$ROOT"
VERSION="${OLFOX_VERSION:-$(tr -d '\r\n' < VERSION)}"
if [[ ! "$VERSION" =~ ^[0-9A-Za-z][0-9A-Za-z.+_-]{0,63}$ ]]; then
  echo "Invalid OLFOX_VERSION: $VERSION" >&2
  exit 2
fi
for pair in amd64:amd64 arm64:arm64 riscv64:riscv64; do
  arch="${pair%%:*}"
  target="${pair##*:}"
  out="$ROOT/dist/bin/$arch"
  mkdir -p "$out"
  echo "Building Linux $target tools for olfoxOS $VERSION…"
  CGO_ENABLED=0 GOOS=linux GOARCH="$target" go build -trimpath -buildvcs=false \
    -ldflags="-s -w -X github.com/olliee2121/olfoxos/internal/server.Version=${VERSION}" \
    -o "$out/olfox-ai" ./cmd/olfox-ai
  CGO_ENABLED=0 GOOS=linux GOARCH="$target" go build -trimpath -buildvcs=false -ldflags='-s -w' \
    -o "$out/olfox-mcp-echo" ./cmd/olfox-mcp-echo
  CGO_ENABLED=0 GOOS=linux GOARCH="$target" go build -trimpath -buildvcs=false -ldflags='-s -w' \
    -o "$out/olfox-mcp-notes" ./cmd/olfox-mcp-notes
  if command -v file >/dev/null 2>&1; then
    file "$out/olfox-ai" "$out/olfox-mcp-echo" "$out/olfox-mcp-notes"
  fi
done
