# olfoxOS 1.2.0 AI integration foundation

**A Linux operating-system project with a custom desktop direction, security-first architecture and an open distribution-building base.**

This development increment adds a runnable local AI assistant service and a multi-page website/documentation set. It builds on the 1.1 foundation's release-channel, kernel-policy and theme-store work.

## Project editions

| Edition | Purpose | Official installer ISO |
|---|---|---|
| **olfoxOS** | Curated consumer operating system | Not available yet |
| **O-foxOS** | Source-only base for custom derivative distributions | None by design |

## What's included in this increment

- Go AI assistant service with a loopback-only HTTP API.
- Ollama local model discovery, non-streaming chat and model downloads.
- Cloud adapters for OpenAI, Anthropic and Ollama Cloud.
- Desktop Secret Service key storage through `secret-tool`, with no plaintext fallback.
- Local MCP stdio connector with modern `server/discover` and legacy handshake fallback.
- Tool list and schema inspection, with a separate confirmation for each tool invocation.
- Seven local UI pages: Assistant, Model Library, Settings, Local MCP, Privacy, Help and About/Diagnostics.
- Multi-page public site: home, downloads, features, documentation, AI assistant and theme store.
- Detailed AI, cloud credentials, MCP, security, release and daily-driver documentation, plus operations, model-selection, troubleshooting and desktop-integration guides.
- Harmless `olfox-mcp-echo` test server and `olfox-mcp-notes` scoped personal-notes server. The notes server can create, list and read only within its dedicated per-user notes folder.
- User-scoped systemd service and install script.

## Build and test

Requirements: Go 1.23+, Bash, `jq`. Node.js is optional for JavaScript syntax validation.

```sh
./scripts/validate.sh
./scripts/build-ai.sh
```

Build both binaries:

```sh
go build -o ./dist/olfox-ai ./cmd/olfox-ai
go build -o ./dist/olfox-mcp-echo ./cmd/olfox-mcp-echo
go build -o ./dist/olfox-mcp-notes ./cmd/olfox-mcp-notes

# Build linux/amd64, linux/arm64 and linux/riscv64 binaries
./scripts/build-all-arches.sh
```

Run the service as a normal user, never root:

```sh
./dist/olfox-ai -listen 127.0.0.1:8765
```

Open `http://127.0.0.1:8765/ai/`. The service binds to loopback only. `-open` prints the URL; it does not launch a browser.

To install a user service and desktop entry:

```sh
./scripts/install-ai-user.sh
systemctl --user enable --now olfox-ai.service
```

## AI providers

| Provider | Status | Notes |
|---|---|---|
| Ollama local | Implemented | Loopback only; lists, chats and pulls models |
| OpenAI | Implemented adapter | User supplies API key and model ID |
| Anthropic | Implemented adapter | User supplies API key and model ID |
| Ollama Cloud | Implemented adapter | User supplies API key and model ID |

Cloud model discovery, streaming chat and audio are not implemented. Provider keys are stored in the signed-in desktop Secret Service. If it is unavailable, cloud-key saving is disabled rather than storing credentials in a plain file.

## MCP action support

The local MCP page can register a local stdio server, discover its tools and show input schemas. The included Notes MCP server provides real local actions to create, list and read notes in a dedicated notes folder, without accepting arbitrary filesystem paths. A user can manually invoke a tool after reviewing its arguments and confirming that individual call. The connector does not run as root.

**Important:** MCP servers are subprocesses running as the current user. This build does not yet enforce a dedicated Bubblewrap filesystem/network sandbox. Only connect software you trust. Model-driven tool selection is not yet wired into chat, so the assistant cannot silently decide to call a tool.

## Security boundaries

- `olfox-ai` refuses to start as root.
- API binding, peer address and Host are restricted to loopback.
- Mutating API endpoints require a random same-origin request token.
- Content Security Policy and strict request-body limits are enabled.
- Settings are stored per user with mode `0600`.
- API keys are held by Secret Service, never written to ordinary settings files.
- There is no root command endpoint.

These controls protect the local integration service; they are not a substitute for the complete OS security architecture, kernel sandboxing or verified boot.

## Local interface pages

When the service is running, these routes are available:

- `/ai/` Assistant chat and provider selection.
- `/models/` Local model inventory, filtering and downloads.
- `/settings/` Provider defaults and cloud-key management.
- `/mcp/` Local MCP server registration, tool inspection and per-call approval.
- `/privacy/` Data destination and credential status.
- `/help/` Troubleshooting and a copy-safe diagnostics summary.
- `/about/` Service information and diagnostics.

## Download centre

Run `./scripts/package-release.sh` to produce the real downloadable archives in `dist/` and populate `website/downloads/`. The website lives in `website/`. It has separate pages for the landing page, downloads, features, documentation, AI and Theme Store. The local assistant has seven routes: `/ai/`, `/models/`, `/settings/`, `/mcp/`, `/privacy/`, `/help/` and `/about/`. The downloads page includes a working development-kit/source link when the package bundle is generated, plus direct links to the GitHub source snapshot and release page.

## Daily-driver status

This is **not a bootable or daily-driver OS release**. The project still needs an integrated compositor/window manager, production installer, A/B updater, recovery implementation, TPM/Secure Boot chain, full app sandbox, signed repository, hardware validation, and physical-device tests. Do not flash this development increment onto a device.
