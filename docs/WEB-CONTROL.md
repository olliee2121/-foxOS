# Website VM and NAS control

## Scope

The VM workspace and NAS Control Centre are browser pages. NAS administration is intentionally website-only. No NAS manager desktop app, native NAS settings page or desktop launcher is included. The NAS process is a headless, rootless web agent deployed on each NAS; the browser is its only management UI in this project.

## Virtual machines: import local files

Open `website/vm/`. The page connects to `olfox-vm-agent` at `127.0.0.1:9418`, selects files with the browser file picker and transfers them to the local computer's per-user VM media directory. The agent accepts only loopback connections, the exact configured website origin and a short-lived request token returned by its session endpoint.

Supported installer input is ISO-9660 `.iso`, validated by its volume descriptor signature. Supported virtual-disk filename types are `.img`, `.raw`, `.qcow2`, `.vdi`, `.vhd`, `.vhdx` and `.vmdk`; `qemu-img info` probes the actual format. The agent supports raw, qcow2, vdi, vpc, vhdx and vmdk formats up to 256 GiB virtual size. Uploads are limited to 16 GiB. Installer media is attached as a CD-ROM; imported disks are converted to qcow2 before the VM is created. If no disk image is selected, a new qcow2 disk is created.

The VM agent does not expose a QEMU console stream. Starting a VM launches QEMU on the local graphical session. The website can list, create, start, stop, inspect logs and remove VMs, but the display remains a local QEMU window.

### Enable the user service

Install `olfox-vm-agent` from the web-control-agent bundle and the unit at `config/systemd/user/olfox-vm-agent.service`. Create `$HOME/.config/olfoxos/vm-agent.env` with mode 0600:

```ini
OLFOX_WEBSITE_ORIGIN=https://YOUR-OLFOXOS-WEBSITE-ORIGIN
```

The origin must be exact: scheme and host, no trailing slash or path. Then:

```bash
systemctl --user daemon-reload
systemctl --user import-environment DISPLAY WAYLAND_DISPLAY XAUTHORITY
systemctl --user enable --now olfox-vm-agent.service
systemctl --user status olfox-vm-agent.service
chmod 600 "$HOME/.config/olfoxos/vm-agent.env"
```

The local agent refuses to run as root and is intended for use from the same active desktop account because QEMU opens its display in that account's session. Do not bind it to a LAN/public address.

## NAS: website-only management

The website at `website/nas/` connects directly to an `olfox-nas-agent` running on each NAS. It uses no central cloud relay. It can show health and capacity, browse configured shares, upload/download files, and start/stop explicitly allowlisted user-level systemd services. It cannot delete files, run shell commands, format disks, mount arbitrary volumes, or power off the NAS.

See [`packaging/nas-agent/README.md`](../packaging/nas-agent/README.md) for initialization, TLS, systemd and pairing steps. Each NAS gets a random NAS ID and one-time pairing token. Only the SHA-256 token digest is stored in the NAS config; the web page stores NAS ID/name/address only. The token stays in JS memory and must be re-entered after a page reload.

Use a valid TLS certificate for the NAS hostname. For remote use, connect through a private VPN/network. Do not expose port 9419 directly to the internet. Configure the agent with the exact production website origin. HTTP is allowed only for loopback development testing.

## API boundaries

VM local API: `/api/v1/session`, `/api/v1/health`, `/api/v1/media`, `/api/v1/vms` and fixed per-VM start/stop/log/remove routes. It binds to loopback, checks browser origin and CSRF token, stores media with restrictive permissions and does not accept a filesystem path from the browser.

NAS API: `/v1/info`, `/v1/status`, `/v1/shares`, `/v1/shares/{share}/files`, upload/download, and allowlisted user-service start/stop. It requires a bearer pairing token and exact CORS origin. File paths are resolved beneath configured share roots; symlinks, traversal and overwrites are rejected. Service IDs map to fixed unit names from the NAS config; browser input is never interpolated into a shell command.

## Verification

`go test ./internal/vm ./internal/nasagent` exercises web session/origin checks, ISO signature validation, NAS pairing, share path boundaries, symlink rejection and upload no-overwrite behaviour. `node --check website/vm/app.js` and `node --check website/nas/app.js` validate the browser scripts. These checks do not replace testing against a physical NAS, valid TLS certificate, production website origin, a real installer ISO, QEMU, or real disk images.
