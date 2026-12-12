# Starts the Go backend and the Vite dev server together for local development.
# Press Ctrl+C to stop both.
#
# Usage:  .\scripts\dev.ps1

$ErrorActionPreference = 'Stop'

$root = Split-Path -Parent $PSScriptRoot
$backend = Join-Path $root 'backend'
$frontend = Join-Path $root 'frontend'
$serverExe = Join-Path $backend 'bin\server.exe'

Write-Host '==> Building backend' -ForegroundColor Cyan
Push-Location $backend
try {
    go build -o $serverExe ./cmd/server
    if ($LASTEXITCODE -ne 0) { throw 'Backend build failed.' }
}
finally {
    Pop-Location
}

Push-Location $frontend
$server = $null
try {
    if (-not (Test-Path 'node_modules')) {
        Write-Host '==> Installing frontend dependencies' -ForegroundColor Cyan
        npm install
        if ($LASTEXITCODE -ne 0) { throw 'npm install failed.' }
    }

    Write-Host '==> Starting backend on http://localhost:8080' -ForegroundColor Cyan
    $server = Start-Process -FilePath $serverExe -NoNewWindow -PassThru

    Write-Host '==> Starting frontend (Ctrl+C stops both)' -ForegroundColor Cyan
    npm run dev
}
finally {
    # Ctrl+C is delivered to the backend too (it shares the console), so it normally exits
    # on its own; this only cleans up if it is still running.
    if ($server -and -not $server.HasExited) {
        Stop-Process -Id $server.Id -Force
    }
    Pop-Location
}
