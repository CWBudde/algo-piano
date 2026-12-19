# Offline C4 contact convergence

The [hammer A/B](hammer-ab.md) demonstrated a change in attack color
before radiation. This test separates string feedback from the effect of
a shorter integration step. All four cases keep the fitted contact scale
1.5834619 and the same attack noise, note timing, and dry and full paths
used for that comparison.

```sh
go run -tags "asm offline" ./cmd/studies c4 contact --out out/contact-reference
go test -tags "asm offline" ./piano ./internal/hammerstudy ./internal/study/c4/contact -run 'Test(Contact|WindowsAndSustain|InitialPartialPower)'
```

`convergence.json` contains raw impulse, contact duration, initial
partial powers, rise, decay and measured wall time per second of audio.
Each velocity directory includes `onset.json`, raw stereo float WAVs
and copies matched on 100–500 ms sustain within the velocity. For
example, compare `v118/dry-v118-0x-listen.wav` with
`v118/dry-v118-4x-listen.wav`, then repeat with `full` and velocities
32 and 76. The velocity 118 production dry and full WAVs matched the
corresponding 4.10 files byte for byte.

## Contact model

- **0×** observes production `Hammer.Step(0)`. **1×** introduces
  displacement feedback at the audio rate. **2×** and **4×** refine
  that same coupled update. Regular builds retain the original step.
- For each audio sample, read the incoming amplitude at the hammer
  injection slot of each waveguide and hold the average over the local
  substeps. The single delay line has no calibrated mechanical impedance.
  Interpret that amplitude as normalized velocity and divide the load
  equally among the N unison strings. For incoming mean u and contact
  force F the local velocity estimate is (u + 0.2 F) / N. This is a
  modeling assumption in the engine's units. The existing hammer
  stiffness, damping law and integration scheme are unchanged.
- At each substep, evaluate indentation against the accumulated local
  string displacement, integrate displacement over the substep and
  accumulate force times the substep duration. Inject 0.2 times the
  audio-frame mean force once into each guide. After separation, the
  rest of that frame has zero contact force. The attack noise and DWG
  continue to advance at 48 kHz. The nominal duration caps keep their
  original audio-rate rounding.

## Results

All cases reached their duration cap. For the same velocity both paths
gave the same impulse. The last column gives the maximum absolute
change in initial harmonic power across both paths from 2× to 4×.
Each of the first eight nominal C4 harmonics was measured by projecting
the mono signal over 0–20 ms through a Hann window with coherent gain
correction. Values measure initial energy per unit time in a fixed
window. The short window limits frequency resolution.

| Velocity | Contact ms | 0× force·s | 1× force·s | 2× force·s | 4× force·s | Max change dB |
| ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 32 | 5.1042 | 0.0120419 | 0.0097236 | 0.0097367 | 0.0097432 | 0.0072 |
| 76 | 3.4583 | 0.0228698 | 0.0168297 | 0.0168518 | 0.0168629 | 0.0070 |
| 118 | 1.8958 | 0.0158570 | 0.0120223 | 0.0120648 | 0.0120860 | 0.0123 |

The maximum harmonic change from 1× to 2× was 0.0250 dB. Halving
the step again reduced this by about half. The largest impulse change
from 2× to 4× was 0.18%. Most of the difference from production comes
from introducing feedback. The measured render factor across these
single runs ranged from 0.080 to 0.156 dry and 0.115 to 0.398 full,
excluding setup, analysis and file writes. Concurrent CPU activity
limits timing comparisons.

The first two columns below give changes from production to 4× in RMS
relative to sustain. The next two give changes in treble fraction above
3 kHz. The last two use the analysis package's rise and decay metrics
on each render against itself to avoid relative alignment shifts.

| Path | 0–5 ms dB | 5–20 ms dB | Treble 0–5 ms dB | Treble 5–20 ms dB | Rise ms, 0× → 4× | Decay dB/s, 0× → 4× |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Dry 32 | +0.90 | −0.02 | +0.66 | −0.76 | 36.77 → 33.11 | −9.00 → −9.13 |
| Full 32 | +1.34 | +0.42 | +0.61 | −0.91 | 22.21 → 22.31 | −7.99 → −8.13 |
| Dry 76 | −0.25 | +0.04 | +1.09 | −0.67 | 36.34 → 36.36 | −8.35 → −8.34 |
| Full 76 | +0.12 | +0.40 | +0.93 | −0.86 | 25.09 → 25.10 | −7.66 → −7.66 |
| Dry 118 | −0.42 | −0.19 | −0.82 | −0.93 | 19.71 → 20.39 | −8.93 → −8.79 |
| Full 118 | −0.34 | −0.04 | −1.01 | −1.17 | 21.72 → 21.74 | −7.70 → −7.64 |

The coupled update converges numerically but lowers the hard strike's
treble fraction in both intervals. Soft dry rise shortens by 3.66 ms.
Keep this experiment offline. In sustain-matched mono previews of the dry
and full attacks at all three velocities, the 0–5 ms clicks and 5–20 ms
fragments gave no consistent preference for 4×. The longer hard-strike
excerpts also gave no clear preference between 2× and 4×. The preview
rate was 24 kHz. This informal check cannot establish perceptual parity.
