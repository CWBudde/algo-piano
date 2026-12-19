# Steinway B · What produces the two D7 peaks?

**The leading explanation is a group of coupled resonances involving
the strings and bridge.** The [two prominent peaks](contact-mechanisms.md#what-is-actually-in-d7)
hide a more complex decay. Six components in three close pairs recur
when other keys are struck. The microphones receive different mixtures.
Three strings vibrating in two directions each could produce that
pattern. The recordings cannot assign any one pair to a specific wire
or separate string, soundboard and room motion.

## How much can three frequencies explain?

Take a single stereo D7 recording. Allow each microphone its own
amplitude and phase for every damped sinusoid. Even the best possible
three fixed frequencies and decay rates must leave more error than a
six-component fit actually achieves. These numbers measure relative
RMS error in the complex fundamental band, including phase.

| D7 | Lower bound for any three components | Measured six-component fit |
|---|---:|---:|
| pp | 14.31% | 7.42% |
| mf | 17.55% | 9.68% |
| ff | 13.98% | 9.61% |

This is a description of the same recording used for fitting.
It rules out a simple explanation using up to three stationary
damped tones at this accuracy. It neither proves six physical modes
nor excludes time-varying pitch or damping. The reference
[board](../../internal/study/prediction/physical/board3.go)
has no explicit resonance above 1,589 Hz. Its direct path can pass
higher frequencies. Constraining the wires while leaving out other
resonances could make the fitted detuning absorb unrelated motion.

## When another key is struck

Estimate the frequencies and decay rates **without any D7 strike**
from mf and ff recordings of B6, C7, D♭7, E♭7, E7 and F7. The
2,351–2,399 Hz band in the first 400 ms is 21.5–61.5 dB above the
same band 2.5 seconds after onset in those twelve recordings. Its
highest bin lies 25.6–51.7 dB below the strongest bin between 1.2
and 3.4 kHz. The answer survives the change from striking D7 to
striking another key, where the components are much weaker.

| Pair | Other keys, Hz | Independent fit to all D7 strikes, Hz | Right minus left level on other keys, dB |
|---|---|---|---|
| Lower | 2,366.98 / 2,368.30 | 2,366.09 / 2,368.28 | −2.2 / −7.0 |
| Middle | 2,374.69 / 2,377.09 | 2,374.41 / 2,376.56 | +1.9 / +11.1 |
| Upper | 2,389.68 / 2,393.65 | 2,389.31 / 2,392.71 | +11.3 / +6.4 |

Fits to each D7 dynamic separately also show the three groups.
Changing the analysis span from 64 to 48 or 80 samples moves each
estimate from the other keys by less than 0.20 Hz. The digits help
compare fits. They do not establish measurement accuracy.

A control tests whether any nearby band has the same behavior.
Remove one neighboring key entirely, estimate six components from
the other five keys, then fit only gains and phases to the omitted ff
recording. Median relative error across the six omissions is **31.9%**
around 2,375 Hz, **52.1%** around 2,310 Hz and **41.4%** around
2,445 Hz. The latter two windows lie between nominal fundamentals.
The central components also decay more slowly as a group. Different
signal levels and overlapping filter skirts limit this comparison.

A D7 string group vibrating sympathetically can respond to other
keys through the bridge. A local soundboard resonance could also
appear across keys. [Ege and Boutillon](https://arxiv.org/abs/1210.5109)
describe how ribs can localize treble motion on a piano soundboard.
Their measurements concern an upright. We have no isolated soundboard
response for this Steinway.

## Are the pairs two directions of vibration?

[Weinreich's single-string measurements](https://www.speech.kth.se/music/5_lectures/weinreic/motion.html)
show how two vibration directions can produce different decay rates
and radiation patterns. [His coupling experiments](https://www.speech.kth.se/music/5_lectures/weinreic/strings.html)
also show how bridge motion links strings. These mechanisms can coexist.

Three checks probe the interpretation.

- **Spacing.** The paired frequencies from the other keys differ by
  1.32, 2.40 and 3.96 Hz. Imposing one common separation in cents,
  as in the pitch assumption of the [two-axis study](g6-axis.md),
  gives whole-window D7 errors of 14.8%, 20.5% and 25.6% at pp, mf
  and ff, compared with 14.0%, 18.7% and 25.2% with free spacing.
  This checks frequency geometry only. Decay rates remain free and
  the test does not solve the coupled equations.
- **Radiation.** Estimate a single complex right/left ratio from the
  other keys and apply it to all six components. On D7, fitting one
  complex amplitude per component leaves errors of 44.5%, 54.3% and
  52.3%. Giving each component its own ratio learned from those same
  neighbors reduces the errors to 23.8%, 27.2% and 32.7%. A
  frequency-dependent room or microphone response could contribute.
- **Second partial.** The geometric centres of the three pairs can
  be mapped to the three strongest mf peaks from 4,720 to 4,900 Hz
  by one frequency ratio of 2.02554. The largest mismatch is 0.95 Hz.
  This corresponds to an inharmonicity coefficient of 0.00864 under
  the [string law](../../internal/study/prediction/physical/fit.go).
  This pattern was noticed in mf before fitting. With the ratio fixed,
  two of three predicted frequencies lie within 2.5 Hz of a top-three
  pp peak and none does at ff. The pp peaks are only 2.9–7.4 dB above
  the largest late peak in this band. There is no reliable match
  across dynamics.

## Can the six components predict the decay?

Freeze frequencies and damping learned from other keys. Fit D7
amplitudes and phases separately per microphone, either to the whole
window or just its beginning. Forecast the later signal from the
beginning without further gain or phase adjustment.

| D7 | Three, whole window | Six, whole window | Three, forecast | Six, forecast | Six, best fit to later signal |
|---|---:|---:|---:|---:|---:|
| pp | 0.396 | 0.140 | 1.157 | 0.799 | 0.210 |
| mf | 0.466 | 0.187 | 1.389 | 0.791 | 0.193 |
| ff | 0.415 | 0.252 | 1.521 | 1.293 | 0.183 |

Only the forecast columns withhold the later signal. An error of 1
equals predicting silence. At ff the six-component forecast exceeds
that threshold even though fitting the same components to the later
signal gives a small residual. The early amplitudes and phases do
not transfer reliably. Slight errors in frequency, damping and timing
can accumulate through the decay. These measurements do not identify
which error dominates.

**Keep the physical reference.** No fitted modes, gains, phase values
or samples from this analysis enter playback. A useful next test would
drive an unstruck D7 group from a neighboring key through a passive
bridge and compare the resulting frequencies, decay and stereo
response with these measurements. That would test the source of the
coupling without copying the measured resonances into the instrument.

## Method and reproduction

Use the existing high-pass onset detector and 8 ms pre-roll, then
measure the unfiltered stereo AIFFs at 48 kHz. Sum channel powers
for 400 ms Hann spectra on a 0.1 Hz grid. Compare levels only within
each take. All 15 file hashes and crop offsets are in the results.

Demodulate around each test centre with a 5,761-tap Blackman-windowed
sinc low-pass filter, 45 Hz cutoff, sampled every 5 ms. Analyze centres
from 100 to 895 ms. The forecast fits centres through 395 ms and
scores centres from 520 ms. The ±60 ms filter footprints are disjoint.
Onset alignment is given from the original study. Each training strike
has unit norm across both channels.

Estimate shared damped exponentials with ESPRIT using overlapping
64-sample delay vectors. Least squares determines complex amplitudes.
The leading right singular vector of the two-channel amplitudes
estimates the stereo ratio up to a common complex scale. The full
order sweep covers one to ten components. Six gives a large drop
in whole-window residual from five. Additional components sometimes
reduce it further. The order and grouping are exploratory.

For the lower bound, a sum of three complex exponentials has delay
matrix rank at most three. The norm of the remaining singular values
bounds the matrix error from below. Each input error occurs at most
64 times in the matrix. Divide the singular-value tail norm by eight
and by the signal norm for the stated relative error bound. This
argument applies to the measured complex band, including noise.

Run from the repository root with NumPy and FFmpeg. Use the directory
containing the original treble AIFFs. The tests cover known stereo
modes, gain invariance, the rank bound and separation of forecast data.

```sh
cd internal/study/prediction
python3 -B -m unittest -v test_d7_modes
OPENBLAS_NUM_THREADS=1 python3 -B d7_modes.py --iowa "$IOWA_DIR"
```

[Analysis](../../internal/study/prediction/d7_modes.py) ·
[Tests](../../internal/study/prediction/test_d7_modes.py) ·
[Measurements](../../internal/study/prediction/d7-modes.json)
