# Steinway B · Two vibration directions on the shared bridge

**A second direction improves sustain and some held strikes. The
six recorded D7 components remain unexplained.** Whole-note spectral
error falls 3.37% against the [one-axis joint fit](d7-joint.md), with
26 improvements in 42 predictions. It remains 6.57% above the isolated
reference. Keep this experiment in the research solver.

The [independent wire tension study](d7-tension.md) tests whether
relaxing the primary unison spacing recovers the missing pairs.

## Held predictions

Whole-note error averages the normalized mono and stereo-power
spectral distances over the first second. Lower is better. Each key
and dynamic is scored in both Modal and DWG against one recording.

| Held strikes | Isolated | One direction | Two directions |
|---|---:|---:|---:|
| All seven keys, pp | 1.0069 | 1.1932 | 1.1168 |
| All seven keys, mf | 0.6662 | 0.6705 | 0.6738 |
| All seven keys, ff | 0.6169 | 0.6620 | 0.6501 |
| All seven keys and dynamics | 0.7634 | 0.8419 | 0.8136 |
| D7 struck directly, mf and ff | 0.7078 | 0.7061 | **0.6641** |
| Six neighbors, mf and ff | 0.6306 | 0.6597 | 0.6616 |

Most of the aggregate improvement comes from soft neighboring strikes.
Direct D7 at mf and ff improves in all four solver predictions, by
5.94% on average against the one-axis fit. Direct soft D7 worsens
from 1.4547 to 1.4708. Across all keys and dynamics, Modal improves
from 0.8945 to 0.8571 and DWG from 0.7893 to 0.7700.

### Sustain and sympathetic transfer

Across all 42 predictions, mean absolute main-band decay error falls
from 6.32 to 5.98 dB. For the six neighbors at mf and ff, compare
D7 ringing without a direct strike. The band is much easier to
distinguish from the recording floor at these dynamics than at pp.

| Measure on mf and ff neighbors | One direction | Two directions |
|---|---:|---:|
| Main peak frequency error | 3.30 Hz | 3.53 Hz |
| Main decay error | 6.58 dB | 6.16 dB |
| Relative D7 level error | 6.85 dB | 7.08 dB |
| D7 decay error | 7.63 dB | 6.31 dB |
| Bridge loss / string work | 27.1% | 25.3% |

The average D7 band still falls 23.67 dB between the first and
second 400 ms windows, against 17.36 dB in the recordings. The
secondary direction accounts for 7.84% of string work on average
under the energy measure below.

On loud D♭7, the main band drops 21.60 dB instead of 26.43 dB, closer
to the recorded 14.05 dB. The shared damper still consumes 75.8% of
the work delivered to the strings, down from 80.8%. Including the
local loads, the bridge dissipates 81.1%. This remains an example
where coupling shortens sustain too much.

## Does the model produce six distinct components?

