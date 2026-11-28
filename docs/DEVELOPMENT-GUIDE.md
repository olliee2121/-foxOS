# AI assistant development guide

## Requirements

- Go 1.23 or newer.
- A desktop session with Secret Service (`secret-tool`) for cloud API key storage.
- Ollama installed and running for local inference.
- A Linux account that is not root.

## Test and run

```sh
go test ./...
go test -race ./...
go vet ./...
go build -o ./dist/olfox-ai ./cmd/olfox-ai
./dist/olfox-ai -listen 127.0.0.1:8765 -open
```

Open `http://127.0.0.1:8765/ai/`. The `-open` option prints the URL; it does not launch a browser.

## Install to the current user

```sh
./scripts/install-ai-user.sh
```

This builds and installs the binary into `~/.local/bin`, installs a desktop launcher and a user systemd unit. It does not use sudo. Start the user service with:

```sh
systemctl --user enable --now olfox-ai.service
systemctl --user status olfox-ai.service
```

## Settings and logs

Settings are saved to `$XDG_CONFIG_HOME/olfoxos/ai-assistant/settings.json` or `~/.config/olfoxos/ai-assistant/settings.json`. The service logs startup and error messages to its terminal or user journal. API keys are not written to logs. Browser chat history is transient.

## Multi-architecture builds and release packages

Build standalone Linux binaries for AMD64, ARM64 and RISC-V64:

```sh
./scripts/build-all-arches.sh
```

Package the source archive, O-foxOS source-only kit, development kit, offline docs, cross-architecture tools and website deployment bundle:

```sh
./scripts/package-release.sh
```

The script requires `tar`, `zip`, `sha256sum`, `jq` and Go. It runs validation before packaging. The development kit includes the compiled command-line tools; the O-foxOS kit intentionally excludes prebuilt binaries. No installer ISO is produced by this package script.

## Tests

Unit tests cover loopback endpoint validation, settings validation, provider response parsing, approval rejection and HTTP route protections. Integration tests with a real Ollama daemon or third-party MCP servers are optional and should never be part of an untrusted pull request's automatic job.
