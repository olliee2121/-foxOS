# AI assistant operations manual

This guide describes the operational boundaries of the olfoxOS AI development service. It is not a guide to a finished desktop OS.

## Start and stop

Run `olfox-ai` from a normal user session. The default listener is `127.0.0.1:8765`. Do not put it behind a public reverse proxy and do not change it to `0.0.0.0`. In the packaged user service, use:

```sh
systemctl --user enable --now olfox-ai.service
systemctl --user status olfox-ai.service
journalctl --user -u olfox-ai.service -n 100 --no-pager
systemctl --user stop olfox-ai.service
```

The application explicitly refuses root execution. The systemd user unit adds restrictions, including `NoNewPrivileges`, a private temporary directory and read-only system/home views with narrow write paths. This is defence in depth, not a fully sandboxed desktop application.

## First-use sequence

1. Start Ollama locally.
2. Open `http://127.0.0.1:8765/`.
3. Go to Model Library and refresh.
4. Download a model whose licence, memory needs and size are acceptable.
5. Return to AI Assistant, choose Local · Ollama and select the installed model.
6. Use Settings only when you want to configure a cloud provider or appearance preference.
7. Use Local MCP only for trusted local programs, and review each tool and its arguments.

## Model storage

Ollama controls its own model-storage paths. The olfoxOS UI does not move or delete model files. Keep enough free space for the model download plus temporary layers. A failed pull can leave cached layers managed by Ollama.

## Cloud mode

Cloud adapters require a saved key in the desktop Secret Service. Select the matching provider in Assistant, enter that provider's model identifier and send a prompt. A cloud prompt leaves the device. Provider-specific usage, pricing, retention and region policies apply. Disable cloud use by removing the saved key and switching back to Local.

## Safe diagnostics

The Help page's Copy diagnostics button copies only service version, Ollama availability/model count, keyring availability, configured MCP count and a high-level permissions statement. It does not collect prompts, key values, filesystem contents or MCP arguments. Review any material manually before attaching it to a public issue.

## Troubleshooting checks

- **Assistant page not loading:** check `systemctl --user status olfox-ai.service`, then review the user journal.
- **Local model list empty:** check that Ollama is running and that `http://127.0.0.1:11434/api/tags` responds locally.
- **Cloud key storage unavailable:** confirm a Secret Service provider is installed and unlocked; there is intentionally no plain-file fallback.
- **MCP discovery times out:** verify the absolute executable path, execute bit, runtime dependencies and stdio transport behaviour.
- **Settings request rejected:** reload the local page so it receives a fresh same-process request token. Do not copy tokens into logs or issue reports.

## Uninstall

Stop and disable the user service, remove the desktop entry and binary, then decide separately whether to retain user configuration and saved credentials. Removing the app does not automatically revoke cloud API keys at their provider. Revoke a key at the provider if it should no longer be valid.
