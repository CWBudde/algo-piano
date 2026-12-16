#!/bin/bash
# From the repository root, with the original CC0 Meta Piano WAV directory.
set -euo pipefail
: "${META:?path to original WAVs}"
export OPENBLAS_NUM_THREADS=1 GOMAXPROCS=3 PYTHONDONTWRITEBYTECODE=1
s=scripts/steinway-physical/globalfit
d=$(mktemp -d "$HOME/.cache/piano-global.XXXXXXXX")
echo "Study output $d"
py=${PYTHON:-python3}
bash "$s/build.sh" "$d"
"$py" "$s/test_global.py"
"$py" "$s/recordings.py" "$META" "$d/raw.npy"
for step in study curves evaluate heldout levels verify; do
    "$py" "$s/$step.py" "$d"
done
GLOBAL_DIR="$d" GLOBAL_MIDI="$PWD/scripts/steinway-physical/midi.json" \
    go test -tags asm -overlay="$d/overlay.json" ./piano -count=1 -run '^TestGlobalPerformance$' -v
"$py" "$s/listen.py" "$d" "$d/listen"
