#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
VERSION="1.2.0"
command -v go >/dev/null 2>&1 || { echo "Go 1.23+ is required" >&2; exit 2; }
command -v tar >/dev/null 2>&1 || { echo "tar is required" >&2; exit 2; }
command -v zip >/dev/null 2>&1 || { echo "zip is required" >&2; exit 2; }
command -v sha256sum >/dev/null 2>&1 || { echo "sha256sum is required" >&2; exit 2; }
cd "$ROOT"
./scripts/validate.sh
./scripts/build-all-arches.sh
mkdir -p dist website/downloads
CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o dist/olfox-ai ./cmd/olfox-ai
CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o dist/olfox-mcp-echo ./cmd/olfox-mcp-echo
CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o dist/olfox-mcp-notes ./cmd/olfox-mcp-notes

SOURCE_ITEMS=(README.md RELEASE-NOTES.md LICENSE go.mod cmd config docs editions examples internal packaging scripts website)
# The development kit includes prebuilt command-line tools for three architectures.
tar -czf "dist/olfoxOS-${VERSION}-development-kit.tar.gz" \
  --exclude='website/downloads/*' "${SOURCE_ITEMS[@]}" dist/bin dist/olfox-ai dist/olfox-mcp-echo dist/olfox-mcp-notes
# The source archive is source-only; generated binaries are not included.
rm -f "dist/olfoxOS-${VERSION}-source.zip"
zip -qr "dist/olfoxOS-${VERSION}-source.zip" "${SOURCE_ITEMS[@]}" \
  -x 'website/downloads/*' '*/.DS_Store'
# O-foxOS intentionally ships source and derivative metadata only, not a consumer ISO or compiled binaries.
tar -czf "dist/O-foxOS-${VERSION}-source-kit.tar.gz" \
  --exclude='website/downloads/*' "${SOURCE_ITEMS[@]}"
# Offline docs include both authoritative Markdown and corresponding multi-page docs-site content.
rm -f "dist/olfoxOS-${VERSION}-documentation.zip"
zip -qr "dist/olfoxOS-${VERSION}-documentation.zip" README.md LICENSE docs website/docs
# Compact binary archive for people who only need the helper executables.
tar -czf "dist/olfoxOS-${VERSION}-tools-linux-all-architectures.tar.gz" dist/bin

cp "dist/olfoxOS-${VERSION}-development-kit.tar.gz" website/downloads/
cp "dist/olfoxOS-${VERSION}-source.zip" website/downloads/
cp "dist/O-foxOS-${VERSION}-source-kit.tar.gz" website/downloads/
cp "dist/olfoxOS-${VERSION}-documentation.zip" website/downloads/
cp "dist/olfoxOS-${VERSION}-tools-linux-all-architectures.tar.gz" website/downloads/
# Put checksums for the primary downloads inside the deployable website bundle.
(
  cd dist
  sha256sum \
    "olfoxOS-${VERSION}-development-kit.tar.gz" \
    "olfoxOS-${VERSION}-source.zip" \
    "O-foxOS-${VERSION}-source-kit.tar.gz" \
    "olfoxOS-${VERSION}-documentation.zip" \
    "olfoxOS-${VERSION}-tools-linux-all-architectures.tar.gz" > "olfoxOS-${VERSION}-website-downloads-SHA256SUMS.txt"
)
cp "dist/olfoxOS-${VERSION}-website-downloads-SHA256SUMS.txt" website/downloads/"olfoxOS-${VERSION}-SHA256SUMS.txt"
# Static-site bundle includes package assets and the multi-page website, but not itself.
rm -f "dist/olfoxOS-${VERSION}-website-deployment.zip" website/downloads/"olfoxOS-${VERSION}-website-deployment.zip"
zip -qr "dist/olfoxOS-${VERSION}-website-deployment.zip" website \
  -x "website/downloads/olfoxOS-${VERSION}-website-deployment.zip"
cp "dist/olfoxOS-${VERSION}-website-deployment.zip" website/downloads/

(
  cd dist
  sha256sum \
    "olfoxOS-${VERSION}-development-kit.tar.gz" \
    "olfoxOS-${VERSION}-source.zip" \
    "O-foxOS-${VERSION}-source-kit.tar.gz" \
    "olfoxOS-${VERSION}-documentation.zip" \
    "olfoxOS-${VERSION}-tools-linux-all-architectures.tar.gz" \
    "olfoxOS-${VERSION}-website-deployment.zip" \
    "olfoxOS-${VERSION}-website-downloads-SHA256SUMS.txt" \
    olfox-ai olfox-mcp-echo olfox-mcp-notes > "olfoxOS-${VERSION}-SHA256SUMS.txt"
)
cp "dist/olfoxOS-${VERSION}-SHA256SUMS.txt" website/downloads/

echo "olfoxOS ${VERSION} package build completed." 
echo "Artifacts: $ROOT/dist"
