# Native application development for ofox-win

## Overview

The native desktop uses the Ofox Display Protocol (OFDP/1). A normal desktop session does not depend on a Wayland compositor or X11 server. The display service owns window geometry, focus, workspace membership, titlebars and rounded clipping. Client applications provide bounded content surfaces.

Primary references:

- `sdk/OFDP-PROTOCOL.md` for the packet format and local IPC behavior;
- `sdk/OFOX-WIN.md` for implementation details, build commands and limitations;
- `sdk/ofox-win-include/ofox/` for the C++ client and protocol headers;
- `sdk/ofox-win-source/` for the current prototype implementation.

## Build the SDK

```sh
cmake -S sdk -B build/sdk -G Ninja \
  -DCMAKE_BUILD_TYPE=Debug -DOFOX_WITH_LIBDRM=OFF
cmake --build build/sdk --parallel
ctest --test-dir build/sdk --output-on-failure
```

For headless development, run the display service with a temporary socket path. Do not start the DRM/KMS backend from a normal desktop session unless the seat manager has explicitly handed the device to the process.

```sh
build/sdk/ofox-win --backend headless --socket /tmp/ofox-dev.sock
```

## Application identity and ownership

Each client identifies itself with a stable application ID. IDs should use reverse-domain naming, such as `org.example.notes`, and must not contain path separators. The compositor checks Unix peer credentials for the current user session. A client can manipulate only its own windows unless a narrowly controlled compositor action explicitly says otherwise.

The compositor, not the application, determines titlebar controls and the window corner radius. The client cannot request root privileges, read another application's surface, or select an arbitrary system socket.

## Memory surfaces

The prototype passes shared-memory file descriptors over Unix sockets using `SCM_RIGHTS`. Surface dimensions and total allocation are bounded. The server validates the descriptor, fixes its size and maps the surface read-only. Clients must not send unbounded dimensions or ordinary files as surfaces.

## Testing expectations

Native UI changes need unit tests for geometry and ownership, malformed packet tests, surface-size boundary tests, headless render snapshots and a QEMU integration run. GPU acceleration, keyboard/pointer/touch routing, accessibility events, multi-monitor hotplug and long-running app lifecycle are not complete in this prototype.

## Compatibility

Wayland and X11 are not native display servers in the target design. Legacy applications need separate compatibility hosts that translate or embed their surfaces into OFDP. Those bridges are not implemented merely because the protocol is documented. Do not advertise arbitrary Wayland or X11 programs as compatible until an actual application has been tested through its bridge.
