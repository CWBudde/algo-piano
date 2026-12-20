# Can softer strikes stay expressive without sudden jumps?

**20 December 2026 · Steinway B.** Changing how felt dissipates energy
at shallow compression let us retain **21.39 dB** of median broadband
rise from MIDI 1 to 32. The [earlier launch-only solution](hammer-launch.md)
retained 10.36 dB. With identical commands and nine let-off settings,
the new mechanics removed all 604 pitch-band steps above 3 dB.
The old mechanics already passed the broadband check at those commands.

The change buys control at the quiet end. It costs a little accuracy
on the recordings. Keep [Level](bridge-touch.md) as the coupled
research reference. There are no measured levels or hammer speeds
here below the softest recording. Neither the 21.39 dB range nor
the 3 dB threshold is a claim about perceived loudness.

[Independent felt evidence](felt-evidence.md) ·
[Controlled changes](../../internal/study/prediction/felt-study/controls.csv) ·
[Full range scores](../../internal/study/prediction/felt-study/summary.csv) ·
[Let-off checks](../../internal/study/prediction/felt-study/gaps.csv)

## What causes the discontinuity?

The earlier study found deep cancellations in hammer force near
the string frequency. Changing the time and shape of contact can
move these minima. A narrow-band jump can coexist with a smooth
increase in total sound energy. We measured both the band within
50 Hz of nominal pitch and broadband RMS over the first 100 ms
after contact, using the same readout as before.

Start with the 960-step Level calibration, 104 passive body modes,
24 connected unisons and 120/s added damping on the 23 neighbours.
Keep gravity at 9.81 m/s² and nominal let-off at 1.2 mm. Use the
earlier cubic in log release speed, starting at 0.22 m/s with a
tangent multiplier of 0.6. From MIDI 32 onward the impact speeds
are unchanged. Each [control](../../internal/study/prediction/felt_test.go)
uses the same 2,304 attacks across 24 keys, three splits and MIDI 1–32.

| Change before refitting | Worst pitch step, dB | Steps above 3 dB |
|---|---:|---:|
| Earlier mechanics | 11.51 | 115 |
| All wires level | 20.62 | 160 |
| Relative height differences × 0.1, 0.5 or 1.25 | 12.91–15.21 | 116–158 |
| Linear or rounded surface | 12.27–17.82 | 94–122 |
| Force derivative, 80 µs | 14.63 | 147 |
| Force derivative, 248 µs | 9.08 | 93 |
| Loss speed scale 0.10 m/s | 4.42 | 16 |
| Loss speed scale 0.05 m/s | 4.41 | 9 |
| Loss speed scale 0.03 m/s | 5.21 | 12 |
| Loss speed scale 0.01 m/s | 4.41 | 7 |

Simply levelling the wires made matters worse. The best lead was
the speed at which damping becomes appreciable. The decrease in
failures was not monotonic, and no global setting passed.

## Contact mechanics

The [surface law](../../internal/study/prediction/coupling/surface.go)
keeps the existing force above a chosen indentation D. Below D,
write x = d/D and use F(D) times
`w x^q + (1 − w) x^(p+1)`, with `w = 1/(p+1−q)`.
Here p is the existing force exponent. We tested q = 1 at 100,
250 and 500 µm and q = 1.5 at 250 and 500 µm. Both force and
slope match at D. An energy offset above D preserves continuity.
The elastic step force is the secant of stored energy. A separate
test added the change in elastic force times a relaxation time
divided by the time step, clipping the total force at zero.
The [measurements](felt-evidence.md) motivate this approximation
but do not calibrate its time constant for this piano.

For the fitted law, multiply the elastic step force by
`1 + γ v/(s + |v|)`, where v is relative compression speed and
γ is the loss coefficient. Initially s was 1 m/s. Allowing
`s = s₀ + G max(0, d_start)` lets the damping saturate at lower
speeds near first contact. The scale stays positive and fixed
within a time step. The extra work is proportional to v² and
cannot inject energy. A zero-value surface preserves the old law.

Small scales made the simultaneous Newton solve oscillate. After
24 iterations the solver can now hold the other wires fixed and
bracket each wire's scalar velocity. It checks the simultaneous
residual after each pass and still rejects nonconvergence after
128 passes. We repeated the interrupted searches. The repeated
0.10 m/s control matched byte for byte.

## Does a longer search help?

Change only the eight development keys at MIDI 73 and above.
Each key uses a single set of hammer properties for all speeds
in each split. Fit two of the assigned dynamics 32, 80 and 127
and predict the third. The other 16 keys retain their settings.
No reserved keys enter the experiment.

The [search](../../internal/study/prediction/felt_fit_test.go)
allows at most 0.01 extra training error and at most 3 dB loss
of broadband rise per curve relative to the gravity control.
For each step take the larger absolute change in the two channels.
Add 0.2 times the excess peak above 2.75 dB and 0.0001 times
the sum of squared excesses above 1.75 dB to training error.
The 2.75 dB target leaves some margin below the 3 dB test.

| Search stage | Worst pitch step, dB | Pitch steps above 3 dB | Mean omitted error ↓ |
|---|---:|---:|---:|
| Gravity control | 11.512 | 115 | 0.37088 |
| Wire heights only, ±150 µm | 6.659 | 53 | 0.37170 |
| Felt only | 6.280 | 65 | 0.37108 |
| Joint | 5.740 | 31 | 0.37298 |
| Longer joint search | 3.769 | 19 | 0.37301 |
| Four restarts, same law | 3.766 | 12 | 0.37293 |
| Four restarts, depth-dependent loss | 3.001 | 1 | 0.37267 |
| Six more starts on A6 | 2.750 | 0 | 0.37260 |
| Preserve original spectra (guard) | 2.749 | 0 | 0.37141 |
| Further local refinement | 2.750 | 0 | 0.37132 |

