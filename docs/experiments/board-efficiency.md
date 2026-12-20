# Steinway B · faster solves for dense soundboards

**20 December 2026.** The [coupled string and body model](board-coupling.md)
can keep every resonance while solving a smaller system at the string
endpoints. A separate output option saves memory during fitting when
only hammer force and the estimated reaction are needed.

## Cost of one strike

Median elapsed times for three single-strike runs on a local AMD Ryzen 5
4600H, Go 1.26.8 linux/amd64. Each run builds the system and renders one
second at 48 kHz on a single goroutine. These are offline research costs.
They exclude radiation fitting and spectral scoring. Each uses one
synthetic C4 strike at velocity 80 with the passive common load enabled.
The 24-key case connects all 64 development wires and adds 120 s⁻¹ of
damping on the 23 unstruck keys.

| Keys | Modes | Direct | Endpoint | Speedup | Endpoint, support only | Allocated, full → support |
|---:|---:|---:|---:|---:|---:|---:|
| 1 | 40 | 196 ms | 97 ms | 2.03× | 88 ms | 16.2 → 0.79 MB |
| 1 | 96 | 552 ms | 175 ms | 3.15× | 120 ms | 37.8 → 0.80 MB |
| 1 | 128 | 828 ms | 180 ms | 4.60× | 131 ms | 50.1 → 0.80 MB |
| 24 | 40 | 1,645 ms | 1,358 ms | 1.21× | 1,370 ms | 16.7 → 1.26 MB |
| 24 | 96 | 2,548 ms | 1,509 ms | 1.69× | 1,518 ms | 38.3 → 1.29 MB |
| 24 | 128 | 3,209 ms | 1,620 ms | 1.98× | 1,520 ms | 50.6 → 1.31 MB |

Full output stores 48,000 float64 samples for every mode, in addition to
hammer force and support reaction. Allocation figures are bytes per
strike in decimal MB, including setup and outputs. The support-only
[entry point](../../internal/study/prediction/coupling/strike.go)
`StrikeSupport` uses the arguments of `StrikeLoaded` and returns
`force, reaction, audit`. All body states and contact forces still evolve.
Use the full output for scoring that needs individual body velocities.

The 24-key case spends considerable time advancing the receiver wires.
All of their partials, damping, common loads and stored energies remain
active. Adding many body modes therefore costs proportionally less than
on the isolated key. Runtime depends on hardware and concurrent activity.

## Why the reduction works

After eliminating the individual sine modes, the original
[midpoint system](../../internal/study/prediction/coupling/system.go)
has body matrix `D + U L Uᵀ`. Here `D` is the diagonal midpoint matrix
of the unloaded body. Each column of `U` is the signed mode shape at one
endpoint. Consecutive wires with identical shapes share one column.
Their effective masses add in the diagonal `L` and their projected
forces add in the vector `f`. Each wire retains independent partials,
losses, strike position and contact clearance.

Let `d` be the velocity increment of the unloaded body for this step
and `u` the projected increment at the loaded endpoints. The
[reduced solve](../../internal/study/prediction/coupling/endpoint.go)
forms `G = Uᵀ D⁻¹ U` once. With `R = sqrt(L)`, each step solves

```text
(I + R G R) R u = R (Uᵀ d + G f)
body increment = d + D⁻¹ U (f − L u).
```

The left matrix is positive definite even when two shapes are
proportional. Its Cholesky factor is reusable. For `m` modes and `p`
endpoint groups, per-step body cost scales as `O(m p + p²)`. This
removes the original `O(m²)` triangular solve and reuses projections
across a unison. Below 32 modes, or when there are at least as many
groups as modes, the original factorization remains in use. The cutoff
is a dispatch heuristic. No resonance or singular value is discarded.

## Numerical checks

For each signal take the maximum absolute difference over 48,000 samples
and divide by the direct solution's absolute peak. The body column
reports the worst individual mode among 96.

