# olfoxOS 1.4.0 build and documentation update

This update prepares the existing 1.4.0 repository for repeatable GitHub Actions developer-package builds.

- Adds a dedicated GitHub Actions package workflow for `main`, manual builds and `v*` release tags.
- Adds a build script for the Go command-line tools on AMD64, ARM64 and RISC-V64.
- Builds and tests the native ofox-win prototype in headless mode on the GitHub runner.
- Adds source, O-foxOS, documentation, website, SDK and complete developer-kit archives with SHA-256 checksums and a build manifest.
- Fixes the SDK CMake source/include paths to match the tracked repository structure.
- Adds a native window-manager regression test.
- Adds expanded docs for application isolation, storage/recovery, kernel channels, native apps, server operations, VM/compatibility, daily-driver qualification, release engineering and contributing.

No installer ISO, server image, VM disk or phone image is claimed.
