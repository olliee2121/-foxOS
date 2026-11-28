# Build reference (compatibility link)

The maintained build and release guide is [docs/BUILD-AND-RELEASE.md](../BUILD-AND-RELEASE.md).

The downloadable-package workflow is `.github/workflows/release-packages.yml`; it runs on pushes to `main`, manual dispatch and version tags. It builds source kits, cross-architecture Go utilities, the native headless ofox-win prototype, offline docs, website files and SHA-256 checksums. It does not generate a bootable installer, VM disk, server image or phone firmware.
