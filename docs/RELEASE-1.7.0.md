# olfoxOS 1.7.0 development update

This update extends 1.6.0 with system health reporting, explicit user-data
backup archives, safe restore staging, and power-profile controls.

## Added

- Read-only `olfoxos-healthcheck` text and JSON reports with privacy-conscious
  defaults and an optional strict health gate.
- `olfoxos-backup` create, verify, list and staging-only restore commands.
  Archives include a SHA-256 sidecar and are checked for unsafe paths and link
  entries before extraction.
- `olfoxos-power` control over power-profiles-daemon's saver, balanced and
  performance profiles.
- Desktop launcher and CI regression tests for all three tools.

## Website control additions

- Website VM workspace with local ISO/disk import, file validation, QEMU create/start/stop/log/remove controls and a loopback-only browser API.
- Website-only NAS Control Centre with NAS ID pairing, TLS enforcement for network listeners, rootless file/share access, storage health and allowlisted user service controls.
- Cross-built NAS agent deployment bundle and a per-user local VM agent service.
- Web integration regression tests for browser scripts, origin checks, path traversal, symlinks, upload overwrite refusal and ISO signature validation.

## Not claimed

This is not a boot-tested OS release. The custom compositor, session startup, recovery image, updater rollback, complete broker, physical hardware coverage and final installer still need separate implementation and validation. The VM workspace controls QEMU locally but does not stream a VM display into the browser. The NAS website controls only the operations exposed by the rootless agent.
