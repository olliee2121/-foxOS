# Application isolation and permissions

## Security objective

Applications installed by the user must not acquire operating-system administration privileges. Installation permission and runtime permission are different: an administrator may authorize a package to be installed in a shared application store, but the application process still runs as an ordinary user inside its sandbox.

## Permission classes

The permission model should separate:

1. User data access: selected files, selected folders and the current account's app data.
2. Device capabilities: camera, microphone, USB, Bluetooth, screen capture, notifications and game controllers.
3. Network access: disabled, local network or unrestricted network, with a clear per-app explanation.
4. Integration requests: open a URL, register a handler, import/export a file or request a named system operation.
5. Administration: system update, package repository, account management, partitioning, kernel control, boot configuration and security policy.

Third-party apps must never receive the fifth class. Olfox's built-in identity may request a narrow operation from a trusted broker, but it does not receive a general root shell or unrestricted filesystem access. Any allowed operation should have a typed API, a visible confirmation when sensitive, an audit event and an explicit deny path.

## Package formats

- Flatpak: preferred for ordinary Linux graphical apps. Review each app's declared permissions and expose them through a readable permissions screen.
- OMPK: the project package format. Verify publisher signatures and archive structure before installation. Package scripts must not run as root. The installed process still uses the normal sandbox.
- AppImage: treat as an untrusted executable. Do not equate a single-file bundle with isolation; execute it through the same sandbox and file portal policy.
- Windows/Proton: use a per-user, preferably per-app prefix. Map only user-selected host folders. Do not share host credentials or system directories by default.
- Android: run through a dedicated Android container/VM boundary. Share only explicitly granted user folders and devices.

## System integration broker

The broker is not a remote shell. It should expose small, fixed operations such as `open-url`, `open-file-picker`, `request-camera`, `request-screen-capture`, `request-device-access` and `request-update-status`. Each request must identify the calling application using OS-enforced peer credentials. The caller cannot supply arbitrary executable paths or shell commands.

## Audit and review

Before adding a permission, document the purpose, scope, user prompt, revocation behavior, audit event and fallback when denied. Test negative cases, including malformed requests, path traversal, symlinks, forged app IDs and requests from a different UID.

## Current limitations

The permission policy and package metadata are not a complete production sandbox. The full SELinux domain set, broker implementation, portal integration and publisher key-management lifecycle remain required. Do not claim that an app is secure merely because its files are hidden in a file manager.
