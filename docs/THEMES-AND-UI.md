# Themes and interface guidelines

## Design intent

olfoxOS uses a restrained interface system: a small number of curated visual choices, consistent spacing, readable typography, rounded surfaces, clear focus indicators and short transitions. The goal is a system that feels coherent out of the box rather than exposing hundreds of settings.

## User choices

Users may choose from curated palettes, wallpapers, icon treatments, light/dark mode, accent colour and a few motion/accessibility preferences. The default theme should remain usable without opening Settings. Theme choices are per-user and must not require administrator access.

## Theme package rules

A theme package is data, not executable code. It may contain a validated manifest, colour tokens, wallpaper assets, icon assets, preview images and accessibility metadata. It must not include scripts, systemd units, PAM configuration, shared libraries, compositor binaries, browser policies or privileged services.

The Theme Store should verify catalogue metadata and archive hashes, reject path traversal and symlinks, enforce size limits, and install to the current user's data directory. An invalid theme must fall back to the built-in default without preventing login.

## Accessibility

Every built-in theme must define readable foreground/background combinations, visible keyboard focus, non-colour-only status indicators and a high-contrast option. Motion must respect the system reduced-motion setting. Touch controls should meet the project's minimum target-size policy and remain usable with keyboard navigation.

## Window-system responsibilities

The ofox-win compositor owns window decorations, clipping, focus and window identity. Themes may change approved decoration tokens, but an app cannot override the compositor's security UI, permission prompts or trusted system dialogs. Rounded corners are enforced by the compositor rather than by trusting application-provided borders.

## Current limitations

The visual design and artwork are present in source, but the complete native shell, live theme application service, GPU effects and all accessibility event paths are not finished. A theme preview or static screenshot is not proof of an integrated desktop feature.
