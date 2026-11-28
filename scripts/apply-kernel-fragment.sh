#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
KERNEL="${1:-}"
if [[ -z "$KERNEL" || ! -d "$KERNEL" ]]; then
  echo 'Usage: bash scripts/apply-kernel-fragment.sh /path/to/linux-source' >&2
  exit 2
fi
KERNEL="$(cd "$KERNEL" && pwd)"
[[ -x "$KERNEL/scripts/kconfig/merge_config.sh" ]] || { echo 'Kernel source lacks scripts/kconfig/merge_config.sh.' >&2; exit 2; }
[[ -f "$KERNEL/.config" ]] || { echo 'Create a baseline .config first (for example with make defconfig).' >&2; exit 2; }
command -v make >/dev/null 2>&1 || { echo 'make is required.' >&2; exit 2; }
KCONFIG_CONFIG="$KERNEL/.config" bash "$KERNEL/scripts/kconfig/merge_config.sh" -m -O "$KERNEL" \
  "$KERNEL/.config" "$ROOT/config/kernel/olfoxos-desktop.fragment"
make -C "$KERNEL" olddefconfig
bash "$ROOT/scripts/check-kernel-config.sh" "$KERNEL/.config"
echo 'Kernel fragment merged and checked. No kernel compilation or installation was performed.'
