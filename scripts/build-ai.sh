#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
command -v go >/dev/null 2>&1 || { echo "Go 1.23+ is required" >&2; exit 2; }
VERSION="${OLFOX_VERSION:-$(tr -d '\r\n' < VERSION)}"
mkdir -p dist
printf '== tests ==\n'
go test ./...
printf '== static analysis ==\n'
go vet ./...
printf '== build ==\n'
CGO_ENABLED=0 go build -trimpath -buildvcs=false \
  -ldflags="-s -w -X github.com/olliee2121/olfoxos/internal/server.Version=${VERSION}" \
  -o dist/olfox-ai ./cmd/olfox-ai
printf 'Built %s (%s)\n' "$ROOT/dist/olfox-ai" "$VERSION"
