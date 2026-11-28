#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
VERSION="${OLFOX_VERSION:-$(tr -d '\r\n' < VERSION)}"
if [[ ! "$VERSION" =~ ^[0-9A-Za-z][0-9A-Za-z.+_-]{0,63}$ ]]; then
  echo "Invalid OLFOX_VERSION: $VERSION" >&2
  exit 2
fi
mkdir -p dist/web-agents dist/nas-agent
rm -f dist/web-agents/olfox-vm-agent
find dist -maxdepth 1 -type f \
  \( -name 'olfoxOS-*-web-control-agents.tar.gz' -o -name 'olfoxOS-*-WEB-CONTROL-SHA256SUMS.txt' \) \
  -delete
find dist/nas-agent -mindepth 1 -maxdepth 1 -exec rm -rf {} +

echo '== Test local VM and NAS web-control packages =='
go test ./internal/vm ./internal/nasagent
go vet ./internal/vm ./internal/nasagent

echo '== Build the local VM agent for this Linux host =='
host_arch="$(uname -m)"
case "$host_arch" in
  x86_64|amd64) host_arch=amd64 ;;
  aarch64|arm64) host_arch=arm64 ;;
  riscv64) host_arch=riscv64 ;;
  *) echo "Unsupported Linux host architecture: $host_arch" >&2; exit 2 ;;
esac
CGO_ENABLED=0 GOOS=linux GOARCH="$host_arch" go build -trimpath -buildvcs=false -ldflags='-s -w' -o dist/web-agents/olfox-vm-agent ./cmd/olfox-vm-agent

for arch in amd64 arm64 riscv64; do
  echo "== Build the rootless NAS agent for linux/$arch =="
  mkdir -p "dist/nas-agent/$arch"
  CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -buildvcs=false -ldflags='-s -w' \
    -o "dist/nas-agent/$arch/olfox-nas-agent" ./cmd/olfox-nas-agent
done

STAGE="$(mktemp -d)"
trap 'rm -rf "$STAGE"' EXIT
mkdir -p "$STAGE/vm-agent" "$STAGE/nas-agent" "$STAGE/website/vm" "$STAGE/website/nas" "$STAGE/docs"
cp dist/web-agents/olfox-vm-agent "$STAGE/vm-agent/"
cp -a dist/nas-agent/. "$STAGE/nas-agent/"
cp packaging/nas-agent/README.md packaging/nas-agent/olfox-nas-agent.service "$STAGE/nas-agent/"
cp config/systemd/user/olfox-vm-agent.service "$STAGE/vm-agent/"
cp website/vm/index.html website/vm/app.js "$STAGE/website/vm/"
cp website/nas/index.html website/nas/app.js "$STAGE/website/nas/"
cp docs/WEB-CONTROL.md "$STAGE/docs/"
tar -czf "dist/olfoxOS-${VERSION}-web-control-agents.tar.gz" -C "$STAGE" .
(cd dist && sha256sum "olfoxOS-${VERSION}-web-control-agents.tar.gz" > "olfoxOS-${VERSION}-WEB-CONTROL-SHA256SUMS.txt")

echo 'Web control agents built:'
if command -v file >/dev/null 2>&1; then
  file dist/web-agents/olfox-vm-agent dist/nas-agent/*/olfox-nas-agent
else
  echo 'Agent binaries were built and packaged; install file(1) to inspect ELF headers.'
fi
