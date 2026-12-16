# Tuning at the six MX100A pitches

At the 12 semitone intervals touching a measured key, the median absolute
departure from 100 cents rises from **1.02 cents** on Meta alone to
**12.35 cents** when substituting the six MX100A pitches. The maximum
rises from 3.21 to 16.33 cents. This calculation splices **source estimates**
as a proxy for the existing bank's choice of pole frequencies. It does
not measure rendered pitch or establish what caused a listening impression.

| Key | MX cents vs A440 equal temperament | MX minus Meta, cents | MX B × 10⁶ | MX B / Meta B |
|---|---:|---:|---:|---:|
| A3 | +6.01 | +9.43 | 232 | 0.896 |
| C4 | +9.32 | +14.55 | 279 | 0.809 |
| E4 | +7.70 | +11.27 | 430 | 0.886 |
| A4 | +3.73 | +7.29 | 724 | 0.971 |
| C5 | +13.32 | +16.20 | 809 | 0.793 |
| E5 | +12.09 | +15.77 | 1116 | 0.836 |

## How much does a continuous scale predict?

Hold out one reference piano at a time. Fit a shared natural cubic spline
over MIDI pitch to the other four pianos, with knots every nine semitones
and at the endpoint. Use soft L1 loss with scale 1 cent or 0.1 in log₂ B.
Align it to the target by adding the median residual at the six known keys.
This fits two instrument-specific constants, one for tuning and one for
log₂ B. The shape comes entirely from the other pianos. The comparison
donor minimizes mean absolute error at those six keys separately for each
feature. Also apply the same alignment to that donor.

Each eligible key gets one vote. Exclude every key sharing a recording
with any anchor in the same layer using [sources.json](sources.json).
Transposed siblings among test keys remain correlated. Errors are mean
absolute differences in cents or log₂ B. For example, 0.234 log₂ units
corresponds to a geometric mean multiplicative discrepancy of 1.18×.

| Feature and MIDI range | Keys | Donor | Aligned donor | Spline | Aligned spline |
|---|---:|---:|---:|---:|---:|
| Cents 21–108 | 380 | 6.15 | 5.53 | 7.75 | **4.61** |
| Cents 21–47 | 135 | 5.21 | 4.72 | 6.17 | 3.34 |
| Cents 48–56 | 42 | 3.00 | 2.61 | 6.30 | 1.80 |
| Cents 57–76 | 44 | 4.45 | 3.27 | 6.41 | 1.92 |
| Cents 77–108 | 159 | 8.25 | 7.62 | 9.85 | 7.18 |
| log₂ B 21–76 | 221 | 0.340 | 0.317 | 0.262 | **0.234** |
| log₂ B 21–47 | 135 | 0.409 | 0.376 | 0.303 | 0.278 |
| log₂ B 48–56 | 42 | 0.344 | 0.308 | 0.259 | 0.253 |
| log₂ B 57–76 | 44 | 0.124 | 0.145 | 0.138 | 0.079 |

Alignment matters especially for tuning. The aligned spline beats the
aligned donor in four of five tuning folds and all five B folds. On Kawai
it worsens tuning from 7.30 to 8.24 cents. On Meta, the only upright in
the reference set, it improves tuning from 6.95 to 3.29 cents. These five
instruments give little evidence for a specific MX100A treble stretch or
bass transition. A smooth curve can serve as the common scale across
measured and inferred notes. Forcing it through each measured pitch would
reintroduce local deviations. The experiment leaves unison spread, body
modes, timbre and decay untested.

## Measurement and reproduction

Use the first second of the three prepared WAVs per key. Average their
peak-normalized magnitude spectra after a Tukey taper and zero padding
to 0.25 Hz bin spacing. Through E5 search up to 16 partials and robustly
refine the local spectral peaks with the stiff-string approximation

`f(n) = n f(1) sqrt((1 + B n²)/(1 + B))`.

Here f(1) is the implied first partial, even when the bass fundamental is
weak. The measurements summarize blended strings. Above E5 a preliminary
comb fit gave missing or implausible B estimates on sparse spectra, so
the analysis stops B at the highest anchor and uses the strongest peak
within ±75 cents for upper tuning. That change of estimator and the
limited resolution of short decays add uncertainty in the treble. These
are exploratory comparisons against the same estimators on held-out
recordings, without independent ground truth for B.

Use Python with NumPy and SciPy and the prepared source tree D described
in [the reproduction notes](README.md#playback-checks-and-reproduction).
The script reads the adjacent source manifest and prints measurements
and fold errors. It requires no synth build or bank output.

```bash
python3 scripts/pnc-study/mx100a/scale_study.py "$D"
```
