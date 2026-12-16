#!/usr/bin/env bash
# Run from the scratch root containing study, modal/study and seed/study, with
# the study tool in STUDIES. LOCAL=1 fits all keys of prepared recordings.
set -eu
: "${STUDIES:?path of the study tool}"
if [[ ${LOCAL:-0} == 1 ]]; then scope=(-local); else scope=(); fi
root=$PWD
bank=${1:?expected I or S}
model=${2:?expected fitting stage}
shift 2
case "$bank" in I|S) ;; *) exit 2 ;; esac
export D="$root/$bank"
export GOMAXPROCS=${GOMAXPROCS:-36}
case "$model" in
 prepare)
    mkdir -p "$D"
    if ((${#scope[@]} == 0)); then "$STUDIES" physical input "$bank" 8 > "$D/sources.log"; fi
    ./seed/study seed > "$D/seed.log"
    ./study loops > "$D/loops.log"
    ./study spatial loops dwg > "$D/spatial.log"
    ;;
 modal|treble|balance)
    prefix=m
    solver=./modal/study
    if [[ $model == treble ]]; then
        export FIRST=84
        prefix=t
        solver=./extended/modal/study
    fi
    if [[ $model == balance ]]; then
        export FIRST=84
        prefix=b
        solver=./balanced/modal/study
    fi
    for passes in "$@"; do
        run="$D/$prefix$passes"
        mkdir "$run"
        ln -s ../src "$run/src"
        D="$run" PASSES=$passes POLES=144 "$solver" fit > "$run/poles.log"
        D="$run" "$solver" align > "$run/align.log"
        D="$run" ALIGNED=1 "$solver" render
        ./study eval raw "$prefix$passes/eval" > "$run/metrics.csv"
        D="$run" ALIGNED=1 "$solver" sweep > "$run/sweep.log"
        date > "$run/done"
    done
    ;;
 polish)
    run="$D/polish"
    mkdir "$run"
    ln -s ../src "$run/src"
    "$STUDIES" physical pack "${scope[@]}" "$bank" polish
    D="$run" ./polish/modal/study polish > "$run/polish.log"
    D="$run" ALIGNED=1 ./modal/study render
    ./study eval raw polish/eval > "$run/metrics.csv"
    D="$run" ALIGNED=1 ./modal/study sweep > "$run/sweep.log"
    date > "$run/done"
    ;;
 attack|resonance)
    run="$D/$model"
    mkdir "$run"
    ln -s ../src "$run/src"
    "$STUDIES" physical pack "${scope[@]}" "$bank" "$model"
    export FIRST=84
    if [[ $model == resonance ]]; then
        "$STUDIES" physical resonance-seed "$bank"
        D="$run" ./force/study spatial seed dwg > "$run/spatial.log"
    fi
    D="$run" ./attack/study loss > "$run/loss.log"
    D="$run" ./study eval dwg final > "$run/metrics.csv"
    D="$run" ./study sweep > "$run/sweep.log"
    date > "$run/done"
    ;;
 force)
    run="$D/force"
    mkdir "$run"
    ln -s ../src "$run/src"
    "$STUDIES" physical pack "${scope[@]}" "$bank"
    D="$run" ./force/study spatial start final > "$run/spatial.log"
    D="$run" ./study eval dwg final > "$run/metrics.csv"
    D="$run" ./study sweep > "$run/sweep.log"
    date > "$run/done"
    ;;
 dwg|joint)
    prefix=d
    solver=./study
    if [[ $model == joint ]]; then
        prefix=j
        solver=./extended/study
    fi
    for round in "$@"; do
        run="$D/$prefix$round"
        mkdir "$run"
        ln -s ../src "$run/src"
        previous="$D/dwg.json"
        if [[ $model == joint ]]; then previous="$D/d4/final.json"; fi
        if (( round > 1 )); then previous="$D/$prefix$((round - 1))/final.json"; fi
        cp "$previous" "$run/dwg.json"
        D="$run" "$solver" loss > "$run/loss.log"
        D="$run" ./study eval dwg final > "$run/metrics.csv"
        D="$run" ./study sweep > "$run/sweep.log"
        date > "$run/done"
    done
    ;;
 *) exit 2 ;;
esac
