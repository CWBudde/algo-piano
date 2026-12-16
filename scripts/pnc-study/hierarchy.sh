#!/usr/bin/env bash
# Run from scripts/pnc-study after dynamics.sh. Inputs stay read-only.
set -euo pipefail
: "${D:?set cache directory}"
out=$(mktemp -d "$HOME/.cache/pnc-hierarchy.XXXXXXXX")
echo "Output $out"
. ../studies.sh "$out"
for name in Disk2 Schimmel YamahaMidi; do
  for arm in shared local; do
    dir="$out/$arm/$name"
    mkdir -p "$dir/banks"
    cp "$D/$name/chords.txt" "$dir/"
    "$STUDIES" pnc hierarchy "$D" "$out" "$name" "$arm" base
    for pass in tone final; do
      echo "$name $arm $pass"
      D="$dir" PASS="$pass" GOMAXPROCS=3 "$D/dynamics/check" -test.run '^TestDynamics$' -test.parallel 3
      "$STUDIES" pnc hierarchy "$D" "$out" "$name" "$arm" "$pass"
    done
  done
done
"$STUDIES" pnc hierarchy-report "$D" "$out"
