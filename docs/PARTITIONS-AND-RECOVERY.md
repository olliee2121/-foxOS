# System, recovery and data layout

The planned olfoxOS disk uses GPT and separates the read-only system from encrypted user data:

| Partition | Planned use | Template format |
|---|---|---|
| EFI System | Boot loader and EFI assets | FAT32 |
| System A + verity A | Active immutable operating-system image and integrity hashes | EROFS + dm-verity |
| System B + verity B | Inactive update/rollback slot and integrity hashes | EROFS + dm-verity |
| Recovery | Rescue system, diagnostics, reinstall/repair payloads | ext4 |
| Data | Home, shared apps, Flatpak store, user files and compatibility prefixes | LUKS2 + Btrfs |

The data volume is intended to contain Btrfs subvolumes `@data`, `@home`, `@apps`, `@flatpak`, `@shared`, `@windows` and `@android`. Shared app binaries are stored once; settings and writable data are isolated per account.

## Important: templates are not an installer

`config/repart.d/` and `config/systemd/` contain design templates only. The live-image staging script places them under `/usr/share/olfoxos`, not in active `/etc/repart.d`, `/etc/crypttab` or active mount-unit directories. The **Test** mode must never change a disk. No disk writer is included in this source release.

The installer is intended to present four paths:

- **(Re)install:** ask for a target disk, show the selected target and preservation summary, validate that the disk is suitable, then install only through a signed installer service.
- **Repair:** run diagnostics when requested and offer a system-slot repair without replacing user data.
- **Test:** boot the live environment without partitioning, formatting, unlocking or writing to disks.
- **Reset:** erase the selected user's data only after clear confirmation. A system-only reset must be distinct from a full data reset.

Those interfaces are design surfaces. None of the destructive disk operations is implemented in this release.

## Recovery image design

A future installer should place a compressed, signed recovery OS image into the recovery partition. System updates may refresh the recovery image to the immediately previous known-good release, but recovery image replacement must itself be atomic, signed and verified. Reinstall and rollback should verify the manifest, image hash, verity root, target architecture and available partition capacity before changing the boot slot.

The recovery environment should offer diagnostics, copyable logs/support bundles, network checks, disk-health checks, boot-entry inspection, image verification, system-only reinstall, rollback to the last known-good slot and a separately confirmed user-data reset.

No compressed recovery OS image, installer, deployment agent or restore writer is supplied yet.
