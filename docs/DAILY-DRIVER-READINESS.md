# Daily-driver readiness

This foundation is not a daily-driver operating system. The following must pass before olfoxOS is recommended for everyday use.

## Release blockers

- [ ] Reproducible x86_64 installer image builds in CI.
- [ ] Installer tested in QEMU with UEFI and Secure Boot on/off.
- [ ] Installer tested on spare physical hardware.
- [ ] A/B deployment, health checks and rollback work end-to-end.
- [ ] Recovery can reinstall system files without deleting user data.
- [ ] Full-disk encryption and recovery-key process tested.
- [ ] TPM2 measured boot, key enrollment and Secure Boot verified on supported hardware.
- [ ] User and application isolation enforced by OS policy, not hidden folders.
- [ ] App Centre install, update, uninstall and permissions work end-to-end.
- [ ] Networking, Wi-Fi, Bluetooth, audio, camera, USB, input, displays and graphics tested.
- [ ] Suspend/resume, battery life, thermal behaviour and external displays tested.
- [ ] Browser, media, office, video calls, printing and file workflows tested.
- [ ] Backup and restore tested after clean reinstall.
- [ ] Keyboard-only use, screen reader, scaling, contrast and reduced motion verified.
- [ ] Security update process, vulnerability response and known-issues page operational.
- [ ] AI service reviewed: keyring, loopback protections, MCP trust boundary and resource consumption.

## Reference hardware matrix

At minimum: one Intel/AMD x86_64 laptop, one AMD64 desktop, one modern ARM64 device and one VM. Phone ports are separate products and cannot be considered supported solely because ARM64 tools compile. For the HP ProBook 650 G2, explicitly test touchpad bus, Intel graphics, Wi-Fi, suspend/resume, audio and firmware. Do not claim a touchpad fix without physical testing.

## Performance budgets

Measure boot time, idle RAM, process RSS/PSS, swap/zram use, CPU wakeups, battery drain, thermal behaviour and storage footprint on named hardware with a published method. The earlier 800 MB idle-RAM target is aspirational and not yet measured.

## Release decision

Stable promotion requires all blockers to pass or be explicitly waived with a documented reason. Data-loss, privilege-escalation, encryption, Secure Boot and rollback failures cannot be waived.
