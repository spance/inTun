#!/bin/sh
set -eu

profile=${1:-coverage.out}
minimum=${COVERAGE_MIN:-85.0}
coverage=$(go tool cover -func="$profile" | awk '/^total:/ { gsub("%", "", $3); print $3 }')

if [ -z "$coverage" ]; then
	echo "coverage total not found in $profile" >&2
	exit 1
fi

# With -coverpkg, multiple test binaries can report the same block. Count
# its statements once and combine hits before grouping the TUI subpackages.
awk '
NR > 1 {
    statements[$1] = $2
    if ($3 > 0) hit[$1] = 1
}
END {
    for (block in statements) {
        area = block
        sub(/^.*\/(internal|cmd)\//, "", area)
        sub(/\/.*/, "", area)
        total[area] += statements[block]
        if (hit[block]) covered[area] += statements[block]
    }
    for (area in total)
        if (total[area]) printf "%-12s %5.1f%%\n", area, 100 * covered[area] / total[area]
}' "$profile" | sort

printf 'Total coverage: %s%% (minimum %s%%)\n' "$coverage" "$minimum"
awk -v actual="$coverage" -v minimum="$minimum" 'BEGIN { exit !(actual + 0 >= minimum + 0) }'
