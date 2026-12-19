# Steinway B – tuning, hammer contact and bridge coupling together

## Method

Repeat the [unison study](unison.md) on C4, B♭4 and E6, withholding
each dynamic across the keyboard in turn. Use the same three parameter
grids and the same two training strikes per key. Score both the modal
and waveguide predictions against mono and channel-power spectra with
equal weight. Both solvers share the fitted mechanics at all velocities.

1. Fit independent wire pitches from the combined control (`tuning`).
2. Keep those pitches and fit the clearance between the hammer and each
   wire (`tuned_contact`). Clearance changes the force during felt compression.
3. Keep pitches and clearances and fit relative wire participation and
   overall strength at the bridge (`interaction`). Use reciprocal drive
   and feedback with the same normalized weights.

Each step retains the previous state unless training error decreases.
This single pass tests the incremental benefit in that order. It cannot
establish the global optimum or identify a unique physical cause. A held
strike plays no role in selecting parameters. The diagnostic dips are
measured afterwards using the [treble protocol](treble.md).

## Reproduction

Run from the root with FFmpeg and [Iowa recordings](steinway.md). Supply
the optional central cache path after the input directory if needed.

```sh
work=$(mktemp -d)
go run ./internal/study/prediction -interaction -steinway "$IOWA_DIR" > "$work/frames.csv" 2> "$work/settings"
python3 internal/study/prediction/treble_summary.py "$work/frames.csv" "$work/settings" > "$work/interaction.csv"
```

[Held-out measurements](interaction.csv) · [Calibration settings](interaction.log.txt)

## Held-out results

E6 sustain spectral error averaged over modal and waveguide solvers.
Each cell gives mono / stereo channel-power error. Lower is better.

| Withheld | Independent tuning | Add hammer gaps | Then fit bridge |
|---|---:|---:|---:|
| pp | 0.6250 / 0.2906 | 1.2954 / 0.6014 | 1.3810 / 0.5792 |
| mf | 0.3460 / 0.2888 | 0.3395 / 0.2882 | 0.3091 / 0.2151 |
| ff | 0.3195 / 0.2335 | 0.3187 / 0.2335 | 0.3187 / 0.2335 |
| Mean | 0.4302 / 0.2710 | 0.6512 / 0.3744 | 0.6696 / 0.3426 |

The loss of accuracy on pp occurs in both solvers and largely precedes
the bridge adjustment. With only mf and ff for training, the search
chooses 160 µm clearance on each of the two lower wires, the grid maximum.
The training score improves just 1.2% (0.4448 to 0.4393). The same
clearance subtracts a larger fraction of available indentation at a soft
strike. The predicted first fundamental dip moves from 341 ms to the
recorded 256 ms, but its depth changes from −27.4 to −14.9 dB against
−36.0 dB recorded. The model substantially underestimates cancellation.
This fit does not measure the actual hammer alignment.

Bridge strength reaches the grid maximum of 4 for pp and mf withheld.
It helps mf across both solvers, with mixed results on pp. When ff is
withheld the fit retains zero coupling. Across E6, tuning alone and the
full fit both miss the first dip by 43 ms on average. Second dip error
rises from 100 to 121 ms and first depth error from 5.3 to 9.4 dB.

B♭4 is unchanged from tuning alone. C4 ff changes by less than 0.001 in
both metrics. All single-wire controls are unchanged and all 63 repeated
recording, control and tuning rows match [the earlier run](unison.csv)
at saved precision. With one take per dynamic and just one consistently
three-wire key, keep independent tuning as the reference. Testing bridge
adjustment directly on tuned strings with zero gaps would isolate its
contribution without carrying the soft-strike failure into that fit.
