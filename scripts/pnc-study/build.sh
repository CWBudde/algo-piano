#!/usr/bin/env bash
# Reuse the frozen full-range solver overlays, never the active engine checkout.
set -eu
: "${D:?set cache directory}" "${SOLVERS:?set full-range solver overlay directory}"
cd "${SOURCE:?set frozen solver source directory}"
for path in . polish/modal seed extended force modal; do
  dir="$D/tools/$path"
  mkdir -p "$dir"
  # Use only the first 1.65 s after cropping, including every fitness window.
  sed -e 's/96000/79200/g;s/78000, 89000/75000/g;s/78000, 85000, 91500/75000/g;s/84000/75000/g' \
      -e 's/const frames = 55/const frames = 47/g;s/2\*sr/79200/g' \
      -e 's/const audioLen = sr \* 7 \/ 2/const audioLen = 79200/' \
      -e '/for n := first; n <= last; n++ {/a\        if _, err := os.Stat(fmt.Sprintf("%ssrc/I%d-0.wav", d, n)); os.IsNotExist(err) { continue }' \
      "$SOLVERS/$path/main.go" > "$dir/main.go"
  python3 - "$SOLVERS/$path/overlay.json" "$dir/main.go" <<'PY' > "$dir/overlay.json"
import sys,json
v=json.load(open(sys.argv[1]))
for k in v["Replace"]:
    if k.endswith("/runstudy.go"): v["Replace"][k]=sys.argv[2]
print(json.dumps(v))
PY
  CGO_ENABLED=0 go build -tags asm -overlay="$dir/overlay.json" -o "$dir/study" ./runstudy.go
done
