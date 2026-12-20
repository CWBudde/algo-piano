# Meta Upright velocity prediction pilot

## Running the reports

Use the shared Go study command from the repository root. These examples
check archived results without source recordings.

```sh
go run ./cmd/studies prediction dense
go run ./cmd/studies prediction fit-gap
go run ./cmd/studies prediction d7-level
go run ./cmd/studies prediction treble-body
go test ./internal/study/prediction/...
```

Run `go run ./cmd/studies` to list all study steps. The
[experiment index](../../../docs/experiments/README.md) links to the
inputs and commands for each replay. The prediction renderer remains
available through `go run ./internal/study/prediction`.

## Frozen evaluation protocol

Use the original CC0 Meta Piano v1.0.0 WAVs via the [global recording
preparation](../globalfit/study.go). Use its unmodified raw.npy before layer
substitutions or normalization. The run pins SHA-256
`b89792afa2915a09c4d9ab1d059ed905bd1e3037fd0aed370320a70a3547255d`.
This captures the exact input to all arms. The data are mono 48 kHz, two seconds
per strike with up to 8 ms before the detected onset and a common recording gain.

- Panel MIDI 33, 39, 40, 60, 70, 88 spans bass, the 39/40 transition, C4,
  the upper transition and treble. Reserve 36, 59, 69 and 86 for later validation.
  Exclude C7 and above from the pilot due to noisy soft takes. No replacement
  layers, resampled neighbors or repeat takes. There is one take per cell.
- Assign ordered source layers 1–4 to 32, 56, 80 and 127 as in the earlier Meta
  study. These are assumptions. Withhold each in turn. No target samples enter
  fitting, gain estimation, alignment or correction. No shipped bank or cross-fold
  parameter reuse. Measure interpolation (56, 80) separately from prediction
  outside the training grid (32, 127). Measured models use the nearest timbre
  at either extreme. Physical models receive the requested velocity directly.
- Compare fresh fitted Modal and DWG baselines with coupled physical Modal and
  DWG and physical Modal with a small correction. All use identical training
  takes. Baselines are study refits, not reproductions of the full bank search.
  Use deterministic fixed solver budgets. No sweep or model selection on this panel.
- Correct only the physical Modal output with six train-only spectral gains,
  one per band below 250, 500, 1000, 2000, 4000 Hz and above. Take the median
  log power ratio across the three training pairs after matching first-200-ms
  RMS, limit to ±6 dB, interpolate linearly in dB between band centers and filter
  offline with zero phase. No velocity-specific coefficients.
- Measure absolute first-200-ms RMS error in dB using one common training-only
  regression of dB on log velocity for all arms. This isolates loudness prediction
  from timbre. It does not evaluate native hammer loudness.
- Follow the [global study metric](../globalfit/evaluate.go) for timbre. Normalize
  each strike once by its first 200 ms RMS for scoring. Compare the first second
  in 4096-sample Hann frames with 2048 hop below 12 kHz. Average relative L2
  magnitude errors across frames. Also report the first two frames (attack)
  and frames starting at or after 200 ms (sustain). Lower is better. Report
  each key and velocity, then arithmetic means by split and median level error.
- This is an exploratory benchmark. No promotion or audible quality claim.
  A future decision requires repeatability bounds, independent keys and listening.

## Reproduce

From the repository root, set META to the directory containing the original WAVs.
The study writes only numeric results and timings. Use a fresh output directory.

```sh
work=$(mktemp -d "$HOME/.cache/piano-prediction.XXXXXXXX")
go run ./cmd/studies global recordings "$META" "$work/raw.npy"
go test ./internal/study/prediction/...
GOMAXPROCS=3 go run ./internal/study/prediction "$work/raw.npy" > "$work/run.csv" 2> "$work/run.log"
```

The input hash is strict. Different FFmpeg versions can produce different PCM.
Inspect any discrepancy before treating results as comparable.

