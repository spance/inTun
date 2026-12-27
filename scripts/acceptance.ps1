# Native Windows tests. Launch from PowerShell, not a WSL distribution.
[CmdletBinding()]
param(
    [string]$Run,
    [switch]$E2EOnly,
    [switch]$Json
)

$ErrorActionPreference = 'Stop'
if ($env:OS -ne 'Windows_NT' -or (go env GOHOSTOS) -ne 'windows' -or (go env GOOS) -ne 'windows') {
    throw 'Windows acceptance requires a native Windows Go toolchain.'
}

Push-Location (Join-Path $PSScriptRoot '..')
try {
    $format = if ($Json) { '-json' } else { '-v' }
    if (-not $E2EOnly -and -not $Run) {
        go vet -mod=readonly ./...
        if ($LASTEXITCODE) { exit $LASTEXITCODE }
        go test -mod=readonly -count=1 -timeout=90s $format ./...
        if ($LASTEXITCODE) { exit $LASTEXITCODE }
    }

    go vet -C tests/e2e -mod=readonly ./...
    if ($LASTEXITCODE) { exit $LASTEXITCODE }

    $flags = @('-mod=readonly', '-count=1', '-timeout=12m', $format)
    if ($Run) { $flags += @('-run', $Run) }
    go test -C tests/e2e @flags ./...
    if ($LASTEXITCODE) { exit $LASTEXITCODE }
} finally {
    Pop-Location
}
