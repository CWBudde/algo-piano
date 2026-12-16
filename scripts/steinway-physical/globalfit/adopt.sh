#!/usr/bin/env bash
# Run from the repository root with original Meta WAVs in META and five
# prepared source directories named after the sound IDs under TAKES.
set -euo pipefail
export GOMAXPROCS=${GOMAXPROCS:-5}
takes=$(realpath "${TAKES:?parent directory of the five prepared sample sets}")
meta=$(realpath "${META:?Meta Piano v1.0.0 WAV directory}")
d=$(mktemp -d "$HOME/.cache/piano-bass24.XXXXXXXX")
echo "Output $d"
s=scripts/steinway-physical/globalfit
mkdir "$d/source"
# Use the current solver with the prior 12-order banks, including in go:embed.
git ls-files -co --exclude-standard -z | tar --null -T - -cf - | tar -xf - -C "$d/source"
git archive 7075db1 scripts/steinway-physical/full-range/banks | tar -xf - -C "$d/source"
cd "$d/source"
# The study tool built here reads the banks of this copy.
unset STUDIES PIANO_ROOT
. scripts/studies.sh "$d"
bash scripts/kawai-dwg/build.sh "$d"
bash "$s/build.sh" "$d/rendering"
"$STUDIES" global recordings "$meta" "$d/raw.npy"
for sound in meta-upright kawai-grand steinway salamander yamaha-c3; do
    SOUND="$sound" STAGE=bass24 "$d/fit" "$takes/$sound" "$d/$sound" {21..47}
done
"$STUDIES" global adopt "$d" "$d"
