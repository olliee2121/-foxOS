[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)][string]$RepoPath,
    [switch]$CommitAndPush,
    [switch]$RunLocalChecks
)
$ErrorActionPreference = 'Stop'
$ExpectedBase = '4e65abd43880f075960f2498d57c92eeeee190b1'
$SourceRoot = Split-Path -Parent $MyInvocation.MyCommand.Path

function Invoke-Git([string[]]$Arguments) {
    $result = & git @Arguments 2>&1
    if ($LASTEXITCODE -ne 0) { throw "git $($Arguments -join ' ') failed: $result" }
    return ($result | Out-String).Trim()
}

function Copy-Tree([string]$Source, [string]$Destination) {
    if (-not (Test-Path -LiteralPath $Source -PathType Container)) { return }
    New-Item -ItemType Directory -Path $Destination -Force | Out-Null
    Get-ChildItem -LiteralPath $Source -Force | ForEach-Object {
        $target = Join-Path $Destination $_.Name
        if ($_.PSIsContainer) {
            Copy-Tree -Source $_.FullName -Destination $target
        } else {
            Copy-Item -LiteralPath $_.FullName -Destination $target -Force
        }
    }
}

function Replace-TextOnce([string]$Path, [string]$Old, [string]$New, [string]$Description) {
    $content = [System.IO.File]::ReadAllText($Path)
    if (-not $content.Contains($Old)) { throw "Expected source text was not found while patching $Description ($Path). No silent partial patch will be accepted." }
    $content = $content.Replace($Old, $New)
    [System.IO.File]::WriteAllText($Path, $content, ([System.Text.UTF8Encoding]::new($false)))
}

$Repo = (Resolve-Path -LiteralPath $RepoPath).Path
if (-not (Test-Path (Join-Path $Repo '.git'))) { throw "RepoPath is not a Git working tree: $Repo" }
$branch = Invoke-Git @('-C', $Repo, 'branch', '--show-current')
if ($branch -ne 'main') { throw "Switch to the main branch before applying this update. Current branch: $branch" }
$remoteUrl = Invoke-Git @('-C', $Repo, 'remote', 'get-url', 'origin')
if ($remoteUrl -notmatch 'olliee2121[/:]-foxOS(?:\.git)?$') { throw "origin does not point to olliee2121/-foxOS: $remoteUrl" }
$dirty = Invoke-Git @('-C', $Repo, 'status', '--porcelain', '--untracked-files=all')
if ($dirty) { throw 'Working tree is not clean. Stash or commit your work first; this script will not overwrite local edits.' }
$head = Invoke-Git @('-C', $Repo, 'rev-parse', 'HEAD')
$ancestorCheck = & git -C $Repo merge-base --is-ancestor $ExpectedBase HEAD 2>$null
if ($LASTEXITCODE -ne 0) { throw "Local main is not based on expected source commit $ExpectedBase. Fetch and inspect changes before applying." }
$remoteLine = Invoke-Git @('-C', $Repo, 'ls-remote', 'origin', 'refs/heads/main')
$remoteHead = ($remoteLine -split '\s+')[0]
if ($remoteHead -ne $ExpectedBase) {
    throw "Remote main changed since this update was prepared. Expected $ExpectedBase but found $remoteHead. Refusing to apply a stale patch."
}

Write-Host "Applying olfoxOS update to $Repo" -ForegroundColor Cyan
foreach ($relative in @('apps', 'scripts', 'tests', 'docs', 'config', '.github/workflows', 'build/kiwi', 'cmd', 'internal', 'packaging', 'website')) {
    Copy-Tree -Source (Join-Path $SourceRoot $relative) -Destination (Join-Path $Repo $relative)
}
Copy-Item -LiteralPath (Join-Path $SourceRoot 'Containerfile.fedora') -Destination (Join-Path $Repo 'Containerfile.fedora') -Force
Copy-Item -LiteralPath (Join-Path $SourceRoot 'README.md') -Destination (Join-Path $Repo 'README.md') -Force
Copy-Item -LiteralPath (Join-Path $SourceRoot 'VERSION') -Destination (Join-Path $Repo 'VERSION') -Force

