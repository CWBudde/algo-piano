# Does one velocity step change the colour of the note?

**20 December 2026.** A continuous hammer speed can still produce a
sharp change in one harmonic. A small change in contact duration or
the timing of impacts on the three wires can make different parts of
the force cancel almost exactly at that frequency. Checking three
recorded levels misses this problem.

[Bridge experiment](bridge-mobility.md) ·
[Isolated sweeps](../../internal/study/prediction/mobility-diagnostics/steps.csv) ·
[Connected sweeps](../../internal/study/prediction/mobility-diagnostics/output.csv) ·
[Withheld scores](../../internal/study/prediction/mobility-study/summary.csv)

## A cancellation at C6

Take the moving plate with gauge masses after 448 mechanical proposals,
using the fit for which soft recordings were omitted. Simulate C6 on
its own support. From velocity 24 to 25, the last nonzero hammer force
moves from 2.833 to 2.792 ms. The net fraction of hammer energy
transferred to the instrument barely changes, from 0.05745% to
0.05750%. Yet the magnitude of the Fourier component of the summed
contact force at the fundamental, divided by total impulse, falls from
−56.8 to −63.7 dB. The energy-normalized bridge reaction around that
frequency falls **9.99 dB**. A work or total-level test alone misses it.

The simulation starts at rest. The hammer contacts the nearest wire
first. We use one mechanical law at every velocity. The launch speed
is a power of MIDI velocity divided by 127. Velocities 32, 80 and 127
are the original soft, medium and loud labels. There is no measured
hammer-speed calibration for these recordings. Many of the problematic
steps occur below the quietest recording.

### What the sweep measures

For each of six treble keys and three training splits, render all 127
velocities. Use a Hann window on the first 100 ms and sum squared
Fourier magnitudes within 50 Hz of the unloaded fundamental with an
8,192-point transform. Divide by the hammer's initial kinetic energy
and take 10 log₁₀. Absolute levels depend on transform scaling. We use
only differences within one curve. The signed difference for a step
starting at v is the level at v+1 minus that at v.

The primary screen uses 111 steps from 16 to 127, giving 1,998 steps
per condition. Keep steps starting at 1 through 15 in a separate
column for each curve. At the very bottom, even doubling launch speed
between 1 and 2 is normal for a linear mapping. The **2.75 dB** limit
is an engineering target for this one band, chosen to leave a little
margin below 3 dB. It is not a threshold established by listeners.
These simulated probes can be used during fitting because they do not
observe the withheld recording. Their results are in-sample.

## A sparse penalty missed the worst jump

Run two independent 192-step searches on each treble fit starting
from the same 448-step state, with identical proposals until a
decision differs. Restrict changes to excitation, contact, differential
coupling and tension. Use two paths each. In the smooth condition,
also probe 22, 27, 33, 40, 47, 55, 64, 74, 85, 97, 110 and 124.
Measure the windowed response at the fundamental alone in dB, without
dividing by launch energy. Let d be successive differences. Add
0.02 times the square root of the following quantity to training loss.

```
(sum(min(d, 0)²) + 0.25 × sum(diff(d)²)) / 11
```

| Support | Search | Median curve maximum, dB | Worst, dB | Steps >3 dB | Withheld score |
|---|---|---:|---:|---:|---:|
| Rigid | Plain | 2.61 | 11.73 | 28 | 0.38938 |
| Rigid | Smooth | 1.64 | 21.33 | 11 | 0.39300 |
| Plate | Plain | 1.96 | 9.74 | 13 | 0.39254 |
| Plate | Smooth | 1.60 | 3.75 | 2 | 0.39537 |
| Fitted geometry | Plain | 2.23 | 8.25 | 24 | 0.38881 |
| Fitted geometry | Smooth | 2.01 | 12.25 | 21 | 0.39256 |

The median improved on all three supports. The worst rigid case was
C6 from 17 to 18, below the first probe. Contact force relative to
impulse changed from −80.2 to −54.4 dB. The sparse penalty gave no
warning. Withheld scores also deteriorated on all three arms.

## Replace the penalty with a limit

Return to the 448-step state and cap the increase in the original
two-recording training objective at **0.02 per key and fold**, including
all retries. Keep passing keys. For a failed curve, prefer a smaller
maximum step and stop when it reaches 2.75 dB. Every retained change
must pass a complete sweep for its reported maximum. A rejected
proposal can terminate early when its first bad step already rules it
out. Prefix tests reproduce the first 4,800 samples of the longer
solve exactly. Final isolated measurements use full one-second strikes.

1. Try 256 contact, coupling and tuning proposals.
2. On remaining failures, try three paths of 320 proposals including
   string losses. Two paths penalize using the last 0.012 of the
   budget until the step limit is reached.
3. On the two remaining supports, try eight paths of 384 proposals.
   Half the moves now vary continuous rate loss, shift both outer wire
   heights together or change stiffness together with mass or loss.
4. A greedy maximum can stall when two adjacent steps compete. Try
   16 paths of 384 proposals that reduce the sum of squared excesses
   above 1.75 dB on steps from 16 to 40. Vary the training penalty
   and temperature across paths. Allow a temporary excess up to 0.05
   that shrinks to zero. A returned improvement still has to beat
   the maximum over 16–127 **and** meet the original training cap.
5. For the one remaining failure, E6 with the loud recording withheld
   on the inferred board, use a [local simplex search](../../internal/study/prediction/mobility_simplex_test.go).
   Keep mass, rate loss, hammer shape and differential coupling fixed.
   Perturb 12 continuous parameters jointly. Use 24 initial simplexes
   with 448 evaluations each at most. The search objective uses
   the maximum and a small squared excess penalty through velocity 30,
   plus a path-dependent training penalty. Record only improvements
   that meet the original training cap and pass all the way to 127.

