#!/usr/bin/env bash
# Paired, bounded study. Run from the repository root in an empty scratch location.
set -euo pipefail
: "${WORK:?empty cache directory}" "${TAKES:?absolute path to prepared Meta Upright src}"
case "$WORK" in /mnt/Projekte/*|[!/]*) exit 2 ;; esac
[[ "$TAKES" == /* && -d "$TAKES" && ! -e "$WORK/start.json" ]] || exit 2
export GOMAXPROCS=2
src=$PWD/scripts/steinway-physical
. scripts/studies.sh "$WORK"
"$STUDIES" physical contrast-start "$WORK"
for variant in legacy contrasts; do
  folder=$WORK/$variant
  mkdir -p "$folder"
  mkdir "$folder/source"
  git archive e3c02ff | tar -xf - -C "$folder/source"
  (
    cd "$folder/source"
    for step in dwg modal refine balance force polish attack; do
      options=()
      if [[ $variant == contrasts && $step == refine ]]; then options=(contrasts); fi
      "$STUDIES" physical patch "$step" "${options[@]}"
      case "$step" in
        refine) notes="36 47" ;;
        attack) notes="84 108" ;;
        *) continue ;;
      esac
      tool=$folder/$step
      D=$tool bash "$src/build.sh"
      # Score equal population sizes, generations, starting banks and random seeds.
      "$STUDIES" physical paired "$tool/main.go"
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