| Arm | Per-key training budget for each fold |
| --- | --- |
| [Fitted Modal](fittedmodal/fit.go) | 144 poles with shared frequencies and losses and three complex weights each (1,152 values), two final refinement sweeps, correlation alignment within half a period. Dry modal output with a 16 ms rise. |
| [Fitted DWG](fitteddwg/fit.go) | Three estimated string properties and 216 force coefficients. Fixed unison offsets. Twelve spatial orders, 216 basis renders of 512 ms and 12 phase projection updates per strike through the study engine. No CMA polish or extra bass orders. |
| [Physical Modal and DWG](physical/README.md) | Six shared parameters. Two-way contact with the same nonlinear force law. Fit pitch, stretch and decay, then evaluate 16 joint hammer configurations. |
| [Corrected Modal](score.go) | Same physical Modal prediction with six additional gains shared across velocities. The correction column gives RMS of the change divided by original RMS, before score normalization. |

All models receive the same mono recordings. The physical solvers expose different
dry bridge proxies, while the measured models can absorb the recorded body and room.
The results measure end-to-end predictions. They cannot isolate the effect of the
choice of string solver. The log measures fitting and rendering together, including
the three Modal training outputs in the physical pair. It is not a playback benchmark.

See the [physical follow-up](followup.md) for unison, radiation and hammer tests,
then the [shared soundboard experiment](shared.md) for coupling and the listening comparison.

## Pilot results

[Per-strike CSV](results.csv) contains all 120 measurements. Values below are
mean relative spectral errors. Zero is exact and errors can exceed one. The
interior column covers 12 strikes and each extreme covers six. Attack and
sustain use all 24 strikes.

| Model | Soft | Interior | Hard | All | Attack | Sustain |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Fitted Modal | 0.1647 | 0.0879 | 0.1376 | 0.1195 | 0.1376 | 0.1207 |
| Fitted DWG | 0.6402 | 0.6632 | 0.7142 | 0.6702 | 0.4465 | 0.7649 |
| Physical Modal | 0.4978 | 0.4889 | 0.4966 | 0.4931 | 0.6230 | 0.4854 |
| Physical DWG | 0.4956 | 0.4873 | 0.5005 | 0.4927 | 0.6225 | 0.4848 |
| Corrected physical Modal | 0.4771 | 0.4571 | 0.4682 | 0.4649 | 0.6106 | 0.4556 |

| MIDI | Fitted Modal | Fitted DWG | Physical Modal | Physical DWG | Corrected |
| ---: | ---: | ---: | ---: | ---: | ---: |
| 33 | 0.1122 | 0.3340 | 0.7178 | 0.7092 | 0.6715 |
| 39 | 0.0876 | 0.4549 | 0.4612 | 0.4699 | 0.3947 |
| 40 | 0.1585 | 0.9147 | 0.6840 | 0.6774 | 0.6764 |
| 60 | 0.1615 | 1.0210 | 0.2822 | 0.2900 | 0.2815 |
| 70 | 0.0682 | 0.2957 | 0.2690 | 0.2625 | 0.2220 |
| 88 | 0.1293 | 1.0009 | 0.5441 | 0.5471 | 0.5432 |

Fitted Modal wins 23/24 overall. Physical Modal wins C4 at 32 on sustain
despite a much worse attack. The physical solvers have similar mean errors.
Both struggle at onset. Correction helps 19/24 strikes, reducing mean error by
5.7% relative, with a mean change of 13.38% of the original waveform RMS.
The reduced DWG fit has severe sustain errors, particularly C4 at velocity 56
(1.6200). Do not attribute this to the production DWG or the solver alone.

The common level predictor has median absolute errors of 1.64 dB inside the grid,
4.42 dB at the soft edge and 2.69 dB at the hard edge (2.24 dB overall).
Median elapsed time per fold on the study machine was 2.73 s for fitted Modal,
1.17 s for fitted DWG and 0.18 s for the physical pair together. The timings
exclude scoring and the six-band correction. No listening comparison was run.
