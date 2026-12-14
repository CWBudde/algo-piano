#!/usr/bin/env bash
# Build the isolated fitters from the repository root.
set -eu
src=$(cd "$(dirname "$0")" && pwd)
: "${D:?Set D to an empty study directory under your home cache}"
D=$(realpath -m "$D")
case "$D" in
  /mnt/Projekte/*) echo 'Use a workspace off the project drive' >&2; exit 1 ;;
esac
mkdir -p "$D"/{src,modal,seed}
cp "$src/midi.json" "$D/"
cp "$src/midi.json" "$D/modal/"
for name in audit_test dwg_test; do cp "$src/$name.go.in" "$D/$name.go"; done
for model in seed dwg modal; do
  work=$D
  sourceDir=$src/$model
  if [[ $model != dwg ]]; then work=$D/$model; fi
  if [[ $model == seed ]]; then sourceDir=$src/dwg; fi
  for name in study main; do cp "$sourceDir/$name.go.in" "$work/$name.go"; done
  cp "$sourceDir/overlay.py" "$work/"
  if [[ $model == seed ]]; then sed -i 's/attackSec=.021/attackSec=.020/' "$work/overlay.py"; fi
  python3 "$work/overlay.py"
  if [[ $model == dwg ]]; then python3 "$src/passive.py" "$work/ringing.go"; fi
  if [[ $model != seed ]]; then python3 "$src/retrigger.py" "$work"; fi
  CGO_ENABLED=0 go build -tags asm -overlay="$work/overlay.json" -o "$work/study" ./runstudy.go
done
