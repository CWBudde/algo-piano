#!/usr/bin/env bash
# Use a clean engine for repeatable scoring, separate from the study solvers.
set -euo pipefail
: "${D:?set cache directory}"
export ENGINE="$D/engine"
if [[ ! -d "$ENGINE" ]]; then
  mkdir "$ENGINE"
  git -C ../.. archive 7075db1 | tar -xf - -C "$ENGINE"
fi
for name in Disk2 Schimmel YamahaMidi; do
  bash run-render.sh "$D/$name"
done
