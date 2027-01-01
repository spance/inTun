# Build the Windows executable without Make or a Unix shell.
$ErrorActionPreference = 'Stop'

Push-Location -LiteralPath (Join-Path $PSScriptRoot '..')
try {
    if ($env:OS -ne 'Windows_NT' -or (go env GOHOSTOS) -ne 'windows' -or (go env GOOS) -ne 'windows') {
        throw 'Use native Windows Go with GOOS=windows.'
    }

    $version = 'dev'
    if (Test-Path -LiteralPath '.git') {
        try {
            $description = git describe --tags --always --dirty 2>$null
            if ($LASTEXITCODE -eq 0 -and $description) { $version = $description }
        } catch {
            # Git is optional; keep the development version when unavailable.
        }
    }

    go build -mod=readonly -trimpath -ldflags "-s -w -X main.Version=$version" -o bin/intun.exe ./cmd/intun
    if ($LASTEXITCODE) { exit $LASTEXITCODE }
    Write-Host "Built bin\intun.exe ($version)"
} finally {
    Pop-Location
}
