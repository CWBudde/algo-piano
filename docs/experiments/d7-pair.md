# Steinway B · Two passive resonances on the shared bridge

**The second resonance increases the drive reaching D7 and improves
its relative level. Most of the whole-note improvement comes from
soft strikes.** Against a freshly refitted single resonance, the pair
reduces whole-note spectral error by 1.90% across the seven keys.
On mf and ff alone, error increases by 0.34%. Keep the two-mode
solver available for research and leave playback unchanged.

## Held predictions

Whole-note error averages the normalized mono and stereo-power
spectral distances over one second. Lower is better. The archived and
refitted single resonances separate the change due to recalibration
from the change due to the second resonance.

| Held strikes | Archived | Refitted single | Pair | Pair vs refitted single |
|---|---:|---:|---:|---:|
| All keys, pp | 1.10668 | 1.11298 | 1.06139 | −4.64% |
| All keys, mf | 0.67348 | 0.70993 | 0.71788 | +1.12% |
| All keys, ff | 0.66571 | 0.64836 | 0.64504 | −0.51% |
| All 42 predictions | 0.81529 | 0.82376 | 0.80810 | −1.90% |
| Modal | 0.86063 | 0.86728 | 0.84454 | −2.62% |
| DWG | 0.76996 | 0.78024 | 0.77167 | −1.10% |
| Direct D7, all dynamics | 0.90622 | 0.88487 | 0.85029 | −3.91% |

The pair improves 22 of 42 predictions over the refitted single.
Against the archive it improves 18 of 42, reducing mean error by
0.88%. Its error remains 5.86% above the isolated reference at 0.76337.
The training objective also includes pitch, sustain, level, shape and
complexity. Minimizing it can increase held whole-note error.

## How much of the D7 deficit is recovered?

When a neighbor is struck loudly, the pair raises the D7 peak by
3.45 dB against the archive. Recalibration alone recovers 1.89 dB.
The second resonance contributes another 1.56 dB. The loud D7
response still falls short by 12.26 dB.

| Held ff neighbors | Archived | Refitted single | Pair | Recorded |
|---|---:|---:|---:|---:|
| D7 band drive, dB | −60.78 | −59.18 | −57.60 | — |
| D7 band net work, dB | −43.62 | −42.19 | −40.77 | — |
| D7 peak relative to struck key, dB | −50.26 | −48.37 | −46.82 | −34.56 |
| D7 decay error, dB | 2.23 | 2.81 | 3.48 | — |
| Residual after three components, % | 10.76 | 12.63 | 15.17 | 43.41 |
| Sixth / first singular value, % | 3.06 | 3.37 | 3.49 | 22.14 |

