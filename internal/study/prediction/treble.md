# Steinway B treble decay diagnosis

## Main finding

The largest E6 error is a mistimed dip and recovery of the fundamental.
The stereo sum makes the soft dip deeper, and frame-relative scoring makes
that dip unusually influential. A single smooth exponential cannot reproduce
a recovery. The data support investigating unison motion and pickup phase
together. They cannot establish the exact tuning of individual strings.

This is a diagnostic of the [combined Steinway fit](steinway.md). Refit
the original six-key panel on all three splits. Inspect held C4, B♭4 and
E6 only after fitting. Apply each [intervention](physical/treble.go) to a
copy with no reoptimization. All scores below average Modal and DWG.
The two solvers share three reference recordings per key.

## When E6 loses and regains energy

First two local minima of the fundamental band, in milliseconds from
the aligned clip start. Times are centers of 85.3 ms Hann windows sampled
every 42.7 ms. Depth is relative to the first frame of the same signal.

| Strike | Mono minima | Model minima | First mono dip | First model dip | First stereo-power minimum |
| --- | ---: | ---: | ---: | ---: | ---: |
| pp | 256, 725 | 469, 939 | −36.0 dB | −23.6 dB | 299 ms |
| mf | 299, 811 | 469, 939 | −29.9 dB | −24.4 dB | 299 ms |
| ff | 256, 768 | 256, 512 | −29.2 dB | −28.7 dB | 299 ms |

The left channel dips near 299 ms on all three strikes. Combined channel
power retains a dip and a recovery. At pp the first dip in channel power
is about 20 dB below its first frame, compared with 36 dB down in mono.
The deepest sustained attenuation of the mono average relative to channel
RMS is 16.27 dB. This isolates an observation effect while leaving a
clear physical envelope target in both channels together.

The stereo-power fundamental's fitted slope averages −35.3 dB/s early
and −12.4 dB/s late. The corresponding simulated slopes are −61.8 and
−11.9 dB/s. The latter average includes an ff late slope of +7.2 dB/s
during a recovery. Slopes through beats are descriptive, not isolated
material damping constants. The model's second partial falls about 5–6 dB
less than recorded at pp and mf and about 9 dB more at ff. A single
increase in high-frequency loss would push these errors in opposite
directions. Weak partials are particularly sensitive to noise.

## How much is the score amplifying the problem?

| E6 strike | Mono sustain | Stereo power | Shape only | Pooled | From 300 ms | First two sustain frames' share | Minimum level above pre-strike floor |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| pp | 1.266 | 0.483 | 0.179 | 0.934 | 0.448 | 69% | 22.3 dB |
| mf | 0.835 | 0.598 | 0.160 | 0.913 | 0.432 | 54% | 44.2 dB |
| ff | 0.406 | 0.363 | 0.124 | 0.489 | 0.398 | 13% | 55.8 dB |

The first two sustain frames cover overlapping intervals at 213–299
and 256–341 ms. The pp model is still loud during the recorded minimum.
The first frame alone contributes about 49% of the summed sustain error.
Starting later illustrates sensitivity and would discard the feature we
want to predict. Keep those frames. Pooling alone also leaves a large error.

Raising the reference denominator to at least 20 dB above the measured
background changed none of the nine sustain scores for either solver.
The pre-strike sample is short, especially pp E6 (140 ms usable, two
windows). This only tests broadband background over the original scoring
window. It cannot rule out noise in individual weak partials or the
second second. Stereo scoring is a diagnostic too. B♭4 sustain error
rises from 0.539 mono to 0.734 stereo while C4 stays near 0.41.

## Physical sensitivity

Lower is better. The probes vary the indicated component at fixed values
of all other fitted parameters. The bridge acts on common wire motion.
The downstream board shapes the radiated sound without feeding back.

| E6 intervention | Mono sustain | Stereo sustain |
| --- | ---: | ---: |
| Original combined | 0.8354 | 0.4813 |
| Remove quadratic frequency loss | 0.8951 | 0.5286 |
| Remove shaped loss filter | 0.9260 | 0.5171 |
| Remove both frequency-dependent losses | 0.9857 | 0.5644 |
| Tune wires in exact unison | 1.7750 | 0.9377 |
| Remove bridge feedback | 1.1056 | 0.5771 |
| Exact unison and no feedback | 2.8881 | 1.8220 |
| Bypass downstream radiation | 0.8337 | 0.4820 |
| Set bridge strength to 2 | 0.8483 | 0.4784 |
| Three wires at −1.65, 0, +1.65 cents | 0.8325 | 0.6521 |

The fitted E6 groups always use three wires. The pp and mf folds choose
±0.85 cents and bridge strength 2. The ff fold chooses ±1.65 cents and
zero loading. These are separate calibrations of the same key. The bridge
intervention tests how coupling changes the waveform. The recordings do
not independently measure transferred energy or exchange with other keys.

Exact tuning eliminates the recurring dips. With detuning but no bridge
feedback, the pp and mf minima move to 512 and 1024 ms. Widening detuning
to ±1.65 cents moves them to 256 and 512 ms. It fixes much of the first
timing error but predicts a second dip far too early. Stereo error gets
worse. Symmetric spacing ties the first minimum closely to the recurrence
interval. A useful next test would fit unequal string offsets and relative
contributions shared across dynamics, validating both dip times and depths
against channel power. Keep mono playback as a separate check.

## Reproduction and checks

Use the [same Iowa inputs and optional central cache](steinway.md).
Only frame measurements and settings are written.

```sh
go run ./internal/study/prediction -treble -steinway "$IOWA_DIR" > "$work/frames.csv" 2> "$work/settings"
python3 internal/study/prediction/treble_summary.py "$work/frames.csv" "$work/settings" > "$work/summary.csv"
```

[Summary](treble.csv) · [Calibration and floor estimates](treble.log.txt) ·
[Frame measurement](treble.go) · [Aggregation](treble_summary.py)

- Use the original first-200-ms normalization and sub-12-kHz magnitude
  distance. Score frames 0–21 with sustain at 5–21. Compare the same
  prediction with channel RMS magnitudes using a common stereo gain.
  Shape only normalizes both spectra to unit norm per frame. Pooled is
  the ratio of the residual and reference L2 norms over all sustain bins
  and frames. Level bias is signed model minus reference in dB.
- The floor is median pre-strike spectral norm ending 30 ms before the
  aligned clip. The mix ratio compares (L+R)/2 with RMS channel power in
  amplitude units, restoring the different normalization gains.
- H1–H4 track ±45 Hz around each fitted stretched partial. Early and late
  regressions of log magnitude use frames 2–9 and 10–21. Rate and ripple
  are slope and RMS residual over frames 5–21. Drop compares mean magnitude
  of frames 18–21 with 0–1 in dB. Dips are strict local minima at indices
  2–31. Missing dips are blank. Stereo and reference fields repeat for
  each probe. Left and right have independent attack normalization.
- All 18 original predictions matched stored spectrum, attack, sustain
  and stereo errors within 1e−7. The two diagnostic runs agreed on all
  common frame measurements. There are 207 traces of 45 frames each.
