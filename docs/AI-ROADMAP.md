# AI roadmap

## Implemented in this source foundation

- Go local service with loopback-only HTTP interface.
- Ollama local model discovery, non-streaming chat and model pull.
- OpenAI, Anthropic and Ollama Cloud chat adapters.
- Desktop Secret Service key storage via `secret-tool`; no plain-text fallback.
- Local MCP stdio connector with modern discovery and legacy handshake fallback.
- Per-tool invocation approval and tool schema display.
- Included personal Notes MCP server with scoped create/list/read operations.
- Seven-page local UI: Assistant, Model Library, Settings, MCP, Privacy, Help and About/Diagnostics.
- Copy-safe service diagnostics from the Help page.
- User-scoped settings and a no-root startup rule.

## Next

1. Token streaming and cancellable model-download/generation progress.
2. MCP sandbox profiles using user namespaces and Bubblewrap, with explicit network and filesystem grants.
3. Schema-driven argument forms, tool result rendering and a model-mediated planner that cannot approve its own calls.
4. Typed desktop actions for opening settings pages, creating notes and searching approved user folders.
5. Encrypted local conversation history with a clear-history switch.
6. Accessibility improvements, keyboard shortcuts, voice dictation and optional speech output.
7. GTK shell embedding and signed, reproducible OS packages.

## Not a promise

An integration appearing in this roadmap is not currently supported just because its UI has been sketched. Each item must be implemented, tested and documented before being labelled available.
