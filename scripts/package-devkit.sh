#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

VERSION="${OLFOX_VERSION:-$(tr -d '\r\n' < VERSION)}"
if [[ ! "$VERSION" =~ ^[0-9A-Za-z][0-9A-Za-z.+_-]{0,63}$ ]]; then
  echo "Invalid OLFOX_VERSION: $VERSION" >&2
  exit 2
fi
export OLFOX_VERSION="$VERSION"

for tool in go cmake c++ ninja tar gzip zip sha256sum python3; do
  command -v "$tool" >/dev/null 2>&1 || { echo "Missing required tool: $tool" >&2; exit 2; }
done

mkdir -p dist/bin dist/native build/package-devkit
rm -rf dist/bin/amd64 dist/bin/arm64 dist/bin/riscv64 dist/native/* build/package-devkit/*

printf '\n== Python metadata tests ==\n'
python3 -m unittest discover -s scripts/tests -v

printf '\n== Repository module consistency ==\n'
grep -Fxq 'module github.com/olliee2121/olfoxos' go.mod || { echo 'go.mod module path is not canonical' >&2; exit 2; }
if grep -R -n --include='*.go' 'olfoxos/ai-assistant/internal/' cmd internal; then
  echo 'Stale AI module import path detected.' >&2
  exit 2
fi

printf '\n== Go tests, race tests and static analysis ==\n'
go test ./...
go test -race ./...
go vet ./...

printf '\n== Shell syntax ==\n'
while IFS= read -r -d '' script; do bash -n "$script"; done < <(find scripts -type f -name '*.sh' -print0)

printf '\n== Build source-backed Go command suite for all target architectures ==\n'
for arch in amd64 arm64 riscv64; do
  OLFOX_GOARCH="$arch" OLFOX_GO_OUT_DIR="$ROOT/dist/bin/$arch" ./scripts/build-go-tools.sh
done
# This script builds the three AI/MCP commands for AMD64, ARM64 and RISC-V64.
./scripts/build-all-arches.sh
for arch in amd64 arm64 riscv64; do
  count="$(find "dist/bin/$arch" -maxdepth 1 -type f | wc -l | tr -d ' ')"
  if [[ "$count" -ne 20 ]]; then
    echo "Expected 20 Linux/$arch utilities, found $count." >&2
    exit 3
  fi
done

printf '\n== Refresh upstream kernel metadata (informational only) ==\n'
KERNEL_TRACKS="dist/olfoxOS-${VERSION}-KERNEL-TRACKS.json"
KERNEL_TRACKS_NAME=null
if python3 scripts/query-kernel-tracks.py --output "$KERNEL_TRACKS"; then
  KERNEL_TRACKS_NAME="\"$(basename "$KERNEL_TRACKS")\""
else
  rm -f "$KERNEL_TRACKS"
  echo '[warning] upstream kernel metadata unavailable; continuing without it.' >&2
fi

printf '\n== Build and test the native ofox-win display prototype ==\n'
cmake -S sdk -B build/package-devkit/sdk -G Ninja \
  -DCMAKE_BUILD_TYPE=Release -DOFOX_WITH_LIBDRM=OFF -DOFOX_BUILD_TESTS=ON
cmake --build build/package-devkit/sdk --parallel
ctest --test-dir build/package-devkit/sdk --output-on-failure --no-tests=error
install -D -m 0755 build/package-devkit/sdk/ofox-win dist/native/ofox-win
install -D -m 0644 build/package-devkit/sdk/libofox_ui_client.a dist/native/libofox_ui_client.a

# Only source-backed outputs are included. No committed snapshots from bin/ or
# old source archives are copied into a new release package.
SOURCE_PATHS=(
  README.md RELEASE-NOTES.md CHANGELOG.md DEVELOPMENT-KIT.md VERSION LICENSE
  go.mod .gitignore Containerfile.fedora Makefile
  .github apps assets build/kiwi cmd compat config docs editions examples
  internal packaging scripts sdk ui website
)
EXISTING_PATHS=()
for path in "${SOURCE_PATHS[@]}"; do
  [[ -e "$path" ]] && EXISTING_PATHS+=("$path")
done

SOURCE_TAR="dist/olfoxOS-${VERSION}-source.tar.gz"
SOURCE_ZIP="dist/olfoxOS-${VERSION}-source.zip"
OFOX_TAR="dist/O-foxOS-${VERSION}-source-kit.tar.gz"
TOOLS_TAR="dist/olfoxOS-${VERSION}-tools-linux-all-architectures.tar.gz"
SDK_TAR="dist/olfoxOS-${VERSION}-ofdp-sdk.tar.gz"
DOCS_ZIP="dist/olfoxOS-${VERSION}-documentation.zip"
WEB_ZIP="dist/olfoxOS-${VERSION}-website.zip"
DEVKIT_TAR="dist/olfoxOS-${VERSION}-development-kit.tar.gz"
MANIFEST="dist/olfoxOS-${VERSION}-BUILD-MANIFEST.json"
CHECKSUMS="dist/olfoxOS-${VERSION}-SHA256SUMS.txt"

rm -f "$SOURCE_TAR" "$SOURCE_ZIP" "$OFOX_TAR" "$TOOLS_TAR" \
  "$SDK_TAR" "$DOCS_ZIP" "$WEB_ZIP" "$DEVKIT_TAR" "$MANIFEST" "$CHECKSUMS"

tar -czf "$SOURCE_TAR" --exclude-vcs --exclude='website/downloads/*' \
  --exclude='*/.DS_Store' "${EXISTING_PATHS[@]}"