# Execute shell scripts explicitly. This fixes exit 126 even when Git recorded 100644 modes.
$packageScript = Join-Path $Repo 'scripts/package-devkit.sh'
Replace-TextOnce $packageScript 'OLFOX_GOARCH="$arch" OLFOX_GO_OUT_DIR="$ROOT/dist/bin/$arch" ./scripts/build-go-tools.sh' 'OLFOX_GOARCH="$arch" OLFOX_GO_OUT_DIR="$ROOT/dist/bin/$arch" bash ./scripts/build-go-tools.sh' 'package-devkit nested Go cross-build'
Replace-TextOnce $packageScript './scripts/build-all-arches.sh' 'bash ./scripts/build-all-arches.sh' 'package-devkit AI/MCP cross-build'
Replace-TextOnce $packageScript 'internal packaging scripts sdk ui website' 'internal packaging scripts sdk tests ui website' 'include web integration tests in source archives'
Replace-TextOnce $packageScript 'while IFS= read -r -d' ('bash tests/test-web-control.sh' + "`n" + 'while IFS= read -r -d') 'run web-control tests during package build'
$packageAnchor = 'mkdir -p dist/bin dist/native build/package-devkit'
Replace-TextOnce $packageScript $packageAnchor ('bash scripts/build-web-agents.sh' + "`n" + $packageAnchor) 'build VM and NAS agents during package runs'
Replace-TextOnce $packageScript $packageAnchor "[[ -x dist/java-runtime/bin/java ]] || { echo 'Build compact Java runtime first: bash scripts/build-java-runtime.sh' >&2; exit 2; }`n[[ -s dist/usb-flasher/olfoxos-usb-flasher.jar ]] || { echo 'Build USB flasher first: bash scripts/build-usb-flasher.sh' >&2; exit 2; }`n[[ -s dist/vpn-manager/olfoxos-vpn-manager.jar ]] || { echo 'Build VPN manager first: bash scripts/build-vpn-manager.sh' >&2; exit 2; }`n[[ -x dist/web-agents/olfox-vm-agent && -x dist/nas-agent/amd64/olfox-nas-agent ]] || { echo 'Build web agents first: bash scripts/build-web-agents.sh' >&2; exit 2; }`n$packageAnchor" 'require desktop integration outputs before packaging'
Replace-TextOnce $packageScript '"OFDP client/server IPC smoke test"' '"OFDP client/server IPC smoke test", "Java OFXIMG and native USB flasher checks", "VPN manager parser check", "browser launcher and kernel integration tests", "website VM/NAS agent tests"' 'developer build manifest checks'
Replace-TextOnce $packageScript 'cp -a dist/native "$STAGE/prebuilt-tools/"' "cp -a dist/native `"`$STAGE/prebuilt-tools/`"`nif [[ -d dist/java-runtime ]]; then cp -a dist/java-runtime `"`$STAGE/prebuilt-tools/`"; fi`nif [[ -d dist/usb-flasher ]]; then cp -a dist/usb-flasher `"`$STAGE/prebuilt-tools/`"; fi`nif [[ -d dist/vpn-manager ]]; then cp -a dist/vpn-manager `"`$STAGE/prebuilt-tools/`"; fi`nif [[ -d dist/web-agents ]]; then cp -a dist/web-agents `"`$STAGE/prebuilt-tools/`"; fi`nif [[ -d dist/nas-agent ]]; then cp -a dist/nas-agent `"`$STAGE/prebuilt-tools/`"; fi" 'include browser control binaries in developer kit'

$toolsScript = Join-Path $Repo 'scripts/build-tools.sh'
Replace-TextOnce $toolsScript './scripts/build-go-tools.sh' 'bash ./scripts/build-go-tools.sh' 'build-tools Go invocation'
$toolsContent = [System.IO.File]::ReadAllText($toolsScript)
if (-not $toolsContent.Contains('bash ./scripts/build-web-agents.sh')) {
    Replace-TextOnce $toolsScript 'bash ./scripts/build-go-tools.sh' ('bash ./scripts/build-go-tools.sh' + "`n" + 'bash ./scripts/build-web-agents.sh') 'build local VM and NAS agents'
}

