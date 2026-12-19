# C4 recording bandwidth experiment

**Retain the shipped renderer, preset and thresholds.** Simulating a 44.1 kHz
recording improves the C4 comparison but worsens both distance and spectral
RMSE on all eight held-out 48 kHz recordings. The 4.9 targets of less than
0.25 and 10 dB remain open.

## Reproduction

Prepare the 3.5 s [Salamander excerpts](multinote-validation.md) by
Alexander Holm (CC BY 3.0). Run the following from the repository root,
using the same `samples` directory as in that recipe.

```bash
mkdir -p out/c4-bandwidth
go run ./cmd/studies c4 bandwidth -samples "$samples" > out/c4-bandwidth/report.json
```

The report contains every trial, two replays per exported preset and eight
held-out comparisons. The command writes `control.json` and `candidate.json`
in the output directory using the production preset writer. The candidate
requires the offline capture step in this command. Loading its preset alone
in the production engine reproduces only the excitation settings.

## Hypothesis and controls

The [gate attribution](c4-attribution.md) found the largest phase-band
error during sustain above 22.05 kHz. The C4 recording was made at
44.1 kHz, so the simulated capture converts the same 48 kHz mono output
to 44.1 kHz and back through the same best-quality resampler used for the
reference. It keeps the original frame count, including filter delay, and
leaves alignment to the gate. This single change happens after rendering
and auto-stop. The same 48 kHz scoring code sees all bins on both paths.

The fixed comparison must improve both the targeted contribution and the
full spectral RMSE before fitting. The capture rate comes from the source
file. Only the two existing broadband attack noise parameters vary in the
fit. Both arms use the starting point plus eight draws from each of
`rand/v2.NewPCG(1, 0)` and `rand/v2.NewPCG(7, 0)`. Each draw sets level
to 0.5 times a uniform float32 and color to −12 times the next. This gives
17 paired evaluations per arm, with resonance enabled throughout.
Each fit minimizes legacy-v1 score with at least 1% headroom on every
tracked gate limit. That extra selection margin applies to this experiment
alone. The small search tests the recording hypothesis, with no claim
that either fit reached an optimum.

## C4 results

| Comparison | Score | Spectral RMSE (dB) | Sustain ≥22.05 kHz contribution (dB) | Time RMSE | Envelope RMSE (dB) | Decay error (dB/s) |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Fixed control (shipped) | 0.483714 | 28.2549 | 15.2398 | 0.094978 | 9.50285 | 2.13385 |
| Fixed capture | 0.437265 | 23.6872 | 3.2935 | 0.094993 | 9.40835 | 2.13299 |
| Replayed fitted control | 0.483661 | 28.2443 | 15.2067 | 0.095013 | 9.50286 | 2.13660 |
| Replayed fitted capture | 0.436840 | 23.6522 | 3.2704 | 0.094943 | 9.40838 | 2.12908 |
| Unchanged maxima | 0.5224 | 30.5152 | — | 0.1025 | 10.263 | 2.3045 |

The fitted control selected level 0.07740143 and color −9.751382.
The fitted capture selected level 0.4904816 and color −3.6156921.
Both exported presets produced identical results on two independent
reloads with resonance enabled. The smallest fractional margin was 7.29%
for control and 7.37% for capture. The fixed capture already accounts for
4.57 dB of improvement. Re-fitting buys only 0.035 dB more.

## Held-out pitches and velocities

The eight 48 kHz excerpts were excluded from the C4 fit. Each comparison
uses 3.5 s of held audio. The capture path still converts through 44.1 kHz
so the experiment checks whether that mechanism generalizes unchanged.

| Pitch | Velocity | Shipped score | Fitted control | Fitted capture | Shipped spectral dB | Fitted control dB | Fitted capture dB |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| C2 | 100 | 0.433866 | 0.433591 | 0.480582 | 17.644 | 17.615 | 22.323 |
| C2 | 108 | 0.437348 | 0.437045 | 0.481974 | 17.958 | 17.927 | 22.420 |
| C3 | 100 | 0.400254 | 0.399660 | 0.425945 | 23.353 | 23.294 | 26.115 |
| C3 | 108 | 0.405148 | 0.404512 | 0.431409 | 23.415 | 23.355 | 26.038 |
| C5 | 100 | 0.726391 | 0.726049 | 0.757418 | 25.250 | 25.192 | 28.196 |
| C5 | 108 | 0.713259 | 0.712911 | 0.739314 | 26.029 | 25.973 | 28.458 |
| A5 | 100 | 0.795171 | 0.794721 | 0.839426 | 22.890 | 22.843 | 27.320 |
| A5 | 108 | 0.802464 | 0.801888 | 0.842596 | 23.668 | 23.613 | 27.680 |
| Mean | | 0.589238 | 0.588797 | 0.624833 | 22.526 | 22.476 | 26.069 |

The regression rules out adopting this fixed capture path for general
rendering. These recordings also differ in instrument, room and strike,
so this comparison alone cannot isolate sample rate as the sole cause.