These are 9,072 adjacent intervals across MIDI 1–127 at nominal
let-off. Each row averages 72 one-second predictions equally,
using the mean of mono and stereo-power spectral distances.
All rows passed the broadband step test. The guard still has
13 downward pitch-band steps larger than 1 dB, so smoothness
does not imply monotonicity.

Allow 96 proposals each for geometry and felt, then 240 together
starting from the best of those two fits and the control. Continue
for 1,536 proposals per curve. Five curves still exceeded 2.75 dB.
Compare four starts of 768 proposals each with and without the
depth gradient on those curves. The remaining exception with
the gradient was A6 with 80 omitted at 3.00120 dB. Six starts of
2,048 proposals brought it below the margin. The
[search ledger](../../internal/study/prediction/felt-study/replay.csv)
lists budget ceilings and training evaluations after early exits.
The last two stages also evaluate seed settings.

## What survives a change in regulation?

Hold the release command fixed as the hammer travels different
distances. Test nine gaps from 0.79375 to 1.5875 mm, replacing the
middle gap with 1.2 mm. At that gap include quarter-step commands
and take the full span within each MIDI interval. Elsewhere test
integer commands. Each row covers 20,088 intervals from MIDI 1 to 32.

| Mechanics | Initial release, m/s | Worst pitch span, dB | Worst broadband span, dB | Over 3 dB, pitch / broadband |
|---|---:|---:|---:|---:|
| After A6 search | 0.22 | 11.416 | 4.094 | 111 / 15 |
| Earlier mechanics | 0.25 | 17.389 | 2.551 | 604 / 0 |
| After A6 search | 0.25 | 2.631 | 2.254 | 0 / 0 |
| Guard | 0.25 | 2.627 | 2.254 | 0 / 0 |
| Further refinement | 0.25 | 2.840 | 2.255 | 0 / 0 |

The nominal 0.22 m/s result retained 25.12 dB of median broadband
rise but failed away from nominal regulation. Raising the starting
release speed to 0.25 m/s retains 21.39 dB at nominal let-off.
Testing the old mechanics at that same setting isolates the effect
of the hammer changes. This is a development sweep. It cannot
guarantee smoothness between tested gaps.

The [guard search](../../internal/study/prediction/felt_guard_test.go)
used 512 proposals per curve to keep spectra near the original
**simulated** responses at all three anchors. It retained the
training and range limits and penalized peaks above 2.75 dB at
the original launch and 2.85 dB across both launches. Only integer
commands at the two extreme gaps and nominal gap entered this
second launch check. The omitted recording never entered the fit.

The guard improved five of eight changed key means but worsened
C6 by 0.01863. Another 1,024 proposals per curve cut that penalty
to 0.00898. Only two key means improved over the control after
that refinement. The worst step also grew, just exceeding the
nominal 2.75 dB target at 2.75017 dB. Median pitch and decay errors
were 2.247 cents and 1.099 dB. Keep the guard for studying quiet
control. Neither search beats Level's mean spectral error of 0.37023.
The [radiation study](bridge-geometry.md) uses a different reference.
Its improvement cannot be added to this one.

## Reproduction

The [accelerated solve](../../internal/study/prediction/coupling/kernel.go)
caches the linear instrument's simulated response to unit forces on
each wire. Hammer contact still depends on wire motion at every step.
The [direct check](../../internal/study/prediction/felt_direct_test.go)
recomputes attacks and one-second predictions from rest. Training
scores agree within 10⁻⁷ and step metrics within 10⁻⁶ dB. We also
replayed all 2,304 guard attacks at maximum travel. The largest
one-second energy residual was below 8.47 × 10⁻¹³ J.

Verify the numerical archive without recordings or fitted parameters.

```sh
cd internal/study/prediction
python3 -B felt_report.py felt-study
python3 -B -m unittest test_felt_report test_launch_report test_mobility_report
go test -count=1 -run '^Test(FeltKernel|Surface)' . ./coupling
```

For a fresh run, set FIELD_RUN to a new private directory with
the same three inputs as the [launch study](hammer-launch.md#reproduction).
Run from the same source directory as above.

```sh
set -e
export FIELD_RUN GOMAXPROCS=32 GOMEMLIMIT=35GiB
CGO_ENABLED=0 go test -c -o "${FIELD_RUN:?}/felt.test" .
for step in Geometry Deformation Loss Fit Long Depth Finish Guard Refine; do
  "$FIELD_RUN/felt.test" -test.v -test.timeout=2h -test.run="^TestFelt${step}$"
done
FELT_ARMS=base,geometry,material,joint,long,repeat,depth,final,guard,refine \
  "$FIELD_RUN/felt.test" -test.v -test.timeout=2h -test.run='^TestFeltDirect$'
for mode in '' base final guard refine; do
  FELT_GUARD="$mode" "$FIELD_RUN/felt.test" -test.v -test.timeout=2h -test.run='^TestFeltRobust$'
done
"$FIELD_RUN/felt.test" -test.v -test.timeout=2h -test.run='^TestFeltTravel$'
python3 -B felt_report.py "$FIELD_RUN/archive" --export-from "$FIELD_RUN"
```
