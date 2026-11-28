#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 2 ]]; then
  echo "usage: client-smoke.sh PATH_TO_OFOX_WIN PATH_TO_CLIENT_SMOKE" >&2
  exit 2
fi
server="$1"
client="$2"
tmp="$(mktemp -d)"
socket="$tmp/display.sock"
frame="$tmp/frame.ppm"
log="$tmp/server.log"
pid=""
cleanup() {
  if [[ -n "$pid" ]]; then
    kill "$pid" 2>/dev/null || true
    wait "$pid" 2>/dev/null || true
  fi
  rm -rf "$tmp"
}
trap cleanup EXIT INT TERM

OFOX_HEADLESS_PPM="$frame" "$server" --backend headless --socket "$socket" >"$log" 2>&1 &
pid=$!
for _ in $(seq 1 80); do
  [[ -S "$socket" ]] && break
  kill -0 "$pid" 2>/dev/null || { cat "$log" >&2; exit 1; }
  sleep 0.05
done
if [[ ! -S "$socket" ]]; then
  echo "ofox-win did not create its OFDP socket" >&2
  cat "$log" >&2
  exit 1
fi

OFOX_SOCKET="$socket" timeout 10s "$client"
for _ in $(seq 1 80); do
  [[ -s "$frame" ]] && break
  sleep 0.05
done
if [[ ! -s "$frame" ]]; then
  echo "headless compositor did not produce a frame" >&2
  cat "$log" >&2
  exit 1
fi
size="$(wc -c < "$frame")"
if (( size < 3000000 )); then
  echo "headless frame is unexpectedly small: ${size} bytes" >&2
  exit 1
fi
printf 'OFDP client/server smoke test passed; rendered frame: %s bytes.\n' "$size"
