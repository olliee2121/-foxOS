# Kernel policy and five update channels

## Channel order

Each feature or kernel candidate moves independently through this promotion pipeline:

`Unstable -> Experimental -> Dev -> Beta -> Stable`

New development can enter Unstable while earlier changes continue to later channels. A candidate is not promoted because a fixed number of days passed; it is promoted only after the relevant gates pass.

| Channel | Role | Expected risk |
|---|---|---|
| Unstable | Earliest integration, including pre-release kernel candidates | Very high |
| Experimental | First integrated builds after basic build/boot checks | High |
| Dev | Wider development and hardware validation | Elevated |
| Beta | Feature-complete preview and release-candidate testing | Moderate |
| Stable | Supported daily-driver channel | Lowest available, never zero |

Stable is the default for new installations. Unstable, Experimental, Dev and Beta require explicit opt-in and explain rollback and backup requirements before switching.

## Kernel selection

The release pipeline should query upstream kernel release metadata at build time. Do not hard-code a version copied from an old README. Record the exact source tag, commit, configuration hash, compiler, patches and build provenance in the build manifest.

- Unstable may test current mainline release candidates, but must retain a known-good stable kernel.
- Experimental integrates the latest upstream stable candidate and runs automated boot and subsystem tests.
- Dev adds reference-device validation for graphics, Wi-Fi, Bluetooth, audio, storage, USB, input, suspend and resume.
- Beta runs the release candidate on all supported devices and performs upgrade, recovery and power-cycle tests.
- Stable selects the newest kernel that passed the entire supported-hardware matrix. A tested LTS fallback remains available where it offers better device stability.

The newest version number is not automatically the best kernel. Device regressions, missing firmware, suspend failures or GPU instability block promotion.

## Feature promotion gates

- Unstable -> Experimental: reproducible build, unit tests, metadata checks, QEMU boot, basic recovery metadata.
- Experimental -> Dev: repeated boots, upgrade/downgrade checks, storage/account isolation tests, no known data-loss defect.
- Dev -> Beta: hardware matrix, suspend/resume, networking, graphics, audio, encryption and Secure Boot tests.
- Beta -> Stable: release-candidate soak, vulnerability review, backup/restore, rollback, signed artifacts, known-issues list and maintainer approval.

A security regression, data-loss issue or broken recovery path stops the promotion train.

## Update deployment

System updates are separate from application-store updates. Stable rollouts should be staged, signed and pausable. The update service writes only to the inactive A/B slot and commits it after health checks. If any critical check fails, the previous slot remains bootable. A channel switch must not erase user data.

## Kernel configuration review

Every kernel config change should record the reason, hardware impact, performance trade-off, security consequences and a test. Avoid enabling experimental drivers in Stable just because they compile. Kernel modules and firmware require provenance and license review.

## Current limitations

The repository contains kernel package/configuration foundations but does not yet provide a fully automated signed kernel promotion service, production A/B deployer or complete hardware qualification matrix. The channel model is policy and build infrastructure until those services are integrated.
