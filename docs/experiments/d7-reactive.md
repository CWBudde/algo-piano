# Steinway B · Can a moving bridge preserve sustain?

**A bridge that stores and returns energy excites D7 with much less
loss. It also shifts the tuning of the struck keys.** With the hammer
and strings fixed, whole-note error rises 17.5% on medium and loud
neighboring strikes. Keep the disconnected model as the reference.
The shared mode stays in the research solver.

The [coupled string recalibration](d7-refit.md) tests how much of
this error remains after retuning the strings with the bridge connected.

## Comparison

Strike B6, C7, D♭7, E♭7, E7 and F7 individually. D7 has no hammer
drive. The table averages the held mf and ff strikes across Modal and
DWG. Level and decay errors are mean absolute errors in the D7 band.
The main peak column is the signed change from the disconnected model.
Bridge loss includes both the local filters and the shared load, as a
fraction of work delivered to the strings over one second.

| Bridge and selection | D7 level error | D7 decay error | Main peak change | Bridge loss | Whole-note error |
|---|---:|---:|---:|---:|---:|
| Disconnected | 82.82 dB | — | 0 dB | 6.6% | **0.63055** |
| Resistive, level only | 3.83 dB | 12.91 dB | −25.10 dB | 85.0% | 0.93713 |
| Reactive, level only | **3.26 dB** | 7.77 dB | +4.19 dB | 19.5% | 0.78259 |
| Resistive, joint | 12.05 dB | 12.19 dB | −9.24 dB | 58.0% | 0.81928 |
| Reactive, joint | 6.51 dB | **7.17 dB** | +2.43 dB | 21.5% | 0.74095 |

The disconnected receiver is exactly silent. Its measured band level
comes from the other strings and window leakage, so interpreting its
decay as D7 sustain would be misleading. The level-only rule selects
2,600 Hz, 0.64 kg and Q 600 for both mf and ff. At that setting the
D7 peak averages −30.64 dB relative to the **disconnected** main peak.
The earlier level-only resistance gave −60.27 dB against the same
reference. The improvement survives holding the denominator fixed.

## Where the joint fit falls short

Each row holds out the indicated dynamic. Values in the last three
columns compare the recording with the reactive simulation in dB.
Decay is the power change from the first 400 ms to the next 400 ms.

| Held | Frequency / mass / Q | D7 level | D7 decay | Main decay |
|---|---|---:|---:|---:|
| pp | 2,200 Hz / 0.64 kg / 600 | −37.97 / −35.12 | −10.32 / −27.18 | −11.01 / −19.25 |
| mf | 2,600 Hz / 0.64 kg / 600 | −37.24 / −34.15 | −16.80 / −25.35 | −12.47 / −20.04 |
| ff | 2,200 Hz / 2.56 kg / 120 | −34.56 / −43.32 | −17.91 / −23.70 | −14.45 / −21.30 |

