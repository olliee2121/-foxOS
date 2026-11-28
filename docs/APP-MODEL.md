# Application model

## One store, multiple package formats

The App Center catalogue supports these kinds:

- **Flatpak:** default desktop app format. Shared system installation is handled through the fixed `fox-appctl` helper; the app process remains unprivileged.
- **OMPK:** signed olfoxOS application archive. Signature/hash/path validation exists and the verified archive can be stored once in `/data/apps`. Payload extraction, lifecycle and sandboxed launch are not yet enabled.
- **AppImage:** validated download and per-account storage. The current code does not yet wrap every AppImage in a production sandbox.
- **Windows:** per-app prefix with Proton preferred when installed, otherwise Wine. API and driver compatibility is incomplete.
- **Android:** a local APK can be handed to Waydroid. The Play Store button opens the official website in Olfox; the website itself cannot install apps into the container.

Operating-system updates are never shown as app-store updates. They are managed from Settings and use a separate signed update path.

## Per-account app data

The shared application binary store is separate from user state. App config, cache, runtime profiles, Wine prefixes and permissions belong to the current user. Multiple accounts can use the same installed Flatpak/OMPK app with separate data, provided the app runtime follows standard Linux user-data locations. The actual shared `/data` mount still requires installer integration.

## Permission rules

Apps may request narrow user permissions, such as selected files, network access, notifications, clipboard, camera, microphone, gamepad, screen capture, Bluetooth or selected USB devices. They cannot request root, kernel, repository, system-update, account-administration or disk-formatting permissions. A permission dialog must explain what the capability does and provide revocation.

Olfox is a trusted built-in integration client, not an app with unrestricted system authority. The future local broker will define explicit methods and per-operation authorization. `fox-appctl` is reserved for package manager operations and does not pass root to an app.

## Compatibility

`fox-compat inspect FILE` detects PE or ELF executables and reports the native or translated path. On ARM64, QEMU user-mode handles x86/x86-64 when a matching guest userspace is installed; FEX may be selected if present. On x86-64, QEMU user-mode handles AArch64/ARM guests. Dynamically linked apps require a compatible rootfs. CPU translation does not supply missing GPU drivers, ABI libraries, anti-cheat support or DRM permissions.
