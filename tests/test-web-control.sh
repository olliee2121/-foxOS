#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
command -v go >/dev/null 2>&1 || { echo 'Go is required for web-control tests.' >&2; exit 2; }
command -v node >/dev/null 2>&1 || { echo 'Node.js is required for browser-script syntax tests.' >&2; exit 2; }
node --check website/vm/app.js
node --check website/nas/app.js
go test -race ./internal/vm ./internal/nasagent
go vet ./internal/vm ./internal/nasagent
grep -Fq 'No NAS manager desktop app' docs/WEB-CONTROL.md
grep -Fq 'token stays in JS memory' docs/WEB-CONTROL.md
grep -Fq '127.0.0.1:9418' website/vm/index.html
grep -Fq 'NAS Control Centre' website/nas/index.html
grep -Fq 'Authorization' website/nas/app.js
grep -Fq 'type="file"' website/vm/index.html
grep -Fq 'olfox-nas-agent' packaging/nas-agent/README.md
if grep -E '(localStorage|sessionStorage)\.setItem\([^)]*(token|secret)' website/nas/app.js; then
  echo 'NAS pairing tokens must never be persisted in browser storage.' >&2
  exit 1
fi
if grep -R -i -E 'nas.*(manager|control).*\.desktop|olfoxos-nas.*\.desktop' config/applications; then
  echo 'NAS management must remain website-only; desktop launcher found.' >&2
  exit 1
fi
echo 'Website VM import and website-only NAS integration checks: PASS'
