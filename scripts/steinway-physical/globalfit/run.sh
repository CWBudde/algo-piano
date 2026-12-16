#!/bin/bash
# From the repository root, with the original CC0 Meta Piano WAV directory.
set -euo pipefail
: "${META:?path to original WAVs}"
export GOMAXPROCS=3
s=scripts/steinway-physical/globalfit
d=$(mktemp -d "$HOME/.cache/piano-global.XXXXXXXX")
echo "Study output $d"
. scripts/studies.sh "$d"
bash "$s/build.sh" "$d"
go test ./internal/study/globalfit
"$STUDIES" global recordings "$META" "$d/raw.npy"
"$STUDIES" global render "$d"
"$STUDIES" global crosscheck
for step in evaluate heldout levels verify; do
    "$STUDIES" global "$step" "$d"
done
GLOBAL_DIR="$d" GLOBAL_MIDI="$PWD/scripts/steinway-physical/midi.json" \
    go test -tags asm -overlay="$d/overlay.json" ./piano -count=1 -run '^TestGlobalPerformance$' -v
"$STUDIES" global listen "$d" "$d/listen"
