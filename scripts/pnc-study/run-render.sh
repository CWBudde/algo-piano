#!/usr/bin/env bash
# Run with bash run-render.sh STUDY_DIR. The Go test is overlaid, leaving
# the engine and its embedded banks unchanged.
set -euo pipefail
export D
D=$(cd "${1:-${D:?expected study directory}}" && pwd)
here=$(cd "$(dirname "$0")" && pwd)
. "$here/../studies.sh" "$D"
cd "${ENGINE:-$here/../..}"
overlay=$(mktemp /tmp/pnc-render.XXXXXXXX)
trap 'rm -f -- "$overlay"' EXIT
"$STUDIES" overlay make . "piano/pnc_render_test.go=$here/render_test.go.txt" > "$overlay"
go test -mod=readonly -overlay="$overlay" -count=1 -run '^TestPNCRender$' -v -timeout=2h -parallel=4 ./piano
