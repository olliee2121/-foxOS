# Troubleshooting the AI integration

## Service starts and immediately exits

The service must run as an unprivileged user. Check the user journal and make sure the chosen loopback port is not already in use. The installer targets a systemd user session; systems without a user systemd instance must launch the binary manually.

## The browser says the local request token is invalid

The request token is generated for one running service process. Reload the local app page after restarting the service. Do not script state-changing API calls without retrieving a fresh token from `/api/v1/session`.

## The browser cannot connect to Ollama

The client allows only loopback HTTP URLs with an explicit port. Confirm Ollama is running locally. This is intentional; a remote Ollama host is not accepted by this build.

## Cloud provider returns an error

Check the provider selection, manually entered model ID, API key status and provider account limits. Credentials are stored via Secret Service. If the keyring is locked or unavailable, cloud mode cannot use a key. The app does not save credentials in a normal JSON file.

## MCP connection fails

MCP configuration requires an absolute executable path. The path must exist, be executable and run as a standard user process. The demo server can be built with `go build -o ./dist/olfox-mcp-echo ./cmd/olfox-mcp-echo`.

A successful connection only means the MCP handshake and tool discovery succeeded. It does not guarantee that the server is safe. Every MCP process runs with the user's permissions; this development build does not provide a mandatory kernel sandbox.

## Collecting a report

Use Help → Copy diagnostics. Add the page/action, exact safe error message and whether the problem is repeatable. Never include API keys, passwords, request tokens, chat prompts, private files or unredacted command arguments.
