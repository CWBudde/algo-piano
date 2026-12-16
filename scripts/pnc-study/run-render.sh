#!/usr/bin/env bash
# Run with bash run-render.sh STUDY_DIR. The Go test is overlaid, leaving
# the engine and its embedded banks unchanged.
set -euo pipefail
export D
D=$(cd "${1:-${D:?expected study directory}}" && pwd)
here=$(cd "$(dirname "$0")" && pwd)
cd "${ENGINE:-$here/../..}"
overlay=$(mktemp /tmp/pnc-render.XXXXXXXX)
trap 'rm -f -- "$overlay"' EXIT
python3 - "$PWD" "$here" > "$overlay" <<'PY'
import json, sys
root, here = sys.argv[1:]
print(json.dumps({"Replace": {root+"/piano/pnc_render_test.go": here+"/render_test.go.txt"}}))
PY
go test -mod=readonly -overlay="$overlay" -count=1 -run '^TestPNCRender$' -v -timeout=2h -parallel=4 ./piano
