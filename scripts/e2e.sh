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

run=(go test -C tests/e2e -mod=readonly -count=1 -timeout="$timeout" -v)
if [[ -z "${GITHUB_STEP_SUMMARY:-}" ]]; then
    exec "${run[@]}" "$@" .
fi

{
    printf '### inTun: %s\n\n' "$suite"
    printf '| Group | Result | Seconds |\n|---|---|---:|\n'
    "${run[@]}" -json "$@" . | jq -nj --unbuffered -f scripts/test-output.jq
} >> "$GITHUB_STEP_SUMMARY"
