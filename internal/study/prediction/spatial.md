# Does position on the soundboard explain the E♭2–E2 contrast?

## Matched experiment

Start each fold from the [combined calibration](combined.md) without a
moderator. Freeze the hammers, strings, base bridge and shared board.
Withhold the same velocity across the keyboard as before. Use the other
three velocities on six pilot keys with both solvers to estimate one
layout per fold by the balanced training loss. No held-out observations or
reserved keys (36, 59, 69, 86) enter the calibration.

1. **Combined** reproduces the earlier prediction.
2. **Uniform** adds four resonances with identical response at all positions.
   This checks how much adding resonances alone can explain.
3. **Spatial** varies the excitation of those resonances with position.
   Both acoustic tests reuse the same underlying strikes during fitting.
4. **Loaded** retains the spatial fit and adds local mechanical feedback
   to the strings. This requires simulating the strikes again.

The spatial search has more layout choices. Each added effect is forced
on in its test, with its absence scored separately. The comparison between
uniform and spatial includes the effects of reselecting frequency scale
and gain. The comparison between spatial and loaded isolates feedback.

## Physical assumptions

The [reduced model](physical/spatial.go) projects successive unison groups
13 mm apart along a single bridge, starting at MIDI 21. For rib spacing L
and offset o measured in fractions of a bay, position within a bay is

    u = fractional_part((MIDI − 21) × 13 mm / L + o)
    shape = sin(πu)

The shape vanishes at ribs and peaks at the center. Each bay has the
same four local modes with this transverse shape. Their hypothesized
frequencies in Hz are 1600 × ((1 + i/4) × 130 mm / L)² for i = 0…3.
Each velocity resonance is a unit-peak bandpass with Q = 12. The spacing
grid is 104, 130 and 156 mm and offsets are 0, ¼, ½ and ¾. These dimensions
and mode frequencies are assumptions. This model omits separate bass
and treble bridges, end effects and transmission between bays.

The output adds the sum of the four filtered signals multiplied by the
shape and a shared signed gain from −1, −0.5, 0.5, 1 or 2. Uniform uses
shape = 1. This gain can include microphone position, phase and room
effects. The recordings cannot separate these contributions. Stereo
power is scored independently of the mono fit.

Mechanical feedback uses the squared shape at the string attachment.
Its strength is selected from 0.5, 2 and 8 in the existing [bridge
normalization](physical/bridge3.go). The signed observation gain never
enters that calculation. For each normalized bandpass B, 1 − 2B is an
allpass. The local port mixes the mean of these four reflections with
the identity using a weight capped at one. It acts on the common wire
component after the original bridge, leaving relative motion unchanged.
Each strike starts at rest. The model tests driving-point response and
does not simulate energy exchange between different keys.

## Reproduction

Use the [pinned recording array](README.md), original INSPiano WAVs and
FFmpeg. Run from the repository root.

```sh
go run ./internal/study/prediction -spatial "$META_WAV_DIR" "$work/raw.npy" > "$work/spatial.csv" 2> "$work/spatial.log"
```

[Prediction rows](spatial.csv) follow the [existing metrics](independent.md).
[Training settings](spatial.log.txt) give the estimated geometry and
scores by held velocity. Four calibrations represent cross-validation,
so their different settings are never used as velocity layers.

## Results

Lower is better. Brightness measures the share of attack energy between
2 and 12 kHz relative to all energy below 12 kHz. The final column is
the mean absolute difference between the two notes' signed errors,
paired by velocity and solver.

| Fit | Mono spectrum | Interior 56, 80 | Stereo power | Absolute brightness error (dB) | Absolute bass gap (dB) |
| --- | ---: | ---: | ---: | ---: | ---: |
| Combined | 0.38841 | 0.36791 | 0.39930 | 6.01 | 7.28 |
| Uniform | 0.38798 | 0.36708 | 0.39893 | 6.38 | 7.42 |
| Spatial | 0.38756 | 0.36627 | 0.39868 | 6.36 | 7.26 |
| Loaded | 0.38732 | 0.36582 | 0.39835 | 6.38 | 7.29 |

Local feedback lowered spectral error by 0.06% relative to spatial
radiation alone. The total reduction against the combined fit was 0.28%.
Both solvers improved slightly. The loaded fit won 30 of 48 comparisons
with two ties. E2 and E6 account for the overall gain. Excluding those two
keys gives 0.33701 for combined and 0.33704 for loaded.

| Held velocity | Combined E♭2 (dB) | Loaded E♭2 (dB) | Combined E2 (dB) | Loaded E2 (dB) |
| --- | ---: | ---: | ---: | ---: |
| 32 | +7.88 | +7.47 | −2.98 | −3.33 |
| 56 | +15.18 | +14.46 | +5.96 | +4.90 |
| 80 | +13.46 | +15.11 | +4.73 | +6.73 |
| 127 | +0.50 | −0.61 | +0.40 | −0.19 |

The mean signed E♭2 minus E2 gap fell from +7.23 to +7.08 dB,
partly because the sign reversed at 127. The absolute gap barely moved.
E♭2's excess at 56 and 80 increased from +14.32 to +14.79 dB on average.

The spatial search chose 104 mm spacing, offset zero and gain −1 in
three folds. With 80 held out it chose 156 mm, offset 0.75 and gain +1.
Uniform chose 104 mm and gain −1 throughout. Excluding the fold that
changed frequency scale and sign, uniform and spatial radiation scored
0.392605 and 0.392608. This gives little evidence that attachment
position itself helped. The selected load strengths were 2, 8, 0.5 and 8
in ascending held-velocity order. On the 80 fold even the smallest tested
load increased training error relative to spatial radiation alone.

Keep the combined calibration as the reference. This simplified layout
does not explain the selective loss of E♭2 overtones. The fold dependence
and lack of measured geometry preclude identifying actual rib locations
or ruling out soundboard effects on the recorded instrument.

## Verification

The 48 combined rows reproduced [combined.csv](combined.csv) byte for
byte. All 192 rows were finite, with identical stiffness, trend and strike
position across conditions for each prediction. [Tests](physical/spatial_test.go)
cover rib nodes, periodicity, the uniform control, separation of observation
and loading, energy bounds on the local port and feedback in both solvers.
