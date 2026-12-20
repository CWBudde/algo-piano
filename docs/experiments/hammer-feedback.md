# Steinway B · Motion at the hammer contact

**Feeding wire displacement back into the hammer lowered spectral error
by 26.2% on the six-key panel.** Both solvers improved on every held
strike. Reading velocity directly gave little additional benefit over
the current difference of successive indentations. Keep the existing
research contact law as the reference.

## What makes the difference?

The fixed and position controls use the same hammer speed for rate
loss. Only the displacement signal changes. At 48 kHz, measuring wire
motion reduced mean peak force from 84.1 to 28.3 N and extended mean
time under load from 1.42 to 3.50 ms. The wire moves away as force builds,
so the hammer compresses the felt less than it would against a fixed
surface. On loud A1 the simulated wire moves about 4 mm during contact.
On loud E6 it moves less than 0.4 mm.

| Contact calculation | Spectral error | Attack error | Sustain error | Mean impulse (mN·s) | Mean peak (N) |
|---|---:|---:|---:|---:|---:|
| Current research model | 0.5183 | 0.4328 | 0.5387 | 34.32 | 28.03 |
| Fixed surface | 0.7021 | 0.6124 | 0.7135 | 39.56 | 84.08 |
| Position only | 0.5181 | 0.4312 | 0.5397 | 34.21 | 28.32 |
| Indentation difference | 0.5191 | 0.4338 | 0.5398 | 34.36 | 27.93 |
| Direct relative velocity | 0.5185 | 0.4320 | 0.5405 | 34.36 | 28.30 |
| Position only, 4× | 0.5180 | 0.4313 | 0.5395 | 34.26 | 28.27 |
| Indentation difference, 4× | 0.5192 | 0.4342 | 0.5398 | 34.41 | 27.91 |
| Direct relative velocity, 4× | 0.5192 | 0.4337 | 0.5402 | 34.40 | 28.05 |

The panel comprises 18 withheld recordings and 36 solver predictions.
Adding displacement reduced attack error 29.6% and won on 16 of 18
recordings. The largest spectral improvement came on C4 (0.6904 to
0.3721 averaged across velocities), the smallest on E6 (0.6937 to
0.6543). The calibration was originally fitted with moving strings.
These differences measure the cost of removing feedback from that fit.
They cannot predict a percentage improvement for the shipping engines.

### Does the velocity estimate matter?

Six of the 18 calibrations selected zero rate loss. As expected, the
three one-step moving-string methods then gave identical results.
On the other 12 recordings, direct velocity beat the indentation
difference on seven. The mean spectral advantage was 0.17% at 48 kHz
and 0.004% at 192 kHz. Compared with the current research model,
direct velocity at 48 kHz raised overall spectral error by 0.05%.

Across the panel the mean absolute deviation of direct-velocity impulse
at 48 kHz from its 192 kHz value was 0.22%. Peak force differed by
1.16% on average and by up to 7.21% (loud E♭2, Modal). For indentation
differences the corresponding peak changes were 0.30% and 1.10%.
Two rates cannot establish convergence. Both solvers showed a second
contact episode on E2 at velocities 80 and 127 in all moving-string
controls. The fixed control had one episode throughout. These are
simulated forces and separations within a single strike.

### Does direct velocity recover soft G6?

The separate G6 calibration gave the following fundamental changes
from 299 to 427 ms. The recording rises **16.26 dB**.

| Soft G6 | Modal | DWG |
|---|---:|---:|
| Fixed | −19.24 dB | −19.35 dB |
| Position | +0.21 dB | +2.62 dB |
| Current model and one-step difference | +0.81 dB | +4.12 dB |
| Direct relative velocity | −3.39 dB | +3.39 dB |
| Difference, 4× | +1.61 dB | +4.12 dB |
| Direct relative velocity, 4× | −1.33 dB | +3.93 dB |

Direct velocity reduced soft G6 spectral error from 0.8191 to 0.8015
while the two solvers predicted opposite signs for the recovery.
The loud fold selected zero rate loss. Changing the velocity estimate
then cannot fix its missed fade. This comparison gives no reason to
replace the existing estimate to solve the G6 discrepancy.

## Which model already senses the string?

The [fitted playback pulse](../../piano/fitted.go) calls
`hammer.Step(0)`, tapers the pulse and normalizes its impulse.
The [ordinary real-time contact step](../../piano/contact_realtime.go)
also passes zero. The [earlier C4 study](../contact-reference.md)
tested an offline velocity estimate in the playback engine's units.

