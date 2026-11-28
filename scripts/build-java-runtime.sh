#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
if [[ "$(uname -s)" != Linux* ]]; then
  echo "[info] Linux jlink runtime is built by the Linux cloud/image pipeline; the standalone JAR uses an installed Java 21+ runtime."
  exit 0
fi
for tool in javac readlink tar sha256sum; do
  command -v "$tool" >/dev/null 2>&1 || { echo "Missing required tool: $tool" >&2; exit 2; }
done
JAVAC="$(readlink -f "$(command -v javac)")"
JDK_HOME="$(cd "$(dirname "$JAVAC")/.." && pwd)"
JLINK="$JDK_HOME/bin/jlink"
[[ -x "$JLINK" && -d "$JDK_HOME/jmods" ]] || { echo "jlink or JDK jmods directory missing under $JDK_HOME" >&2; exit 2; }
OUT="$ROOT/dist/java-runtime"
rm -rf "$OUT"
rm -f "$ROOT/dist/olfoxos-java-runtime-linux.tar.gz" "$ROOT/dist/olfoxos-java-runtime-SHA256SUMS.txt"
"$JLINK" \
  --module-path "$JDK_HOME/jmods" \
  --add-modules java.base,java.desktop,java.logging,java.management,java.naming,java.prefs,java.security.jgss,java.sql,java.xml,jdk.crypto.ec,jdk.localedata \
  --include-locales=en,nl \
  --strip-debug --no-header-files --no-man-pages --compress=2 \
  --output "$OUT"
"$OUT/bin/java" --list-modules | grep -Eq '^java\.desktop@'
"$OUT/bin/java" --list-modules | grep -Eq '^java\.logging@'
"$OUT/bin/java" --list-modules | grep -Eq '^jdk\.crypto\.ec@'
"$OUT/bin/java" -version 2>&1 | head -n 3
tar -czf "$ROOT/dist/olfoxos-java-runtime-linux.tar.gz" -C "$ROOT/dist" java-runtime
(cd "$ROOT/dist" && sha256sum olfoxos-java-runtime-linux.tar.gz > olfoxos-java-runtime-SHA256SUMS.txt)
echo "Minimal olfoxOS Java desktop runtime: $(du -sh "$OUT" | awk '{print $1}')"
