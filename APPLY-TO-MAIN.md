# Apply olfoxOS 1.5.0 to main

This update is based on the exact `main` commit inspected on 2026-11-28:

`38a950999184c72e4c06b5e49409856df1b591b6`

The PowerShell script deliberately refuses to run if local or remote `main` has moved, if the working tree is dirty, or if `origin` points at another repository. It never force-pushes.

## Apply and review only

1. Download and extract the update bundle.
2. Open PowerShell in the extracted bundle directory.
3. Run:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\APPLY-TO-MAIN.ps1 -RepoPath "C:\path\to\-foxOS"
```

This copies the updated source and documentation, applies the narrow OFDP client lifecycle patch, and removes the obsolete 1.0 ISO-only workflow. It does not commit or push.

Review the local changes:

```powershell
Set-Location "C:\path\to\-foxOS"
git diff --check
git diff --stat
git diff
```

## Commit and push to main

After reviewing the patch, run from the extracted bundle directory:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\APPLY-TO-MAIN.ps1 -RepoPath "C:\path\to\-foxOS" -CommitAndPush
```

The script rechecks `origin/main`, stages only the listed olfoxOS update paths, creates one commit and uses a normal fast-forward push. It cannot overwrite a newer remote commit. If the branch changes or GitHub refuses the push, it stops and leaves your local changes intact.

## After pushing

Open the **Build olfoxOS downloadable packages** workflow:

https://github.com/olliee2121/-foxOS/actions/workflows/release-packages.yml

A push to `main` builds and uploads downloadable development packages as a workflow artifact. It does not publish an ISO. To publish package archives as a GitHub Release later, review the workflow and then create a version tag such as `v1.5.0`.

## Requirements

- A clean local clone of `olliee2121/-foxOS` on `main`.
- Git installed and configured with your commit identity.
- Existing GitHub credentials that permit pushing to this repository.
- PowerShell 5.1 or newer.

The package includes the kernel.org track-report script and offline metadata unit tests. The package also includes the `patches/ofox-client-lifecycle.patch` because the native SDK's client header/source already exist in your repository and must receive a small additive change.
