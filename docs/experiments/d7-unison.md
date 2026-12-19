# Steinway B · Joint wire tension, coupling and radiation fit

**Joint fitting helps a loud direct D7 strike but leaves the main
sympathetic ringing problem unresolved.** Compared with the
[sequential fit](d7-complexity.md), whole-note error drops 4.42% on
that strike and 0.12% across the seven keys. The weak components gain
some structure. D7 rings even more quietly after a neighboring ff
strike, falling 15.71 dB short of the recorded relative level.

The bounded search kept the previous coupling and radiation in every
split and made small changes to wire tensions. It found little evidence
that the earlier order of fitting was the main limitation. Keep the
isolated reference and leave playback unchanged.

The [energy audit](d7-energy.md) follows the same strikes through
the moving bridge, D7 wires and acoustic output.

## Held predictions

Whole-note error averages the normalized mono and stereo-power spectral
distances over one second. Lower is better.

| Held strikes | Sequential | Joint | Change |
|---|---:|---:|---:|
| All keys, pp | 1.10561 | 1.10668 | +0.10% |
| All keys, mf | 0.67348 | 0.67348 | Unchanged |
| All keys, ff | 0.66966 | 0.66572 | −0.59% |
| All keys, all dynamics | 0.81625 | 0.81529 | −0.12% |
| D7 struck directly, ff | 0.62778 | 0.60003 | −4.42% |
| Six neighbors, ff | 0.67664 | 0.67666 | +0.004% |

Eight of 42 predictions improve, 14 remain unchanged and 20 worsen.
The two predictions for the single loud D7 recording account for
more than the net improvement. Other strikes offset part of that gain.
Mean error falls 0.06% in Modal and 0.18% in DWG. It remains 6.80%
above the isolated reference and above the earlier coupling-only
fit, which scored 0.80534.

### What changes at ff?

| D7 measure | Sequential | Joint |
|---|---:|---:|
| Direct strike, main peak error | 11.00 Hz | 11.20 Hz |
| Direct strike, D7 band decay error | 0.50 dB | 0.14 dB |
| Neighbors, D7 band decay error | 3.09 dB | 2.23 dB |
| Neighbors, D7 shape error | 0.693 | 0.631 |
| Neighbors, D7 level relative to struck key | −48.87 dB | −50.26 dB |

The recorded relative level is −34.56 dB. The normalized spectrum
and decay match more closely while the relative level moves another
1.39 dB away. The optimizer sees this tradeoff on the training data.
In the ff holdout the weighted level penalty increases by 0.01675.
The shape, sympathetic decay and complexity penalties together
decrease by 0.02218, enough to offset it.

### Do the weaker components recover?

Use the six neighboring strikes for each held dynamic. The frequency
span comes from simulated D7 motion. The other diagnostics measure
structure in the summed output. Values are Modal / DWG.

| Held | Diagnostic | Sequential | Joint | Recording |
|---|---|---:|---:|---:|
| mf | Span in Hz | 26.08 / 26.04 | 26.08 / 26.04 | 26.67 pooled |
| mf | Residual after three | 35.60% / 35.40% | 35.60% / 35.40% | 51.99% |
| mf | Sixth / first | 12.10% / 12.06% | 12.10% / 12.06% | 21.39% |
| ff | Span in Hz | 13.43 / 13.48 | 13.18 / 13.23 | 26.67 pooled |
| ff | Residual after three | 7.81% / 7.89% | 10.70% / 10.81% | 43.41% |
| ff | Sixth / first | 1.75% / 1.80% | 3.03% / 3.08% | 22.14% |

