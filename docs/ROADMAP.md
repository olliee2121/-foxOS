# olfoxOS roadmap

## 1.0.0 source milestone
- [x] Rename and brand the consumer edition as olfoxOS.
- [x] Add source-only O-foxOS derivative edition.
- [x] GTK4 + Labwc shell, managed Olfox browser integration and custom boot theme sources.
- [x] Backup encryption, app permission policy, OMPK signature verification, package catalogue, compatibility launcher and QEMU VM manager.
- [x] Static project website and an honest dashboard service contract.
- [x] Go tests, vet and source validation.
- [ ] GTK desktop compile, full ISO build, QEMU boot, installer test and physical hardware test.

## Next: installation and recovery
- Implement the disk selection/repartition flow with explicit preservation review.
- Build the four installer modes: (Re)install, Repair, Test and Reset.
- Populate the recovery partition with a signed rescue environment and compressed known-good system image.
- Implement inactive-slot deployment, health-check commit and signed rollback.
- Finish LUKS2 creation, TPM2 enrollment and offline recovery-key verification.

## Next: application runtime and security
- Implement a system broker with one method per allowed operation, polkit policy, UID binding, audit events and rate limits.
- Ship per-app SELinux domains, Flatpak defaults, portals and launch-time permission enforcement.
- Finish the OMPK payload extraction, dependency and sandboxed launch lifecycle.
- Complete AppImage confinement and Windows/Android runtime lifecycle services.
- Build trusted repository metadata, key enrollment, revocation and transparency/log policy.

## Platform
- Build and verify generic ARM64 image profiles and device-specific firmware/kernel integration.
- Establish a separate RISC-V64 image profile and boot test matrix.
- Create device ports for the Galaxy A41 and J6+ only after matching boot chain, kernel, DTB and vendor drivers are available.
- Complete adaptive tablet, phone and TV interaction and multi-user session management.
- Add a verified remote dashboard backend and encrypted provider integrations for selected user data only.
