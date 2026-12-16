#!/usr/bin/env bash
set -euo pipefail
: "${D:?set cache directory}"
py=${PYTHON:-python3}
out=$D/dynamics
export PYTHONDONTWRITEBYTECODE=1 OPENBLAS_NUM_THREADS=1
if [[ ! -d "$D/engine" ]]; then
 mkdir "$D/engine"
 git -C ../.. archive 7075db1 | tar -xf - -C "$D/engine"
fi
"$py" dynamics_overlay.py "$D"
(cd "$D/engine"; go test -mod=readonly -overlay="$out/overlay.json" -c -o "$out/check" ./piano)
for name in Disk2 Schimmel YamahaMidi; do
  dir="$out/$name"
  mkdir -p "$dir/banks"
  cp "$D/$name/chords.txt" "$dir/"
  cp "$D/$name"/banks/*.gz "$dir/banks/"
  for pass in base tone final; do
    echo "$name $pass"
    D="$dir" PASS="$pass" GOMAXPROCS=4 "$out/check" -test.run '^TestDynamics$' -test.parallel 4
    "$py" dynamics.py "$D" "$name" "$pass"
  done
done
"$py" dynamics_report.py "$D"
