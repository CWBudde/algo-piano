# Steinway B · Can three shared modes predict later beating?

**Only on some strikes.** Three damped sinusoids often describe the
later fundamental well when their initial amplitudes and phases are
known. Estimating those values from the first 200 ms matched 15 of 33
later dips. On soft G6 even the best possible amplitudes for the fitted
frequencies and losses leave 40.5% of the later signal energy unexplained.

## What was withheld

The [physical envelope fit](beat-envelope.md) estimated different
unison tunings depending on the two dynamics used for training. Here
we bypass hammer, string and board simulation and measure the fundamental
directly. A mode means one frequency and one exponential amplitude
decay rate. These effective modes can include effects of coupling,
radiation, room acoustics and the recording chain. Assigning each
frequency to a particular wire would require more evidence.

Use the same Iowa Steinway B keys (MIDI 85 and 87–92). For each key,
rotate pp, mf and ff as the withheld strike.

1. Estimate three frequencies and decay rates jointly from the first
   second of the other two strikes. Each has its own three complex
   coefficients for amplitude and phase.
2. Freeze the frequencies and rates. Estimate only the three complex
   coefficients from the beginning of the withheld strike. The last
   input sample precedes 200 ms.
3. Forecast the rest of the first second without gain matching or
   time adjustment. Only then measure the error and the minimum
   possible residual with those same frequencies and rates.

This asks how much the beginning of a recording tells us about its
continuation. Earlier physical studies had to predict the entire
strike from velocity. Their scores and these scores answer different
questions. Each fit weights the two training strikes equally regardless
of gain. A constant gain on the withheld take scales its forecast too.

## Results across 21 strikes

| Withheld | Median prefix error | Median future error | Median residual floor | Dips matched / recorded | Predicted dips | Mean envelope error |
|---|---:|---:|---:|---:|---:|---:|
| pp | 0.156 | 1.814 | 0.406 | 7 / 14 | 11 | 4.37 dB |
| mf | 0.116 | 0.582 | 0.220 | 4 / 10 | 8 | 3.73 dB |
| ff | 0.111 | 0.771 | 0.257 | 4 / 9 | 9 | 3.95 dB |
| All | 0.118 | 0.820 | 0.257 | 15 / 33 | 28 | 4.02 dB |

**Complex signal.** The first three scores are the norm of the
complex fundamental error divided by the recorded norm over the same
interval. They are sensitive to phase. Eight future errors exceeded
one, the error of predicting silence. The residual floor projects the
actual future onto the span of the three fixed damped sinusoids.
This calculation uses the answer and never feeds back into prediction.
Squaring the floor gives the fraction of energy outside that span.

In 13 of 21 strikes the three modes could account for over 90% of
the later complex signal energy given optimal coefficients. The median
unexplained fraction was 6.6%, compared with 67.2% median error energy
using the coefficients estimated from the prefix. This gap points to a
problem estimating how strongly the modes remain excited after the
attack. A short observation may also make closely spaced components
hard to separate. A low floor alone cannot identify the cause.

**Beating.** Measure the amplitude within ±45 Hz of the middle fitted
frequency using the previous 4096-sample Hann window and 2048-sample
hop at 48 kHz. Frames 5–21 lie entirely after the cutoff, with centres
from 256 to 939 ms. Count strict interior minima and match them one to
one within one hop (42.7 ms). Of 28 predictions, 13 had no matching
dip. Eighteen recorded dips went unmatched. This includes shallow dips
and can be sensitive to noise.

For envelope error, subtract a least-squares line from each dB curve
and measure the RMS difference. The recorded curves deviate from
their own lines by 3.80 dB on average. The forecast reduced that error
on only 10 of 21 strikes. Without removing gain and decay trends, mean
amplitude error was 8.61 dB.

## What differed between E6 and G6

On E6 the three fitted frequencies each varied by at most 0.16 Hz across
the splits. All three strikes had less than 3.3% unexplained future
energy at the projection floor. Their mean envelope error was 1.40 dB.
On G6 the inferred frequencies changed substantially.

| G6 withheld | Frequencies (Hz) | Decay rates (1/s) | Minimum unexplained energy | Recorded 299–427 ms | Predicted 299–427 ms |
|---|---|---|---:|---:|---:|
| pp | 1578.31, 1580.09, 1582.16 | 1.88, 2.97, 17.20 | 40.5% | +16.26 dB | +0.20 dB |
| mf | 1575.55, 1578.32, 1579.97 | 2.38, 4.39, 7.11 | 4.8% | +5.17 dB | −1.00 dB |
| ff | 1575.44, 1578.23, 1580.03 | 3.00, 2.71, 3.34 | 8.2% | −4.75 dB | −3.19 dB |

The component near **1575.5 Hz** appeared in both fits that included pp.
When trained on mf and ff, the fit instead allocated a component to a
rapidly fading oscillation near 1582 Hz. Its amplitude falls by a
factor of e in about 58 ms. The pp forecast missed the recorded dip
at 299 ms and placed its only interior dip at 725 ms.

The [earlier direct scan](soft-g6.md) found a peak near 1575.6 Hz
in both microphones on pp. The present result leaves open whether
the other strikes also contain this component at lower relative level.
Only one take is available per dynamic. Noise, the choice of fitting
window and the three-mode limit can all affect which components the
optimizer selects.

## Decision

Keep the physical reference. On soft G6, adjusting initial excitation
alone cannot repair the full complex signal with these fitted modes.
Other keys show that shared frequencies can be useful. The [microphone comparison](g6-component.md)
checks whether the component near 1575.5 Hz persists in each channel
at mf and ff after the attack.

## Method and reproduction

The [estimator](../../internal/study/prediction/shared_poles.go)
uses the previous mono mix and onset alignment. It verifies the same
onset using only samples up to the cutoff. Demodulate at equal-tempered
pitch with a 40 ms Hann window every 5 ms. Training centres span
40–980 ms. Prefix centres span 40–180 ms, so the first 20 ms of the
attack are excluded. Future centres span 220–980 ms. The prefix and
future share no samples.

Scan ±30 Hz in 0.25 Hz steps for a training centre. Start from ordered
triples on a 1 Hz grid within ±7 Hz, with 27 combinations of initial
decay rates (1, 4 or 10 per second for each mode). For each combination
refine its best triple by coordinate search within ±10 Hz of the centre.
Require 0.25 Hz minimum spacing and decay rates between 0.1 and 20
per second. The highest mode on MIDI 90 with pp withheld reached
the upper decay bound. These search settings are modelling choices.
Grid precision does not establish measurement accuracy.

At each step solve complex least squares separately per strike, then
minimize mean squared relative residual over the two training strikes.
Correct for the Hann window response when reconstructing the sinusoidal
waveform. The [synthetic test](../../internal/study/prediction/shared_poles_test.go)
checks recovery with a 200-fold gain change, distinct initial phases
and a higher partial. It also checks that reversing the sign of the
future leaves the prediction unchanged.

From the repository root, with the original 21 AIFF files available,

```sh
work=$(mktemp -d)
study=internal/study/prediction
go run ./$study -shared-poles -steinway "$IOWA_DIR" > "$work/frames.csv"
python3 -B "$study/shared_poles_summary.py" "$work/frames.csv" > "$work/results.csv"
```

The [summary script](../../internal/study/prediction/shared_poles_summary.py)
checks all 357 evaluation frames and verifies recorded ripple and
299–427 ms change against the previous study within 0.02 dB, allowing
for differences in band centre.

[Per-strike fits and scores](../../internal/study/prediction/shared-poles.csv) ·
[Frame measurements](../../internal/study/prediction/shared-poles-frames.csv)
