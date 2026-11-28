# olfoxOS Server edition operations

## Purpose

The Server profile is intended for simple self-hosting: static sites, reverse proxies, rootless containers and a local status interface. It shares the olfoxOS security model but is not a general-purpose remote root console.

## Service model

- Run application containers rootless wherever possible.
- Keep the container engine socket private to the owning account or administrator service.
- Do not expose the container engine API to the public network.
- Keep management endpoints bound to loopback or a management network protected by authentication.
- Use Caddy as the public TLS endpoint and reverse proxy where the supplied config is applicable.

## Hosting domains and subdomains

The host router maps an HTTP Host header to a validated site root under the configured sites directory. A configured default site handles direct-IP access and unknown hostnames. Each site root must remain inside the approved sites base directory after symlink resolution. Never permit a web client to choose an arbitrary filesystem path.

Before public exposure:

1. Configure DNS A/AAAA records for the intended hostnames.
2. Verify inbound firewall rules expose only the required web ports.
3. Configure Caddy hostnames and TLS policy.
4. Verify the default IP host does not expose private dashboards or directory listings.
5. Test unknown Host headers and traversal attempts.
6. Back up site content and configuration separately from system partitions.

## Containers

Prefer rootless Podman and reviewed OCI images. Pin production images by digest, review publisher provenance, limit capabilities, mount only required data directories and define CPU/memory/pids limits. Avoid `--privileged`, host PID/network namespaces and writable host root mounts. Docker CLI compatibility does not mean Docker daemon privileges should be granted to a regular web app.

## Cloud and remote administration

A future dashboard must use server-side Google identity-token verification, explicit device pairing, short-lived scoped tokens, audit records, rate limiting and revocation. A static GitHub Pages site cannot securely manage devices by itself. Do not put OAuth client secrets, API keys, update-signing keys or encryption passwords in website assets.

## Monitoring and backup

Monitor storage pressure, container restarts, certificate expiry, memory, CPU and update state. Diagnostics should be copyable and must redact tokens and private configuration. Back up site content, container manifests and application data; do not back up system images as part of routine cloud sync.

## Current limitations

The Server profile is a source/configuration foundation. The authenticated remote administration backend, production server installer, complete multi-tenant isolation, automated certificate lifecycle tests and disaster-recovery workflow are still required. Do not expose an experimental build directly to the public internet without a separate security review.
