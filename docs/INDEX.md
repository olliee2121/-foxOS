# olfoxOS documentation index

This index distinguishes current implementation from design intent. A feature described by a manifest, screenshot, UI page or source prototype is not automatically a working end-user capability. Check [Implementation status](IMPLEMENTATION-STATUS.md) before relying on any component.

## Start here

- [Project architecture](ARCHITECTURE.md): editions, boot, data model, native desktop and update architecture.
- [Implementation status](IMPLEMENTATION-STATUS.md): implemented, partial, integration-required and unverified components.
- [Build and release](BUILD-AND-RELEASE.md): local build, CI workflow, artifacts and release tags.
- [Development guide](DEVELOPMENT-GUIDE.md): repository setup and day-to-day contribution loop.
- [Daily-driver qualification](DAILY-DRIVER-QUALIFICATION.md): conditions required before everyday use.
- [Release notes](../RELEASE-NOTES.md): what changed in this development milestone.

## Security and applications

- [Security model](SECURITY-MODEL.md): trust boundaries and privileged operations.
- [Application isolation](APPLICATION-ISOLATION.md): app identity, storage, permissions and sandbox boundaries.
- [App model](APP-MODEL.md): app formats, shared installs and per-account state.
- [AI assistant security](AI-SECURITY.md): local API, cloud credentials and AI trust boundaries.
- [MCP integration](MCP-INTEGRATION.md): local server registration, tool review and approval model.
- [Security review checklist](SECURITY-REVIEW-CHECKLIST.md): release-time review gates.

## Desktop and interface

- [Native ofox-win display testing](NATIVE-DISPLAY-TESTING.md): headless test procedure and physical-display gates.
- [Native application development](NATIVE-APP-DEVELOPMENT.md): OFDP SDK and client development.
- [Ofox Display Protocol](../sdk/OFDP-PROTOCOL.md): packet and local IPC overview.
- [ofox-win implementation](../sdk/OFOX-WIN.md): compositor prototype and current limitations.
- [Themes and UI guidelines](THEMES-AND-UI.md): visual system, theme data and accessibility.
- [Desktop integration](DESKTOP-INTEGRATION.md): shell, services and application entry points.

## Storage and operations

- [Storage and recovery operations](STORAGE-AND-RECOVERY-OPERATIONS.md): system slots, encrypted data and backup boundaries.
- [Recovery runbook](RECOVERY-RUNBOOK.md): safe diagnosis, restore requirements and rollback tests.
- [Operations handbook](OPERATIONS-HANDBOOK.md): routine updates, support bundles and backup checks.
- [Performance testing](PERFORMANCE-TESTING.md): reproducible memory, startup, power and thermal measurements.
- [Kernel and release channels](KERNEL-AND-CHANNELS.md): five channels, promotion gates and kernel policy.
- [Upstream kernel report](KERNEL-TRACK-REPORT.md): refresh current stable, mainline and active LTS metadata without installing a kernel.
- [Hardware test plan](HARDWARE-TEST.md): device matrix and evidence to collect.
- [Troubleshooting](TROUBLESHOOTING.md): common build and runtime problems.

## Compatibility and specialized editions

- [Server edition operations](SERVER-EDITION-OPERATIONS.md): rootless containers, host routing and TLS.
- [VM and compatibility testing](VM-AND-COMPATIBILITY.md): QEMU, guest tools and architecture translation caveats.
- [TV and mobile](TV-AND-MOBILE.md): non-desktop form factors and current limits.
- [Cloud keys](CLOUD-KEYS.md): API credential handling.
- [Model guide](MODEL-GUIDE.md): local model selection and resource planning.

## Contributing

Document the actual implementation state. Every claim should state its test method and hardware/software scope. Do not mark a feature complete because a screenshot, mock interface, package manifest or cross-compiled binary exists.
