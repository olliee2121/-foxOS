#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
if ! command -v kiwi-ng >/dev/null 2>&1; then
  echo 'kiwi-ng is required. Run this inside Containerfile.fedora or a Fedora 45 builder.' >&2; exit 2
fi
if [[ -f /etc/fedora-release ]] && ! grep -q '45' /etc/fedora-release; then
  echo 'This image recipe targets Fedora 45. Use the supplied container builder.' >&2; exit 2
fi
./scripts/validate.sh
./scripts/build-tools.sh
./scripts/stage-overlay.sh
mkdir -p dist/kiwi
kiwi-ng system build --description "$ROOT/build/kiwi" --target-dir "$ROOT/dist/kiwi"
ISO="$(find "$ROOT/dist/kiwi" -type f -iname '*.iso' -print -quit)"
if [[ -z "$ISO" ]]; then
  echo 'KIWI completed without producing an ISO at the expected target. Inspect dist/kiwi.' >&2; exit 3
fi
cp "$ISO" "$ROOT/dist/olfoxOS-1.0.0-x86_64-development.iso"
sha256sum "$ROOT/dist/olfoxOS-1.0.0-x86_64-development.iso" > "$ROOT/dist/olfoxOS-1.0.0-x86_64-development.iso.sha256"
echo "ISO created: $ROOT/dist/olfoxOS-1.0.0-x86_64-development.iso"
echo 'This is a development live/installer image. It is not proof of successful boot or installation.'
