# Does bridge geometry predict what the microphones hear?

**20 December 2026 · Steinway B.** The [first spatial tests](bridge-spatial.md)
found that a flexible response could improve predictions of new strikes
at calibrated keys while losing accuracy between those keys. Here we
test whether a few physically motivated spatial shapes make that
tradeoff less severe. A single contrast across the width of the plate
reduced error by **2.85%** at calibrated positions. Its small average
benefit at omitted positions disappeared when we excluded F3.

[Fit](../../internal/study/prediction/position_transfer_test.go) ·
[Measurements](../../internal/study/prediction/position_transfer.csv) ·
[Checks](../../internal/study/prediction/position_archive_test.go) ·
[Previous controls](../../internal/study/prediction/spatial-transfer.csv)

## What is held out?

Start from the 144-proposal factory string layout of the
[two-solver study](steinway-field.md). For each omitted dynamic,
recover the same common broadband filter, discard all the added
radiation gains and fit them from zero using only the two remaining
dynamics. Each fit uses Modal and DWG equally, 92 projected Adam
steps, a limit of ±3 and a squared-gain penalty of 0.00002 per
spatial vector. The common filter and underlying string calibrations
already used training strikes from all 24 development keys.

The **full** column measures prediction of the omitted dynamic at
keys included in the radiation fit. The **omitted** column also
excludes the position from that fit. Hold out every third development
key in ascending order, rotating the offset to cover all 24. Each
column averages 144 direct one-second predictions across 24 keys,
three dynamics and two solvers. Each score is the mean of normalized
spectral distances to mono and stereo-power targets. Smaller is better.

These measurements isolate the transfer of the additional radiation
gains. They cannot establish prediction of a completely unknown key.
All eight reserved keys remain closed. The separate coupled
[mechanical fit](bridge-mobility.md) also uses a different integrator.
The distances here should only be compared with controls using the
same underlying mechanics.

## A low-order bending contrast

Use the [proxy bridge locations](bridge-evidence.md) on the same
165 × 250 cm rectangle as the [plate model](bridge-mobility.md).
Let x denote the fraction of plate width and y the fraction of plate
length. On a simply supported rectangle, the shape of the (1,1)
mode is proportional to sin(πx) sin(πy). Dividing the (1,2) shape by
twice the (1,1) shape gives cos(πy). Swapping the two dimensions gives
cos(πx). These contrasts capture a smooth sign change in displacement.
The actual instrument has ribs, bridges and a more complex boundary.

For each acoustic resonance, mix two signed coefficients u and v.

```
gain = (u + v) / 2 + d × (u − v) / 2
```

All weights on u and v remain between zero and one. For **length**,
d = cos(πy). For **width**, d = cos(πx). A pitch-only control sets
d = (MIDI − 63) / 38. Width distinguishes the two sides of the
bass crossover. Length and pitch follow more similar trajectories.
After the length contrast hurt transfer, we also tried one quarter
of that contrast, leaving the coefficient count unchanged.

These fits use 80 resonances on the logarithmic grid from the previous
study with a minimum bandwidth of two local spacings. This was its
most stable uniform response across three grid placements. We retain
the same control frequencies and compare the width contrast at all
three placements. Results remain exploratory because the first
comparisons motivated those follow-ups.

| Response | Extra gains | Full | Omitted | F3 omitted | Other 23 omitted |
|---|---:|---:|---:|---:|---:|
| Uniform | 80 | 0.44749 | 0.50696 | 0.80950 | 0.49381 |
| Arc, 12 points | 960 | 0.39493 | 0.55156 | 0.98117 | 0.53289 |
| Pitch only | 160 | 0.43950 | 0.53630 | 0.94110 | 0.51870 |
| Length | 160 | 0.43927 | 0.53495 | 0.92999 | 0.51777 |
| Quarter length contrast | 160 | 0.44440 | 0.51233 | 0.81974 | 0.49896 |
| Width | 160 | 0.43470 | 0.51050 | 0.72802 | 0.50104 |

Relative to the uniform field, the pitch and length models both
increased omitted error at all three position offsets. D4 (MIDI 62)
alone worsened by 0.251 with pitch and 0.205 with length. Width
had a smaller mean penalty, but still lost 14 of the 24 key means.
Here the most difficult regression was C6 at +0.151. This contrast
improved F3 by 0.081. The improvement at F3 does not carry over to
the middle register as a whole.

Reducing the length contrast to a quarter brought omitted error back
from 0.53495 to 0.51233. This gave back part of the full-position gain
and only seven omitted keys improved over uniform. Increasing the
spatial variation was therefore a poor trade on this calibration.

## Using the shape of each mode

The next comparison uses all 104 frequencies and decay rates of
the earlier plate approximation in place of the 80 log-spaced
resonances. For each decay rate σ use T60 = ln(1000) / σ in
the existing velocity filter. Fit one signed coefficient per
resonance. In the **uniform plate** condition that coefficient applies
unchanged at every key. In **signed plate**, multiply it at each
bridge landing by sin(mπx) sin(nπy) for that mode's indices m,n.
This is half the shape in the mechanical study, giving a peak factor
of one. Local gain magnitudes may be much smaller near a node.
The two arms therefore differ in effective gain limits and gradient
scales as well as local signs.

This is a downstream acoustic test. The plate modes observe the
bridge force without feeding back into the two string solvers.
The last 24 modes are broad approximations to high-frequency loading.
Their shapes are especially uncertain. The projection check compares
two paths through the same linear filter. Multiplying the waveform
before fitting and scaling the fitted gain during prediction must
produce the same sample values to within 10⁻¹².

