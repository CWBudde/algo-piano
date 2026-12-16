#!/usr/bin/env bash
set -eu
d=${1:?specify scratch directory}
mkdir -p "$d"
d=$(realpath "$d")
here=$(dirname "$0")
# Use an extra source file so all engine code remains identical to playback.
cat > "$d/access.go" <<'GO'
package piano
import "github.com/cwbudde/algo-piano/internal/physicalfit"
func StudyFit(p *Params, n int, v *physicalfit.Note) { p.fit=map[int]*physicalfit.Note{n:v} }
GO
. "$here/../studies.sh" "$d"
"$STUDIES" overlay make . "piano/access_study.go=$d/access.go" > "$d/overlay.json"
go build -tags asm -overlay="$d/overlay.json" -o "$d/fit" "$here"/*.go
