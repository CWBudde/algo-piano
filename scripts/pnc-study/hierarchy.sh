#!/usr/bin/env bash
# Run from scripts/pnc-study after dynamics.sh. Inputs stay read-only.
set -euo pipefail
: "${D:?set cache directory}"
out=$(mktemp -d "$HOME/.cache/pnc-hierarchy.XXXXXXXX")
echo "Output $out"
py=${PYTHON:-python3}
export PYTHONDONTWRITEBYTECODE=1 OPENBLAS_NUM_THREADS=1
for name in Disk2 Schimmel YamahaMidi; do
  for arm in shared local; do
    dir="$out/$arm/$name"
    mkdir -p "$dir/banks"
    cp "$D/$name/chords.txt" "$dir/"
    "$py" hierarchy.py "$D" "$out" "$name" "$arm" base
    for pass in tone final; do
      echo "$name $arm $pass"
      D="$dir" PASS="$pass" GOMAXPROCS=3 "$D/dynamics/check" -test.run '^TestDynamics$' -test.parallel 3
      "$py" hierarchy.py "$D" "$out" "$name" "$arm" "$pass"
    done
  done
done
"$py" hierarchy_report.py "$D" "$out"
