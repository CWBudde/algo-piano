# Steinway B · Retuning with the bridge connected

**Recalibrating tuning and damping recovers much of the pitch accuracy
lost to the shared bridge. Sustain still suffers.** Across seven keys
and three held dynamics, the refit reduces whole-note error by 10.26%
against the frozen bridge. Error remains 9.99% above the isolated model.
Keep the isolated calibration as the reference.

The [joint calibration](d7-joint.md) follows up by adjusting bridge
frequency, mass and damping alongside string tuning and losses.

## Held strikes

Lower whole-note spectral error is better. Each key and dynamic counts
once per solver. The frozen and recalibrated models use exactly the same
[shared bridge](d7-reactive.md) in each fold.

| Strikes | Isolated | Frozen bridge | Refit | Refit vs isolated |
|---|---:|---:|---:|---:|
| Six neighbors, pp | 0.99901 | 1.35032 | 1.17329 | +17.45% |
| Six neighbors, mf | 0.65412 | 0.78564 | 0.67142 | +2.64% |
| Six neighbors, ff | 0.60699 | 0.69625 | 0.64710 | +6.61% |
| Six neighbors, mf and ff | 0.63055 | 0.74095 | 0.65926 | +4.55% |
| Direct D7, mf and ff | 0.70776 | 0.73917 | 0.69755 | −1.44% |
| All seven keys, all dynamics | 0.76337 | 0.93559 | 0.83963 | +9.99% |

The refit improves 36 of 42 predictions against the frozen bridge and
12 of 42 against the isolated model. Soft strikes account for 79.8%
of the remaining summed error increase over the isolated model.
The quieter D7 band can approach the recording floor at pp. This
limits the interpretation of sympathetic level comparisons at pp.

For mf and ff neighbors, 22 of 24 predictions improve against the
frozen bridge. Modal drops from 0.74764 to 0.66367 and DWG from
0.73425 to 0.65485. The direct D7 improvement against isolation
comes from ff. The mf direct strike still fares slightly worse.

## What improved and what did not

The table covers mf and ff neighboring strikes, with D7 unstruck.
Errors are mean absolute differences from the recordings.

| Measurement | Isolated | Frozen bridge | Refit |
|---|---:|---:|---:|
| Main peak frequency error | 1.67 Hz | 5.33 Hz | 2.82 Hz |
| Main decay error | 6.66 dB | 7.21 dB | 7.23 dB |
| Relative D7 level error | — | 6.51 dB | 6.89 dB |
| D7 decay error | — | 7.17 dB | 9.14 dB |
| Bridge loss / string work | 6.6% | 21.5% | 26.6% |

