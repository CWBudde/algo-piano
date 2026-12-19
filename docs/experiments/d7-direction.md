# Steinway B · Polarization-dependent bridge coupling and radiation

**Changing the bridge coupling alone gives the best prediction across
the seven keys.** It reduces whole-note error by 1.50% against the
[wire tension fit](d7-tension.md). At mf it brings out the weaker
D7 components and improves sustain. At ff the selected coupling
stays unchanged and those components remain weak. Keep this result
as a research comparison. Error is still 5.50% above the isolated
reference, and playback is unchanged.

The [complexity study](d7-complexity.md) tests how much the training
objective influences the secondary contribution to the output.

## Held predictions

Mean whole-note error averages the normalized mono and stereo-power
spectral distances over one second. Lower is better. Each column
uses the same recordings for evaluation. Each row for pp, mf or ff
holds that dynamic out of training across the entire panel.

| Held strikes | Isolated | Previous | Coupling only | Radiation only | Both |
|---|---:|---:|---:|---:|---:|
| pp | 1.0069 | 1.1268 | **1.0938** | 1.1153 | 1.1056 |
| mf | 0.6662 | 0.6773 | 0.6735 | **0.6610** | 0.6654 |
| ff | 0.6169 | 0.6488 | **0.6488** | 0.6511 | 0.6727 |
| All | 0.7634 | 0.8176 | **0.8053** | 0.8091 | 0.8146 |
| Change against previous | −6.63% | — | −1.50% | −1.03% | −0.37% |

Bold marks the lowest error among the three new fits. Coupling alone
improves 22 predictions, worsens six and leaves all 14 ff predictions
unchanged. Its mean improvement is 1.69% in Modal and 1.29% in DWG.
Soft strikes account for about 90% of the total reduction. Averaging
only mf and ff, coupling improves error by 0.29% and radiation by
1.05%. The combined fit increases it by 0.91%.

For direct D7 strikes, the combined fit reduces error by 4.13% overall.
The soft strike accounts for the gain. At mf and ff the direct D7
errors increase by 0.36% and 2.95% respectively.

### Sustain and transfer

| Mean absolute error in dB | Previous | Coupling only | Radiation only | Both |
|---|---:|---:|---:|---:|
| Main-band decay, all strikes | 6.03 | 5.60 | 5.90 | 5.29 |
| D7 decay, direct mf | 5.43 | 4.06 | 5.39 | 4.72 |
| D7 decay, neighboring mf and ff strikes | 6.36 | 4.65 | 6.66 | 6.19 |
| Relative D7 level, neighboring mf and ff strikes | 8.65 | 9.04 | 7.44 | 7.91 |

Coupling improves how long D7 rings after another key is struck.
It also increases the error in how loud that ringing is compared with
the struck key. Radiation alone gives the closest level match, with a
cost in decay accuracy.

## Do the weaker components reach the output?

