#!/usr/bin/env bash
# From the project root, provide the directory containing the original CC0 WAVs.
set -euo pipefail
export GOMAXPROCS=3
: "${META:?Meta Piano v1.0.0 WAV directory}"
META=$(realpath "$META")
export NOTES='21 30 39 47 48 60 72 83 84 88 92 95 102 108'
D=$(mktemp -d "$HOME/.cache/piano-capacity.XXXXXXXX")
export D META
echo "Scratch directory $D"
. scripts/studies.sh "$D"
base="$PWD/scripts/steinway-physical"
src="$base/capacity"
mkdir "$D"/{source,engine}
git archive e3c02ff | tar -xf - -C "$D/source"
git archive 7075db1 | tar -xf - -C "$D/engine"
cd "$D"
"$STUDIES" physical capacity-input "$META"
(
    cd source
    "$STUDIES" physical patch modal
    # Allow middle keys under the same solver settings used for outer keys.
    "$STUDIES" physical patch middle
    D="$D/build" bash "$base/build.sh"
)
SOURCE="$D/meta/src" STUDY="$D/build/modal/study" bash "$src/fit.sh"
cp "$src/capacity_test.go.in" engine/piano/capacity_test.go
(cd engine && GOMAXPROCS=1 go test ./piano -count=1 -timeout=20m -run '^TestModalCapacity$' -v) | tee render.log
"$STUDIES" physical capacity-score "$D"
