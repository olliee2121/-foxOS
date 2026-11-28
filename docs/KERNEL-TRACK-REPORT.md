# Upstream kernel track report

`query-kernel-tracks.py` reads the official Linux Kernel Archives JSON release feed and writes a timestamped report containing the current mainline candidate, latest stable release and active long-term maintenance releases.

## Run the report

From the repository root:

```sh
python3 scripts/query-kernel-tracks.py --output dist/kernel-tracks.json
```

For deterministic offline validation, save a copy of the official feed and pass it with `--input`:

```sh
python3 scripts/query-kernel-tracks.py \
  --input /path/to/releases.json \
  --output dist/kernel-tracks.json
```

Official source: [kernel.org releases.json](https://www.kernel.org/releases.json). The feed describes upstream releases, not Fedora package versions or hardware support in olfoxOS.

## Snapshot checked 2026-11-28

The official feed currently reports:

- Latest upstream stable: **7.3.6** (released 2026-11-23).
- Mainline candidate: **7.4-rc4** (released 2026-11-22).
- Current active longterm example: **6.18.65** (released 2026-11-23).

These are a dated upstream snapshot, not permanent olfoxOS pins. The report script refreshes them on demand. See the [kernel.org release classifications](https://www.kernel.org/releases.html) for the distinction between mainline pre-release, stable and longterm maintenance tracks.

## Selection policy

The report is informational. It does not download, compile, sign, install or promote a kernel. The olfoxOS update pipeline must independently:

1. Select the candidate for the current channel.
2. Verify upstream signatures and source provenance.
3. Build the kernel with the olfoxOS configuration and reviewed patches.
4. Test boot, graphics, Wi-Fi, Bluetooth, audio, storage, USB, input, suspend/resume and encryption on the supported hardware matrix.
5. Keep a known-good kernel and a recovery route available.
6. Promote to Stable only after the hardware and rollback gates pass.

Unstable can receive mainline candidates first. Experimental, Dev and Beta receive candidates only as their promotion gates pass. Stable receives the newest kernel that is actually qualified for the supported hardware, not simply the highest version number.
