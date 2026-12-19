# Steinway B · Joint bridge and string calibration

**The joint fit improves sustain but leaves whole-note prediction
essentially unchanged.** Against the [fixed-bridge refit](d7-refit.md),
the average main-band decay error falls from 7.54 to 6.32 dB. The
whole-note spectral error rises 0.27%. Exactly 21 of 42 held predictions
improve. Keep the isolated calibration as the reference and the coupled
model as a research experiment.

The [two-polarization study](d7-polar.md) keeps these settings and
adds a second direction of vibration to each wire.

## Held strikes

Each row includes all seven keys, B6 through F7, and both solvers.
The refit adjusts the strings with the previously selected bridge
fixed. The joint fit also adjusts the bridge. Lower is better for
both metrics. Main decay compares power from 400–800 ms with 0–400 ms.

| Held | Whole note, isolated | Whole note, refit | Whole note, joint | Main decay error, refit | Main decay error, joint |
|---|---:|---:|---:|---:|---:|
| pp | 1.00693 | 1.18945 | 1.19318 | 8.54 dB | 6.42 dB |
| mf | 0.66625 | 0.68212 | 0.67055 | 8.83 dB | 7.90 dB |
| ff | 0.61692 | 0.64733 | 0.66204 | 5.27 dB | 4.63 dB |
| All | 0.76337 | 0.83963 | 0.84192 | 7.54 dB | 6.32 dB |

Whole-note error is 10.29% above the isolated model. Against the refit,
Modal goes from 0.88843 to 0.89452 and DWG from 0.79084 to 0.78932.
The solvers share the same recordings. There is only one take per
key and dynamic, so the small overall difference gives little reason
to prefer one coupled fit for playback.

### When D7 rings sympathetically

The six neighbors at mf and ff give a clearer comparison than pp,
where some recordings approach the background level. The isolated
model has a silent D7 receiver. The D7 metrics below measure the
relative level and decay of the 2,351–2,399 Hz band in the summed
output when another key is struck.

| Held mf and ff neighbors | Isolated | Refit | Joint |
|---|---:|---:|---:|
| Main peak frequency error | 1.67 Hz | 2.82 Hz | 3.30 Hz |
| Main decay error | 6.66 dB | 7.23 dB | 6.58 dB |
| Relative D7 level error | — | 6.89 dB | 6.85 dB |
| D7 decay error | — | 9.14 dB | 7.63 dB |
| Bridge loss / string work | 6.6% | 26.6% | 27.1% |
| Whole-note error | 0.63055 | 0.65926 | 0.65966 |

