# Cloud provider keys

## Supported adapters

| Provider | API integration | Key storage |
|---|---|---|
| OpenAI | `https://api.openai.com/v1/chat/completions` | Desktop Secret Service |
| Anthropic | `https://api.anthropic.com/v1/messages` | Desktop Secret Service |
| Ollama Cloud | `https://ollama.com/api/chat` | Desktop Secret Service |

## Setup

1. Start the olfoxOS AI service from your normal desktop account.
2. Open Settings → Cloud API keys.
3. Choose a provider and paste its API key into the password field.
4. Select Save key securely. The UI clears the input after the API confirms storage.
5. Check the credential status. The API returns only whether a key exists, never the secret value.
6. Select the matching provider in the assistant and enter a model ID accepted by that provider.

## Storage behaviour

The service calls `secret-tool` to store provider credentials in the user's Secret Service. Secret values are sent over standard input to `secret-tool`, not placed in process arguments. The ordinary settings file stores provider choice and model name only. If Secret Service cannot be reached, cloud-key saving and use are disabled. The implementation intentionally has no plain-text fallback.

## Safety

- Do not paste a key into chat, terminal logs, issue reports or screenshots.
- Treat a cloud prompt as external data transfer.
- Review provider billing limits independently.
- Revoke a key at its provider if you believe it has been exposed.
- Removing a key in olfoxOS removes its Secret Service item; it does not revoke the provider-side credential.
