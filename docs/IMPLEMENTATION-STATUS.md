# olfoxOS 1.0.0 implementation status

Legend: **IMPLEMENTED** means runnable source with automated tests or a concrete buildable implementation. **PARTIAL** means a real implementation exists but integration is incomplete. **INTEGRATION REQUIRED** means platform services, signing keys, image composition or hardware testing remain. **PLANNED** means there is design documentation only.

| Area | Status | What is present and what is missing |
|---|---|---|
| Go foundations and commands | IMPLEMENTED | Go tests and vet cover backup, calc, capability tokens, catalogue, compatibility planning, diagnostics, greetd protocol, layout, OMPK, permissions, sync, update verification and VMs. |
| OMPK v2 | PARTIAL | Ed25519 signatures, hashes, bounded archives, safe paths and permission allowlists exist. Shared archive installation is implemented; payload extraction, sandbox launch, dependency solving, publisher onboarding and rollback are not. |
| No third-party system permissions | PARTIAL | Permission policy rejects system/root/kernel/repository/admin capabilities. Full runtime confinement still requires SELinux profiles, bubblewrap/Flatpak policy, portals and a running broker. |
| Shared app storage | PARTIAL | Shared `/data/apps` and shared Flatpak design/config exist. Actual persistent data mount and package lifecycle are not activated by the live image. |
| Custom desktop | PARTIAL | GTK4 + GTK4 Layer Shell source includes search, panel, taskbar auto-hide, quick settings/menu, file hub, settings, task manager, store, notes, backup, permissions, VM and TV pages. GTK binary not built in this environment. |
| Custom login | PARTIAL | GTK greeter source and greetd PAM protocol bridge exist. PAM login and Wayland greeter were not run on a target machine. |
| Boot screen | PARTIAL | Custom Plymouth theme and generated asset are present. UEFI boot and splash animation have not been verified. |
| First-run setup | PARTIAL | UI and preference writer save language, keyboard, touch mode, theme, privacy, lock, backup, cloud and taskbar preferences. It does not create Linux accounts; installer/account service integration remains. |
| Olfox | PARTIAL | Managed Firefox launcher, default web associations, policies, profile directories and ephemeral webapp profile. No custom Gecko build, no privileged browser service and no security boundary against the same account owner. |
| Unified App Center | PARTIAL | A 19-entry Flathub catalogue is validated; install adapters exist for Flatpak, OMPK, AppImage, Windows and Android. OMPK runtime is incomplete; Play is a website and does not install APKs itself. |
| Google Play / Android | INTEGRATION REQUIRED | Play website opens in Olfox; local APK install delegates to Waydroid. Waydroid kernel binder/GPU/device integration, Google certification and app compatibility need per-device work. |
| Windows apps | INTEGRATION REQUIRED | QEMU cross-architecture launcher and per-app Wine/Proton prefix selection exist. Proton version management, DXVK/VKD3D configuration, anti-cheat/DRM and game compatibility are not solved. |
| Cross-architecture | PARTIAL | QEMU user-mode binaries are listed in Fedora base packages; launcher detects ELF architecture and resolves configured guest rootfs. Rootfs provisioning, binfmt integration and performance benchmarking remain. |
| Encrypted backups | IMPLEMENTED | AES-256-GCM data snapshots, PBKDF2-HMAC-SHA256, passphrase-file/stdin handling, symlink rejection, bounded archive extraction and restore-to-new-folder. Full incremental/deduplicated snapshots are not yet included. |
| Cloud sync | PARTIAL | `fox-sync` is restricted to current-user data or its private shared folder and requires an rclone crypt remote. Copy operations do not delete data. No Google Drive/Proton OAuth UI is bundled. |
| Website | PARTIAL | Static GitHub Pages design and public release lookup are implemented. Google identity login and device dashboard are intentionally disabled until a secure backend exists. |
| TPM2/LUKS2 | INTEGRATION REQUIRED | Repart and crypttab templates describe encrypted Data and TPM2 unlock. There is no disk writer, TPM enrollment, offline recovery-key flow or encryption migration. |
| System A/B and recovery | INTEGRATION REQUIRED | Partition templates and signed update/recovery verifiers exist. No inactive-slot deployment agent, boot-health commit, recovery OS payload, rollback writer or data-reset installer exists. |
| Installer four-option flow | PARTIAL | GTK installer/recovery surfaces describe Reinstall, Repair, Test and Reset. The live image is non-destructive; it does not repartition or restore the OS. |
| Secure Boot | INTEGRATION REQUIRED | Fedora shim/bootloader package and UKI design are present. Production signing keys, signed UKIs, enrollment and measured-boot verification are absent. |
| Security antivirus | PARTIAL | ClamAV packages are in the base package set. On-access scanning, signature refresh policy and a user-facing quarantine workflow need integration. |
| QEMU VM manager | IMPLEMENTED | Per-account VM directories, bounded CPU/RAM/disk configuration, qcow2 creation, process logs and guest shutdown requests; no host block passthrough. Runtime testing on KVM is pending. |
| TV / touch UI | PARTIAL | TV mode and touch-mode preferences exist in shell source. Controller mapping, adaptive layout, remote control and DRM-backed media providers are not complete. |
| Galaxy A41 / J6+ | PLANNED | No device-specific kernel, vendor blobs, modem/camera stack, recovery, verified boot chain or flashable image is supplied. |
| ARM64 / RISC-V64 OS images | PLANNED | Go utilities can be cross-compiled. Complete bootloader, kernel, drivers, KIWI/image profiles and architecture-specific installer images are not ready. |
| GTK compile / ISO / device boot | NOT VERIFIED | GTK4 and GTK4 Layer Shell development packages and KIWI were unavailable in this container. No ISO was produced, QEMU-booted or installed on physical hardware. |

## Verification policy

A passing Go test suite does not verify GTK, KIWI, kernel, firmware, TPM, storage formatting, hardware acceleration or physical device support. Any later release must attach an actual build log, checksum, QEMU test record, and hardware test report before marking those areas implemented.
