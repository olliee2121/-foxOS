# Themes and Theme Store

Status: catalogue and browser preview implemented in this increment; native theme service is not implemented.

## Design direction

A restrained interface: simple geometry, clear typography, modest depth, soft shadows, rounded surfaces, consistent spacing and a small set of accent colours. The default should look finished without requiring users to tune dozens of options.

## Theme pack contract

A theme is a data-only package containing a versioned manifest, colour tokens, wallpaper references, icon/cursor references, supported window-decoration metrics, optional approved font/sound references, preview images and accessibility metadata.

Themes may not contain executable hooks, scripts, compositor binaries, PAM rules, privileged services, browser policies or system configuration. They never grant permissions or modify security settings. Installation is per-user under that user's data directory.

## Store behaviour

The planned native store supports curated categories, previews, device-layout compatibility, light/dark/automatic modes, contrast and reduced-motion labels, per-user install/update/disable/uninstall, reset-to-default and offline import. Ratings and public uploads stay disabled until moderation and signing infrastructure exists.

The preview website only changes its own preview. It does not install a desktop theme.

## Validation and integrity

A production store must verify signed catalogue metadata and signed theme archives, validate schema and size limits, reject path traversal, symlinks and executable payloads, and extract only approved data files. Invalid themes must fall back to the built-in default without blocking login.

Every theme must have readable contrast, visible keyboard focus, non-colour-only status indicators and a reduced-motion option.
