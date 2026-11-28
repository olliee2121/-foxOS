# Changelog

## 1.2.0 - 2026-11-28

### Desktop and window management
- Curated the user-facing personalization choices to five built-in palettes and five bundled wallpapers rather than an unrestricted theme editor.
- Added OlfoxGlass server-side Labwc decorations with rounded top corners, gradient titlebars, restrained shadows, four named workspaces, thumbnail window switching and eight drag/snap regions.
- Added a generic Olfox application tile for windows with no discoverable icon.
- Kept Labwc as the native Wayland compositor and XWayland as the compatibility path for X11 applications in the same session.
- Added Belgian touchpad defaults for tap-to-click, two-finger scrolling and disable-while-typing.

### Boot, storage and kernel configuration
- Added a short early-userspace F7/F8 detector: F8 enters the diagnostic recovery target; F7 opens the Secure Boot status/UEFI settings page.
- Hid the normal GRUB selector while retaining the shim/GRUB Secure Boot-capable chain. Firmware Secure Boot state and signed-boot behavior still require device verification.
- Added a 256 MiB preallocated emergency reserve on encrypted `/data`, released below 8% free space and restored only after at least 20% free space and sufficient capacity return. The timer is not enabled in the live image.
- Added zram-generator configuration, conservative kernel/network/filesystem sysctls, dracut crypt/TPM2 settings and a read-only idle-memory measurement script.

### Automation, diagnostics and apps
- Added account-scoped temporary-cache cleanup and weekly encrypted-backup reminders.
- Added `fox-health` for read-only CPU, load, RAM/swap, uptime, `/data` capacity and thermal-zone telemetry.
- Expanded the App Centre catalogue from 19 to 27 Flatpak entries.

### Validation boundaries
- Go unit tests and static analysis pass. Native GTK compilation, KIWI ISO composition, Secure Boot, F7/F8 physical keyboard behavior, the 800 MiB idle target and real data-partition reserve behavior are not verified in this environment.
- The 1.2.0 source archive is not inflated with filler files. A 1 GiB archive would not represent 1 GiB of useful OS features.

## 1.1.0 - 2026-11-28

### Custom experience
- Introduced the Aurora Depth design system with five built-in palettes: Aurora, Glacier, Ember, Moss and Paper.
- Added per-account theme import/export and live CSS reload through `fox-theme`.
- Added five custom vector wallpapers and per-account wallpaper selection through `fox-wallpaper`.
- Added a reusable SVG icon family for shell, settings, display, security, audio, backup, network, VM and file surfaces.
- Added GTK display controls backed by `wlr-randr`, with output and mode verification before applying changes.
- Added working PipeWire output-volume and backlight sliders to Quick Settings, backed by `fox-audio` and `fox-brightness`.
- Expanded the design tokens, responsive shell rules, focus states, touch target sizes and layered depth styling.

### Reliability and security
- Added validation tests for user themes, private settings files, wallpaper archive assets, audio volume bounds, brightness bounds and supported display modes.
- Theme and wallpaper preferences remain in the current user's configuration/data directories. No new app receives system permissions.
- Wallpaper replacement stops only `swaybg` processes owned by the current account.
- Added `procps-ng` for process and task-management tooling.
- Added the new command-line tools to the native and cross-architecture build pipeline and to the staged image overlay.

### Validation boundaries
- The Go command tools and libraries are testable independently. GTK compilation still requires GTK4 and GTK4 Layer Shell development headers.
- No bootable ISO or physical-device compatibility claim is made by this source release.

## 1.0.0 - 2026-11-28

### Identity and editions
- Renamed the distribution to **olfoxOS**.
- Added **O-foxOS**, a source-only derivative/customization kit with no official installer ISO.
- Added consumer and source-edition manifests.

### Desktop and user experience
- Rebranded the GTK4 + Labwc desktop, greeter, boot theme, session units, wallpaper and app identity.
- Added taskbar auto-hide integration, search routes, a quick menu, quick settings, private Notes, Backup, Security and first-run preferences.
- Expanded first-run choices for language, keyboard, touch mode, reduced motion, taskbar, lock timeout, privacy and backup reminders.

### Browser and apps
- Added managed Olfox URL and HTML associations, profile separation and ephemeral system-webapp profile sessions.
- Added the unified catalogue model for Flatpak, OMPK, AppImage, Windows and Android packages.
- Added a constrained `fox-appctl` package-management endpoint for shared Flatpak/OMPK installs.
- Third-party app permission validation rejects system, root, kernel and repository capabilities.

