# Steinway B · Fitting the complexity of sympathetic D7 ringing

**The original scoring rule explains part of the missing structure.**
When both coupling and radiation are free, adding the complexity term
brings out the weaker components and reduces variation in the chosen
coupling. At ff the new fit still produces only about 8% residual
structure against 43% recorded. D7 rings too quietly after neighboring
strikes. Keep the previous coupling-only fit as the best directional
comparison for whole-note error and leave playback unchanged.

The [joint unison study](d7-unison.md) lets wire tensions move
together with both projections under this objective.

## Held predictions

Compare the same search with and without a penalty for the difference
in the fraction of the delay matrix norm remaining after three
components. Below, **both** means that the fit may change both the
bridge projection and the radiation projection. The whole-note error
averages normalized mono and stereo-power spectral distances over
one second. Lower is better.

| Free settings | Previous error | With complexity | Change |
|---|---:|---:|---:|
| Coupling | 0.80534 | 0.80534 | Unchanged |
| Radiation | 0.80915 | 0.81670 | +0.93% |
| Both | 0.81456 | 0.81625 | +0.21% |

Across 21 recordings evaluated with both solvers, the combined fit
improves 12 predictions, worsens 16 and leaves the 14 pp predictions
unchanged. Error increases by 0.18% in Modal and 0.23% in DWG.
For direct D7 strikes it falls 0.94%. The isolated reference scores
0.76337 across all seven keys.

### Do the weaker components return?

These measurements use the combined fit. The residual after three
components and the sixth-to-first singular value ratio describe the
**summed output** after neighboring strikes. The latter was excluded
from fitting. Values are percentages, shown as Modal / DWG.

| Held | Diagnostic | Previous | With complexity | Recorded mono |
|---|---|---:|---:|---:|
| mf | Residual after three | 19.09 / 18.34 | 35.60 / 35.40 | 51.99 |
| mf | Sixth / first | 1.46 / 1.43 | 12.10 / 12.06 | 21.39 |
| ff | Residual after three | 2.14 / 2.14 | 7.81 / 7.89 | 43.41 |
| ff | Sixth / first | 0.30 / 0.30 | 1.75 / 1.80 | 22.14 |