The [physical research model](../../internal/study/prediction/physical/hammer3.go)
already subtracts each wire's motion and clearance from the hammer
position. Its felt law estimates compression speed from the difference
between successive positive indentations. Some fits also subdivide
hammer motion into four steps while holding the string still during
that sample. The study below measures the effect of reading velocity
from the actual solver state. All comparisons use the research model.
The fixed control isolates a missing feedback signal and does not
reproduce the production pulse, normalization or duration cap.

## Controlled comparison

Withhold velocity 32, 80 or 127 across the keyboard. Use the existing
[Steinway panel](steinway.md) of A1, E♭2, E2, C4, B♭4 and E6. Independently
rebuild the [G6 clearance fit](g6-joint.md) with its own seven-key
treble board. Only the two other dynamics enter each calibration. Keep
the chosen hammer, stiffness, pitch, string damping, bridge and board
fixed across the comparisons. The outputs test how changing the contact
calculation affects existing calibrations. A refit could change the
ranking.

| Case | Compression before clamping to zero | Speed for rate loss |
|---|---|---|
| Native | Hammer minus wire minus gap | Existing indentation history and fitted hammer substeps |
| Fixed | Hammer minus gap | Hammer speed |
| Position | Hammer minus wire minus gap | Hammer speed |
| Difference | Hammer minus wire minus gap | Change in positive indentation per second |
| Relative | Hammer minus wire minus gap | Hammer velocity minus wire velocity |

Use one hammer update per string update in the four controls. Run the
last three at 48 and 192 kHz. A suffix of 4 means both strings and
hammer run at 192 kHz, followed by the existing antialias filter and
decimation before radiation. The higher rate checks sensitivity to
integration and propagation. It is not a measured force reference.

### Reading velocity

- Modal projects current modal velocities through the same strike
  footprint used for force and displacement before the next force kick.
- DWG sums incoming velocity waves and the current force contribution.
  The latter includes the existing contact-width smoothing. Local speed
  has the form `u + Y F`, with u the incoming and stored contribution
  and Y the instantaneous mobility. For positive depth, solve
  `F = felt(depth, hammerSpeed − u − Y F)`. The right side decreases
  or stays constant as F increases. Its value at zero brackets the
  solution with zero. Bisection leaves delay lines and felt history
  untouched until the string update.
- Each wire receives its own nonnegative force. Their sum decelerates
  the hammer. The integrated load must equal the hammer's momentum
  change. This check covers the contact impulse. It leaves the energy
  balance of the whole instrument open.

The spectrum score averages mono and combined microphone-power errors
over the first second, with each signal normalized to its first 200 ms
RMS. Attack and sustain use mono, covering the first two 4096-sample
Hann frames and frames from index 5 respectively, at a 2048-sample
hop. Brightness error is the absolute difference in the attack's
energy fraction above 2 kHz in dB. Each held recording gets equal
weight, averaging its two solvers. Dynamic labels are proxies for
hammer speed. Absolute loudness is outside this comparison.

## Reproduce the archived analysis

These measurements predate the [contact corrections](contact-balance.md).
Use the archived rows for the original results. The linked report
documents how to run and check the current solver.

```sh
study=internal/study/prediction
go run ./cmd/studies prediction feedback-summary "$study/hammer-feedback.csv"
go test ./$study/... -run 'TestFeedback|TestFelt|TestHammer3|TestFastStrike'
```

The summary checks 336 rows against the earlier Steinway and G6
controls, matching mechanics between solvers and invariance at zero
rate loss. Tests cover a known modal velocity, the DWG velocity
against the displacement update, the implicit force equation,
separation and agreement with the previous oversampled calculation.
The [repeated-strike study](restrike.md) follows the hammer back to a
ringing string. Production integration remains open.

[Contact experiment](../../internal/study/prediction/physical/feedback.go) ·
[Velocity observations](../../internal/study/prediction/physical/bridge3.go) ·
[Tests](../../internal/study/prediction/physical/feedback_test.go) ·
[Measurements](../../internal/study/prediction/hammer-feedback.csv) ·
[Board settings](../../internal/study/prediction/hammer-feedback.log.txt) ·
[Summary](../../internal/study/prediction/summary/feedback.go)
