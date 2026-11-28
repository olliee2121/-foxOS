#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
./scripts/build-go-tools.sh
if ! pkg-config --exists gtk4 gtk4-layer-shell-0; then
  echo '[error] GTK4 and gtk4-layer-shell development packages are required to build the olfoxOS shell.' >&2
  echo '        Install gtk4-devel and gtk4-layer-shell-devel in the Fedora 45 builder.' >&2
  exit 2
fi
echo '[build] olfox-shell (GTK4 + GTK4 Layer Shell)'
cmake -S apps/om-ui -B build/native-ui -G Ninja -DCMAKE_BUILD_TYPE=Release
cmake --build build/native-ui --parallel
install -D -m 0755 build/native-ui/olfox-shell dist/bin/olfox-shell
printf '\nTools built:\n'
find dist/bin -maxdepth 1 -type f -printf '  %f (%s bytes)\n' | sort
