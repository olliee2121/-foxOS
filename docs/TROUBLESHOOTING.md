# Troubleshooting and diagnostics

## Before collecting logs

Record the olfoxOS version, Git commit, update channel, architecture, kernel version, firmware mode, display backend and the exact operation that failed. Include whether the problem repeats after a reboot. Do not include passwords, API keys, OAuth tokens, private keys or personal files in a support report.

## Go checks

```sh
go test ./...
go test -race ./...
go vet ./...
```

A failing package test should be reproduced with:

```sh
go test -run 'TestName' -count=1 ./path/to/package
```

## Native SDK checks

```sh
cmake -S sdk -B build/sdk -G Ninja -DCMAKE_BUILD_TYPE=Debug -DOFOX_WITH_LIBDRM=OFF
cmake --build build/sdk --parallel
ctest --test-dir build/sdk --output-on-failure
```

If CMake reports a missing compiler or build tool, install the C++20 compiler, CMake and Ninja. If a link error mentions DRM symbols, use the headless configuration above or install the matching libdrm development package.

## Window service

Start with `--backend headless` and a temporary socket path. Do not request KMS output from a running desktop session unless the seat/device handoff is correctly configured. A screenshot-render test verifies rendering only; it does not prove the full desktop input loop or app lifecycle.

## Package build

```sh
./scripts/package-devkit.sh
```

The script requires Go, CMake, a C++20 compiler, tar/gzip, zip and sha256sum. The build manifest explains which components were built and explicitly records that no bootable system image was generated.

## Collecting a support report

Prefer the built-in diagnostics bundle when available. Review it before sharing. Remove hostnames, usernames, serial numbers, network names and private paths unless they are necessary to reproduce the bug. Keep the original raw logs locally in case maintainers ask for a specific excerpt.

## Safe fallback

If an update fails, use the known-good boot slot or recovery environment. Do not run guessed partition commands, format disks, disable encryption or delete unknown system files as a troubleshooting shortcut. If recovery cannot identify the correct target partition, stop and preserve the device state for diagnosis.
