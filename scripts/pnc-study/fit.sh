#!/usr/bin/env bash
# Run in a fresh cache, from scripts/pnc-study.
set -euo pipefail
export GOMAXPROCS=3
function fit_piano() (
  set -e
  base=$D/$1
  for f in study seed modal extended force polish; do ln -s "$D/tools/$f" "$base/$f"; done
  sed '/python3 full_input.py/d' ../steinway-physical/full_run.sh > "$base/run.sh"
  sed -e 's/^outer = .*/outer = sorted(int(p.name[1:-6]) for p in Path("I\/src").glob("I*-0.wav"))/' \
    -e 's/^keys = .*/keys = outer/' -e '/^    middle = /,/^        raise ValueError(middle)/c\    result = {}' \
    -e 's/for bank in "IS"/for bank in "I"/' -e 's/, "t144", "b144"//' \
    -e 's/, "attack", "resonance"//' -e 's/(21, 47), (84, 108)/(48, 83)/' \
    ../steinway-physical/full_pack.py > "$base/full_pack.py"
  cd "$base"
  for stage in 'modal 36 240' polish prepare 'dwg 1 2 3 4' 'joint 1' force; do
    date; echo "$stage"
    bash run.sh I $stage
  done
  python3 full_pack.py
)
pids=()
for name in Disk2 Schimmel YamahaMidi; do
  fit_piano "$name" > "$D/$name/run.log" 2>&1 &
  pids+=("$!")
done
for pid in "${pids[@]}"; do wait "$pid"; done
