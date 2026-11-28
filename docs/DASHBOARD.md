# olfoxOS website and remote device dashboard

The website in `website/` is intended for GitHub Pages. It publishes project information and reads the public GitHub Releases endpoint to show the latest public release. The Pages workflow deploys the static `website/` directory.

The dashboard page is deliberately disabled in this source release. It explains the planned Google-account connection but does not show a fake login or accept client-side assertions as authorization.

A secure implementation requires a backend that verifies Google ID tokens on the server, validates issuer/audience/signature/expiry/nonce, binds each device only after local one-time-code approval, stores no long-lived client secrets in the static site, and sends short-lived scoped tokens to paired devices. Each device must display and confirm security-sensitive actions locally.

Permitted remote controls may include supported privacy preferences, selected app install policy, backup status and user-data sync configuration. They must not expose a remote shell or arbitrary command API. OS image updates, system partitions, boot metadata, recovery images and signing keys are never cloud-synced or controlled by ordinary app privileges.
