# Project: Tribunal contributors
# Author: Indrit Zeqiri

param(
    [Parameter(Mandatory)]
    [string] $Executable
)

$ErrorActionPreference = 'Stop'
$binary = (Resolve-Path -LiteralPath $Executable).Path
$fixtures = Join-Path $PSScriptRoot '../../tests/testdata'
$journal = (Resolve-Path -LiteralPath (Join-Path $fixtures 'portable-replay.ndjson')).Path
$golden = (Resolve-Path -LiteralPath (Join-Path $fixtures 'portable-replay.md')).Path
$temp = [IO.Directory]::CreateTempSubdirectory('tribunal-replay-')

try {
    $report = Join-Path $temp.FullName 'report.md'
    $start = [Diagnostics.ProcessStartInfo]::new($binary)
    $start.UseShellExecute = $false
    $start.ArgumentList.Add('replay-markdown')
    $start.RedirectStandardInput = $true
    $start.RedirectStandardOutput = $true
    $start.RedirectStandardError = $true
    $inputFile = [IO.File]::OpenRead($journal)
    $outputFile = [IO.File]::Create($report)
    $process = [Diagnostics.Process]::Start($start)
    try {
        $stderr = $process.StandardError.ReadToEndAsync()
        $copy = $process.StandardOutput.BaseStream.CopyToAsync($outputFile)
        $inputFile.CopyTo($process.StandardInput.BaseStream)
        $process.StandardInput.BaseStream.Close()
        [void] $copy.GetAwaiter().GetResult()
        $process.WaitForExit()
        if ($process.ExitCode -ne 0) {
            throw "replay-markdown exited $($process.ExitCode): $($stderr.GetAwaiter().GetResult())"
        }
    } finally {
        $process.Dispose()
        $inputFile.Dispose()
        $outputFile.Dispose()
    }
    $actualHash = (Get-FileHash -LiteralPath $report -Algorithm SHA256).Hash
    $expectedHash = (Get-FileHash -LiteralPath $golden -Algorithm SHA256).Hash
    if ($actualHash -cne $expectedHash) {
        throw 'PowerShell file redirection changed the expected Markdown bytes.'
    }
} finally {
    $temp.Delete($true)
}
