# olfoxOS 1.7.0 development foundation

**A Linux platform project with a custom native desktop direction, guarded system integration, local AI foundations and an open distribution-building base.**

olfoxOS is the curated consumer edition. O-foxOS is the source-only base for people building derivative distributions. The two editions share the Linux base and core architecture; O-foxOS intentionally has no official installer ISO.

## Project status

This repository is an active development project, not yet a daily-driver or flashable release. It contains real Go utilities, a native C++ `ofox-win` compositor prototype, a local AI assistant service, application and storage policy foundations, multi-page website sources and build tooling. The native compositor is not yet a complete interactive desktop: full input routing, persistent client lifecycle, GPU acceleration, compatibility bridges and physical-device validation remain outstanding.

No verified olfoxOS installer ISO, server boot image, VM disk or phone image is published by this cloud developer-package pipeline. A compiled utility or successful unit test does not prove that the complete OS boots.

## Editions

| Edition | Purpose | Installer |
|---|---|---|
| **olfoxOS** | Curated desktop/device experience | Planned; no verified ISO yet |
| **O-foxOS** | Source-only distribution-builder kit | None by design |
| **VM profile** | QEMU/OVMF and virtio-oriented configuration | Source profile only |
| **Server profile** | Locked-down rootless container and web-hosting configuration | Source profile only |

## Current integrations

- **USB Flasher:** Java 21+ desktop UI for ISO/IMG/RAW and OFXIMG files, USB-device discovery, typed target confirmation and read-back verification. Linux uses a native C++20 block writer with independent target checks; Windows uses an elevated PowerShell helper. macOS device discovery is not implemented.
- **OFXIMG:** compact streaming container with a 64-byte header, zlib/DEFLATE payload and SHA-256 integrity check. The bundled demo is a clearly marked non-bootable 2 MiB test fixture, not an operating-system disk.
- **VPN Manager:** Java desktop UI plus an unprivileged NetworkManager backend. It imports standard WireGuard `.conf` and OpenVPN `.ovpn` profiles, including profile files exported from Proton VPN. It does not sign in to provider accounts or replace provider-owned features such as subscriptions, server selection or kill switches.
- **Browser integration:** the Firefox-based `olfox` launcher validates profile names, supports HTTP/HTTPS, uses separate user profiles, and deletes temporary private/webapp profiles on exit. The system-bridge JSON is a permission contract, not an enforcement service; the full browser-to-system broker is still unfinished.
- **Kernel and drivers:** a Kconfig feature fragment, a config validator, runtime hardening sysctls and a hardware/firmware diagnostic report. These do not constitute a newly compiled kernel or newly written hardware drivers. Each device driver still needs hardware-specific tests.
- **Network:** NetworkManager profile management, OpenVPN plugin packages, WireGuard tooling and Wi-Fi scan MAC randomization configuration.

## Quick development

Requirements: Go version declared by `go.mod`, Python 3.9+, CMake 3.24+, a C++20 compiler and Ninja, Bash, tar/zip/SHA-256 utilities, and Java 21+ for the Java desktop tools.

```bash
make test
make py-tests
make native
make check
make kernel-report
bash scripts/build-java-runtime.sh
bash scripts/build-usb-flasher.sh
bash scripts/build-vpn-manager.sh
bash scripts/build-web-agents.sh
bash tests/test-web-control.sh
bash tests/test-vpn-wrapper.sh
bash tests/test-browser-launcher.sh
bash tests/test-kernel-config.sh
bash scripts/package-devkit.sh
```

The native display can be built headlessly without taking control of the physical display:

```bash
cmake -S sdk -B build/ofox-win -G Ninja \
  -DCMAKE_BUILD_TYPE=Debug -DOFOX_WITH_LIBDRM=OFF
cmake --build build/ofox-win --parallel
ctest --test-dir build/ofox-win --output-on-failure
```

USB Flasher and VPN Manager outputs are written to `dist/usb-flasher/` and `dist/vpn-manager/`. The final OS uses a trimmed `jlink` Java desktop runtime in `dist/java-runtime/` instead of installing a full JDK/JRE. Use the USB Flasher `.tar.gz` bundle on Linux to preserve native helper execute permissions; use the `.zip` bundle for Windows. The USB Flasher demo is intentionally non-bootable. OFXIMG checksums detect corruption but do not authenticate the publisher; only use images from sources you trust.

## GitHub Actions build

