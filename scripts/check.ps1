# Runs all code checks for the backend and the frontend. Use it before committing.
# Exits with a non-zero code on the first failing step.
#
# Usage (from the repository root):  .\scripts\check.ps1

$ErrorActionPreference = 'Stop'

$root = Split-Path -Parent $PSScriptRoot

# Runs a native command in the given directory and stops the script if it fails.
function Invoke-Step([string]$name, [string]$dir, [scriptblock]$command) {
    Write-Host "==> $name" -ForegroundColor Cyan
    Push-Location (Join-Path $root $dir)
    try {
        & $command
        if ($LASTEXITCODE -ne 0) { throw "$name failed." }
    }
    finally {
        Pop-Location
    }
}

Invoke-Step 'gofmt' 'backend' {
    $unformatted = gofmt -l .
    if ($unformatted) {
        Write-Host "Files not formatted with gofmt:`n$($unformatted -join "`n")" -ForegroundColor Red
        $global:LASTEXITCODE = 1
    }
}
Invoke-Step 'go vet' 'backend' { go vet ./... }
Invoke-Step 'go test' 'backend' { go test ./... }
Invoke-Step 'frontend lint' 'frontend' { npm run lint }
Invoke-Step 'frontend typecheck' 'frontend' { npm run typecheck }
Invoke-Step 'frontend test' 'frontend' { npm test }

Write-Host 'All checks passed.' -ForegroundColor Green
