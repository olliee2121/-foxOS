#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

host="${OLFOX_GOARCH:-$(uname -m)}"
case "$host" in
  x86_64|amd64) GOARCH=amd64; suffix=amd64 ;;
  aarch64|arm64) GOARCH=arm64; suffix=arm64 ;;
  riscv64) GOARCH=riscv64; suffix=riscv64 ;;
  *) echo "Unsupported target architecture: $host" >&2; exit 2 ;;
esac
out_dir="${OLFOX_GO_OUT_DIR:-dist/bin}"
mkdir -p "$out_dir"
export CGO_ENABLED=0 GOOS=linux GOARCH

# Output binary name -> source package directory. The old source directory
# names remain internal compatibility paths; the installed commands are Fox-branded.
declare -A source=(
  [ompk]=cmd/ompk
  [fox-calc]=cmd/om-calc
  [fox-doctor]=cmd/om-doctor
  [fox-firstboot]=cmd/om-firstboot
  [fox-layout]=cmd/om-layout
  [fox-capture]=cmd/om-capture
  [fox-updatectl]=cmd/om-updatectl
  [fox-recoveryctl]=cmd/om-recoveryctl
  [fox-greeter-bridge]=cmd/om-greeter-bridge
  [fox-vmctl]=cmd/om-vmctl
  [fox-backup]=cmd/fox-backup
  [fox-perms]=cmd/fox-perms
  [fox-store]=cmd/fox-store
  [fox-compat]=cmd/fox-compat
  [fox-feedback]=cmd/fox-feedback
  [fox-sync]=cmd/fox-sync
  [fox-appctl]=cmd/fox-appctl
)
for binary in "${!source[@]}"; do
  echo "[build] $binary (${GOOS}/${GOARCH})"
  go build -trimpath -buildvcs=false -ldflags='-s -w' -o "$out_dir/$binary" "./${source[$binary]}"
done
printf '\nBuilt %d Go utilities in %s for %s/%s.\n' "${#source[@]}" "$out_dir" "$GOOS" "$suffix"
