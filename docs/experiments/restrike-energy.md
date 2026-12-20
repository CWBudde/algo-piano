# Steinway B · Where does the extra rebound energy come from?

**Ringing strings account for most of the extra hammer energy.**
At 48 kHz they returned enough to cover 98.3% of the summed kinetic
energy gains in faster rebounds. This credits each strike with at most
its own gain. All 287 original faster rebounds persisted at 96 and
192 kHz. A speed cap would suppress real energy exchange in the model.

**The contact calculation also creates energy in some cases.**
At 48 kHz, three loud-to-soft DWG repeats left the hammer with more
kinetic energy even as the strings received positive net work. The
same three failed at both higher rates. Every full 40 ms window lost
mechanical energy overall. Ordinary damping hid the local defects.

These results describe the physical research solvers under their fitted
mass, velocity and damping assumptions. The Iowa recordings contain
isolated notes. The simulations cannot establish the true return of
energy in the recorded piano or the audibility of these differences.

## The 287 faster rebounds

Each row follows the same original 287 cases. The higher rates also
produced four and five additional faster rebounds respectively.

| Rate | String return covers the gain | Covers part | No net return | Share of summed gain covered across all faster rebounds at this rate |
|---|---:|---:|---:|---:|
| 48 kHz | 186 | 98 | 3 | 98.30% |
| 96 kHz | 187 | 97 | 3 | 98.58% |
| 192 kHz | 188 | 96 | 3 | 98.66% |

The largest original rebound was A1, DWG, velocity 127 followed by
32, timing group 125 ms, offset 14 of 16 counting from zero. At 48 kHz
the hammer entered with 5.131 mJ and left with 16.326 mJ. The strings
returned 11.958 mJ. The difference of 0.762 mJ was lost at contact.
The exit speed was 1.784 times launch speed, rising to 1.793 at 192 kHz.
The model's existing vibration easily explains this rebound.

In contrast, E♭2 at offset 6 in the 125 ms group and E2 at offsets 13
and 6 in the 125 and 250 ms groups respectively showed no net return.
All three used DWG and velocities 127 then 32. Each gained energy on
both sides of the contact. This is a smaller effect on hammer speed
than the A1 example and a clearer indication of a problem.

## Where the calculation adds energy

The table covers all repeats, including hammers that slowed down.
A contact excess above 1% of the second launch energy is a reporting
threshold to show magnitude. It has no assumed perceptual significance.

| Solver | Rate | Cases | Any contact gain | Gain above 1% | Largest gain as % of launch | Net mechanical gain over window |
|---|---:|---:|---:|---:|---:|---:|
| Modal | 48 kHz | 2,592 | 842 | 12 | 1.65% | 0 |
| Modal | 96 kHz | 2,592 | 841 | 12 | 1.65% | 0 |
| Modal | 192 kHz | 2,592 | 840 | 12 | 1.65% | 0 |
| DWG | 48 kHz | 2,592 | 378 | 191 | 34.61% | 0 |
| DWG | 96 kHz | 2,592 | 375 | 160 | 28.76% | 0 |
| DWG | 192 kHz | 2,592 | 392 | 169 | 27.19% | 0 |

### Force smoothing in DWG

The largest relative contact gain was E2, 127 → 32, 125 ms group,
offset 12. That calibration has zero felt rate loss and zero memory.
The hammer feels the calculated force immediately. A causal width
filter spreads the force applied to the wire over time. The resulting
work difference persists as the time step shrinks.

| Rate | Elastic contribution | Smoothing contribution | Contact excess |
|---|---:|---:|---:|
| 48 kHz | +1.014 mJ | +0.656 mJ | +1.670 mJ |
| 96 kHz | +0.494 mJ | +0.894 mJ | +1.388 mJ |
| 192 kHz | +0.245 mJ | +1.067 mJ | +1.313 mJ |

The elastic contribution fell roughly in proportion to the time step.
The smoothing term accounted for 81% of the remaining excess at 192 kHz.
Increasing the sample rate alone leaves the larger problem in place.

### A second DWG issue without smoothing

On E♭2 with second velocity 127, width and felt memory were zero.
The effective rate-dependent felt term supplied energy in 15 cases at
48 kHz, 21 at 96 kHz and 45 at 192 kHz. The current rate law uses
the previous change in indentation while the waveguide velocity
responds to the current force. The discrepancy in timing is a plausible
cause. This work breakdown cannot isolate its cause experimentally.

### Modal

Modal applies and reads the same spatial footprint. Its largest
relative excess was E2, 127 → 32, 250 ms group, offset 8, about
0.080 mJ across all three rates. There was no fitted rate or memory
loss in this case. Elastic work did not cancel exactly. The velocity
used for modal work is the midpoint of the force kick, while contact
reads displacement after rotation, damping and bridge feedback. The
rate sweep leaves a small persistent discrepancy to investigate.

## Recommendation

Keep the moving strings and allow energy to return to the hammer.
Prioritize a reciprocal DWG contact footprint that uses matching
weights for applied force and observed wire motion. Check the same
E2 and E♭2 cases, including zero width where the timing of rate loss
can be tested separately. Evaluate the contact balance alongside
recording scores before considering playback changes.

