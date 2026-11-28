#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

# The real launcher must refuse root. Drop privileges for the functional tests
# when the test runner itself happens to be root (for example, a local container).
if (( EUID == 0 )) && [[ -z "${OLFOX_BROWSER_TEST_AS_USER:-}" ]] && command -v runuser >/dev/null 2>&1 && id nobody >/dev/null 2>&1; then
  test_tmp="$(mktemp -d)"
  chown "$(id -u nobody):$(id -g nobody)" "$test_tmp"
  exec runuser -u nobody -- env OLFOX_BROWSER_TEST_AS_USER=1 OLFOX_BROWSER_TEST_TMP="$test_tmp" bash "$0"
fi

TMP="${OLFOX_BROWSER_TEST_TMP:-$(mktemp -d)}"
trap 'rm -rf "$TMP"' EXIT
mkdir -p "$TMP/bin" "$TMP/data"
cat > "$TMP/bin/fake-firefox" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' "$@" > "$FAKE_FIREFOX_LOG"
MOCK
chmod +x "$TMP/bin/fake-firefox"
export HOME="$TMP/home" XDG_DATA_HOME="$TMP/data" XDG_RUNTIME_DIR="$TMP/runtime" \
  OLFOX_FIREFOX_BIN="$TMP/bin/fake-firefox" FAKE_FIREFOX_LOG="$TMP/firefox.log"
mkdir -p "$HOME" "$XDG_RUNTIME_DIR"
chmod 700 "$XDG_RUNTIME_DIR"

bash "$ROOT/config/bin/olfox" --profile work https://example.invalid/path
grep -Fxq 'https://example.invalid/path' "$FAKE_FIREFOX_LOG"
profile_dir="$(awk 'previous == "--profile" {print; exit} {previous=$0}' "$FAKE_FIREFOX_LOG")"
[[ -d "$profile_dir" ]]
mode="$(stat -c '%a' "$profile_dir")"
[[ "$mode" == 700 ]]

bash "$ROOT/config/bin/olfox" --private https://private.example.invalid
private_profile="$(awk 'previous == "--profile" {print; exit} {previous=$0}' "$FAKE_FIREFOX_LOG")"
[[ ! -e "$private_profile" ]]

if bash "$ROOT/config/bin/olfox" 'javascript:alert(1)' >/dev/null 2>&1; then
  echo 'FAIL: unsafe URL scheme accepted.' >&2; exit 1
fi
if bash "$ROOT/config/bin/olfox" --profile 'x;touch-pwned' >/dev/null 2>&1; then
  echo 'FAIL: invalid profile name accepted.' >&2; exit 1
fi

mkdir -p "$XDG_DATA_HOME/olfoxos/browser/profiles"
ln -s "$TMP" "$XDG_DATA_HOME/olfoxos/browser/profiles/linked"
if bash "$ROOT/config/bin/olfox" --profile linked >/dev/null 2>&1; then
  echo 'FAIL: symlinked profile accepted.' >&2; exit 1
fi
echo 'PASS: browser URL schemes, private-profile cleanup, permissions and symlink guards.'
