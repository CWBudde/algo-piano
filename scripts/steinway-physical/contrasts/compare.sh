#!/usr/bin/env bash
# Paired, bounded study. Run from the repository root in an empty scratch location.
set -euo pipefail
: "${WORK:?empty cache directory}" "${TAKES:?absolute path to prepared Meta Upright src}"
case "$WORK" in /mnt/Projekte/*|[!/]*) exit 2 ;; esac
[[ "$TAKES" == /* && -d "$TAKES" && ! -e "$WORK/start.json" ]] || exit 2
export GOMAXPROCS=2
src=$PWD/scripts/steinway-physical
python3 - "$src" "$WORK" <<'PY'
import gzip, json, pathlib, sys
src, work = map(pathlib.Path,sys.argv[1:])
with gzip.open(src/"full-range/banks/dwg-meta-upright.json.gz") as f:
    b = json.load(f)
for v in b.values():
    v.update(Spatial=True,Contact=.72,Split=1/3)
work.mkdir(parents=True,exist_ok=True)
(work/"start.json").write_text(json.dumps(b))
PY
for variant in legacy contrasts; do
  folder=$WORK/$variant
  mkdir -p "$folder"
  mkdir "$folder/source"
  git archive e3c02ff | tar -xf - -C "$folder/source"
  (
    cd "$folder/source"
    export DWG_CONTRASTS=0
    if [[ $variant == contrasts ]]; then export DWG_CONTRASTS=1; fi
    for step in dwg modal refine balance force polish attack; do
      python3 "$src/full_$step.py"
      case "$step" in
        refine) notes="36 47" ;;
        attack) notes="84 108" ;;
        *) continue ;;
      esac
      tool=$folder/$step
      D=$tool bash scripts/steinway-physical/build.sh
      # Score equal population sizes, generations, starting banks and random seeds.
      sed -i -E '/func lossPolish\(\)/,$ {
        s/c.MaxIterations = [0-9]+/c.MaxIterations = 12; c.Lambda = 12/
        s/seed := int64\(([0-9]+) \+ n\)/seed := int64(\1 + n); if os.Getenv("REPEAT") == "1" { seed += 1000 }/
      }' "$tool/main.go"
      CGO_ENABLED=0 go build -tags asm -overlay="$tool/overlay.json" -o "$tool/paired" ./runstudy.go
      for note in $notes; do
        export FIRST=$note LAST=$note
        for REPEAT in 0 1; do
          export REPEAT D=$tool/key-$note-$REPEAT
          mkdir "$D"
          ln -s "$TAKES" "$D/src"
          cp "$WORK/start.json" "$D/dwg.json"
          "$tool/paired" loss | tee "$D/loss.log"
          "$tool/paired" eval dwg final > "$D/metrics.csv"
          "$tool/paired" sweep > "$D/sweep.log"
        done
      done
    done
  )
done
