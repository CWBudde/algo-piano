#!/usr/bin/env bash
# Run only in a dedicated capacity workspace.
set -euo pipefail
: "${D:?scratch directory}" "${STUDY:?full-range modal executable}" "${SOURCE:?prepared Meta input directory}"
fit_one() {
    local count=$1 note=$2
    export D="$D/$count/$note" POLES="$count" FIRST="$note" LAST="$note" PASSES=12 GOMAXPROCS=1
    mkdir -p "$D"
    if [[ ! -e "$D/src" ]]; then ln -s "$SOURCE" "$D/src"; fi
    nice -n 8 "$STUDY" fit > "$D/fit.log"
    nice -n 8 "$STUDY" align > "$D/align.log"
    echo "$count $note"
}
export -f fit_one
for count in 144 96 48; do
    for note in ${NOTES:?}; do
        echo "$count $note"
    done
done | xargs -n2 -P3 bash -ecu 'fit_one "$1" "$2"' _
