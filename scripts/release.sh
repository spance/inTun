#!/usr/bin/env bash
# Release packaging runs on Linux. Only the tag-only publish job gets a token.
set -euo pipefail
files=(intun-darwin-amd64 intun-darwin-arm64 intun-linux-amd64 intun-linux-arm64 intun-windows-amd64.exe)
manifest=checksums-sha256.txt

validate() {
    local n='(0|[1-9][0-9]*)'
    local pattern="^v$n\\.$n\\.$n(-rc\\.[1-9][0-9]*)?$"
    [[ "$1" =~ $pattern ]] || { echo "Expected vX.Y.Z or vX.Y.Z-rc.N" >&2; exit 1; }
}

# Publish exactly the reviewed section, never a generated list of commit messages.
notes() {
    validate "$1"
    awk -v heading="## $1" '
        /^## / { selected = ($0 == heading); next }
        selected && NF { found = 1 }
        selected { print }
        END { if (!found) exit 1 }
    ' CHANGELOG.md || { echo "Missing release notes for $1" >&2; exit 1; }
}

digest() {
    if command -v sha256sum >/dev/null; then sha256sum "$@"; else shasum -a 256 "$@"; fi
}

# Native tools disagree on the text/binary marker before the filename.
fingerprint() {
    local line
    line=$(digest "$1")
    printf '%s\n' "${line%% *}"
}

verify() (
    cd "$1"
    for file in "${files[@]}"; do test -s "$file"; done
    digest "${files[@]}" | cmp - "$manifest"
)

case ${1:-} in
    validate) validate "${2:-}" ;;
    notes) notes "${2:-}" ;;
    record)
        file=${2:?missing executable}
        test -s "$file"
        fingerprint "$file" > "$file.sha256"
        ;;
    bundle)
        (
            cd dist
            for file in "${files[@]}"; do
                test -s "$file"
                fingerprint "$file" | cmp - "$file.sha256"
            done
            digest "${files[@]}" > "$manifest"
            for file in "${files[@]}"; do rm -- "$file.sha256"; done
        )
        verify dist
        ;;
    publish)
        tag=${2:?missing tag}
        validate "$tag"
        if [[ ${GITHUB_EVENT_NAME:-} != push || ${GITHUB_REF:-} != "refs/tags/$tag" ]]; then
            echo 'Publication requires a matching tag push.' >&2
            exit 1
        fi
        verify dist
        prerelease=false
        latest=true
        if [[ $tag == *-rc.* ]]; then prerelease=true; latest=false; fi
        tmp=$(mktemp -d)
        trap 'rm -rf -- "$tmp"' EXIT
        notes "$tag" > "$tmp/notes.md"
        gh release create "$tag" --draft --prerelease="$prerelease" --verify-tag --notes-file "$tmp/notes.md" --title "inTun $tag" \
            "${files[@]/#/dist/}" "dist/$manifest"
        check_download() {
            gh release download "$tag" --dir "$tmp/$1"
            cmp "dist/$manifest" "$tmp/$1/$manifest"
            verify "$tmp/$1"
        }
        check_download draft
        gh release edit "$tag" --draft=false --prerelease="$prerelease" --latest="$latest"
        status=$(gh release view "$tag" --json tagName,isDraft,isPrerelease --jq '[.tagName,.isDraft,.isPrerelease] | @tsv')
        if [[ $status != "$tag"$'\tfalse\t'"$prerelease" ]]; then
            echo "Unexpected published release metadata: $status" >&2
            exit 1
        fi
        check_download published
        ;;
    *) echo 'Usage: release.sh validate TAG | notes TAG | record FILE | bundle | publish TAG' >&2; exit 2 ;;
esac
