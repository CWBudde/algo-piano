# Fitting the keyboard as one instrument

**Keep the tuning of well-measured keys. Use the keyboard trend to predict
gaps and estimate how loud a strike should be.** The [parameter audit](../../../docs/parameterization.md)
showed how strongly neighboring coefficients are related. This experiment
asks which trends actually improve predictions and sound.

[Meta Piano v1.0.0](https://github.com/facebookincubator/Meta-open-sound/releases/tag/meta-piano-v1.0.0)
is a CC0 upright with four recorded layers at every pitch A0–C8. Using it
avoids counting a resampled neighbor as a separate observation. I used
the original WAVs before per-strike normalization, preserving each key's
relative level. The [preparation](../../../internal/study/globalfit/study.go) converts to 48 kHz mono,
filters rumble and keeps 8 ms before the detected onset where available.

Layers 1, 3 and 4 map to velocities 32, 80 and 127. Starting at C7 the
existing fit substitutes layer 2 for layer 1 due to noise. The velocity
test therefore holds out layer 2 on **75 keys, MIDI 21–95**. Velocity 56
is a midpoint assumption. The library gives layer order and playback
zones without measured hammer speeds. These tests are exploratory. They
are not an independent blind evaluation of the final method.

## What happens when an entire pitch is missing?

I withheld each interior pitch from A0–B6 in turn, including all its
layers. This leaves 73 predictions per feature per layer. The [test](../../../internal/study/globalfit/evaluate.go)
compares the median of the remaining keys, the mean of the two neighboring
keys and a [robust keyboard curve](../../../internal/study/globalfit/curves.go). Each number is the median
absolute prediction error. These are measurements of actual recordings.
The test predicts acoustic features, not an entire missing waveform.

| Feature | Flat | Two neighbors | Global curve |
|---|---:|---:|---:|
| First 200 ms RMS, dB | 2.814 | 2.616 | 2.434 |
| Change in RMS from first to second 200 ms, dB | 1.600 | 1.066 | 0.886 |
| Spectral centroid relative to pitch, octaves | 0.831 | 0.136 | 0.108 |
| Hard minus soft centroid, octaves | 0.232 | 0.181 | 0.165 |
| Share of power above 3.5 times nominal pitch, dB | 10.548 | 2.447 | 2.332 |

The curve minimizes Huber loss plus 32 times the sum of squared second
differences with ten reweighting steps. Masked pitches have zero weight.
This lets the slope change smoothly and limits the influence of a single
outlier. Measured register boundaries can disconnect the curvature penalty.
I used the source change at C7 for level calibration. I did not assume
physical string changes at the engine's generic MIDI 40 and 70 boundaries.

## Does smoothing tuning improve a measured key?

These estimates use the DWG spatial frequency grid as the common pitch and
inharmonicity seed. Each entry gives median leave-one-out error for two
neighbors → robust curve. These are fitted seed values, distinct from the
individual loop coefficients in the audit. B is inferred from the ratio
of the second spatial frequency to twice the first.

| Instrument | Tuning, cents | log₂ B |
|---|---:|---:|
| Steinway B | 1.814 → 1.758 | 0.160 → 0.119 |
| Yamaha C5 | 1.925 → 1.258 | 0.117 → 0.244 |
| Yamaha C3 | 1.558 → 1.445 | 0.162 → 0.208 |
| Kawai Grand | 1.425 → 1.479 | 0.118 → 0.174 |
| Meta Upright | 1.300 → 1.365 | 0.069 → 0.095 |

C3 and C5 use the 30 recorded roots only. The penalty acts per observed
step, which spans three semitones on these two banks. Kawai and Steinway
can include related resampled notes, so those two results describe bank
smoothness only. The Meta tests below have no transposed derivatives.

I then changed the Meta seed, preserving relative DWG loop offsets and
moving only Modal poles close to a stretched harmonic. The shared arm
applies the entire predicted displacement. The local arm applies 10%,
limited to ±0.5 cents and ±0.05 log₂ B. Both DWG arms refresh interpolation
angles. The other coefficients stay fixed. This tests moving existing
fits toward the trend. It does not test a fresh pole search initialized
from the trend.

| Held-out mean spectral error | DWG | Modal |
|---|---:|---:|
| Existing bank | 0.25094 | 0.10276 |
| Refreshed interpolation alone | 0.25091 | — |
| Refreshed plus short-loop dispersion fallback | 0.25098 | — |
| Shared tuning and B | 0.27009 | 0.12141 |
| Limited local correction | 0.25103 | 0.10308 |

[Evaluation](../../../internal/study/globalfit/evaluate.go) matches each strike over the first 200 ms,
then averages relative linear magnitude error below 12 kHz over the first
second using 4096-sample Hann frames at 50% overlap. The denominator
has a floor of 1 in unnormalized FFT units. This differs from the longer
[capacity comparison](../capacity/README.md). Only compare rows within
one experiment.

Recomputing DWG angles from final forces improved seven withheld notes
and worsened six by more than 0.000001. The largest absolute change in
one score was 0.019. Enabling the [Kawai short-loop fallback](../../kawai-dwg/README.md)
on top of refreshed rotations improved two and worsened five. Existing
forces had been calibrated for the old dispersion. Retain the old tuning
and avoid enabling replacement dispersion indiscriminately.

## Predicting an unheard velocity

I fit three curves in log amplitude, then use monotone cubic interpolation
in velocity with linear amplitude below 32. The local model restores 75%
of the deviation of each measured key from its shared curve. This weight
was fixed for the experiment. The independent model restores 100%.
Each method maps its largest trained attack to 3000/32768 RMS. The
reference uses the loudest recorded training attack. This calibration
uses no held-out levels.

| Level target | Median absolute error, dB | 90th percentile, dB | Median after removing global offset, dB |
|---|---:|---:|---:|
| Existing fixed level | 6.145 | 14.598 | 3.407 |
| Shared | 2.996 | 8.370 | 2.344 |
| Shared + local | 1.483 | 5.124 | 1.676 |
| Independent | 1.722 | 4.421 | 1.550 |

The last column removes the median signed error on the held-out set
to isolate balance. The independent model wins that comparison and the
90th percentile. The local model wins at the fixed reference level.
**Both beat the existing level rule.** Learn the level of each key
where reliable measurements exist. Prefer the global prediction when
recordings are missing. The [triad study](../../pnc-study/hierarchy.md)
tests this distinction in actual chords, including timbre corrections.

## Playback verification

I exported the shared + local level law with the existing tuning, plus
refreshed DWG interpolation. A temporary Go overlay applies one scale at
note-on from rate-specific velocity tables. The scale comes from measuring
the engine at every velocity. The [test](../../../internal/study/globalfit/levels.go) then renders again.
All **44,704** final strikes rose monotonically at 44.1 and 48 kHz.
The largest level errors were 0.00019 dB for DWG and 0.00044 dB for Modal
or less. The smallest adjacent increase was only about 0.0006 dB, so some
velocities are effectively identical in level.

[Replaying the exported banks](../../../internal/study/globalfit/evaluate.go) improved 70 of 75 withheld
levels in each engine. MIDI 71 remained 8.62 dB off. Mean level-matched
spectral errors were 0.25091 for DWG and 0.10276 for Modal. The gain
improvement concerns dynamics. It does not establish a more accurate
individual timbre.

With the full 88-key engine loaded, a [four-note repeat test](performance_test.go.in)
at 56, 103 and 127 passed at both rates. Pedal-down tails were louder
than released tails, dampers reduced the final tail, and peaks stayed
below 0.434 without limiting. These are functional checks. No synchronized
reference pedal or release recordings were available.

The [current native and web banks](../full-range/README.md#current-calibration)
include these level targets and native DWG has a separate bass refinement.

## Reproduce

Use the working tree with the Kawai DWG extension, Go and
FFmpeg. For this historical comparison, run in a disposable
copy of the current source with the original 12-order inputs. Before
running the study, extract `git archive 7075db1 scripts/steinway-physical/full-range/banks`
into that copy. Run from its repository root.

```sh
META=/path/to/meta/wavs bash scripts/steinway-physical/globalfit/run.sh
```

[run.sh](run.sh) writes to a new directory in the home cache and prints
its path. Set `PYTHON` to choose an interpreter. The study bank field
`StudyGain` needs the [offline overlay](build.sh). The ordinary bank loader
would ignore it. No installed instruments are replaced.

## Listening comparison

The [passage](../midi.json) uses the web demo's Rachmaninoff sequence
with sustain. Four dry mono renders use the same event times and 48 kHz
rate. The [level matcher](../../../internal/study/globalfit/study.go) applies one constant gain to each
38.2-second render, preserving the balance between individual notes.
The original uses the shipped Meta profile. The study changes strike
levels and refreshes DWG phase alignment. Listen particularly to the
balance of the chord tones as the player changes touch.
