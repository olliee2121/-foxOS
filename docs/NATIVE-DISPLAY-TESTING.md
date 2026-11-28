# Native ofox-win display testing

## Scope

`ofox-win` is the native OFDP/1 display-service prototype. It is not Wayland or X11, and it does not yet provide a complete interactive desktop. It currently demonstrates a local Unix-socket protocol, peer-UID checks, window ownership, bounded shared-memory surfaces, compositor-owned decorations and rounded clipping, plus a headless or optional CPU-rendered DRM/KMS backend.

## Build safely in headless mode

Headless mode is the CI default because it does not acquire DRM master or take over a physical display:

```sh
cmake -S sdk -B build/ofox-win -G Ninja \
  -DCMAKE_BUILD_TYPE=Debug -DOFOX_WITH_LIBDRM=OFF
cmake --build build/ofox-win --parallel
ctest --test-dir build/ofox-win --output-on-failure
```

Render a deterministic reference frame:

```sh
mkdir -p dist
OFOX_HEADLESS_PPM=dist/ofox-reference.ppm \
  build/ofox-win/ofox-win --backend headless --socket /tmp/ofox-test.sock
```

For automated tests, prefer the built-in render-test mode so a compositor process does not need to own a user display:

```sh
build/ofox-win/ofox-win --backend headless --render-test dist/ofox-reference.ppm
```

## Current regression coverage

The CTest suite checks application-ID validation, title sanitization, invalid process IDs, invalid geometry/workspaces, owner-only focus/close, administrator close behavior, display-size clamping, rounded-corner metadata and the 48-window cap. A second test starts the compositor headlessly, connects a real OFDP client, opens a window, attaches a sealed shared-memory surface, commits a frame, and closes the window. It does not yet test a full interactive session or real kernel input devices.

## Required next protocol tests

- Truncated, oversized, malformed and unknown-version packets are rejected.
- Unexpected ancillary descriptors are closed and rejected.
- A client cannot attach or commit another process's surface.
- A client cannot close/focus another owner's window.
- Memfd size is fixed before compositor mapping; clients cannot shrink a mapped buffer.
- The client sends a best-effort close request on explicit close and normal process exit. Crash detection, PID reuse protection and compositor-side stale-client cleanup still need implementation.
- Socket path is created only inside a verified per-user runtime directory.
- A crashed client cannot stall the compositor event loop.
- Input events are routed only to the focused, entitled client.
- Display mode changes and hotplug never leave the physical output in an unusable state.

## Physical-display testing warning

The KMS backend can acquire DRM master and set a display mode. Do not run it on the only active desktop session or on a machine with unsaved work. Use a spare test machine and a recovery route. Start with headless tests, then test DRM/KMS only with an operator present and a known-good console/reboot path.

## Daily-driver blockers

The native stack still needs keyboard/pointer/touch routing, client lifecycle monitoring, move/resize and snapping input, multi-monitor hotplug, hardware cursors, GPU composition, accessibility APIs, clipboard and drag/drop protocols, screen capture permission mediation, robust logind/libseat device handoff and a production greeter/session supervisor.
