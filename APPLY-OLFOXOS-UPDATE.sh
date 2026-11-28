#!/usr/bin/env bash
set -euo pipefail

usage() {
  echo "Usage: bash APPLY-OLFOXOS-UPDATE.sh /path/to/-foxOS [--run-local-checks] [--commit-push]"
}
[[ $# -ge 1 ]] || { usage >&2; exit 2; }
REPO="$(cd "$1" && pwd)"
shift
RUN_CHECKS=0
COMMIT_PUSH=0
for arg in "$@"; do
  case "$arg" in
    --run-local-checks) RUN_CHECKS=1 ;;
    --commit-push) COMMIT_PUSH=1 ;;
    *) usage >&2; exit 2 ;;
  esac
done
UPDATE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BASE='4e65abd43880f075960f2498d57c92eeeee190b1'

fail() { echo "ERROR: $*" >&2; exit 1; }
[[ -d "$REPO/.git" || -f "$REPO/.git" ]] || fail "Not a Git repository: $REPO"
branch="$(git -C "$REPO" branch --show-current)"
[[ "$branch" == main ]] || fail "Switch to main first. Current branch: $branch"
remote="$(git -C "$REPO" remote get-url origin)"
[[ "$remote" =~ olliee2121[/:]-foxOS(\.git)?$ ]] || fail "origin is not olliee2121/-foxOS: $remote"
[[ -z "$(git -C "$REPO" status --porcelain --untracked-files=all)" ]] || fail 'Working tree is dirty. Stash or commit your work before applying this update.'
git -C "$REPO" merge-base --is-ancestor "$BASE" HEAD || fail "Local main is not based on $BASE. Fetch and inspect changes first."
remote_head="$(git -C "$REPO" ls-remote origin refs/heads/main | awk 'NR==1 {print $1}')"
[[ "$remote_head" == "$BASE" ]] || fail "Remote main moved. Expected $BASE but found ${remote_head:-no branch}; refusing stale update."

for dir in apps scripts tests docs config .github/workflows build/kiwi cmd internal packaging website; do
  mkdir -p "$REPO/$dir"
  cp -a "$UPDATE/$dir/." "$REPO/$dir/"
done
cp -f "$UPDATE/Containerfile.fedora" "$REPO/Containerfile.fedora"
cp -f "$UPDATE/README.md" "$REPO/README.md"
cp -f "$UPDATE/VERSION" "$REPO/VERSION"

# Make every nested script invocation explicit. This works even if Git stored
# one or more shell scripts with mode 100644, which was the cause of exit 126.
for file in scripts/package-devkit.sh scripts/build-tools.sh; do
  [[ -f "$REPO/$file" ]] || fail "Missing expected script: $file"
  grep -Fq './scripts/build-go-tools.sh' "$REPO/$file" || fail "Expected build-go-tools invocation not found in $file"
  sed -i 's|\./scripts/build-go-tools\.sh|bash ./scripts/build-go-tools.sh|g' "$REPO/$file"
done
package="$REPO/scripts/package-devkit.sh"
grep -Fq 'bash scripts/build-web-agents.sh' "$package" || sed -i '/^mkdir -p dist\/bin dist\/native build\/package-devkit$/i bash scripts/build-web-agents.sh' "$package"
grep -Fq './scripts/build-all-arches.sh' "$package" || fail 'Expected build-all-arches invocation not found.'
sed -i 's|\./scripts/build-all-arches\.sh|bash ./scripts/build-all-arches.sh|g' "$package"
grep -Fq 'cp -a dist/native "$STAGE/prebuilt-tools/"' "$package" || fail 'Expected devkit staging anchor not found.'
sed -i '/cp -a dist\/native "\$STAGE\/prebuilt-tools\/"/a if [[ -d dist/web-agents ]]; then cp -a dist/web-agents "$STAGE/prebuilt-tools/"; fi\nif [[ -d dist/nas-agent ]]; then cp -a dist/nas-agent "$STAGE/prebuilt-tools/"; fi' "$package"
# Include the expanded regression suite in the downloadable source bundle and
# execute it before the package archive is produced.
grep -Fq 'internal packaging scripts sdk ui website' "$package" || fail 'Developer package source list anchor not found.'
sed -i 's|internal packaging scripts sdk ui website|internal packaging scripts sdk tests ui website|' "$package"
if ! grep -Fq 'health diagnostics and safe backup staging tests' "$package"; then
  tmp_tests="$(mktemp)"
  awk '
    /== Shell syntax ==/ && !inserted {
      print "bash tests/test-vpn-wrapper.sh"
      print "bash tests/test-browser-launcher.sh"
      print "bash tests/test-kernel-config.sh"
      print "bash tests/test-cloud-workflow.sh"
      print "bash tests/test-maintenance-tools.sh"
      print "bash tests/test-web-control.sh"
      inserted=1
    }
    { print }
    END { if (!inserted) exit 7 }
  ' "$package" > "$tmp_tests" || fail 'Could not insert integration tests into package-devkit.sh.'
  cat "$tmp_tests" > "$package"
  rm -f "$tmp_tests"
  sed -i 's|"browser launcher and kernel integration tests"|"browser launcher and kernel integration tests", "health diagnostics and safe backup staging tests", "website VM/NAS agent tests"|' "$package"
