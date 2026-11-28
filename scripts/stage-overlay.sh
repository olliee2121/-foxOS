#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
BIN="$ROOT/dist/bin"
OVERLAY="$ROOT/build/kiwi/root"
[[ -x "$BIN/olfox-shell" ]] || { echo "Missing $BIN/olfox-shell. Build the GTK shell first." >&2; exit 2; }
for cmd in ompk fox-calc fox-doctor fox-firstboot fox-layout fox-capture fox-updatectl fox-recoveryctl fox-greeter-bridge fox-vmctl fox-backup fox-perms fox-store fox-compat fox-feedback fox-sync fox-appctl; do
  [[ -x "$BIN/$cmd" ]] || { echo "Missing executable: $BIN/$cmd" >&2; exit 2; }
done
rm -rf "$OVERLAY"
mkdir -p \
  "$OVERLAY/usr/bin" \
  "$OVERLAY/usr/lib/systemd/user" \
  "$OVERLAY/usr/share/olfoxos/ui" \
  "$OVERLAY/usr/share/olfoxos/catalog" \
  "$OVERLAY/usr/share/olfoxos/repository-keys" \
  "$OVERLAY/usr/share/olfoxos/update-keys" \
  "$OVERLAY/usr/share/wayland-sessions" \
  "$OVERLAY/usr/share/applications" \
  "$OVERLAY/usr/share/icons/hicolor/scalable/apps" \
  "$OVERLAY/usr/lib/tmpfiles.d" \
  "$OVERLAY/usr/share/backgrounds/olfoxos" \
  "$OVERLAY/usr/share/plymouth/themes/olfoxos" \
  "$OVERLAY/usr/lib64/firefox/distribution" \
  "$OVERLAY/etc/greetd" \
  "$OVERLAY/etc/xdg/labwc" \
  "$OVERLAY/etc/plymouth" \
  "$OVERLAY/etc/sysusers.d" \
  "$OVERLAY/usr/share/olfoxos/repart.d" \
  "$OVERLAY/usr/share/olfoxos/systemd-templates" \
  "$OVERLAY/usr/share/olfoxos/examples" \
  "$OVERLAY/etc/systemd/user" \
  "$OVERLAY/etc/olfoxos" \
  "$OVERLAY/usr/share/polkit-1/actions" \
  "$OVERLAY/var/lib/olfoxos" \
  "$OVERLAY/var/cache/olfoxos" \
  "$OVERLAY/data/apps" \
  "$OVERLAY/data/shared"

install -m 0755 "$BIN"/* "$OVERLAY/usr/bin/"
install -m 0644 config/olfox-release "$OVERLAY/etc/olfoxos/release"
install -m 0644 config/olfox-release "$OVERLAY/usr/share/olfoxos/release"
install -m 0644 config/greetd/config.toml "$OVERLAY/etc/greetd/config.toml"
install -m 0644 config/plymouth/plymouthd.conf "$OVERLAY/etc/plymouth/plymouthd.conf"
install -m 0644 config/sysusers.d/olfoxos.conf "$OVERLAY/etc/sysusers.d/olfoxos.conf"
install -m 0644 config/labwc/rc.xml "$OVERLAY/etc/xdg/labwc/rc.xml"
install -m 0755 config/labwc/autostart "$OVERLAY/etc/xdg/labwc/autostart"
install -m 0644 config/desktop/olfoxos-session.desktop "$OVERLAY/usr/share/wayland-sessions/olfoxos.desktop"
install -m 0755 config/bin/olfox "$OVERLAY/usr/bin/olfox"
install -m 0644 config/applications/olfox.desktop "$OVERLAY/usr/share/applications/olfox.desktop"
install -m 0644 config/tmpfiles.d/olfoxos.conf "$OVERLAY/usr/lib/tmpfiles.d/olfoxos.conf"
install -m 0644 config/firefox/policies.json "$OVERLAY/usr/lib64/firefox/distribution/policies.json"
install -m 0644 config/firefox/system-webapp-policies.json "$OVERLAY/usr/share/olfoxos/system-webapp-policies.json"
install -m 0644 ui/olfoxos.css "$OVERLAY/usr/share/olfoxos/ui/shell.css"
install -m 0644 packaging/catalog.json "$OVERLAY/usr/share/olfoxos/catalog/catalog.json"
install -m 0644 config/firstboot/defaults.json "$OVERLAY/usr/share/olfoxos/firstboot-defaults.json"
install -m 0644 config/desktop/defaults.json "$OVERLAY/usr/share/olfoxos/desktop-defaults.json"
install -m 0644 config/olfoxos/olfoxos.conf "$OVERLAY/etc/olfoxos/olfoxos.conf"
install -m 0644 assets/wallpaper.png "$OVERLAY/usr/share/backgrounds/olfoxos/wallpaper.png"
install -m 0644 assets/olfox-symbol.svg "$OVERLAY/usr/share/icons/hicolor/scalable/apps/olfoxos.svg"
install -m 0644 assets/plymouth/olfox-symbol.png "$OVERLAY/usr/share/plymouth/themes/olfoxos/olfox-symbol.png"
install -m 0644 config/plymouth/olfoxos.plymouth "$OVERLAY/usr/share/plymouth/themes/olfoxos/olfoxos.plymouth"
install -m 0644 config/plymouth/olfoxos.script "$OVERLAY/usr/share/plymouth/themes/olfoxos/olfoxos.script"
install -m 0644 config/repart.d/*.conf "$OVERLAY/usr/share/olfoxos/repart.d/"
install -m 0644 config/systemd/*.mount "$OVERLAY/usr/share/olfoxos/systemd-templates/"
install -m 0644 config/crypttab.d/olfox-data.conf "$OVERLAY/usr/share/olfoxos/examples/data.crypttab"
install -m 0644 config/systemd/user/*.service "$OVERLAY/usr/lib/systemd/user/"
install -m 0644 config/polkit/org.olfoxos.system-access.policy "$OVERLAY/usr/share/polkit-1/actions/org.olfoxos.system-access.policy"
install -m 0644 config/xdg/mimeapps.list "$OVERLAY/etc/xdg/mimeapps.list"

cat > "$OVERLAY/usr/lib/os-release" <<'RELEASE'
NAME="olfoxOS"
ID=olfoxos
ID_LIKE=fedora
PRETTY_NAME="olfoxOS 1.0.0"
VERSION="1.0.0 (Development)"
VERSION_ID=1.0.0
VARIANT="olfoxOS Desktop"
VARIANT_ID=olfoxos
RELEASE
ln -sfn ../usr/lib/os-release "$OVERLAY/etc/os-release"

echo "olfoxOS overlay staged at $OVERLAY"
find "$OVERLAY" -type f | sort | sed "s#^$OVERLAY/##"