| Keys | Body velocity | Hammer force | Reaction | Maximum endpoint-solver energy residual |
|---:|---:|---:|---:|---:|
| 1 | 7.00 × 10⁻¹⁴ | 1.37 × 10⁻¹⁷ | 1.09 × 10⁻¹⁵ | 2.22 × 10⁻¹⁵ J |
| 24 | 1.13 × 10⁻¹³ | 2.74 × 10⁻¹⁷ | 1.56 × 10⁻¹⁵ | 1.15 × 10⁻¹⁴ J |

The [tests](../../internal/study/prediction/coupling/efficiency_test.go)
also compare simultaneous random forces and free decay with 40 and 128
modes. At every step they check accumulated work against storage and
loss. Interchanging the source and receiver on two wires with opposite
shapes gave a maximum difference of 4.34 × 10⁻¹⁸ m/s at a peak of
8.43 × 10⁻⁴ m/s. Support-only outputs and energy accounting matched full
output exactly at 0, 8 and 96 modes in the single-key check. These tests
cover numerical equivalence and passivity. The assumptions about mass,
compliance and acoustic radiation in the original study still apply.

```sh
study=./internal/study/prediction/coupling
go test -count=1 -v -run 'Reduced|Endpoint|StrikeSupport' "$study"
GOMAXPROCS=3 GOMEMLIMIT=700MiB go test -count=3 -run '^$' \
  -bench '^Benchmark(DenseStrike|StrikeSupport)$' -benchtime=1x -benchmem "$study"
```

## Separating the speaking mass from the tuning