The [reference span](d7-modes.md#when-another-key-is-struck) pools mf
and ff. The estimates shift by less than 0.001 Hz when changing the
delay span from 64 to 48 samples. The ff group remains about half
as wide as the pooled reference. Its residual rises even though the
group narrows slightly, so total width alone does not explain the
weak components.

## Selected settings

Wire offsets are cents relative to each split's original group
reference. Ratios are secondary over primary. The table compares
separate fits with one dynamic held out across all seven keys.

| Held | Previous offsets | Joint offsets | Coupling, radiation | Training score, previous → joint |
|---|---|---|---|---:|
| pp | −7.500, −1.125 | −7.875, −1.125 | 0.60, −0.35 | 0.99658 → 0.99536 |
| mf | −6.000, +0.9375, +10.125 | −6.000, +0.9375, +10.125 | 0.60, +0.35 | 1.11266 → 1.11266 |
| ff | −5.625, +0.5625, +1.500 | −5.4375, +0.1875, +1.500 | 0.35, +0.35 | 1.19269 → 1.18759 |

The projection angle ranges remain 11.67° for coupling and 38.58°
for radiation. The two three-wire fits still disagree on spread,
16.125 versus 6.9375 cents. When ff is withheld, the new fit gives
a 10.75% residual on mf training strikes and 10.76% on held ff
strikes, averaged across solvers. When mf is withheld the corresponding
results are 35.51% and 35.50%. The larger difference remains between
calibrations with different inherited mechanics and training data.

## Calibration design

### What changes

Start with the [complexity study](d7-complexity.md). For each split,
restore the training-only winner with both projections free. The earlier
fit first chose the D7 wire tensions and then froze them while fitting
the projections. The joint search scores each complete configuration
with the same objective, including the complexity penalty.

* Vary the individual D7 wire pitches within ±12 cents of the inherited
  group reference. Apply each [tension ratio](d7-tension.md#tension-and-inharmonicity)
  to both polarizations, updating frequency and inharmonicity together.
* Vary the mechanical coupling and radiation ratios over the same
  [six by eleven grid](d7-direction.md#selection-and-validation). One
  projection pair applies across the seven keys.
* Retain the hammer, masses, bridge resonance, damping, local load,
  polarization pitch offsets, other keys' tunings and board response.
  As before, D7 has two effective wires with pp withheld and three with
  mf or ff withheld.

### Search

Score the previous solution first. Enumerate sorted pitch combinations
on a six-cent grid, including coincident wires. For each of the 15
two-wire or 35 three-wire combinations, try the previous projection
and a pair of projections sampled deterministically from the grid.
At zero-based combination index i, use coupling index (i + 1) mod 6
and radiation index (4i + 1) mod 11 in ascending ratio order.

Refine the best configuration at steps of 3, 1.5, 0.75, 0.375 and
0.1875 cents. At each step try moving one wire, translating all wires,
moving the outer wires apart or together, and moving to adjacent grid
points on one or both projections. Also try width changes together
with simultaneous moves in both projections. Sort the pitches, reject
out-of-range settings and skip repeats. Keep the best improvement
at each step, retaining the incumbent on ties.

This is a bounded search. It can escape some local minima but cannot
establish the global optimum. It also gives the optimizer another
opportunity to adjust tensions under the new objective. The comparison
cannot separate the benefit of that adjustment from the benefit of
moving all parameters together.

### Validation

Hold one dynamic out across the entire Iowa Steinway B panel, B6 to
F7. Each evaluation uses 28 training predictions, two available
dynamics for each of seven keys in Modal and DWG. All velocities and
both solvers share the selected mechanics within each split. The
42 held predictions cover 21 distinct recordings.

Use the [same complexity cost](d7-complexity.md#measuring-complexity)
and weight of 0.125. Only eligible mf and ff neighboring strikes
contribute to this term. The training code uses the summed output.
It has no targets for individual component frequencies, and the ratio
of the sixth singular value to the first remains a separate diagnostic.
Neither matrix measure is a loudness estimate.

## Verification

All 630 control rows reproduce the earlier measurements exactly
after mapping the sequential stage number. The 126 new rows bring
the total to 756. An independent NumPy SVD matches the Go complexity
calculation across 24 pooled training groups within 2.44 × 10⁻¹⁴.
The maximum absolute energy residual is below 2.87 × 10⁻¹⁵ J, the
common bridge residual below 1.52 × 10⁻¹⁵ J and apparent contact
energy gain below 5.56 × 10⁻¹⁷ J.

Tests cover training-only restoration, changes requiring simultaneous
moves, search bounds, ties, held exclusions, the wire tension law and
shared settings across velocities and solvers. No listening test was
conducted.

## Reproduce

The first command summarizes the tables with NumPy. Repeating the fit
requires the Iowa AIFFs, FFmpeg and about 800 MiB of scratch space.
Append the central directory to the prediction command if the AIFFs
are split across caches.

```sh
study=internal/study/prediction
python3 -B "$study/d7_unison.py"
work=$(mktemp -d)
go build -o "$work/prediction" "./$study"
GOMAXPROCS=9 "$work/prediction" -d7-unison "$study/d7-complexity.csv" -steinway "$IOWA_DIR" > "$work/runs.jsonl" 2> "$work/log"
OPENBLAS_NUM_THREADS=1 python3 -B "$study/d7_unison.py" --work "$work" --iowa "$IOWA_DIR"
go test -count=1 "./$study/..."
(cd "$study" && python3 -B -m unittest discover -p 'test_d7_*.py')
```

Stages 0 through 3 are the isolated, joint bridge, two-polarization
and wire tension controls. Stage 4 reproduces stage 9 of the previous
complexity experiment. Stage 5 is the joint unison calibration.
Wire1 through Wire3 are offsets in cents. Tension1 through Tension3
are ratios relative to the original tensions of the respective wires.
BridgeRatio and RadiationRatio give the two projections.

[Search](../../internal/study/prediction/physical/bridge_unison.go) ·
[Tests](../../internal/study/prediction/physical/bridge_unison_test.go) ·
[Analysis](../../internal/study/prediction/d7_unison.py) ·
[Analysis tests](../../internal/study/prediction/test_d7_unison.py) ·
[Strike measurements](../../internal/study/prediction/d7-unison.csv) ·
[Receiver modes](../../internal/study/prediction/d7-unison-modes.csv)
