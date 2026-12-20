# Project: Tribunal contributors
# Author: Indrit Zeqiri

#Requires -Version 7.4
[CmdletBinding()]
param(
    [Parameter(Mandatory)] [string] $TribunalPath,
    [Parameter(Mandatory)] [string] $BaselineJournal,
    [Parameter(Mandatory)] [string] $CurrentJournal,
    [string] $MaxCurrentOnly
)

$ErrorActionPreference = 'Stop'
$maximumJournalBytes = 3 * 4 * 1MB

function Resolve-RegularFile {
    param([string] $Path)

    if (-not [IO.Path]::IsPathFullyQualified($Path)) {
        throw 'Supply an absolute local filesystem path.'
    }
    if ($IsWindows -and $Path -cnotmatch '^[A-Za-z]:[\\/][^:]*$') {
        throw 'Supply a drive-qualified path without a device, UNC or stream name.'
    }
    $full = [IO.Path]::GetFullPath($Path)
    $root = [IO.Path]::GetPathRoot($full)
    if ($IsWindows -and [IO.DriveInfo]::new($root).DriveType -eq [IO.DriveType]::Network) {
        throw 'Mapped network drives are not supported.'
    }
    $parts = @($full.Substring($root.Length) -split '[\\/]' | Where-Object { $_ -ne '' })
    if (-not $IsWindows) {
        $parts = @($full.Substring($root.Length) -split '/' | Where-Object { $_ -ne '' })
    }
    if ($parts.Length -eq 0) {
        throw 'Supply a regular file, not a filesystem root.'
    }
    $candidate = $root
    for ($i = 0; $i -lt $parts.Length; $i++) {
        $part = $parts[$i]
        if ($IsWindows -and ($part.EndsWith('.') -or $part.EndsWith(' ') -or
            $part -imatch '^(CON|PRN|AUX|NUL|CONIN\$|CONOUT\$|COM[0-9¹²³]|LPT[0-9¹²³])(\.|$)')) {
            throw 'Windows device names and trailing spaces or periods are not supported.'
        }
        $candidate = [IO.Path]::Combine($candidate, $part)
        $item = Get-Item -LiteralPath $candidate -Force
        if (($item.Attributes -band ([IO.FileAttributes]::ReparsePoint -bor [IO.FileAttributes]::Device)) -ne 0) {
            throw 'Links, reparse points and devices are not supported.'
        }
        if ($i -lt ($parts.Length - 1)) {
            if (-not $item.PSIsContainer) { throw 'A parent is not a directory.' }
        } elseif ($item.PSIsContainer -or (-not $IsWindows -and [string] $item.UnixStat.ItemType -cne 'File')) {
            throw 'Supply a regular file.'
        }
    }
    return $candidate
}

function Invoke-ReviewDelta {
    param([string] $Binary, [string[]] $Arguments, [IO.FileStream] $Baseline, [IO.FileStream] $Current)

    $start = [Diagnostics.ProcessStartInfo]::new($Binary)
    $start.UseShellExecute = $false
    $start.RedirectStandardInput = $true
    $start.RedirectStandardOutput = $true
    $start.StandardInputEncoding = [Text.UTF8Encoding]::new($false)
    foreach ($argument in $Arguments) { $start.ArgumentList.Add($argument) }

    $report = [IO.MemoryStream]::new()
    $process = $null
    try {
        $process = [Diagnostics.Process]::Start($start)
        $copy = $process.StandardOutput.BaseStream.CopyToAsync($report)
        $transportFailure = $false
        try {
            $target = $process.StandardInput.BaseStream
            $Baseline.CopyTo($target)
            $target.WriteByte(10)
            $Current.CopyTo($target)
        } catch [IO.IOException] {
            $transportFailure = $true
        } finally {
            $process.StandardInput.BaseStream.Dispose()
        }
        [void] $copy.GetAwaiter().GetResult()
        $process.WaitForExit()
        if ($transportFailure -and $process.ExitCode -ne 1) {
            throw 'The journal pair could not be delivered to Tribunal.'
        }
        if ($process.ExitCode -eq 0) {
            $report.WriteTo([Console]::OpenStandardOutput())
        }
        return $process.ExitCode
    } finally {
        if ($null -ne $process) { $process.Dispose() }
        $report.Dispose()
    }
}

$arguments = @('review-delta')
if ($PSBoundParameters.ContainsKey('MaxCurrentOnly')) {
    if ($MaxCurrentOnly -cnotmatch '\A[0-9]+\z' -or
        -not [uint32]::TryParse($MaxCurrentOnly, [ref] $null)) {
        [Console]::Error.WriteLine('MaxCurrentOnly must be an unsigned 32-bit decimal value.')
        exit 2
    }
    $arguments = @('review-delta-gate', $MaxCurrentOnly)
}

$baseline = $null
$current = $null
try {
    $binary = Resolve-RegularFile $TribunalPath
    $before = Resolve-RegularFile $BaselineJournal
    $after = Resolve-RegularFile $CurrentJournal
    $baseline = [IO.File]::OpenRead($before)
    $current = [IO.File]::OpenRead($after)
    if ($baseline.Length -gt $maximumJournalBytes -or $current.Length -gt $maximumJournalBytes) {
        throw 'A journal exceeds the three-checkpoint input limit.'
    }
    $status = Invoke-ReviewDelta -Binary $binary -Arguments $arguments -Baseline $baseline -Current $current
} catch {
    [Console]::Error.WriteLine('Could not process the selected local journals.')
    exit 1
} finally {
    if ($null -ne $baseline) { $baseline.Dispose() }
    if ($null -ne $current) { $current.Dispose() }
}
exit $status
