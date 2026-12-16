# What can six pitches reveal about resonance?

The clearest shared MX100A feature is a rapid drop in recorded level.
The key release times are unknown. Fitting this drop as intrinsic string
damping could shorten every held note. It also makes the 0–200 ms
spectrum sensitive to how long the note sounded. A frequency correction
learned on the six pitches gave little evidence for a transferable
soundboard response.

## Check the recording envelope first

I measured broadband RMS in 50 ms windows relative to 50–100 ms, using
the [study alignment](../prepare.py) including 8 ms of lead-in. All 42
Disk2 solos crossed 15 dB of loss by the 300–350 ms window. Median
start time of the first qualifying window was 175 ms (range 100–300).
Per-pitch medians in A3, C4, E4, A4, C5, E5 order were 250, 250, 150,
100, 200 and 150 ms. This threshold describes the signal only. It
cannot distinguish damper action, recording conditions and free decay.

| Median loss in dB | 100–150 ms | 150–200 | 200–250 | 250–300 | 300–350 |
|---|---:|---:|---:|---:|---:|
| All 42 before high-pass filtering | 8.17 | 15.82 | 20.74 | 23.72 | 28.19 |
| 18 filtered anchors | 8.38 | 15.56 | 21.14 | 24.00 | 28.96 |
| 24 filtered intermediate velocities | 8.13 | 16.45 | 21.74 | 24.33 | 29.32 |

The unfiltered inputs were already resampled to 48 kHz. Filtered anchor
losses through 350 ms agreed with the prepared PCM within 0.1 dB.
Only the 18 anchor strikes enter the harmonic analysis below.

## Does a shared curve in Hz predict other pitches?

Each cell holds a harmonic band's level relative to total early energy
below 12 kHz and its loss from 0–200 ms to 200–400 and 600–800 ms.
I used Hann windows, orders 1–12 up to 7 kHz and boundaries halfway
between equal-tempered harmonics. These bins pool unisons and can miss
stretched partials, especially in the bass. The energy floor is −60 dB
relative to early total, and level scores saturate at −40 dB.
Loss scores include only target bands initially above −25 dB. Late
losses can be limited by noise or the floor. These are envelope
measurements. They cannot establish pole lifetimes.

The [earlier validation](README.md) fixes the donor and 380 held-out
keys across five pianos. Here the donor is its recording, and the
ensemble is the cellwise median of the four other recordings. For
each feature and layer, use six observed keys to estimate either a
median target-minus-reference offset or a smooth residual against log
frequency. The latter uses Gaussian weights with standard deviation
0.33 octave and two extra observations at zero residual. The combined
test subtracts the median before smoothing and adds it back afterwards.
Fit offsets and curves only on observed bands above the corresponding
level threshold. No withheld target level enters a prediction.

| Mean absolute error in dB | Early level | Loss at +200 ms | Loss at +600 ms |
|---|---:|---:|---:|
| Donor | 5.734 | 2.994 | 5.481 |
| Donor with offset | 5.834 | 3.297 | 5.701 |
| Donor with curve | 5.803 | 3.144 | 5.692 |
| Donor with both | 5.857 | 3.325 | 5.810 |
| Ensemble | 5.028 | 2.350 | 4.379 |
| Ensemble with offset | 5.282 | 2.608 | 4.561 |
| Ensemble with curve | 4.961 | 2.510 | 4.516 |
| Ensemble with both | 5.066 | 2.669 | 4.622 |

Pooling all 9,903 level and 5,655 loss cells gives more weight to
low notes. Cells share recordings and transposed siblings. The
ensemble curve reduced early error by 0.067 dB overall, improving
three of five pianos. Its 600 ms loss error fell from 5.538 to 5.409
dB in MIDI 48–83 but rose from 3.471 to 3.716 below and from 6.482
to 6.782 above. These comparisons concern predicted features alone.
They do not measure rendered sound or continuity at key boundaries.

## Hide one MX100A key at a time

All three layers of one pitch are held out together. The references
are Meta and the five-piano median. Across 210 level and 92 loss cells,
the common offset captures much of the unusually short envelope.

| Mean absolute error in dB | Early level | Loss at +200 ms | Loss at +600 ms |
|---|---:|---:|---:|
| Meta | 5.285 | 22.348 | 26.569 |
| Meta with offset | 6.253 | 7.782 | 6.776 |
| Ensemble | 4.439 | 23.023 | 26.348 |
| Ensemble with offset | 5.156 | 7.294 | 5.569 |
| Ensemble with curve | 4.853 | 8.563 | 8.967 |
| Ensemble with both | 5.330 | 6.600 | 5.436 |

Adding the curve to the offset helps loss slightly here and hurts
early level. Only six middle-register folds support this result.
Hammer excitation, string response, bridge and board transfer, room
and microphone all contribute to each measured level. Shared spectral
features alone cannot isolate the board. No measured fundamental
below 220 Hz constrains a bass correction. To identify sustained
decay independently of articulation would require known hold and
release times with enough audible signal before release.

## Reproduce

Run from this directory with NumPy and SciPy. Use the
[prepared libraries](README.md) and [Disk2 archive inputs](../README.md).
OUTER contains Steinway I/src and Salamander S/src. The next two
arguments contain the corresponding middle keys. C3, KAWAI and META
each contain all 88 prepared keys. DISK2 contains extracted NPZs and
I/src. The script reads inputs and prints measurements only.

```bash
PYTHONDONTWRITEBYTECODE=1 OPENBLAS_NUM_THREADS=1 python3 resonance_study.py \
  "$OUTER" "$STEINWAY_MIDDLE" "$C5_MIDDLE" "$C3" "$KAWAI" "$META" "$DISK2/I/src"
```
