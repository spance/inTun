# Native Windows tests. Launch from PowerShell, not a WSL distribution.
[CmdletBinding()]
param(
    [string]$Run,
    [switch]$E2EOnly,
    [ValidateSet('30m','2h','8h')]
    [string]$Endurance,
    [switch]$Performance,
    [switch]$Json
)

$ErrorActionPreference = 'Stop'
if ($env:OS -ne 'Windows_NT' -or (go env GOHOSTOS) -ne 'windows' -or (go env GOOS) -ne 'windows') {
    throw 'Windows acceptance requires a native Windows Go toolchain.'
}

Push-Location (Join-Path $PSScriptRoot '..')
$priorDuration = $env:INTUN_E2E_DURATION
$priorPerf = $env:INTUN_E2E_PERF
try {
    $format = if ($Json) { '-json' } else { '-v' }
    if (($Endurance -and $Performance) -or (($Endurance -or $Performance) -and $Run)) {
        throw 'Choose one of -Run, -Endurance or -Performance.'
    }
    $timeout = '12m'
    if ($Endurance) {
        $env:INTUN_E2E_DURATION = $Endurance
        $Run = '^TestEndurance$'
        $timeout = '9h'
    } elseif ($Performance) {
        $env:INTUN_E2E_PERF = '1'
        $Run = '^(TestPerformance|TestSFTPVolume)$'
        $timeout = '40m'
    }
    if (-not $E2EOnly -and -not $Run) {
        go vet -mod=readonly ./...
        if ($LASTEXITCODE) { exit $LASTEXITCODE }
        go test -mod=readonly -count=1 -timeout=90s $format ./...
        if ($LASTEXITCODE) { exit $LASTEXITCODE }
    }

    go vet -C tests/e2e -mod=readonly ./...
    if ($LASTEXITCODE) { exit $LASTEXITCODE }

    $flags = @('-mod=readonly', '-count=1', "-timeout=$timeout", $format)
    if ($Run) { $flags += @('-run', $Run) }
    go test -C tests/e2e @flags ./...
    if ($LASTEXITCODE) { exit $LASTEXITCODE }
} finally {
    $env:INTUN_E2E_DURATION = $priorDuration
    $env:INTUN_E2E_PERF = $priorPerf
    Pop-Location
}
