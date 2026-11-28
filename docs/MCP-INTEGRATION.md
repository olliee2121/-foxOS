# Local MCP connections

This development build supports the Model Context Protocol over local standard input/output (stdio). The client launches a user-selected executable as a subprocess and exchanges newline-delimited JSON-RPC messages.

## What the UI does

1. You enter an absolute executable path, a display name, an ID and a JSON array of arguments.
2. The connector starts the exact executable directly. It does not invoke a shell.
3. It probes modern MCP using `server/discover` for protocol version `2026-07-28`. If discovery fails, it attempts the legacy `initialize` handshake for `2025-11-25`.
4. It lists tools and displays their advertised descriptions and input schema.
5. To invoke a tool, you enter JSON arguments, review the final call details and confirm that one invocation.

References: the official [stdio transport specification](https://github.com/modelcontextprotocol/modelcontextprotocol/blob/main/docs/specification/2026-07-28/basic/transports/stdio.mdx) and [tool specification](https://github.com/modelcontextprotocol/modelcontextprotocol/blob/main/docs/specification/2026-07-28/server/tools.mdx).

## Important security boundary

MCP is an integration protocol, not a sandbox. A local MCP process runs as the signed-in user and may read, modify or transmit any data that user can access, subject to normal OS permissions. Per-call approval helps prevent silent actions, but does not make an untrusted MCP server safe. Only connect software you trust.

The connector refuses to run as root and blocks common privilege-management executable names. It passes a reduced environment, uses an absolute executable path, resolves symbolic links and avoids shell interpretation. **It does not yet put the MCP process in a kernel-enforced filesystem/network sandbox.** A Bubblewrap-based profile system is planned; until it is implemented and tested, treat each MCP server as trusted user software.

## Current limitations

- Local stdio only; no remote HTTP MCP endpoint support.
- Tool list pagination is not yet implemented.
- Model-driven tool planning and execution are not yet wired into chat.
- No automatic restart/reconnect policy.
- The UI displays tool input schemas but does not yet provide schema-generated forms.
- Every call is individually approved; there is no always-allow mode.


## Included Notes MCP server

The development kit includes `olfox-mcp-notes`, an optional local server with three tools:

- `create_note`: create a note with a title and text, limited to 20 KiB of content.
- `list_notes`: list note IDs, titles and timestamps without returning note contents.
- `read_note`: read a note by its generated identifier.

Notes are stored under `$XDG_DATA_HOME/olfoxos/ai-notes` or `~/.local/share/olfoxos/ai-notes`, with a mode-0700 directory and mode-0600 note files. Its tool schema does not accept a filesystem path. The note store rejects path traversal, symlink files and oversized contents. It does not expose edit/delete, shell, package, system settings or root operations.

Build it with `go build -o ./dist/olfox-mcp-notes ./cmd/olfox-mcp-notes`, then register its absolute path on the Local MCP page. It still runs as the signed-in user and still requires individual approval for every tool call.
