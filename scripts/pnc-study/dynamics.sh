#!/usr/bin/env bash
set -euo pipefail
: "${D:?set cache directory}"
. ../studies.sh "$D"
out=$D/dynamics
if [[ ! -d "$D/engine" ]]; then
 mkdir "$D/engine"
 git -C ../.. archive 7075db1 | tar -xf - -C "$D/engine"
fi
"$STUDIES" pnc dynamics-overlay "$D"
(cd "$D/engine"; go test -mod=readonly -overlay="$out/overlay.json" -c -o "$out/check" ./piano)
for name in Disk2 Schimmel YamahaMidi; do
  dir="$out/$name"
  mkdir -p "$dir/banks"
  cp "$D/$name/chords.txt" "$dir/"
  cp "$D/$name"/banks/*.gz "$dir/banks/"
  for pass in base tone final; do
    echo "$name $pass"
    D="$dir" PASS="$pass" GOMAXPROCS=4 "$out/check" -test.run '^TestDynamics$' -test.parallel 4
    "$STUDIES" pnc dynamics "$D" "$name" "$pass"
  done
done
"$STUDIES" pnc dynamics-report "$D"
