# Modal register fit

Run from the repository root with a modal preset and two independent
isolated takes per note. Paths are relative to the manifest. Set
`validation_velocity` when the two take velocities differ. It defaults
to the training velocity. Both takes must share a release time with
at least 100 ms of audio after key release, or both must use
`"hold_only": true` without `release_after` to hold the key throughout.

```json
[
  {"note": 48, "velocity": 108, "validation_velocity": 118, "hold_only": true, "train": "C3v14.wav", "validation": "C3v15.wav"},
  {"note": 60, "velocity": 108, "validation_velocity": 118, "hold_only": true, "train": "C4v14.wav", "validation": "C4v15.wav"}
]
```

```sh
go run -tags asm ./cmd/studies c4 modal-prior --preset assets/presets/modal-calibrated.json \
  --recordings reference/notes.json --output-preset out/modal-prior.json
```

The example shows the manifest format. The recordings are not bundled.
Use a preset without a `modal_prior` block as the baseline. Relative IR
paths in it are resolved from the preset directory.

The search adjusts the global gain exponent and both damping multipliers
at modal group construction. The bass covers notes below MIDI 48, the
middle covers 48 through 71 and the treble starts at 72. Within each
represented register, multiply the exponent by
`2^(gain_exponent_log2 + residual[note])` and both loss scales by
`2^(loss_log2 + residual[note])`. Register offsets are bounded to ±1
and the single note residual to ±0.25. Missing offsets are zero. With
N notes and R represented registers this fits 2R + N parameters against
3N independent exponent, held-loss and released-loss values. Include
at least two notes from the same register to obtain a reduction.

Three deterministic coordinate sweeps minimize mean `balanced-v2`
training score at 48 kHz. A separate comparison prints the held-out
score of each note for the baseline and the fitted prior. The command
writes the preset only if no held-out score increases. Byte-identical
takes are rejected. Only the recorded notes are validated.

## Six-note recording check

The recording set uses the first 3.5 seconds of the stereo Salamander
Grand Piano samples at 48 kHz. See [source and preparation](../../docs/multinote-validation.md).
The manifest follows the example above in this order.

| Sample | MIDI | Training | Held out |
| --- | ---: | --- | --- |
| C2 | 36 | C2v14.wav | C2v15.wav |
| A2 | 45 | A2v14.wav | A2v15.wav |
| C3 | 48 | C3v14.wav | C3v15.wav |
| C4 | 60 | C4v14.wav | C4v15.wav |
| C5 | 72 | C5v14.wav | C5v15.wav |
| A5 | 81 | A5v14.wav | A5v15.wav |

Every row uses velocity 108 for training, 118 for validation and
`hold_only` enabled. The fit searches 12 coordinates across three
registers and six notes. The comparison with 18 independent coordinates
counts both damping settings. These excerpts test held notes only and
provide no evidence about release quality.

The fitted [modal-prior.json](../../assets/presets/modal-prior.json) reduced
the held-out `balanced-v2` score on every note compared with
[modal-calibrated.json](../../assets/presets/modal-calibrated.json).
The v15 takes were scored once after the v14 search.

| MIDI | Baseline | Fitted |
| ---: | ---: | ---: |
| 36 | 0.87391214 | 0.77417822 |
| 45 | 0.70734550 | 0.66639017 |
| 48 | 0.69737364 | 0.67228752 |
| 60 | 0.62024762 | 0.61096650 |
| 72 | 0.61927958 | 0.59849336 |
| 81 | 0.49982972 | 0.49164460 |
| Mean | 0.66966470 | 0.63566006 |
