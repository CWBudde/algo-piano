#!/usr/bin/env bash
# Build the isolated fitters from the root of a checkout of e3c02ff. Its
# templates may have been extended with the patch steps of the study tool.
set -eu
src=$PWD/scripts/steinway-physical
: "${D:?Set D to an empty study directory under your home cache}"
D=$(realpath -m "$D")
case "$D" in
  /mnt/Projekte/*) echo 'Use a workspace off the project drive' >&2; exit 1 ;;
esac
mkdir -p "$D"/{src,modal,seed}
. "$(dirname "$0")/../studies.sh" "$D"
cp "$src/midi.json" "$D/"
cp "$src/midi.json" "$D/modal/"
for name in audit_test dwg_test; do cp "$src/$name.go.in" "$D/$name.go"; done
for model in seed dwg modal; do
  work=$D
  sourceDir=$src/$model
  if [[ $model != dwg ]]; then work=$D/$model; fi
  if [[ $model == seed ]]; then sourceDir=$src/dwg; fi
  for name in study main; do cp "$sourceDir/$name.go.in" "$work/$name.go"; done
  "$STUDIES" physical overlay "$model" "$work"
  CGO_ENABLED=0 go build -tags asm -overlay="$work/overlay.json" -o "$work/study" ./runstudy.go
done
