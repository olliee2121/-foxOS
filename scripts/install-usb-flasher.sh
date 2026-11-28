#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
[[ "${EUID:-$(id -u)}" -eq 0 ]] || { echo 'Run with sudo: sudo bash scripts/install-usb-flasher.sh' >&2; exit 2; }
OUT="$ROOT/dist/usb-flasher"
[[ -s "$OUT/olfoxos-usb-flasher.jar" && -x "$OUT/native/linux/ofx-flash" ]] || {
  echo 'Build the Linux bundle first: bash scripts/build-usb-flasher.sh' >&2; exit 2;
}
bash "$ROOT/scripts/install-java-runtime.sh"
install -d -m 0755 /usr/share/olfoxos/usb-flasher /usr/libexec/olfoxos /usr/bin /usr/share/applications
install -m 0644 "$OUT/olfoxos-usb-flasher.jar" /usr/share/olfoxos/usb-flasher/olfoxos-usb-flasher.jar
install -m 0755 "$OUT/native/linux/ofx-flash" /usr/libexec/olfoxos/ofx-flash
install -m 0755 "$ROOT/config/bin/olfoxos-usb-flasher" /usr/bin/olfoxos-usb-flasher
install -m 0644 "$ROOT/config/applications/olfoxos-usb-flasher.desktop" /usr/share/applications/olfoxos-usb-flasher.desktop
echo 'Installed olfoxOS USB Flasher. Flashing still requires a removable target and two confirmations.'
