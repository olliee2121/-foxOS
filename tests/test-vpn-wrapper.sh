#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
mkdir -p "$TMP/bin"
cat > "$TMP/bin/nmcli" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
if [[ "$1" == general && "$2" == status ]]; then exit 0; fi
printf '%s\n' "$@" >> "$NMCLI_LOG"
MOCK
chmod +x "$TMP/bin/nmcli"
export PATH="$TMP/bin:$PATH" NMCLI_LOG="$TMP/nmcli.log"
cat > "$TMP/proton-sample.conf" <<'WG'
[Interface]
PrivateKey = test-key-placeholder
Address = 10.2.0.2/32
[Peer]
PublicKey = public-key-placeholder
Endpoint = example.invalid:51820
AllowedIPs = 0.0.0.0/0
WG
bash "$ROOT/apps/vpn/ofx-vpn" import "$TMP/proton-sample.conf"
grep -Fxq 'connection' "$NMCLI_LOG"
grep -Fxq 'import' "$NMCLI_LOG"
grep -Fxq 'wireguard' "$NMCLI_LOG"
cat > "$TMP/sample.ovpn" <<'OVPN'
client
remote vpn.example.invalid 1194
proto udp
OVPN
bash "$ROOT/apps/vpn/ofx-vpn" import "$TMP/sample.ovpn"
grep -Fxq 'openvpn' "$NMCLI_LOG"
if bash "$ROOT/apps/vpn/ofx-vpn" import "$TMP/not-a-profile.txt" >/dev/null 2>&1; then
  echo 'FAIL: unsupported profile type accepted.' >&2
  exit 1
fi
echo 'PASS: VPN wrapper routes WireGuard/OpenVPN imports and rejects unsupported files.'
