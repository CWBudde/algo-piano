# Steinway B – bridge calibration with zero hammer clearances

## Test

The [previous experiment](interaction.md) fed a fitted hammer alignment
into the bridge search. Two clearances reached 160 µm when the soft E6
strike was withheld. Here every hammer clearance stays at zero.

Repeat the [individual wire tuning](unison.md) on C4, B♭4 and E6.
Freeze those offsets. Starting with the existing bridge strength and equal
participation, search relative wire weights and overall bridge strength
on the same grid as before. Keep the starting state on ties. The comparison
measures the benefit of **refitting** the bridge. The tuning baseline can
already have nonzero coupling.

Hold one dynamic out across the keyboard. Use the other two for the
first-second spectral objective, weighting both solvers and both microphone
views equally. One set of mechanics drives both solvers at every velocity
within a fold. The model generates mono. The stereo metric compares its
spectrum to the RMS magnitude across the recorded channels. See the
[measurement protocol](treble.md) for normalization and dip timing.

## Reproduction

Run from the root with FFmpeg and [Iowa recordings](steinway.md). Supply
the optional central cache path after the input directory if needed.

```sh
work=$(mktemp -d)
go run ./internal/study/prediction -tuned-bridge -steinway "$IOWA_DIR" > "$work/frames.csv" 2> "$work/settings"
python3 internal/study/prediction/treble_summary.py "$work/frames.csv" "$work/settings" > "$work/tuned-bridge.csv"
```

[Held-out measurements](tuned-bridge.csv) · [Calibration settings](tuned-bridge.log.txt)

## Held-out E6 sustain error

Each row averages modal and waveguide predictions. Lower is better.

| Withheld | Tuning mono | Refit mono | Tuning stereo | Refit stereo |
|---|---:|---:|---:|---:|
| pp | 0.6250 | 0.3154 | 0.2906 | 0.2587 |
| mf | 0.3460 | 0.3192 | 0.2888 | 0.2170 |
| ff | 0.3195 | 0.2903 | 0.2335 | 0.2354 |
| Mean | 0.4302 | 0.3083 | 0.2710 | 0.2370 |

Refitting reduced mean mono error by 28.3% and stereo error by 12.5%.
Both solvers improved mono at every dynamic. Both improved stereo on pp
and mf and regressed slightly on ff. Mean attack error was nearly unchanged
(0.2055 to 0.2056). Soft mono sustain improved by 49.5%, with a smaller
gain after 300 ms (0.2511 to 0.2116).

The first fundamental dip depth error fell from 5.29 to 4.76 dB and
mean absolute timing error stayed at 43 ms. The second dip arrived too
early on every strike. Its mean absolute timing error rose from 100 to
156 ms. The first-second spectrum alone misses this tradeoff.

With pp or mf withheld, both fits chose the largest tested strength (4)
and upper-wire weight (1.5 relative to 1 for the other wires). With ff
withheld the fit chose strength 0.25 and favored the lower wire instead.
These are separate cross-validation fits. The disagreement limits what
we can infer about the real bridge from two training strikes per fold.

C4 and B♭4 retained their starting bridge settings. All 63 repeated
recording, control and tuning rows matched the [previous run](interaction.csv)
at saved precision. E6 alone had three fitted wires in all folds.
