# Rhodes low panel displacement audit

The baseline uses a fixed **hammer-to-tip mass ratio** of 0.25. It
implicitly scales both hammer mass and pickup field length across the
keyboard. The conversion from rank to launch speed is uncalibrated.
The following quantities describe the simulation.

Run from the repository root with LOW_ROOT pointing to the panel
containing LOW_REGISTER.json and LOW_LOSS.json.

```sh
LOW_ROOT="$HOME/.cache/keys-study/eti-roads/low-panel" go test ./internal/study/struck -run '^TestLowScale$' -count=1 -v
```

The check uses 48 elements and all 544 strikes on 32 keys. At the
handoff to free motion, the reconstructed full tip divided by field
length agrees with the renderer to within 1e-10. Each modal energy
divided by launch energy agrees with the handoff fraction to within
1e-12. These checks cover normalization only. They use no audio levels.

## Conversion

Let T be the fundamental tip value of the mass-normalized eigenvector
in inverse square root kilograms, and U the speed in m/s represented
by one model speed unit. The effective modal mass at the tip is
M = 1/T² kg. Each solver coordinate q has units of seconds in these
speed units. The physical tip displacement is U times the sum of
q_j T_j/T. The fundamental contributes U q and its signed velocity at
handoff is U v. For damped frequency w in radians/s and linear decay d,
the fundamental energy is M U² [v² + (w² + d²) q²]/2. The corresponding
displacement envelope at handoff is U hypot(w q, v + d q)/w. The later
envelope uses phaseEnergy with the same initial quadratures and
amplitude-dependent decay.

The frozen pickup sees displacement divided by an effective length
L = U × 2 × 0.25 × forkParticipation(0, 0.18) × Gap / w.
Here 0.25 and 0.18 are reference constants in advanceImpact. Varying
hammer mass or strike location must leave that conversion fixed to
isolate transfer. The field gap multiplier is one. Since Gap scales as
frequency to the power 0.69066, L scales as frequency to the power
−0.30934 at common U.

## Results at rank 42

Use U = 1 m/s for the table. Velocity refers to the fundamental at
handoff and amplitude to its envelope at 300 ms.

| MIDI | M (g) | Implied hammer (g) | L (mm) | Velocity (m/s) | Amplitude (mm) | Amplitude / L |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 28 | 0.750 | 0.187 | 0.04269 | 0.0716 | 0.27591 | 6.46 |
| 39 | 0.533 | 0.133 | 0.03507 | 0.0661 | 0.14014 | 4.00 |
| 51 | 0.380 | 0.095 | 0.02830 | 0.0510 | 0.05824 | 2.06 |
| 69 | 0.247 | 0.062 | 0.02052 | −0.0029 | 0.01407 | 0.69 |
| 91 | 0.166 | 0.041 | 0.01385 | −0.0034 | 0.00085 | 0.06 |

The implied hammer mass nearly halves over the 24 bass keys and varies
by a factor of 4.52 across this panel. That follows directly from the
reference mass convention. The experiment has no independent hammer
mass observation. Signed velocity depends on phase at separation.

Reinterpreting U as twice as large doubles all listed lengths and
velocities, quadruples energies and preserves the pickup input. Changing
launch speed inside the solver instead affects nonlinear contact and
loss. A physical calibration needs an independent scale such as measured
hammer speed or tine displacement. Treat pickup-derived excursions as
ratios conditional on the field model and keep fitted mass multipliers
distinct from measured hammer weights.
