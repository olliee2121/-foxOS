#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
release="$ROOT/.github/workflows/release-packages.yml"
validate="$ROOT/.github/workflows/validate.yml"
for workflow in "$release" "$validate"; do
  grep -Fq 'actions/checkout@v5' "$workflow"
  grep -Fq 'actions/setup-go@v6' "$workflow"
  grep -Fq 'cache: false' "$workflow"
done
grep -Fq 'actions/upload-artifact@v6' "$release"
grep -Fq 'actions/download-artifact@v7' "$release"
grep -Fq 'bash scripts/build-java-runtime.sh' "$release"
grep -Fq 'dist/java-runtime/**' "$release"
grep -Fq 'dist/web-agents/**' "$release"
grep -Fq 'dist/nas-agent/**' "$release"
grep -Fq 'bash scripts/build-web-agents.sh' "$ROOT/scripts/package-devkit.sh"
grep -Fq 'bash tests/test-web-control.sh' "$release"
grep -Fq 'bash scripts/build-web-agents.sh' "$validate"
grep -Fq 'bash tests/test-web-control.sh' "$validate"
grep -Fq 'bash scripts/package-devkit.sh' "$release"
grep -Fq 'bash ./scripts/build-go-tools.sh' "$ROOT/scripts/package-devkit.sh"
grep -Fq 'bash ./scripts/build-all-arches.sh' "$ROOT/scripts/package-devkit.sh"
grep -Fq 'bash ./scripts/build-go-tools.sh' "$ROOT/scripts/build-tools.sh"
if [[ -f "$ROOT/.github/workflows/build.yml" ]]; then
  echo 'FAIL: obsolete manual build workflow is still present.' >&2
  exit 1
fi
if grep -Eq '(^|[[:space:]])\./scripts/(build-go-tools|build-all-arches|validate|build-tools|stage-overlay)\.sh' "$ROOT/scripts/package-devkit.sh" "$ROOT/scripts/build-tools.sh" "$ROOT/scripts/build-image.sh"; then
  echo 'FAIL: direct execution of a nested shell script remains.' >&2
  exit 1
fi
if grep -Eq 'actions/(checkout@v4|setup-go@v5|upload-artifact@v4|download-artifact@v4)' "$release" "$validate"; then
  echo 'FAIL: Node 20-era workflow action reference remains.' >&2
  exit 1
fi
echo 'PASS: Node 24 actions, cache disabled, explicit Bash builds and VM/NAS website control checks.'
