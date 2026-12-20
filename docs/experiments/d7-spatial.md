# Steinway B · Spatial coupling on the two-resonance bridge

**Spatial coupling improved pitch and decay on some keys, but did
not recover the missing D7 response.** With loud neighboring strikes
held out, D7 still fell 12.35 dB short. Whole-note error rose 1.12%
across all dynamics. Keep the existing uniform pair as the reference
for coupled studies and leave playback unchanged.

## Held predictions

Whole-note error averages the one-second normalized mono and stereo-power
spectral distances. Lower is better. The uniform pair uses the two
resonances from the [previous calibration](d7-pair.md). The spatial fit
changes only how strongly each resonance couples at each key.

| Held strikes | Uniform pair | Spatial | Change |
|---|---:|---:|---:|
| Soft (pp) | 1.06139 | 1.09185 | +2.87% |
| Medium (mf) | 0.71788 | 0.71714 | −0.10% |
| Loud (ff) | 0.64504 | 0.64257 | −0.38% |
| Modal | 0.84454 | 0.85682 | +1.45% |
| DWG | 0.77167 | 0.77756 | +0.76% |
| Direct D7 | 0.85029 | 0.84881 | −0.17% |
| All 42 predictions | 0.80810 | 0.81719 | +1.12% |

Fourteen of 42 predictions improved, seven in each solver.
The isolated control still has the lowest mean whole-note error
at 0.76337. That control cannot produce sympathetic D7 motion.

### Did the struck key and D7 improve together?

Across medium and loud neighboring strikes the struck key's mean
absolute pitch error fell from 4.45 to 4.12 Hz and its decay error
from 4.96 to 4.64 dB. The sympathetic D7 level became less accurate.

| Neighbor strikes | Uniform pair | Spatial |
|---|---:|---:|
| mf D7 level error, dB | 2.55 | 3.24 |
| mf D7 decay error, dB | 4.74 | 4.88 |
| ff D7 level error, dB | 12.26 | 12.35 |
| ff D7 decay error, dB | 3.48 | 2.88 |
| ff D7 band drive relative to hammer work, dB | −57.60 | −58.39 |
| ff D7 band net work relative to hammer work, dB | −40.77 | −41.42 |
| ff D7 relative peak, dB (recorded −34.56) | −46.82 | −46.90 |
| ff residual after three components, % (recorded 43.41) | 15.17 | 13.15 |

Errors are mean absolute differences across six keys and two solvers.
The peak compares D7 with the main peak in the first 400 ms. Decay
compares band energy in the next 400 ms with that opening window.
The residual measures structure in the summed output near D7.

* **Loud B6** improved on both measures. Main pitch error fell from
  6.10 to 2.30 Hz and D7's shortfall narrowed from 8.04 to 4.72 dB.
  On the higher side of D7, the shortfall grew for E♭7, E7 and F7.
* **Medium F7** retained the tuning problem seen with the uniform
  pair. Pitch error rose from 7.65 to 7.80 Hz. D7 moved from 0.34 dB
  below the recorded peak to 2.05 dB above it.

### Why soft F7 matters

The two soft F7 predictions account for about 94% of the net increase
in whole-note error. Their mean rose from 1.38214 to 1.56191.
At F7 the second resonance's fitted shape almost reaches a node.
Its value before normalization is 0.042 at F7 and 1.167 at D7.
The fraction of hammer work dissipated in this 2975 Hz mode dropped
from 2.24% to 0.0039% on soft F7.

The main peak actually moved closer to the recording, reducing
pitch error from 4.20 to 2.20 Hz. Main-band decay improved from
−20.02 to −19.09 dB, still far faster than the recorded −10.17 dB.
These two metrics alone cannot explain the larger spectral distance.
The measurements establish a change in energy transfer without
identifying which spectral components caused the regression.

## Fitted shapes

Each pair of coefficients gives slope and curvature. The two
resonances also differ across splits, so the rows describe separate
calibrations and do not imply that a physical mode changes with velocity.

| Held | First mode | Second mode | Uniform training cost | Spatial training cost |
|---|---|---|---:|---:|
| pp | 0, 0 | −0.75, −0.375 | 0.98825 | 0.98460 |
| mf | 0, 0.125 | 0, 0.25 | 1.07750 | 1.06563 |
| ff | 0, 0.125 | −0.5, 0 | 1.16979 | 1.16376 |

The loud holdout selected a second mode tilted toward the lower keys.
This agrees with the improvement for B6 and the reduced drive on
the high side. All three training costs fell. None of the fits
establishes a reliable way to lift the loud D7 response across the
panel with the two resonances fixed.

The [joint calibration](d7-spatial-joint.md) tests whether adjusting
frequencies and masses together with the shapes improves transfer.

## Verification

All 504 control rows matched the previous measurements exactly after
mapping stage numbers. Across 630 strikes the largest absolute energy
residual was below 2.81 × 10⁻¹⁵ J overall and 1.52 × 10⁻¹⁵ J on the
shared bridge. Apparent contact gain stayed below 6.94 × 10⁻¹⁷ J.
Independent NumPy SVDs reproduced the Go complexity measure within
1.55 × 10⁻¹⁴ across 16 training groups. Tests cover signed shapes,
normalization, passivity with finite and infinite Q, reciprocity,
work at the receiver and exclusion of held data. No listening test
was conducted.

