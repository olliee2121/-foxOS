# olfoxOS maintenance, diagnostics and recovery staging

This update adds three small tools. They are intentionally conservative and
can be used before the graphical desktop and the full recovery environment are
finished.

## Health check

`olfoxos-healthcheck` is read-only. It reports the running kernel and CPU
architecture, uptime, root filesystem capacity, available memory, failed
systemd units, NetworkManager connectivity, active VPN count, Secure Boot
state and TPM-device availability. It does not record serial numbers, MAC
addresses, Wi-Fi SSIDs or device identifiers.

```sh
olfoxos-healthcheck
olfoxos-healthcheck --strict
olfoxos-healthcheck --json
```

`--strict` returns exit status 1 when the root filesystem is at least 95% full
or when systemd reports failed units. This is a warning gate, not a diagnosis
of why a unit failed. JSON mode needs `jq`.

## User-data backup

Backups are explicit: select each folder or file with `--include`. Only paths
inside the current user's home directory are accepted. Credential folders
such as `.ssh`, `.gnupg`, `.aws`, `.azure`, `.pki`, keyrings and Google Cloud
credentials are excluded or refused. Caches, Trash and `node_modules` are
excluded to keep archives smaller. Selected trees containing symbolic links or
hard-linked files are refused so a restored archive cannot contain link-based
path escapes. Selected trees containing symbolic links or
hard-linked files are refused so a restored archive cannot contain link-based
path escapes.

```sh
olfoxos-backup create \
  --output /media/backup/olfoxos-user-data.tar.gz \
  --include "$HOME/Documents" \
  --include "$HOME/Pictures"
olfoxos-backup verify /media/backup/olfoxos-user-data.tar.gz
olfoxos-backup list /media/backup/olfoxos-user-data.tar.gz
mkdir -p "$HOME/restore-review"
olfoxos-backup restore /media/backup/olfoxos-user-data.tar.gz \
  --to "$HOME/restore-review"
```

A SHA-256 sidecar is written next to every archive. Restore refuses a non-empty
or symlinked destination, checks archive paths, rejects link entries, and
extracts only into a staging directory. It never writes directly into the
current home directory or overwrites existing files. Review the staging tree
before moving content. SHA-256 detects accidental corruption but does not
authenticate who created an archive; use trusted storage and encryption for
backups containing private material.

## Power profiles

```sh
olfoxos-power get
olfoxos-power set power-saver
olfoxos-power set balanced
olfoxos-power set performance
```

The command delegates to `power-profiles-daemon`. It does not disable core
services, unload drivers, suspend storage, change voltages or write firmware.
The selected profile depends on hardware/firmware support.

## Recovery limitations

These tools do not replace an A/B updater, signed recovery image, verified
rollback, bootloader repair or offline recovery environment. Never run `fsck`
on a mounted filesystem. Never flash an image to a disk unless its model,
capacity and device path have been checked. The USB Flasher asks for explicit
target confirmation and verifies written bytes, but a write can still destroy
data on the selected device.
