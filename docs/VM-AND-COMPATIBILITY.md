# VM and application compatibility testing

## Virtual-machine profile

The VM profile targets QEMU/KVM with UEFI firmware, virtio storage/network/display and a guest agent when available. It is a profile and build target, not proof that a bootable VM disk has been produced.

Recommended test dimensions:

- UEFI boot and Secure Boot policy;
- virtio-blk and virtio-scsi storage;
- virtio-net networking and DNS;
- virtio-gpu or supported display fallback;
- audio input/output, USB tablet and keyboard;
- snapshots, cold start, shutdown and suspend/resume where supported;
- guest tools and shared-folder permission boundaries.

## CPU architecture translation

QEMU user-mode or FEX may execute some programs for a different CPU architecture. This requires a compatible guest userspace, matching dynamic libraries and appropriate syscall behavior. CPU translation does not automatically translate graphics drivers, kernel modules, device firmware, DRM or application-specific APIs.

A cross-compiled binary proves only that the compiler emitted a target binary. It does not prove that the program runs on a real device or that the full desktop is supported there.

## Windows applications

Wine/Proton is a compatibility layer, not a Windows installation. Support varies by API, game, graphics backend, anti-cheat, DRM and driver requirements. Keep prefixes per user and preferably per application. Share only approved user folders such as Downloads or Documents.

## Android applications

Android apps require a working Android runtime, compatible kernel interfaces, graphics integration, audio/input bridging and app-specific services. A Play Store website opened in a browser is not the same as a functioning Play Store installer. APK installation should be explicit and must not grant an app host-system permissions.

## Compatibility test report

Each tested application should record version, architecture, runtime, graphics backend, tested features, known failures, log bundle and date. Do not use blanket statements such as "all Windows apps work" or "millions of games run" without measured results.
