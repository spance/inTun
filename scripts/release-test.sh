#!/usr/bin/env bash
# Offline fixture: the fake CLI cannot reach GitHub, even on a tag runner.
set -euo pipefail
script="$(cd "$(dirname "$0")" && pwd)/release.sh"
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
cd "$tmp"
mkdir dist
for name in linux-amd64 linux-arm64 darwin-amd64 darwin-arm64 windows-amd64.exe; do
    printf '%s' "$name" > "dist/intun-$name"
done
if bash "$script" bundle 2>/dev/null; then exit 1; fi
for f in dist/intun-*; do
    bash "$script" record "$f"
    [[ $(cat "$f.sha256") =~ ^[0-9a-f]{64}$ ]] || exit 1
done
printf 'changed' >> dist/intun-linux-arm64
if bash "$script" bundle >/dev/null 2>&1; then exit 1; fi
printf 'linux-arm64' > dist/intun-linux-arm64
bash "$script" bundle
for tag in v2 v2.0.0-rc.0 v2.0.0-beta v2.0.0.1 v02.0.0 v2x0x0; do
    if bash "$script" validate "$tag" 2>/dev/null; then exit 1; fi
done

printf '%s\n' '# Changelog' '## Unreleased' 'Future' '## v2.0.0' 'Stable' '### Upgrade' 'Steps' \
    '## v2.0.0-rc.1' 'Candidate' '## v1.0.0' '' '## Earlier' 'Previous' > CHANGELOG.md
for tag in v1.0.0 v2.0.1; do
    if bash "$script" notes "$tag" >/dev/null 2>&1; then exit 1; fi
done

gh() {
    case "$1 $2" in
        "release create")
            [[ "$4 $5 $6 $7" == "--draft --prerelease=$RC --verify-tag --notes-file" ]]
            [[ $(cat "$8") == "$NOTES" ]] ;;
        "release download")
            mkdir "$5"
            cp dist/* "$5/"
            if [[ ${CORRUPT:-} == "${5##*/}" ]]; then
                printf 'changed' >> "$5/intun-linux-amd64"
            fi ;;
        "release edit")
            touch edited
            [[ "$4 $5 $6" == "--draft=false --prerelease=$RC --latest=$LATEST" ]] ;;
        "release view") printf '%s\tfalse\t%s\n' "$3" "${REPORTED:-$RC}" ;;
        *) return 1 ;;
    esac
}
export -f gh
bash -c '[[ $(type -t gh) == function ]]'
export GITHUB_EVENT_NAME=push
for tag in v2.0.0-rc.1 v2.0.0; do
    export GITHUB_REF=refs/tags/$tag
    export RC=false LATEST=true NOTES=$'Stable\n### Upgrade\nSteps'
    if [[ $tag == *-rc.* ]]; then RC=true; LATEST=false; NOTES=Candidate; fi
    if GITHUB_EVENT_NAME=workflow_dispatch bash "$script" publish "$tag" 2>/dev/null; then exit 1; fi
    if GITHUB_REF=refs/heads/release/$tag bash "$script" publish "$tag" 2>/dev/null; then exit 1; fi
    if GITHUB_REF=refs/tags/v0.0.1 bash "$script" publish "$tag" 2>/dev/null; then exit 1; fi
    if CORRUPT=draft bash "$script" publish "$tag" >/dev/null 2>&1; then exit 1; fi
    test ! -e edited
    if CORRUPT=published bash "$script" publish "$tag" >/dev/null 2>&1; then exit 1; fi
    if REPORTED=$LATEST bash "$script" publish "$tag" 2>/dev/null; then exit 1; fi
    bash "$script" publish "$tag"
    rm edited
done
