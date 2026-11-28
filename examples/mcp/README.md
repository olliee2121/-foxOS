# Local MCP echo server example

Build it from the repository root:

```sh
go build -o ./dist/olfox-mcp-echo ./cmd/olfox-mcp-echo
```

Open olfoxOS AI → Local MCP and add:

- ID: `echo-demo`
- Name: `Echo demo`
- Executable: the absolute path to `dist/olfox-mcp-echo`
- Arguments: `[]`

Connect it, inspect `echo_text`, enter `{"text":"hello"}`, and approve the call. The example returns the text and does not access files, network or system settings.

This is a demonstration server, not a production MCP integration. It implements the current stateless protocol version used by this development client.


## Scoped notes server

Build `olfox-mcp-notes`:

```sh
go build -o ./dist/olfox-mcp-notes ./cmd/olfox-mcp-notes
```

Register the binary's absolute path on the Local MCP page. It exposes `create_note`, `list_notes` and `read_note`. It stores data only inside the current user's olfoxOS AI notes directory. It accepts a note ID, never a path. Each operation still needs your approval in the UI.