Use the [two-axis measurement procedure](d7-polar.md#selection-and-validation)
on the six neighboring strikes. The frequency span comes from the
D7 contribution. The other columns describe the summed mono output.
The tail is the fraction of the delay matrix norm remaining after three
components. The last column reports the
ratio of the sixth singular value to the first. These are measures of
signal structure. Neither establishes perceived loudness.

| Held | Setting | Span in Hz, Modal / DWG | Tail after three, Modal / DWG | Sixth / first, Modal / DWG |
|---|---|---:|---:|---:|
| mf | Previous | 25.38 / 25.35 | 25.21% / 24.55% | 8.39% / 8.30% |
| mf | Coupling only | 26.08 / 26.04 | 35.60% / 35.40% | 12.10% / 12.06% |
| mf | Radiation only | 25.38 / 25.35 | 5.68% / 5.86% | 0.59% / 1.10% |
| mf | Both | 26.08 / 26.04 | 19.09% / 18.34% | 1.46% / 1.43% |
| mf | Recording | 26.67 pooled | 51.99% | 21.39% |
| ff | Previous and coupling only | 13.30 / 13.35 | 1.30% / 1.31% | 0.29% / 0.30% |
| ff | Radiation only | 13.30 / 13.35 | 0.36% / 0.37% | 0.06% / 0.06% |
| ff | Both | 13.27 / 13.32 | 2.14% / 2.14% | 0.30% / 0.30% |
| ff | Recording | 26.67 pooled | 43.41% | 22.14% |

The [recorded span](d7-modes.md#when-another-key-is-struck) pools mf
and ff. Even the close mf span hides a frequency mismatch. In Modal
the top pair sits at 2386.27 and 2389.93 Hz, below the recorded
2389.68 and 2393.65 Hz. Changing the delay span from 64 to 48 shifts
the mf and ff estimates by less than 0.006 Hz. The pp fit retains
only two effective wires, so it cannot produce three wire pairs.

### What the fit selected

Each cell gives the mechanical ratio b and the radiation ratio a.
The settings describe independent fits with different training data.
They do not imply that the piano changes its geometry with dynamics.

| Held | Previous (b, a) | Coupling only | Radiation only | Both |
|---|---|---|---|---|
| pp | 0.35, 0.35 | 0.60, 0.35 | 0.35, 0 | 0.60, −0.35 |
| mf | 0.35, 0.35 | 0.60, 0.35 | 0.35, −0.35 | 0.60, 0 |
| ff | 0.15, 0.15 | 0.15, 0.15 | 0.15, 0 | 0.05, −1 |

At mf the coupling-only fit increases the secondary share of string
work from 13.07% to 19.64% across the panel. The combined fit sends
the same energy into that direction but removes its direct contribution
to the output. It still influences the primary through the bridge.
At ff the combined fit chooses the lowest coupling searched. Its
secondary share falls from 1.21% to 0.16%. These shares count final
storage and internal dissipation on the secondary axes divided by
the work delivered to all strings.

| Held | Previous training cost | Coupling only | Radiation only | Both |
|---|---:|---:|---:|---:|
| pp | 0.96314 | 0.95989 | 0.95655 | 0.94845 |
| mf | 1.11573 | 1.10278 | 1.10437 | 1.09445 |
| ff | 1.15430 | 1.15430 | 1.13824 | 1.13482 |

The combined fit minimizes training cost in every split. On the
held loud strikes whole-note error rises 3.70%. The training objective
measures broad spectral agreement, decay, level and D7 band shape.
It never requires six independent contributions to survive in the
output. A good score can therefore coexist with a weak sixth component.

## How the two projections work

The [previous calibration](d7-tension.md) uses the same ratio for
the secondary local load, the shared bridge and the summed output.
This test freezes the local load and separates the other two roles.
Each ratio describes the secondary contribution relative to the primary.
Both use the same normalized projection

```text
u(r) = (1, r) / sqrt(1 + r²)
```

* **Bridge coupling** uses u(b) to weight the two directions of each
  unison in the [shared bridge solve](d7-reactive.md). The same
  weights act on incident and reflected waves. Rotating the projection
  preserves reciprocity and the squared norm of the bridge weights.
  The secondary direction still receives energy through the bridge alone.
* **Radiation** uses u(a) to sum the two signals before the existing
  board filter. A negative a reverses the secondary contribution.
  A zero a hides it at the output while leaving both directions active
  mechanically. This is a linear observation of string motion.
  It cannot represent different frequency responses or propagation
  delays for the two directions.

The ratio in the local load stays at its original value, with the
secondary strength scaled by its square. The hammer, masses, bridge
resonance, string tensions, polarization pitch differences, damping
coefficients and board filter all retain their previous settings.

### Selection and validation

Withhold one dynamic across all seven Iowa Steinway B keys, B6 to F7.
Restore the previous mechanics from training rows for that split.
Use the [same training objective](d7-tension.md#search-and-scoring),
including D7 spectral shape, with the same exclusions for soft
neighboring strikes. Fit a single pair of ratios per split across
keys, dynamics, Modal and DWG.

| Parameter | Values searched |
|---|---|
| Bridge b | 0.05, 0.15, 0.35, 0.60, 1, 2 |
| Radiation a | −4, −2, −1, −0.35, 0, 0.15, 0.35, 0.60, 1, 2, 4 |

For each of the 66 pairs, evaluate 28 training predictions. From
the same search take the minimum with only b free, with only a free,
and with both free. Include the old setting and keep it on ties.
The held test uses 21 recordings evaluated in both solvers.
The 42 predictions share the same 21 recording targets.

## Verification

All 504 previous control rows match the corresponding archived
measurements exactly. The 378 new rows bring the total to 882.
With coupling fixed, changing radiation preserves every energy term
exactly. Across all rows the maximum absolute total energy residual is
below 2.87 × 10⁻¹⁵ J, the common bridge residual below 1.52 × 10⁻¹⁵ J
and the apparent contact energy gain below 5.56 × 10⁻¹⁷ J.

The tests cover training-only restoration, normalized projections,
polarity cancellation, energy transfer in both solvers and selection
with one or both ratios free. The analysis checks fixed mechanics,
held exclusions, energy invariance and training minima. No listening
test was conducted.

## Reproduce

The first command reads the archived tables with NumPy. Repeating
the calibration requires the Iowa recordings, FFmpeg and about 900 MiB
of scratch space. If the AIFFs are split across caches, append the
central directory to the prediction command.

```sh
study=internal/study/prediction
python3 -B "$study/d7_direction.py"
work=$(mktemp -d)
go build -o "$work/prediction" "./$study"
GOMAXPROCS=6 "$work/prediction" -d7-direction "$study/d7-tension.csv" -steinway "$IOWA_DIR" > "$work/runs.jsonl" 2> "$work/log"
OPENBLAS_NUM_THREADS=1 python3 -B "$study/d7_direction.py" --work "$work" --iowa "$IOWA_DIR"
go test -count=1 "./$study/..."
(cd "$study" && python3 -B -m unittest discover -p 'test_d7_*.py')
```

Stages 0 through 3 are the isolated, joint, two-axis and tension
controls. Stages 4, 5 and 6 fit coupling only, radiation only and
both respectively. Ratio retains the original local setting.
BridgeRatio and RadiationRatio give b and a.

[Calibration](../../internal/study/prediction/physical/bridge_direction.go) ·
[Mechanics tests](../../internal/study/prediction/physical/bridge_direction_test.go) ·
[Analysis](../../internal/study/prediction/d7_direction.py) ·
[Analysis tests](../../internal/study/prediction/test_d7_direction.py) ·
[Strike measurements](../../internal/study/prediction/d7-direction.csv) ·
[Receiver modes](../../internal/study/prediction/d7-direction-modes.csv)
