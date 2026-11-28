# olfoxOS 1.6.0 development update

This update focuses on the developer build pipeline and daily-use integration foundations.

- Fixed the GitHub Actions permission-mode failure by invoking shell scripts with Bash, including nested Go cross-build calls.
- Replaced Node 20-targeting workflow actions with Node 24-compatible major versions and disabled Go cache restore when `go.sum` is absent.
- Added a Java USB Flasher UI, native Linux writer, Windows elevated writer and OFXIMG v1 container.
- Added a non-bootable image fixture and checksum/round-trip tests.
- Added a desktop VPN Manager using NetworkManager WireGuard/OpenVPN profiles.
- Improved the Firefox launcher and added browser permission boundaries.
- Added a kernel feature fragment, runtime hardening defaults, config validator and hardware diagnostics.
- Added these checks to the cloud developer-package workflow.

This is a development foundation, not a daily-driver release. The cloud workflow does not emit a bootable OS installer, and the custom compositor, system broker, driver qualification and recovery/rollback systems remain incomplete.
