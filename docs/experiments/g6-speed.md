# Steinway G6 · Does assumed hammer speed explain the clearance limit?

All nine speed curves put two wires at the 160 µm limit. Eight put the
highest wire in contact first. Changing speed alone did little to the
zero-gap prediction of the soft swell. With unequal gaps, the same change
could reverse the direction of the swell.

## Test

Start from the [G6 contact study](g6-contact.md). Calibrate once at nominal
speeds, then freeze the hammer law, tuning, damping, bridge and board.
Vary only the initial speed in both solvers using `top × (v/127)^p`.
The nine combinations vary the nominal maximum by ±25% and independently
change how the three dynamic markings are spaced. These are sensitivity
tests conditional on the original calibration.

For each curve score the 37 shared geometries on mf and ff. Compare the
winner with both simultaneous contact and the best geometry limited to
80 µm. Predict pp at the speed prescribed by the same curve. Each spectrum
uses the strike's first 200 ms RMS as in the [recording notes](g6-contact.md#recording-levels-and-speed-assumptions).
No gain was fitted per recording. A documented recording level can help
establish relative loudness when preserved through distribution. It does
not supply a measured hammer speed.

## Results

Lower training loss is better. The gain column gives the relative reduction
from allowing 160 µm compared with stopping at 80 µm. The last two columns
show predicted fundamental change in dB from 299 to 427 ms, against
**+16.26 dB** recorded. The nominal curve is in bold.

| Top (m/s) | p | pp (m/s) | Training loss | Gain | Modal | DWG |
|---:|---:|---:|---:|---:|---:|---:|
| 3 | 0.75 | 1.067 | 0.49096 | 0.48% | −0.50 | +2.53 |
| 3 | 1 | 0.756 | 0.49037 | 0.57% | +6.40 | +10.10 |
| 3 | 1.25 | 0.536 | 0.48980 | 0.62% | −7.64 | −6.27 |
| 4 | 0.75 | 1.423 | 0.49505 | 0.11% | −5.94 | −3.87 |
| **4** | **1** | **1.008** | **0.49379** | **0.18%** | **+0.81** | **+4.12** |
| 4 | 1.25 | 0.714 | 0.49288 | 0.27% | +6.26 | +9.38 |
| 5 | 0.75 | 1.778 | 0.50071 | 0.24% | −10.09 | −10.67 |
| 5 | 1 | 1.260 | 0.49927 | 0.13% | −3.91 | −1.51 |
| 5 | 1.25 | 0.893 | 0.49761 | 0.15% | +3.69 | +7.62 |

Only the fastest pp case struck the middle wire first. With zero gaps the
change stayed between −9.81 and −9.66 dB across both solvers. With fitted
gaps, pooled sustain error improved in eight of nine comparisons, but
sustain error against channel power worsened in seven (solver averages).

The lowest training loss predicts a fade. The largest predicted recovery
(3 m/s, p = 1) places its **first** dip at 299 ms, where the recording has
its **second** dip. Both solvers miss the 128 ms dip on every curve.
Selecting by the swell alone would reward the wrong timing. This is one
exploratory held-out strike, reused across all comparisons.

## Decision and reproduction

Keep the bounded reference. The grid preference survives the speed sweep,
but the small gain at the boundary cannot establish the real alignment.
The nominal curve reproduced all 315 earlier recording and prediction
frames at saved precision.

```sh
work=$(mktemp -d)
go run ./internal/study/prediction -g6-speed -steinway "$IOWA_DIR" > "$work/frames.csv" 2> "$work/settings"
python3 -B internal/study/prediction/treble_summary.py "$work/frames.csv" "$work/settings" > "$work/results.csv"
```

Append the central cache directory after the AIFF directory if needed.
See [training scores and gaps](../../internal/study/prediction/g6-speed.log.txt)
and [held-out scores](../../internal/study/prediction/g6-speed.csv).