The **conductance** condition discards the predicted signs. Under
sinusoidal forcing, the mean mechanical power into a passive support
is proportional to the real part of its driving-point mobility Y.
We test the hypothesis that pressure amplitude follows the square
root of this power. Return to the wider 80-pole field and use a
fixed coefficient multiplier at position k and resonance j.

```
d = ln(8200 / 75) / 80
C(k,j) = mean over q = −8…8 of Re Y(k,k, fⱼ exp(qd/8))
factor(k,j) = sqrt(C(k,j) / max over positions p of C(p,j))
```

Evaluate Y from the passive plate under no string load, on the 77
integer geometry positions from MIDI 25 to 101. This normalization
uses no observations at those positions. The applied gain remains
within ±3. The law assumes that a higher power input produces a
stronger acoustic contribution. The simulated plate does not
determine radiation efficiency or phase at a microphone.

| Law | Extra gains | Full | Omitted | F3 omitted | Other 23 omitted |
|---|---:|---:|---:|---:|---:|
| Uniform plate | 104 | 0.45075 | 0.52737 | 0.84391 | 0.51360 |
| Signed plate | 104 | 0.45007 | 0.55542 | 0.82781 | 0.54358 |
| Uniform, broad log grid | 80 | 0.44749 | 0.50696 | 0.80950 | 0.49381 |
| Conductance, broad log grid | 80 | 0.45072 | 0.54768 | 0.89638 | 0.53252 |

The signed plate lost on 13 of 24 key means to its uniform control.
The mean omitted penalty was 0.0283 for Modal and 0.0278 for DWG.
Nearly 84% of the net penalty came from C♯5 (MIDI 73). For its
medium dynamic, Modal went from 0.261 to 1.147 and DWG from 0.253
to 1.121. At the same dynamic with C♯5 included in the radiation
fit, the signed plate produced 0.255 and 0.246. Excluding that key
afterwards leaves a mean penalty around 0.0047 on the other 23.
This sensitivity check does not change the main scores. Incorrect
signs or locations of modal nodes are plausible explanations, but
there are no measurements of those shapes for this piano.

The conductance model also struggled at C♯5 (+0.292), but here
19 of 24 keys and every omission group regressed. Even after
dropping the largest regression, mean omitted error increased by
0.030. The magnitude estimate alone transferred poorly. This
comparison changes the spatial weighting of the extra radiation
gains only. It leaves the merits of the plate as a mechanical
support open.

## Dependence on the resonance frequencies

Repeat the width fit with every resonance moved down or up by one
third of a log spacing. In each case recompute minimum widths at the
new frequencies. Compare each shift with the corresponding uniform
fit. Each estimate here is for a separate optimization.

| Shift | Uniform full | Width full | Uniform omitted | Width omitted | Width key wins on omitted |
|---|---:|---:|---:|---:|---:|
| −⅓ | 0.44635 | 0.43323 | 0.50453 | 0.50012 | 13 |
| 0 | 0.44749 | 0.43470 | 0.50696 | 0.51050 | 10 |
| +⅓ | 0.44747 | 0.43513 | 0.51143 | 0.51051 | 11 |

The width contrast reduced the average full error from 0.44710 to
0.43436 (2.85%). The average error on omitted positions moved from
0.50764 to 0.50704 (0.12%). Only 11 of the 24 keys improved. The
median per-key range over the three grids increased from 0.01604
to 0.01816. These fits share recordings and string calibrations, so
the three shifts measure sensitivity within a single experiment.

Averaging across shifts, F3 improved by 0.0948 and C6 worsened by
0.1147. The mean error for the 23 keys other than F3 rose at **every**
shift, by 0.00052, 0.00723 and 0.00273 respectively. Broken down by
held dynamic across all keys and shifts, the width model gained
0.0100 on the loudest strikes and lost 0.0009 and 0.0073 on the
other two. The average improvement depends on both key and dynamic.

For a new bridge position the uniform broad response remains the
simplest defensible control. For prediction at calibrated positions
the width contrast gives some of the benefit of the twelve-point
arc with one sixth as many gains. These results leave the true
position dependence unresolved. Playback stays unchanged.

## Reproduction

The following checks need only the source and the numerical
archives. They test the geometry, equivalence of the two projections,
all 1,440 paired predictions and exact agreement of the rerun uniform
control with the previous 288 distances.

```sh
study=internal/study/prediction
go test -count=1 -v -run '^TestPosition(Archive|Bank|Law|Projection)$' "./$study"
```

For the full fit, use a fresh private directory containing only
`input.gob`, `round-43.json` and `field-factory-144.json` from the
[earlier spatial study](bridge-spatial.md#reproduction). Specify
its absolute path as `work`. Adjust parallelism and the memory limit
to the machine. The replay check assumes the original numerical
architecture.

```sh
CGO_ENABLED=0 go test -c -o "$work/position.test" "./$study"
FIELD_RUN="$work" GOMAXPROCS=48 GOMEMLIMIT=54GiB GOGC=120 \
    "$work/position.test" -test.v -test.timeout=2h -test.run='^TestPositionTransfer$'
POSITION_CHECK="$work" go test -count=1 -v -run '^TestPositionArchive$' "./$study"
```

Each arm produces its own `position-*.csv`. The archive contains only
paired distances and their identifiers. The final command verifies
those files against the archive individually.
