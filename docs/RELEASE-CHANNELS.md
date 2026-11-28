# Release channels

Status: development policy, not yet wired to a production updater.

## Promotion flow

Each independently versioned feature, package or kernel candidate moves through:

`unstable -> experimental -> dev -> beta -> stable`

New changes can enter Unstable at any time while older candidates continue through the pipeline. Promotion is per artifact, not a synchronized whole-OS train. A failed candidate is held, fixed or withdrawn; it is never promoted merely because time elapsed.

| Channel | Purpose | Intended audience | Risk |
|---|---|---|---|
| Unstable | Earliest integration, mainline/RC kernels and fresh changes | Developers using disposable test installs | Very high |
| Experimental | First integrated builds with basic automated checks | Advanced testers | High |
| Dev | Broader integration and hardware testing | Developers and contributors | Elevated |
| Beta | Feature-complete release candidates and compatibility validation | Preview testers | Moderate |
| Stable | Signed, reproducible, supported builds | Daily-driver users | Low |

## Promotion gates

- Unstable to Experimental: build, package metadata and unit tests pass; QEMU boot succeeds; rollback metadata exists.
- Experimental to Dev: repeated boots, upgrade/downgrade tests, storage and account-isolation tests pass; no known data-loss issue.
- Dev to Beta: reference-hardware matrix covers suspend/resume, graphics, Wi-Fi, Bluetooth, audio, input, USB, encryption, Secure Boot and recovery.
- Beta to Stable: release-candidate soak, signed artifacts, reproducible build record, vulnerability review, backup/restore, upgrade/rollback, published known issues and maintainer approval.

Critical security or data-loss regressions block promotion. Stable rollout is staged and pauses automatically when health reports exceed defined thresholds. Channel changes require explicit confirmation and a risk explanation.

## Kernel policy

Kernel.org snapshot checked 2026-11-28: Linux 7.3.6 is the latest upstream stable release; 7.4-rc4 is a mainline pre-release; 6.18.65 is a longterm release.

- Unstable may evaluate mainline release candidates while retaining a known-good stable kernel.
- Experimental and Dev validate the latest stable kernel and hardware-specific patches.
- Beta tests the chosen stable kernel on the supported device matrix.
- Stable selects the newest stable kernel only after qualification. A supported LTS kernel remains available as fallback.
- Never ship an RC or linux-next snapshot as the only bootable kernel on Stable.

These are dated versions, not permanent pins. Release automation must refresh them from kernel.org and verify signatures before building.

## Update safety

1. Verify signed repository metadata and artifact signatures.
2. Download to staging and verify hashes, architecture and version constraints.
3. Deploy to the inactive system slot.
4. Keep user data separate and untouched by OS updates.
5. Boot-test the new slot; mark it good only after health checks.
6. On failure, return to the previous slot and create a copyable diagnostic report.
