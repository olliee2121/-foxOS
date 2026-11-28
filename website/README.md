# olfoxOS project website

This is a static GitHub Pages site. It shows edition information, project status and public GitHub release links. `site.js` reads the latest public GitHub Release; it does not download or install code itself.

The device dashboard is intentionally non-functional until a real backend is deployed. Google Identity Services must be configured with a public OAuth client ID and a server-side token-verification endpoint. Never put a client secret, signing key, repository write token or device master key in this directory.

A production device-control service must:

1. Verify Google ID tokens server-side, including issuer, audience, signature, expiry and nonce.
2. Bind devices to an account only after a one-time code is approved locally on that device.
3. Use short-lived scoped device tokens, revocation, rate limits and audit events.
4. Allow only explicit settings and data-sync operations. Never expose a remote shell or arbitrary command endpoint.
5. Never sync system partitions, boot metadata, recovery images, secrets or update signing keys.
6. Require local user confirmation for security-sensitive changes and app installs.

No authentication or device-control backend is included in this 1.0 source package. The dashboard says so plainly rather than showing a fake Google login.
