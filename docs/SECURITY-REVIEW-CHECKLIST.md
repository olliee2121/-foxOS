# Security review checklist

Use this list for every stable-candidate review. Any unresolved high-severity privilege, data-loss, encryption or boot-integrity issue blocks release.

## Boot and update integrity

- [ ] Boot chain and kernel images are signed with controlled release keys.
- [ ] Secure Boot enrollment, key rotation and recovery-key process are tested on actual supported firmware.
- [ ] Update metadata and each artifact signature are verified before staging.
- [ ] Updates target the inactive system slot and preserve the known-good slot.
- [ ] Health checks gate slot commitment; failures automatically roll back.
- [ ] Rollback cannot silently downgrade security metadata or re-enable revoked keys.

## Application boundary

- [ ] Third-party apps run unprivileged and have no root/system capability.
- [ ] Flatpak/SELinux/portal policy is enforced at process and kernel level.
- [ ] Shared app binaries do not expose another account's private app data.
- [ ] File, camera, microphone, capture, clipboard, USB and network grants are scoped and revocable.
- [ ] Privileged helpers expose fixed typed operations only, not a command or shell endpoint.
- [ ] Package parsers reject traversal, symlinks, special files, oversized content and invalid signatures.

## AI and MCP

- [ ] AI output is treated as untrusted text, not authorization.
- [ ] Cloud keys are stored in Secret Service or equivalent hardware-backed credentials, never plaintext settings.
- [ ] Local AI API binds to loopback and has CSRF/origin protection.
- [ ] MCP subprocesses are identified, displayed and individually approved.
- [ ] MCP servers receive least privilege and a kernel-enforced sandbox before being treated as safe.
- [ ] AI cannot approve its own tool actions or invoke a hidden root command.

## User data and cloud

- [ ] Data encryption and recovery-key flow are tested from a clean install.
- [ ] Cloud sync excludes system, recovery, boot and signing material.
- [ ] Restore rejects symlinks, traversal, special files and overwriting a live destination.
- [ ] Backups are recoverable without the original OS installation.
- [ ] Diagnostics default to excluding secrets and user document contents.

## Release operations

- [ ] Dependency and third-party license inventory is current.
- [ ] Vulnerability scan findings are reviewed and tracked.
- [ ] Build artifacts have checksums and signed release metadata.
- [ ] Build logs, Git commit, architecture and test matrix are attached.
- [ ] Known limitations and unsupported hardware are visible to users.
- [ ] Security contact and incident-response procedure are published.
