# Meta Upright hammer excitation study

Run `go run ./internal/study/prediction -excitation "$work/raw.npy"` with the
[pinned Meta Upright input](README.md). The command writes [192 scores](excitation.csv)
to stdout. No audio or banks are written. The same six keys and four held-out
velocities are used throughout. The two solvers share the same 24 test strikes.

## Experiment

Each fold starts by reproducing the [unregularized joint fit](joint.md).
The string scale, loss, tuning, bridge load and shared radiation response
remain fixed during the [hammer study](physical/excitation.go). The stages
are cumulative. The last two select one setting per key using the three
training velocities and both solvers. Minimize mean error over the first
two spectral frames (0–128 ms) after matching the first 200 ms RMS.
The first 200 ms of each training strike suffices for that objective.
Evaluate the selected settings over a full second on the withheld strike.

1. **Joint** uses the original 48 kHz solver. The previous optional hammer
   substeps held string displacement fixed.
2. **Coupled** updates the hammer, every string and bridge feedback together
   at 192 kHz. Recompute compression and equal and opposite contact forces
   each step. Preserve the modal bandwidth, the physical time spacing of
   both waveguide loss filters and the existing relaxation time. A 161-tap
   Blackman-windowed sinc at 18 kHz filters the bridge signal before 4:1
   decimation. Compensate its delay offline. Apply the fixed board at 48 kHz.
   This also changes the numerical approximation of DWG dispersion and
   strike smoothing. The comparison cannot isolate those from contact.
3. **Felt** adds two independent relaxation states per wire with time constants
   of 80 and 800 μs. Add a fraction of the difference between instantaneous
   elastic force and its two-state moving average. This raises force on
   loading and reduces it during unloading. Clamp at zero to prevent tension.
   Test strengths 0, 0.25, 0.5 and 1 while retaining the existing contact law.
4. **Geometry** fits effective hammer mass and contact width together with
   felt strength fixed. Test 75%, 100% and 125% of the original
   8 × (260 / f₀)^0.15 g mass, and widths of 0, 0.8%, 2.4% and 4% of
   speaking length. Modal averages the contact over a rectangular footprint.
   DWG approximates that width by smoothing the force. These are effective
   estimates on six pilot keys, without an 88-key calibration.

The brightness diagnostic uses the same two attack frames. It measures
the difference in dB between model and recording in the fraction of scored
spectral power above 2 kHz (upper limit 12 kHz). Positive means brighter.
The diagnostic includes radiation and is independent of total gain.
The held-out partial decay measurements use the [previous protocol](identification.md).

## Held-out results

Lower is better. Brightness MAE is the mean absolute high-band fraction
error in dB. Training attack uses the three observed strikes. The remaining
columns evaluate withheld strikes.

| Stage | Training attack | Attack | Sustain | Overall | Brightness MAE |
| --- | ---: | ---: | ---: | ---: | ---: |
| Joint | 0.56196 | 0.57256 | 0.38348 | 0.40023 | 7.26 |
| Coupled | 0.56140 | 0.57186 | 0.38283 | 0.39951 | 7.43 |
| Felt | 0.55551 | 0.56590 | 0.38394 | 0.40002 | 6.81 |
| Geometry | 0.55034 | 0.56167 | 0.39341 | 0.40851 | 6.82 |

| Withheld velocity | Joint attack | Coupled | Felt | Geometry |
| ---: | ---: | ---: | ---: | ---: |
| 32 | 0.60464 | 0.60135 | 0.60011 | 0.61183 |
| 56 | 0.55393 | 0.55335 | 0.54989 | 0.54292 |
| 80 | 0.55399 | 0.55426 | 0.54399 | 0.53588 |
| 127 | 0.57767 | 0.57849 | 0.56962 | 0.55605 |

Coupled oversampling alone reduced attack error by 0.12%. The felt stage
improved 18 of 22 changed attacks versus coupled, leaving 26 unchanged.
The fitter selected full added relaxation on 11 of 24 key/velocity folds
and zero on the others. Intermediate strengths never won. Versus joint,
the felt stage improved 38 of 48 attacks and 30 of 48 overall scores.
The average overall score changed by less than 0.1%.

## Geometry estimates and brightness

Mass and width ranges span four fits per note, each trained on a different
subset of velocities. The brightness columns show signed mean errors in dB.

| Key | Mass g | Width % | Joint brightness | Felt brightness | Geometry brightness |
| --- | ---: | ---: | ---: | ---: | ---: |
| A1 | 7.59–12.64 | 0 | −0.72 | −0.92 | −0.34 |
| E♭2 | 7.20–9.59 | 0 | +16.25 | +15.99 | +16.46 |
| E2 | 9.51–11.89 | 0–0.8 | +1.32 | +2.80 | +2.37 |
| C4 | 6.00 | 0.8–4 | −2.83 | −0.29 | +0.54 |
| B♭4 | 7.33 | 4 | −7.67 | −4.85 | −4.43 |
| E6 | 6.27–7.83 | 0 | +4.84 | +4.63 | +5.32 |

The original mass won 12 times, the lighter mass eight times and the heavier
mass four times. Width reached zero 15 times and the upper bound five times.
These boundary choices and variation across folds limit physical interpretation.
The sign of the brightness error changes across registers, including adjacent
bass keys. A uniform reduction of high-frequency excitation would darken
notes that already lack upper partials.

For C4 at velocity 80, geometry reduced attack error from 0.47521 to 0.42643
in Modal and from 0.48399 to 0.42556 in DWG. Overall error increased from
0.20818 to 0.22804 and from 0.21277 to 0.22357, respectively. Across all
C4 velocities, overall error went from 0.28854 to 0.33333. Excluding C4 as
a sensitivity check leaves a much smaller regression (0.42257 to 0.42355).

Treat fully coupled oversampling as an offline reference and retain the
felt model for research. The attack-only mass and width estimates do not
justify replacing the joint fit. Repeated strikes, measured hammer speeds,
energy balance and independent listening validation remain open.
