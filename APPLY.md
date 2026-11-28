# Apply olfoxOS 1.7.0 web-control update

This update is based on `main` commit `4e65abd43880f075960f2498d57c92eeeee190b1` (checked 28 November 2026). The apply scripts refuse to patch a different base or a dirty working tree. Do not remove those checks.

## 1. Protect your current work

In your existing `-foxOS` clone:

```bash
git status --short
git stash push -u -m "Before olfoxOS 1.7.0 web-control update"
git switch main
git pull --ff-only origin main
git rev-parse HEAD
```

The last command must show:

```text
4e65abd43880f075960f2498d57c92eeeee190b1
```

If it shows a different commit, stop. The apply script intentionally refuses to overwrite a newer checkout. Do not force-push or reset your branch to make the script pass.

## 2. Extract and apply

Extract this archive to a temporary folder, separate from the repository. On FydeOS/Linux, run:

```bash
bash /path/to/olfoxos-next-update/APPLY-OLFOXOS-UPDATE.sh /path/to/-foxOS --run-local-checks
```

To apply without running the optional local checks:

```bash
bash /path/to/olfoxos-next-update/APPLY-OLFOXOS-UPDATE.sh /path/to/-foxOS
```

On Windows PowerShell 5.1:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\APPLY-OLFOXOS-UPDATE.ps1 -RepoPath "C:\path\to\-foxOS"
```

Add `-RunLocalChecks` to run the available Bash builds and tests from Git Bash. PowerShell itself does not build the Linux OS image.

## 3. Review the changes

```bash
cd /path/to/-foxOS
git diff --check
git diff --stat
git status --short
```

Inspect the website pages and the changes under `cmd/`, `internal/`, `scripts/`, `config/systemd/user/`, `packaging/nas-agent/` and `.github/workflows/` before committing.

When satisfied, use the apply script's explicit commit-and-push option or commit manually. No force-push is used. The update has not been pushed to GitHub by the assistant.

## 4. Cloud build

After the update is committed and pushed, open:

<https://github.com/olliee2121/-foxOS/actions/workflows/release-packages.yml>

A push to `main` or a manual run executes tests and builds developer packages. A `v*` tag publishes those packages as a GitHub Release. The workflow now invokes shell scripts through Bash, uses Node 24-compatible actions and disables Go dependency caching because this repository does not have a `go.sum`.

Expected new downloadable output includes `olfoxOS-1.7.0-web-control-agents.tar.gz` and its `WEB-CONTROL-SHA256SUMS.txt`. It contains the host-built local VM agent and cross-built NAS agent binaries for Linux AMD64, ARM64 and RISC-V64.

**Important:** this workflow is a developer-package build. It is not a boot-tested installer ISO, and a passing CI run does not qualify the full OS for daily-driver use.

## 5. Use the website features

- **VM Workspace:** open `/vm/`, start the local `olfox-vm-agent` user service and import `.iso`, `.img`, `.raw`, `.qcow2`, `.vdi`, `.vhd`, `.vhdx` or `.vmdk` files from the computer that will host QEMU. The agent listens on loopback only. VM display windows still open locally.
- **NAS Control:** open `/nas/`, install the rootless `olfox-nas-agent` on each NAS, configure HTTPS and pair it with the one-time token. NAS administration is website-only; no NAS desktop application is installed in olfoxOS.

Read `docs/WEB-CONTROL.md` and `packaging/nas-agent/README.md` before exposing the NAS agent to a network. Do not expose port 9419 directly to the public internet; use a private VPN/network.