| Gauge support | Start | First search | Retry | Fine moves | Both sides of dip |
|---|---:|---:|---:|---:|---:|
| Rigid | 9.295 | 4.880 | 3.656 | 3.252 | 2.744 |
| Plate | 9.987 | 3.935 | 2.742 | — | — |
| Fitted geometry | 8.788 | 4.069 | 3.424 | 3.275 | 3.028 |

Entries are the largest absolute adjacent step in dB over all 18
isolated curves. The rigid failure was A6, with the medium recording
omitted. After fine moves the two flanks from 23 to 24 and 24 to 25
were 3.252 and 3.244 dB. The next search improved both. The resulting
maximum met the target even though the number of steps over 1 dB
increased from 166 to 177. Controlling extreme steps does not ensure
a gradual rise everywhere.

The final simplex search brought the E6 step down from 3.028 to
2.7451 dB. The maximum over all fitted-geometry curves was then
2.74974 dB on A6. All 54 isolated gauge curves across the three
supports therefore met the 2.75 dB target. The fitted-geometry score
worsened from 0.38826 to 0.39183 through these repairs. The rigid
score moved from 0.38968 to 0.39000 and the plate from 0.39354 to
0.39294. Improving the maximum did not consistently improve prediction.

## Does the correction survive connection to other strings?

The [connected sweep](../../internal/study/prediction/mobility_keyboard_test.go)
measures 24 keys × 3 training splits × 127 velocities per condition,
with the other 23 groups damped as in the fitted instrument. There
are 7,992 adjacent pairs starting at velocity 16 or above in each.
Each strike starts from rest and uses a 100 ms solve. Launch energy
must increase with velocity.

* **Reaction** uses the normalized bridge band defined above.
  **RawReaction** adds back 10 log₁₀ of input energy.
* **Fundamental** in the CSV is the same ±50 Hz band after the fitted
  acoustic response, without energy normalization. In the bass this
  bandwidth can include DC and part of the second harmonic. Interpret
  it as a band around nominal pitch. The large jumps occur in the
  treble, where the band isolates the fundamental.
* **Wide** is 20 log₁₀ RMS of the complete output over the attack.
  These are relative simulated levels. They have no SPL calibration.

First, insert the repaired 448-step unisons into the connected
448-step instrument. Keep the existing radiation coefficients.
The held prediction moved from 0.38235 to 0.38177. Then start again
from the independently selected 960-step gauge plate. Use three paths
of 192 repair proposals and twelve paths of 320 proposals targeting
both flanks. Keep a new 0.02 allowance relative to the 960-step
isolated costs. Check the connected prediction without refitting
radiation. We call this row **Balance**.

The normalized criterion ignores the increase in kinetic energy.
It left two raw output steps above 3 dB, on C6 and E6. For **Level**,
also include the magnitude of the raw reaction step in the maximum
at every probe. If the normalized difference is d and successive
input energies are E₁ and E₂, the raw difference is
`d + 10 log₁₀(E₂/E₁)`. Start from Balance with the original 960-step
budget, using twelve paths of 256 proposals on the remaining failures.
Five treble key and split combinations changed. Neither optimizer
observes the connected output during search.

| Connected gauge plate | Normalized reaction | Raw reaction | Output band | Output steps >3 dB | Wide | Held score |
|---|---:|---:|---:|---:|---:|---:|
| Start, 448 | 9.983 | 9.628 | 9.020 | 13 | 2.412 | 0.38235 |
| Transfer repair from 448 | 2.745 | 3.250 | 3.262 | 3 | 2.412 | 0.38177 |
| Long, 960 | 9.984 | 9.630 | 9.094 | 19 | 2.568 | 0.37199 |
| Balance, 960 | 2.595 | 3.015 | 3.173 | 2 | 2.568 | **0.37000** |
| Level, 960 | **2.329** | **2.783** | **2.802** | **0** | 2.568 | 0.37023 |

All dB entries are worst absolute steps from 16 to 127. The difference
between Balance and Level on held recordings was 0.00022. Prefer
**Level** for the next physical comparison. Its largest remaining
output-band step was C♯5 from 16 to 17 in the fit with loud strikes
omitted. Among the six treble keys the maximum was 2.785 dB.
There were still 240 band steps over 1 dB, including 11 downward
steps. Four broadband steps went down, by at most 0.217 dB.

### What the limit omits

The full 1–127 range does **not** pass this test. On Level, 346 of
the 1,080 broadband steps starting below 16 exceeded 3 dB. The largest
was 25.01 dB between velocities 1 and 2 at B♭2. For the output band
the maximum was 41.61 dB between 1 and 2 at B♭4. At that same key,
the band fell 18.05 dB from 3 to 4. In all three cases the loud
recording had been withheld. Extrapolating the current launch law
to extremely small speeds needs independent evidence. A minimum
speed or a volume correction could conceal the problem without
testing whether a real hammer would strike the strings that way.

The sweep tests only attacks from rest. It does not evaluate sustained
colour, restrikes, chords, perceived loudness, monotonic dynamics on
an actual instrument, or response to continuously varying input between
integer MIDI steps. The [reproduction instructions](bridge-mobility.md#reproduction)
cover the complete sequence. In the numerical archive, the final
connected fits are `balance-02` (Balance) and `balance-03` (Level).
The checker reconstructs each output maximum from the individual
simulated measurements, including all excluded low-speed steps.
