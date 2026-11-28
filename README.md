# olfoxOS 1.0.0

**A Linux-based operating system project with a clean desktop, strict app boundaries and a shared open customization base.**

This repository contains two editions built from the same Fedora Linux base:

| Edition | Purpose | Official installer ISO |
|---|---|---|
| **olfoxOS** | Consumer edition with curated defaults, integrated shell and supported update channel | Yes, when the image pipeline is complete |
| **O-foxOS** | Open-source source kit for creating custom derivative distributions | **No**. It is source-only by design |

The 1.0.0 milestone packages real source, 17 Go utilities built for each of AMD64, ARM64 and RISC-V64, GTK shell source, a custom boot theme, a 19-entry app catalogue, compatibility launchers, encrypted backup tools and a website. It is still an experimental development release. No bootable image was produced or hardware-tested in this build environment.

## Design

- A custom GTK4 + GTK4 Layer Shell interface running on Labwc. KDE Plasma, KWin, Dolphin, SDDM and Discover are not part of the selected desktop stack.
- A simple dark visual system with restrained depth, layered panels, shadows, translucent surfaces and taskbar auto-hide.
- Custom greeter, first-run setup, shell, quick menu, search, app centre, settings, file hub, task manager, notes, backup, security, VM and TV surfaces.
- Olfox is the default handler for HTTP(S), HTML and system web-app launches. It uses the managed Firefox runtime. It is an integration wrapper and enterprise-policy profile, **not a custom Gecko fork**.
- Linux app distribution is Flatpak-first. The App Centre ships a validated 19-entry Flathub catalogue covering browser, office, mail, media, creative, communication, development and gaming software. Its adapters also model OMPK, AppImage, Windows and Android installs. OS updates stay in Settings, never in the app centre.
- System A/B, dm-verity, recovery and encrypted data partition definitions are provided as **inert templates**. The production disk writer, TPM enrollment, signed UKIs and slot deployment agent are not included.
- All third-party application processes remain unprivileged. Shared installs are fixed package-manager operations requiring administrator authorization; this does not grant system access to the installed app.
- Data backups use AES-256-GCM with PBKDF2-HMAC-SHA256. Cloud copy is opt-in and requires an rclone `crypt` remote. System files are excluded.
- QEMU user-mode and optional FEX selection provide cross-architecture execution paths. A guest userspace is required for dynamically linked binaries; application compatibility and performance vary.

## Repository map

```text
apps/om-ui/             Custom GTK shell and taskbar
assets/                 Olfox icon, wallpaper and boot assets
build/kiwi/             Fedora 45 KIWI image recipe and root overlay
cmd/                    Go command-line tools
compat/rootfs/          Guest userspace installation notes
config/                 Greeter, browser, boot, session, storage and security config
docs/                   Architecture, status, build, storage and security docs
editions/olfoxos/       Consumer edition manifest
editions/o-foxos/       Source-only derivative profile
internal/               Tested Go libraries
packaging/              Base packages, optional packages and app catalogue
scripts/                Build, stage, validation and source-kit scripts
ui/                     Shell style sheet
website/                Static project site and dashboard design
```

## Quick development

Requirements for Go tools: Go 1.23 or newer and Bash.

```bash
go test ./...
go vet ./...
./scripts/build-go-tools.sh
```

To build the GTK shell, install the GTK4 and GTK4 Layer Shell development packages, CMake and Ninja, then run:

```bash
./scripts/build-tools.sh
```

To validate all currently available checks:

```bash
./scripts/validate.sh
```

To build the source-only O-foxOS customization kit:

```bash
./scripts/build-o-foxos-kit.sh
```

To build the olfoxOS x86_64 development ISO, use the supplied Fedora 45 builder environment. It requires privileged image-build capabilities for KIWI:

```bash
./scripts/build-image.sh
```

FydeOS/Linux container environments may restrict nested privileged image builds. A GitHub Actions workflow is included as a remote build path. The current source archive does not contain a verified ISO.

## App permissions

Apps installed from the app centre do not get system permissions. The app permission registry only recognizes user-scoped permissions such as selected-file access, network, notifications, clipboard, camera, microphone, screen capture, gamepad and selected USB access. It rejects root, kernel, repository, account administration, disk-formatting and system-update permissions.

Olfox is a trusted built-in integration client. It may request narrowly scoped operations through a future local broker, such as opening web links, registering a web handler or starting a system web-app. It does not receive an unrestricted root shell. The privileged `fox-appctl` helper is a package-manager endpoint only, not an app runtime.

## Known limitations

Read `docs/IMPLEMENTATION-STATUS.md` before treating any feature as available. The following are not completed in 1.0.0: the production installer and disk writer, actual recovery restore and rollback, signed A/B deployment, TPM2 enrollment and verified Secure Boot, a fully enforced sandbox and system broker, OMPK payload extraction/launch, Google-account device-control backend, provider cloud connectors, Android/Windows runtime integration, device-specific phone ports, and the final GTK/ISO build.

## License

Project code is licensed under MIT. Bundled upstream projects and runtime components retain their own licenses and notices. See `LICENSE` and `docs/THIRD-PARTY.md`.
