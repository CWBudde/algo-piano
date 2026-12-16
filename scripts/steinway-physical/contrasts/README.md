# Removing invisible DWG search directions

The [parameter audit](../../../docs/parameterization.md) found three
gain directions invisible to the anchor objective in the linear regime
and one redundant tuning direction in the treble search. To enable the
reduced coordinates, set `DWG_CONTRASTS=1` when applying
[`physical patch refine`](../../../internal/study/physical/patch.go) in the
[existing isolated build sequence](../full-range/README.md#reproduce-the-fits).
[`physical patch attack`](../../../internal/study/physical/patch.go) detects that choice in its input.
With the variable unset the scripts reproduce the historical solver.
No playback code or coefficient format changes.

| Pass | Historical coordinates | Reduced coordinates |
|---|---:|---:|
| Joint | 6 loss controls + 3 frequencies + 9 gains = 18 | 6 loss controls + 3 frequencies + 6 gain contrasts = 15 |
| Attack | Joint + shared shift + 9 phases = 28 | 6 loss controls + center + 2 tuning contrasts + 6 gain contrasts + 9 phases = 24 |

## What is preserved?

For a given strike, multiplying all three string forces by the same
positive factor leaves normalized spectral frames and decay ratios
unchanged away from nonlinearities and numerical floors. A change in one
layer's absolute scale can still change interpolation with the next
layer. The new search represents two independent log gain differences per
strike. All old ratios remain reachable. After choosing the winner, the
solver explicitly sets each anchor to its target first-200-ms RMS at 48 kHz,
computes the phase of each complex inner product between adjacent layers,
then regenerates the 44.1 and 48 kHz adjustment tables for velocities 1–127.
The previous joint pass retained angles from the input forces.

The [coordinate map](coordinates.go.in) uses the centered plane in three
dimensions. The projection of the old box with half widths `r[i]` permits
exactly those centered offsets whose pairwise differences have magnitudes
at most `r[i]+r[j]`. This follows by intersecting the three permissible
intervals for a common translation. Map each ray from the center of the
two-dimensional search square to the corresponding ray on that plane,
scaling the edge to its furthest allowed point. For gains all three half
widths are 2.

For tuning, divide each string's shift by its original shared-shift limit.
The three local half widths in these units can differ. The intersection
above gives the feasible interval of common local translation. Expanding
it by the shared ±1 shift gives the exact range of possible centers.
Mapping the third search variable to that interval preserves reachable
pitch triples, including the wider bounds on MIDI 107 and 108. The CMA-ES
sampling distribution changes even though the domain is preserved.

## Checks

From the repository root, run `bash scripts/steinway-physical/contrasts/test.sh`.
The deterministic test covers 5,000 cases, including 1,000 boundary cases.
It reconstructs the original gain ratios and frequency shifts and checks
that points in the reduced pitch space obey the old limits.

For the paired run, supply an absolute directory of the
[prepared Meta Upright strikes](../full-range/README.md#kawai-grand-and-meta-upright)
named `I<key>-<layer>.wav`, with three layers numbered 0–2 per key,
48 kHz mono PCM16 and at least two seconds per strike.

```sh
export WORK=$(mktemp -d "$HOME/.cache/piano-contrasts.XXXXXXXX")
export TAKES=/absolute/path/to/Meta/src
bash scripts/steinway-physical/contrasts/compare.sh
go run ./cmd/studies physical contrast-check "$WORK"
```

The paired run uses the production Meta coefficients as a common starting
point. Each pass gets 12 generations with population 12, twice with
different seeds. The second seed adds 1,000 to the first. Every result
receives a separate evaluation of the three strikes and a sweep over all
127 nonzero velocities at both sample rates. The checker verifies the
velocity gates, the maximum 0.25 dB anchor deviation at 48 kHz and the
phase and gain tables of the reduced solver. These short runs exercise
both solvers on recorded notes. They measure training fit only.

## Results

The historical and reduced solvers each ran eight fits. The following
table gives the pass-specific objective summed over three velocities.
Compare within a row because the attack pass changes weights.

| MIDI | Pass | Start | Historical, seeds 1 / 2 | Reduced, seeds 1 / 2 |
|---|---|---:|---:|---:|
| 36 | Joint | 1.76116 | 1.76116 / 1.76116 | 1.76116 / 1.76116 |
| 47 | Joint | 1.36678 | 1.36678 / 1.36678 | 1.36678 / 1.36678 |
| 84 | Attack | 3.85059 | 3.85059 / 3.85059 | 3.85059 / 3.85059 |
| 108 | Attack | 6.54562 | 6.50891 / 6.44033 | 6.54562 / 6.54562 |

The independent two-second linear spectral error on MIDI 108 averaged
0.37794 and 0.36563 across the three anchors for the two historical runs,
versus 0.37724 for both reduced runs. On the other keys, mean spectral
errors differed by less than 0.000001. All 16 runs passed the level gates.
The smallest adjacent increase was 0.08356 dB and the absolute anchor
error rounded to zero at four decimal places. Every reduced fit passed
the phase check. Comparing generated Go sources with the original scripts
at `7075db1` confirmed byte-identical historical passes with the option off.

**Keep the new search experimental.** Removing the unobservable directions
worked algebraically. It did not improve convergence in this small,
short-budget sample. Both searches retained three already optimized
starting keys and the historical search improved C8. The size of this
sample and the short run leave the effect on longer fits open.
