#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
command -v go >/dev/null 2>&1 || { echo "Go 1.23+ is required" >&2; exit 2; }
cd "$ROOT"
mkdir -p dist
printf '== tests ==\n'
go test ./...
printf '== static analysis ==\n'
go vet ./...
printf '== build ==\n'
CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o dist/olfox-ai ./cmd/olfox-ai
printf 'Built %s\n' "$ROOT/dist/olfox-ai"
