#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
bash "$ROOT/scripts/check-kernel-config.sh" "$ROOT/tests/fixtures-kernel-config/valid.config"
bash "$ROOT/scripts/check-kernel-config.sh" "$ROOT/config/kernel/olfoxos-desktop.fragment"
grep -Fxq "CONFIG_MOUSE_PS2_SYNAPTICS=m" "$ROOT/config/kernel/olfoxos-desktop.fragment"
grep -Fxq "CONFIG_RMI4_CORE=m" "$ROOT/config/kernel/olfoxos-desktop.fragment"
grep -Fxq "CONFIG_IWLWIFI=m" "$ROOT/config/kernel/olfoxos-desktop.fragment"
BAD="$(mktemp)"
trap 'rm -f "$BAD"' EXIT
grep -v '^CONFIG_WIREGUARD=' "$ROOT/tests/fixtures-kernel-config/valid.config" > "$BAD"
if bash "$ROOT/scripts/check-kernel-config.sh" "$BAD" >/dev/null 2>&1; then
  echo 'FAIL: missing WireGuard kernel feature was accepted.' >&2
  exit 1
fi
echo 'PASS: kernel baseline checker accepts valid and rejects incomplete configs.'