$imageScript = Join-Path $Repo 'scripts/build-image.sh'
Replace-TextOnce $imageScript './scripts/validate.sh' 'bash ./scripts/validate.sh' 'image validation invocation'
Replace-TextOnce $imageScript './scripts/build-tools.sh' 'bash ./scripts/build-tools.sh' 'image tools invocation'
Replace-TextOnce $imageScript './scripts/stage-overlay.sh' 'bash ./scripts/stage-overlay.sh' 'image overlay invocation'
Replace-TextOnce $imageScript 'bash ./scripts/build-tools.sh' "bash ./scripts/build-tools.sh`nbash ./scripts/build-java-runtime.sh`nbash ./scripts/build-usb-flasher.sh`nbash ./scripts/build-vpn-manager.sh" 'build desktop integration tools before image staging'
$imageVersion = [System.IO.File]::ReadAllText((Join-Path $Repo 'VERSION')).Trim()
$imageText = [System.IO.File]::ReadAllText($imageScript)
$imageText = $imageText.Replace('olfoxOS-1.0.0-x86_64-development', "olfoxOS-$imageVersion-x86_64-development")
[System.IO.File]::WriteAllText($imageScript, $imageText, ([System.Text.UTF8Encoding]::new($false)))

$stageScript = Join-Path $Repo 'scripts/stage-overlay.sh'
$dirsOld = '  "$OVERLAY/usr/share/olfoxos/examples" \'
$dirsNew = @'
  "$OVERLAY/usr/share/olfoxos/examples" \
  "$OVERLAY/usr/share/olfoxos/browser" \
  "$OVERLAY/usr/share/olfoxos/kernel" \
  "$OVERLAY/usr/share/olfoxos/usb-flasher" \
  "$OVERLAY/usr/share/olfoxos/vpn-manager" \
  "$OVERLAY/usr/share/olfoxos/maintenance" \
  "$OVERLAY/usr/libexec/olfoxos" \
  "$OVERLAY/usr/lib/olfoxos" \
  "$OVERLAY/etc/NetworkManager/conf.d" \
  "$OVERLAY/etc/sysctl.d" \
'@
Replace-TextOnce $stageScript $dirsOld $dirsNew 'overlay directory additions'
$installAnchor = 'install -m 0644 config/xdg/mimeapps.list "$OVERLAY/etc/xdg/mimeapps.list"'
$installExtra = @'
install -m 0644 config/xdg/mimeapps.list "$OVERLAY/etc/xdg/mimeapps.list"
cp -a dist/java-runtime "$OVERLAY/usr/lib/olfoxos/java-runtime"
install -m 0755 apps/vpn/ofx-vpn "$OVERLAY/usr/bin/ofx-vpn"
install -m 0755 scripts/olfoxos-hardware-report.sh "$OVERLAY/usr/bin/olfoxos-hardware-report"
install -m 0644 config/network/20-olfoxos.conf "$OVERLAY/etc/NetworkManager/conf.d/20-olfoxos.conf"
install -m 0644 config/kernel/olfoxos-sysctl.conf "$OVERLAY/etc/sysctl.d/90-olfoxos.conf"
install -m 0644 config/kernel/olfoxos-desktop.fragment "$OVERLAY/usr/share/olfoxos/kernel/olfoxos-desktop.fragment"
install -m 0644 config/browser/system-integration-policy.json "$OVERLAY/usr/share/olfoxos/browser/system-integration-policy.json"
install -m 0755 config/bin/olfoxos-usb-flasher "$OVERLAY/usr/bin/olfoxos-usb-flasher"
install -m 0755 config/bin/olfoxos-vpn "$OVERLAY/usr/bin/olfoxos-vpn"
install -m 0644 config/applications/olfoxos-vpn.desktop "$OVERLAY/usr/share/applications/olfoxos-vpn.desktop"
install -m 0644 dist/vpn-manager/olfoxos-vpn-manager.jar "$OVERLAY/usr/share/olfoxos/vpn-manager/olfoxos-vpn-manager.jar"
install -m 0644 config/applications/olfoxos-usb-flasher.desktop "$OVERLAY/usr/share/applications/olfoxos-usb-flasher.desktop"
install -m 0644 dist/usb-flasher/olfoxos-usb-flasher.jar "$OVERLAY/usr/share/olfoxos/usb-flasher/olfoxos-usb-flasher.jar"
install -m 0755 dist/usb-flasher/native/linux/ofx-flash "$OVERLAY/usr/libexec/olfoxos/ofx-flash"
install -m 0755 scripts/olfoxos-healthcheck.sh "$OVERLAY/usr/bin/olfoxos-healthcheck.sh"
install -m 0755 scripts/olfoxos-backup.sh "$OVERLAY/usr/bin/olfoxos-backup.sh"
install -m 0755 scripts/olfoxos-power.sh "$OVERLAY/usr/bin/olfoxos-power.sh"
install -m 0755 config/bin/olfoxos-healthcheck "$OVERLAY/usr/bin/olfoxos-healthcheck"
install -m 0755 config/bin/olfoxos-backup "$OVERLAY/usr/bin/olfoxos-backup"
install -m 0755 config/bin/olfoxos-power "$OVERLAY/usr/bin/olfoxos-power"
install -m 0644 config/applications/olfoxos-maintenance.desktop "$OVERLAY/usr/share/applications/olfoxos-maintenance.desktop"
install -m 0644 docs/MAINTENANCE-AND-RECOVERY.md "$OVERLAY/usr/share/olfoxos/maintenance/README.md"
install -m 0755 dist/web-agents/olfox-vm-agent "$OVERLAY/usr/bin/olfox-vm-agent"
install -m 0644 config/systemd/user/olfox-vm-agent.service "$OVERLAY/usr/lib/systemd/user/olfox-vm-agent.service"
'@
Replace-TextOnce $stageScript $installAnchor $installExtra 'stage VPN, browser, kernel and USB flasher files'

