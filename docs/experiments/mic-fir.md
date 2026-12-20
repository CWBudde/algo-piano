# Steinway B · Can a short stereo convolution explain the recording path?

**A shared 10 ms filter pair reduced stereo error by 20.0% on keys and
dynamics withheld from the filter. Mono error rose 0.94%.** The soft
G6 prediction still faded when the recording swelled. Keep the physical
reference and the bypass. The filters are useful for studying stereo
presentation, with little evidence that they repair the piano's decay.

## What was frozen

Reproduce the [bounded calibration](beat-envelope.md) on the seven Iowa
treble keys (MIDI 85 and 87–92). Withhold one entire dynamic across the
keyboard. The other two supply the hammer, string, bridge and board
calibration for that fold. Generate all three velocities with that
one mechanical configuration per key and a common board, using both
physical solvers. Cache the resulting mono signals in memory. All
filter lengths and bypass use those same signals. No test recording
supplies a strike prefix, envelope or playback parameter.

The [Iowa preparation](../../internal/study/prediction/steinway.md)
and mono checksum match the earlier runs. For direct comparison use
the same two high-pass stages and onset alignment throughout, including
the stereo targets. The [microphone inspection](g6-component.md) found
some sensitivity to this preprocessing at low levels. All 42 bypass
predictions reproduce the prior mono, attack, sustain, channel power,
power sustain, fundamental envelope and swell measurements within
0.00001.

## Two tests of the recording filters

1. **Velocity** trains a single left and right pair on seven keys at
   the two available dynamics, shared by Modal and DWG. Score the
   third dynamic. Rotate pp, mf and ff.
2. **Key and velocity** also remove every strike of the scored key
   from the filter fit. Six other keys at two dynamics remain. Repeat
   for each scored key. This checks transfer to a calibrated key.
   The underlying mechanical fit still saw its other two dynamics,
   which also contributed to the shared board and stiffness scale.

Each row below averages 42 predictions for the same 21 recordings.
Wins compare the two solvers' mean stereo error per recording against
bypass. Lower error is better. The source is one take per dynamic.
Folds overlap and the seven keys cover less than an octave.

| FIR length | Velocity stereo | Wins | Key and velocity stereo | Wins | Key and velocity mono | Key and velocity power | Envelope RMSE (dB) |
|---|---:|---:|---:|---:|---:|---:|---:|
| Bypass | 0.8322 | — | 0.8322 | — | 0.5471 | 0.4749 | 4.306 |
| 2 ms | 0.5789 | 19 | 0.6828 | 12 | 0.5557 | 0.4787 | 4.307 |
| 5 ms | 0.5423 | 21 | 0.7149 | 12 | 0.5548 | 0.4747 | 4.306 |
| 10 ms | 0.5056 | 21 | 0.6659 | 18 | 0.5523 | 0.4738 | 4.295 |
| 20 ms | 0.5030 | 21 | 0.6696 | 17 | 0.5521 | 0.4791 | 4.304 |

The last column uses the key and velocity split. The stereo metric
retains relative phase and channel balance. Mono measures the sum and
power combines channel magnitudes without cancellation. Each metric
has its own normalization. Compare changes within each column.

At 10 ms the stereo gain fell from 39.2% to 20.0% when we removed
the target key. Both solvers improved on average. All three regressions
against bypass on the stricter split occurred on E6 (MIDI 88).
Dropping any single key from the reported average leaves a 15.2–24.4%
improvement. Power error fell just 0.23% and the detrended envelope
improved by 0.011 dB. The stereo improvement does not imply a comparable
improvement in timbre or listening preference.

The 20 ms training cost was lowest, but the extra length lost a little
ground on unseen keys. The small gap gives no firm ranking of 10 and
20 ms beyond this panel. The choice of 10 ms is exploratory.

## G6 still has the wrong motion

The table shows the change in fundamental amplitude from 299 to 427 ms,
in dB, averaged across solvers for predictions. No G6 strike trained
these filters. The last column combines microphone powers before
measuring the soft swell.

