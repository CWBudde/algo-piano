# Grand piano hammer flight after let-off

**20 December 2026.** A hammer can leave the jack moving upward and
still miss the strings. With the nominal Steinway regulation range and
gravity alone, a sounding strike requires a **release speed above
0.125–0.176 m/s**, depending on the remaining distance. The corresponding
**impact speed can approach zero**. Using that release threshold as a
minimum impact speed would remove legitimate very soft strikes.

[Flight model](../../internal/study/prediction/coupling/flight.go) ·
[Numerical tests](../../internal/study/prediction/coupling/flight_test.go) ·
[Earlier velocity sweep](bridge-touch.md)

## What actually moves?

The jack drives the hammer until escapement. The hammer then crosses the
remaining gap on its own. [Askenfelt and Jansson](https://www.speech.kth.se/music/5_lectures/askenflt/timing.html)
describe how a technician observes let-off under slow key depression.
[Steinway's regulation guide, pp. 6–7](https://www.indyptg.org/PTG/SteinwayServiceManuals/Chp2.pdf#page=7)
gives 1¾ inches (44.45 mm) for the full travel on a Model B and
1/32 to 1/16 inch (0.79375 to 1.5875 mm) for let-off. Only the last
part of the stroke enters this model. We use these static settings as
a range for sensitivity tests. The actual escapement position during
the recorded strikes is unknown.

Let `u` be upward speed at release, `d` the gap to the nearest stationary
wire and `g` a constant downward acceleration. The calculation uses SI
units. We assume 9.81 m/s² for the main test. A rotating hammer can have
a different effective acceleration at its crown. We ignore shank flex,
friction, key motion before escapement and return to the repetition lever.
The [contact solver](../../internal/study/prediction/coupling/strike.go)
begins when the first wire is reached and accounts for the different
heights of the remaining wires.

For positive `g`, a launch at or below `sqrt(2 g d)` reaches its apex
after `u/g` seconds, having risen `u²/(2g)`. Even if it reaches the
wire exactly at the apex, its impact energy is zero. Count this as
a miss and skip the contact solve. Mechanical action noise is outside
the test. For a strike, solve for impact speed `v` and travel time `t`.

```
v = sqrt(u² − 2 g d)
t = 2 d / (u + v)
½ m u² = m g d + ½ m v²
```

The time expression uses average speed and avoids subtracting two
nearly equal speeds for loud strikes. The work against gravity is stored
as potential energy. It does not enter the string and felt energy budget.

| Release, m/s | Impact at 0.794 mm, m/s | Flight, ms | Impact at 1.588 mm, m/s | Flight, ms |
|---:|---:|---:|---:|---:|
| 0.15 | 0.0832 | 6.81 | Miss | — |
| 0.18 | 0.1297 | 5.13 | 0.0354 | 14.74 |
| 0.20 | 0.1563 | 4.46 | 0.0941 | 10.80 |
| 0.50 | 0.4842 | 1.61 | 0.4678 | 3.28 |
| 1.00 | 0.9922 | 0.80 | 0.9843 | 1.60 |
| 4.00 | 3.9981 | 0.20 | 3.9961 | 0.40 |

At 0.18 m/s, changing the gap across that range changes the fraction
of release kinetic energy available at contact from 51.9% to 3.9%.
At 4 m/s both fractions exceed 99.8%. These fractions say nothing
directly about the recorded sound level.

## Can a single static gap explain the timing?

[Goebl, Bresin and Galembo, 2005, pp. 1157–1158 and Table I](https://iwk.mdw.ac.at/goebl/papers/Goebl-Bresin-Galembo_JASA2005_PianoAction.pdf#page=9)
estimated free flight on a Steinway **Model C** and two other grands.
Their estimate assumes the same gravitational deceleration. It provides
a timing comparison but cannot independently validate that acceleration.
Their velocity measurement is the maximum before impact. At soft touches
that maximum can precede release considerably. In their Fig. 8 example
the hammer stayed connected to the jack for another 78.7 ms after
the maximum, followed by 16.3 ms of flight.

Above about 1.5 m/s the estimated release and velocity maximum were
nearly simultaneous. To examine that range, substitute peak speed for
`u`, evaluate their pressed and struck timing regressions, and invert
the measured-time model via `d = u t − g t²/2`. If release was slower
than peak speed, these distances are upper bounds for those durations.

| Peak, m/s | Pressed, ms | Implied travel, mm | Struck, ms | Implied travel, mm |
|---:|---:|---:|---:|---:|
| 2 | 0.616 | 1.231 | 1.016 | 2.027 |
| 3 | 0.349 | 1.046 | 0.535 | 1.604 |
| 4 | 0.233 | 0.932 | 0.340 | 1.358 |

One constant gap at a given release speed gives just one flight time.
The two curves separate even at the same peak speed. The difference
could reflect dynamic release geometry, the approximation of release
by peak speed, or timing estimation. Directly importing either curve
into the Model B would confound these effects.

## Why the first few MIDI steps are especially fragile

In the earlier study, the speed law initializes the hammer at the
first wire. If MIDI specifies that intended impact speed, the inverse
law `u = sqrt(v² + 2 g d)` adds the potential energy needed to reach it.
This reproduces the same contact speed in the idealized model. It adds
flight time and cannot by itself repair spectral jumps. If MIDI controls
release speed instead, the strike can fail and the surviving impacts
have a different velocity curve. Neither interpretation follows from
three nominal recording levels alone.

The sensitivities on a hit are `∂v/∂u = u/v`, `∂v/∂d = −g/v` and
`∂t/∂u = −t/v`. The finite additional gap that would turn a hit into
a miss at fixed launch speed is **v²/(2g)**. The following example
targets MIDI 1 with `v = 4 × (1/127)^exponent` and uses a nominal
1.2 mm gap. These are hypothetical commands, independent of any
recording or movement of neighbouring strings.

| Exponent | Intended impact, m/s | Required release, m/s | Extra gap to miss, µm |
|---:|---:|---:|---:|
| 0.75 | 0.105732 | 0.186342 | 569.79 |
| 1 | 0.031496 | 0.156640 | 50.56 |
| 1.25 | 0.009382 | 0.153727 | 4.49 |

Consequently, a fixed small release-speed error or a change in regulation
can have a much larger effect on the bottom of the range than on the
recorded dynamics. To distinguish these mechanisms one would need
actual release speeds, flight times and missed strikes, including events
too quiet for an acoustic onset detector. The analytical model leaves
the existing playback and contact paths unchanged.

## Verification

The tests check the threshold and its adjacent floating-point values,
kinematics, inverse speed, finite-difference sensitivities and the
energy ledger. For 105,015 combinations of launch speed, gap and
acceleration with an 8 g hammer, the largest energy residual was
5.68 × 10⁻¹⁷ J or less. Five synthetic C4 strikes at a 1.2 mm gap
continued through the 100 ms coupled contact simulation. We tested
each strike twice. In one run gravity stopped at first contact. In
the second, gravity continued through contact and rebound until the
first step past the release plane. The second run counts potential
relative to first contact, so the descending hammer can recover the
energy spent on the initial rise. The largest end-of-window residual
including the rise in either run was below 5 × 10⁻¹⁶ J.
No recorded sound is needed for these tests.

```sh
go test -count=1 -v -run '^TestFlight' ./internal/study/prediction/coupling
```
