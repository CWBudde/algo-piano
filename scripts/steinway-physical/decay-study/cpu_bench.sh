#!/usr/bin/env bash
# Requires the two binaries from the CPU overlay in a fresh scratch directory.
set -eu
: "${D:?set D to the CPU study directory}"
for file in up down bench; do
    test ! -e "$D/$file.log" || { echo "Existing $file.log in $D" >&2; exit 1; }
done
for round in 1 2 3; do
    for pedal in up down; do
        PEDAL="$pedal" "$D/keyboard.test" -test.run '^$' \
            -test.bench '^BenchmarkKeyboard$/(02|16|24)/refined' -test.benchtime 240x >> "$D/$pedal.log"
    done
    "$D/cpu.test" -test.run '^$' -test.bench '^BenchmarkCPU$' -test.benchtime 240x >> "$D/bench.log"
done
