# Can the grand play smoothly down to MIDI 1?

**20 December 2026 · Steinway B.** The current mechanics can play a
smooth sequence if the controller gives up much of the quiet range.
Passing a step test alone is a poor way to choose the action. Keep
[Level](bridge-touch.md) as the coupled research reference. The data
do not establish how quiet the piano should be at MIDI 1.

[Independent measurements](launch-evidence.md) ·
[Flight equations](launch-flight.md) ·
[Full step results](../../internal/study/prediction/launch-study/summary.csv) ·
[Held predictions](../../internal/study/prediction/launch-study/prediction.csv) ·
[Spatial comparison](bridge-position.md)

## Three different meanings of velocity

The calibration has only three assigned recording labels. They are
32, 80 and 127. The previous law specifies speed at first contact.
For the fits omitting 32 or 80 this is `4 (v/127)` m/s. When 127
is omitted it is `5 (v/127)^1.25` m/s. This extrapolates to 0.0315
and 0.0117 m/s at MIDI 1. Neither value was measured.

Suppose the jack lets go 1.2 mm short of the first wire. At a constant
downward acceleration of 9.81 m/s², the hammer needs more than
0.1534 m/s **at release** to strike. Applying the old law at release
would miss MIDI 1–4 in the first two splits and 1–7 in the third.
Alternatively, supply exactly enough extra energy at release to give
the intended impact speed. Flight alone then adds latency. Gravity
during contact can still change how much energy reaches the strings.

We tested all three interpretations. Each uses the frozen 960-proposal
Level fit with 24 connected unisons, gauge masses, 104 passive body
modes and 120/s damping on the 23 neighbours. No changes were made to
felt, unison settings, radiation gains or the linear impact path.
The [contact solver](../../internal/study/prediction/coupling/strike.go)
uses midpoint gravity through collision and rebound until the first
whole step back past let-off. It then coasts and freezes the potential
term. The signed potential is relative to first contact. The energy
audit includes the hammer, felt, wires, board and dissipated energy.
Output windows start at contact, so the score does not test latency.

| Interpretation | Omitted dynamic, mean error | Soft only | Median pitch error, cents | Median decay error, dB |
|---|---:|---:|---:|---:|
| Original speed at contact, no gravity | **0.37023** | **0.42368** | 2.247 | 1.078 |
| Same impact speed, gravity active | 0.37088 | 0.42590 | 2.247 | 1.086 |
| Old speed at release, gravity active | 0.37048 | 0.42472 | 2.247 | 1.102 |

Each row covers 72 one-second predictions from the single coupled
integrator. Averaging the mono and stereo-power distances gives the
score. Lower is better. The baseline reproduces all 72 earlier scores.
No reserved recordings were used. These differences are small. A
better fit at the three anchors would still tell us little about the
unrecorded quiet end.

## How a single step can jump 50 dB

We replayed all 2,304 original attacks from MIDI 1 through 32 and
reproduced the four stored input and response measures at CSV precision.
The original B♭4 jump at 1→2 occurs with the loud recording withheld.
Both strikes have one continuous force pulse. The Fourier magnitude
of hammer force at nominal pitch relative to impulse rises from
−85.92 to −31.16 dB. The output band rises 41.61 dB. The cancellation
is already present in the force before any microphone model.

With gravity, that particular output step shrinks to 0.85 dB. The new
worst step is E2 in the same split. From 1→2 the fraction of kinetic
energy transferred to the instrument jumps from 1.10 × 10⁻⁷ to
7.40 × 10⁻⁴ as contact grows from 2.40 to 5.60 ms. The output band
rises 50.72 dB and broadband level rises 41.08 dB. Gravity changes the
duration of an extremely light touch. A single pitch cancellation
cannot explain both cases.

## Can one shared controller fix it?

