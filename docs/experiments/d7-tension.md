# Steinway B · Independent tensions in the D7 unison

**Wider tuning can produce three pairs of frequencies in both solvers.**
When mf is withheld, the simulated group spans 25.4 Hz, close to the
26.7 Hz measured across mf and ff recordings. When ff is withheld,
the fit gives only 13.3 Hz and the extra components are very weak.
The wire tunings are sensitive to which recordings are available.
Keep the isolated reference and leave playback unchanged.

The [directional coupling study](d7-direction.md) keeps these wire
tensions and separates how each direction drives the shared bridge
from how it contributes to the output.

## Held predictions

Compare the earlier two-polarization fit with the same mechanics
after adjusting the D7 wire tensions. Lower is better for both
measures. Whole-note error averages the normalized mono and
stereo-power spectral distances over the first second. Shape error
measures the distribution of sound within the D7 band alone.

| Held strikes | Whole note, previous → retuned | D7 shape, previous → retuned |
|---|---:|---:|
| D7 pp | 1.4708 → 1.5413 | 0.905 → 0.604 |
| D7 mf | 0.6774 → 0.7010 | 0.839 → 0.451 |
| D7 ff | 0.6508 → 0.6417 | 0.849 → 0.603 |
| Six neighbors, mf and ff | 0.66157 → 0.66163 | 0.908 → 0.608 |
| All seven keys, all dynamics | 0.81356 → 0.81761 | 0.913 → 0.631 |

Whole-note error rises 0.50% against the two-axis control and 7.11%
against isolated strings. Of 42 held predictions (21 recordings
evaluated in two solvers), 20 improve. Almost all the net increase
comes from direct D7 strikes, especially pp. Direct D7 error rises
3.04% overall. Only the two ff predictions improve.

The fit with the best spacing has a sustain problem. On direct
mf D7 the band loses 24.60 dB between the first two 400 ms windows,
against 19.17 dB recorded. The decay error rises from 2.82 to
5.43 dB. At ff that error falls from 2.36 to 1.39 dB. When other
keys excite D7 at mf and ff, its relative level error increases
from 7.08 to 8.65 dB. Normalizing the D7 spectrum for the shape
comparison removes this level information.

## Which components are reproduced?

