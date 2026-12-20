# Steinway B · Fitting the full modulation envelope

The [dominant beat study](beat-profile.md) improved rate estimates but
missed the second dip of soft G6. Can the same physical parameters
predict the whole pattern if the fit sees every dip in the training
strikes?

## What changes

Use the same seven keys (MIDI 85 and 87–92) and rotate pp, mf and ff
as the withheld dynamic across the keyboard. For each key and fold,
start three bounded searches from the same calibrated unison. All three
can change wire pitches, bridge strength and the two outer wires'
participation. Freeze the hammer, board and damping for this step.
All wire clearances are zero. The hammer still strikes at the requested
speed. Each search fits one set of parameters to both training strikes
and both solvers.

| Search | Added to the first-second mono and channel-power spectral error |
|---|---|
| `bounded` | Nothing |
| `beats` | Errors in dominant modulation rate, depth and phase |
| `envelope` | RMS difference between the two detrended fundamental envelopes |

The [envelope calculation](../../internal/study/prediction/beat_profile.go)
uses the same 20 frames as the beat descriptors. Measure mono band
amplitude within ±45 Hz of the fitted fundamental, convert to dB and
subtract each curve's least-squares line. Compare frames at their
original times, from 128 to 939 ms. This removes constant gain and steady
exponential decay from the added score. It cannot recover original
loudness if a take was normalized. The spectral score still sees decay.

I chose a linear penalty of 0.0125 per dB of RMS difference, capped at
12 dB to give the same maximum contribution (0.15) as the three beat
descriptors together. The cap applies to each training prediction.
Report uncapped errors on withheld recordings. Only the calibration
uses these envelopes. The [simulator](../../internal/study/prediction/physical/beat_profile.go)
generates each prediction from the fitted physical parameters.

## Held-out results

Each row averages 21 recordings with two paired solver predictions per
recording. Lower is better. Sustain covers frames 5–21. The last column
compares each of the first two strict local minima in the original
fundamental band through 1.4 seconds, in order, wherever present.

| Fit | Envelope RMSE (dB) | Mono sustain | Channel power sustain | Beat rate MAE (Hz) | Depth MAE (dB) | Dip MAE (ms) |
|---|---:|---:|---:|---:|---:|---:|
| Spectra | 4.306 | 0.5440 | 0.4714 | 0.702 | 1.132 | 93.2 |
| Spectra + dominant beat | 4.289 | 0.5350 | 0.4701 | 0.583 | 1.198 | 92.1 |
| Spectra + envelope | 4.166 | 0.5389 | 0.4676 | 0.690 | 1.163 | 94.9 |

All three methods matched 76 of 84 dip positions. Both solvers missed
both dips on MIDI 87 at pp and ff. Differences between mean timing
errors are small relative to the 42.7 ms hop. There is no evidence
here that matching the whole envelope fixes dip timing.

| Withheld | Spectra (dB) | + dominant beat (dB) | + envelope (dB) |
|---|---:|---:|---:|
| pp | 5.031 | 4.958 | 4.865 |
| mf | 3.818 | 3.763 | 3.668 |
| ff | 4.068 | 4.145 | 3.964 |

The training envelope penalty fell 4.8% from 0.04463 to 0.04247
relative to spectra alone. Held-out envelope RMSE fell **3.25%**.
Each of the seven keys improved on average. Averaging the two solvers
per take, 12 strikes improved, five tied and four worsened. The median
reduction was 0.049 dB. Removing any one key leaves a 2.36–3.79%
reduction in mean error. The folds share training recordings, and the
same small panel has informed previous experiments.

Compared with the dominant beat fit, envelope RMSE fell 2.86%, with
ten wins, three ties and eight losses. The dominant beat fit still
predicts rate and mono sustain better. The envelope fit reduced mono
and channel-power sustain errors by less than 1% relative to spectra
alone. These are measurements of prediction error, with no listening
test of audibility.

## Why soft G6 remains difficult

| G6, change from 299 to 427 ms | Recording | Envelope Modal | Envelope DWG | Fitted outer span | Bridge strength |
|---|---:|---:|---:|---:|---:|
| pp withheld | +16.26 dB | −9.31 dB | −9.42 dB | 3.55 cents | 0 |
| mf withheld | +5.17 dB | +3.25 dB | +3.20 dB | 1.80 cents | 4 |
| ff withheld | −4.75 dB | +4.35 dB | +4.40 dB | 4.85 cents | 0 |

For pp, the new objective moved the middle wire by just 0.05 cents
relative to the spectral fit. The outer wires and bridge stayed put.
Both solvers again placed the first two dips at 213 and 469 ms,
against 128 and 299 ms recorded. Envelope RMSE rose from 7.434 to
7.471 dB on that strike. Improvements at mf and ff explain the
lower mean G6 error. Even at ff, the local change has the wrong sign.

The estimated outer span varies by a factor of 2.7 depending on the
withheld strike. Bridge strength switches between the limits of the
search. These are alternative estimates for the same key. This casts
doubt on how well the calibration separates tuning from excitation
and coupling. The [earlier clearance fit](g6-contact.md) came closer
on the soft recovery, though it too hit a search limit.

## Decision and reproduction

Keep the bounded spectral reference. Retain the full envelope as a
diagnostic. The [shared-mode study](shared-poles.md) estimates
three frequencies and decay rates from the recordings and tests whether
the first 200 ms of a withheld strike predict its later beating.

All 6,615 recording and control frames matched the prior study at
saved precision. The summary verifies the previous scores and zero
clearances. From the repository root, append the central cache directory
after the AIFF directory if needed.

```sh
work=$(mktemp -d)
study=internal/study/prediction
go run ./$study -beat-envelope -steinway "$IOWA_DIR" > "$work/frames.csv" 2> "$work/settings"
go run ./cmd/studies prediction treble-summary "$work/frames.csv" "$work/settings" > "$work/results.csv"
go run ./cmd/studies prediction beat-profile-summary "$work/results.csv" "$work/settings" > "$work/summary.csv"
```

[Per-velocity scores](../../internal/study/prediction/beat-envelope-summary.csv) ·
[Individual predictions](../../internal/study/prediction/beat-envelope.csv) ·
[Settings and beat measurements](../../internal/study/prediction/beat-envelope.log.txt).