Every push to `main`, pull request and manual workflow run executes validation and builds downloadable developer packages. The workflow uses Node.js 24-compatible actions, disables setup-go caching while `go.sum` is absent, calls shell scripts through Bash, tests the Java/C++ flasher and VPN manager, runs Go unit/race tests and static analysis, compiles the native display prototype and uploads package artifacts. Pushing a version tag such as `v1.7.0` also publishes those verified package outputs as a GitHub Release.

See [Cloud build and release](docs/CLOUD-BUILD-AND-RELEASE.md) and [USB Flasher](docs/USB-FLASHER.md). The cloud workflow builds developer packages, not an installer image.

## Website VM and NAS control

The project website includes a **VM Workspace** and a **website-only NAS Control Centre**. VM Workspace uses a per-user local `olfox-vm-agent` bound to `127.0.0.1:9418`: choose an ISO or virtual disk file from the computer, upload it to private VM storage, create a QEMU VM, and manage its state and logs. Installer ISOs are checked for an ISO-9660 descriptor; virtual disks are probed with `qemu-img`, then imported disks are converted to qcow2. Uploads are limited to 16 GiB and virtual disk size to 256 GiB. VM display windows still run locally, not in the browser.

NAS Control exists **only on the website**. There is no NAS manager desktop app or OS Settings page. Each NAS runs the optional rootless `olfox-nas-agent` and is paired from the website using a one-time token. The website can inspect host/storage status, browse configured shares, upload/download files, and start/stop explicitly allowlisted user-level systemd services. The NAS agent rejects symlink/path traversal and file overwrites, has no arbitrary shell, delete-file, format-disk or shutdown endpoint, requires TLS for non-loopback access, and accepts only the exact website origin. Pairing tokens remain in browser memory and are not written to localStorage. See [Website VM and NAS control](docs/WEB-CONTROL.md).

Build the web agents with:

```bash
bash scripts/build-web-agents.sh
```

This produces a local VM agent and Linux NAS-agent binaries for AMD64, ARM64 and RISC-V64, plus a separate web-control-agent archive. The NAS agent is not staged into the consumer desktop image; it is a separate NAS deployment component.

## Kernel and hardware qualification

`config/kernel/olfoxos-desktop.fragment` is merged into a supported kernel source config, then checked using `scripts/check-kernel-config.sh`. `scripts/apply-kernel-fragment.sh` merges the fragment into an existing kernel tree and runs `olddefconfig`; it does not compile or install a kernel. Use `scripts/olfoxos-hardware-report.sh` to collect device/driver/firmware diagnostics, and redact serial numbers and other identifying details before sharing reports.

The desktop baseline includes cgroups, namespaces, seccomp, eBPF, Landlock/Yama, encrypted/verified block-device mappings, overlay/FUSE/SquashFS, ZRAM, NVMe, USB/UAS/HID, Wi-Fi, WireGuard, nftables, DRM/KMS, common GPU drivers, audio and EFI. Hardware support is not complete until each device family passes probe/remove, suspend/resume, error recovery, firmware and physical-device tests.

## Security rules

- Third-party apps never receive unrestricted system/root permissions.
- Privileged operations must use fixed, narrowly scoped broker methods with authorization and audit logging.
- AI output is untrusted data. MCP tool calls require explicit user confirmation; MCP itself is not a sandbox.
- Cloud keys belong in the signed-in user's Secret Service, never in the repository or ordinary settings files.
- Browser content never receives raw block-device, shell, password-vault or VPN-key access.
- System updates and recovery must be separate from app installation and must preserve user data unless the user explicitly selects a reset.
- System images, boot metadata, recovery contents and signing secrets are never eligible for cloud sync.

## Daily-driver gate

Read [Daily-driver qualification](docs/DAILY-DRIVER-QUALIFICATION.md). Before calling this ready for everyday use, the project must pass installer, encrypted storage, Secure Boot/TPM, rollback/recovery, app isolation, accessibility, network, graphics, audio, suspend/resume and real hardware tests on named reference devices.

## Documentation

Start at [the documentation index](docs/INDEX.md). It links the architecture, security, app model, AI/MCP operations, storage/recovery, release channels, native display development, server operations, VM compatibility and hardware test plan.

## Credits and license

Developed by **Olliee Development Group**. Project code uses the MIT License unless a file or bundled upstream component states otherwise. Third-party projects retain their own licenses and notices.