$oldBuildWorkflow = Join-Path $Repo '.github/workflows/build.yml'
if (Test-Path $oldBuildWorkflow) { Remove-Item -LiteralPath $oldBuildWorkflow -Force }

# Review the result before any optional commit/push.
Invoke-Git @('-C', $Repo, 'diff', '--check') | Out-Null
Write-Host "Base commit: $head" -ForegroundColor DarkGray
Write-Host (Invoke-Git @('-C', $Repo, 'status', '--short'))
Write-Host (Invoke-Git @('-C', $Repo, 'diff', '--stat'))

if ($RunLocalChecks) {
    $bash = Get-Command bash -ErrorAction SilentlyContinue
    if (-not $bash) { throw 'RunLocalChecks was requested but Bash is not installed. Use Git Bash, FydeOS/Linux, or let GitHub Actions run the checks.' }
    Push-Location $Repo
    try {
        & bash scripts/build-java-runtime.sh
        if ($LASTEXITCODE -ne 0) { throw 'Compact Java runtime build failed.' }
        & bash scripts/build-usb-flasher.sh
        if ($LASTEXITCODE -ne 0) { throw 'USB flasher build/tests failed.' }
        & bash scripts/build-vpn-manager.sh
        if ($LASTEXITCODE -ne 0) { throw 'VPN manager build/tests failed.' }
        & bash scripts/build-web-agents.sh
        if ($LASTEXITCODE -ne 0) { throw 'VM/NAS web agents build failed.' }
        & bash tests/test-web-control.sh
        if ($LASTEXITCODE -ne 0) { throw 'Website VM/NAS agent tests failed.' }
        & bash tests/test-vpn-wrapper.sh
        if ($LASTEXITCODE -ne 0) { throw 'VPN integration tests failed.' }
        & bash tests/test-browser-launcher.sh
        if ($LASTEXITCODE -ne 0) { throw 'Browser launcher tests failed.' }
        & bash tests/test-kernel-config.sh
        if ($LASTEXITCODE -ne 0) { throw 'Kernel config tests failed.' }
        & bash tests/test-cloud-workflow.sh
        if ($LASTEXITCODE -ne 0) { throw 'Cloud workflow regression tests failed.' }
        & bash tests/test-maintenance-tools.sh
        if ($LASTEXITCODE -ne 0) { throw 'Maintenance tool tests failed.' }
    } finally { Pop-Location }
}

if ($CommitAndPush) {
    Invoke-Git @('-C', $Repo, 'add', '-A') | Out-Null
    Invoke-Git @('-C', $Repo, 'commit', '-m', 'Expand olfoxOS integration and harden cloud build') | Out-Null
    Invoke-Git @('-C', $Repo, 'push', 'origin', 'main') | Out-Null
    Write-Host 'Commit pushed. GitHub Actions should now run the updated validation and package workflows.' -ForegroundColor Green
} else {
    Write-Host 'Update applied locally only. Review with git diff --check, git diff --stat and git diff.' -ForegroundColor Yellow
    Write-Host 'To commit and push afterward, rerun with -CommitAndPush after reviewing the diff.'
}
