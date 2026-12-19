# Steinway G6 · Two directions of vibration per string

Can energy transferred at the bridge explain the [soft G6 recovery](soft-g6.md)
without the large hammer clearances seen in the [mass study](g6-mass.md)?

## Physical model

The hammer drives three wires in one direction. Each wire has an
orthogonal partner that starts at rest. At the bridge, the incident
motions `u` and `v` receive equal and opposite corrections proportional
to their difference. This preserves common motion and dissipates part
of the differential motion. Energy can flow back to the struck axis.
The microphone model sums the primary signal and a fixed fraction of
the secondary signal before applying the original soundboard response.

The [implementation](../../internal/study/prediction/physical/g6_axis.go)
adapts the [earlier waveguide junction](../../scripts/steinway-physical/decay-study/coupling_axis.go.in)
to both solvers. For a waveguide round trip the difference shrinks by
`exp(−2r/f)` for exchange rate r and primary wire frequency f. The modal
implementation normalizes the endpoint projection by its squared norm
and doubles the weak-coupling rate because the correction acts on one
quadrature. The two solvers can differ in their effective transfer rates.
This is a dissipative bridge approximation with one junction per wire.
The pre-existing common bridge feedback stays at its fitted value of zero.

[Tests](../../internal/study/prediction/physical/g6_axis_test.go) check the
junction's contraction, energy transfer to the second axis, unchanged
hammer load when varying radiation and exact bypass. With identical
axes and equal radiation the summed response to a prescribed impulse
matches the single-axis control within numerical tolerance.

## Test design

Keep the original hammer, nominal speeds, primary pitches and damping.
Cross the following settings. A single set applies to all wires, both
solvers and every velocity.

| Parameter | Values |
|---|---|
| Exchange rate | 0.45, 2, 6 per second |
| Secondary pitch relative to each wire | −2, 0, +2 cents |
| Secondary loss multiplier on base, slope and filter weight | 0.35, 1 |
| Secondary radiation amplitude relative to primary | 0, 0.5, 1 |

A zero radiation coefficient isolates the mechanical return path. The
separate single-axis control disables exchange. Search the same 37 wire
geometries for each of the 54 settings and the control. Select using only
mf and ff, then evaluate pp. The objective normalizes each strike to its
own first 200 ms RMS, preserving the within-strike change independently
of constant recording gain. The pp take has informed earlier experiments,
so this is an exploratory test on one recording.

## Results

All 54 two-axis settings selected at least one 160 µm gap on the full
grid. With the limit reduced to 80 µm, every training-selected geometry
predicted a fade in both solvers during the measured recovery. Even the
largest change was −3.97 dB against the recorded **+16.26 dB**.

| Geometry search | Single-axis training loss | Two-axis training loss | Two-axis gaps, µm | pp modal change, dB | pp DWG change, dB |
|---|---:|---:|---|---:|---:|
| Simultaneous | 0.495904 | 0.474134 | 0, 0, 0 | −9.46 | −9.55 |
| Up to 80 µm | 0.494669 | 0.472981 | 80, 0, 80 | −10.72 | −10.86 |
| Up to 160 µm | 0.493790 | 0.468528 | 0, 0, 160 | −8.05 | −7.07 |

All three training winners used the weakest tested exchange (0.45/s),
no pitch split and 35% secondary damping coefficients. Relative radiation
amplitude was 0.5 for the first two and 1 for the last. With equal damping
the best full-grid score was 0.493792, essentially the single-axis score.
With direct secondary radiation disabled the best was 0.480522 at 6/s,
but it still predicted a fade (−7.79 and −7.02 dB).

### Soft prediction with the full grid

| Metric | Single axis | Two axes |
|---|---:|---:|
| Training loss | 0.493790 | 0.468528 |
| pp attack error | 0.6920 | 0.7965 |
| pp sustain error, equal frame weight | 0.8710 | 1.1262 |
| pp sustain error, pooled | 0.5185 | 0.7449 |
| pp sustain error against channel power | 0.8182 | 1.0438 |
| pp fundamental change, 299–427 ms, modal | +0.81 dB | −8.05 dB |
| pp fundamental change, 299–427 ms, DWG | +4.12 dB | −7.07 dB |

Errors average the two solvers. Training improved 5.1% while soft sustain
error increased 29.3%. The fitted geometry reversed the strike order.
Previously the highest wire touched first (160, 160, 0 µm). Now the two
lower wires touch first. The comparison therefore measures the combined
effect of the extra axis and refitting geometry. With simultaneous contact,
where geometry stays fixed, the training improvement of 4.4% also failed
to transfer. Soft sustain error increased from 0.8774 to 0.9637.

The recording has dips at 128 and 299 ms. The two-axis winner put the
first at 213 ms and the second at 469 ms (modal) or 512 ms (DWG).
It also flattened the fitted fundamental trend over sustain from
−26 to −21 dB/s on average against −40 dB/s recorded. The selected
slower decay did not reproduce the timing of the recovery.

## Decision and reproduction

Keep the bounded single-axis reference. This comparison tests a common
polarization law for all three wires with the original damping held fixed.
It cannot rule out unequal coupling across wires or a bridge with a
frequency-dependent phase response. The nominal single-axis run matched
all 405 recording and control frames in the previous study at saved precision.

From the repository root, append the central cache directory after the
AIFF directory if needed.

```sh
work=$(mktemp -d)
go run ./internal/study/prediction -g6-axis -steinway "$IOWA_DIR" > "$work/frames.csv" 2> "$work/settings"
python3 -B internal/study/prediction/treble_summary.py "$work/frames.csv" "$work/settings" > "$work/results.csv"
```

[Training scores and clearances](../../internal/study/prediction/g6-axis.log.txt) ·
[Held-out scores](../../internal/study/prediction/g6-axis.csv).
Stage names give exchange rate, pitch offset, loss multiplier, radiation
coefficient and geometry search in that order. The control uses `axis_off`.
