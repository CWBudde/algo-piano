# Steinway B and Meta Upright under the same three-layer test

## Recordings and split

The [Iowa Steinway B source](../../../scripts/steinway-physical/full-range/README.md#recording-preparation)
has pp, mf and ff. Use the existing nominal mapping to 32, 80 and 127.
The Meta control uses layers 1, 3 and 4. Neither dataset gives measured
hammer speeds. A label match cannot ensure equal force, loudness or touch.

Both runs use 81 independently recorded keys from B0 through B7, leaving
MIDI 36, 59, 69 and 86 reserved. A0, B♭0 and C8 lack complete independent
Iowa layers after the established upper mf pitch correction. Exclude them
from both scales. No transposition, layer substitution or synthetic takes.
The 243 Iowa files had distinct first three seconds of stereo PCM. A peak
search near the fundamentals of the six bass recordings found approximately
77.4 Hz for E♭2 and 82.7–82.8 Hz for E2 at all three dynamics.

The [reader](steinway.go) applies the existing octave-dependent double
high-pass, resamples to 48 kHz, sums channels divided by √2 and keeps up
to 8 ms before the detected onset. The low B0 ff recording uses a longer
onset search. The prepared Iowa mono array, including zero-filled excluded
rows, has SHA-256
`be4c87491ebe2de279a0c116a897d32ac142698ad65f8f029b3738f9124ca8ae`
as little-endian float64. The Meta run uses the [pinned input](README.md).

Withhold one layer everywhere and calibrate using the other two. The
stiffness trend uses 81 keys and the shared board uses the same six
pilot keys as the [upright study](spatial.md). Each calibration predicts
the held strike with physical Modal and DWG. Only 80 tests interpolation.
The two solvers share the same 18 reference strikes per instrument.
Four conditions give 144 scores per instrument. This matched Meta control
differs from the original four-layer study in training count and scale keys.

Keep the [combined calibration](combined.md) and [spatial experiment](spatial.md)
unchanged apart from the input split. Fit each instrument independently.
The geometry grid remains hypothetical for both instruments. Training
selects a common geometry per fold. Neither model uses a moderator here.

## Reproduction

Use FFmpeg and the untransposed stereo AIFFs named Piano.pp.Eb2.aiff etc.
For the split project cache, supply the optional central directory after
the AIFF directory. It contains I60-0.aiff etc. for MIDI 60–83 and the
octave subdirectory for 48–59, numbered from layer 0. For a single
directory of original Iowa files omit that argument.

```sh
go run ./internal/study/prediction -steinway "$IOWA_DIR" > "$work/grand.csv" 2> "$work/grand.log"
go run ./internal/study/prediction -matched-meta "$META_WAV_DIR" "$work/raw.npy" > "$work/meta.csv" 2> "$work/meta.log"
```

[Steinway scores](steinway.csv) · [Matched upright scores](matched-meta.csv) ·
[Source measurements and fitted settings](steinway.log.txt)

## Bass contrast

Contrast is E♭2 minus E2 in dB of attack energy share from 2–12 kHz
relative to all energy below 12 kHz. Positive means a brighter E♭2.
Predictions average Modal and DWG in dB. The stereo reference sums
channel powers before forming the ratio.

| Instrument | Assigned velocity | Recorded mono | Recorded stereo power | Combined prediction | With local feedback |
| --- | ---: | ---: | ---: | ---: | ---: |
| Steinway | 32 | +0.76 | +0.68 | +4.83 | +3.64 |
| Steinway | 80 | +5.76 | +5.31 | +3.56 | +3.60 |
| Steinway | 127 | −0.71 | −0.94 | +1.60 | +0.81 |
| Upright | 32 | −6.04 | −3.86 | +0.65 | −0.01 |
| Upright | 80 | −7.73 | −5.45 | +3.20 | +2.82 |
| Upright | 127 | −0.03 | +1.33 | +1.84 | +1.21 |

The recorded contrast reverses at the middle layer even when channel
powers are added. The combined model predicts a similar positive contrast
on both instruments. At 80 it overpredicts Steinway brightness by 7.37 dB
on E♭2 and 9.57 dB on E2, so the small relative error hides substantial
absolute errors. On the upright these errors are +13.03 and +2.10 dB.
The upright's particularly dark E♭2 is absent from this Steinway sample
set. One recording per cell cannot distinguish instrument construction,
voicing, playing force, damping, microphone placement and room acoustics.

## Soundboard results

Lower is better. The final column averages absolute differences between
the two notes' signed mono brightness errors, paired by solver and velocity.

| Instrument | Fit | Spectrum | At 80 | Stereo spectrum | Brightness MAE (dB) | Bass gap error (dB) |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| Steinway | Combined | 0.53220 | 0.49757 | 0.50433 | 7.18 | 2.86 |
| Steinway | Uniform modes | 0.52693 | 0.49455 | 0.50199 | 7.39 | 2.57 |
| Steinway | Spatial radiation | 0.52820 | 0.49375 | 0.50354 | 7.50 | 2.18 |
| Steinway | Spatial with feedback | 0.52819 | 0.49375 | 0.50347 | 7.50 | 2.19 |
| Upright | Combined | 0.41072 | 0.37552 | 0.41601 | 7.28 | 6.50 |
| Upright | Uniform modes | 0.41180 | 0.37543 | 0.41731 | 7.77 | 6.21 |
| Upright | Spatial radiation | 0.41188 | 0.37405 | 0.41775 | 8.08 | 5.93 |
| Upright | Spatial with feedback | 0.41180 | 0.37401 | 0.41761 | 8.08 | 5.94 |

Uniform modes reduced Steinway spectral error by 0.99%, mainly on ff.
Position dependence improved the bass contrast metric but gave up some
overall accuracy relative to uniform modes. The smallest allowed nonzero
feedback was selected in all six calibrations. Its incremental effect on
mean spectrum was below 0.0001 on each instrument. Keep the combined
fit as the common reference. This comparison gives little evidence for
adding the current spatial layout to the general model.

## Where the grand fit struggles

With the combined fit, mean attack error was lower on the Steinway
(0.43280 against 0.58027), while sustain error was higher (0.53867 against
0.39541). Steinway E6 had the lowest attack error of its six keys at
0.21411 and the largest sustain error at 0.8354. Removing B♭4 and E6
reduces the between-instrument spectral error difference from 0.12148
to 0.03712. A focused check of treble decay and recorded noise floors
would help distinguish string loss and unison behavior from limitations
of the relative frame metric.

## Verification

The 243 Iowa inputs had distinct PCM prefixes. Both runs yielded 36
finite predictions per condition and identical fitted stiffness, trend
and strike position across the four conditions for each held strike.
Reconstructed brightness agreed between mono and stereo scoring to within
0.00002 dB after rounding. Tests cover layer alignment, exclusions, source
filenames, mechanical feedback and the existing four-layer split.