zip -qr "$SOURCE_ZIP" "${EXISTING_PATHS[@]}" \
  -x '*/.git/*' '*/.DS_Store' 'website/downloads/*'

# O-foxOS contains the shared source and derivative profile, not the consumer
# edition profile, compiled tools, installer ISO, or signing material.
OFOX_PATHS=()
for path in "${EXISTING_PATHS[@]}"; do
  [[ "$path" == "editions" ]] && continue
  OFOX_PATHS+=("$path")
done
[[ -d editions/o-foxos ]] && OFOX_PATHS+=(editions/o-foxos)
tar -czf "$OFOX_TAR" --exclude-vcs --exclude='website/downloads/*' \
  --exclude='*/.DS_Store' --exclude='editions/olfoxos' \
  --exclude='editions/olfoxos/*' "${OFOX_PATHS[@]}"

tar -czf "$TOOLS_TAR" -C dist bin
tar -czf "$SDK_TAR" --exclude-vcs --exclude='*/.DS_Store' sdk
zip -qr "$DOCS_ZIP" README.md RELEASE-NOTES.md DEVELOPMENT-KIT.md LICENSE docs \
  sdk/OFDP-PROTOCOL.md sdk/OFOX-WIN.md
zip -qr "$WEB_ZIP" website -x 'website/downloads/*' '*/.DS_Store'

GO_BINARY_COUNT="$(find dist/bin/amd64 dist/bin/arm64 dist/bin/riscv64 -maxdepth 1 -type f | wc -l | tr -d ' ')"
[[ "$GO_BINARY_COUNT" -eq 60 ]] || { echo "Expected 60 total Go binaries, found $GO_BINARY_COUNT." >&2; exit 3; }
NATIVE_ARCH="$(uname -m)"
cat > "$MANIFEST" <<MANIFEST_JSON
{
  "project": "olfoxOS",
  "version": "${VERSION}",
  "source_commit": "${GITHUB_SHA:-local}",
  "source_ref": "${GITHUB_REF_NAME:-local}",
  "go_tool_architectures": ["amd64", "arm64", "riscv64"],
  "go_tool_binaries_expected": ${GO_BINARY_COUNT},
  "native_compositor_target": "${NATIVE_ARCH}",
  "native_compositor_backend": "headless-build",
  "native_sdk_library": "libofox_ui_client.a",
  "upstream_kernel_tracks_report": ${KERNEL_TRACKS_NAME},
  "checks": ["go test", "go test -race", "go vet", "Python metadata unit tests", "shell syntax", "CMake build", "CTest", "OFDP client/server IPC smoke test"],
  "bootable_installer_iso_built": false,
  "recovery_image_built": false,
  "vm_disk_built": false,
  "server_image_built": false,
  "android_apk_built": false,
  "note": "Developer packages only; not a flashable operating-system image."
}
MANIFEST_JSON

STAGE="$(mktemp -d)"
trap 'rm -rf "$STAGE"' EXIT
cp -a "${EXISTING_PATHS[@]}" "$STAGE/"
mkdir -p "$STAGE/prebuilt-tools"
cp -a dist/bin "$STAGE/prebuilt-tools/"
cp -a dist/native "$STAGE/prebuilt-tools/"
# Do not include generated release archives from a previous build in the source snapshot.
rm -rf "$STAGE/website/downloads"
cp "$MANIFEST" "$STAGE/"
[[ ! -f "$KERNEL_TRACKS" ]] || cp "$KERNEL_TRACKS" "$STAGE/"
tar -czf "$DEVKIT_TAR" -C "$STAGE" .

CHECKSUM_FILES=(
  "$(basename "$SOURCE_TAR")"
  "$(basename "$SOURCE_ZIP")"
  "$(basename "$OFOX_TAR")"
  "$(basename "$TOOLS_TAR")"
  "$(basename "$SDK_TAR")"
  "$(basename "$DOCS_ZIP")"
  "$(basename "$WEB_ZIP")"
  "$(basename "$DEVKIT_TAR")"
  "$(basename "$MANIFEST")"
)
[[ ! -f "$KERNEL_TRACKS" ]] || CHECKSUM_FILES+=("$(basename "$KERNEL_TRACKS")")
(
  cd dist
  sha256sum "${CHECKSUM_FILES[@]}" > "$(basename "$CHECKSUMS")"
)

printf '\nBuild packages completed:\n'
find dist -maxdepth 1 -type f -name "*${VERSION}*" -printf '  %f (%s bytes)\n' | sort
printf '\nNo installer, recovery, VM, server or Android image was generated.\n'
