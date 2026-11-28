#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
for tool in java javac jar tar sha256sum; do
  command -v "$tool" >/dev/null 2>&1 || { echo "Missing required tool: $tool" >&2; exit 2; }
done
BUILD="$ROOT/build/vpn-manager"
OUT="$ROOT/dist/vpn-manager"
rm -rf "$BUILD" "$OUT"
rm -f "$ROOT/dist/olfoxos-vpn-manager-bundle.zip" "$ROOT/dist/olfoxos-vpn-manager-source.tar.gz" "$ROOT/dist/olfoxos-vpn-manager-linux.tar.gz" "$ROOT/dist/olfoxos-vpn-manager-SHA256SUMS.txt"
mkdir -p "$BUILD/classes" "$BUILD/test-classes" "$OUT/bin"
find apps/vpn-manager/src/main/java -type f -name '*.java' -print0 | xargs -0 javac --release 21 -Xlint:all -d "$BUILD/classes"
find apps/vpn-manager/src/test/java -type f -name '*.java' -print0 | xargs -0 javac --release 21 -Xlint:all -cp "$BUILD/classes" -d "$BUILD/test-classes"
java -cp "$BUILD/classes:$BUILD/test-classes" io.olfoxos.vpn.ParserTest
jar --create --file "$OUT/olfoxos-vpn-manager.jar" --main-class io.olfoxos.vpn.Main -C "$BUILD/classes" .
install -m 0755 apps/vpn/ofx-vpn "$OUT/bin/ofx-vpn"
cp docs/VPN-INTEGRATION.md "$OUT/README.md"
(cd "$ROOT/dist" && jar --create --file olfoxos-vpn-manager-bundle.zip --no-manifest -C "$ROOT/dist" vpn-manager)
tar -czf "$ROOT/dist/olfoxos-vpn-manager-source.tar.gz" -C "$ROOT" apps/vpn-manager apps/vpn scripts/build-vpn-manager.sh docs/VPN-INTEGRATION.md
tar -czf "$ROOT/dist/olfoxos-vpn-manager-linux.tar.gz" -C "$ROOT/dist" vpn-manager
(cd "$ROOT/dist" && sha256sum olfoxos-vpn-manager-bundle.zip olfoxos-vpn-manager-source.tar.gz olfoxos-vpn-manager-linux.tar.gz > olfoxos-vpn-manager-SHA256SUMS.txt)
echo "VPN manager build completed:"
find "$OUT" -type f -printf '  %P (%s bytes)\n' | sort
