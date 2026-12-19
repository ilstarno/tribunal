# Project: Tribunal contributors
# Author: Indrit Zeqiri

$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $false
$lines = [IO.File]::ReadAllLines((Join-Path $PWD 'examples/tribunal-review-windows.yml'))
$heading = [Array]::IndexOf($lines, '      - name: Build and review')
if ($heading -lt 0) { throw 'Missing consumer review step' }
$run = [Array]::IndexOf($lines, '        run: |', $heading)
if ($run -lt 0 -or $run -eq $lines.Length - 1) { throw 'Missing consumer run block' }
$scriptLines = foreach ($line in $lines[($run + 1)..($lines.Length - 1)]) {
    if ($line.Length -eq 0) { ''; continue }
    if (-not $line.StartsWith('          ')) { throw 'Consumer review must be the final step' }
    $line.Substring(10)
}
$smoke = [IO.Directory]::CreateTempSubdirectory('tribunal windows consumer ')
try {
    $env:GITHUB_WORKSPACE = Join-Path $smoke.FullName 'workspace with spaces'
    $env:RUNNER_TEMP = Join-Path $smoke.FullName 'runner temp'
    $env:GITHUB_STEP_SUMMARY = Join-Path $smoke.FullName 'summary.md'
    $env:TRIBUNAL_TEST_EXECUTED = Join-Path $smoke.FullName 'executed'
    $project = Join-Path $env:GITHUB_WORKSPACE 'project'
    [void][IO.Directory]::CreateDirectory($project)
    [void][IO.Directory]::CreateDirectory($env:RUNNER_TEMP)
    $script = Join-Path $smoke.FullName 'review sample.ps1'
    [IO.File]::WriteAllLines($script, [string[]]$scriptLines)
    $fixture = @'
package main

import (
    "net/http"
    "os"
)

var prototype = &http.Server{}

func main() {
    if err := os.WriteFile(os.Getenv("TRIBUNAL_TEST_EXECUTED"), []byte("ran"), 0600); err != nil {
        panic(err)
    }
}
'@
    $source = Join-Path $project 'main.go'
    [IO.File]::WriteAllText($source, $fixture)
    $hash = (Get-FileHash -LiteralPath $source -Algorithm SHA256).Hash
    function Test-Consumer([AllowEmptyString()][string]$Budget, [int]$Expected, [bool]$HasSummary) {
        $env:TRIBUNAL_MAX_CANDIDATES = $Budget
        if (Test-Path -LiteralPath $env:GITHUB_STEP_SUMMARY) {
            Remove-Item -LiteralPath $env:GITHUB_STEP_SUMMARY
        }
        & (Get-Process -Id $PID).Path -NoProfile -NonInteractive -File $script
        if ($LASTEXITCODE -ne $Expected) { throw "Expected exit $Expected; received $LASTEXITCODE" }
        if ($HasSummary) {
            $summary = [IO.File]::ReadAllLines($env:GITHUB_STEP_SUMMARY)
            $expectedSummary = 'Tribunal recorded **1** review candidates. They are not confirmed vulnerabilities.'
            if ($summary.Length -ne 1 -or $summary[0] -cne $expectedSummary) { throw 'Unexpected candidate summary' }
            if ((Get-FileHash -LiteralPath $source -Algorithm SHA256).Hash -cne $hash) { throw 'Source changed' }
            if (@(Get-ChildItem -LiteralPath $project -Force).Count -ne 1) { throw 'Checkout was modified' }
        } elseif (Test-Path -LiteralPath $env:GITHUB_STEP_SUMMARY) {
            throw 'Failed review wrote a summary'
        }
        if (Test-Path -LiteralPath $env:TRIBUNAL_TEST_EXECUTED) { throw 'Checkout code was executed' }
        if (@(Get-ChildItem -LiteralPath $env:RUNNER_TEMP -Force).Count -ne 0) { throw 'Temporary review files remain' }
    }
    Test-Consumer '' 0 $true
    Test-Consumer '1' 0 $true
    Test-Consumer '0' 4 $true
    Test-Consumer 'invalid' 2 $true
    Move-Item -LiteralPath $project -Destination (Join-Path $smoke.FullName 'original project')
    Test-Consumer '' 1 $false
} finally {
    Remove-Item -LiteralPath $smoke.FullName -Recurse -Force
}

# the actions shell would otherwise propagate the expected failure from the last test
$global:LASTEXITCODE = 0