fi
sed -i '/cp -a dist\/native "\$STAGE\/prebuilt-tools\/"/a if [[ -d dist/java-runtime ]]; then cp -a dist/java-runtime "$STAGE/prebuilt-tools/"; fi\nif [[ -d dist/usb-flasher ]]; then cp -a dist/usb-flasher "$STAGE/prebuilt-tools/"; fi\nif [[ -d dist/vpn-manager ]]; then cp -a dist/vpn-manager "$STAGE/prebuilt-tools/"; fi' "$package"
tmp_checks="$(mktemp)"
cat > "$tmp_checks" <<'CHECKS'
[[ -x dist/java-runtime/bin/java ]] || { echo 'Build compact Java runtime first: bash scripts/build-java-runtime.sh' >&2; exit 2; }
[[ -s dist/usb-flasher/olfoxos-usb-flasher.jar ]] || { echo 'Build USB flasher first: bash scripts/build-usb-flasher.sh' >&2; exit 2; }
[[ -s dist/vpn-manager/olfoxos-vpn-manager.jar ]] || { echo 'Build VPN manager first: bash scripts/build-vpn-manager.sh' >&2; exit 2; }
[[ -x dist/web-agents/olfox-vm-agent && -x dist/nas-agent/amd64/olfox-nas-agent ]] || { echo 'Build web control agents first: bash scripts/build-web-agents.sh' >&2; exit 2; }
CHECKS
sed -i '\|^mkdir -p dist/bin dist/native build/package-devkit$|r '"$tmp_checks" "$package"
rm -f "$tmp_checks"
sed -i 's|"OFDP client/server IPC smoke test"|"OFDP client/server IPC smoke test", "Java OFXIMG and native USB flasher checks", "VPN manager parser check", "browser launcher and kernel integration tests", "website VM/NAS agent tests"|' "$package"

image="$REPO/scripts/build-image.sh"
for name in validate build-tools stage-overlay; do
  grep -Fq "./scripts/$name.sh" "$image" || fail "Expected $name invocation not found in build-image.sh"
  sed -i "s|\./scripts/$name\.sh|bash ./scripts/$name.sh|g" "$image"
done
grep -Fq 'bash ./scripts/build-tools.sh' "$image" || fail 'build-tools command not found after Bash conversion.'
sed -i '/^bash \.\/scripts\/build-tools\.sh$/a bash ./scripts/build-java-runtime.sh\nbash ./scripts/build-usb-flasher.sh\nbash ./scripts/build-vpn-manager.sh' "$image"
image_version="$(tr -d '\r\n' < "$REPO/VERSION")"
sed -i "s|olfoxOS-1.0.0-x86_64-development|olfoxOS-${image_version}-x86_64-development|g" "$image"

stage="$REPO/scripts/stage-overlay.sh"
grep -Fq '"$OVERLAY/usr/share/olfoxos/examples" \' "$stage" || fail 'Overlay directory anchor not found.'
tmp_dirs="$(mktemp)"
cat > "$tmp_dirs" <<'DIRS'
  "$OVERLAY/usr/share/olfoxos/browser" \
  "$OVERLAY/usr/share/olfoxos/kernel" \
  "$OVERLAY/usr/share/olfoxos/usb-flasher" \
  "$OVERLAY/usr/share/olfoxos/vpn-manager" \
  "$OVERLAY/usr/share/olfoxos/maintenance" \
  "$OVERLAY/usr/libexec/olfoxos" \
  "$OVERLAY/usr/lib/olfoxos" \
  "$OVERLAY/etc/NetworkManager/conf.d" \
  "$OVERLAY/etc/sysctl.d" \
