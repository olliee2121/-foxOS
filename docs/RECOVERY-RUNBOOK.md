# Recovery and rollback runbook

## Important status

The repository currently contains recovery partition templates and client-side status/verification code. It does **not** yet contain the complete production partition writer, recovery operating-system payload, data-preserving restore engine or verified A/B slot deployment service. Do not treat the commands or diagrams in this document as permission to repartition a real disk.

## Intended partition roles

| Partition | Purpose | Update policy |
|---|---|---|
| EFI System | Firmware boot files and signed boot chain | Managed only by the boot updater |
| System A + verity | Read-only system image and integrity tree | Updated only while inactive |
| System B + verity | Alternate read-only system image and integrity tree | Updated only while inactive |
| Recovery | Signed recovery image and restore tools | Protected from ordinary apps and cloud sync |
| Data | Encrypted user files, app binaries and account data | Preserved by system reinstall |

The partition layout is a design template until the installer has been implemented and tested. A recovery image must be signed and hash-verified before it is trusted.

## Required recovery choices

- **Repair:** diagnose and attempt non-destructive boot repair first.
- **Rollback:** select the last known-good signed system slot; do not rewrite user data.
- **Reinstall system:** replace system slots while preserving encrypted Data and user accounts.
- **Reset data:** explicitly erase user data only after a clear confirmation and a verified backup warning.
- **Test:** run diagnostics without writing to disk.

These paths must not be conflated. A system reinstall is not a factory reset.

## Safe validation sequence

1. Test the recovery UI in a VM with a disposable virtual disk.
2. Verify target-disk identity and size before any write.
3. Verify signatures and hashes of the recovery image.
4. Simulate interrupted writes and power loss.
5. Verify the previously working slot remains bootable.
6. Verify Data is not mounted read-write by the system image updater.
7. Verify user accounts, app data and encryption metadata survive system reinstall.
8. Test reset only on a disposable disk, with explicit confirmation and a clear audit event.
9. Verify the device can recover if the TPM is cleared or unavailable, using the separately stored recovery key.

## Rollback conditions

Automatic rollback is required when the new slot fails boot-health checks, the root filesystem integrity check fails, essential services fail repeatedly, or the update transaction cannot be committed safely. A rollback must retain logs and the failed slot for diagnosis without automatically retrying the same bad update.

## Never do this during recovery development

- Never test destructive repartitioning on the only copy of user data.
- Never store a TPM recovery key in the same encrypted volume it unlocks.
- Never let a regular file manager or third-party application write system/recovery partitions.
- Never synchronize recovery data or signing keys to consumer cloud storage.
- Never report success until the resulting boot and data-preservation checks complete.
