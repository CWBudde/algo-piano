#!/usr/bin/env bash
# Run in a fresh cache, from scripts/pnc-study.
set -euo pipefail
export GOMAXPROCS=3
. ../studies.sh "$D"
driver=$(realpath ../steinway-physical/full_run.sh)
function fit_piano() (
  set -e
  base=$D/$1
  for f in study seed modal extended force polish; do ln -s "$D/tools/$f" "$base/$f"; done
  cd "$base"
  for stage in 'modal 36 240' polish prepare 'dwg 1 2 3 4' 'joint 1' force; do
    date; echo "$stage"
    LOCAL=1 bash "$driver" I $stage
  done
  "$STUDIES" physical pack -local
)
pids=()
for name in Disk2 Schimmel YamahaMidi; do
  fit_piano "$name" > "$D/$name/run.log" 2>&1 &
  pids+=("$!")
done
for pid in "${pids[@]}"; do wait "$pid"; done
