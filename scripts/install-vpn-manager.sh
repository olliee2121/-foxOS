#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
[[ "${EUID:-$(id -u)}" -eq 0 ]] || { echo 'Run with sudo: sudo bash scripts/install-vpn-manager.sh' >&2; exit 2; }
BUNDLE="$ROOT/dist/vpn-manager"
[[ -s "$BUNDLE/olfoxos-vpn-manager.jar" && -x "$BUNDLE/bin/ofx-vpn" ]] || {
  echo 'Build the bundle first: bash scripts/build-vpn-manager.sh' >&2; exit 2;
}
bash "$ROOT/scripts/install-java-runtime.sh"
install -d -m 0755 /usr/share/olfoxos/vpn-manager /usr/bin /usr/share/applications
install -m 0644 "$BUNDLE/olfoxos-vpn-manager.jar" /usr/share/olfoxos/vpn-manager/olfoxos-vpn-manager.jar
install -m 0755 "$BUNDLE/bin/ofx-vpn" /usr/bin/ofx-vpn
install -m 0755 "$ROOT/config/bin/olfoxos-vpn" /usr/bin/olfoxos-vpn
install -m 0644 "$ROOT/config/applications/olfoxos-vpn.desktop" /usr/share/applications/olfoxos-vpn.desktop
echo 'Installed olfoxOS VPN Manager. NetworkManager and the matching VPN plugin must be installed and active.'