## What changed

The [two-resonance bridge](d7-pair.md) projects every string onto
the same spatial pattern for both resonances. A resonance that couples
strongly to D7 can then also pull the struck key out of tune. This
experiment gives each resonance a smooth, signed pattern along the
bridge. It tests whether redistributing the existing coupling can
improve transfer while preserving the struck note.

Use equally spaced key order as a proxy for string position. B6 is
at x = −1, D7 at 0 and F7 at +1. Actual string spacing and bridge
mode shapes were unavailable. For each of the two modes i use

```text
sᵢ(x) = 1 + slopeᵢ x + curveᵢ (x² − 4/9)
cᵢₖ = gᵢ wₖ sᵢ(xₖ) / √(Σⱼ wⱼ² sᵢ(xⱼ)²)
```

The mean of x² on these seven positions is 4/9. A negative value
of s represents opposite motion. Both polarizations of a key share
its position. The original weights w include the interaction times
and the polarization projection. Normalization preserves the sum of
squared couplings gᵢ² for each mode in each solver. This prevents
the fit from simply increasing overall coupling. It still allows
the force on any particular key to change.

### Reciprocal coupling and work

Use the [same midpoint states and local loads](d7-pair.md#implicit-midpoint-solve).
For port k let cₖ contain its two coefficients, uₖ its drive before
the bridge reaction and mₖ the local midpoint factor. Solve

```text
A = diag(D₁, D₂) + ½ Σₖ mₖ cₖ cₖᵀ
A p̄ = 2p − diag(t₁, t₂) q + Σₖ cₖ uₖ
eₖ = cₖᵀ p̄
```

Each outer product adds a positive semidefinite term. The positive
diagonal keeps the solve well defined even with sign changes. Apply
half of eₖ on either side of the local filter. Using the same
coefficients in both directions preserves reciprocity. The
[energy audit](d7-energy.md#method-and-verification) uses each port's
own reaction to measure drive and net work. The sound still comes
from the strings through the existing board filter.

## Calibration

Withhold each Iowa Steinway B dynamic across all seven keys in turn.
Restore mechanics and both bridge resonances from training rows of
the corresponding earlier split. Keep frequencies, masses, Q, string
tuning, tension, damping, hammer, local loads, polarization, radiation
and board filter fixed. Only the four shape coefficients vary.
One set serves all keys, dynamics and solvers within a split.

Evaluate all 81 combinations of −1, 0 and +1 for the four coefficients.
Start with uniform coupling and retain the incumbent on ties. In each
of three refinement rounds, try adding or subtracting the step on
each coordinate and retain the best improvement. Steps are 0.5,
0.25 and 0.125. Each of the 105 trials per split uses 28 predictions
from the two available dynamics, seven keys and both solvers. The
[training objective](d7-complexity.md#measuring-complexity) is
unchanged. Quiet neighboring strikes remain excluded from D7 transfer
targets because they approach the recording floor. They still
contribute to the whole-note comparison.

Evaluate the held dynamic after calibration. The 42 held predictions
share 21 recordings. They test generalization across dynamics on
these keys. They cannot establish generalization to other bridge
regions or identify the physical soundboard geometry.

## Reproduce

The first command reads the archived tables. Repeating the fit also
requires the Iowa AIFFs, FFmpeg and about 700 MiB of temporary space.
Append the central directory to the prediction command if the AIFFs
are split across caches.

```sh
study=internal/study/prediction
python3 -B "$study/d7_spatial.py"
work=$(mktemp -d)
go build -o "$work/prediction" "./$study"
GOMAXPROCS=9 "$work/prediction" -d7-spatial "$study/d7-pair.csv" -steinway "$IOWA_DIR" > "$work/runs.jsonl" 2> "$work/log"
OPENBLAS_NUM_THREADS=1 python3 -B "$study/d7_spatial.py" --work "$work" --iowa "$IOWA_DIR"
go test -count=1 "./$study/..."
(cd "$study" && python3 -B -m unittest discover -p 'test_d7_*.py')
```

Stages 0–2 reproduce the isolated, joint and two-axis controls.
Stage 3 reproduces stage 5 of the previous pair study. Stage 4
uses the spatial fit. Slope1, Curve1, Slope2 and Curve2 are the
dimensionless coefficients before normalization.

[Bridge solver](../../internal/study/prediction/physical/reactive.go) ·
[Calibration](../../internal/study/prediction/physical/bridge_spatial.go) ·
[Shape tests](../../internal/study/prediction/physical/bridge_spatial_test.go) ·
[Energy and reciprocity tests](../../internal/study/prediction/physical/bridge_pair_test.go) ·
[Work tests](../../internal/study/prediction/physical/bridge_energy_test.go) ·
[Analysis](../../internal/study/prediction/d7_spatial.py) ·
[Analysis tests](../../internal/study/prediction/test_d7_spatial.py) ·
[Measurements](../../internal/study/prediction/d7-spatial.csv) ·
[Receiver modes](../../internal/study/prediction/d7-spatial-modes.csv)
