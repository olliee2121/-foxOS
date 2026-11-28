# VPN integration

olfoxOS uses NetworkManager as the system connection authority. `apps/vpn/ofx-vpn` is the unprivileged NetworkManager backend, and `apps/vpn-manager` is a Java desktop window for adding, listing, connecting and disconnecting profiles. The GUI delegates to that backend and never reads VPN secrets.

Supported imports:

- WireGuard `.conf` files via `nmcli connection import type wireguard`.
- OpenVPN `.ovpn` files via `nmcli connection import type openvpn`.

The desktop entry is **olfoxOS VPN Manager**. It supports the same import and connect operations without requiring a terminal.

Command-line examples:

```bash
ofx-vpn import ~/Downloads/proton-uk.conf
ofx-vpn list
ofx-vpn connect 'proton-UK-123'
ofx-vpn status
ofx-vpn disconnect 'proton-UK-123'
```

Provider account sign-in, subscriptions, server selection, advanced features and provider updates remain owned by the provider's official app. For Proton VPN, users can install Proton's official Linux app for the full provider feature set, or download a standard WireGuard/OpenVPN profile from their Proton account and import it into NetworkManager. No Proton credentials or private keys are requested by `ofx-vpn`, and the command does not create or upload provider profiles.

The OS integration plan is provider-neutral: the Network panel lists connection names and active state, prompts for connect/disconnect, and hands profile import to NetworkManager. The browser only sees coarse VPN state unless the user grants a specific action. Browser content never receives VPN private keys, provider credentials or unrestricted NetworkManager access.

Requirements: NetworkManager with `nmcli`, Java 21+ for the GUI, plus the appropriate WireGuard or OpenVPN NetworkManager plugin. The imported profile's private material is handled by NetworkManager; review its connection permissions and secret-storage settings on shared devices. The CLI intentionally does not implement a kill switch or claim leak protection. Use the provider's supported app/features when those protections are required.

## Validation

The wrapper rejects unsupported extensions and checks that a profile resembles a WireGuard or OpenVPN configuration before importing. It does not validate provider subscriptions, server availability or live tunnel routing. After connecting, inspect NetworkManager's active profile and test DNS/IP behavior independently.
