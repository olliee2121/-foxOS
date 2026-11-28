# olfoxOS 1.0 security model

## Security invariants

1. Third-party apps never receive system privileges.
2. No app can request root, kernel, repository administration, user creation, system update, disk formatting or arbitrary system-file access.
3. System updates are signed OS operations and are separate from app-store operations.
4. User-data sync never includes system images, boot data, recovery images or machine signing keys.
5. Dangerous storage operations require a future local installer/recovery service and explicit confirmation. The live image is not allowed to repartition or unlock a disk automatically.
6. No credential, update private key, repository signing private key or device master key is included in the repository.

## App permission model

`internal/permissions` defines user-scoped capabilities, such as selected-file access, network, notifications, clipboard, camera, microphone, screen capture, gamepad, Bluetooth and selected USB. Grants are per account. It rejects administrative, kernel, repository, account and storage-management permissions. The user permission store has private file/directory permissions.

This Go policy library is not a complete sandbox. Before a production release, app processes must be launched under enforceable per-app SELinux policy, Flatpak/bubblewrap namespaces and portals. An app's requested permissions must be checked before its desktop entry is launched, not merely shown in a settings page.

## Privileged package manager

`fox-appctl` runs only as root and has a fixed command allowlist:

- install a fixed Flathub ref into the system Flatpak store;
- verify and store a signed OMPK package archive;
- remove a shared Flatpak or OMPK package using its validated identifier.

It does not accept a generic command, shell fragment, destination path or package-provided install script. OMPK payload extraction/launch is not enabled. Package install authorization does not pass root privileges to the installed application.

## Olfox trusted integration

Olfox is the sole built-in app allowed to request a small set of integration capabilities such as registering the system web handler, opening web links and launching system web apps. Those capabilities are planned to be mediated by a local privileged service. Olfox is not granted a root shell, direct disk writer, unrestricted file traversal or arbitrary command execution.

The current `fox-appctl` does not implement that browser broker. The Firefox system-webapp profile runs under the logged-in user in a 0700 runtime directory and is ephemeral. It is isolated from normal profile storage but is not hidden from that same user or protected against a compromised session.

## Storage and encryption

The design separates immutable system slots from the encrypted user-data volume. Repart and crypttab examples remain inert under `/usr/share/olfoxos`; they are not installed as active system partition definitions or crypttab entries by the live image. The target installer must implement disk discovery, preservation of a selected existing data partition, LUKS2 creation, TPM2 enrollment, a separately stored recovery key, data formatting and post-install verification.

System A/B images are described as read-only EROFS with dm-verity hash partitions. The recovery partition is a separate partition template. The complete signed boot chain, partition writer, TPM enrollment, recovery payload and restore service are not included.

## Backups and synchronization

The backup CLI encrypts data with AES-256-GCM and derives a key from a passphrase using PBKDF2-HMAC-SHA256. Passphrases are accepted through stdin or a private passphrase file, not command-line flags. Restores reject symlinks, archive traversal, special files, oversized archives and existing destinations. The current backup tool is a bounded full snapshot, not a complete Time Machine replacement.

Cloud sync only accepts a named rclone crypt remote and a directory inside the current user's home or private shared-data folder. It uses copy operations only. No deletion or system synchronization is allowed.

## Remote dashboard

A static GitHub Pages website cannot securely manage devices by itself. A future backend must verify Google ID tokens, enforce device ownership, require a locally approved pairing code, use short-lived scoped tokens, maintain audit events and expose only explicitly allowed data/settings operations. The dashboard in 1.0 is a nonfunctional design surface and does not pretend otherwise.

## Security work required before production

- Implement and audit per-app SELinux domains, Flatpak policy and file portals.
- Build the local broker and polkit actions with per-method authorization and audit logging.
- Add publisher key enrollment and signed repository metadata.
- Build the actual LUKS2/TPM2 installer and validate recovery-key handling.
- Produce signed UKIs and verified-boot support.
- Implement inactive-slot system updates and recovery rollback.
- Fuzz archive parsers and package metadata, perform privilege-boundary tests and commission an independent security review.
