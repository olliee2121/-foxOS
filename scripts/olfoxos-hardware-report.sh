#!/usr/bin/env bash
set -euo pipefail
OUT="${1:-olfoxos-hardware-report.txt}"
mkdir -p "$(dirname "$OUT")" 2>/dev/null || true
{
  echo 'olfoxOS hardware and driver diagnostic report'
  date -Is 2>/dev/null || date
  echo
  echo '== System =='
  uname -a
  if [[ -r /etc/os-release ]]; then cat /etc/os-release; fi
  echo
  echo '== PCI devices and bound drivers =='
  if command -v lspci >/dev/null 2>&1; then lspci -nnk; else echo 'lspci not installed'; fi
  echo
  echo '== USB topology =='
  if command -v lsusb >/dev/null 2>&1; then lsusb -t; else echo 'lsusb not installed'; fi
  echo
  echo '== Block devices =='
  lsblk -e7 -o NAME,PATH,SIZE,TYPE,TRAN,RM,RO,FSTYPE,MOUNTPOINTS,MODEL 2>&1 || true
  echo
  echo '== Network links =='
  ip -brief link 2>&1 || true
  echo
  echo '== Wireless and rfkill =='
  if command -v rfkill >/dev/null 2>&1; then rfkill list; else echo 'rfkill not installed'; fi
  echo
  echo '== Graphics devices =='
  for card in /sys/class/drm/card[0-9]*; do
    [[ -e "$card" ]] || continue
    echo "$card -> $(readlink -f "$card/device/driver" 2>/dev/null || echo 'no driver link')"
  done
  echo
  echo '== Loaded hardware modules =='
  lsmod 2>&1 | head -n 120 || true
  echo
  echo '== Firmware failures from current boot =='
  if command -v journalctl >/dev/null 2>&1; then
    journalctl -k -b --no-pager 2>/dev/null | grep -iE 'firmware: failed|failed to load.*firmware|direct firmware load' | tail -n 120 || true
  fi
  echo
  echo 'This report may contain device models, serial numbers, network names and paths.'
  echo 'Review and redact it before sharing publicly.'
} > "$OUT"
echo "Wrote report: $OUT"
