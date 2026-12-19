# C4 spectral error attribution

Run from the repository root with the archived [December replay](optimization-workflow.md#c4-pipeline-replay-december-2026).
The first two presets are the command defaults. The third reproduces the historical cross-check.

```bash
go run ./cmd/pianolab diagnose c4-attribution assets/presets/fitted-c4-mayfly.json \
  out/stages-20261212/constrained.json out/stages-20261212/stage3.json \
  > out/c4-attribution.json
```

The command renders MIDI 60 at velocity 118 and 48 kHz through the production
engine. It uses 128-frame callbacks, releases at the first block boundary
at or after 3.5 s, and stops after six blocks 90 dB below the running peak
within the gate's 2–30 s interval. The paired dry control keeps the full
render's duration and excitation, substitutes a unit impulse for the body
and mutes the room. The shipped fit already uses an identity body and
a legacy room mix. Constrained stage 3 uses its own body and room mix.

Each path uses the gate's own trim, whole-signal 0.1 RMS match, lag search
and common-length crop. The two paths can have slightly different lags.
The JSON captures the actual Hann FFT bins from the metric during scoring.
For each window and band, square the reference minus candidate dB differences,
sum them, multiply by that window's normalized phase weight, divide by **all
2,047 bins** and take the square root. Bands include their lower edge and
exclude their upper edge. DC and Nyquist are omitted throughout.
`contribution_db` values combine in quadrature. The command checks this
identity to 1e-8 dB. The signed mean difference in each cell uses the
candidate minus reference convention.

The time labels refer to the center of each 4,096-frame window on the
original candidate clock. Attack ends at 100 ms and post-release starts at
frame 168,064. The reference envelope still determines the gate weights.
There is one attack window, six sustain windows and one post-release window
on each of these renders. The last window falls at different times for
different presets because auto-stop responds to the tail.

## Measurements

All columns are contributions in dB except the final column, which is the
gate's full-spectrum RMSE. The time and frequency splits each reconstruct
the same final number independently.

| Preset and path | Attack | Sustain | Post-release | Below 22.05 kHz | At or above 22.05 kHz | Full |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Shipped full | 10.31 | 19.23 | 17.95 | 22.76 | 16.75 | 28.2549 |
| Shipped dry | 13.80 | 24.68 | 14.41 | 24.57 | 20.09 | 31.7383 |
| Constrained full | 8.42 | 18.83 | 11.57 | 19.69 | 13.09 | 23.6471 |
| Constrained dry | 12.51 | 23.16 | 7.44 | 18.88 | 19.80 | 27.3527 |

Unconstrained stage 3 reproduces the archived split of **17.5875** and
**13.6455** dB (22.2603 dB combined). The diagnostic leaves the full
measurement and gate unchanged.

| Full-path contribution in dB | 0–0.5 kHz | 0.5–2 | 2–6 | 6–12 | 12–18 | 18–22.05 | 22.05–24 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Shipped attack | 1.35 | 3.10 | 3.98 | 3.98 | 3.43 | 3.11 | 6.46 |
| Shipped sustain | 2.61 | 5.82 | 4.94 | 4.98 | 4.93 | 4.83 | 15.24 |
| Shipped post-release | 2.68 | 6.16 | 7.70 | 8.86 | 9.11 | 7.06 | 2.53 |
| Constrained attack | 1.84 | 3.11 | 4.19 | 3.00 | 2.36 | 1.89 | 4.71 |
| Constrained sustain | 2.39 | 6.96 | 7.18 | 6.53 | 6.58 | 4.98 | 11.75 |
| Constrained post-release | 0.87 | 4.32 | 4.81 | 5.47 | 5.64 | 4.28 | 3.33 |

**Sustain above 22.05 kHz** is the largest phase-band contribution on both
presets. The first sustain window peaks at 23,344 Hz in the shipped output
(−21.2 dB dry, −33.6 dB full) and 22,254 Hz in the constrained output
(−22.4 dB dry, −48.2 dB full). The reference peaks at the first bin above
the cutoff, 22,055 Hz (−54.9 and −53.1 dB in the two full-path alignments).
These are the strongest bins, with no assumption that they are harmonics.
The recording's original sample rate was 44.1 kHz. Test a single
[recording bandwidth model](c4-bandwidth.md) against this sustained excess
before treating it as an error in the strings.

**Post-release at 12–18 kHz** is the largest individual window-band term.
At 3.696 s the shipped mean deficit grows from 41.0 dB dry to 53.7 dB full.
At 3.5545 s the constrained deficit grows from 6.7 to 32.2 dB. Its strongest
bin stays near 12,879 Hz but falls from −47.3 to −72.7 dB, against a reference
peak around 14,941 Hz and −34.0 dB. Radiation amplifies the deficit. The dry
signal already lacks energy, especially later in the tail. Timing differs
too much to infer a better damper solely from this comparison.

**Partial checks** use the existing first-16 tracker in each exact window
around the C4 harmonic series. Levels are raw Hann FFT magnitudes in dB
after RMS matching. Weak or crowded peaks can include noise. The reported
values below are reference and candidate frequencies, followed by candidate
minus reference level.

| Second partial | Reference Hz | Full Hz | Full dB difference | Dry dB difference |
| --- | ---: | ---: | ---: | ---: |
| Shipped attack | 526.6 | 521.2 | −6.9 | +1.9 |
| Shipped 2.653 s | 523.8 | 521.7 | −50.2 | −41.7 |
| Shipped 3.696 s | 524.0 | 521.8 | −81.0 | −72.5 |
| Constrained attack | 527.6 | 527.8 | −8.1 | +3.0 |
| Constrained 2.552 s | 523.7 | 522.3 | −27.5 | −21.3 |
| Constrained 3.555 s | 524.0 | 522.1 | −50.2 | −47.9 |

The fundamental at 2.653 s is only 2.6 dB low in the shipped full path
(262.2 versus 261.4 Hz). The second partial has already fallen much faster
even in the dry path, indicating selective loss before radiation. An
overall gain adjustment cannot repair both levels. The short hammer
listening comparison addresses a separate question, since the first gate
window spans 85.3 ms.
