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
    "${run[@]}" -json "$@" . | jq -j --unbuffered '
        if .Action == "output" or .Action == "build-output" then .Output | stderr | empty
        elif (.Test and (.Test | contains("/") | not)) and
            (.Action == "pass" or .Action == "fail" or .Action == "skip") then
            "| \(.Test) | \(.Action) | \(.Elapsed) |\n"
        else empty end'
} >> "$GITHUB_STEP_SUMMARY"