The [recorded D7 group](d7-modes.md#when-another-key-is-struck) spans
26.67 Hz in three pairs. At mf the six estimates from simulated D7
motion are stable but cover only 7.25 Hz in Modal and 7.19 Hz in DWG.

| Source | Frequencies in Hz |
|---|---|
| Other keys in the recordings, mf and ff pooled | 2,366.98, 2,368.30, 2,374.69, 2,377.09, 2,389.68, 2,393.65 |
| Simulated D7, mf, Modal | 2,370.48, 2,372.19, 2,373.27, 2,374.30, 2,376.41, 2,377.73 |
| Simulated D7, mf, DWG | 2,369.81, 2,371.47, 2,372.55, 2,373.58, 2,375.68, 2,377.00 |

Changing the analysis span shifts the mf estimates by less than
0.014 Hz. At ff the largest shift exceeds 52 Hz in both solvers.
The six-frequency estimate at ff is unreliable. At pp the fitted
receiver has only two effective wires. One of the four estimates
lies near the shared bridge resonance, outside the D7 scoring band.

The summed output also shows that the extra components are weak.
The table reports the fraction of the delay matrix norm remaining
after three components. Both simulations use the same analysis as
the mono recordings.

| Held | One direction, Modal / DWG | Two directions, Modal / DWG | Recorded mono |
|---|---:|---:|---:|
| mf | 0.019% / 0.020% | 0.824% / 0.861% | 52.0% |
| ff | 0.059% / 0.060% | 1.026% / 1.034% | 43.4% |

The sixth singular value is less than 0.055% of the first for these
two-axis simulations. In the recordings it is 21.4% at mf and 22.1%
at ff. The primary unison spread was held at ±0.85 cents in both
folds. One common secondary offset moves three closely spaced
frequencies together. This experiment cannot distinguish an overly
narrow unison from limitations in bridge geometry or radiation.

## Selected settings

| Held dynamic | Secondary / primary coupling | Secondary offset | One-axis training cost | Two-axis training cost |
|---|---:|---:|---:|---:|
| pp | 0.35 | +1.5 cents | 0.8085 | 0.7945 |
| mf | 0.35 | −3 cents | 0.9686 | 0.9376 |
| ff | 0.15 | +3 cents | 1.0056 | 0.9970 |

The training score improves in all folds. The change in sign of the
offset and the different coupling ratios limit any interpretation as
a measurement of the actual piano.

## Two directions per string

This test extends the [joint bridge fit](d7-joint.md). Each string
has a primary and a perpendicular direction of motion. Only the
primary receives the hammer force and reports displacement to the
hammer. Both directions start at rest. Each has the same physical
wire mass and intrinsic loss coefficients. The second direction has
a small pitch offset, shared across all strings in a fold.

The earlier [G6 study](g6-axis.md) used a dissipative link between
the two directions. Here both directions act on the same
[moving bridge](d7-reactive.md#shared-mode) as all the other strings.
This permits energy to flow back into either direction, including
on unstruck keys.

For a secondary to primary coupling ratio r, set

```text
a = 1 / sqrt(1 + r²)
b = r a
```

Replace each normalized bridge weight w with the pair (a w, b w).
The squared norm of the bridge projection and the bridge mass stay
fixed. Both axes use the original unison's interaction time. The
force and motion projections use the same weights. The primary local
load keeps its fitted strength. The secondary local load has r² times
that strength. The readout sums the two directions with coefficients
a and b before applying the original radiation filter. This is a
single mono observation with no separately fitted gain or phase.

Include stored energy and wire dissipation on both axes in the
energy balance. The secondary share reports final storage plus
internal wire losses divided by string work over one second. It
excludes energy returned from that direction and losses in the bridge.

## Selection and validation

Use the seven Iowa Steinway B keys from B6 through F7. Withhold
each dynamic across the panel in turn. Repeat the isolated fit and
restore the joint model's adjustments and bridge settings from its
matching training rows. Keep the primary tuning, loss coefficients,
wire counts, unison spreads, hammer and board unchanged. Test all
32 combinations of four participation ratios (0.15, 0.35, 0.60, 0.85)
and eight secondary pitch offsets (±1.5, ±3, ±6 and ±12 cents).
Choose the lowest [joint training cost](d7-joint.md#what-the-fit-rewards)
among those combinations. Use one setting per fold across both
solvers, all keys and all velocities. Evaluate the original one-axis
model separately, even if it scores better on training data.

No measured component frequency enters the solver. The previous
calibration retained three effective D7 wires when holding out mf
or ff and two when holding out pp. This allows six or four D7
fundamentals respectively. The same offset for every wire and the
existing unison spreads restrict the possible spacing.

For each held dynamic and solver, pool the six neighboring strikes
in the [D7 band](d7-modes.md#method-and-reproduction). Estimate one
frequency per D7 wire direction from the simulated D7 contribution
alone using ESPRIT. Repeat with delay spans of 64 and 48 to check
sensitivity to the analysis window. The specified order forces a
number of estimates even when the signal does not support them.

Independently measure the singular values of the delay matrix of
the **summed output** and the mono recording. Normalize each strike
before pooling. The tail after three components is the norm of the
remaining singular values divided by the full norm. The sixth to
first singular value ratio checks how much independent structure
reaches the sixth direction. These are matrix diagnostics. They do
not directly measure audible levels or identify which resonances
come from strings, soundboard or room.

## Verification

The 252 isolated and one-axis control rows match every corresponding
measurement in the joint archive exactly. Across the 378 rows the
maximum full energy residual is below 2.81 × 10⁻¹⁵ J and the common
bridge residual is below 1.52 × 10⁻¹⁵ J. Maximum apparent contact gain
is below 5.56 × 10⁻¹⁷ J. Tests check sample-by-sample balance,
reciprocity across axes, silence of the secondary direction without
a bridge, training-only restoration and recovery of a synthetic
six-component signal.

The original process stopped after the pp fold. The remaining two
folds ran separately with only the completed fold skipped. The input
checksum and all board settings matched before the traces were
combined. The command below runs all three folds together.

## Reproduce

The first command summarizes the tables with NumPy. Repeating the
fit needs the original Iowa AIFFs, FFmpeg and about 400 MiB of
scratch space. Append the central cache directory to the prediction
command if the AIFFs are split across caches.

```sh
study=internal/study/prediction
python3 -B "$study/d7_polar.py"
work=$(mktemp -d)
go build -o "$work/prediction" "./$study"
GOMAXPROCS=6 "$work/prediction" -d7-polar "$study/d7-joint.csv" -steinway "$IOWA_DIR" > "$work/runs.jsonl" 2> "$work/log"
OPENBLAS_NUM_THREADS=1 python3 -B "$study/d7_polar.py" --work "$work" --iowa "$IOWA_DIR"
go test -count=1 "./$study/..."
(cd "$study" && python3 -B -m unittest test_d7_polar test_d7_joint test_d7_refit test_d7_reactive test_d7_bridge test_d7_modes)
```

Stage 0 is isolated, stage 1 is the one-axis joint fit and stage 2
is the two-axis result. The tables store measurements and settings.
Diagnostic waveforms stay in scratch space.

[Mechanics and selection](../../internal/study/prediction/physical/bridge_polar.go) ·
[Energy and reciprocity tests](../../internal/study/prediction/physical/bridge_polar_test.go) ·
[Training parameters](../../internal/study/prediction/d7_seed.go) ·
[Holdout test](../../internal/study/prediction/d7_seed_test.go) ·
[Analysis](../../internal/study/prediction/d7_polar.py) ·
[Analysis tests](../../internal/study/prediction/test_d7_polar.py) ·
[Strike measurements](../../internal/study/prediction/d7-polar.csv) ·
[Receiver modes](../../internal/study/prediction/d7-polar-modes.csv)
