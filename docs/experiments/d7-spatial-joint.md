# Steinway B · Joint calibration of bridge resonances and spatial coupling

**Joint fitting delivered more energy to D7 on loud strikes. It
also weakened some struck notes and increased whole-note error.**
Keep the uniform two-resonance bridge as the reference for coupled
studies. Playback stays unchanged.

## Held predictions

The [uniform pair](d7-pair.md) uses the same spatial projection for
both resonances. The [previous spatial fit](d7-spatial.md) changes
their shapes with frequencies and masses fixed. The joint fit
adjusts shapes, frequencies and effective masses together.
Whole-note error averages the one-second normalized mono and
stereo-power spectral distances. Lower is better.

| Held strikes | Uniform pair | Previous spatial | Joint spatial |
|---|---:|---:|---:|
| Soft (pp) | 1.06139 | 1.09185 | 1.08749 |
| Medium (mf) | 0.71788 | 0.71714 | 0.72106 |
| Loud (ff) | 0.64504 | 0.64257 | 0.66182 |
| Modal | 0.84454 | 0.85682 | 0.86342 |
| DWG | 0.77166 | 0.77756 | 0.78349 |
| Direct D7 | 0.85028 | 0.84881 | 0.84382 |
| All 42 predictions | 0.80810 | 0.81719 | 0.82346 |

The joint fit improved 19 of 42 predictions against the previous
spatial fit and 18 against the uniform pair. Mean error rose 0.77%
and 1.90% respectively. The isolated reference scored 0.76337 and
does not transfer energy to unstruck strings.

### Did D7 get louder?

On loud neighboring strikes, the D7 peak moved 2.15 dB closer to the
recorded level compared with the previous spatial fit. The D7-band
peak itself rose 1.36 dB against a fixed reference. The struck key's
main peak fell 0.79 dB, accounting for the rest. The model also
delivered 1.51 dB more net mechanical work to D7 in this band,
relative to hammer work. The response remains 10.20 dB too quiet.

| Loud neighboring strikes | Uniform pair | Previous spatial | Joint spatial |
|---|---:|---:|---:|
| D7 peak relative to struck key, dB (recorded −34.56) | −46.82 | −46.90 | −44.76 |
| D7 peak relative to isolated main peak, dB | −46.54 | −47.10 | −45.74 |
| Struck peak change from isolation, dB | +0.28 | −0.20 | −0.99 |
| D7 band drive relative to hammer work, dB | −57.60 | −58.39 | −56.68 |
| D7 band net work relative to hammer work, dB | −40.77 | −41.42 | −39.91 |
| D7 decay error, dB | 3.48 | 2.88 | 3.85 |
| Residual after three components, % (recorded 43.41) | 15.17 | 13.15 | 16.16 |

The values average six neighboring keys and both solvers. The
residual measures structure in the summed output near D7. It
remains well below the recording. Compare two individual loud strikes
against the previous spatial fit.

* **D♭7** reduced D7's relative deficit by 6.48 dB. The D7 peak rose
  only 0.79 dB while the struck D♭7 peak fell 5.69 dB.
* **F7** increased the D7 peak by 2.86 dB and the struck peak by
  0.72 dB. In-band mechanical work rose 3.01 dB.

For medium strikes, mean absolute D7 level error grew from 3.24 to
4.10 dB. With E7 struck, the main peak fell an additional 4.36 dB
and the D7 peak fell 0.29 dB. The relative D7 level ended up
10.84 dB above the recording. Fitting the ratio alone can reward
attenuation of the struck key. The current objective already
penalizes main peak changes, but allows large ones.

### Where did whole-note accuracy change?

Across medium and loud neighboring strikes, mean absolute struck-key
pitch error fell from 4.12 to 3.97 Hz against the previous spatial
fit. Main-band decay error fell from 4.64 to 4.41 dB. These averages
hide a large increase in whole-note error on loud C7.

* **Loud C7** accounts for 83% of the net increase in whole-note
  error against the previous spatial fit. Its error rose from
  0.53712 to 0.64670. The main-band decay error rose from 2.33 to
  4.19 dB, while pitch error increased only 0.15 Hz.
* **Soft F7** improved from 1.56191 to 1.53051, still above the
  uniform pair's 1.38214. The second resonance dissipated 0.32%
  of hammer work, up from 0.004% in the previous spatial fit.
  This key and loud C7 together account for 84% of the net error
  increase against the uniform pair.

These contributions describe the recorded changes in error. They
do not establish which part of the spectrum caused the difference.

The [fixed-reference study](d7-level.md) separates the main-peak
change from D7 transfer and traces the loud C7 regression.

## Selected parameters

Each mode lists frequency in Hz, effective mass in kg, Q, slope and
curvature. Costs use training strikes only. Each row is an independent
calibration, shared by Modal and DWG.

| Held | Mode 1 | Mode 2 | Previous spatial cost | Joint cost |
|---|---|---|---:|---:|
| pp | 2425, 2.153, 356.76, 0.0625, 0 | 3000, 2.560, 600, −0.4375, −0.125 | 0.98460 | 0.98175 |
| mf | 2612.5, 0.587, 120, −0.0625, 0.125 | 2850, 2.153, 300, 0, 0.25 | 1.06563 | 1.06130 |
| ff | 2212.5, 2.348, 120, 0.0625, 0.125 | 1950, 2.560, 424.26, 0, 0 | 1.16376 | 1.15512 |