At mf the new combined fit selects the earlier coupling-only solution.
At ff the sixth component is still very weak. The six frequencies
estimated from D7 motion span 26.08 / 26.04 Hz at mf and only
13.43 / 13.48 Hz at ff. The [pooled recording](d7-modes.md#when-another-key-is-struck)
spans 26.67 Hz. Changing the delay span from 64 to 48 samples moves
the new combined estimates by less than 0.001 Hz.

### Why the loud holdout matters

The same mechanics produce almost the same residual at both playing
levels **within** each split. The table compares the new combined
fit on the one eligible training dynamic and on the held dynamic,
averaged across solvers.

| Held | Training dynamic | Training residual | Held residual | D7 wire spread |
|---|---|---:|---:|---:|
| mf | ff | 35.51% | 35.50% | 16.125 cents |
| ff | mf | 7.85% | 7.85% | 7.125 cents |

The fit that predicts loud strikes poorly already has low complexity
on medium training strikes. The change across splits is much larger
than the change with velocity under fixed mechanics. The narrower
[inherited unison](d7-tension.md#fitted-wire-settings) is one possible
cause. Other inherited settings also change, so this test cannot
attribute the effect to wire spacing alone.

### Level and decay tradeoff

| Mean absolute error, combined fit | Previous | With complexity |
|---|---:|---:|
| Main peak, all predictions | 4.68 Hz | 4.68 Hz |
| Main decay, all predictions | 5.29 dB | 5.19 dB |
| D7 decay, direct strikes | 2.74 dB | 2.04 dB |
| D7 decay, neighboring mf and ff | 6.19 dB | 3.62 dB |
| D7 relative level, neighboring mf and ff | 7.91 dB | 10.19 dB |

At ff, D7 rings 48.87 dB below the struck key on average, compared
with 45.29 dB previously and 34.56 dB in the recordings. The new
term rewards structure after normalization, so the model can match
the pattern more closely while losing level.

## Are the parameters more consistent?

Each cell gives the mechanical and radiation ratios for the combined
fit. Both projections use one setting per training split.

| Held | Previous | With complexity | Training cost with penalty, old → new | Held whole-note error, old → new |
|---|---|---|---:|---:|
| pp | 0.60, −0.35 | 0.60, −0.35 | 0.99658 → 0.99658 | 1.10561 → 1.10561 |
| mf | 0.60, 0 | 0.60, 0.35 | 1.12536 → 1.11266 | 0.66535 → 0.67348 |
| ff | 0.05, −1 | 0.35, 0.35 | 1.19795 → 1.19269 | 0.67273 → 0.66966 |

The mechanical angle range narrows from 28.10° to 11.67° and the
radiation range from 45.00° to 38.58°. The pp split still selects
the opposite radiation polarity. With only coupling free, every
selection stays unchanged. With only radiation free, the mf holdout
changes from −0.35 to 0.60 and the angle range grows from 19.29°
to 30.96°. Consistency improves only in the combined fit.

## Calibration design

Start at the [individual wire tensions](d7-tension.md). Keep the
[directional study](d7-direction.md) unchanged except for scoring.
Use the same 66 combinations of mechanical coupling and radiation
per training split. Compute both scores from each simulation, then
select with coupling free, radiation free or both free. Each selected
setting is shared by all seven keys, velocities and both solvers in
that split. No new string or bridge parameters enter the simulation.

### Measuring complexity

Use the six neighboring keys to measure D7 ringing without direct
hammer contact on D7. At each available training dynamic other than
pp, pool the neighboring strikes for the recorded mono signal and
separately for the summed output of each solver. Soft neighbors can
approach the recording floor. They and direct D7 strikes retain their
original contributions to the objective and have no complexity cost.

Follow the [D7 analysis](d7-modes.md#method-and-reproduction). Mix the
signal down around 2375 Hz, low-pass at 45 Hz, take 160 observations
at 200 Hz starting at 100 ms and normalize each strike to unit norm.
Stack the 64-sample delay vectors from all six strikes in one matrix.
If its singular values are s₁ ≥ s₂ ≥ …, use

```text
tail3 = sqrt(sum of sᵢ² for i > 3 / sum of all sᵢ²)
score = previous score + 0.125 × mean(abs(model tail3 − recorded tail3))
```

The mean gives equal weight to eligible training dynamics and solvers.
The penalty matches the weight of the previous neighboring D7 shape
term. It penalizes excess and missing complexity equally. No weight
was selected on the held recordings. The training signals use the
standard 155 Hz high-pass twice. The held diagnostics keep the original
unfiltered stereo recordings summed to mono.

The fraction left after three components measures structure beyond
three damped complex exponentials. It can also respond to other
resonances and recording noise. The sixth-to-first singular value
ratio stays outside the objective as a separate diagnostic. Both
statistics come from the same matrix and neither directly measures
perceived loudness.

### Comparing settings

Withhold pp, mf and ff in turn across all keys. For each fitted ratio
r, measure variation across the three splits by the range of arctan(r)
in degrees. This is the angle of the normalized two-axis projection.
The held dynamics change which data are available. They also change
the inherited tuning, axis separation and bridge settings, so a change
in fitted ratios cannot be attributed solely to playing dynamics.
The pp split retains two effective D7 wires and the others have three.

## Verification

The 1,260 rows include 882 controls that exactly reproduce all
corresponding fields from the directional study. The Go calculation
uses the real symmetric representation of the complex delay covariance.
An independent NumPy singular value decomposition reproduces the
filtered training targets within 10⁻⁹ and all 56 pooled model
measurements within 7.2 × 10⁻¹⁴. The filtered targets are 52.64% at
mf and 43.41% at ff.

The largest absolute energy balance residual is below 2.87 × 10⁻¹⁵ J.
The common bridge residual stays below 1.52 × 10⁻¹⁵ J and apparent
contact energy gain below 5.56 × 10⁻¹⁷ J. These measurements do not
include a listening test.

## Reproduce

The first command summarizes the tables with NumPy. Repeating the fit
requires the Iowa AIFFs, FFmpeg and about 1.3 GiB of scratch space.
Append the central directory to the prediction command if the AIFFs
are split across caches.

```sh
study=internal/study/prediction
python3 -B "$study/d7_complexity.py"
work=$(mktemp -d)
go build -o "$work/prediction" "./$study"
GOMAXPROCS=6 "$work/prediction" -d7-complexity "$study/d7-tension.csv" -steinway "$IOWA_DIR" > "$work/runs.jsonl" 2> "$work/log"
OPENBLAS_NUM_THREADS=1 python3 -B "$study/d7_complexity.py" --work "$work" --iowa "$IOWA_DIR"
go test -count=1 "./$study/..."
(cd "$study" && python3 -B -m unittest discover -p 'test_d7_*.py')
```

Stages 0 through 6 reproduce the previous controls. Compare stages
4, 5 and 6 to stages 7, 8 and 9 respectively for coupling, radiation
and both. TrainTail3 and TargetTail3 repeat the pooled measurements on
the eligible training rows. TailCost includes the factor needed to
average it over all 28 training rows per stage. Stages below 3 and
excluded strikes carry zeros in all three fields.

[Complexity measure](../../internal/study/prediction/physical/bridge_complexity.go) ·
[Tests](../../internal/study/prediction/physical/bridge_complexity_test.go) ·
[Analysis](../../internal/study/prediction/d7_complexity.py) ·
[Analysis tests](../../internal/study/prediction/test_d7_complexity.py) ·
[Strike measurements](../../internal/study/prediction/d7-complexity.csv) ·
[Receiver modes](../../internal/study/prediction/d7-complexity-modes.csv)
