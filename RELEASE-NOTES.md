# olfoxOS 1.5.0 development foundation

This is a development-tooling and reliability milestone. It improves how the existing source is tested, packaged, documented and built through GitHub Actions.

## Highlights

- Corrected the native SDK CMake source/include paths to match the tracked repository layout.
- Unified the Go module namespace so the original OS utilities and newer AI/MCP commands resolve the same internal packages.
- Added version injection to the AI service build, so `/api/v1/status` reports the package version instead of a stale development string.
- Added non-assert-based C++ regression tests that still execute in Release builds.
- Added a reproducible package script that builds all source-backed Go tools for AMD64, ARM64 and RISC-V64, plus the three AI/MCP utilities for each target.
- Added a headless CMake/CTest build of `ofox-win` and the `ofox-ui-client` library.
- Added a client lifecycle API and a socket-based headless integration test covering window creation, surface attachment, frame commit and clean close.
- Added a GitHub Actions workflow for every `main` push, pull request, manual build and version tag. Tagged builds publish actual developer packages as a GitHub Release.
- Added a kernel.org metadata report for current stable, mainline and active LTS tracks, with offline parser tests. It is informational only and never installs a kernel.
- Removed the obsolete 1.0 ISO-only workflow; `release-packages.yml` is now the canonical development-package build and release workflow.
- Replaced the stale package-release script with a compatibility wrapper around the canonical package-devkit script.
- Added an operations handbook, daily-driver qualification matrix, native-display testing guide, release engineering guide, recovery runbook, performance measurement guide, security review checklist and documentation index.
- Added a dedicated website page explaining how GitHub builds and release downloads work.

## Validation boundaries

The build workflow tests the Go code and headless native compositor source. It does not compose or boot the complete Linux image. There is no verified installer ISO, recovery partition image, server boot image, VM disk or Android phone image in this release.

`ofox-win` remains an early prototype. CTest validates its current window-manager core only; it does not demonstrate a complete interactive desktop, working physical input, GPU acceleration or hardware compatibility.