DIRS
sed -i '\|"$OVERLAY/usr/share/olfoxos/examples" \\|r '"$tmp_dirs" "$stage"
rm -f "$tmp_dirs"
anchor='install -m 0644 config/xdg/mimeapps.list "$OVERLAY/etc/xdg/mimeapps.list"'
grep -Fq "$anchor" "$stage" || fail 'Overlay install anchor not found.'
tmp_installs="$(mktemp)"
cat > "$tmp_installs" <<'INSTALLS'
cp -a dist/java-runtime "$OVERLAY/usr/lib/olfoxos/java-runtime"
install -m 0755 apps/vpn/ofx-vpn "$OVERLAY/usr/bin/ofx-vpn"
install -m 0755 scripts/olfoxos-hardware-report.sh "$OVERLAY/usr/bin/olfoxos-hardware-report"
install -m 0644 config/network/20-olfoxos.conf "$OVERLAY/etc/NetworkManager/conf.d/20-olfoxos.conf"
install -m 0644 config/kernel/olfoxos-sysctl.conf "$OVERLAY/etc/sysctl.d/90-olfoxos.conf"
install -m 0644 config/kernel/olfoxos-desktop.fragment "$OVERLAY/usr/share/olfoxos/kernel/olfoxos-desktop.fragment"
install -m 0644 config/browser/system-integration-policy.json "$OVERLAY/usr/share/olfoxos/browser/system-integration-policy.json"
install -m 0755 config/bin/olfoxos-usb-flasher "$OVERLAY/usr/bin/olfoxos-usb-flasher"
install -m 0755 config/bin/olfoxos-vpn "$OVERLAY/usr/bin/olfoxos-vpn"
install -m 0644 config/applications/olfoxos-vpn.desktop "$OVERLAY/usr/share/applications/olfoxos-vpn.desktop"
install -m 0644 dist/vpn-manager/olfoxos-vpn-manager.jar "$OVERLAY/usr/share/olfoxos/vpn-manager/olfoxos-vpn-manager.jar"
install -m 0644 config/applications/olfoxos-usb-flasher.desktop "$OVERLAY/usr/share/applications/olfoxos-usb-flasher.desktop"
install -m 0644 dist/usb-flasher/olfoxos-usb-flasher.jar "$OVERLAY/usr/share/olfoxos/usb-flasher/olfoxos-usb-flasher.jar"
install -m 0755 dist/usb-flasher/native/linux/ofx-flash "$OVERLAY/usr/libexec/olfoxos/ofx-flash"
install -m 0755 scripts/olfoxos-healthcheck.sh "$OVERLAY/usr/bin/olfoxos-healthcheck.sh"
install -m 0755 scripts/olfoxos-backup.sh "$OVERLAY/usr/bin/olfoxos-backup.sh"
install -m 0755 scripts/olfoxos-power.sh "$OVERLAY/usr/bin/olfoxos-power.sh"
install -m 0755 config/bin/olfoxos-healthcheck "$OVERLAY/usr/bin/olfoxos-healthcheck"
install -m 0755 config/bin/olfoxos-backup "$OVERLAY/usr/bin/olfoxos-backup"
install -m 0755 config/bin/olfoxos-power "$OVERLAY/usr/bin/olfoxos-power"
install -m 0644 config/applications/olfoxos-maintenance.desktop "$OVERLAY/usr/share/applications/olfoxos-maintenance.desktop"
install -m 0644 docs/MAINTENANCE-AND-RECOVERY.md "$OVERLAY/usr/share/olfoxos/maintenance/README.md"
install -m 0755 dist/web-agents/olfox-vm-agent "$OVERLAY/usr/bin/olfox-vm-agent"
install -m 0644 config/systemd/user/olfox-vm-agent.service "$OVERLAY/usr/lib/systemd/user/olfox-vm-agent.service"
INSTALLS
sed -i '\|^install -m 0644 config/xdg/mimeapps.list "$OVERLAY/etc/xdg/mimeapps.list"$|r '"$tmp_installs" "$stage"
rm -f "$tmp_installs"

old_workflow="$REPO/.github/workflows/build.yml"
[[ ! -f "$old_workflow" ]] || rm -f "$old_workflow"

git -C "$REPO" diff --check
echo 'Update applied locally. Review:'
git -C "$REPO" status --short
git -C "$REPO" diff --stat

if (( RUN_CHECKS )); then
  (cd "$REPO" && bash scripts/build-java-runtime.sh && bash scripts/build-usb-flasher.sh && bash scripts/build-vpn-manager.sh \
    && bash tests/test-vpn-wrapper.sh && bash tests/test-browser-launcher.sh \
    && bash tests/test-kernel-config.sh && bash tests/test-cloud-workflow.sh && bash tests/test-maintenance-tools.sh && bash tests/test-web-control.sh)
fi

if (( COMMIT_PUSH )); then
  git -C "$REPO" add -A
  git -C "$REPO" commit -m 'Expand olfoxOS integration and harden cloud build'
  git -C "$REPO" push origin main
  echo 'Pushed. GitHub Actions will now run the updated checks and package build.'
else
  echo 'No commit or push was made. Review the diff, then run this script with --commit-push to publish it.'
fi
