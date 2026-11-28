#!/bin/bash
set -euo pipefail

# KIWI invokes this inside the image root. Project files have already been staged.
mkdir -p /data/apps /data/shared /data/compat/windows /data/compat/android /var/lib/olfoxos /var/cache/olfoxos /recovery

systemctl enable NetworkManager.service
systemctl enable firewalld.service
systemctl enable greetd.service
systemctl enable fstrim.timer
# The partition definitions, crypttab example and mount units are inert templates
# under /usr/share/olfoxos. The live image never auto-partitions or unlocks data.
systemctl --global enable olfoxos-firstboot.service
systemctl set-default graphical.target

if command -v plymouth-set-default-theme >/dev/null 2>&1; then
  plymouth-set-default-theme olfoxos
fi

dracut --regenerate-all --force
