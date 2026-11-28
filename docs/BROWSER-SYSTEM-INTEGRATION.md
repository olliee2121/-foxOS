# Browser and OS integration boundary

The browser is an unprivileged application, not a system administrator. Integration should feel native without giving web pages or browser extensions unrestricted access to the computer.

## Supported desktop hand-offs

Use XDG Desktop Portal interfaces for user-visible actions where available:

- OpenURI for external links and registered handlers.
- FileChooser for file selection and save destinations.
- Documents portal for scoped access to selected files.
- Screenshot and ScreenCast portals for explicit capture/sharing approval.
- Secret portal/keyring APIs for browser-owned secrets, never direct access to other applications' credentials.

Downloads should default to the user's Downloads directory. The browser can ask the OS to open a downloaded file through the registered application, but the browser must not execute it automatically. `mailto`, `https` and `http` hand-offs should use the desktop's default handler.

## olfoxOS-owned narrow bridge

`config/browser/system-integration-policy.json` records the intended permission boundary for future browser integration. The bridge should expose only named, audited operations such as coarse network state, list VPN profile names, and a user-confirmed VPN connect/disconnect request. Every call must include the requesting app identity and a one-time user gesture/consent token. The bridge must never expose cookies, password vaults, private keys, arbitrary filesystem paths, raw block devices, shell execution or system-administration methods.

This JSON is a policy specification, not an enforcement mechanism. Do not ship it as if it were an active security boundary until the browser's native code, system service, D-Bus policy, permission UI and integration tests enforce it. The current OS tree still needs that implementation and a real Gecko packaging/launch integration pass.

## Browser release gates

Before claiming deep integration is complete, test default-browser registration, URL handoff, portal file open/save, downloads and MIME handling, clipboard grants, password-manager isolation, multi-profile separation, private browsing cleanup, extension permissions, system theme, accessibility, GPU sandbox behavior, suspend/resume and network/VPN handoff. Test with both untrusted web content and a compromised extension model.