Use the [previous definitions](bridge-touch.md#what-the-sweep-measures).
The pitch band is a Hann-windowed ±50 Hz sum around nominal pitch over
100 ms. It may include part of the second harmonic and DC in the bass.
Wide is the unwindowed RMS of the same output in dB. Neither quantity
is calibrated SPL or perceived loudness. The archive also reports
the bridge band normalized by incoming hammer energy.

We held the original contact speed from MIDI 32 upwards and used
gravity for the new controls. First transfer only the slopes from two
[measured controller mappings](launch-evidence.md) to log release
speed, anchoring each at 32. The Bösendorfer measurement timed travel
over an interval. The Yamaha measurement used peak hammer speed.
Neither measured the Iowa piano at impact or covered MIDI 1–15.

Next try cubics in log release speed. Set the release speed at 1 and
match both the value and derivative at 32. Let the starting tangent
be a multiple of the secant in log speed. The first three cubics use
a multiplier of one. No MIDI-dependent output gain is applied.

| Law below 32 | Worst wide step | Worst pitch step | Wide steps >3 | Pitch steps >3 | Median wide rise 1→32 |
|---|---:|---:|---:|---:|---:|
| Original, no gravity | 25.01 | 41.61 | 346 | 422 | 54.93 |
| Original impact with gravity | 41.08 | 50.72 | 391 | 455 | 71.78 |
| Cubic, 0.180 m/s | 10.15 | 21.95 | 100 | 257 | 34.71 |
| Cubic, 0.250 m/s | 2.49 | 20.30 | 0 | 73 | 21.39 |
| Cubic, 0.400 m/s | 1.22 | 4.27 | 0 | 6 | 12.11 |
| Doubling every 25 steps | 1.24 | 4.06 | 0 | 4 | 11.69 |
| Tenfold every 71.3 steps | 1.57 | 4.68 | 0 | 9 | 14.18 |
| Fit wide alone, 0.220 m/s × 0.6 tangent | 2.74 | 11.51 | 0 | 115 | 25.12 |
| Fit both, 0.435 m/s × 0.2 tangent | 1.22 | 2.66 | 0 | 0 | 10.70 |

Steps are absolute dB differences across all 9,072 adjacent pairs
per law. The final column is the median of 72 endpoint differences,
also in dB. The same 33–127 solves are reused for every gravity arm
in this table. All these arms therefore have the identical 0.37088
prediction at recorded levels. The original upper range comes from
the [earlier measurements](../../internal/study/prediction/mobility-diagnostics/keyboard-level.csv).

## Is this just an optimizer limitation?

We ran two sweeps of 203 contact speeds from 0.010 to 1.020 m/s in
0.005 m/s steps, with and without gravity, on all 72 curves. For a
monotone shared mapping within one split, ask for a maximum difference
of 3 dB **anywhere inside each MIDI interval**. This stronger
condition prevents jumping over a narrow dip between integer commands.

If two speed probes differ by D dB in one channel, at least
`max(0, ceil(D/3) − 1)` boundaries must lie strictly between them.
Take the largest requirement over the channels and keys. Requirements
for disjoint open intervals add. [Dynamic programming](../../internal/study/prediction/calreport/launch_bound.go)
maximizes the sum over partitions and adds one for the first interval.
This is a lower bound. Finer probing can expose more excursions.

| Omitted label | Speed probes inside original range, m/s | Wide alone, no gravity | Wide alone, gravity | Both, no gravity | Both, gravity |
|---|---|---:|---:|---:|---:|
| 32 | 0.035–1.005 | 33 | 39 | 116 | 111 |
| 80 | 0.035–1.005 | 34 | 42 | 135 | 132 |
| 127 | 0.015–0.890 | 44 | 54 | 144 | 160 |

Only **31** intervals are available. For these fixed mechanics even
the broadband requirement cannot cover the full original speed range.
This does not rule out a curve that skips dips at integer samples, a
change in the mechanics or a different definition of a meaningful
colour change. It says nothing about whether the original low speeds
are realistic. [All bounds](../../internal/study/prediction/launch-study/bounds.csv)
include suffixes for higher starting speeds. Held 0 pools all curves
over their common probe range.

## How well does the step limit transfer?

We [screened 813 monotone cubics](../../internal/study/prediction/launch-study/screen.csv).
Starting release speeds ran from 180 to 450 mm/s in 5 mm/s steps and
tangent multipliers from 0.1 to 1.5 in steps of 0.1. Positive Bernstein
coefficients of the derivative certified monotonicity on the full
interval. We interpolated levels in dB at the endpoints and included
all interior speed probes. Require at most 2.75 dB to leave margin
below 3 dB. Prefer the lowest starting release speed, breaking ties by
the smallest worst step. Of the 813 controls, 616 passed for wide
alone and only 21 passed for both. All reported final steps use fresh
contact solves.

The 0.435 m/s control passed every integer step, with seven pitch-band
drops larger than 1 dB remaining. A [quarter-step replay](../../internal/study/prediction/launch-study/fractional.csv)
from 1 through 32 found the same maximum within each MIDI interval
when taking the worst across keys. The worst single quarter-step was
0.676 dB in the pitch band and 0.306 dB broadband.

We then [omitted each key](../../internal/study/prediction/launch-study/omissions.csv)
from the controller selection, keeping the underlying instrument
fixed. Omitting F7 selected 0.415 m/s and a 0.3 tangent. Replaying
F7 gave **3.30 dB** against 2.65 dB estimated on the remaining keys.
The wide-only selection changed for G4 and E5, where direct steps
were 2.82 and 2.83 dB. All other selections stayed the same. This
tests dependence of the mapping on the development keys. Their
mechanical calibrations and connections remain in the simulation.

## What happens when regulation changes?

Hold the player's release commands fixed. Move let-off from 1.2 mm to
the two ends of the [static regulation range](launch-flight.md).
The 0.435 m/s law passed all 9,072 steps with the short gap. At the long
gap it missed one. F7 rose **3.020 dB** from 7 to 8 in the split that
omitted medium strikes. This is a failure of our engineering margin.
We have no evidence a listener could distinguish it from 3.000 dB.

We [rechecked the 21 passing curves](../../internal/study/prediction/launch-study/regulation.csv)
at nine distances from 0.79375 to 1.5875 mm, replacing the midpoint
with 1.2 mm. The screening estimate accounts for the change in impact
speed, using the original 1.2 mm contact grid. Again take the smallest
starting speed satisfying 2.75 dB, breaking ties by the smallest
worst span over the nine distances. This gave 0.445 m/s and a 0.3
tangent. Repeat the simulation with the actual gap for each point.

| Let-off | Worst pitch step, dB | Worst wide step, dB | Median wide rise 1→32, dB |
|---|---:|---:|---:|
| 0.794 mm | 2.456 | 1.178 | 10.12 |
| 1.200 mm | 2.463 | 1.188 | 10.36 |
| 1.588 mm | 2.616 | 1.196 | 10.60 |

All **20,088** adjacent pairs from 1 through 32 passed across nine
distances. The worst step was F7 at 6→7 with the longest gap. No
smoothness claim is made for gaps between probes. Above 32 both
selected curves give identical commands. We replayed those higher
velocities at the nominal and two extreme gaps only. These are
development sweeps with the same mechanics used in selection.

**Decision.** A controllable launch helps, but 10.36 dB is a small
part of the original simulated 54.93 dB rise below 32. The original
rise itself has no recording-level calibration. At MIDI 1 the
selected release command gives 0.418 m/s at
impact under nominal regulation. This is a controller choice.
A real action can arrive much more slowly. Keep this curve as a
sensitivity result. Establishing an expressive range requires evidence
for actual low-speed motion and radiated levels, including missed
strikes. A deep notch in a weak harmonic should also be assessed
relative to the rest of the sound before treating it as disqualifying.

## Reproduction

The [numeric archive](../../internal/study/prediction/launch-study)
contains only measurements, summaries and checksums. Its 105,120
attack solves include repeated controls and the 288 omitted-key replays.
There are 216 additional one-second predictions. The largest audited
residual was below 8.52 × 10⁻¹³ J. The public checker recomputes
selections and summaries and checks the old Level scores, velocity
grid, launch energies, gap changes and fractional replays.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction launch-report launch-study
go test ./calreport
go test -count=1 -run '^Test(SoftLaunch|Flight|ImpactPanel)' . ./coupling
```

For fresh renders use a private directory containing the original
`panel-balance-03.json`, `input.gob` and `round-43.json` from the
[bridge study](bridge-mobility.md#reproduction). The runner pins
the Level fit by digest. From the same directory in the source tree,
set FIELD_RUN to that private directory and run the following.

```sh
export FIELD_RUN GOMAXPROCS=32 GOMEMLIMIT=35GiB
CGO_ENABLED=0 go test -c -o "${FIELD_RUN:?}/launch.test" .
"$FIELD_RUN/launch.test" -test.v -test.timeout=2h \
  -test.run='^TestLaunch(Grid|Gravity|Scores|Curves|Spacing|Frontier|Sensitivity|Omissions|Regulation)$'
go run ../../../cmd/studies prediction launch-report "$FIELD_RUN/archive" --export-from "$FIELD_RUN"
```

Index is one-based. For the grid sweeps it means (Index + 1)/200
m/s. For upper it means MIDI Index + 32, for quarter it means
1 + (Index − 1)/4 and elsewhere it means MIDI Index. Speed is
impact speed in m/s. Input is kinetic energy in joules. Transfer
is net work on the wires and board divided by input. Pulses counts
runs of positive total load. LastMS is the last positive load time.
ForceDB is relative to impulse. Normalized is the energy-normalized
bridge band. Held identifies the omitted dynamic, with 0 for pooled
rows. ReleaseMM denotes mm/s and GapMM denotes mm.
