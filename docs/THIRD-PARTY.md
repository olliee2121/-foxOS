# Third-party components and license notes

olfoxOS is built on Fedora Linux and uses upstream projects. Their licenses and trademarks remain with their respective owners. This repository does not claim ownership of those components.

Current/base or optional components include Linux kernel and firmware, systemd, Fedora package infrastructure, GRUB/shim, Plymouth, KIWI NG, Labwc, Cage, GTK4, GTK4 Layer Shell, greetd, Polkit, SELinux, Flatpak, bubblewrap, Firefox, QEMU, Wine/Proton where installed, Waydroid where installed, Mesa, ClamAV, rclone and related device utilities.

Before producing a public image, generate a complete package/license inventory from the built RPM and Flatpak payloads, preserve all `/usr/share/licenses` files, review trademark/branding requirements and publish the source offers/notices required by each upstream license. The MIT license at the repository root applies only to original project files, not to third-party components.
