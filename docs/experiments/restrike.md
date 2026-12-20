# Steinway B · Striking a ringing string

**A soft repeat after a loud note is the strongest test of continuous
contact.** Across both solvers its median absolute change in hammer
impulse was 12.1%. Reversing the dynamics gave 0.7%. The sound of the
pair changed less than the mechanical response might suggest, because
the first note is still audible.

These are simulations calibrated on isolated Iowa notes. The dataset
used here contains no corresponding repeat recordings. The measurements
describe sensitivity to contact, with no score for realism or audibility.

## Two milliseconds on middle C

Play C4 at velocity 127 and repeat at 32. The reference impulse is the
time integral of the force of a soft strike from rest. These are the
smallest and largest impulses in the 16 timing offsets near 125 ms.

| Nominal interval | Modal impulse change | DWG impulse change | Separate periods of contact in each solver |
|---|---:|---:|---:|
| 125.479 ms | −18.1% | −16.1% | 3 |
| 127.625 ms | +34.4% | +32.9% | 1 |

A change of 2.15 ms reverses the effect. Each solver uses the same
hammer launch speed at both timings. As the wires move, they change
when the felt first touches, how far it compresses, and whether it
separates and touches again. A single gain or delay per velocity pair
would miss this behavior.

## Results across six keys

Values below are **medians of absolute changes** relative to the
independent control. A positive table entry can represent increases or
decreases. The mixed level includes the first note. Each velocity pair
has 576 simulations. The timing groups each have 1,728 and include all
velocity pairs.

| Group | Contact onset shift | Impulse change | Peak force change | Mixed level change |
|---|---:|---:|---:|---:|
| Soft → loud (32 → 127) | 0.000 ms | 0.70% | 1.33% | 0.13 dB |
| Medium → medium (80 → 80) | 0.021 ms | 2.76% | 6.76% | 0.55 dB |
| Loud → loud (127 → 127) | 0.021 ms | 3.32% | 8.51% | 0.56 dB |
| Loud → soft (127 → 32) | 0.104 ms | 12.08% | 48.94% | 0.57 dB |
| Around 125 ms | 0.042 ms | 4.75% | 10.64% | 0.58 dB |
| Around 250 ms | 0.021 ms | 3.15% | 7.29% | 0.44 dB |
| Around 500 ms | 0.021 ms | 1.56% | 3.78% | 0.29 dB |
| All | 0.021 ms | 2.62% | 6.50% | 0.43 dB |

- Modal and DWG agreed on the direction of the impulse change in
  2,542 of 2,592 matched cases (98.1%). They share the contact law
  and calibration. This checks consistency between solvers.
- The median absolute impulse change ranged from 4.56% to 5.23% on
  A1, E♭2 and E2, versus 3.18% on C4, 2.37% on B♭4 and 0.047% on E6.
  E2 accounted for 423 of the 714 changes in contact episode count.
  Each contiguous run of positive total load counts once. Even a
  single unloaded sample can separate two runs.
- For loud → soft, the 90th percentile absolute impulse change was
  50.8% and the corresponding percentile of mixed level change was
  1.49 dB. Subtracting the undisturbed first tail gave a median
  absolute level difference of 5.42 dB relative to the isolated second
  note. This subtraction includes changes to vibration already in
  progress. It does **not** mean a listener hears a 5.42 dB boost.
- Aligning the incremental response to first contact left a median
  relative waveform difference of 0.31 across the panel and 1.61 for
  loud → soft. Timing alone cannot account for the differences. This
  is a phase-sensitive waveform diagnostic with a small denominator
  for weak strikes. It is neither a perceptual distance nor an energy
  balance.

## What needs checking before playback integration?

In 287 of 5,184 simulations the hammer rebounded faster than its
second launch speed. Of those, 177 followed a loud note with a soft
one. The maximum speed ratio was 1.78. A moving string can do work on
the hammer. The momentum check below cannot distinguish energy returned
by the strings from numerical energy introduced at contact.

The [energy audit](restrike-energy.md) checks those rebounds at three
rates. It finds substantial energy return from the strings and a
separate contact defect in several DWG bass repeats. The controlled
launch here omits action reset, escapement,
damper contact and other keys. Testing prediction against real repeats
would also need recordings with known timing and damping conditions.

## Protocol

1. Reuse the [isolated-strike calibration](hammer-feedback.md) on A1,
   E♭2, E2, C4, B♭4 and E6. Omit the second velocity from calibration
   across the keyboard. Use the same frozen fit for both strikes,
   including the first when its velocity is also withheld. The three
   folds may differ. The dynamic labels stand in for launch speeds.
2. Run all nine ordered velocity pairs through Modal and DWG at 48 kHz.
   Add offsets of 0 through 15 sixteenths of the fitted period to
   125, 250 and 500 ms, rounded to the nearest sample. These sample a
   cycle of the nominal pitch. The detuned partials have their own
   phases. The 5,184 cases are a deterministic grid.
3. Keep the damper lifted. Advance the same wires, bridge and relaxing
   felt throughout. After the first hammer clears, prescribe a new
   ballistic approach starting 10 ms before the hammer would reach the
   resting wire plane. This gives at least 10 mm of travel and allows
   early contact without starting inside a moving wire. After contact
   the sum of compressive forces decelerates the hammer. Apply the
   fitted causal board to the entire sequence without a reset.
4. Compare this pair P with the coherent sum of undisturbed first
   note T and isolated second strike S at identical nominal timing.
   Both contain ordinary phase interference. Keep the original gain.
   The interval from 10 ms before to 80 ms after nominal impact gives
   the mixed level ratio RMS(P) / RMS(T + S), the incremental level
   ratio RMS(P − T) / RMS(S), both in dB, and the relative difference
   RMS(P − T − S) / RMS(S). For the aligned diagnostic compare the
   first 80 ms of P − T and S from their respective first loaded
   samples, dividing by the aligned RMS of S.
5. Check the first hammer has separated before relaunch, the second
   starts clear and rebounds, and the integrated second force matches
   the change of hammer momentum to within 1e−10 N·s. Compare isolated
   impulses, peaks and contact counts with all 36 prior controls.
   Derive rebound speed divided by launch speed as impulse divided by
   incident hammer momentum, minus one.

## Reproduce the archived analysis

These measurements predate the [contact corrections](contact-balance.md).
Use the archived rows for the original results. The linked report
documents how to run and check the current solver.

```sh
study=internal/study/prediction
go run ./cmd/studies prediction restrike-summary "$study/restrike.csv"
go test ./$study/... -run 'TestRestrike|TestFeedback'
```

[Experiment](../../internal/study/prediction/physical/restrike.go) ·
[Tests](../../internal/study/prediction/physical/restrike_test.go) ·
[Measurements](../../internal/study/prediction/restrike.csv) ·
[Board settings](../../internal/study/prediction/restrike.log.txt) ·
[Summary](../../internal/study/prediction/summary/restrike.go)
