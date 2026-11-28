#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

VERSION="${OLFOX_VERSION:-$(tr -d '\r\n' < VERSION)}"
if [[ ! "$VERSION" =~ ^[0-9A-Za-z][0-9A-Za-z.+_-]{0,63}$ ]]; then
  echo "Invalid OLFOX_VERSION: $VERSION" >&2
  exit 2
fi

for tool in go cmake c++ tar gzip zip sha256sum; do
  command -v "$tool" >/dev/null 2>&1 || { echo "Missing required tool: $tool" >&2; exit 2; }
done

mkdir -p dist/bin dist/native build/package-devkit
rm -rf dist/bin/amd64 dist/bin/arm64 dist/bin/riscv64 dist/native/* build/package-devkit/*

printf '\n== Go tests and static analysis ==\n'
go test ./...
go test -race ./...
go vet ./...

printf '\n== Cross-architecture Go utilities ==\n'
for arch in amd64 arm64 riscv64; do
  OLFOX_GOARCH="$arch" OLFOX_GO_OUT_DIR="$ROOT/dist/bin/$arch" ./scripts/build-go-tools.sh
done

printf '\n== Native ofox-win SDK ==\n'
cmake -S sdk -B build/package-devkit/sdk -G Ninja \
  -DCMAKE_BUILD_TYPE=Release -DOFOX_WITH_LIBDRM=OFF
cmake --build build/package-devkit/sdk --parallel
ctest --test-dir build/package-devkit/sdk --output-on-failure
install -D -m 0755 build/package-devkit/sdk/ofox-win dist/native/ofox-win

cat > dist/olfoxOS-${VERSION}-BUILD-MANIFEST.json <<MANIFEST
{
  "project": "olfoxOS",
  "version": "${VERSION}",
  "source_commit": "${GITHUB_SHA:-local}",
  "source_ref": "${GITHUB_REF_NAME:-local}",
  "go_tool_architectures": ["amd64", "arm64", "riscv64"],
  "go_tools_per_architecture": 17,
  "total_go_binaries": 51,
  "native_compositor_target": "$(uname -m)",
  "native_compositor_backend": "headless-build",
  "tests": ["go test", "go test -race", "go vet", "CMake build", "CTest"],
  "bootable_installer_iso_built": false,
  "vm_disk_built": false,
  "server_image_built": false,
  "android_apk_built": false,
  "note": "Developer packages only; not a flashable operating-system image."
}
MANIFEST

# Build source archives from explicit repository paths. Generated files, the
# .git directory and previously committed binary snapshots are not re-packed.
SOURCE_PATHS=(README.md CHANGELOG.md DEVELOPMENT-KIT.md VERSION LICENSE go.mod .gitignore Containerfile.fedora apps assets build/kiwi cmd compat config docs editions examples internal packaging scripts sdk server mobile ui website .github)
EXISTING_PATHS=()
for path in "${SOURCE_PATHS[@]}"; do [[ -e "$path" ]] && EXISTING_PATHS+=("$path"); done

SOURCE_TAR="dist/olfoxOS-${VERSION}-source.tar.gz"
SOURCE_ZIP="dist/olfoxOS-${VERSION}-source.zip"
OFOX_TAR="dist/O-foxOS-${VERSION}-source-kit.tar.gz"
TOOLS_TAR="dist/olfoxOS-${VERSION}-tools-linux-all-architectures.tar.gz"
SDK_TAR="dist/olfoxOS-${VERSION}-ofdp-sdk.tar.gz"
DOCS_ZIP="dist/olfoxOS-${VERSION}-documentation.zip"
WEB_ZIP="dist/olfoxOS-${VERSION}-website.zip"
DEVKIT_TAR="dist/olfoxOS-${VERSION}-development-kit.tar.gz"

rm -f "$SOURCE_TAR" "$SOURCE_ZIP" "$OFOX_TAR" "$TOOLS_TAR" "$SDK_TAR" "$DOCS_ZIP" "$WEB_ZIP" "$DEVKIT_TAR"

tar -czf "$SOURCE_TAR" --exclude-vcs "${EXISTING_PATHS[@]}"
zip -qr "$SOURCE_ZIP" "${EXISTING_PATHS[@]}" -x '*/.git/*' '*/.DS_Store'

# O-foxOS is source-only and excludes the consumer-edition manifest.
OFOX_PATHS=()
for path in "${EXISTING_PATHS[@]}"; do
  [[ "$path" == "editions" ]] && continue
  OFOX_PATHS+=("$path")
done
[[ -d editions/o-foxos ]] && OFOX_PATHS+=(editions/o-foxos)
mkdir -p dist/ofox-stage
tar -czf "$OFOX_TAR" --exclude-vcs --exclude='editions/olfoxos' \
  --exclude='editions/olfoxos/*' "${OFOX_PATHS[@]}"

tar -czf "$TOOLS_TAR" -C dist bin
 tar -czf "$SDK_TAR" sdk
zip -qr "$DOCS_ZIP" docs sdk/OFDP-PROTOCOL.md sdk/OFOX-WIN.md README.md DEVELOPMENT-KIT.md
zip -qr "$WEB_ZIP" website

# The development kit is a source snapshot plus generated, host-independent
# Go tools and the host-native headless compositor prototype.
STAGE="$(mktemp -d)"
trap 'rm -rf "$STAGE"' EXIT
cp -a "${EXISTING_PATHS[@]}" "$STAGE/"
mkdir -p "$STAGE/prebuilt-tools"
cp -a dist/bin "$STAGE/prebuilt-tools/"
cp -a dist/native "$STAGE/prebuilt-tools/"
cp "dist/olfoxOS-${VERSION}-BUILD-MANIFEST.json" "$STAGE/"
tar -czf "$DEVKIT_TAR" -C "$STAGE" .

(
  cd dist
  sha256sum \
    "$(basename "$SOURCE_TAR")" \
    "$(basename "$SOURCE_ZIP")" \
    "$(basename "$OFOX_TAR")" \
    "$(basename "$TOOLS_TAR")" \
    "$(basename "$SDK_TAR")" \
    "$(basename "$DOCS_ZIP")" \
    "$(basename "$WEB_ZIP")" \
    "$(basename "$DEVKIT_TAR")" \
    "$(basename "dist/olfoxOS-${VERSION}-BUILD-MANIFEST.json")" \
    > "olfoxOS-${VERSION}-SHA256SUMS.txt"
)

printf '\nBuild packages completed:\n'
find dist -maxdepth 1 -type f -name "*${VERSION}*" -printf '  %f (%s bytes)\n' | sort