All 5,184 original impulses matched the archived controls at published
precision. Both accounting identities closed to within 6 × 10⁻¹³ J
on the archived rows. Tests also cover a known lossless impulse,
signed damping filters, detuned wires, bridge storage, silence, and
agreement of metered and unmetered contact.

## What the audit measures

Use the [previous 5,184 repeated strikes](restrike.md) at 48, 96 and
192 kHz. Keep both hammer launches and the original interval in seconds
fixed, including the original rounding to the 48 kHz sample grid. Run the
entire pair at each rate. The higher rates update the wires, bridge,
hammer, rate-dependent force and relaxation together, preserving the
fitted number of hammer substeps per string update. Wire phase can
therefore change before the second strike. This is a rate sensitivity
test of the complete pair, without a refit.

Measure the second strike from 10 ms before nominal impact until 30 ms
after. Require contact to end at least 10 ms before the window closes.
The initial state includes the incoming hammer's kinetic energy and the
ringing strings with their bridge state. The action that launches the
hammer is outside this window. Both endpoints have uncompressed felt.
The downstream board is a one-way audio filter with arbitrary gain.
Its audio RMS does not measure mechanical energy.

### Two checks in joules

Let ΔH be the change in hammer kinetic energy, ΔS the change in energy
stored in the strings and bridge, and W the signed work into the strings
at the strike point. A negative W means the wires return energy. Count a
gain only above 10⁻¹⁰ J to separate it from rounding.

| Test | Quantity | Meaning of a positive result |
|---|---|---|
| Hammer rebound | ΔH | The hammer leaves faster than it arrived |
| Contact balance | ΔH + W | Contact adds energy over a complete compression and release |
| Mechanical balance | ΔH + ΔS | Energy increases even after losses over the 40 ms window |

For a faster rebound, the strings cover the gain if −W ≥ ΔH within
tolerance. If 0 < −W < ΔH, some of the gain is unexplained by the
strings. If W ≥ 0, the hammer and strings both gain at the contact.
Propagation losses can hide a contact defect in the mechanical total.

Independently verify that ΔS equals W minus wire and bridge losses plus
the impedance correction below. Verify that ΔH + W equals the sum of
elastic and smoothing contributions minus the effective felt loss.
Closing these identities checks the accounting. A closed identity can
still expose a solver that generates energy.

### Stored energy and work

- **Modal.** For wire mass m the coordinates are angular frequency
  times displacement and velocity. Store m/4 times their sum of squares.
  Project the midpoint velocity across the force kick through the strike
  footprint. The rotation preserves energy. Each decay factor r removes
  a fraction 1 − r² of that mode's energy after the kick.
- **DWG.** For pitch f and sample rate R, use 2mf/R times the sum of
  squared travelling-wave samples. Include both delay lines, fractional
  delays and dispersion allpasses. An allpass with coefficient a and
  memory z stores z²/(1 − a²) in sample units. For symmetric FIR tap
  magnitudes t, 1 − 2t, t the newer half of the history carries weight
  1 − t and the older half t. The weighted input squares minus the
  output square give the loss. Include both FIRs and the loop gain.
  The work velocity is the sum of incoming waves plus the force kick.
- **Bridge.** For mixing fraction r the unnormalized allpass stores
  r z² in the nominal wire units. With n coordinates and unmixed
  correction d its loss is r(1 − nr)d². DWG wires can have slightly
  different pitches. Account separately for the difference between
  each wire's energy scale and the nominal scale when reflecting
  that wire. The audit covers the ordinary single-axis panel bridge.
- **Contact.** Let v be the hammer midpoint speed and u the wire work
  velocity. Split the mean force F into the elastic force E and the
  remaining rate and memory terms. The elastic contribution per wire
  per step is E(u − v)/R. Its integral should vanish over ideal elastic
  contact. Effective felt loss is (F − E)(v − u)/R. DWG applies a
  smoothed force A to the wire while the hammer feels F, adding
  (A − F)u/R. Modal uses A = F. This is a discrete work decomposition
  on the actual trajectory. The work terms can interact, and removing
  any one would itself change the trajectory.

## Reproduce the archived analysis

These measurements predate the [contact corrections](contact-balance.md).
Use the archived rows for the original results. The linked report
documents how to run and check the current solver.

```sh
study=internal/study/prediction
go run ./cmd/studies prediction energy-summary "$study/restrike-energy.csv"
go test ./$study/... -run 'TestEnergy|TestRestrike|TestFeedback'
```

[Meter](../../internal/study/prediction/physical/energy_meter.go) ·
[Strike loop](../../internal/study/prediction/physical/restrike.go) ·
[Tests](../../internal/study/prediction/physical/energy_meter_test.go) ·
[Measurements](../../internal/study/prediction/restrike-energy.csv) ·
[Calibration](../../internal/study/prediction/restrike-energy.log.txt) ·
[Summary](../../internal/study/prediction/summary/energy.go)
