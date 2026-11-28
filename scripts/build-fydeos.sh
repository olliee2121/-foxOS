#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
if command -v podman >/dev/null 2>&1; then ENGINE=podman
elif command -v docker >/dev/null 2>&1; then ENGINE=docker
else
  cat >&2 <<'MSG'
No Podman or Docker engine is available on this FydeOS host.
The project is not built directly against FydeOS packages. Use the GitHub Actions
workflow .github/workflows/build.yml or run this script on a Fedora 45 builder.
MSG
  exit 2
fi
"$ENGINE" build -f Containerfile.fedora -t olfoxos-builder:45 .
if [[ "$ENGINE" == podman ]]; then SELINUX=:Z; else SELINUX=; fi
"$ENGINE" run --rm --privileged -v "$ROOT:/src$SELINUX" -w /src olfoxos-builder:45 /src/scripts/build-image.sh
