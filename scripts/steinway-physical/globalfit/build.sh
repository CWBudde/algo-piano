#!/bin/bash
set -eu
d=$(realpath "${1:?scratch directory}")
s=$(dirname "$0")
mkdir -p "$d"
cp "$s/render.go.in" "$d/render.go"
python3 - "$s" "$d" <<'PY'
import json,sys
from pathlib import Path
src,d = map(Path,sys.argv[1:])
if "Dispersive" not in Path("internal/physicalfit/bank.go").read_text():
    raise SystemExit("The fallback experiment requires the Kawai DWG extension")
overlay={str(Path("piano/global_study.go").resolve()):str((src/"access.go.in").resolve()),
         str(Path("global_render.go").resolve()):str(d/"render.go")}
# Two rate-specific strike scales per velocity. This leaves shipped structures untouched.
for rel,old,new,count in [
    ("internal/physicalfit/bank.go","type Note struct {","type Note struct {\n StudyGain [2][128]float64",1),
    ("piano/fitted.go","level := min(1., float64(vel)/32) * strikeAdjustment(v, vel, sr)", """level := min(1., float64(vel)/32) * strikeAdjustment(v, vel, sr)
    rateIndex:=0
    if sr==44100 {rateIndex=1}
    if g:=v.StudyGain[rateIndex][vel];g>0{level*=g}""",2)]:
    path=Path(rel)
    text=path.read_text()
    if text.count(old)!=count: raise ValueError(rel)
    (d/path.name).write_text(text.replace(old,new))
    overlay[str(path.resolve())]=str(d/path.name)
overlay[str(Path("piano/global_performance_test.go").resolve())]=str((src/"performance_test.go.in").resolve())
(d/"overlay.json").write_text(json.dumps({"Replace":overlay}))
PY
go build -tags asm -overlay="$d/overlay.json" -o "$d/render" ./global_render.go
