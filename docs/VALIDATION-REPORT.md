# olfoxOS 1.7.0 validation report

Date: 28 November 2026

## Checks performed on the update sources

- `bash -n` passed for all shell scripts in the update bundle.
- `node --check` passed for `website/vm/app.js` and `website/nas/app.js`.
- The two workflow YAML files parsed successfully.
- Go tests with the race detector and `go vet` passed for the new NAS package, VM web API package and both agent commands in an isolated module harness.
- VM web API tests covered exact-origin and loopback checks, session-token protection, ISO-9660 signature validation and rejection of invalid ISO uploads.
- NAS agent tests covered token authentication, exact-origin checks, private-network CORS preflight, share path traversal, symlink rejection, file upload/no-overwrite and the user-service allowlist.
- `scripts/build-web-agents.sh` ran in the isolated harness and cross-compiled NAS agent outputs for AMD64, ARM64 and RISC-V64. Its archive checksum and tar integrity were checked.

## Limits of this report

The isolated harness used a small test double for the existing VM manager because a complete checkout of the repository was not available in the local build environment. The production web API is written against the real `internal/vm.Manager` API inspected in the repository, but the complete repository build, full CI workflow, real QEMU disk conversion and a hardware-backed VM session have not been run here.

No complete olfoxOS ISO was generated or boot-tested. No physical NAS, production TLS certificate, production website origin or real storage array was available for end-to-end testing. GitHub Actions has not run this update because the GitHub connector refused write access and no commit was pushed.

A successful local package test is not a claim that the full desktop is daily-driver ready.
