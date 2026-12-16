#!/usr/bin/env bash
# Usage: bash run.sh /path/to/alternate.json.gz fresh-output-directory [dwg modal alternate]
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../.." && pwd)
plugin=$(cd "${VST3GO_PIANO:-$root/../vst3go-piano}" && pwd)
KAWAI_BANK=$(realpath "${1:?expected DWG bank (.json.gz)}")
export KAWAI_BANK
mkdir -p "$(dirname "${2:?expected fresh output directory}")"
mkdir "$2"
out=$(cd "$2" && pwd)
shift 2
if (($# == 0)); then set -- dwg modal alternate; fi
work=$(mktemp -d "$HOME/.cache/kawai-compare.XXXXXXXX")
trap 'rm -rf -- "$work"' EXIT
export KAWAI_EVENTS="$here/prelude.txt" KAWAI_RAW="$work/render.f32"
python3 - "$root" "$plugin" "$here" > "$work/overlay.json" <<'PY'
import json, sys
root, plugin, here = sys.argv[1:]
print(json.dumps({"Replace": {
    root+"/internal/physicalfit/native.go": here+"/bank.go.in",
    plugin+"/piano/kawai_compare_test.go": here+"/compare_test.go.in",
}}))
PY
(cd "$plugin" && go test -mod=readonly -overlay="$work/overlay.json" -c -o "$work/compare" ./piano)
cc -O2 "$here/room.c" -lm -o "$work/room"
for name in "$@"; do
 case "$name" in
  alternate) test -f "$KAWAI_BANK"; label="DWG alternate";;
  dwg) label=DWG;;
  modal) label=Modal;;
  *) echo "unknown case $name" >&2; exit 1;;
 esac
 export KAWAI_CASE="$name" KAWAI_CSV="$out/$name.csv"
 echo "Kawai Grand $name"
 if [[ ${BENCH_ONLY:-0} == 1 ]]; then
  "$work/compare" -test.run "^$" -test.bench "^BenchmarkKawai" -test.benchtime 256x -test.count 5 | tee "$out/$name.log"
  continue
 fi
 "$work/compare" -test.run '^TestKawaiSweep$' -test.v | tee "$out/$name.log"
 "$work/compare" -test.run '^$' -test.bench '^BenchmarkKawaiSustain$' -test.benchtime 256x -test.count 3 | tee -a "$out/$name.log"
 "$work/compare" -test.run '^TestKawaiPrelude$' -test.v | tee -a "$out/$name.log"
 "$work/room" < "$KAWAI_RAW" > "$work/room.f32"
 input=(-f f32le -ar 48000 -ac 2 -i "$work/room.f32")
 gain=$(ffmpeg -hide_banner "${input[@]}" -af ebur128=peak=true -f null - 2>&1 |
   awk '/I: +[-0-9.]+ LUFS/{v=$2} END{if(!v) exit 1; printf "%.1f",-17.6-v}')
 echo "Room mix gain $gain dB" | tee -a "$out/$name.log"
 file="$out/kawai-grand-$name-rachmaninoff.mp3"
 ffmpeg -v error -n "${input[@]}" -af "volume=${gain}dB" -c:a libmp3lame -b:a 320k \
   -metadata title="Prelude in C-sharp minor, Op. 3 No. 2 (Opening, Kawai Grand, $label)" \
   -metadata artist="Algo Piano" -metadata composer="Sergei Rachmaninoff" \
   -metadata comment="Kawai Grand, $label. Stereo room reverb added after rendering." \
   -id3v2_version 3 "$file"
 ffmpeg -hide_banner -xerror -i "$file" -af ebur128=peak=true -f null - 2>&1 |
   tail -15 | tee -a "$out/$name.log"
done