The most useful comparisons are mf and ff. Some [soft recordings](d7-bridge.md#level-and-decay)
put D7 close to the background. The choices differ between folds, so
these data give little confidence in any particular bridge mass.

- **Tuning moves.** Mean absolute main-peak frequency error grows
  from 1.67 to 5.33 Hz for mf and ff. For E7 at mf the recording
  peaks at 2,675.7 Hz. Modal moves from 2,677.3 to 2,691.0 Hz and
  DWG ends at 2,690.6 Hz. On the other side of the 2,600 Hz bridge
  resonance, E♭7 moves down from 2,518.0 to 2,505.0 Hz in Modal.
- **Sustain remains short.** Main-band decay averages −13.46 dB in
  the recordings, −19.55 dB disconnected and −20.67 dB with coupling.
  The mean absolute error increases from 6.66 to 7.21 dB.
- **Both solvers show the cost.** Only four of 24 neighbor predictions
  improve at mf and ff. Whole-note error is 0.74765 in Modal and
  0.73425 in DWG. Direct D7 strikes worsen by 4.44% at mf and ff.
  Across all seven keys and all dynamics the change is +22.56%.

As a check on the selection rule, look across the full grid after
scoring. Five of 60 fixed settings beat the disconnected whole-note
score for mf and ff neighbors. All five use the highest effective mass
and either 1,800 or 3,000 Hz. Even the smallest D7 level error among
them is 18.21 dB. This retrospective comparison cannot establish a
new setting for unseen strikes.

## What the bridge returns

On mf and ff neighbors the joint fit stores a peak of 10.3% of wire
work on average. The shared damper dissipates 15.4% over the second.
Local loads account for the remaining 6.1 percentage points of bridge
loss. Across strikes the mean fraction of gross energy entering the
shared mode that flows back out is 88.8%. This includes repeated
exchanges with the struck strings. It does not measure transfer to D7.

The estimated D7 receiver components decay at 6.54–7.41 per second
for the mf and ff joint fits. These rates overlap the 5.7–10.4 per
second range measured in the [recordings](d7-modes.md). The spectral
structure still differs. Using the [same delay matrix](d7-bridge.md#what-actually-rings),
the fraction of its norm left beyond three components in the summed
simulation is below 0.06% in both solvers. The mono recordings leave
52.0% at mf and 43.4% at ff. Even allowing a fourth component leaves
46.1% and 34.3% in the recordings. A single shared mode has not
recreated the six observed components. Noise and leakage also affect
these residuals.

## Calibration and measurement

Use the [previous experiment's](d7-bridge.md#calibration-and-checks)
seven-key Iowa Steinway B panel, B6 through F7. Hold out each dynamic
across the entire calibration, including the 81-key stiffness estimate.
Keep the hammer, unison, string losses, local bridge filters and causal
board fixed within each fold. Only one hammer moves. Every other group
starts at rest. The shared mode has no direct audio output. Its only
effect is through the motion of the strings.

Test all combinations of 1,800, 2,200, 2,400, 2,600 and 3,000 Hz,
effective masses of 0.04, 0.16, 0.64 and 2.56 kg and quality factors
of 12, 120 and 600. Include a disconnected control. These are exploratory
values. No individual recorded peak sets a resonance. The effective mass
depends on the assumed impedance and participation of the seven groups.

Select one setting per fold across Modal and DWG and all six neighboring
keys. Use only the available **mf and ff training strikes**. Direct D7
strikes participate in ordinary mechanical calibration only. Evaluate
two criteria on both the new grid and the archived resistive sweep.

- **Level only** minimizes mean absolute error in relative D7 level.
- **Joint** adds mean absolute D7 decay error and mean absolute change
  in the main peak relative to disconnected playback. Weight each dB
  equally. This protects the opening peak without assuming that recorded
  amplitude is calibrated. Check main-note sustain, pitch and whole-note
  error separately.

Use the same [spectral measurements](d7-bridge.md#level-and-decay) on
the summed model output and the pooled power of the two microphones.
Measure main-note sustain as the change in integrated power between
0–400 and 400–800 ms in a 100 Hz band centered on the opening peak,
separately for the recording and simulation. The whole-note metric
averages the first-second mono and stereo-power spectral errors after
matching opening levels. All reported changes compare the same strikes.
There is just one recording per key and dynamic. The two solvers share
those targets.

## Shared mode

Use the previous [energy coordinates and weights](d7-bridge.md#how-the-bridge-works).
Replace the common resistance with one moving mass M, stiffness Mω²
and damping Mω/Q. Scale velocity by √(M/2) and displacement by √(Mω²/2)
to get coordinates p and q. The stored energy is p² + q² joules.
At sample rate F = 48 kHz set t = 2 tan(πf/F) to prewarp the undamped
frequency and d = t/Q. Set the coupling scale g² = 2 Z₀ f₀ Σdt / (MF)
using f₀ = 2,400 Hz and Z₀ = 2 f₀ times the solver's default unison
mass at f₀. The interaction times dt follow the resistive experiment.

Let x and y denote the incident and outgoing vectors and u = (x+y)/2.
Subtract half the reaction g w p̄ before and half after each local load.
The bar denotes a time midpoint. Solve the coupled equations once per sample.

```text
Δq = t p̄
Δp = −t q̄ − d p̄ + g wᵀu
Δ(p² + q²) = 2 g p̄ wᵀu − 2 d p̄²
```

The local filters are linear, so substituting their midpoint responses
leaves one scalar equation for p̄. Splitting the reaction keeps transfers
reciprocal with unequal local loads. Sum positive and negative work
separately at the shared port after cancellation across keys. The same
energy can cross repeatedly. Only the damping term counts as shared
loss. Include the final stored energy once in the full ledger.

## Checks and reproduction

All 90 disconnected strikes reproduce every archived control field
exactly. Across 5,490 strikes the largest discrepancy in the complete
energy ledger was 4.12 × 10⁻¹⁵ J or less. The shared mode closed to
within 4.72 × 10⁻¹⁵ J. Maximum apparent contact gain was below
7.64 × 10⁻¹⁷ J. Tests include sample-by-sample balance with and without
shared damping, reciprocal impulse responses and held-dynamic exclusion.

The first command summarizes the tables using NumPy. A new measurement
requires FFmpeg, the original Iowa AIFFs and about 5.3 GiB of scratch
space. Append the central cache directory to the prediction command
if the recordings are split across caches.

```sh
study=internal/study/prediction
python3 -B "$study/d7_reactive.py"
work=$(mktemp -d)
go build -o "$work/prediction" "./$study"
"$work/prediction" -d7-reactive -steinway "$IOWA_DIR" > "$work/runs.jsonl" 2> "$work/log"
OPENBLAS_NUM_THREADS=1 python3 -B "$study/d7_reactive.py" --work "$work" --iowa "$IOWA_DIR"
go test -count=1 "./$study/..."
(cd "$study" && python3 -B -m unittest test_d7_reactive test_d7_bridge test_d7_modes)
```

[Shared mode](../../internal/study/prediction/physical/reactive.go) ·
[Tests](../../internal/study/prediction/physical/reactive_test.go) ·
[Runner](../../internal/study/prediction/d7_bridge.go) ·
[Analysis](../../internal/study/prediction/d7_reactive.py) ·
[Analysis tests](../../internal/study/prediction/test_d7_reactive.py) ·
[Strike measurements](../../internal/study/prediction/d7-reactive.csv) ·
[Receiver modes](../../internal/study/prediction/d7-reactive-modes.csv)
