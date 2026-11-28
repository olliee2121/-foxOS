[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)]
    [string]$RepoPath,
    [switch]$CommitAndPush
)

$ErrorActionPreference = 'Stop'
$ExpectedMain = '38a950999184c72e4c06b5e49409856df1b591b6'
$RepoPath = (Resolve-Path -LiteralPath $RepoPath).Path
$BundleRoot = Split-Path -Parent $MyInvocation.MyCommand.Path

function Invoke-Git {
    param([string[]]$GitArgs)
    & git -C $RepoPath @GitArgs
    if ($LASTEXITCODE -ne 0) {
        throw "git $($GitArgs -join ' ') failed with exit code $LASTEXITCODE"
    }
}

function Copy-FileIntoRepo {
    param([string]$RelativePath)
    $source = Join-Path $BundleRoot $RelativePath
    if (-not (Test-Path -LiteralPath $source -PathType Leaf)) {
        throw "Bundle file is missing: $RelativePath"
    }
    $destination = Join-Path $RepoPath $RelativePath
    $parent = Split-Path -Parent $destination
    New-Item -ItemType Directory -Force -Path $parent | Out-Null
    Copy-Item -LiteralPath $source -Destination $destination -Force
}

function Copy-DirectoryIntoRepo {
    param([string]$RelativePath)
    $source = Join-Path $BundleRoot $RelativePath
    if (-not (Test-Path -LiteralPath $source -PathType Container)) {
        throw "Bundle directory is missing: $RelativePath"
    }
    $destination = Join-Path $RepoPath $RelativePath
    New-Item -ItemType Directory -Force -Path $destination | Out-Null
    Get-ChildItem -LiteralPath $source -Force | ForEach-Object {
        Copy-Item -LiteralPath $_.FullName -Destination (Join-Path $destination $_.Name) -Recurse -Force
    }
}

if (-not (Test-Path -LiteralPath (Join-Path $RepoPath '.git'))) {
    throw 'RepoPath must be a Git working tree.'
}
$branch = (Invoke-Git @('branch', '--show-current')).Trim()
if ($branch -ne 'main') {
    throw "Expected the local main branch, found '$branch'. Switch to main yourself and retry."
}
$status = Invoke-Git @('status', '--porcelain')
if ($status) {
    throw 'The working tree is not clean. Commit or stash your existing changes before applying this update.'
}
$origin = (Invoke-Git @('remote', 'get-url', 'origin')).Trim()
if ($origin -notmatch '(?i)(github\.com[:/]olliee2121/-foxOS)(\.git)?$') {
    throw "Origin does not point to olliee2121/-foxOS: $origin"
}
$localHead = (Invoke-Git @('rev-parse', 'HEAD')).Trim()
if ($localHead -ne $ExpectedMain) {
    throw "Local main is not the inspected base commit. Expected $ExpectedMain but found $localHead. Refusing to apply a stale update."
}
$remoteLine = (& git -C $RepoPath ls-remote origin refs/heads/main)
if ($LASTEXITCODE -ne 0) { throw 'Unable to read origin/main.' }
$remoteHead = (($remoteLine -split '\s+')[0]).Trim()
if ($remoteHead -ne $ExpectedMain) {
    throw "origin/main moved. Expected $ExpectedMain but found $remoteHead. Refusing to overwrite newer work."
}

Write-Host 'Preflight passed: clean main, expected repository and expected upstream commit.' -ForegroundColor Green

# Apply the narrowly scoped client lifecycle change before replacing the build files.
$clientPatch = Join-Path $BundleRoot 'patches/ofox-client-lifecycle.patch'
if (-not (Test-Path -LiteralPath $clientPatch -PathType Leaf)) { throw 'Client lifecycle patch is missing.' }
Invoke-Git @('apply', '--check', $clientPatch)
Invoke-Git @('apply', $clientPatch)

foreach ($file in @('README.md', 'RELEASE-NOTES.md', 'VERSION', 'go.mod', 'Makefile')) {
    Copy-FileIntoRepo $file
}
foreach ($directory in @('docs')) {
    Copy-DirectoryIntoRepo $directory
}
foreach ($file in @(
    '.github/workflows/validate.yml',
    '.github/workflows/release-packages.yml',
    'cmd/olfox-ai/main.go',
    'cmd/olfox-mcp-notes/main.go',
    'internal/server/server.go',
    'internal/server/server_test.go',
    'scripts/build-ai.sh',
    'scripts/build-all-arches.sh',
    'scripts/query-kernel-tracks.py',
    'scripts/install-ai-user.sh',
    'scripts/package-devkit.sh',
    'scripts/package-release.sh',
    'sdk/CMakeLists.txt',
    'sdk/tests/manager_test.cpp',
    'sdk/tests/client_smoke.cpp',
    'sdk/tests/client-smoke.sh',
    'website/build/index.html'
)) {
    Copy-FileIntoRepo $file
}
Copy-DirectoryIntoRepo 'scripts/tests'

# Retire the obsolete 1.0 ISO-only workflow. The new package workflow is canonical.
$staleWorkflow = Join-Path $RepoPath '.github/workflows/build.yml'
if (Test-Path -LiteralPath $staleWorkflow) {
    Remove-Item -LiteralPath $staleWorkflow -Force
}

Push-Location $RepoPath
try {
    & git diff --check
    if ($LASTEXITCODE -ne 0) { throw 'git diff --check found whitespace errors.' }
} finally {
    Pop-Location
}

Write-Host ''
Write-Host 'olfoxOS 1.5.0 update copied and patch applied.' -ForegroundColor Green
Write-Host 'Review the changes with: git diff --stat; git diff'
if (-not $CommitAndPush) {
    Write-Host 'No commit or push was made. Re-run with -CommitAndPush after reviewing.'
    exit 0
}

# Re-check the remote immediately before committing and pushing.
$remoteLine = (& git -C $RepoPath ls-remote origin refs/heads/main)
if ($LASTEXITCODE -ne 0) { throw 'Unable to re-check origin/main before push.' }
$remoteHead = (($remoteLine -split '\s+')[0]).Trim()
if ($remoteHead -ne $ExpectedMain) {
    throw "origin/main changed during application. Expected $ExpectedMain but found $remoteHead. Changes remain local and uncommitted."
}

$paths = @(
    'README.md', 'RELEASE-NOTES.md', 'VERSION', 'go.mod', 'Makefile',
    'docs', '.github/workflows', 'cmd/olfox-ai/main.go', 'cmd/olfox-mcp-notes/main.go',
    'internal/server', 'scripts/build-ai.sh', 'scripts/build-all-arches.sh',
    'scripts/query-kernel-tracks.py', 'scripts/tests', 'scripts/install-ai-user.sh', 'scripts/package-devkit.sh', 'scripts/package-release.sh',
    'sdk/CMakeLists.txt', 'sdk/tests', 'sdk/ofox-win-include/ofox/client.hpp',
    'sdk/ofox-win-source/client.cpp', 'website/build', '.github/workflows/build.yml'
)
Invoke-Git (@('add', '-A', '--') + $paths)
Invoke-Git @('diff', '--cached', '--check')
Invoke-Git @('commit', '-m', 'olfoxOS 1.5.0: improve CI, native tests and build reliability')
Invoke-Git @('push', 'origin', 'main')
Write-Host 'Pushed olfoxOS 1.5.0 to origin/main.' -ForegroundColor Green
Write-Host 'Check the release-package workflow at: https://github.com/olliee2121/-foxOS/actions/workflows/release-packages.yml'
