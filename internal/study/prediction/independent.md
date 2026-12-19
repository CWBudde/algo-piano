# Meta Upright — three independent tests of the bass discrepancy

Run from the repository root with the [pinned mono array](README.md) and
the directory containing the original stereo INSPiano WAVs. FFmpeg must
be on PATH. The command writes scores to stdout and board settings to
stderr. It does not write audio or update any sound bank.

```sh
go run ./internal/study/prediction -independent "$META_WAV_DIR" "$work/raw.npy" > "$work/independent.csv"
```

## Design

For each of the four assigned velocities (32, 56, 80, 127), withhold that
layer across the entire keyboard. Score MIDI 33, 39, 40, 60, 70 and 88 with
physical Modal and DWG. This gives 48 scores per condition on 24 recordings.
Both solvers share fitted parameters. MIDI 36, 59, 69 and 86 remain unused.

Each condition starts from a copy of the same sequential mono fit. Run
two [joint refinement](joint.md) passes over the keys and shared board.
The control repeats the unregularized mono fit. Each experiment changes
one part of that search independently.

- **Stereo power** uses the root mean square of left and right magnitudes
  in each time-frequency bin. Use one gain from mean channel power in
  the first 200 ms. Check that the filtered, onset-aligned stereo sum
  divided by √2 matches the pinned mono input within 0.1% relative RMS
  for the first second of every pilot take. The predicted signal remains
  mono. The experiment tests the influence of cancellation during refinement.
- **Balanced spectrum** averages the mono distance and a compressed band
  distance with equal weights. Sum squared magnitudes in 24 third-octave
  bands from 50 Hz to the 12 kHz cutoff, folding lower bins into the first
  band. Floor both signals at one millionth of the reference frame's total
  power per band, then take fourth roots and compute relative L2 distance.
  This gives weaker partials more influence. It is a heuristic without
  listening validation.
- **Stiffness constraint** estimates the effective contact coefficient on
  84 keys from the three available layers using the existing four stiffness
  by four position grid. This includes the potentially noisy high treble
  for the trend only. Smooth log₂ coefficients with a Gaussian of standard
  deviation four semitones, including the key itself. Clamp each pilot
  key within a factor of √2 of its trend and within the original 1–64
  billion range. Search ±0.5 then ±0.25 in log₂ units or stay put.
  The narrower search and extra training keys are specific to this arm.
  These coefficients cannot establish the actual hardness of a hammer.

## Scoring

[Per-prediction data](independent.csv) use the [pilot metric](README.md)
for both mono and stereo-power targets. Band error always uses the mono
reference. Brightness is the attack energy from 2–12 kHz relative to
all energy below 12 kHz in the first two overlapping frames (128 ms).
Signed dB errors are prediction minus reference. Positive means too bright.
The trend column is diagnostic in the first three conditions.

## Results

All entries are means. Lower is better. Brightness columns give absolute
errors in dB relative to each recording target.

| Refinement | Mono | Attack | Sustain | Stereo power | Band | Mono brightness | Stereo brightness |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Joint control | 0.40023 | 0.57256 | 0.38348 | 0.42140 | 0.30958 | 7.26 | 6.21 |
| Stereo power | 0.42716 | 0.59786 | 0.41374 | 0.37875 | 0.32899 | 9.59 | 8.26 |
| Balanced spectrum | **0.39161** | 0.57101 | **0.37323** | 0.40563 | **0.30302** | 6.62 | 6.08 |
| Stiffness constraint | 0.39295 | **0.57006** | 0.37597 | 0.41509 | 0.30612 | **5.92** | **5.38** |

Mono spectral error by subset, averaging both solvers unless specified.

| Refinement | Interior 56, 80 | Extremes 32, 127 | Modal | DWG | Excluding E6 |
| --- | ---: | ---: | ---: | ---: | ---: |
| Joint control | 0.36826 | 0.43221 | 0.39948 | 0.40099 | 0.37731 |
| Stereo power | 0.40682 | 0.44750 | 0.42567 | 0.42865 | 0.41416 |
| Balanced spectrum | 0.36908 | 0.41415 | 0.39050 | 0.39273 | 0.37198 |
| Stiffness constraint | 0.37036 | 0.41554 | 0.39136 | 0.39453 | 0.37781 |

Both gains over the control come from predicting the extremes. Neither
improves interpolation on average. Balanced weighting reduces mean mono
error on five of six keys, with MIDI 70 the exception. The stiffness
constraint's overall advantage disappears when MIDI 88 is excluded.
Stereo fitting improves stereo-power error in 40 of 48 predictions but
worsens mean mono error by 6.7%. Its attack brightness error gets worse
even against the stereo-power target.

## Adjacent bass keys

The [bass diagnosis](bass.md) concerns the difference between signed
brightness errors. The last two columns list the E♭2/E2 fitted coefficient
ratios and signed error differences in order of held velocity 32, 56, 80,
127. Each fold fits a single coefficient per key across training velocities.

| Refinement | E♭2 dB | E2 dB | Mean difference dB | Coefficient ratios | Difference by fold in dB |
| --- | ---: | ---: | ---: | --- | --- |
| Joint control | +16.25 | +1.32 | +14.93 | 8, 4, 4, 2 | 24.91, 16.81, 12.97, 5.04 |
| Stereo power | +16.94 | +0.94 | +16.00 | 8, 4, 8, 2 | 23.77, 16.95, 18.23, 5.06 |
| Balanced spectrum | +13.97 | +2.63 | +11.34 | 4, 2, 4, 0.5 | 20.65, 13.27, 13.49, −2.05 |
| Stiffness constraint | +9.28 | +1.83 | +7.45 | 1.19 in all folds | 8.22, 9.22, 9.35, 3.03 |

The stiffness constraint reduces the gap in every fold. Most of the
change comes from correcting E♭2, though E2 gets slightly brighter than
desired. The mean mono spectral errors on these keys rise from 0.36906
and 0.50982 to 0.37191 and 0.51156 respectively. The residual E♭2
brightness error is still substantial. Balanced weighting reverses the
sign at 127, so its mean absolute paired gap is 12.36 dB.

For a future combined test, use balanced weighting for the overall fit
and test whether the stiffness constraint still helps the bass without
hurting interpolation. Keep stereo power as a diagnostic. The small panel
and single take per layer limit conclusions about sound quality, the
recording, and the instrument's actual mechanics.

## Verification

Two full runs yielded byte-identical CSVs. All 48 controls reproduced
the recorded [joint](joint.csv) spectral, attack, sustain, stiffness and
position values and the [excitation](excitation.csv) brightness values
at saved precision. Every constrained coefficient stayed within bounds.