[ScaleMass](../../internal/study/prediction/coupling/mass.go) gives a
fixed total speaking mass in kg for a Model B unison. For MIDI 41 to 108,
use the standard 88-key [Model B wire scale](https://www.steinwayreference.com/steinway-stringing-scales/),
reading the thinnest gauge from the top of the keyboard down. The twelve
gauge groups span 68 three-string keys. The [American music wire chart](https://www.pianosupplies.com/Merchant2/PianoWireChart.html)
maps gauges 13 to 20 to diameters 0.031 to 0.045 inches, increasing
0.001 inch per half gauge. Assume [steel density 7,850 kg/m³](https://link.springer.com/chapter/10.1007/978-3-030-44787-8_5).
For a diameter `d` and speaking length `L` in metres the estimate is
`M = 3 × 7850 × π d² L / 4`.

Lengths use the [previously transcribed chart anchors](steinway-scale.md#estimating-a-coordinate-from-speaking-length)
from [Tremaine Parsons’ original B comparison](https://www.goptools.com/steinmod/steinmod.html).
Interpolate pixel rows linearly within the plain register and use
`L = (412 − row) × 0.00524`. The unnumbered scale, pixel readings,
interpolation and the unknown construction of the recorded instrument
all limit accuracy. A two-pixel change shifts the mass by 1.6% at C4 and
14.3% at F7. It changes the implied tension about twice as much. These
are sensitivity estimates. There is no instrument-specific error bound.

For MIDI 21 to 40 we lack separate winding and core data. Retain the
study law `M = 0.012 (260/f₁)^0.65` kg, evaluated at nominal equal
temperament with A4 at 440 Hz, independent of fine tuning. This leaves
an estimated discontinuity from 25.3 g at MIDI 40 to 35.6 g at MIDI 41.
On the original bridge study path the law instead follows the fitted
frequency throughout. A 12-cent retuning changes mass by about 0.45%
on that path.

The following checks use nominal equal temperament and ignore bending
for the tension estimate. The same approximate lengths enter both
tension columns. For mass per wire `m` the solver uses
`T/L = 4 m f₁² / (1 + B)`. A useful check on scale is
[Steinway’s published 39,047 lbf](https://www.steinway.com/pianos/steinway/grand/model-b)
across 236 wires, averaging roughly 736 N. Individual wires vary.

| MIDI | Length | Power law, group | Gauge, group | Power law, per-wire tension | Gauge, per-wire tension |
|---:|---:|---:|---:|---:|---:|
| 41 | 1472 mm | 24.39 g | 35.58 g | 365 N | 532 N |
| 60 | 655 mm | 11.95 g | 11.89 g | 714 N | 711 N |
| 81 | 215 mm | 5.43 g | 3.32 g | 1205 N | 737 N |
| 98 | 89 mm | 2.87 g | 1.16 g | 1881 N | 759 N |
| 101 | 73 mm | 2.56 g | 0.90 g | 1957 N | 684 N |

`StrikeMass` takes the same arguments as `StrikeSupport` followed by
one positive group mass per key, ordered like the calibration keys.
Divide it equally among that key's wires. The separate campaign
`Mass` field controls the hammer. Body effective masses depend on the
chosen shape normalization. [Matching the original masses](../../internal/study/prediction/coupling/mass_test.go)
reproduced force, reaction and energy checks exactly with rigid and
80-mode supports. Changing just the other key's mass affected the
moving support and had no effect on a rigid support.

## How much damping should mobility produce?

For a weakly coupled, in-phase unison with total speaking mass `M`,
write `Y` for the unloaded collocated velocity per force in m/(N s)
at its fundamental. Use the convention `exp(i ω t)`. The first
sine mode has mass `M/2` and a kinetic cross mass `M/π` to the
endpoint. If its amplitude is `Q`, its reaction amplitude is
approximately `(M/π) ω² Q`. Average power into the board is half
the squared reaction amplitude times `Re Y`. Divide by twice the
stored energy `M ω² Q² / 4` to obtain the amplitude decay rate.

The midpoint solver replaces angular frequency with
`2 fs tan(π f / fs)`. Converting the small pole shift back to physical
frequency divides by the derivative `sec²(π f / fs)`. Thus to first order

```text
x = π f₁ / fs
K = 4 M f₁² (sin(x) / x)²
additional amplitude decay rate ≈ K Re Y
angular frequency shift ≈ −K Im Y
```

At a hypothetical `Re Y = 0.00066`, the power-law mass gives about
2.16 s⁻¹ of extra amplitude decay at C4 and 41.5 s⁻¹ at D7.
Using the gauge mass reduces the latter to roughly 16.7 s⁻¹.
These numbers illustrate sensitivity. A band average of `|Y|` cannot
be substituted for local conductance. The [plate survey](../../internal/study/prediction/mobility_plate_test.go)
normalizes the magnitude between 50 and 1000 Hz. Higher frequencies
depend on the assumed tail. Near a narrow resonance or with detuned
wires the perturbation formula can fail. The common one-pole load and
intrinsic string damping add other losses.

The [center-frequency adjustment](../../internal/study/prediction/field_retune_test.go)
keeps `B f₁² / (1+B)` fixed as tension changes. Individual wire offsets
then scale frequencies at constant `B`. That second convention also
moves the bending contribution. Its difference from pure retensioning
increases for upper partials. These comparisons retain the fitted
inharmonicity. Changing the mass alone does not impose a new bending
stiffness from the wire diameter.

## Observing the force that actually drives the body

[StrikePort](../../internal/study/prediction/coupling/port.go) uses the
`StrikeMass` interface and accepts a nil mass slice for the original
power law. It returns summed hammer force, summed endpoint force of
the **struck unison only**, and the mechanical energy audit. Earlier
entry points keep their signed tension-slope observation. For one wire
of speaking mass `m`, contact fraction `s`, endpoint displacement `u`
and signed kinetic cross masses `c_n`, the midpoint endpoint force is

```text
F_port = s F_hammer − (T/L) u_mid
         − (m/3) Δu̇/Δt − Σ c_n Δq̇_n/Δt.
```

These increments belong to the midpoint solve. The subsequent
common-load operation leaves the bare body's position and velocity
fixed. It changes string velocities entering the next step. Including
that separate operation in the acceleration term would misattribute
work to the body. The previous slope observation, sampled at the end of
the step, omits shear and uses a different sampling instant. The new
observation includes the dynamics of the truncated, prewarped basis.
Neither observation alone specifies microphone pressure.

In the [work test](../../internal/study/prediction/coupling/port_test.go)
independent random forces drive nine wires across three keys. Sum
`F_port × endpoint midpoint velocity × Δt` over **all** wires, including
the other keys, and compare with the bare body's stored energy plus
its accumulated damping every sample. With 8 and 80 modes, with and
without the extra common load, the worst discrepancy was
4.67 × 10⁻¹⁶ J. The new observation preserved the hammer force and
energy audit exactly with either mass convention.
