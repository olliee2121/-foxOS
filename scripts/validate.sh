#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
command -v jq >/dev/null 2>&1 || { echo "Missing dependency: jq" >&2; exit 2; }
jq -e '.default_channel == "stable" and .promotion_order == ["unstable","experimental","dev","beta","stable"] and (.channels | has("stable") and has("unstable") and has("experimental") and has("dev") and has("beta")) and .deployment.signed_metadata_required == true and .deployment.preserve_user_data == true' config/update-channels.json >/dev/null
jq -e '.schema_version == 1 and (.themes | length >= 4) and (.themes | (map(.id) | unique | length) == length)' config/themes/catalog.json >/dev/null
jq -e '.schema_version == 1 and .local.endpoint == "http://127.0.0.1:11434" and .key_storage == "desktop-secret-service" and .plaintext_fallback == false' config/ai/providers.json >/dev/null
jq -e '.official_installer_iso == false and .distribution_mode == "source-only"' editions/o-foxos/edition.json >/dev/null
for f in README.md RELEASE-NOTES.md docs/AI-ASSISTANT.md docs/CLOUD-KEYS.md docs/MCP-INTEGRATION.md docs/AI-SECURITY.md docs/DEVELOPMENT-GUIDE.md docs/AI-ROADMAP.md docs/DAILY-DRIVER-READINESS.md docs/AI-OPERATIONS.md docs/MODEL-GUIDE.md docs/TROUBLESHOOTING.md docs/DESKTOP-INTEGRATION.md; do test -s "$f" || { echo "Missing documentation: $f" >&2; exit 1; }; done
for f in website/index.html website/downloads.html website/features/index.html website/docs/index.html website/docs/ai-operations.html website/docs/models.html website/docs/troubleshooting.html website/ai/index.html website/themes/index.html internal/server/web/ai.html internal/server/web/settings.html internal/server/web/mcp.html internal/server/web/about.html internal/server/web/models.html internal/server/web/privacy.html internal/server/web/help.html; do test -s "$f" || { echo "Missing UI page: $f" >&2; exit 1; }; done
grep -q 'data-theme="contrast"' website/themes/index.html
grep -q 'prefers-reduced-motion' website/themes/index.html
grep -q 'Ollama Cloud' internal/server/web/settings.html
grep -q 'Review and run' internal/server/web/app.js
grep -q 'X-Olfox-Request' internal/server/server.go
test -s cmd/olfox-mcp-notes/main.go
grep -q 'func (s \*Store) Create' internal/notes/store.go
grep -q 'create_note' cmd/olfox-mcp-notes/main.go
grep -q 'Included Notes tool' internal/server/web/mcp.html
grep -q 'async function initModels' internal/server/web/app.js
grep -q 'func initPrivacy' internal/server/web/app.js || grep -q 'async function initPrivacy' internal/server/web/app.js
grep -q 'Copy diagnostics' internal/server/web/help.html
grep -q 'olfoxOS-1.2.0-website-deployment.zip' website/downloads.html
grep -q 'olfoxOS-1.2.0-tools-linux-all-architectures.tar.gz' website/downloads.html
grep -q 'A self-contained ZIP cannot contain a copy of itself' website/DEPLOY.md
bash -n scripts/package-release.sh
grep -q 'currentProtocol = "2026-07-28"' internal/mcp/stdio.go
grep -q 'olfoxOS accepts loopback' internal/server/server.go || grep -q 'loopback connections only' internal/server/server.go
if command -v node >/dev/null 2>&1; then node --check internal/server/web/app.js; fi
bash -n scripts/install-ai-user.sh
bash -n scripts/build-ai.sh
bash -n scripts/build-all-arches.sh
go test ./...
go vet ./...
echo "olfoxOS 1.2.0 development foundation validation: PASS"
