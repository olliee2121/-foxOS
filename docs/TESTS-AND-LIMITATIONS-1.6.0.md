# 1.6.0 test coverage and remaining qualification

This update is a tested integration increment. It is not a declaration that all of olfoxOS is complete.

## Checks included in the update

| Area | Automated check | What it proves |
|---|---|---|
| Java USB Flasher | Java 21+ compilation and `ImageContainerTest` | OFXIMG header validation, compression/decompression, digest checking and corruption handling |
| OFXIMG CLI | Pack and verify regression test | A raw test file can be packed into OFXIMG and verified by the CLI |
| Native Linux writer | CMake build, CTest self-test and `/dev/null` refusal test | The stream write/flush/read-back primitive works on a temporary regular file, and a non-block device is refused before writing |
| Java VPN Manager | Compilation and `ParserTest` | NetworkManager VPN profile output is parsed, including escaped names |
| VPN backend | Mocked `nmcli` shell test | WireGuard/OpenVPN imports are routed to NetworkManager and unknown file types are rejected |
| Browser launcher | Fake Firefox process test | URL scheme validation, private profile cleanup, profile permissions and symlink refusal |
| Kernel feature baseline | Config fixture test | Required kernel symbols are accepted and a missing required driver is rejected |
| Packaging/config | Shell syntax, JSON, XML and workflow YAML parsing | The new scripts/config documents parse and the workflow files are syntactically valid |

## Tests not completed

- The complete repository `package-devkit.sh` job, Go module unit/race tests and full `ofox-win` CMake build were not executed from this update overlay. The GitHub Actions workflow runs those after the patch is pushed.
- GitHub Actions has not run for this update because the connected GitHub integration refused write operations. The branch and remote remain untouched by this update.
- No physical USB stick was written. Use a disposable drive to qualify real USB bridges, card readers, UEFI/BIOS behavior and safe-eject behavior.
- The Windows PowerShell writer was not executed in a Windows runtime. Its source is packaged, but Windows UAC, Storage cmdlets, raw-device access and read-back must be tested on Windows.
- VPN tests use a mocked `nmcli`. A real provider profile, DNS behavior, routing, reconnect, sleep/resume, captive portal and leak-protection configuration still need live-network verification.
- Browser tests use a fake Firefox executable. The actual Gecko build, XDG portal behavior, default-handler registration, GPU sandbox, extension isolation and the native browser/system broker remain to be integrated and tested.
- The kernel test uses a config fixture. No upstream kernel was merged, compiled, signed or installed; no hardware driver was added or qualified by this update.
- Secure Boot, TPM enrollment, encrypted user data, A/B updates, rollback, recovery, app sandbox enforcement, graphics acceleration, audio, suspend/resume and real-device installation remain daily-driver release gates.

## Image status

The included `.ofximg` demo is a 2 MiB non-bootable test fixture. It is not a Linux image, installer, recovery disk or VM disk. The cloud workflow builds downloadable developer packages only. The existing KIWI recipe still contains the legacy Labwc session, and `ofox-win` is not yet a complete interactive desktop. No full olfoxOS installer should be published until those items are replaced and boot/install tests pass.
