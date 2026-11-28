# Build olfoxOS 1.0.0

## Go tools

Requires Go 1.23+ and Bash.

```bash
go test ./...
go vet ./...
./scripts/build-go-tools.sh
```

Cross-compile the command tools by setting `OLFOX_GOARCH` to `arm64` or `riscv64`. This only builds the Go utilities, not a complete OS image.

## Native GTK shell

Requires GTK4 development files, GTK4 Layer Shell, CMake and Ninja. Fedora package names in the supplied builder are `gtk4-devel` and `gtk4-layer-shell-devel`.

```bash
./scripts/build-tools.sh
```

## Validation

```bash
./scripts/validate.sh
```

The script runs Go tests/vet, shell syntax checks, JSON/XML checks, package parity and security-layout assertions. If GTK development libraries are installed, it also compiles the GTK app.

## Fedora 45 KIWI image

The image is x86_64-only in this milestone. Use a Fedora 45 environment with KIWI NG and privileged image-build permissions.

```bash
./scripts/build-image.sh
```

The expected output is `dist/olfoxOS-1.0.0-x86_64-development.iso` and its SHA-256 file. This command has **not** completed in the current environment because KIWI and GTK4 development dependencies are unavailable. A generated ISO must still pass QEMU boot, installer safety and physical hardware testing.

## FydeOS host

FydeOS may not permit nested privileged containers. Use Podman/Docker when the Linux environment allows privileged builds, or run the included GitHub Actions workflow. The current developer host is not assumed to be Fedora.

## O-foxOS source-only kit

```bash
./scripts/build-o-foxos-kit.sh
```

This packages the source kit only. It never builds an O-foxOS ISO. Derivative builders should add their own branding, package profile, signing keys, repository configuration and update policy.
