#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat <<'HELP'
olfoxOS health check (read-only)

Usage:
  olfoxos-healthcheck [--text | --json] [--strict]

Reports kernel, memory, root filesystem capacity, NetworkManager state,
active VPN count, failed systemd units, Secure Boot and TPM availability.
It deliberately omits serial numbers, MAC addresses, SSIDs and device IDs.
--strict returns 1 when the root filesystem is >=95% full or a systemd unit
is failed. The command never repairs disks or changes system settings.
HELP
}

format=text
strict=0
while (($#)); do
  case "$1" in
    --help|-h) usage; exit 0 ;;
    --text) format=text; shift ;;
    --json) format=json; shift ;;
    --strict) strict=1; shift ;;
    *) echo "Unknown option: $1" >&2; usage >&2; exit 2 ;;
  esac
done

kernel="$(uname -r 2>/dev/null || echo unknown)"
architecture="$(uname -m 2>/dev/null || echo unknown)"
uptime_seconds="unknown"
if [[ -r /proc/uptime ]]; then uptime_seconds="$(awk '{printf "%d", $1}' /proc/uptime)"; fi
root_used_percent="unknown"
root_available_kib="unknown"
if command -v df >/dev/null 2>&1; then
  read -r root_used_percent root_available_kib < <(df -Pk / | awk 'NR==2 {gsub(/%/, "", $5); print $5, $4}')
fi
memory_available_kib="unknown"
if [[ -r /proc/meminfo ]]; then memory_available_kib="$(awk '/^MemAvailable:/ {print $2; exit}' /proc/meminfo)"; fi
failed_units=0
if command -v systemctl >/dev/null 2>&1; then
  failed_units="$(systemctl --failed --no-legend --plain 2>/dev/null | awk 'NF {n++} END {print n+0}' || true)"
fi
network_state=unavailable
vpn_count=0
if command -v nmcli >/dev/null 2>&1; then
  network_state="$(nmcli -t -f CONNECTIVITY general 2>/dev/null | head -n1 || true)"
  [[ -n "$network_state" ]] || network_state=unknown
  vpn_count="$(nmcli -t -f TYPE connection show --active 2>/dev/null | grep -Eic '(^|:)(wireguard|vpn)$' || true)"
  [[ "$vpn_count" =~ ^[0-9]+$ ]] || vpn_count=0
fi
secure_boot=unknown
if command -v mokutil >/dev/null 2>&1; then
  sb="$(mokutil --sb-state 2>/dev/null || true)"
  case "$sb" in *enabled*) secure_boot=enabled ;; *disabled*) secure_boot=disabled ;; esac
fi
tpm=unavailable
[[ -c /dev/tpmrm0 || -c /dev/tpm0 ]] && tpm=available
root_warning=0
failed_warning=0
[[ "$root_used_percent" =~ ^[0-9]+$ ]] && (( root_used_percent >= 95 )) && root_warning=1
[[ "$failed_units" =~ ^[0-9]+$ ]] && (( failed_units > 0 )) && failed_warning=1

if [[ "$format" == json ]]; then
  command -v jq >/dev/null 2>&1 || { echo '--json requires jq.' >&2; exit 2; }
  jq -n \
    --arg kernel "$kernel" \
    --arg architecture "$architecture" \
    --arg uptime_seconds "$uptime_seconds" \
    --arg root_used_percent "$root_used_percent" \
    --arg root_available_kib "$root_available_kib" \
    --arg memory_available_kib "$memory_available_kib" \
    --arg failed_units "$failed_units" \
    --arg network_state "$network_state" \
    --arg vpn_count "$vpn_count" \
    --arg secure_boot "$secure_boot" \
    --arg tpm "$tpm" \
    --argjson root_warning "$root_warning" \
    --argjson failed_warning "$failed_warning" \
    '{schema_version:1, kernel:$kernel, architecture:$architecture,
      uptime_seconds:($uptime_seconds|tonumber?), root_filesystem:{used_percent:($root_used_percent|tonumber?),available_kib:($root_available_kib|tonumber?)},
      memory_available_kib:($memory_available_kib|tonumber?), failed_systemd_units:($failed_units|tonumber?),
      network_manager_connectivity:$network_state, active_vpn_connections:($vpn_count|tonumber?),
      secure_boot:$secure_boot,tpm:$tpm,warnings:{root_filesystem_near_full:($root_warning==1),failed_units:($failed_warning==1)}}'
else
  printf 'olfoxOS health check (read-only)\n'
  printf 'Kernel: %s (%s)\nUptime: %s seconds\n' "$kernel" "$architecture" "$uptime_seconds"
  printf 'Root filesystem: %s%% used, %s KiB available\n' "$root_used_percent" "$root_available_kib"
  printf 'Memory available: %s KiB\n' "$memory_available_kib"
  printf 'Failed systemd units: %s\n' "$failed_units"
  printf 'NetworkManager connectivity: %s\nActive VPN connections: %s\n' "$network_state" "$vpn_count"
  printf 'Secure Boot: %s\nTPM device: %s\n' "$secure_boot" "$tpm"
  ((root_warning == 0)) || echo 'WARNING: root filesystem is at least 95% full.'
  ((failed_warning == 0)) || echo 'WARNING: one or more systemd units are failed.'
fi
if (( strict && (root_warning || failed_warning) )); then exit 1; fi
