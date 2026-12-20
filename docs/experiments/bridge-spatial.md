# Steinway B · can a common spatial response predict another key?

**20 December 2026.** Broader resonances made spatial prediction
less dependent on the exact frequency grid. For the uniform response,
the mean omitted-position error over three grid placements fell by
**2.36%** and the median per-key spread fell by **57%**. The spatial
model still fits the keys used during calibration much better than it
predicts neighbours. None of these controls justifies changing playback.

[New measurements](../../internal/study/prediction/spatial-transfer.csv) ·
[Original controls](../../internal/study/prediction/field-study/transfer.csv) ·
[Experiment](../../internal/study/prediction/spatial_transfer_test.go) ·
[Spatial fit](../../internal/study/prediction/radiation/flexural.go)

## What changes in this test?

Start with the same factory string counts and 144 mechanical search steps
as the [first position study](steinway-field.md#what-happens-between-calibrated-positions).
Keep the mechanical fit for each of the 24 development keys, replace the
broadband observation with the same common eight-mode response per fold,
and discard all inherited gains on the 80 added modes. There are no
additional hammer impact modes in this comparison.

For each of three held dynamics, fit only the other two, with Modal and
DWG weighted equally. In the **full** test the optimizer sees all 24
positions. In the **omitted** test it sees 16 positions and predicts
the held dynamic at eight others. Omit every third key in ascending
order and rotate the offset so that every key is scored exactly once
per dynamic and solver. Each column contains 144 direct one-second
predictions. Lower normalized spectral distance is better.

Earlier mechanical and broadband calibration used training strikes from
all 24 positions. This measures how well radiation gains transfer with
the rest of the model fixed. It cannot establish generalization to
unseen keys of a new piano. All eight reserved keys remain closed.

## A frequency-dependent spatial constraint

A simple bending model for a uniform plate along one axis gives
`u_tt + c² u_xxxx = 0`. Substituting a sinusoid gives `ω² = c² k⁴`,
so the spatial wavelength decreases as the inverse square root of
frequency. We use that scaling to test the hypothesis that low-frequency
radiation varies more slowly along the bridge than high-frequency
radiation. The smoothing length is assumed. The real soundboard has
grain, ribs, boundaries and nonuniform loading.

Use four points along the bass region and eight along the long bridge.
Approximate distance from the [speaking-length chart](steinway-scale.md)
as in the [earlier arc test](../../internal/study/prediction/field_geometry_test.go).
The resulting spans over MIDI 25–40 and 41–101 are 455 and 1,713 mm.
These are rough coordinates. In particular, the second is a sum of
segments obtained by assuming a fixed front termination line.

For each resonance at frequency `f`, smooth the signed gains across
the points of the same bridge with the following weights.

```
σ(f) = σ400 × sqrt(400 Hz / f)
W[i,j] = exp(−(x[i] − x[j])² / (2 σ(f)²))
gain[i] = sum_j W[i,j] a[j] / sum_j W[i,j]
```

At the actual key position use linear interpolation of these gain values.
The optimizer differentiates through both operations. The underlying
parameters `a` start at zero and remain within ±3, so all interpolated
gains stay within the same bounds. The penalty is 0.00002 times the
average squared norm of the underlying gain vectors. Use the same
92 projected Adam steps for every fit. This constrains the observation
of simulated bridge force. No measured audio enters the synthesizer.

The fixed-width arm uses 300 mm at every frequency. The continuous
arm ignores the crossover and uses twelve points on a single line with
14 mm per semitone. Compared with the split arc, it changes both the
continuity and the distance scale. Two simpler controls fit one vector
for the whole keyboard or one vector on each side of the crossover.

Each F3 score averages the six omitted predictions at MIDI 53.
The remaining column averages the other 23 keys as a sensitivity check.
All 24 keys contribute to the main scores.

| Spatial constraint | Full | Omitted | F3 omitted | Other 23 omitted |
|---|---:|---:|---:|---:|
| Original arc, 12 points | 0.39464 | 0.56070 | 1.22786 | 0.53170 |
| Original arc, adjacent penalty 0.002 | 0.40706 | 0.53411 | 0.90496 | 0.51799 |
| Frequency-dependent arc, 120 mm | 0.39768 | 0.54309 | 1.00447 | 0.52303 |
| Frequency-dependent arc, 300 mm | 0.41105 | 0.53811 | 0.91170 | 0.52187 |
| Frequency-dependent arc, 700 mm | 0.42531 | 0.53208 | 0.79885 | 0.52048 |
| Fixed-width arc, 300 mm | 0.41099 | 0.54793 | 0.95394 | 0.53028 |
| Frequency-dependent line, 300 mm | 0.43669 | 0.55112 | 0.94169 | 0.53414 |
| Uniform on each bridge | 0.43072 | 0.53132 | 0.76666 | 0.52109 |
| Uniform across both bridges | 0.44757 | 0.53005 | 0.87866 | 0.51489 |

The frequency-dependent 300 mm fit beat the fixed 300 mm fit on
15 of 24 omitted key means at nearly identical full scores. All three
omission groups improved. The existing adjacent penalty still did better
on both main scores. The 700 mm fit narrowly beat that penalty on
omitted positions. Removing F3 from the comparison reverses that
advantage. The uniform response had the best omitted mean among these
spatial controls and the worst full score. The sign of the improvement
also depended on which keys were removed. The three omitted group means
for the uniform response were 0.574, 0.532 and 0.484 against 0.606,
0.520 and 0.476 with the adjacent penalty.

## Does broadening the resonances help?

The [original control](steinway-field.md#what-happens-between-calibrated-positions)
had a particularly large regression at F3 (MIDI 53). Its predicted
fundamental is near 175 Hz. The unmodified bank has a resonance at
174.41 Hz. Moving the entire grid by one third of a logarithmic step in
either direction checks sensitivity to placement without tuning any
frequency to a particular key.

A resonance with amplitude decay rate `a = ln(1000) / T60` has a
single-pole power profile proportional to `1 / (a² + (2π Δf)²)`. This
gives a full width at half power of `a / π` Hz. The implemented
discrete-time velocity response only approximates this profile. Set
`d = ln(8200 / 75) / 80` for the log spacing. The two broader controls
shorten T60 as needed for minimum widths of `f d` and `2 f d`.
Every control refits 80 signed gains per point and preserves
the original short and long mode assignment before clipping. Width
changes also affect transient duration and integrated response energy.
At the original alignment these controls shorten 63 and 72 of 80
decays respectively. The 174.41 Hz mode already has a short T60 of
100 ms and remains unchanged. Its neighbours near 164 and 185 Hz
have T60 around 400 ms and both shorten. Thus this comparison tests
the surrounding response as well as many higher partials. It cannot
assign a change to the pole nearest F3 alone.

| Field | Shift in grid steps | Minimum width in local spacings | Full | Omitted | F3 omitted | Other 23 omitted |
|---|---:|---:|---:|---:|---:|---:|
| Uniform | −⅓ | 0 | 0.44951 | 0.52893 | 0.80231 | 0.51704 |
| Uniform | 0 | 0 | 0.44757 | 0.53005 | 0.87866 | 0.51489 |
| Uniform | +⅓ | 0 | 0.44188 | 0.50071 | 0.86502 | 0.48487 |
| Uniform | −⅓ | 1 | 0.44483 | 0.51128 | 0.73536 | 0.50154 |
| Uniform | 0 | 1 | 0.44506 | 0.51852 | 0.89438 | 0.50218 |
| Uniform | +⅓ | 1 | 0.44458 | 0.51668 | 0.83628 | 0.50278 |
| Uniform | −⅓ | 2 | 0.44635 | 0.50453 | 0.77017 | 0.49298 |
| Uniform | 0 | 2 | 0.44749 | 0.50696 | 0.80950 | 0.49381 |
| Uniform | +⅓ | 2 | 0.44747 | 0.51143 | 0.82295 | 0.49789 |
| Arc | 0 | 0 | 0.39464 | 0.56070 | 1.22786 | 0.53170 |
| Arc | 0 | 1 | 0.39136 | 0.55926 | 1.13743 | 0.53413 |
| Arc | 0 | 2 | 0.39493 | 0.55156 | 0.98117 | 0.53289 |

The +⅓ shift with inherited bandwidths lowered the omitted mean on
15 keys against the unshifted uniform control. MIDI 50, 39 and 46
accounted for 64% of the net reduction. F3 improved by only 0.014.
Relying on one grid placement would exaggerate the evidence for
any particular spacing.

Averaging over the three shifts gives a different comparison. Range
means the largest minus smallest score across shifts. The final column
takes the median of those ranges computed separately for each key.

| Minimum width | Omitted mean | Range of means | F3 range | Range without F3 | Median key range |
|---:|---:|---:|---:|---:|---:|
| Inherited | 0.51990 | 0.02934 | 0.07636 | 0.03217 | 0.03716 |
| One spacing | 0.51549 | 0.00724 | 0.15902 | 0.00124 | 0.02568 |
| Two spacings | 0.50764 | 0.00691 | 0.05278 | 0.00491 | 0.01604 |

A minimum width of two spacings reduced the uniform omitted mean at
the original and downward placements but worsened it at the upward
placement. F3 improved on average, from 0.84866 to 0.80087. The mean
on the other 23 keys also improved, from 0.50560 to 0.49489. Full-position
error moved slightly in the opposite direction, from 0.44632 to 0.44710.

For the twelve-point arc, both broader controls improved only 11 of
24 omitted key means. F3 alone accounted for more than the entire net
gain at two spacings. Its error fell by 0.247, while the other 23 keys
worsened by 0.00119 on average. Broader resonances can reduce sensitivity
to the grid, but they leave the main spatial prediction problem open.
For subsequent calibration, compare response models across several
frequency placements and keep evaluating entire omitted positions.
A low score on withheld dynamics alone would favor fitting local detail
that the spatial model cannot predict.

## Reproduction

The [archive check](../../internal/study/prediction/spatial_archive_test.go)
checks the development split and all 2,592 pairs of scores. Repeating
the unmodified twelve-point arc reproduced all 288 distances exactly.
The following checks need only the numerical archives. The tests compare
the spatial derivatives with finite differences, verify that a constant
field stays constant and reproduce the ordinary field fit at zero width.

```sh
study=internal/study/prediction
go test -count=1 -v -run 'SpatialLayout|SpatialBand$|SpatialArchive|Flexural' "./$study" "./$study/radiation"
```

For the full fit, use the [field study](steinway-field.md) worker
directory with `input.gob`, `round-43.json` and `field-factory-144.json`.
Each arm writes a separate numerical CSV. The command below uses a
new output file for the combined comparison.

```sh
FIELD_RUN="$work" go test -timeout=2h -count=1 -v -run '^TestSpatial(Transfer|Bandwidth)$' "./$study"
out=$(mktemp)
export LC_ALL=C
awk 'FNR > 1 || NR == 1' "$work"/spatial-*.csv > "$out"
cmp "$out" "$study/spatial-transfer.csv"
```
