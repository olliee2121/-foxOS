# olfoxOS 1.5.0 development foundation

**A Linux platform project with a custom native desktop direction, an AI-assisted workspace, explicit security boundaries and an open distribution-building base.**

olfoxOS is the curated consumer edition. O-foxOS is the source-only base for people building derivative distributions. The two editions share the Linux base and core architecture; O-foxOS intentionally has no official installer ISO.

## Project status

This repository is an active development project, not yet a daily-driver or flashable release. It contains real Go utilities, a native C++ `ofox-win` compositor prototype, a local AI assistant service, application and storage policy foundations, multi-page website sources and build tooling. The native compositor is not yet a complete interactive desktop: full input routing, persistent client lifecycle, GPU acceleration, compatibility bridges and physical-device validation remain outstanding.

No installer ISO, server boot image, VM disk or phone image is published by this development package. A compiled utility or a successful unit test does not prove that the complete OS boots.

## Editions

| Edition | Purpose | Installer |
|---|---|---|
| **olfoxOS** | Curated desktop/device experience | Planned; no verified ISO yet |
| **O-foxOS** | Source-only distribution-builder kit | None by design |
| **VM profile** | QEMU/OVMF and virtio-oriented configuration | Source profile only |
| **Server profile** | Locked-down rootless container and web-hosting configuration | Source profile only |

## What is in the source

- **ofox-win / OFDP:** native display-service prototype, server-owned rounded window decorations, bounded shared surfaces, workspace model and optional CPU-rendered DRM/KMS backend.
- **olfox AI:** local Ollama integration, optional cloud providers, Secret Service key storage and local stdio MCP connections with per-call confirmation.
- **Applications:** Flatpak-first catalogue, experimental OMPK package model and user-scoped application data.
- **Data:** encrypted backup foundations, guarded rclone-crypt sync and a design for encrypted user-data storage separate from the system image.
- **Operations:** five update-channel policy, a live upstream kernel-track report, kernel qualification rules, diagnostics, VM helpers, server profile and multi-page download/documentation site.
- **Build:** Go tests, native CMake/CTest, cross-architecture command-line builds and a GitHub Actions development-package workflow.

## Quick development

Requirements: Go version declared by `go.mod`, Python 3.9+, CMake 3.24+, a C++20 compiler, Ninja, Bash, tar, zip and SHA-256 utilities.

```sh
make test
make py-tests
make native
make check
make kernel-report
make package
```

The native display can be built headlessly without taking control of the physical display:

```sh
cmake -S sdk -B build/ofox-win -G Ninja \
  -DCMAKE_BUILD_TYPE=Debug -DOFOX_WITH_LIBDRM=OFF
cmake --build build/ofox-win --parallel
ctest --test-dir build/ofox-win --output-on-failure
```

To build release packages locally:

```sh
./scripts/package-devkit.sh
```

The output is written to `dist/`. It includes source archives, the O-foxOS customization kit, 20 Go utilities for each of AMD64/ARM64/RISC-V64 (60 total), the host-native headless compositor and client library, SDK files, docs, a build manifest and SHA-256 checksums. The package script also collects an informational kernel.org stable/mainline/LTS report when the network is available. The report never installs a kernel. The package script does not make an installer ISO.

## GitHub Actions build

Every push to `main`, pull request and manual workflow run executes the validation/build workflow. It verifies the canonical Go module namespace, runs Go unit/race tests and static analysis, compiles the native display service and client in headless mode, executes CTest (including a real local-socket client/server smoke test), builds the developer packages and uploads them as a workflow artifact. Pushing a version tag such as `v1.5.0` also publishes those verified package outputs as a GitHub Release.

See [Build and release](docs/BUILD-AND-RELEASE.md) and [the Actions build page](website/build/index.html). An Actions artifact is a development package, not an installer image.

## Security rules

- Third-party apps never receive unrestricted system/root permissions.
- Privileged operations must use fixed, narrowly scoped broker methods with authorization and audit logging.
- AI output is untrusted data. MCP tool calls require explicit user confirmation; MCP itself is not a sandbox.
- Cloud keys belong in the signed-in user's Secret Service, never in the repository or ordinary settings files.
- System updates and recovery must be separate from app installation and must preserve user data unless the user explicitly selects a reset.
- System images, boot metadata, recovery contents and signing secrets are never eligible for cloud sync.

## Daily-driver gate

Read [Daily-driver qualification](docs/DAILY-DRIVER-QUALIFICATION.md). Before calling this ready for everyday use, the project must pass installer, encrypted storage, Secure Boot/TPM, rollback/recovery, app isolation, accessibility, network, graphics, audio, suspend/resume and real hardware tests on named reference devices.

## Documentation

Start at [the documentation index](docs/INDEX.md). It links the architecture, security, app model, AI/MCP operations, storage/recovery, release channels, native display development, server operations, VM compatibility and hardware test plan.

## Credits and license

Developed by **Olliee Development Group**. Project code uses the MIT License unless a file or bundled upstream component states otherwise. Third-party projects retain their own licenses and notices.
