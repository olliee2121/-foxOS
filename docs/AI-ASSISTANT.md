# olfoxOS AI Assistant

Status: runnable development service. The UI and Go service in this increment can be built and started locally. Native desktop integration, signed OS packaging and model-driven tool orchestration remain incomplete.

## Architecture

- `cmd/olfox-ai`: unprivileged local HTTP application entry point.
- `internal/ai`: Ollama and cloud-provider adapters.
- `internal/config`: validated, per-user preferences in `$XDG_CONFIG_HOME/olfoxos/ai-assistant/settings.json` (mode 0600).
- `internal/secrets`: API key storage via the desktop Secret Service command-line client `secret-tool`.
- `internal/mcp`: local MCP stdio process connector and tool request client.
- `internal/server`: loopback-only HTTP API and embedded multi-page interface.

The API binds to `127.0.0.1:8765` by default. It rejects non-loopback listen addresses, verifies remote peer and Host headers, applies a Content Security Policy, disables cross-origin requests and requires a one-process CSRF token for writes.

## Local Ollama

Install Ollama using its official installation instructions. Start its local service and pull a model in the AI page. The assistant reads model names through `GET /api/tags`, chats through `POST /api/chat`, and downloads a model through `POST /api/pull`. The local adapter only accepts HTTP loopback URLs. It does not accept a remote host.

The pull endpoint can run for hours. The current UI waits for completion and does not yet expose live progress or a cancel button. Ollama may resume interrupted model pulls. Large models require substantial disk space and memory. Check the model's size and license before downloading it.

## Cloud providers

Supported providers in this build:

- OpenAI Chat Completions API.
- Anthropic Messages API.
- Ollama Cloud chat API.

Set a model ID manually for cloud providers. Automatic cloud model discovery is not implemented. Keys are stored with Secret Service. If `secret-tool` or the unlocked keyring is unavailable, the app leaves cloud keys disabled instead of falling back to plain-text files.

Cloud prompts leave the device and are subject to the selected provider's terms, retention, privacy and billing rules. Local Ollama requests are sent only to the loopback service configured by the user.

## Chat history

The current web UI keeps a short rolling message list in browser memory. It is not persisted between page loads and is not included in system backup. Streaming tokens, voice support, attachments and context-window management are future work.

## Action capabilities

MCP servers can be registered and connected from the Local MCP page. The current build lets the user inspect advertised tools and invoke a chosen tool after reviewing its exact JSON arguments in a confirmation dialog. **The chat model does not yet autonomously select MCP tools.** There is no shell command tool, root endpoint or generic privileged action API.

The next implementation stage is a bounded action planner that can only select from the user's explicitly enabled MCP tool list, must show the exact arguments, and requires a separate approval for every invocation. It must not be able to approve its own actions.