The isolated D7 group is silent when another key is struck. With
coupling, the refit retains sympathetic transfer but the D7 band
fades too fast. Its average change is −26.50 dB over the two windows,
compared with −17.36 dB in the recordings. The total simulated output
still leaves less than 0.07% of the [D7 delay matrix norm](d7-bridge.md#what-actually-rings)
beyond three components in either solver, versus 52.0% and 43.4%
for the mono recordings. Retuning did not recover the six components.

### E7 and D♭7

On E7 at mf the recorded main peak is 2,675.7 Hz. The frozen bridge
moves the prediction to 2,690.8 Hz averaged over the two solvers.
A −13 cent tuning adjustment brings it back to 2,675.0 Hz. Whole-note
error drops from 1.107 to 0.748.

On D♭7 at ff, the refit brings the main peak from 2,249.45 to
2,242.4 Hz against a recorded 2,241.5 Hz. The remaining problem
is particularly clear in the decay.

| D♭7 at ff | Main band change | Bridge loss / string work | Whole-note error |
|---|---:|---:|---:|
| Recording | −14.05 dB | — | — |
| Isolated | −13.11 dB | 9.0% | 0.40634 |
| Frozen bridge | −35.04 dB | 64.9% | 0.86013 |
| Refit | −28.59 dB | 85.7% | 0.80767 |

The fitting reduced intrinsic loss coefficients to 37.5% of their
original values. The shared damper alone still consumes 80.7% of
string work over the second. Reducing one source of loss leaves
more energy available to dissipate through another. The loss fraction
and change in main-band power measure different quantities.

This single strike in both solvers contributes more than the entire
net error increase over isolation for mf and ff neighbors. The other
strikes together offset some of that increase. The 2,200 Hz shared
mode sits close to this key. Its settings were selected for D7 transfer
and main peak change before recalibration. They were never required to
reproduce the full decay of each struck note. One take per dynamic
cannot establish the actual piano's bridge parameters.

## What changed in the fit

Use the [reactive bridge experiment](d7-reactive.md) as the control.
Start each fold from the same isolated calibration and its previously
selected joint bridge. Recompute the selection from the archived
training measurements to check the settings.

| Held dynamic | Training dynamics | Bridge frequency | Effective mass | Q |
|---|---|---:|---:|---:|
| pp | mf, ff | 2,200 Hz | 0.64 kg | 600 |
| mf | pp, ff | 2,600 Hz | 0.64 kg | 600 |
| ff | pp, mf | 2,200 Hz | 2.56 kg | 120 |

Use two adjustments per key, shared across both solvers and all
velocities. Shift the group's fundamental by up to 16 cents in either
direction, preserving its unison spread in cents. Multiply the base
string loss, frequency-squared coefficient and signed loss filter
weight by a common factor from 0.125 to 1.5. This preserves the filter
lag and the sign of its weight. The reported string loss is evaluated
at the adjusted center frequency before bridge coupling.

The research solver normally infers hammer and string masses from
frequency. Evaluate both at the original tuning and hold them fixed.
Also retain the hammer contact law, stiffness, velocity mapping,
strike geometry, inharmonicity coefficient, wire count, local load
settings and board filter. The physical solver still computes the
frequency-dependent wave impedance, delays and bridge interaction times
from the adjusted strings. There is no correction to the output audio.

### Training

Hold one dynamic out across the entire panel, including the stiffness
calibration. For each training strike, advance all seven string groups
with a single hammer and apply the fixed causal radiation filter.
Use the joint reference's balanced mono spectral loss. Add 0.02 per
cent of absolute opening peak error and 0.01 per dB of absolute main
decay error. These are exploratory weights. Both penalties are
independent of overall gain. Locate the maximum between 1,200 and
3,400 Hz in the first 400 ms using a Hann window, a 65,536-point FFT
and three-bin interpolation. Measure the power change in a 100 Hz
band centered on that peak between the first and second 400 ms.

Start with a sweep from B6 up to F7. For each key search in four-cent
steps and try damping multipliers 0.125, 0.25, 0.5, 0.75, 1, 1.25
and 1.5. Refine in steps of 2, 1, 0.5 and 0.25 cents, alternating
with multiplier steps of 1/8 down to 1/64. Repeat the fine search in
reverse key order. Each local decision uses both training velocities
for the struck key in Modal and DWG. Accept a complete sweep only if
the combined training objective over all seven keys decreases.
This checks interactions with keys adjusted earlier in the sweep.

### Evaluation

Evaluate the same three conditions on every held strike. The isolated
case retains the local loads. The frozen case adds the selected bridge.
The refit keeps that bridge connected during string calibration.
Use the [original measurements](d7-reactive.md#calibration-and-measurement)
with pooled microphone power for the reference peak and decay.
Whole-note error averages mono and stereo-power spectral distances
after matching opening level. The test metric excludes the training
penalties. There is only one recording per key and dynamic. The
solvers share the same recordings.

## Checks

All 180 overlapping control rows reproduce every previous measurement
exactly. Among the 378 archived evaluation and training renders, the
largest complete energy residual was 2.35 × 10⁻¹⁵ J or less. The
shared mode closed within 1.06 × 10⁻¹⁵ J. Maximum apparent contact
gain was below 5.56 × 10⁻¹⁷ J. The optimizer also checks energy on
every trial. Only measured values are archived.

A synthetic test with an eight-cent shift and half the damping checks
recovery to within one cent and 0.125 in damping multiplier. Tests
also check held velocity exclusion, fixed masses, main-band measurement,
complete coverage and identical fitted parameters across solvers and
velocities within each fold.

## Reproduce

The first command reads the archived tables using NumPy. Repeating
the calibration needs the original Iowa AIFFs, FFmpeg and about
400 MiB of scratch space. Append the central cache directory to the
prediction command if the AIFFs are split across caches.

```sh
study=internal/study/prediction
python3 -B "$study/d7_refit.py"
work=$(mktemp -d)
go build -o "$work/prediction" "./$study"
"$work/prediction" -d7-refit -steinway "$IOWA_DIR" > "$work/runs.jsonl" 2> "$work/log"
OPENBLAS_NUM_THREADS=1 python3 -B "$study/d7_refit.py" --work "$work" --iowa "$IOWA_DIR"
go test -count=1 "./$study/..."
(cd "$study" && python3 -B -m unittest test_d7_refit test_d7_reactive test_d7_bridge test_d7_modes)
```

[Calibration](../../internal/study/prediction/physical/bridge_refit.go) ·
[Recovery tests](../../internal/study/prediction/physical/bridge_refit_test.go) ·
[Analysis](../../internal/study/prediction/d7_refit.py) ·
[Analysis tests](../../internal/study/prediction/test_d7_refit.py) ·
[Adjustments and strike measurements](../../internal/study/prediction/d7-refit.csv) ·
[Receiver modes](../../internal/study/prediction/d7-refit-modes.csv)
