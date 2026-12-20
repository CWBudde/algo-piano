# Steinway B · sympathetic strings on a moving soundboard

**20 December 2026.** The new [study solver](../../internal/study/prediction/coupling/system.go)
lets every string move the same body and receive motion back from it.
It uses one coordinate per body resonance across all 24 development
keys. Mechanical motion can therefore travel from one note to another,
even with a single hammer strike. Both ends of that energy exchange
appear in the work balance.

## How the strings and board interact

For wire mass `M`, let `s` run from 0 at the fixed end to 1 at the
bridge. Its bridge displacement `u` is the weighted sum of the common
body coordinates. The weights are the signed mode shapes at that wire.
Write the transverse displacement as

```text
y(s) = s u + Σ q_n sin(n π s).
```

Integrating the kinetic energy over the speaking length gives a mass
`M/2` for each relative sine mode, an endpoint mass `M/3` and cross
masses `(−1)^(n+1) M/(n π)` between them. The same cross masses appear
in both directions. The endpoint spring is `T/L = 4 M f₁²/(1+B)`.
The relative modes use the inherited stiff-string frequencies and
frequency-dependent damping. The [campaign adapter](../../internal/study/prediction/coupling/campaign.go)
uses up to 128 sine modes below or at 18 kHz. A rectangular contact
patch contributes the average of each basis function both to force
projection and to the velocity the hammer feels.

Time stepping uses implicit midpoint. For half step `h`, the velocity
increment to the midpoint solves a constant matrix `M + h C + h² K`
with mass, damping and stiffness matrices. Eliminate the string modes
first, then solve the remaining small positive definite body matrix
with one reusable Cholesky factor. Frequency prewarping preserves the
specified lossless pitch for an isolated mode. The damping compensation
is first order in the loss rate. These are discretized modal energies,
including the moving endpoint terms. They do not measure acoustic power.

Holding mass fixed during prewarping changes each mode's static
compliance by the factor `(x/tan x)²`, with `x = π f / sample_rate`.
At 48 kHz this factor is 0.977 at 2.82 kHz and 0.617 at 12 kHz.
The difference from the original forced oscillator is appreciable in
high partials even at a rigid support. The tests verify passivity of
this discrete model. Exact work closure alone cannot establish
high-frequency accuracy or equivalence to the original Modal solver.

The [hammer](../../internal/study/prediction/coupling/strike.go) uses the
speed curve, mass, power-law felt, clearances and rate damping of the
study. The elastic force is the change in stored felt energy divided by
the change in compression. For relative velocity `v` in m/s the force
multiplier is `1 + loss × v / (1 + |v|)`. Its added work on compression
and reduced work on release both dissipate energy. We omit the empirical
memory blend. A unit probe on each wire gives the full contact mobility
matrix including body motion. At each step the solver finds the
simultaneous forces for up to three wires with that mobility and one
moving hammer. It advances the mechanical states only once.

