# Ofox Display Protocol (OFDP/1)

OFDP/1 is a local Unix `SOCK_SEQPACKET` protocol between the native `ofox-win` service and applications built for olfoxOS.

## Wire format

The packed request/response record is 228 bytes. It contains a fixed magic, protocol version, message type, packet size, window ID, geometry, workspace, flags, application ID and title. The C++ definition and static size assertion are in `desktop/ofox-win/include/ofox/protocol.h`.

Current request types:

| Type | Meaning |
|---|---|
| `Ping` | Verify that a display service is alive |
| `Open` | Create an app-owned window |
| `Close` | Close an app-owned window |
| `Focus` | Focus an app-owned window |
| `SwitchWorkspace` | Select one of four workspaces |
| `Query` | Read current window/workspace summary |
| `AttachBuffer` | Pass a shared memory buffer using `SCM_RIGHTS` |
| `Commit` | Notify the service that a new frame is ready |

Responses use `Reply` or `Error` message types. The transport is local to the logged-in user and checks the peer process credentials.

## Shared surfaces

Applications allocate a memfd with size seals, map it writable in their own process, and pass the descriptor to the compositor. The compositor validates the peer PID, dimensions, file type and maximum allocation size before mapping the buffer read-only. App pixels do not control server-side titlebars, corners, focus state or window ownership.

## Versioning

The protocol version is deliberately fixed at 1 for this prototype. Incompatible changes require a version increment and a new static-size assertion. Do not silently change the packed record layout.

## Not yet present

Input-event delivery, app-to-compositor clipboard negotiation, drag-and-drop, accessibility semantics, presentation timing, GPU buffer handles, dmabuf modifiers, secure attention and persistent client lifecycle are not implemented in 1.4.0.
