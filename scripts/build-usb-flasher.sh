#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
for tool in java javac jar tar sha256sum; do
  command -v "$tool" >/dev/null 2>&1 || { echo "Missing required tool: $tool" >&2; exit 2; }
done
java_version="$(java -version 2>&1 | head -n 1)"
if ! java -version 2>&1 | grep -Eq 'version "(21|[2-9][2-9])([.]|[-+])'; then
  echo "Java 21 or newer is required. Detected: $java_version" >&2; exit 2
fi
BUILD="$ROOT/build/usb-flasher"
OUT="$ROOT/dist/usb-flasher"
rm -rf "$BUILD" "$OUT"
rm -f "$ROOT/dist/olfoxos-usb-flasher-bundle.zip" "$ROOT/dist/olfoxos-usb-flasher-source.tar.gz" "$ROOT/dist/olfoxos-usb-flasher-linux.tar.gz" "$ROOT/dist/olfoxos-usb-flasher-SHA256SUMS.txt"
mkdir -p "$BUILD/classes" "$BUILD/test-classes" "$OUT/native/linux" "$OUT/native/windows"

find apps/usb-flasher/src/main/java -type f -name '*.java' -print0 | xargs -0 javac --release 21 -Xlint:all -d "$BUILD/classes"
find apps/usb-flasher/src/test/java -type f -name '*.java' -print0 | xargs -0 javac --release 21 -Xlint:all -cp "$BUILD/classes" -d "$BUILD/test-classes"
java -cp "$BUILD/classes:$BUILD/test-classes" io.olfoxos.flasher.ImageContainerTest
jar --create --file "$OUT/olfoxos-usb-flasher.jar" --main-class io.olfoxos.flasher.Main -C "$BUILD/classes" .

install -m 0644 apps/usb-flasher/native/windows-flash.ps1 "$OUT/native/windows/windows-flash.ps1"
install -m 0644 apps/usb-flasher/native/CMakeLists.txt "$OUT/native/linux/CMakeLists.txt"
install -m 0644 apps/usb-flasher/native/ofx-flash.cpp "$OUT/native/linux/ofx-flash.cpp"
if [[ "$(uname -s)" == Linux* ]]; then
  for tool in cmake c++ ninja; do
    command -v "$tool" >/dev/null 2>&1 || { echo "Missing required Linux native build tool: $tool" >&2; exit 2; }
  done
  cmake -S apps/usb-flasher/native -B "$BUILD/native" -G Ninja -DCMAKE_BUILD_TYPE=Release
  cmake --build "$BUILD/native" --parallel
  ctest --test-dir "$BUILD/native" --output-on-failure --no-tests=error
  install -m 0755 "$BUILD/native/ofx-flash" "$OUT/native/linux/ofx-flash"
else
  echo "[info] Skipping the Linux C++ block-device helper on $(uname -s); Java UI and Windows helper are packaged."
fi
java -jar "$OUT/olfoxos-usb-flasher.jar" --create-demo "$OUT/olfoxos-usb-flasher-demo.ofximg"
java -jar "$OUT/olfoxos-usb-flasher.jar" --verify "$OUT/olfoxos-usb-flasher-demo.ofximg"
cp docs/USB-FLASHER.md "$OUT/README.md"
(cd "$ROOT/dist" && jar --create --file olfoxos-usb-flasher-bundle.zip --no-manifest -C "$ROOT/dist" usb-flasher)
tar -czf "$ROOT/dist/olfoxos-usb-flasher-source.tar.gz" -C "$ROOT" apps/usb-flasher docs/USB-FLASHER.md scripts/build-usb-flasher.sh
CHECKSUM_INPUTS=(olfoxos-usb-flasher-bundle.zip olfoxos-usb-flasher-source.tar.gz)
if [[ -x "$OUT/native/linux/ofx-flash" ]]; then
  (cd "$ROOT/dist" && tar -czf olfoxos-usb-flasher-linux.tar.gz usb-flasher)
  CHECKSUM_INPUTS+=(olfoxos-usb-flasher-linux.tar.gz)
fi
(cd "$ROOT/dist" && sha256sum "${CHECKSUM_INPUTS[@]}" > olfoxos-usb-flasher-SHA256SUMS.txt)
(
  cd "$OUT"
  find . -type f ! -name SHA256SUMS.txt -print0 | sort -z | xargs -0 sha256sum > SHA256SUMS.txt
)

echo "USB flasher build completed:"
find "$OUT" -type f -printf '  %P (%s bytes)\n' | sort