Estimate the frequencies from D7 motion when other keys are struck.
The [recorded reference](d7-modes.md#when-another-key-is-struck)
pools mf and ff. Use this pooled reference only to interpret the spacing.
The held scores above use each dynamic separately.

| Source | Six frequencies in Hz | Span in Hz |
|---|---|---:|
| Recorded, mf and ff | 2366.98, 2368.30, 2374.69, 2377.09, 2389.68, 2393.65 | 26.67 |
| Previous mf, Modal | 2370.48, 2372.19, 2373.27, 2374.30, 2376.41, 2377.73 | 7.25 |
| Previous mf, DWG | 2369.81, 2371.47, 2372.55, 2373.58, 2375.68, 2377.00 | 7.19 |
| Retuned mf, Modal | 2364.26, 2367.03, 2373.91, 2376.91, 2386.55, 2389.65 | 25.38 |
| Retuned mf, DWG | 2363.57, 2366.35, 2373.19, 2376.19, 2385.81, 2388.92 | 25.35 |
| Retuned ff, Modal | 2367.11, 2370.63, 2375.39, 2377.28, 2379.13, 2380.41 | 13.30 |
| Retuned ff, DWG | 2366.46, 2370.00, 2374.77, 2376.67, 2378.53, 2379.82 | 13.35 |

The top pair at mf still falls about 3–5 Hz below the recorded
pair. Varying the analysis span shifts all retuned mf and ff
estimates by less than 0.003 Hz. The previous ff estimates moved
by over 52 Hz, so their span is omitted. At pp the fourth estimate
is near the bridge resonance at 2428 Hz, outside the D7 band.

A stable frequency estimate in the wire motion can still correspond
to a weak contribution to the radiated sound. For the summed output,
measure the fraction of the delay matrix norm remaining after three
components. This measures the complexity of the signal.

| Held | Previous Modal / DWG | Retuned Modal / DWG | Recorded mono |
|---|---:|---:|---:|
| mf | 0.82% / 0.86% | 25.21% / 24.55% | 52.0% |
| ff | 1.03% / 1.03% | 1.30% / 1.31% | 43.4% |

The sixth singular value reaches 8.39% / 8.30% of the first at mf
and only 0.29% / 0.30% at ff. The recordings reach 21.4% and 22.1%.

## Fitted wire settings

Each row is a separate calibration trained on the other two dynamics.
The reference frequency and the previously fitted polarization and
bridge settings also differ between rows. These estimates cannot
establish that real string tension varies with playing velocity.

| Held | Reference Hz | Wire offsets in cents | Change from each previous tension |
|---|---:|---|---|
| pp | 2381.08 | −7.500, −1.125 | −0.522%, −0.479% |
| mf | 2376.96 | −6.000, +0.938, +10.125 | −0.593%, +0.108%, +1.077% |
| ff | 2374.21 | −5.625, +0.563, +1.500 | −0.550%, +0.065%, +0.075% |

The original three-wire fits used ±0.85 cents. The new fits agree
most closely on the low wire. The highest wire changes by 8.625
cents relative to its group reference between the two three-wire fits.

| Held | Previous joint cost → retuned | Weighted shape cost → retuned | Total training cost → retuned |
|---|---:|---:|---:|
| pp | 0.7945 → 0.7972 | 0.2371 → 0.1660 | 1.0317 → 0.9631 |
| mf | 0.9376 → 1.0089 | 0.1999 → 0.1068 | 1.1376 → 1.1157 |
| ff | 0.9970 → 1.0049 | 0.2112 → 0.1495 | 1.2083 → 1.1543 |

The added shape term accounts for the entire training gain. The
original joint cost rises in all three. This test demonstrates
that the solver can produce wider spacing. It leaves the physical
tuning of the recorded piano uncertain.

## What was fitted

Use the [two-polarization Steinway B fit](d7-polar.md) for all seven
keys, B6 through F7. Rebuild the isolated mechanics and recover the
joint adjustments, shared bridge and polarization settings from the
matching training rows. Change only the D7 wire tensions. Other keys
are important here because a strike on one of them can transfer energy
to D7 through the shared bridge.

Hold out one dynamic across the panel. Keep three D7 wires when
holding out mf or ff and two when holding out pp, exactly as in the
previous calibration. Each wire has one tension shared by both
vibration directions and both solvers. Both training velocities and
the held velocity use the same physical parameters within a fold.
The hammer, string masses, loss coefficients, bridge, polarization
ratio and pitch separation, and radiation filter stay fixed.

### Tension and inharmonicity

The recordings do not establish the length and density needed to
identify absolute tensions in newtons. Fit each tension as a ratio
to the earlier effective tension of that wire. For fixed speaking
length, mass and bending rigidity in the solver's stiff-string law,
the squared frequency of partial n is proportional to
`n² (T + n² C)`, with inharmonicity coefficient `B = C/T`.

Let d be the requested change in cents from the old wire pitch.
The tension ratio r and updated parameters are

```text
r  = (1 + B) 2^(d/600) − B
f₁′ = f₁ sqrt((r + B) / (1 + B))
B′  = B / r
```

This changes both the fundamental and its partials. The same ratio
applies to the second polarization. Modal uses the updated partial
frequencies. DWG updates the round-trip length and dispersion filter.
The group center remains the reference for bridge interaction times.

### Search and scoring

Search wire pitches within ±12 cents of the frozen group center.
The initial grid uses six-cent steps and includes coincident pitches.
Evaluate sorted combinations because swapping otherwise identical
wires gives the same unison. Keep the original spacing as an incumbent.
Then try moving one wire up or down at each step of 3, 1.5, 0.75, 0.375
and 0.1875 cents. Retain the best improvement per step. This bounded
search can settle in a local minimum.

For each setting, strike every training key at both available
velocities in both solvers, with all groups live. Start with the
[joint training objective](d7-joint.md#what-the-fit-rewards). Add
a term that distinguishes spectral shapes within the D7 band.
Pool the two microphone powers, take the square root of the power
spectrum from 2,351 to 2,399 Hz in the first 400 ms and normalize
that vector to unit length. Compare it with the same measurement
on the summed model using Euclidean distance. The additional cost
is 0.125 times each of two means, one for direct D7 strikes and one
for neighboring mf and ff strikes. As before, soft neighboring strikes
can approach the recording floor. They have no D7 shape penalty.

The search uses 65,536-point transforms. Evaluation repeats the
[previous measurements](d7-polar.md#selection-and-validation) at
0.1 Hz bin spacing. Whole-note error excludes the training penalties.
The six measured frequencies are used for interpretation only.
Fitting targets the recorded spectrum without assigning peaks to wires.

## Verification

The 504 strike rows cover three held dynamics, seven keys, three
played dynamics, two solvers and four stages. All 378 control rows
match every corresponding field in the previous tables exactly.
The validation also checks that the tuning stays fixed across
velocities and solvers and excludes held recordings from the costs.

Across all stages, the largest absolute energy balance residual is
2.87 × 10⁻¹⁵ J or less. The common bridge residual stays below
1.52 × 10⁻¹⁵ J and apparent contact energy gain below 5.56 × 10⁻¹⁷ J.
These are numerical checks. The experiment included no listening test.

## Reproduce

The first command summarizes the tables with NumPy. Repeating the fit
requires the original Iowa AIFFs, FFmpeg and about 550 MiB of scratch
space. Append the central cache directory to the prediction command
if the AIFFs are split across caches.

```sh
study=internal/study/prediction
python3 -B "$study/d7_tension.py"
work=$(mktemp -d)
go build -o "$work/prediction" "./$study"
GOMAXPROCS=6 "$work/prediction" -d7-tension "$study/d7-polar.csv" -steinway "$IOWA_DIR" > "$work/runs.jsonl" 2> "$work/log"
OPENBLAS_NUM_THREADS=1 python3 -B "$study/d7_tension.py" --work "$work" --iowa "$IOWA_DIR"
go test -count=1 "./$study/..."
(cd "$study" && python3 -B -m unittest test_d7_tension test_d7_polar test_d7_joint test_d7_refit test_d7_reactive test_d7_bridge test_d7_modes)
```

Stage 0 is isolated, stage 1 uses the joint bridge, stage 2 adds
the second polarization and stage 3 changes the D7 tensions.
Wire1 through Wire3 give D7 offsets in cents. Tension1 through
Tension3 give ratios. A missing third wire has zero in both fields.
Cents retains the original group spread for comparison.

[Calibration](../../internal/study/prediction/physical/bridge_tension.go) ·
[Mechanics tests](../../internal/study/prediction/physical/bridge_tension_test.go) ·
[Analysis](../../internal/study/prediction/d7_tension.py) ·
[Analysis tests](../../internal/study/prediction/test_d7_tension.py) ·
[Strike measurements](../../internal/study/prediction/d7-tension.csv) ·
[Receiver modes](../../internal/study/prediction/d7-tension-modes.csv)
