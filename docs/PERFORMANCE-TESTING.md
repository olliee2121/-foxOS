# Performance and resource measurement

The goal is a responsive, quiet desktop on modest hardware. The often-mentioned 800 MiB idle-memory target is a goal, not a measured result or a universal requirement. A measurement is meaningful only when the hardware, build, services and procedure are recorded.

## Reference profiles

At minimum, record separate results for:

- HP ProBook 650 G2 class laptop, Intel Skylake generation and integrated graphics.
- A newer x86-64 laptop with current graphics and Wi-Fi.
- An ARM64 reference device with a supported firmware/boot chain.
- A QEMU VM profile with fixed vCPU, RAM and virtio devices.

RISC-V64 builds must be reported separately. Cross-compiling a utility does not qualify a complete RISC-V desktop image.

## Idle-memory protocol

1. Boot the exact release image from cold start.
2. Sign in, wait five minutes, and do not open user apps.
3. Record total RAM, MemAvailable, RSS/PSS by process, zram use, swap use, kernel slab and GPU memory if available.
4. Repeat three times after a reboot and report median and range.
5. Repeat after opening the settings panel, file manager, browser and app store to capture realistic idle/desktop use.
6. Include the service list and whether local AI, indexing, update checks, Bluetooth and background sync are enabled.

Do not use a single `free` output as proof. Distinguish process RSS from reclaimable filesystem cache and kernel memory. Do not hide services to hit a headline number.

## Additional performance metrics

- Cold boot to greeter and greeter to ready desktop.
- App launch cold/warm latency, p50 and p95.
- UI frame time and missed frames during window move/resize and multitasking.
- Idle and light-use CPU wakeups.
- Battery drain over a controlled 30-minute light-use session.
- Temperature and frequency under sustained CPU/GPU load.
- Disk read/write latency and update staging peak space.
- File copy throughput between local disk and encrypted cloud mount.
- VM startup, guest input latency and host CPU usage.

## Regression budgets

A release may set device-specific budgets after a baseline exists. Stable promotion must compare like-for-like measurements and report deviations. Do not claim a performance improvement based only on a kernel version change or synthetic benchmark.

## Performance versus reliability

Power-saving settings must not break Wi-Fi, suspend/resume, audio, touchpad input or external displays. Keep a known-good kernel available. Kernel and Mesa changes are measured independently where possible so regressions can be attributed.
