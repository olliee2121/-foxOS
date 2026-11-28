# Changelog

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
