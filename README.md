# olfoxOS 1.4.0

**A Linux platform with a native desktop, encrypted cross-device files and an open distribution builder.**

olfoxOS is the consumer edition. O-foxOS is the source-only kit for people who want to create derivative distributions. Both share the Linux base, security boundaries, app model and ofox-win display architecture. O-foxOS has no official installer ISO.

## New in 1.4.0

- A GitHub Pages download centre with separate cards for consumer ISO, VM image, server image, O-foxOS source, development kit, cross-architecture utilities and checksums. Asset links activate only when a matching GitHub Release asset is actually published.
- A package workflow that builds source archives, a development kit and statically linked tools for AMD64, ARM64 and RISC-V64. A tag-triggered run attaches those real outputs to a GitHub Release.
- `fox-sync send`, `receive`, `list`, and `mount` for cross-device file copy and online files through a configured rclone `crypt` remote. Google Drive is supported as the underlying provider. The sync guard keeps all operations in the current user's home or their private shared-data folder.
- A mobile companion Android source project with an animated in-app Dynamic Island-style transfer/status surface.
- `fox-host`, a static virtual-host router. It maps configured hostnames/subdomains to distinct site roots, and serves the default homepage for direct-IP or unmatched-host access.
- An experimental server profile with rootless Podman, Docker CLI compatibility, Podman Compose, Buildah, Skopeo, Caddy and a read-only local dashboard.
- VM edition profile metadata for UEFI/OVMF, virtio storage/network/display and guest-agent support.
- Plymouth boot credits: **Powered by O-foxOS**, **Secured by olfox security**, and the Olliee Dev Group logo.
- A repaired headless screenshot smoke test which waits for the compositor to finish writing the PPM frame rather than racing the output.

## Editions

| Edition | Purpose | Official installer |
|---|---|---|
| **olfoxOS** | Consumer desktop and device experiences | x86-64 installer image is planned, not currently produced or verified |
| **O-foxOS** | Source-only distribution-builder kit and customization profiles | None by design |
| **olfoxOS VM profile** | VM-focused source profile for QEMU/OVMF and virtio devices | No disk image published yet |
| **olfoxOS Server profile** | Locked-down container and static web-hosting profile | No server ISO published yet |

## Native desktop: ofox-win

The native desktop does not start a Wayland compositor or X11 server. Its own application protocol is **Ofox Display Protocol (OFDP/1)**:

- `ofox-win`: window ownership, composition, decorations, workspaces and output.
- `ofoxctl`: display state and workspace control.
- `ofox-shell`: first-party OFDP app surfaces.
- `ofox-ui`: small C++ shared-surface drawing library.
- `KmsBackend`: optional DRM/KMS CPU-rendered display output.

Applications send bounded shared-memory buffers using `SCM_RIGHTS`. The compositor checks process credentials and ownership, maps submitted buffers read-only, and draws server-controlled titlebars and rounded clipping. The native session uses a private socket under the logged-in user's runtime directory.

**Current limit:** the native display server is an early compositor prototype, not a complete production desktop. KMS is CPU-rendered and not GPU-accelerated. Physical keyboard, pointer, touch and accessibility event routing, app lifecycle/event channels, GPU buffer imports, multi-monitor hotplug and interactive move/resize are still integration work. The native shell currently draws a submitted frame and exits. A screenshot is not a full desktop session.

Wayland and X11 are no longer the native display stack. Separate compatibility applications are designed to host legacy protocol clients inside isolated processes and present their surfaces through OFDP. The bridges in `compat/wayland/` and `compat/x11/` are not implemented yet, so arbitrary Wayland/X11 apps are not claimed to work.

## Cross-device files and Google Drive

Cloud data uses rclone and requires a configured `crypt` remote. The recommended setup is a Google Drive backend remote such as `gdrive`, wrapped by a crypt remote such as `olfoxcrypt`.

```sh
fox-sync configure
fox-sync send --local "$HOME/Downloads/design.png" --remote olfoxcrypt:CrossDevice
fox-sync list --remote olfoxcrypt:CrossDevice
fox-sync receive --remote olfoxcrypt:CrossDevice/design.png --local "$HOME/Downloads"
```

Mount an encrypted online folder into an empty directory under your home:

```sh
mkdir -p "$HOME/Cloud/Drive"
fox-sync mount --remote olfoxcrypt: --local "$HOME/Cloud/Drive"
fox-sync unmount --local "$HOME/Cloud/Drive"
```

