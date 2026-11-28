# Kernel, driver and firmware baseline

The kernel configuration fragment in `config/kernel/olfoxos-desktop.fragment` captures feature requirements for the planned desktop. It is a merge fragment, not a complete kernel config and not proof that the currently staged image uses these options. Merge it into the selected upstream/LTS configuration, inspect unmet symbols and compile for each target architecture.

The baseline includes cgroup v2 building blocks, namespaces, seccomp, eBPF/JIT, Landlock/Yama, overlay and FUSE filesystems, SquashFS/Zstd, encrypted and verified block-device mappings, ZRAM, NVMe, USB storage/UAS/HID, Wi-Fi cfg80211/mac80211, WireGuard, nftables, DRM/KMS, common GPU driver families, HDA/USB audio, firmware loading and EFI support.

The `olfoxos-sysctl.conf` file applies conservative runtime hardening. It must be validated against each kernel and desktop workload before staging. In particular, user namespaces remain enabled because app isolation systems need them; BPF and perf restrictions should be tested with tracing, containers and development tools. Never hide a failed feature by ignoring a sysctl or Kconfig error.

## Hardware qualification

Run `bash scripts/olfoxos-hardware-report.sh /tmp/olfoxos-hardware.txt` to collect PCI/USB, block, network, graphics and firmware diagnostics. Reports may contain serial numbers, device models, mount paths and network names. Review and redact them before posting.

No new hardware driver can be truthfully claimed merely by adding a Kconfig symbol. Each driver needs supported device IDs, firmware licensing/redistribution review, probe/remove/suspend/resume tests, error-path tests, kernel-version qualification and physical-device validation. The first targets should be Intel/AMD graphics, Intel/Realtek Wi-Fi, Bluetooth, NVMe, USB/UAS, HID touchpads, audio codecs, webcams, card readers and common dock/ethernet controllers, with a compatibility matrix per hardware revision.