### Data, compatibility and support
- Added encrypted data-only backup/restore and inspection tools.
- Added per-account permission grants and private app-integration folders.
- Added QEMU user-mode/FEX architecture selection and per-app Proton/Wine prefix handling.
- Added guarded rclone crypt data-copy helper and GitHub issue feedback launcher.
- Added a static project website and transparent dashboard/authentication integration contract.

### Security and integration notes
- System A/B, verity, recovery and LUKS2/TPM partition templates remain inert and are not activated in a live image.
- Signed update verifier and recovery status tools refuse deployment actions without the privileged deployment service.
- No production installer, recovery restore engine, TPM enrollment, secure-boot signing chain or app sandbox broker is claimed.
- Source and Go tools were validated; GTK desktop build and full ISO build were skipped because required local dependencies were unavailable.

## 0.3.0 - reconstructed baseline
- Custom GTK shell direction, Labwc session, OMPK v2 verifier, storage layout planner, recovery/update verification scaffolding, VM management, Waydroid/Wine integration wrappers and system architecture documentation.


## 1.0.0 release hardening

- Expanded the App Centre catalogue from 4 to 19 Flathub applications.
- Accepted mixed-case application IDs used by existing Flatpak packages while retaining the permission allowlist.
- Fixed comma-separated permission parsing and added regression tests for mixed-case IDs.
- Locked the Olfox system-webapp profile so it cannot be selected as an ordinary browsing profile; managed web surfaces receive temporary private profiles.
- Added explicit GLib stdio declarations for the GTK support-bundle writer and refreshed remaining session/support-bundle branding.
- Built 17 static Go tools for AMD64, ARM64 and RISC-V64.
- Ran race tests, command-line integration smoke tests, encrypted backup/restore round-trip, reserved-profile checks and user-data-only sync checks.

## 1.3.0 - native display architecture

- Added `ofox-win`, the native OFDP/1 display and window service prototype, with owner-bound windows, four workspaces, bounded memfd shared surfaces, read-only compositor mappings and enforced rounded clipping.
- Added `ofox-ui`, `ofox-shell` and `ofoxctl` native C++ clients, plus headless rendering and an optional direct DRM/KMS CPU output backend.
- Replaced the selected native desktop package set with the custom ofox-win stack; Wayland/X11/GTK are no longer included as native desktop services.
- Added separate Wayland and X11 compatibility bridge specifications. The bridge applications themselves remain planned.
- Integrated the supplied olfoxOS brand image into the boot artwork and native shell, added the O-foxOS identity and both Olliee Dev Group credit variants.
- Added an agreety PAM login path that starts the native session after login.
- Updated source-only O-foxOS packaging and the Fedora build/staging scripts for the new native desktop.
- Added protocol and implementation-status documentation, plus headless native window/surface smoke tests.

Known limits: the KMS path is CPU-rendered and unverified on physical hardware; app input routing and a complete persistent app lifecycle are incomplete; compatibility bridges are specifications only; no bootable ISO or physical installation is claimed.

## 1.4.0 - cross-device, downloads and server foundation

- Added the dedicated GitHub Pages downloads centre with 17 release-aware download buttons spanning consumer images, O-foxOS source, the complete development kit, cross-architecture utilities, SDK, docs, server/mobile/website source packs, brand assets and checksums. Buttons only activate when matching assets exist in the latest published release.
- Added `scripts/package-devkit.sh` and `.github/workflows/release-packages.yml` to produce source archives, the O-foxOS source-only kit, 84 cross-architecture utilities, a complete development kit, OFDP SDK, offline docs, server/mobile/website source packs and branding assets, then attach them to a tagged GitHub Release.
- Extended `fox-sync` with encrypted single-file send/receive, remote listing and FUSE mount/unmount. Local sources and destinations are restricted to the current user's home or private shared-data area; system paths, symlink files, unencrypted remotes and unsafe remote paths are rejected.
- Added the Google Drive + rclone crypt setup guide. OAuth tokens and crypt passwords are not stored in the repository.
- Added `fox-host`, a host-header website router with domain/subdomain mappings and default-site fallback for direct-IP access. Site roots must resolve under a configured sites root.
- Added a read-only local API for server status, configured sites and rootless Podman container listing.
- Added experimental olfoxOS Server profile sources, Caddy example, Podman/Compose package list and dashboard UI.
- Added a VM-focused source profile and an Android companion source project with an animated in-app Dynamic Island status surface.
- Updated the Plymouth theme with Powered by O-foxOS, Secured by olfox security and Olliee Dev Group logo artwork.
- Fixed the ofox-win headless smoke test race by waiting for a complete rendered frame before checking its byte length.
- No production installer ISO, VM disk, server ISO or signed APK is claimed in this release.
