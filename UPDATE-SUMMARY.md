# olfoxOS 1.5.0 update summary

This is a reliability and engineering update against the repository's existing 1.4.0 development tree. It is not a new operating-system image.

## Main improvements

- One canonical Go module namespace: `github.com/olliee2121/olfoxos`. The legacy system utilities and the AI/MCP commands now resolve internal packages from the same module.
- Build-version injection for the local AI service, including AMD64, ARM64 and RISC-V64 builds. `/api/v1/status` reports the package version instead of a hard-coded old development label.
- A single source-backed developer-package builder that runs Go unit tests, race tests, `go vet`, shell syntax checks, a headless CMake build and CTest before assembling source/tool/SDK/docs archives.
- Native CMake paths corrected to the actual tracked `sdk/ofox-win-include` and `sdk/ofox-win-source` layout.
- Release-safe C++ tests use explicit checks rather than `assert`, so test expressions still execute with `CMAKE_BUILD_TYPE=Release`.
- An OFDP client lifecycle API sends a best-effort close request when a client closes normally. The added headless integration test opens a window, attaches a shared-memory surface, commits a frame and closes it through the real local socket protocol.
- The release workflow builds 17 system utilities plus three AI/MCP tools for each of AMD64, ARM64 and RISC-V64, producing 60 Go binaries in total, alongside the host-native headless compositor and client library.
- The old 1.0 ISO-only workflow is removed. `release-packages.yml` is the canonical developer-package build and tagged-release workflow.
- Documentation has expanded to include operations, recovery, performance, native-display testing, security review, kernel policy, server operations, VM compatibility and daily-driver qualification.

## Files changed

- Root: `README.md`, `RELEASE-NOTES.md`, `VERSION`, `go.mod`, `Makefile`.
- Go source: AI entry point, MCP Notes entry point and AI server/version tests.
- Native SDK: CMake project, release-safe window-manager tests, client smoke test and client lifecycle patch.
- Build: developer-package builder, compatibility wrapper, AI build, multi-architecture AI build and user installer.
- CI: validation workflow and developer-package/release workflow.
- Docs: documentation index and engineering/operator guides.
- Website: dedicated build page linking directly to the release-package workflow.

## Verification performed locally

- AI/MCP source subset: `go test ./...`, `go test -race ./...`, and `go vet ./...` passed after the module-path unification.
- AI/MCP commands cross-compiled for Linux AMD64, ARM64 and RISC-V64 (three commands per architecture).
- Shell syntax and workflow/YAML structure are checked before packaging.
- The GitHub workflow is configured to compile and test the full native SDK once applied to the complete repository.

## Not verified here

The complete repository was inspected through the GitHub connector, but a full local clone was not available in this environment. Therefore the full-repository Go suite, the native CMake build/CTest, and the complete 60-binary package build have not been claimed as locally passed. Those checks are run by the added GitHub Actions workflow after it is pushed.

No installer ISO, recovery image, VM disk, server boot image or phone firmware is built by this patch. A passing developer build is not proof of a bootable or daily-driver OS.
