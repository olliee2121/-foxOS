# AI service security model

## Process identity

`olfox-ai` refuses to start as root. The MCP connector also refuses to launch server processes from a root session. AI chat endpoints do not expose a generic command executor, filesystem browser or system-administration API.

## Local API

- Bind address is loopback-only and checked at startup.
- Every request is checked for loopback peer and loopback Host header.
- Cross-origin `Origin` headers are rejected.
- Mutating API endpoints require a random per-process token delivered by a same-origin GET endpoint and returned in `X-Olfox-Request`.
- Security headers include CSP, frame denial, MIME sniffing denial and restricted browser permissions.
- JSON request bodies are limited to 1 MiB and unknown fields are rejected.

This is a local desktop service boundary, not a replacement for a full OS sandbox or a defense against malware already running as the same user.

## Cloud keys

Secrets are stored through the user's desktop Secret Service using `secret-tool`. They do not appear in settings JSON or provider-status responses. When Secret Service is missing, cloud key storage is unavailable. No unencrypted file fallback is permitted.

## MCP connections

MCP local processes execute as the user, not root. The exact executable path and arguments are stored per user. Each tool call needs a fresh affirmative confirmation. A compromised or malicious server may still read or change user-accessible content. The UI and documentation call this out explicitly.

## AI content is not authority

Model output is untrusted text. It cannot change OS settings, install packages, edit protected system paths or execute commands through this service. A future action planner must use a fixed list of typed, least-privilege actions and require a human approval that the model cannot simulate.