The average D7 band still falls by 24.99 dB compared with 17.36 dB
in the recordings. Less than 0.06% of the [delay matrix norm](d7-bridge.md#what-actually-rings)
remains beyond the first three components in either solver at mf and
ff. The corresponding mono recordings leave 52.0% and 43.4%. The
joint fit does not reproduce the [six observed components](d7-modes.md).

### Where the tradeoff shows up

On loud D♭7, the main band drops 26.43 dB, an improvement over
28.59 dB with the refit. The recording drops just 14.05 dB. The
shared damper still consumes 80.8% of the work delivered to the
strings, even after the fit reduces intrinsic damping coefficients
to 29.7% of their isolated values. Total bridge dissipation is 86.5%.
The joint strike's main peak is within 1 Hz of the recording.

For soft neighbors, whole-note error improves by 2.02% against the
refit. Direct soft D7 worsens from 1.28637 to 1.45466, enough to
reverse that improvement across the seven keys. The medium and loud
direct D7 predictions together score 0.70611, close to the isolated
0.70776.

## Selected bridge parameters

The training columns apply the same joint objective to both fits.
Training improves in all three folds. Only the medium fold also
improves whole-note error across all seven held strikes.

| Held | Frequency | Effective mass | Q | Training cost, refit | Training cost, joint |
|---|---:|---:|---:|---:|---:|
| pp | 2,425 Hz | 2.56 kg | 504.54 | 0.93274 | 0.80852 |
| mf | 2,600 Hz | 0.64 kg | 600.00 | 0.98695 | 0.96857 |
| ff | 2,200 Hz | 2.56 kg | 142.70 | 1.02740 | 1.00563 |

The soft fold moves the shared resonance from 2,200 to 2,425 Hz.
The medium fold retains the previous bridge and the loud fold changes
only Q from 120 to 142.70. Two folds reach the mass ceiling and one
reaches the Q ceiling. The training targets and weights also changed
from the previous string-only procedure, so the comparison measures
the combined fitting procedure. It cannot isolate the effect of freeing
the bridge parameters alone.

## Calibration design

Start each fold from the [seven-key Steinway B calibration](d7-refit.md#what-changed-in-the-fit).
Hold out one dynamic across the panel and the stiffness calibration.
The two others are training data for B6 through F7. The earlier refit
used a bridge selected for sympathetic transfer before adjusting the
strings. This time each update is judged on a common training objective.

The fitted model has one shared bridge frequency, effective mass and
quality factor Q, plus tuning and intrinsic damping for each of the
seven unisons. Both solvers and all velocities share those 17 values
within a fold. The hammer calibration, physical masses of hammers and
strings, wire counts, unison spreads, local load settings and causal
radiation filter remain fixed. Other keys respond freely through the
[passive bridge](d7-reactive.md#shared-mode). The solver receives
one hammer strike. The bridge has no independent audio output.

### What the fit rewards

Average the following quantities across the eligible training strikes
and both solvers, multiply by the listed weights and sum. All errors
except the spectral distance are absolute differences. The weights
are exploratory and were fixed before scoring the held dynamics.

| Term | Weight | Eligible strikes |
|---|---:|---|
| Balanced mono spectral distance | 1 | All |
| Main peak frequency error | 0.020 per cent of pitch | All |
| Main band decay error | 0.020 per dB | All |
| Main peak change from the isolated model | 0.005 per dB | All |
| D7 level error relative to main peak | 0.012 per dB | Neighboring mf and ff |
| D7 band decay error | 0.006 per dB | Neighboring mf and ff |

Use the [previous balanced spectral loss](d7-refit.md#training) for
the first term. For recorded pitch, decay and sympathetic level, pool
the powers of the left and right channels before measuring peaks and
energy. Opposite microphone phases can cancel in mono. Compare the
model's opening level only with its own disconnected prediction. This
avoids assuming a fixed gain across recorded samples.

Measure the strongest opening peak from 1,200 to 3,400 Hz, main
power within 50 Hz of that peak and D7 from 2,351 to 2,399 Hz.
Decay compares 400–800 ms with 0–400 ms. Training uses Hann windows,
65,536-point FFTs and parabolic interpolation for the main frequency.
The [independent evaluation](d7-reactive.md#calibration-and-measurement)
uses the original analysis at 0.1 Hz bin spacing. Its whole-note error
averages mono and stereo-power spectral distances after matching the
opening level, without the extra training penalties.

For the two sympathetic terms, exclude direct D7 strikes and soft
neighbors near the recording floor. Normalize over the remaining
training strikes so the weights stay the same whether one or two
dynamics remain eligible. Direct D7 and soft strikes still contribute
to the four main-note terms when they are in the training set.

### How the parameters move

1. Reproduce the isolated, frozen bridge and fixed-bridge refit controls.
   Score all 60 [previous bridge settings](d7-reactive.md#calibration-and-measurement)
   using the isolated string parameters. Start with whichever scores
   lower on the common objective, the best grid point or the previous
   fixed-bridge refit.
2. Run the [ascending string sweep](d7-refit.md#training) with the
   current bridge. While adjusting one key, strike that key with the
   other six live. Keep the sweep only if the total training objective
   improves across all seven keys.
3. At each of three step sizes, try changing one bridge parameter
   at a time in either direction. Start with 100 Hz for frequency and
   a factor of two for mass or Q. Halve the frequency step and the
   exponent on the factor at each refinement. Keep only the best
   improving step at each size. Stay within 1,800–3,000 Hz, 0.04–2.56 kg
   and Q 12–600.
4. Repeat with the descending fine string sweep and a second round of
   bridge updates. Score the held dynamic only after the fit is fixed.

The search alternates coupled parameters and can settle in a local
minimum. It does not refit every string combination at every grid
point. Each fold estimates its own shared bridge from the available
training dynamics. None of these estimates establishes the actual
piano's bridge mass or stiffness.

## Verification

All 378 control rows reproduce every field of the previous strike
table exactly. Across 504 archived training and evaluation renders
the maximum absolute energy residual is below 2.62 × 10⁻¹⁵ J for the
complete ledger and 1.36 × 10⁻¹⁵ J for the shared mode. Maximum apparent
contact gain is below 5.56 × 10⁻¹⁷ J. The same energy checks run during
parameter search.

Tests cover phase cancellation between microphones, exclusion of held
data, bridge bounds, recovery of a known bridge from a small set,
rejection of a string sweep that harms the full panel, and consistent
parameters across solvers and training velocities. The analysis checks
the weighted cost sum and verifies zero training cost on every held row.

## Reproduce

The first command summarizes the tables using NumPy. A complete
recalibration needs FFmpeg, the original Iowa AIFFs and about 550 MiB
of scratch space. Append the central cache directory to the prediction
command if the AIFFs are split across caches.

```sh
study=internal/study/prediction
python3 -B "$study/d7_joint.py"
work=$(mktemp -d)
go build -o "$work/prediction" "./$study"
GOMAXPROCS=6 "$work/prediction" -d7-joint -steinway "$IOWA_DIR" > "$work/runs.jsonl" 2> "$work/log"
OPENBLAS_NUM_THREADS=1 python3 -B "$study/d7_joint.py" --work "$work" --iowa "$IOWA_DIR"
go test -count=1 "./$study/..."
(cd "$study" && python3 -B -m unittest test_d7_joint test_d7_refit test_d7_reactive test_d7_bridge test_d7_modes)
```

The joint result is stage 3 in the strike table. Stages 0–2 are the
three controls. Trial 61 denotes a local bridge update. Read the
frequency, mass and Q columns for the actual parameters. Training
cost columns contain the weighted contributions and are zero on held
rows. The mono and stereo-power evaluation columns are zero on
training rows.

[Optimizer](../../internal/study/prediction/physical/bridge_joint.go) ·
[Tests](../../internal/study/prediction/physical/bridge_joint_test.go) ·
[Analysis](../../internal/study/prediction/d7_joint.py) ·
[Analysis tests](../../internal/study/prediction/test_d7_joint.py) ·
[Strike measurements](../../internal/study/prediction/d7-joint.csv) ·
[Receiver modes](../../internal/study/prediction/d7-joint-modes.csv)
