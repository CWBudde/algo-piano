#!/usr/bin/env bash
# Build the study renderer in a scratch directory. It leaves the shipped engine
# untouched. Run from the repository root.
set -eu
d=$(realpath -m "${1:?scratch directory}")
. scripts/studies.sh "$d"
"$STUDIES" global overlay "$d"
go build -tags asm -overlay="$d/overlay.json" -o "$d/render" ./global_render.go
