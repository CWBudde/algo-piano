# C4 double-decay fit, 2026-12-12

The five tracked DWG presets now use bridge damping. The C4 regression preset
is `assets/presets/fitted-c4-mayfly.json`. Its hammer, detune, room mix and
strike position stayed fixed. Common-motion damping rose from 0 to 0.04,
relative-motion damping fell from 0.0033683141 to 0 and C4 loss retention rose
from 0.99736387 to 0.9998. The bridge can now drain in-phase motion quickly
while the detuned strings retain energy for the slower aftersound.

## Search and scoring

The starting files are the tracked presets at `99baa55`. Use the updated
renderer for both arms. The reference was `reference/c4.wav` (SHA-256
`12bf395fb53be7f9cc9b1850853b7bd8b38794705a5be2e92a2477ad204bbd9a`).
All four smoke and test presets pointed to missing preset-relative paths.
For a matched comparison, both the starting and fitted scores below load
`../ir/default_96k.wav` relative to the preset. The gate preset already used
that path. The earlier optimization reports remain under `previous_fit`.

A deterministic grid varied only the following values. All candidates were
scored by the same `pianolab diagnose piano-distance` command, with the original five
limits and the legacy-v1 score. The selection rule was the lowest score
within those limits, checked for at least 2× bridge prolongation.
The two Mayfly smoke inputs were byte-identical and shared their search.

| Row | bridge_coupling | unison_detune_scale | unison_crossfeed | per_note.60.loss |
| --- | ---: | ---: | ---: | ---: |
| A | 0.027 | 0.75 | 0 | 0.9998 |
| B | 0.035 | 1 | 0 | 0.9998 |
| C | 0.040 | 1.0536852 | 0 | 0.9998 |
| D | 0.035 | 0.85 | 0.00025 | 0.9998 |
| E | 0.032 | 0.88 | 0 | 0.9996 |

The gate preset also screened seven other tuples in the same column order.
Its initial screen included row B, so the two passes covered 12 distinct
nonzero settings for that preset.

```text
0.003  1.0536852  0.0033683141  0.9981
0.006  1.0536852  0.001         0.9995
0.005  0.15       0.0001        0.998
0.010  0.25       0             0.9998
0.008  0.20       0             0.999
0.015  0.40       0             0.9998
0.004  0.10       0             0.9979
```

Reproduce the full-engine comparison from the repository root, substituting
the desired preset path. The default decay detector is relative to the peak.

```sh
go run ./cmd/pianolab diagnose piano-distance --reference reference/c4.wav \
  --preset assets/presets/fitted-c4-mayfly.json --note 60 --velocity 118 \
  --sample-rate 48000 --release-after 3.5 --decay-dbfs -90 \
  --decay-hold-blocks 6 --min-duration 2 --max-duration 30 --json
just gate-c4
```

## Results

The last two columns isolate the physical effect with the fitted parameters
held fixed. The control overrides only `bridge_coupling` to zero.

| Preset stem | Row | Starting score | Fitted score | Control prolongation | Fitted prolongation |
| --- | --- | ---: | ---: | ---: | ---: |
| fitted-c4-mayfly | C | 0.53445 | 0.48371 | 0.97× | 4.50× |
| fitted-c4-mayfly-just-smoke | B | 0.53181 | 0.48515 | 1.09× | 4.21× |
| fitted-c4-mayfly-smoke | B | 0.53181 | 0.48515 | 1.09× | 4.21× |
| fitted-c4-mayfly-test-improve | A | 0.66393 | 0.47922 | 0.98× | 4.48× |
| fitted-c4-smoke | C | 0.53877 | 0.48888 | 1.08× | 4.31× |

A temporary Go overlay used the measurement helpers in
`piano/decay_envelope_test.go` and the bridge tap from
`piano/unison_double_decay_test.go`. Load each preset, disable inter-note
coupling and sympathetic resonance, hold sustain and strike C4 at velocity
118. Capture the raw bridge via `processWithBridge` with a zero drive in
128-frame blocks at 48 kHz. Use 12 seconds for the fitted arm and 90 seconds
for the much slower zero-bridge control. Compute RMS with a 2048-sample frame
and 512-sample hop and hold the maximum over one unison beat period.
Prolongation divides the measured 40 dB decay time by the time predicted
from the 2–12 dB slope. This isolates string motion from the room and
independently radiated upper modes.

The five limits apply to the gate preset. Each new limit uses 108% of the
unrounded measurement, rounded down to four decimals.

| Metric | Starting | Fitted | Old limit | New limit |
| --- | ---: | ---: | ---: | ---: |
| Score | 0.53445 | 0.48371 | 0.568 | 0.5224 |
| Time RMSE | 0.10601 | 0.09498 | 0.109 | 0.1025 |
| Envelope RMSE (dB) | 11.145 | 9.503 | 11.62 | 10.2630 |
| Spectral RMSE (dB) | 31.453 | 28.255 | 78.3 | 30.5152 |
| Decay difference (dB/s) | 3.830 | 2.134 | 4.19 | 2.3045 |

Overall decay improved, while the error across individual decay segments
rose from 10.26 to 13.64 dB/s. The fitted attack rose in 24.80 ms against
25.48 ms in the reference, compared with 25.79 ms before the fit.
The high-band RMSE fell from 32.01 to 28.08 dB. The unchanged
`TestC4UpperBandRetention`, `TestC4AttackRise` and `just gate-c4` passed.
These measurements cover C4 at one velocity and do not establish a fit
across the keyboard.
