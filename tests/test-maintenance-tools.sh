#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

# Health check text mode should work without requiring privileged access.
bash "$ROOT/scripts/olfoxos-healthcheck.sh" --text > "$TMP/health.txt"
grep -Fq 'olfoxOS health check (read-only)' "$TMP/health.txt"
if command -v jq >/dev/null 2>&1; then
  bash "$ROOT/scripts/olfoxos-healthcheck.sh" --json > "$TMP/health.json"
  jq -e '.schema_version == 1 and (.kernel|type == "string") and (.root_filesystem|has("used_percent"))' "$TMP/health.json" >/dev/null
fi
if bash "$ROOT/scripts/olfoxos-healthcheck.sh" --unknown >/dev/null 2>&1; then
  echo 'FAIL: health check accepted an unknown argument.' >&2; exit 1
fi

# Backup operations are confined to an isolated temporary home.
mkdir -p "$TMP/home/Documents/sub" "$TMP/outside" "$TMP/restore"
printf 'notes\n' > "$TMP/home/Documents/notes.txt"
printf 'project\n' > "$TMP/home/Documents/sub/project.txt"
mkdir -p "$TMP/home/.ssh"
printf 'private-key-placeholder\n' > "$TMP/home/.ssh/id_test"
printf 'secret\n' > "$TMP/home/.ssh/id_test"
HOME="$TMP/home" bash "$ROOT/scripts/olfoxos-backup.sh" create \
  --output "$TMP/Documents-backup.tar.gz" --include "$TMP/home/Documents"
HOME="$TMP/home" bash "$ROOT/scripts/olfoxos-backup.sh" verify "$TMP/Documents-backup.tar.gz"
HOME="$TMP/home" bash "$ROOT/scripts/olfoxos-backup.sh" list "$TMP/Documents-backup.tar.gz" > "$TMP/list.txt"
grep -Fq 'payload/Documents/notes.txt' "$TMP/list.txt"
if grep -Fq 'id_test' "$TMP/list.txt"; then echo 'FAIL: unrelated credential path appeared in backup.' >&2; exit 1; fi
HOME="$TMP/home" bash "$ROOT/scripts/olfoxos-backup.sh" restore "$TMP/Documents-backup.tar.gz" --to "$TMP/restore"
cmp "$TMP/home/Documents/notes.txt" "$TMP/restore/payload/Documents/notes.txt"
if HOME="$TMP/home" bash "$ROOT/scripts/olfoxos-backup.sh" restore "$TMP/Documents-backup.tar.gz" --to "$TMP/home" >/dev/null 2>&1; then
  echo 'FAIL: restore accepted a non-empty destination.' >&2; exit 1
fi
if HOME="$TMP/home" bash "$ROOT/scripts/olfoxos-backup.sh" create --output "$TMP/outside.tar.gz" --include "$TMP/outside" >/dev/null 2>&1; then
  echo 'FAIL: backup accepted a path outside HOME.' >&2; exit 1
fi
cp "$TMP/Documents-backup.tar.gz" "$TMP/corrupt.tar.gz"
printf 'x' >> "$TMP/corrupt.tar.gz"
cp "$TMP/Documents-backup.tar.gz.sha256" "$TMP/corrupt.tar.gz.sha256"
if HOME="$TMP/home" bash "$ROOT/scripts/olfoxos-backup.sh" verify "$TMP/corrupt.tar.gz" >/dev/null 2>&1; then
  echo 'FAIL: backup verifier accepted corruption.' >&2; exit 1
fi

# Power helper validates profile names before invoking powerprofilesctl.
mkdir -p "$TMP/bin"
cat > "$TMP/bin/powerprofilesctl" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' "$@" > "$POWER_LOG"
MOCK
chmod +x "$TMP/bin/powerprofilesctl"
export PATH="$TMP/bin:$PATH" POWER_LOG="$TMP/power.log"
bash "$ROOT/scripts/olfoxos-power.sh" set power-saver
grep -Fxq 'set' "$POWER_LOG"
grep -Fxq 'power-saver' "$POWER_LOG"
if bash "$ROOT/scripts/olfoxos-power.sh" set overclock >/dev/null 2>&1; then
  echo 'FAIL: power helper accepted an invalid profile.' >&2; exit 1
fi

echo 'PASS: health diagnostics, backup verification/staging restore and power-profile validation.'
