#!/usr/bin/env bash
set -euo pipefail
usage() {
  cat <<'HELP'
olfoxOS power profile control

Usage:
  olfoxos-power get
  olfoxos-power set power-saver|balanced|performance

Uses power-profiles-daemon when installed. It does not kill services,
change CPU voltage, write firmware settings or modify kernel boot arguments.
HELP
}
[[ $# -ge 1 ]] || { usage >&2; exit 2; }
command_name="$1"; shift
command -v powerprofilesctl >/dev/null 2>&1 || { echo 'power-profiles-daemon is not available.' >&2; exit 127; }
case "$command_name" in
  get)
    [[ $# -eq 0 ]] || { usage >&2; exit 2; }
    exec powerprofilesctl get
    ;;
  set)
    [[ $# -eq 1 ]] || { usage >&2; exit 2; }
    case "$1" in power-saver|balanced|performance) ;; *) echo 'Invalid profile. Use power-saver, balanced or performance.' >&2; exit 2 ;; esac
    exec powerprofilesctl set "$1"
    ;;
  --help|-h) usage ;;
  *) usage >&2; exit 2 ;;
esac