The separate reaction observation uses the tension part of the end
slope as in the [bridge study](bridge-loop.md#observing-the-bridge).
It includes the moving-end slope `u` and omits bending shear. This
approximation does not determine the loaded dynamics. Radiation and
microphone filters remain downstream.

## Controls independent of recordings

The [small system tests](../../internal/study/prediction/coupling/system_test.go)
use unequal strings and three shared body resonances.

* At 48, 96 and 192 kHz, independent force sequences excite both wires
  for 50 ms, followed by 450 ms of free motion. The largest absolute
  difference between accumulated work and stored plus dissipated energy
  was 4.1 × 10⁻¹⁶ J, including the zero-damping case.
* Interchanging the driving and receiving force patches changed the
  velocity response by at most 6.51 × 10⁻¹⁸ m/s. The peak response was
  7.46 × 10⁻⁴ m/s for a 1 N pulse lasting one sample.
* With the first wire's second mode and the second wire's fundamental
  at 441 Hz, a 2 ms half-sine pulse on the first wire left 150 µJ in
  the receiver after 500 ms. That fell to 0.099 µJ with its fundamental
  strongly damped, 0.080 µJ with it shifted to 461 Hz, and exactly zero
  with the receiver disconnected.
* A precomputed [impulse response](../../internal/study/prediction/coupling/campaign_test.go)
  for a prescribed force divided evenly among the struck wires matched
  direct motion to 1.7 × 10⁻¹⁸ m/s. Different contact gaps can make the
  force distribution unequal. The fully coupled strike solves for each
  force separately.

## Development instrument

Use the [round 43](bridge-loop.md) calibration trained on soft and loud
strikes. Keep the 24 development keys and exclude the eight reserved
keys. The [standard Model B counts](steinway-scale.md) give 64 speaking
wires on this subset. A changed count resets clearance and tuning
asymmetry. A former single wire starts with outer offsets of ±0.85 cents.
Mass follows the existing estimate `0.012 (260/f₁)^0.65` kg per group.
The moving bridge replaces the isolated one-pole load.

The eight body frequencies from 91 to 1589 Hz and decay times from
0.75 to 0.18 s come from the [nominal radiation model](../../internal/study/prediction/physical/board3.go).
Here they have mechanical mass and feed motion back into the strings.
The spatial control uses `sin(j π x)` for mode numbers 1 to 8, with
`x = 0.1 + 0.8 (MIDI − 25) / 76`. The uniform control uses `1/√2`
everywhere. These simple shapes and effective masses are assumptions.
The spatial coordinate ignores the bass bridge break. The muted control
adds 120 s⁻¹ of amplitude damping to every unstruck partial. It is a
sensitivity check on receiver loss, without an explicit damper mechanism.

## How much motion reaches the other keys?

The [prescribed-force control](../../internal/study/prediction/coupling/prescribed.csv)
takes the simulated hammer load from the original isolated Modal strike
at MIDI velocity 80, divided equally among the new wires. It covers
24 keys and seven configurations. With the shared spatial board the
other strings retained a median **1.506%** of the injected work after
500 ms. For D7 the same force trace did 42.3% more work on the spatial
board than on a rigid support. A fixed force makes the load comparison
easy to reproduce, but the hammer cannot respond to its new environment.

In the [two-way contact run](../../internal/study/prediction/coupling/contact.csv)
the hammer adapts to the moving wires. The following entries are medians
over 24 strikes at velocity 80, measured at 500 ms as percentages of the
work done on the strings and body. Each column has its own median.
Energy stored in the body and loss from the struck wires and body are
omitted.

| Configuration | Mass per mode | Struck wires stored | Other wires stored | Other wires dissipated |
|---|---:|---:|---:|---:|
| Rigid support | — | 21.87% | 0 | 0 |
| Only the struck key connected | 2.56 kg | 17.60% | 0 | 0 |
| Uniform | 2.56 kg | 14.18% | 1.689% | 2.61% |
| Spatial | 2.56 kg | 16.90% | **1.395%** | 2.15% |
| Spatial, muted receivers | 2.56 kg | 17.60% | 0.00567% | 3.81% |
| Spatial, lighter | 0.64 kg | 10.85% | 4.222% | 9.14% |
| Spatial, heavier | 10.24 kg | 20.79% | 0.115% | 0.15% |

A3 produced the largest spatial transfer at this velocity, **6.07%**.
Muting the other keys reduced their stored energy on all 24 strikes.
Changing the assumed mass by a factor of four in either direction
moved the median by more than an order of magnitude across the sweep.
Establishing realistic mobility and damper state matters before
interpreting the size of the effect.

Soft and loud strikes repeat the rigid and spatial controls. Across all
264 two-way trials the largest energy discrepancy was 2.78 × 10⁻¹³ J.
Hammer work, remaining kinetic energy, stored compression and felt loss
were checked every sample. String and body storage plus accumulated
damping were compared with hammer work every 10 ms. Every trial had at
least 800 ms of free motion. The prescribed-force controls also checked
that stored energy never increased between successive 10 ms observations
during that free interval.

## Soft treble

With the spatial body, soft D7 and F7 at velocity 32 transferred **2.33
and 1.87 µJ** into the mechanical system. The rigid support gave 0.415
and 0.183 µJ. Peak hammer force changed by less than 0.01% for either
note. Even the larger work values are just 0.064% and 0.053% of launch
energy. Most of the energy stays in the rebounding hammer or is lost in
the felt. Small changes in those two large terms matter here.

The [receiver breakdown](../../internal/study/prediction/coupling/treble.csv)
tracks seven times per strike with and without the additional common
loss described below. It assigns energy to each unstruck partial by
completing the kinetic square, then groups them by their nominal
frequencies. The remaining endpoint term is counted separately.
At 500 ms with free receivers, over **99.6%** of their stored energy was
in modes nominally below 1.2 kHz in all four cases.

| Strike | Additional load | Struck wires | Other modes below 1.2 kHz | Body |
|---|---|---:|---:|---:|
| Soft D7 | Off | 0.170 nJ | 63.38 nJ | 2.80 nJ |
| Soft F7 | Off | 0.402 nJ | 55.36 nJ | 1.81 nJ |
| Soft D7 | On | 0.153 nJ | 47.36 nJ | 1.78 nJ |
| Soft F7 | On | 0.401 nJ | 42.24 nJ | 1.22 nJ |

With added receiver damping and the common load, the low remote modes
held less than 0.000007 nJ at 500 ms in both cases. Freely ringing bass
wires could sustain low-frequency motion during a treble note, but the
effect is extremely sensitive to damping. The study has no measurement
of the damper state of each other wire. A partial's stored mechanical
energy does not specify the pressure spectrum at a microphone. The
result alone cannot explain the [recorded low-frequency tail](bridge-loop.md#where-does-the-soft-treble-still-differ).

## Optional common load

The [additional load](../../internal/study/prediction/coupling/load.go)
keeps the previous one-pole loss as a hypothesis about dissipation
outside the eight modeled resonances. It can count the same loss twice.
The default `Strike` leaves it off. `StrikeLoaded` applies it to every
unison after each midpoint step. In the kinetic energy of sine mode
`n`, use the absolute sine velocity

```text
V_n = q̇_n + 2 (−1)^(n+1) u̇ / (n π).
```

Holding endpoint velocity fixed exchanges energy only with this
diagonal part of the kinetic energy. The projection uses alternating
signs and the inherited wire participation gradient, normalized to
squared length `D`, the total number of sine modes in the group. With
unnormalized projection `p`, memory `z`, corner pole `a` and
`b = sqrt(1 − a²)`, set

```text
delta = (a − 1) p − b z
z_next = b p + a z
p_next = p + r delta
```

Here `r` is the [original](../../internal/study/prediction/physical/bridge3.go)
strength-dependent mixing fraction capped at one. With equal wire modal
mass `m`, storage is `m r z² / (2D)`. Each step dissipates
`m r (1 − r) delta² / (2D)`. The audit includes these two terms.
At a rigid support the projection returns to the previous velocity
coordinates. The [checks](../../internal/study/prediction/coupling/load_test.go)
cover this recurrence, zero-strength bypass, saturation, unequal mode
counts and a coupled strike. The load represents a dissipative
approximation, separate from the reciprocal mass coupling.

## Reproduction

The first command runs synthetic checks without recordings. The second
also replays the measurement archives against the private checkpoint.
Use the [bridge reproduction procedure](bridge-loop.md#reproduction)
to obtain that checkpoint. The replay uses the medium-held fold for
all mechanical tests. The soft and loud cases include training strikes.
No prediction scores or independent validation claims follow from these
controls.

```sh
study=./internal/study/prediction/coupling
go test -count=1 -v "$study"
COUPLING_ROUND="$work/round-43.json" GOMAXPROCS=3 \
  go test -count=1 -timeout=15m -v "$study"
```
