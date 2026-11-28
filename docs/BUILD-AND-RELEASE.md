# Build and release engineering

This guide describes the source and developer-kit build. It does not claim that a complete installer image can currently be produced or installed.

## Build outputs

The package build is intended to produce:

- an olfoxOS source snapshot (ZIP and TAR.GZ);
- an O-foxOS source-only derivative kit;
- Linux command-line tools for AMD64, ARM64 and RISC-V64;
- a host-native `ofox-win` prototype and its client library;
- a complete development kit containing source, tools, SDK and documentation;
- an offline documentation archive and a static website deployment archive;
- a SHA-256 manifest and a machine-readable build manifest.

The cross-compiled Go utilities are command-line tools. They are not operating-system images. The native compositor is built for the CI host architecture unless a separate, verified cross-toolchain is provided.

## Host prerequisites

Required:

- Go 1.23 or newer;
- Python 3.9 or newer (kernel metadata parser tests and report);
- CMake 3.24 or newer;
- a C++20 compiler;
- Ninja or Make;
- `tar`, `gzip`, `zip`, `sha256sum` and Bash.

Optional: `libdrm` development headers enable the experimental DRM/KMS backend. Without them, the native compositor can be built in headless mode for protocol and rendering tests.

On Fedora, the relevant packages are normally available as `golang`, `python3`, `gcc-c++`, `cmake`, `ninja-build`, `pkgconf-pkg-config`, `libdrm-devel`, `tar`, `gzip`, `zip` and `coreutils`. On Ubuntu, use `golang`, `python3`, `g++`, `cmake`, `ninja-build`, `libdrm-dev`, `pkg-config`, `tar`, `gzip`, `zip` and `coreutils`.

## Local verification

Run from the repository root:

```sh
go test ./...
go test -race ./...
go vet ./...
python3 -m unittest discover -s scripts/tests -v
find scripts sdk/tests -type f -name '*.sh' -print0 | xargs -0 -r -n1 bash -n
```

Build and test the native display SDK:

```sh
cmake -S sdk -B build/sdk -G Ninja \
  -DCMAKE_BUILD_TYPE=Release -DOFOX_WITH_LIBDRM=OFF
cmake --build build/sdk --parallel
ctest --test-dir build/sdk --output-on-failure --no-tests=error
```

Use `-DOFOX_WITH_LIBDRM=ON` on a host with libdrm development headers. A successful compile does not prove that the current user session can acquire DRM master or that the hardware scanout path works.

## Build downloadable developer packages

```sh
./scripts/package-devkit.sh
```

The script builds 20 Go utilities for each target (17 system tools plus three AI/MCP commands, 60 binaries total), builds the native SDK for the CI host, runs CTest, refreshes the optional upstream kernel-track report, stages the developer kit, writes a machine-readable manifest and produces SHA-256 checksums. Set `OLFOX_VERSION` to override the version string, for example:

```sh
OLFOX_VERSION=1.5.0-rc1 ./scripts/package-devkit.sh
```

Build products are written under `dist/`. The script never creates a disk partition, modifies a bootloader, enrolls Secure Boot keys or writes to a physical disk.

## Upstream kernel metadata

To refresh the informational upstream kernel report:

```sh
python3 scripts/query-kernel-tracks.py --output dist/kernel-tracks.json
```

This queries the official kernel.org release feed. It is not a kernel build or installation step; promotion still requires olfoxOS hardware qualification and rollback tests. See [Kernel tracks](KERNEL-TRACK-REPORT.md).

## GitHub Actions

`.github/workflows/release-packages.yml` runs on pushes to `main`, pull requests, tag pushes matching `v*`, and manual dispatch. The build job has read-only repository permission. It verifies the module namespace, runs Go unit/race/static checks, Python metadata tests, shell syntax, the native CMake build and CTest (including the OFDP client/server smoke test), then runs the developer-package script and uploads archives, checksums and manifests as a workflow artifact.

When a `v*` tag is pushed, a separate release job receives only the completed build artifact and publishes those files to a GitHub Release. Only that release job receives `contents: write`. A normal push to `main` does not publish a public release or overwrite existing release assets.

To trigger a tagged release after reviewing the workflow run:

```sh
git tag -a v1.5.0 -m "olfoxOS 1.5.0"
git push origin v1.5.0
```

Do not create a release tag until the version, changelog, source tree and known limitations have been reviewed.

## Artifact integrity

Verify the checksum manifest after downloading:

```sh
sha256sum --check olfoxOS-*-SHA256SUMS.txt
```

The manifest detects accidental corruption. It is not a publisher signature. Authenticity for stable releases requires a separate signing key, signature verification policy and published key-rotation/revocation procedure. Private signing keys must never be stored in this repository or as ordinary build artifacts.

## CI and release permissions

The build workflow should use the minimum permissions required. Pull-request and regular build jobs need only `contents: read`. The release job receives `contents: write` only because it uploads release assets. Third-party actions should be pinned to reviewed versions or immutable commit SHAs before production use.

## What this build does not produce

The developer-kit pipeline does not produce a verified consumer installer, recovery partition image, A/B system image, VM disk, server ISO, Android APK or phone firmware. Those require separate build definitions, boot tests, signing and hardware qualification. The obsolete 1.0 ISO-only workflow is removed; no image-build workflow is currently claimed.
