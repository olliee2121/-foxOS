# Desktop integration plan

The current AI service is a standalone local web application with a desktop launcher and a user systemd unit. It is not yet embedded into the future ofox-win shell.

## Intended desktop integration

- Assistant search action opens the local AI interface.
- Selected text can be sent only through an explicit user action and a preview confirmation.
- File access actions use a per-user portal and a file picker, never arbitrary absolute paths from model output.
- App actions are typed operations such as opening a settings page or launching an installed app by a trusted desktop ID.
- MCP tools are enumerated, described and approved individually.
- Notifications show provider, destination and action state without exposing secret values.

## Permission rules

The AI service and every third-party app run unprivileged. There is no generic command runner, root shell, direct package-manager operation or unrestricted file-browser endpoint. Administrative tasks must be separate, fixed-purpose broker actions, with a policy check, clear explanation and user authentication.

The assistant model must never grant its own permission, approve its own MCP call or modify the permission policy. The UI must show the exact action and relevant arguments before sending it to a broker.

## Future hardening gates

Before embedding this service in the desktop, add and test a mandatory Bubblewrap or equivalent sandbox for MCP processes, resource limits, file descriptor limits, output size limits, timeout enforcement, per-tool permission scopes and an auditable action log. The shell should communicate with the service over a private Unix socket or an authenticated loopback channel.
