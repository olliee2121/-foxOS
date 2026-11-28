# Storage, encryption and recovery operations

## Intended layout

The design separates immutable operating-system content from user data:

- EFI System Partition: firmware boot files and signed boot artifacts.
- System A: read-only system image and its integrity metadata.
- System B: alternate read-only system image and integrity metadata.
- Recovery: independently bootable recovery environment and a cached, signed system image.
- Data: LUKS2-encrypted user volume containing accounts, shared app files, app caches, settings, documents and user backups.

The exact partition GUIDs, filesystem formats and size policy must be defined by the installer release. The current repository includes configuration templates and layout documentation; they are not permission to run a production disk writer.

## Security boundaries

Hiding the system partition in a file manager is only a usability choice. The real protection comes from read-only mounts, correct ownership and modes, SELinux, verified boot, dm-verity, encrypted user data and privileged operations exposed through a narrow service. Ordinary apps must not be able to mount, format or rewrite system partitions.

## Upgrade flow

1. Verify signed update metadata and artifact signatures.
2. Download to a staging area and verify architecture, version, sizes and hashes.
3. Write only to the inactive system slot.
4. Preserve the active known-good slot.
5. Set a one-time boot attempt for the new slot.
6. Run boot health checks and mark the slot good only after they pass.
7. On failure, return to the previous slot and preserve Data.

The update client must fail closed if the privileged deployment service is missing. A client-side status message must never pretend that an update was deployed.

## Recovery operations

Recovery should have separate actions with separate consequences:

- **Repair system:** replace damaged system files/slot while preserving Data.
- **Rollback:** select the last known-good system slot.
- **Reinstall system:** reinstall a verified system image while retaining accounts and user files.
- **Reset user data:** explicitly delete or recreate user data after a prominent confirmation.
- **Diagnostics:** collect boot, storage, hardware and update information into a copyable support bundle.

The UI must show the target disk, affected partition and data-retention behavior before any destructive operation. If the device cannot prove which partition is Data, the action must stop rather than guess.

## Emergency free-space reserve

A reserved free-space area can help the system recover from low-space conditions, but it is not a substitute for capacity planning. It should be released only for essential logs, update metadata and recovery operations, never to hide ordinary app overuse. Re-create the reserve only after a healthy free-space threshold returns. The implementation must be tested against filesystem snapshots, quotas, encryption and abrupt power loss.

## Backup and cloud sync

Backups contain selected user data only. They must exclude system images, boot metadata, recovery images, application executables and update signing material. Restore should stage into a new location first, reject links and special files, verify the archive, and refuse to overwrite an existing destination without a separate explicit action.

Cloud sync must use an authenticated encrypted remote and a clear local folder selection. A crypt remote protects cloud object contents; it does not make an unsafe local sync path safe. Never store OAuth credentials or encryption passwords in the repository.

## Current status

The production installer, partition writer, TPM enrollment, signed UKI chain, active A/B deployer and recovery restore engine are not complete. Do not test these templates against a machine containing important data.
