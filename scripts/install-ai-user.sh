#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
command -v go >/dev/null 2>&1 || { echo "Go 1.23+ is required" >&2; exit 2; }
command -v systemctl >/dev/null 2>&1 || { echo "systemd user services are required for this installer" >&2; exit 2; }
[[ "$(id -u)" -ne 0 ]] || { echo "Run this as your normal user, never root." >&2; exit 2; }
VERSION="${OLFOX_VERSION:-$(tr -d '\r\n' < "$ROOT/VERSION")}"
BIN="$HOME/.local/bin"
UNIT="$HOME/.config/systemd/user"
APPS="$HOME/.local/share/applications"
mkdir -p "$BIN" "$UNIT" "$APPS" "$HOME/.config/olfoxos/ai-assistant" "$HOME/.local/share/olfoxos"
cd "$ROOT"
CGO_ENABLED=0 go build -trimpath -buildvcs=false \
  -ldflags="-s -w -X github.com/olliee2121/olfoxos/internal/server.Version=${VERSION}" \
  -o "$BIN/olfox-ai" ./cmd/olfox-ai
install -m 0755 packaging/olfox-ai-open "$BIN/olfox-ai-open"
install -m 0644 packaging/systemd/user/olfox-ai.service "$UNIT/olfox-ai.service"
install -m 0644 packaging/applications/olfox-ai.desktop "$APPS/olfox-ai.desktop"
systemctl --user daemon-reload
printf 'Installed olfoxOS AI %s for the current user.\n' "$VERSION"
printf 'Start with: systemctl --user enable --now olfox-ai.service\nOpen with: olfox-ai-open\n'