| Signal | pp mono | mf mono | ff mono | pp power |
|---|---:|---:|---:|---:|
| Recording | +16.26 | +5.17 | −4.75 | +15.63 |
| Bypass | −9.72 | +2.93 | +3.79 | −9.72 |
| 2 ms | −9.76 | +2.91 | +3.78 | −9.71 |
| 5 ms | −9.81 | +2.87 | +3.68 | −9.66 |
| 10 ms | −9.86 | +2.95 | +3.66 | −9.61 |
| 20 ms | −9.74 | +2.89 | +3.69 | −9.65 |

On soft G6 the 10 ms filter reduced stereo error from 1.081 to 0.756,
yet the mono swell missed by 26.1 dB. Even allowing the other G6
dynamics into calibration gave −9.69 dB. These filters changed the
stereo relationship while leaving the missing recovery unexplained.
For a decaying sinusoid already in progress, a short fixed convolution
changes amplitude and phase after its initial transient. It preserves
the decay rate and frequency. It can reshape interference among existing
components. A single mono input also forces both microphones to hear
filtered versions of the same mixture of vibrating sources.

## Fitting and scoring

- Use two real causal FIRs of 96, 240, 480 or 960 taps at 48 kHz.
  Start both with a unit impulse at sample 48. This gives either channel
  room to arrive earlier. Remove this common 1 ms delay when scoring.
  Absolute microphone distance is unknown.
- Use 22 Hann frames of 4096 samples with a 2048-sample hop over the
  first second. For the stereo fit and score retain bins above DC and
  below 12 kHz. Normalize each stereo take to total squared magnitude
  two across the whole spectrogram, and the mono simulation to one.
  This preserves left/right balance under an unknown recording gain.
- Approximate the predicted stereo spectrum by multiplying the mono
  magnitude by the two complex FIR responses. For each frame and bin
  choose the common phase rotation of the reference that minimizes
  squared complex error. This discards absolute phase while retaining
  the phase difference between channels. Alternate ten times between
  updating these rotations and solving the real least-squares equations
  for both FIRs. No phase rotations are used in synthesis.
- Penalize deviations from the initial impulse. Use half the diagonal
  of the unregularized Gram matrix times `1 + (lag / 5 ms)²` per
  tap, with lag relative to sample 48. The settings are fixed for
  every length and split. The CSV training proxy reports RMS residual
  without the penalty. It uses the within-frame approximation.
- For held predictions use zero-padded linear convolution on the
  waveform. Recompute the normalized stereo spectra. For the two
  channel vectors at each bin, sum the absolute values of their
  complex inner products over frames and frequencies. Stereo error
  is the square root of two minus this sum. Equivalently it is the
  relative residual norm after optimal common phase rotation.
- Mono and power use the existing mean relative frame errors after
  matching RMS over the first 200 ms. Attack covers the first two
  frames and sustain covers frames 5–21, indexed from zero.
  [Envelope RMSE](beat-envelope.md) uses the detrended fundamental
  in frames 2–21. None of these scores recovers absolute hammer speed
  or original recording gain.

This estimates a residual transfer after an already fitted soundboard.
The filters may absorb systematic modelling errors, room reflections
and preprocessing together with microphone response. Their individual
contributions cannot be identified here. No joint optimization,
listening test or change to a shipping voice was made.

The [two-output follow-up](mic-radiation.md) tests whether adding
differential bridge motion helps the microphones hear different
mixtures of the vibrating wires.

## Reproduction

Use the original Iowa AIFFs. For the split cache add the central
directory after the AIFF directory as described in the Iowa preparation.

```sh
work=$(mktemp -d)
study=internal/study/prediction
go run ./$study -mic-fir -steinway "$IOWA_DIR" > "$work/scores.csv"
go run ./cmd/studies prediction mic-fir-summary "$work/scores.csv"
go test ./$study/... -run '^TestMic'
```

[Calibration and evaluation](../../internal/study/prediction/mic_fir.go) ·
[FIR estimator](../../internal/study/prediction/mic_filter.go) ·
[Synthetic checks](../../internal/study/prediction/mic_filter_test.go) ·
[All scores](../../internal/study/prediction/mic-fir.csv) ·
[Verification and summary](../../internal/study/prediction/summary/mic.go).
