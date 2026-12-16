#!/usr/bin/env bash
# From the project root, provide the directory containing the original CC0 WAVs.
set -euo pipefail
export PYTHONDONTWRITEBYTECODE=1 OPENBLAS_NUM_THREADS=1 GOMAXPROCS=3
: "${META:?Meta Piano v1.0.0 WAV directory}"
META=$(realpath "$META")
export NOTES='21 30 39 47 48 60 72 83 84 88 92 95 102 108'
D=$(mktemp -d "$HOME/.cache/piano-capacity.XXXXXXXX")
export D META
echo "Scratch directory $D"
base="$PWD/scripts/steinway-physical"
src="$base/capacity"
mkdir "$D"/{source,engine}
git archive e3c02ff | tar -xf - -C "$D/source"
git archive 7075db1 | tar -xf - -C "$D/engine"
cd "$D"
sed 's/^    if bank == "I":$/    if bank == "meta":/' "$base/full_input.py" > full_input.py
PYTHONPATH="$D" python3 "$src/prepare.py" "$META"
(
    cd source
    python3 "$base/full_modal.py"
    # Allow middle keys under the same solver settings used for outer keys.
    sed -i 's/ || (first >= 48 \&\& last <= 83)//; /if n >= 48 \&\& n <= 83 {/,/}/d' scripts/steinway-physical/modal/main.go.in
    D="$D/build" bash scripts/steinway-physical/build.sh
)
SOURCE="$D/meta/src" STUDY="$D/build/modal/study" bash "$src/fit.sh"
cp "$src/capacity_test.go.in" engine/piano/capacity_test.go
(cd engine && GOMAXPROCS=1 go test ./piano -count=1 -timeout=20m -run '^TestModalCapacity$' -v) | tee render.log
"${PYTHON:-python3}" "$src/score.py"
