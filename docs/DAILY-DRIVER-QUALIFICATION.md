# Daily-driver qualification plan

olfoxOS must not be recommended as a daily-driver replacement until the release gates below pass on a published hardware matrix. Build success and screenshots are not sufficient evidence.

## 1. Installation and recovery

- [ ] Build a reproducible installer image from a clean CI runner.
- [ ] Boot the image in QEMU with UEFI, Secure Boot disabled and enabled.
- [ ] Verify device selection and preservation behavior before any disk write.
- [ ] Prove that the installer never silently selects an internal disk.
- [ ] Install to a disposable virtual disk and validate partition labels, encryption and filesystem mounts.
- [ ] Interrupt a system update and prove the previous slot remains bootable.
- [ ] Restore the system partition from recovery without formatting the Data partition.
- [ ] Test reset-user-data separately and confirm the warning names the exact affected data.
- [ ] Verify recovery-key export, offline access and recovery-key rotation.

## 2. Security and accounts

- [ ] Verify system files are immutable to ordinary users and third-party apps.
- [ ] Test app sandbox denial for root, kernel, repository, account administration and disk formatting.
- [ ] Test cross-account file isolation with at least three simultaneous logged-in sessions.
- [ ] Verify shared application binaries do not share private app settings or credentials.
- [ ] Verify browser normal profiles and system web-app profiles remain separate.
- [ ] Test encrypted data backups, clean restore and wrong-passphrase handling.
- [ ] Review logs and diagnostic bundles for secrets, tokens and personal file contents.

## 3. Native desktop and input

- [ ] Verify login, logout, lock, suspend, resume and user switching.
- [ ] Exercise keyboard, pointer, touch, touchpad gestures and accessibility navigation.
- [ ] Test window close, focus, move, resize, snap, workspace switch and multi-monitor behavior.
- [ ] Test high-DPI scaling, fractional scaling, portrait orientation and external displays.
- [ ] Verify that apps without icons receive a stable generic icon and remain identifiable.
- [ ] Test screen reader support, keyboard focus visibility, high contrast and reduced motion.

## 4. Hardware and power

- [ ] Wi-Fi reconnect, roaming and captive portal behavior.
- [ ] Bluetooth pairing, audio devices and reconnection after suspend.
- [ ] Internal/external audio, microphone, camera, USB storage and printers.
- [ ] GPU acceleration, video decode, browser compositing and multi-display output.
- [ ] Battery charge reporting, brightness control, fan/thermal behavior and idle power.
- [ ] Suspend/resume at least 50 cycles without data loss or input failure.

## 5. Performance measurements

Publish the device model, kernel version, channel, firmware version, compositor backend and exact test procedure alongside measurements. At minimum record:

- cold boot to login screen;
- login to usable desktop;
- idle RSS/PSS and swap/zram use after a defined settling period;
- CPU wakeups and background CPU consumption;
- storage usage after a clean install;
- battery drain over a controlled interval;
- app launch and window interaction latency.

The previously discussed 800 MiB idle-memory target is a goal, not a result. It must not be advertised as achieved until measured on representative hardware with the final service set.

## 6. Reference devices

The initial laptop matrix should include one Intel iGPU laptop, one AMD graphics laptop and one modern desktop. The HP ProBook 650 G2 is a useful legacy reference, but its touchpad, firmware and Wi-Fi behavior must be tested directly. Android phone images are a separate project and cannot be inferred from ARM64 command-line cross-compilation.

## Release decision

Data loss, privilege escalation, broken encryption, inability to recover, Secure Boot failure or account isolation failure are release blockers. Stable promotion requires a signed build, full upgrade and rollback tests, and a published known-issues list.
