# olfoxOS 1.0 architecture

## Shared base and editions

olfoxOS and O-foxOS share a Fedora 45 Linux base, kernel package set, systemd services, security configuration, GTK UI runtime and package model. `editions/olfoxos/manifest.json` describes the consumer edition. `editions/o-foxos/` describes the source-only derivative workflow. O-foxOS has no official installer ISO; its kit contains the project source and example profile so derivative maintainers can create their own image and signing infrastructure.

## Boot and session

The current x86_64 image recipe uses Fedora's kernel and firmware packages, GRUB/shim, systemd, greetd and Cage for the standalone greeter, then Labwc as the Wayland compositor. The custom shell, greeter and taskbar are GTK4 applications using GTK4 Layer Shell. Plymouth assets provide a custom boot appearance. No KDE desktop environment is selected.

This is not a custom kernel yet. Hardware support and performance therefore depend on upstream Linux, firmware, Mesa, device drivers and the hardware itself. The full boot sequence has not been verified from a completed ISO.

## UI design system

The design direction is deliberately restrained: simple geometry, strong hierarchy, a dark low-glare base, a small accent palette, soft depth, layered translucent panels, subtle shadow and brief motion. Taskbar auto-hide is configurable. Window placement and snap behavior use Labwc's compositor facilities. Touch, desktop and TV layouts are separate targets, but adaptive layouts and input-device handling still need more implementation and hardware testing.

## Application storage and accounts

The intended data volume contains shared immutable application files plus private per-account home/profile state. An app is installed once where supported; settings, cache, documents, credentials and runtime profile data are kept in the current user's home/data directories. App permissions are stored per account. The mount templates describe Btrfs subvolumes for `@apps`, `@flatpak`, `@home`, `@shared`, `@windows` and `@android`.

The live image does not activate the storage templates, create partitions or mount an encrypted volume. The production installer must validate the chosen disk and layout before provisioning it. File Hub's path filtering is only a UI convenience, not a security boundary.

## App lifecycle and permission boundary

The App Center catalogue supports Flatpak, OMPK, AppImage, Windows and Android entries. Flatpak uses the system installation to share program files, while the actual sandboxed app process runs under its own user context. OMPK packages must pass Ed25519 verification before the archive is stored once in `/data/apps`. The payload runner is deliberately not present yet. AppImage, Windows and Android artifacts are kept in account-specific app folders or handed to their respective runtime.

Third-party applications are never granted system administration, root, kernel, repository, account-management or disk-formatting access. `fox-appctl` is a narrow privileged package manager with fixed verbs and argument validation; it does not run arbitrary app-provided scripts. Olfox's built-in browser role is a trusted client identity, not an unrestricted root process. A production local broker with per-operation authorization and an audit log remains required.

## Olfox browser integration

The system registers Olfox for HTTP, HTTPS, HTML and XHTML. The launcher starts the installed Firefox runtime with managed policies. Normal browsing uses per-user named profiles. System web-app launches use a short-lived profile under the user's private runtime directory and remove it after the browser exits. This profile is isolated from the normal profile, but it is not cryptographically hidden from the same account owner. A dedicated service account and separate sandbox are still needed for a stronger boundary. Olfox is not a new Gecko engine build.

## Windows, Android and CPU architecture compatibility

Wine/Proton prefixes are per app and per user. The launcher prefers an installed Proton runtime when found, then falls back to Wine. This does not guarantee all Windows APIs, drivers, anti-cheat systems, DRM or games will work.

For CPU architecture mismatches, the launcher detects ELF machine type and chooses QEMU user-mode or FEX when available. Dynamically linked guest binaries need a matching userspace/root filesystem. The launcher never downloads a root filesystem silently. QEMU translates instructions and system calls; graphics drivers, libraries and application-specific behavior still have to match. It is not equivalent to native execution.

The Android Store page opens the Google Play website in Olfox and can install a user-selected APK into Waydroid. The website itself cannot install Android packages into the OS. Google Play certification, proprietary services, DRM and device-specific kernel requirements may prevent some apps from working.

## Backup and cloud data

`fox-backup` creates encrypted user-data-only snapshots. It uses AES-256-GCM and PBKDF2-HMAC-SHA256. Restore stages data into a new directory and refuses to overwrite an existing destination. The v1 format has fixed size/count limits and is not an incremental or deduplicating snapshot engine.

`fox-sync` requires an rclone crypt remote, limits local paths to the current account and its private shared-data folder, and uses copy operations that do not delete remote or local destination-only files. System images, boot metadata, recovery files and system configuration are never synced.

## System update and recovery

System updates are separate from app updates. The Go verifier checks signed metadata, architecture, hashes and repository path constraints. The update and recovery command clients refuse deployment if their privileged service is absent. The intended A/B design updates the inactive system slot, verifies it, boots it once, then commits only after a health check. That privileged deployment service, signed UKIs, recovery partition contents and rollback writer remain future integration work.
