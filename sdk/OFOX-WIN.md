# ofox-win native display and window system

**Version:** 1.4.0 / OFDP protocol version 1  
**Status:** PARTIAL prototype, built and host-tested. Not yet a complete interactive production compositor.

## Native desktop model

olfoxOS 1.3 selects `ofox-win` as its native display and window service. The normal desktop does not start a Wayland compositor or an X11 server. Applications that target olfoxOS use the native **Ofox Display Protocol (OFDP/1)** and the `ofox-ui` client library.

The native stack is intentionally small:

- `ofox-win`: window ownership, workspace state, surface validation, server-side decorations, corner clipping and display output.
- `ofoxctl`: display service health and window/workspace administration.
- `ofox-shell`: first-party OFDP surface prototype for Home, Search, App Centre, File Hub, Workspaces, Backups, Security, Settings, About, TV and Recovery.
- `ofox-ui` (C++ static library): client surfaces and simple drawing primitives.
- `KmsBackend`: direct DRM/KMS dumb-buffer output when `libdrm-devel` was available at build time.

## Display output and limits

The direct KMS path selects a connected connector and preferred mode, allocates a DRM dumb buffer, and redraws using the CPU. It is not a Vulkan renderer and does not yet support GPU composition, hardware cursors, atomic multi-plane composition, hotplug recovery, multi-monitor layouts or robust logind/libseat device handoff. The current headless path is used by tests.

The 1.3 prototype currently renders client surfaces and applies compositor-owned rounded clipping. Its current app demo submits a frame and exits. Full application input routing, persistent client event channels, focus/keyboard/touch dispatch, move/resize gestures, accessibility APIs and complete app lifecycle handling remain integration work. The native Home screenshot is a visual and protocol smoke test, not evidence of a finished desktop session.

## OFDP/1 security properties in this implementation

- Unix `SOCK_SEQPACKET` socket under the session runtime directory, mode `0600`.
- Peer credentials checked with `SO_PEERCRED`; clients must be in the same logged-in UID session.
- Apps may only close/focus their own windows.
- Surface buffers arrive as file descriptors with `SCM_RIGHTS`.
- Surface geometry and allocation size are bounded; regular/sealable shared-memory files are required.
- The compositor maps surfaces read-only and owns the final clipping/decorations.
- No OFDP message grants system, root, kernel or repository permissions.

This is a user-session IPC boundary, not a complete sandbox. Applications still need Flatpak/bubblewrap/SELinux confinement and brokered portals.

## Build and test

```sh
cmake -S desktop/ofox-win -B build/ofox-win -DCMAKE_BUILD_TYPE=Release
cmake --build build/ofox-win --parallel
ctest --test-dir build/ofox-win --output-on-failure
```

With libdrm development headers, CMake enables the optional KMS path. Without them, the headless service still builds and can be tested.

```sh
OFOX_HEADLESS_PPM=dist/ofox-frame.ppm \
  build/ofox-win/ofox-win --backend headless --socket /tmp/ofox-test.sock
OFOX_SOCKET=/tmp/ofox-test.sock build/ofox-win/ofox-shell home
build/ofox-win/ofoxctl --socket /tmp/ofox-test.sock state
```

## Compatibility apps

Wayland and X11 are no longer the native display stack. Separate compatibility applications are planned to host legacy protocol clients and present their surfaces through OFDP. Their manifests and design notes are under `compat/wayland/` and `compat/x11/`. Those bridges are not implemented in 1.4.0; do not describe arbitrary Wayland/X11 desktop applications as working yet.