Drive and work follow the [energy audit](d7-energy.md#method-and-verification)
and use the total effort from both modes. Values are relative to hammer
work, averaged in dB. The acoustic level compares the strongest D7
band peak with the struck key's peak over the opening 400 ms.
The two complexity measures describe structure in the summed output.
They are averaged across the two solvers. D7 motion still spans
only 13.10 Hz in Modal and 13.15 Hz in DWG at ff.

### The medium-strike tradeoff

On mf neighbors, D7 relative level error falls from 6.06 dB in the
archive to 4.22 dB after recalibration and 2.55 dB with two modes.
Nevertheless, every mf prediction has higher whole-note error than
the archive. Most of the increase on E♭7 and E7 already appears
after refitting the single mode.

* On E7 the pair overshoots the recorded D7 peak by 7.30 dB.
* On F7 the pair brings the D7 peak within 0.34 dB of the recording.
  The main peak error grows from 0.65 to 7.65 Hz compared with the
  refitted single. The added mode sits at 2850 Hz, near F7.

Across mf and ff neighboring strikes, the pair reduces D7 relative
level error from 9.01 to 7.40 dB against the refitted single.
D7 decay error increases from 3.89 to 4.11 dB. The shared response
improves transfer while also changing how the struck string rings.

## Selected bridge parameters

Each entry gives frequency in Hz, effective mass in kg and Q.
Each row represents one independent calibration with the specified
dynamic withheld. These are estimates of model parameters.

| Held | Refitted single | Pair, first | Pair, second |
|---|---|---|---|
| pp | 2425, 2.153, 504.54 | 2425, 2.153, 356.76 | 2975, 2.56, 600 |
| mf | 2600, 0.64, 120 | 2600, 0.64, 120 | 2850, 2.153, 300 |
| ff | 2200, 2.153, 120 | 2200, 2.56, 120 | 1900, 2.56, 424.26 |

| Held | Archived training cost | Single | Pair | Both modes' dissipation, % of hammer work | Second mode alone, % |
|---|---:|---:|---:|---:|---:|
| pp | 0.99536 | 0.98962 | 0.98825 | 5.68 | 0.45 |
| mf | 1.11266 | 1.10820 | 1.07750 | 22.10 | 4.19 |
| ff | 1.18759 | 1.18132 | 1.16979 | 22.34 | 1.92 |

Dissipation is measured on held strikes. The selected second frequency
varies by more than 1 kHz across the three splits. Both ff masses and
the pp second mass and Q reach their upper bounds. These data provide
little evidence for a unique second physical resonance.

## Two resonances on one bridge

The [energy audit](d7-energy.md) found weak D7 drive in the loud
holdout. This implementation gives the bridge a second resonance
with its own effective mass M, frequency f and quality factor Q.
Both resonances connect to the same weighted combination of string
ports, including both polarizations. The output remains the original
projection of the string signals through the existing board filter.
Neither resonance adds an independent audio signal.

### Implicit midpoint solve

For each mode i, p and q are velocity and displacement scaled so that
stored energy is p² + q² in joules. Use the same coupling normalization
g as the [single-mode solve](d7-reactive.md), proportional to 1/√M.
At sample rate fs define

```text
tᵢ = 2 tan(π fᵢ / fs)
dᵢ = tᵢ / Qᵢ
Dᵢ = 2 + dᵢ + tᵢ²/2
```

Let w be the vector of string port weights and m the local midpoint
coefficients. Compute the weighted midpoint drive u₀ before the shared
reaction. Each oscillator contributes gᵢ p̄ᵢ to a single reaction e.
The local filters therefore see the same scalar correction, giving

```text
β = ½ sum over ports k of wₖ² mₖ
e = g₁ p̄₁ + g₂ p̄₂
u = u₀ − β e

[ D₁ + βg₁²   βg₁g₂     ] [ p̄₁ ]   [ 2p₁ − t₁ q₁ + g₁ u₀ ]
[ βg₁g₂       D₂ + βg₂² ] [ p̄₂ ] = [ 2p₂ − t₂ q₂ + g₂ u₀ ]
```

The matrix is symmetric positive definite for the passive loads here.
Solve it once per sample. Update both states using p′ = 2p̄ − p and
q′ = q + t p̄. Apply half the reaction wₖ e on each side of the
local filter. The shared work per step equals the change in total
stored energy plus 2d₁ p̄₁² + 2d₂ p̄₂². Both damping terms are
nonnegative for positive Q. The same weights in the drive and the return preserve
reciprocity. With the second mode disabled the original scalar solve
and arithmetic order remain in use.

Both modes have the same spatial projection. This increases the
frequency dependence of the common mechanical response while keeping
one shared direction of motion. Independent bridge locations or
different mode shapes would require additional spatial information.
The [spatial coupling study](d7-spatial.md) tests smooth shapes using
key order as a proxy for position.

## Calibration and comparison

Restore the [joint unison fit](d7-unison.md) from training rows alone.
Freeze the seven keys' string parameters, hammer, wire tensions, losses,
polarization settings, local loads, radiation and board filter.
Only the shared bridge changes. Three connected stages are compared.

1. **Archived** uses the previous single resonance unchanged.
2. **Refitted single** scores the archived solution and the original
   60-point bridge grid under the [complexity objective](d7-complexity.md#measuring-complexity).
   Refine the best frequency, mass and Q.
3. **Pair** starts with the refitted single. Try a second resonance
   at 1800, 2100, 2325, 2375, 2425, 2700 or 3000 Hz, with mass
   0.16, 0.64 or 2.56 kg and Q of 30 or 300. Refine both modes
   together and retain a genuine two-mode fit in every split.

Both refinements use three rounds. In each round, test moving each
parameter up and down and retain the best improvement. Frequency
steps are 100, 50 and 25 Hz. Mass and Q move by one, one half and
one quarter of an octave. Search bounds are 1800–3000 Hz, 0.04–2.56 kg
and Q of 12–600. This bounded search does not exhaust all combinations.
The settings describe an effective shared impedance. The recordings
do not establish the physical Steinway’s bridge masses.

Withhold pp, mf and ff separately across the Iowa Steinway B panel.
Score each trial on 28 training predictions, seven keys at two dynamics
in both Modal and DWG. One bridge serves all keys and both solvers within
each split. Evaluate the held dynamic only after selection. The 42 held
predictions use 21 distinct recordings. All comparisons use the same
source material, including the original exclusions for quiet neighboring
strikes near the recording floor.

## Verification

The 756 strike rows include 504 controls. Every shared measurement
matches the corresponding archived field exactly after mapping stage
numbers. For all 108 archived neighboring strikes the new frequency
analysis matches the earlier energy audit within 2.44 × 10⁻¹⁴ relative
error. A separate NumPy SVD matches the Go training complexity in
24 pooled groups within 1.55 × 10⁻¹⁴ absolute error.

Across all stages the maximum absolute total energy residual is
below 2.81 × 10⁻¹⁵ J. The common bridge residual is below 1.81 × 10⁻¹⁵ J
and apparent contact energy gain below 6.94 × 10⁻¹⁷ J. Tests check
sample-level balance in both solvers with damped and undamped modes,
reciprocity across all six test ports, and equivalence of two
coincident modes to one with the same summed inverse mass.
No listening test was conducted.

## Reproduce

The first command summarizes the tables with NumPy. Repeating the fit
requires the Iowa AIFFs, FFmpeg and about 800 MiB of scratch space.
Append the central directory to the prediction command if the AIFFs
are split across caches.

```sh
study=internal/study/prediction
python3 -B "$study/d7_pair.py"
work=$(mktemp -d)
go build -o "$work/prediction" "./$study"
GOMAXPROCS=9 "$work/prediction" -d7-pair "$study/d7-unison.csv" -steinway "$IOWA_DIR" > "$work/runs.jsonl" 2> "$work/log"
OPENBLAS_NUM_THREADS=1 python3 -B "$study/d7_pair.py" --work "$work" --iowa "$IOWA_DIR"
go test -count=1 "./$study/..."
(cd "$study" && python3 -B -m unittest discover -p 'test_d7_*.py')
```

Stages 0 through 2 reproduce the isolated, joint bridge and two-axis
controls. Stage 3 reproduces stage 5 of the previous joint unison
study. Stages 4 and 5 are the refitted single and pair. Mass2,
Frequency2 and Q2 describe the second resonance. Loss2 and Storage2
are included in Dissipated and FinalStorage. BandDrive and BandWork
are measured for neighboring strikes in stages 3 through 5 only.

[Bridge solver](../../internal/study/prediction/physical/reactive.go) ·
[Calibration](../../internal/study/prediction/physical/bridge_pair.go) ·
[Tests](../../internal/study/prediction/physical/bridge_pair_test.go) ·
[Analysis](../../internal/study/prediction/d7_pair.py) ·
[Analysis tests](../../internal/study/prediction/test_d7_pair.py) ·
[Measurements](../../internal/study/prediction/d7-pair.csv) ·
[Receiver modes](../../internal/study/prediction/d7-pair-modes.csv)
