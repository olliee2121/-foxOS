#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

printf '\n== Go unit tests ==\n'
go test ./...
printf '\n== Go static analysis ==\n'
go vet ./...
printf '\n== Shell syntax ==\n'
while IFS= read -r -d '' file; do bash -n "$file"; done < <(find scripts build -type f \( -name '*.sh' -o -name '*.bash' \) -print0)
printf 'All shell scripts parse.\n'
printf '\n== Config validation ==\n'
python3 - <<'PY'
import json
import pathlib
import xml.etree.ElementTree as ET
root = pathlib.Path('.')
for p in root.rglob('*.json'):
    if '.git' in p.parts or 'dist' in p.parts:
        continue
    with p.open(encoding='utf-8') as f:
        json.load(f)
for name in [
    'build/kiwi/config.xml', 'config/labwc/rc.xml',
    'config/polkit/org.olfoxos.system-access.policy'
]:
    ET.parse(name)
xml = ET.parse('build/kiwi/config.xml').getroot()
packages = {p.attrib.get('name') for p in xml.findall('.//packages/package')}
base = []
for line in pathlib.Path('packaging/base-packages.txt').read_text().splitlines():
    line=line.strip()
    if line and not line.startswith('#'):
        base.append(line)
missing = sorted(set(base) - packages)
if missing:
    raise SystemExit('base packages missing from KIWI XML: ' + ', '.join(missing))
for label, path in [('olfoxOS', 'editions/olfoxos/manifest.json'), ('O-foxOS', 'editions/o-foxos/profile.example.json')]:
    json.loads(pathlib.Path(path).read_text())
print(f'JSON valid; 3 XML documents valid; all {len(base)} base packages appear in the KIWI image.')
PY

printf '\n== No KDE desktop packages ==\n'
if grep -Eiq '^(plasma|kwin|dolphin|sddm|discover|kf[0-9]+-)' packaging/base-packages.txt; then
  echo 'KDE package found in base runtime package list' >&2; exit 1
fi
if grep -Eiq '<package name="(plasma|kwin|dolphin|sddm|discover|kf[0-9]+-)[^"]*"' build/kiwi/config.xml; then
  echo 'KDE package found in KIWI image config' >&2; exit 1
fi
echo 'No KDE desktop packages selected in the image package manifests.'

printf '\n== Security and installer invariants ==\n'
# The live-image staging path must never activate disk definitions or unlock the data partition.
if grep -EIn '/etc/repart\.d|/etc/crypttab|/etc/systemd/system/[^ ]*data[^ ]*\.mount|systemctl enable .*data\.mount' scripts/stage-overlay.sh build/kiwi/config.sh; then
  echo 'Unsafe automatic partition/mount activation found in live-image staging.' >&2; exit 1
fi
if grep -EIn 'install .*config/repart\.d.*(/etc/repart\.d|/usr/lib/repart\.d)|install .*crypttab\.d.*(/etc/crypttab|/etc/crypttab\.d)|install .*config/systemd/.*\.mount.*(/etc/systemd|/usr/lib/systemd)' scripts/stage-overlay.sh; then
  echo 'Storage templates must remain inert under /usr/share/olfoxos.' >&2; exit 1
fi
grep -Fq 'usr/share/olfoxos/repart.d' scripts/stage-overlay.sh
grep -Fq 'usr/share/olfoxos/systemd-templates' scripts/stage-overlay.sh
if grep -RIl 'olfox-data' build/kiwi/root/etc/repart.d build/kiwi/root/etc/crypttab 2>/dev/null | grep -q .; then
  echo 'OLFOX data partition template leaked into an active live-system path.' >&2; exit 1
fi
if grep -RInE '"(system|root|kernel|repository|account-admin|storage-format|system-update)"' packaging/catalog.json examples/*/manifest.json 2>/dev/null; then
  echo 'A store entry requests a privileged system permission.' >&2; exit 1
fi
grep -Fq 'e.ID == "olfox"' internal/catalog/catalog.go
grep -Fq 'permissions.Validate(e.ID, e.Permissions)' internal/catalog/catalog.go
grep -Fq 'rootOnly()' cmd/fox-appctl/main.go
if grep -Eiq 'exec\.Command\("(sh|bash)"|exec\.Command\("sudo"' cmd/fox-appctl/main.go; then
  echo 'Package management helper must not run a shell or sudo.' >&2; exit 1
fi
grep -Fq 'syncSystem' cmd/om-firstboot/main.go
grep -Fq 'SyncSystem: false' cmd/om-firstboot/main.go
grep -Fq 'ValidateRemote' cmd/fox-sync/main.go
grep -Fq 'crypt' internal/syncguard/path.go
echo 'Live image cannot repartition/unlock. App permission and user-data-only sync guards are present.'

printf '\n== Branding, browser and editions ==\n'
grep -Fq 'NAME=olfoxOS' config/olfox-release
grep -Fq 'VERSION_ID=1.0.0' build/kiwi/config.xml || grep -Fq '<version>1.0.0</version>' build/kiwi/config.xml
grep -Fq 'olfox.desktop' config/xdg/mimeapps.list
grep -Fq 'system-webapps' config/bin/olfox
grep -Fq 'trap' config/bin/olfox
grep -Fq '"installerIso": true' editions/olfoxos/manifest.json
grep -Fqi 'no official installer ISO' editions/o-foxos/README.md
grep -Fq 'No O-foxOS ISO was generated' scripts/build-o-foxos-kit.sh
grep -Fq 'website' .github/workflows/pages.yml
echo 'Consumer/source-only edition separation and Olfox handler files are present.'

printf '\n== Required files ==\n'
for file in \
  build/kiwi/config.xml build/kiwi/config.sh \
  config/greetd/config.toml config/labwc/autostart config/labwc/rc.xml \
  config/olfox-release config/xdg/mimeapps.list \
  config/repart.d/20-olfox-system-a.conf config/repart.d/21-olfox-verity-a.conf \
  config/repart.d/30-olfox-system-b.conf config/repart.d/31-olfox-verity-b.conf \
  config/repart.d/40-olfox-recovery.conf config/repart.d/50-olfox-data.conf \
  config/systemd/data.mount config/systemd/data-apps.mount \
  config/systemd/data-shared.mount config/systemd/data-compat-windows.mount \
  config/systemd/data-compat-android.mount apps/om-ui/main.c apps/om-ui/taskbar.c \
  cmd/fox-appctl/main.go cmd/fox-backup/main.go cmd/fox-perms/main.go \
  cmd/fox-store/main.go cmd/fox-compat/main.go cmd/fox-sync/main.go \
  website/index.html website/dashboard.html; do
  [[ -s "$file" ]] || { echo "Missing or empty: $file" >&2; exit 1; }
done

printf '\n== GTK compilation (when dependencies exist) ==\n'
if pkg-config --exists gtk4 gtk4-layer-shell-0; then
  cmake -S apps/om-ui -B build/native-ui -G Ninja -DCMAKE_BUILD_TYPE=Release
  cmake --build build/native-ui --parallel
else
  echo 'GTK4/Layer Shell development files unavailable: GTK shell compile skipped.'
fi
printf '\n== Validation completed ==\n'