Each device needs its own Google authorization and the same crypt password. Protect rclone's configuration with its configuration-password feature; the crypt password in an unprotected rclone config is only lightly obscured. Rclone's Google Drive documentation notes that its shared OAuth client ID is being retired during 2026 and recommends an application-specific OAuth client ID. See [Google Drive setup](https://rclone.org/drive/) and [crypt remotes](https://rclone.org/crypt/).

The transport is usable from the command line. Automatic device discovery, pairing UX, conflict resolution, versioned cloud history, and a native File Hub cloud browser are not complete yet. Only user-selected data is eligible for sync. System images, boot metadata, recovery files and system configuration are explicitly excluded.

## Server hosting

`fox-host` maps configured hostnames/subdomains to directories under a validated `sitesRoot`. Requests to the server's IP or an unmatched hostname show the default site. Caddy can terminate HTTPS and reverse proxy to a loopback-only `fox-host` listener. The dashboard exposes read-only site and container status; it is not a remote shell or general Podman control panel.

See [server documentation](docs/SERVER-EDITION.md), `server/caddy/Caddyfile.example` and `config/hosting/hosting.json.example`. This is a source profile, not a bootable server image.

## Mobile companion

`mobile/companion/` contains Android source for the in-app Dynamic Island-style status capsule and companion screens. The component is not a system-wide Android status bar replacement and requests no overlay permission. A signed olfoxOS mobile System UI integration or a separately user-authorized notification listener is needed for system-wide events. No APK or Galaxy A41/J6+ OS image is published in this release.

## Download centre and release assets

The static GitHub Pages site includes `website/downloads.html`. It queries the GitHub Releases API for `olliee2121/-foxOS` and activates a download button only when an attached release asset matches that package type. It deliberately does not enable links to the current `main` archive as a substitute for a real source release.

The release workflow can publish these separate resources:

- olfoxOS source ZIP and TAR.GZ snapshots;
- O-foxOS source-only customization kit and custom-edition starter template;
- complete development kit and cross-architecture tools;
- OFDP SDK and OMPK example sources;
- offline documentation;
- server source, Android companion source and website source;
- branding/boot artwork and SHA-256 manifest.

Installer ISO, VM disk, recovery image, server boot image and Android APK downloads remain disabled until those artifacts have actually been built and tested. To create all currently supported source/tool packages locally, run `./scripts/package-devkit.sh`. To publish them automatically, run the **Build olfoxOS downloadable packages** GitHub Actions workflow or create a release tag after the repository source has been pushed.

## Build and validate

Requirements for host tests: Go 1.23+, C++20 compiler and CMake 3.24+. Optional DRM output requires libdrm development files.

```sh
go test ./...
go test -race ./...
go vet ./...
./scripts/validate.sh
```

Build host tools and native display:

```sh
./scripts/build-tools.sh
```

Build all downloadable developer packages and cross-architecture tools:

```sh
./scripts/package-devkit.sh
```

The script creates source ZIP/TAR archives, an O-foxOS source-only kit, a cross-architecture tools bundle and the complete development kit under `dist/`. It does not create an installer ISO, server image or VM disk.

Build the experimental server container:

```sh
./scripts/build-server-container.sh
```

This produces an OCI service container, not a bootable server operating system image.

## Security boundaries

- Third-party apps receive no system or root privileges.
- Olfox may use narrowly defined first-party capabilities through trusted services, not an unrestricted root shell.
- Apps use separate per-user writable state; shared app binaries do not imply shared private data.
- Cloud copy/mount requires an rclone crypt remote, and rejects system paths and symlinked transfer files.
- OMPK package verification and signatures do not replace process sandboxing.
- The Data partition is designed for LUKS2 encryption; partition and cryptsetup templates remain inert until the real installer is implemented.
- Server containers are intended to run rootless and privileged mode is not granted by default.

## Implementation status

A complete OS image, installer and physical-device support are not claimed. Specifically incomplete: working input routing for ofox-win, GPU acceleration, Wayland/X11 bridge apps, full graphical login, storage-writing installer, actual recovery OS and A/B deployer, production Secure Boot signing/enrollment, TPM unlock enrollment, complete Store lifecycle, Play Store APK installation integration, Google account dashboard backend, Android/Windows compatibility runtime integration, remote web-desktop sessions, authenticated server administration, and Galaxy A41/J6+ ports.

Passing host tests does not prove a real laptop boots or that a feature works with all hardware.

## Brand and credits

The supplied olfoxOS logo is in `assets/brand/`. O-foxOS and both Olliee Dev Group logo variants are included. The boot screen displays **Powered by O-foxOS**, **Secured by olfox security** and the Olliee Dev Group logo.

## License

Project code is provided under the MIT License. Bundled upstream projects, drivers, firmware and applications keep their own licenses and notices; see [docs/THIRD-PARTY.md](docs/THIRD-PARTY.md).
