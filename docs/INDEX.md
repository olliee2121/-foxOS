# olfoxOS documentation index

This index separates user-facing operation guides from developer, architecture and release-engineering references. Read `docs/IMPLEMENTATION-STATUS.md` before treating a design or command-line prototype as a production feature.

## Start here

- [Project architecture](ARCHITECTURE.md): editions, boot, data model, desktop, browser, compatibility and update architecture.
- [Implementation status](IMPLEMENTATION-STATUS.md): implemented, partial and not-yet-built components.
- [Build and release](BUILD-AND-RELEASE.md): local builds, GitHub Actions, artifacts and release tags.
- [Daily-driver qualification](DAILY-DRIVER-QUALIFICATION.md): acceptance gates before everyday use.
- [Third-party notices](THIRD-PARTY.md): upstream software and license boundaries.

## Security and data

- [Security model](SECURITY-MODEL.md): trust boundaries, application permissions, privileged helpers and threat model.
- [Application isolation](APPLICATION-ISOLATION.md): package sources, user identities, filesystem access and permission review.
- [Storage and recovery](STORAGE-AND-RECOVERY-OPERATIONS.md): system slots, encrypted data, recovery, backup and rollback.
- [Dashboard design](DASHBOARD.md): remote-management trust model and the requirements for a real backend.

## Desktop and developer platform

- [Ofox Display Protocol](../sdk/OFDP-PROTOCOL.md): packet and local IPC overview.
- [ofox-win implementation](../sdk/OFOX-WIN.md): compositor prototype, build instructions and current limits.
- [Native app development](NATIVE-APP-DEVELOPMENT.md): SDK structure, client model and test workflow.
- [Theme and interface guidelines](THEMES-AND-UI.md): visual system, theme data and accessibility.

## Operations and compatibility

- [Server edition operations](SERVER-EDITION-OPERATIONS.md): rootless containers, host routing, TLS and site directories.
- [VM and compatibility testing](VM-AND-COMPATIBILITY.md): QEMU, guest tools and architecture translation caveats.
- [Kernel and release channels](KERNEL-AND-CHANNELS.md): five channels, promotion gates and kernel selection rules.
- [Hardware test plan](HARDWARE-TEST.md): device matrix and evidence to collect.
- [Troubleshooting](TROUBLESHOOTING.md): diagnostic collection and common build failures.

## Contribution rule

Document the actual implementation state. A manifest, mock interface, package list, design page or cross-compiled binary is not proof that a complete end-user feature works. Every claim should identify its test method and hardware/software scope.
