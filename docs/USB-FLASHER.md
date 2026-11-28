# olfoxOS USB Flasher and OFXIMG

The USB Flasher bundle has two layers:

- `olfoxos-usb-flasher.jar` is a Java 21+ Swing application for selecting image files and removable drives on Linux and Windows.
- `ofx-flash` is the native C++20 Linux writer used by the final olfoxOS installation. It writes through the kernel block-device interface and can read every written byte back for verification.
- `windows-flash.ps1` is the Windows elevated writer. Windows shows its standard administrator-consent prompt only after the user has selected a device and confirmed its exact identifier.

## Supported image inputs

The application accepts ordinary `.iso`, `.img` and `.raw` files as well as `.ofximg` containers. OFXIMG is unpacked and verified before the raw bytes are sent to the device. It is not a partitioning scheme, filesystem, bootloader or operating system image by itself.

## OFXIMG v1 format

All multi-byte integer fields are big-endian. The fixed 64-byte header is followed by UTF-8 metadata and a zlib-wrapped DEFLATE payload.

| Offset | Size | Meaning |
|---:|---:|---|
| 0 | 8 | ASCII magic `OFOXIMG1` |
| 8 | 4 | Format version, currently `1` |
| 12 | 4 | Metadata length in bytes, maximum 65536 |
| 16 | 8 | Uncompressed image length |
| 24 | 8 | Compressed payload length |
| 32 | 32 | SHA-256 of the uncompressed image |
| 64 | variable | UTF-8 metadata (`format=OFXIMG`, safe label, compression name) |
| 64 + metadata length | variable | zlib/DEFLATE payload |

The reader rejects unsupported versions, invalid lengths, non-matching container lengths, decompression beyond the declared image length, truncated data and checksum mismatches. SHA-256 detects corruption; it does not authenticate who created an image. Only flash images from sources you trust. Packing uses streaming compression and a temporary output file before replacing the destination.

DEFLATE is used to keep the Java utility dependency-free. It compresses zero-filled and repetitive image regions well, but it is not as compact as Zstandard on every workload. A future format version can add a separately identified Zstandard codec without breaking v1 readers.

## Build and test

From the repository root:

```bash
bash scripts/build-usb-flasher.sh
```

This compiles the Java application, runs the OFXIMG round-trip/corruption tests, builds the native Linux helper, runs its no-device self-test, creates a small demo `.ofximg`, and verifies it. Outputs are written to `dist/usb-flasher/`. The `.zip` bundle is convenient for Windows; the Linux `.tar.gz` bundle preserves executable permissions for the native helper.

Run the UI from the repository root:

```bash
java -jar dist/usb-flasher/olfoxos-usb-flasher.jar
```

Create, inspect, verify and unpack an image without opening the UI:

```bash
java -jar dist/usb-flasher/olfoxos-usb-flasher.jar --create-demo demo.ofximg
java -jar dist/usb-flasher/olfoxos-usb-flasher.jar --inspect demo.ofximg
java -jar dist/usb-flasher/olfoxos-usb-flasher.jar --verify demo.ofximg
java -jar dist/usb-flasher/olfoxos-usb-flasher.jar --unpack demo.ofximg demo.img
```

The generated `olfoxos-usb-flasher-demo.ofximg` is deliberately a **non-bootable 2 MiB test fixture** with no partitions and no operating-system payload. It exists to test container integrity and round-trip behavior. It is not an olfoxOS installer.

## Safety model

Flashing destroys data on the selected device. The UI requires two confirmations, including typing the complete device identifier. Device discovery filters to USB/removable storage. The Linux native helper independently requires a whole block disk, checks its USB/removable transport, read-only state, mountpoints and running root/boot/EFI storage, checks capacity and requires a separate PolicyKit authorization. The Windows helper independently checks USB bus type, boot/system status, read-only state and capacity, dismounts mounted drive-letter volumes after confirmation, and requests administrator authorization.

The helper refuses mounted partitions; unmount/eject the selected USB drive in the file manager and scan again. The helper does not try to guess which disk the user intended. Never use a drive containing files you need to keep. After completion, use the operating system's safe-eject action.

The CI self-tests do not write to physical storage. Hardware validation still needs a disposable USB drive and a person to confirm the correct target. No CI test can prove every USB bridge, card reader, firmware or BIOS/UEFI combination works.

## Install on olfoxOS

```bash
sudo bash scripts/install-usb-flasher.sh
```

The installer places the Java UI under `/usr/share/olfoxos/usb-flasher`, the native helper under `/usr/libexec/olfoxos`, and a desktop entry in `/usr/share/applications`. The helper is root-owned and executable, not setuid. The application asks PolicyKit for authorization only when flashing begins.

## Current limitations

- The GUI and container utility are Java 21+ and support Linux/Windows device discovery. macOS device discovery is not implemented.
- The native high-speed writer currently targets Linux.
- OFXIMG v1 uses DEFLATE, not Zstandard.
- This bundle does not generate an olfoxOS bootable disk image. A genuine installer requires a qualified bootloader, kernel, initramfs, root filesystem, signed update metadata and successful virtual-machine and hardware boot/install tests.
