#!/usr/bin/env bash
# Keep local output native. On Actions, add suite timings without persisting
# a terminal transcript or uploading any test workspace.
set -euo pipefail
suite=${1:?missing suite}
shift
timeout=5m
case "$suite" in
    soak|acceptance) timeout=30m ;;
esac

if [[ "$suite" == windows ]]; then
    # Only the report formatter runs in Git Bash. PowerShell starts Windows
    # Go, which builds intun.exe and attaches it to ConPTY.
    run=(pwsh -NoProfile -NonInteractive -File scripts/acceptance.ps1 "$@")
    local_args=()
    report=(-Json)
else
    run=(go test -C tests/e2e -mod=readonly -count=1 -timeout="$timeout" -v "$@")
    local_args=(.)
    report=(-json .)
fi
if [[ -z "${GITHUB_STEP_SUMMARY:-}" ]]; then
    exec "${run[@]}" "${local_args[@]}"
fi

{
    printf '### inTun: %s\n\n' "$suite"
    printf '| Group | Result | Seconds |\n|---|---|---:|\n'
    "${run[@]}" "${report[@]}" | jq -nj --unbuffered -f scripts/test-output.jq
} >> "$GITHUB_STEP_SUMMARY"
