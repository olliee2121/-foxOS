# olfoxOS hardware validation checklist

First target: HP ProBook 650 G2 (x86_64, Intel Skylake platform).

- [ ] UEFI boot, Secure Boot state and boot-menu visibility.
- [ ] Intel HD Graphics 520 modesetting, Vulkan/OpenGL capability and multi-monitor.
- [ ] Synaptics touchpad bus selection, I2C/RMI4 when firmware exposes it, gestures and suspend/resume.
- [ ] Keyboard, backlight, lid and function keys.
- [ ] Wi-Fi and Bluetooth firmware, reconnect and airplane mode.
- [ ] Audio input/output, headset, microphone mute and PipeWire routing.
- [ ] Webcam and privacy LED.
- [ ] USB-A, USB-C, storage, hubs and hotplug.
- [ ] Battery, AC, thermal and power profiles.
- [ ] Suspend/resume, hibernate and encrypted data unlock.
- [ ] TPM2 detection, enrolment and offline recovery-key fallback.
- [ ] Multi-user sessions, lock/unlock and session switching.
- [ ] App permission denial/revocation and sandbox-boundary tests.
- [ ] A/B update, interrupted update, failed health confirmation and rollback.
- [ ] Recovery partition boot, system-only reinstall and user-data reset.
- [ ] Keyboard/gamepad, touch and display scaling in desktop/tablet/TV layouts.

No physical hardware test is claimed in this release. A successful Go test run is not evidence of hardware support.
