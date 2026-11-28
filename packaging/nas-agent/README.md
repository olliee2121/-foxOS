# olfoxOS NAS Agent deployment

This package is a headless, unprivileged bridge for the **website NAS Control Centre**. There is deliberately no NAS desktop app or NAS control page inside olfoxOS Settings.

## 1. Prepare the NAS account and shares

Create a dedicated unprivileged Linux account for the agent, or use an existing non-root NAS account. The agent refuses to run as root. Give that account read/write access only to the folders you intend to expose. Create a TLS certificate whose subject alternative name matches the NAS DNS name you will enter in the browser. Do not bind the agent to a public interface without TLS.

## 2. Initialize the agent

Extract the package and install the binary, then initialize the private configuration. The command displays the NAS ID and pairing token once. Save the token in a password manager; the config stores only its SHA-256 digest.

```bash
sudo install -m 0755 olfox-nas-agent /usr/local/bin/olfox-nas-agent
olfox-nas-agent init \
  --config "$HOME/.config/olfoxos/nas-agent.json" \
  --name home-nas \
  --origin https://YOUR-OLFOXOS-WEBSITE-ORIGIN \
  --share media=/srv/nas/media \
  --share backups=/srv/nas/backups \
  --service sync=syncthing.service
```

The `--origin` value must be the exact website origin, with scheme and host only. No path, wildcard or trailing slash. Shares must already exist and be directories owned or writable by the agent account. Service entries are fixed user-level systemd units. The API never accepts arbitrary commands.

## 3. Configure TLS and systemd

Copy `olfox-nas-agent.service` to `~/.config/systemd/user/olfox-nas-agent.service`. Edit its certificate paths and `ReadWritePaths=` so every configured share is included, and remove paths that are not configured. Install the TLS certificate and private key with restrictive permissions. Ensure the private key is readable only by the agent account.

```bash
systemctl --user daemon-reload
systemctl --user enable --now olfox-nas-agent.service
systemctl --user status olfox-nas-agent.service
```

Enable user lingering for the agent account if the NAS must keep serving while that account is not interactively logged in:

```bash
sudo loginctl enable-linger NAS_AGENT_ACCOUNT
```

## 4. Pair from the website

Open the website's **NAS Control** page. Enter the NAS ID, a label, `https://NAS-HOSTNAME:9419`, and the one-time token. The browser validates the NAS ID returned by the agent before saving its address. The token exists only in browser memory until the tab is closed or refreshed. To reconnect, enter it again.

## Security boundaries

- Rootless process. No sudo, root shell, arbitrary command runner or device-control endpoint.
- HTTPS is mandatory for non-loopback listeners. The browser enforces the certificate chain and hostname.
- Exact origin allowlist and SHA-256 token authentication. No wildcard CORS.
- Only configured share roots are exposed. Symlink traversal, path traversal and file overwrites are refused.
- Only allowlisted `systemctl --user` service units can be started or stopped.
- The API has no delete-file, filesystem-format, arbitrary mount, reboot or shutdown endpoint.
- Use a VPN/private network for off-site access. Do not publish port 9419 directly to the internet.

The website talks directly to each NAS. This is not a cloud relay and the website host never receives the NAS token or file contents.
