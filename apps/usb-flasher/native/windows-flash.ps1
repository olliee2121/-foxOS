[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)][string]$Device,
    [Parameter(Mandatory = $true)][string]$Image,
    [Parameter(Mandatory = $true)][string]$Confirm,
    [switch]$Verify
)
$ErrorActionPreference = 'Stop'

function Stop-WithError([string]$Message) {
    throw [System.InvalidOperationException]::new($Message)
}

try {
    $identity = [Security.Principal.WindowsIdentity]::GetCurrent()
    $principal = [Security.Principal.WindowsPrincipal]::new($identity)
    if (-not $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
        Stop-WithError 'This helper must be started by the administrator consent prompt.'
    }
    if ($Device -notmatch '^PhysicalDrive([0-9]+)$') { Stop-WithError 'Invalid physical disk identifier.' }
    $number = [int]$Matches[1]
    if ($Confirm -cne $Device) { Stop-WithError 'Confirmation token does not match the selected device.' }
    if (-not (Test-Path -LiteralPath $Image -PathType Leaf)) { Stop-WithError 'Image file does not exist.' }

    $disk = Get-Disk -Number $number
    if ($disk.BusType.ToString() -ne 'USB') { Stop-WithError 'Safety check: target is not identified as a USB disk.' }
    if ($disk.IsBoot -or $disk.IsSystem) { Stop-WithError 'Safety check: target contains the running system or boot files.' }
    if ($disk.IsReadOnly) { Stop-WithError 'Target disk is read-only.' }

    $source = [IO.File]::Open($Image, [IO.FileMode]::Open, [IO.FileAccess]::Read, [IO.FileShare]::Read)
    try {
        $imageLength = $source.Length
        if ($imageLength -le 0 -or $imageLength -gt [int64]$disk.Size) { Stop-WithError 'Image must fit on the selected USB disk and cannot be empty.' }
        $partitions = @(Get-Partition -DiskNumber $number -ErrorAction SilentlyContinue)
        foreach ($partition in $partitions) {
            $volumes = @($partition | Get-Volume -ErrorAction SilentlyContinue | Where-Object { $_.DriveLetter })
            foreach ($volume in $volumes) {
                try { Dismount-Volume -DriveLetter $volume.DriveLetter -Force -ErrorAction Stop }
                catch { Stop-WithError "Could not safely dismount volume $($volume.DriveLetter):. Close files using it and retry." }
            }
        }

        Write-Output "Target: $Device ($($disk.Size) bytes)"
        Write-Output "Image: $Image ($imageLength bytes)"
        Write-Output 'Writing. Do not remove the USB drive.'
        $devicePath = "\\.\$Device"
        $target = [IO.File]::Open($devicePath, [IO.FileMode]::Open, [IO.FileAccess]::ReadWrite, [IO.FileShare]::ReadWrite, 1048576, [IO.FileOptions]::WriteThrough)
        try {
            $buffer = New-Object byte[] 1048576
            [int64]$written = 0
            while (($read = $source.Read($buffer, 0, $buffer.Length)) -gt 0) {
                $target.Write($buffer, 0, $read)
                $written += $read
                $percent = [int](($written * 100) / $imageLength)
                Write-Progress -Activity 'Writing USB image' -Status "$percent%" -PercentComplete $percent
            }
            if ($written -ne $imageLength) { Stop-WithError 'Written byte count did not match the image size.' }
            $target.Flush($true)
            if ($Verify) {
                Write-Output 'Read-back verification...'
                $source.Position = 0
                $target.Position = 0
                [int64]$checked = 0
                while (($read = $source.Read($buffer, 0, $buffer.Length)) -gt 0) {
                    $actual = New-Object byte[] $read
                    $offset = 0
                    while ($offset -lt $read) {
                        $got = $target.Read($actual, $offset, $read - $offset)
                        if ($got -le 0) { Stop-WithError 'Target ended before verification completed.' }
                        $offset += $got
                    }
                    for ($i = 0; $i -lt $read; $i++) {
                        if ($buffer[$i] -ne $actual[$i]) { Stop-WithError "Read-back verification failed near byte $checked." }
                    }
                    $checked += $read
                    $percent = [int](($checked * 100) / $imageLength)
                    Write-Progress -Activity 'Verifying USB image' -Status "$percent%" -PercentComplete $percent
                }
                if ($checked -ne $imageLength) { Stop-WithError 'Read-back byte count mismatch.' }
                Write-Output 'Read-back verification passed.'
            }
        }
        finally { $target.Dispose() }
    }
    finally { $source.Dispose() }

    Write-Output 'Flash completed. Safely eject the USB device before unplugging.'
    exit 0
}
catch {
    Stop-WithError $_.Exception.Message
}
