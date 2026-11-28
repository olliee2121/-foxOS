# olfoxOS operations handbook

**Audience:** users and support contributors testing development builds. This handbook is not a substitute for the recovery implementation or a production administrator manual.

## Before testing a development build

- Keep a separate copy of important files on another device or drive.
- Do not install an unverified image onto the only computer you rely on.
- Use a disposable VM or a spare test disk first.
- Record the build version, Git commit, device model, firmware mode and image checksum.
- Keep a known-good operating system and a tested recovery route available.

## Daily checks

1. Check the current channel and exact build identifier.
2. Review pending system updates in Settings. Application updates and system-image updates are separate operations.
3. Confirm that the most recent user-data backup completed and that its destination is available.
4. Review disk usage and verify the emergency reserve is healthy. A reserve file is not a replacement for normal free-space management.
5. Review the security page for disabled protections or missing firmware support.
6. Export a diagnostics bundle after a reproducible failure, not continuously in the background.

## Updates

Stable is the intended default. Unstable, Experimental, Dev and Beta builds may regress. Before switching channels, read the release notes, ensure a current backup exists, and verify that the previous bootable system slot is retained. The channel-selection UI must explain risk and require explicit confirmation.

An update is not complete merely because files downloaded. The inactive system slot must be verified, booted, health-checked and committed. If the deployment service is not available, the updater must stop without writing the system partition.

## Backup and restore

- Back up user documents, app settings and selected shared folders.
- Keep recovery keys separately from the encrypted backup.
- Test restores into a new directory before relying on the backup.
- Do not sync system slots, boot metadata, recovery files, signing keys or TPM material.
- Treat a cloud `crypt` remote as a second encrypted copy, not as the only backup.

## Copyable support report

A support bundle should include: olfoxOS version, Git commit, architecture, device model, firmware mode, kernel version, compositor backend, display mode, update channel, recent boot result, service status, last relevant error messages and free disk space. It should exclude passwords, API keys, OAuth tokens, private notes and document contents by default.

Before sharing a bundle, inspect it locally. Redaction should be explicit and visible, not assumed.

## Incident handling

For suspected data loss, encryption failure, broken rollback, privilege escalation or an unexpected network listener:

1. Stop further updates or filesystem maintenance.
2. Preserve relevant logs and the exact build identifier.
3. Do not attempt repeated destructive repair operations.
4. Use a known-good recovery medium only after confirming the target disk and data-preservation intention.
5. File a security issue privately when it could expose another user's data or system integrity.

## Support boundaries

The current development branch does not yet include a production installer, data-preserving recovery writer, complete A/B update service, TPM enrollment flow or supported hardware matrix. The runbooks describe required behavior; they do not imply that these operations are already available.