All three training costs fell by less than 1%. The second
resonance reached the upper frequency limit with pp held out.
Its mass reached the upper limit in the pp and ff splits. The
estimates depend on the starting bridge, search bounds and the
assumption of equally spaced key positions. They cannot identify
the physical soundboard geometry from these recordings.

## Verification

All 630 control rows matched the previous spatial study exactly.
Across all 756 strikes, the largest absolute energy residual was
below 3.32 × 10⁻¹⁵ J overall and 1.52 × 10⁻¹⁵ J for the shared
bridge. Apparent contact gain stayed below 6.94 × 10⁻¹⁷ J.
Independent NumPy SVDs matched the Go complexity calculation
within 1.55 × 10⁻¹⁴ across 24 training groups. Tests cover the
coupled steps, bounds, fixed Q, training splits and unchanged
mechanics. No listening test was conducted.

## Calibration

The [previous spatial study](d7-spatial.md) distributed each
resonance across the bridge after selecting its frequency and mass
with uniform coupling. This test lets all eight parameters move in
one search. It keeps the same passive midpoint solve, two string
polarizations, hammer, wire tensions, losses, local loads, radiation
and board filter. No separate signal is added to the sound.

For each split, load the earlier spatial fit from training rows alone.
Use the same [signed shapes and normalization](d7-spatial.md#what-changed).
The normalization fixes the sum of squared coupling coefficients
for a given effective mass. Changing mass changes the strength of the
coupling, while slope and curvature redistribute it across the keys.
Both quality factors Q stay fixed. A change in resonance frequency
can still change the damping rate in seconds.

| Parameter per resonance | Bounds | Initial step | Final step |
|---|---:|---:|---:|
| Frequency | 1800–3000 Hz | 100 Hz | 12.5 Hz |
| Effective mass | 0.04–2.56 kg | 1 octave | ⅛ octave |
| Slope | −1.875 to +1.875 | 0.5 | 0.0625 |
| Curvature | −1.875 to +1.875 | 0.5 | 0.0625 |

At each of four resolutions, test both directions along every
parameter axis. Also test simultaneous changes to frequency, log₂
mass, slope and curvature for each resonance, using the following
four directions and their negatives. Each sign denotes one step in
that coordinate.

```text
+ + + +
+ − + −
+ + − −
+ − − +
```

Skip out-of-bounds moves. Keep the best strict improvement across
both resonances, then try one additional axis pass from that point
if the first pass improved. Halve the step sizes for the next round.
This is a bounded local search. It can accept a combined change
that would fail one parameter at a time. It does not test all possible
pairs or move both resonances simultaneously in a single step.

## Evaluation

Withhold one dynamic across B6 through F7 on the Iowa Steinway B.
Each trial uses the other two dynamics, seven keys and both solvers,
giving 28 training predictions. One set of bridge parameters applies
to every key and both solvers in the split. Repeat for pp, mf and ff.
The 42 held predictions use 21 distinct recordings.

The [training objective](d7-complexity.md#measuring-complexity)
combines spectral distance, main pitch, sustain, peak change,
sympathetic level, decay, spectral shape and complexity. Soft
neighboring strikes remain in the whole-note comparison. Their
D7 transfer targets are excluded because they approach the recording
floor. With ff held out, only mf neighbors provide transfer targets.

The opening peak level compares the strongest D7-band peak
(2351–2399 Hz) with the struck key's main peak over the first 400 ms.
Adding the main peak's change relative to the isolated control
gives a comparison with a fixed denominator for that strike.
The [work measurements](d7-energy.md#method-and-verification)
separately track mechanical transfer relative to hammer work.
Decay measures the change in band energy from the opening window
to the next 400 ms.

## Reproduce

The first command summarizes the tables with NumPy. Repeating the
fit requires the Iowa AIFFs, FFmpeg and about 800 MiB of temporary
space. Append the central directory to the prediction command if
the recordings are split across caches.

```sh
study=internal/study/prediction
python3 -B "$study/d7_spatial_joint.py"
work=$(mktemp -d)
go build -o "$work/prediction" "./$study"
GOMAXPROCS=9 "$work/prediction" -d7-spatial-joint "$study/d7-spatial.csv" -steinway "$IOWA_DIR" > "$work/runs.jsonl" 2> "$work/log"
OPENBLAS_NUM_THREADS=1 python3 -B "$study/d7_spatial_joint.py" --work "$work" --iowa "$IOWA_DIR"
go test -count=1 "./$study/..."
(cd "$study" && python3 -B -m unittest discover -p 'test_d7_*.py')
```

Stages 0–4 replay the isolated, joint string, dual-axis, uniform
pair and previous spatial controls. Stage 5 is the joint spatial
fit. The CSV schema follows the [spatial study](d7-spatial.md#reproduce).
The earlier joint string fit appears as `joint` in the analysis
output and the new bridge fit appears as `joint-spatial`.

[Calibration](../../internal/study/prediction/physical/bridge_spatial_joint.go) ·
[Search tests](../../internal/study/prediction/physical/bridge_spatial_joint_test.go) ·
[Seed tests](../../internal/study/prediction/d7_seed_test.go) ·
[Analysis](../../internal/study/prediction/d7_spatial_joint.py) ·
[Analysis tests](../../internal/study/prediction/test_d7_spatial_joint.py) ·
[Measurements](../../internal/study/prediction/d7-spatial-joint.csv) ·
[Receiver modes](../../internal/study/prediction/d7-spatial-joint-modes.csv)
