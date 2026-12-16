# Compact and DWG fitting with pianolab

Both commands run inside pianolab. Use the repository root for the sample
commands so the default preset and reference paths resolve. Use
`pianolab fit compact --help` or `pianolab fit dwg --help` to see the full
set of flags. These two workflows take WAV paths via flags.

## Compact

```sh
pianolab fit compact --ref reference/c4.wav --note 60 --out out/compact/c4
pianolab fit compact --ref reference/c4.wav --load out/compact/c4.voice.json
```

The first command estimates a single strike's harmonic trajectories and diffuse
bands. The output prefix gives a voice (`.voice.json`), a peak-scaled listening
example (`.wav`) and a metrics report (`.json`). Omitting `--out` prints only
the CSV summary. To test transfer to a different pitch, pass `--train` and
`--source-note` for the training strike, then `--ref` and `--note` for the
evaluation strike. Use 44.1 or 48 kHz WAVs at least 250 ms long.

This is the per-strike solver from [piano-study](../../../cmd/piano-study).
The [native Compact bank](../../../compact/README.md) additionally uses
per-key mapping, layer calibration and packaging. A single fitted voice
can be replayed via `--load`.

## DWG

```sh
pianolab fit dwg --reference reference/c4.wav --note 60 \
  --preset assets/presets/default.json --output-preset out/dwg/c4.json \
  --search random --max-evals 20
```

This short example exercises the [piano-fit](../../../cmd/piano-fit)
preset optimizer. For longer fits, choose the evaluation count and
`--time-budget` together. The optimizer stops when either budget runs out.
The base preset must select DWG or inherit the engine's DWG default.
Use `--notes 48,60 --reference-map 48=path/c3.wav,60=path/c4.wav` for
a shared multi-note objective.

By default the lab command writes `out/dwg.json` and
`out/dwg.json.report.json`. To resume an earlier search, supply the
previous report via `--resume-report` and a fresh `--output-preset`.
A failed constraint can still leave a preset and report for diagnosis.
The experimental [three-string bank solver](../../../scripts/steinway-physical/README.md)
uses a separate historical overlay workflow. This command produces a
preset for standard parameterized DWG playback.

## Output policy and tests

Lab commands check for existing output paths before fitting. Choose a new
prefix or filename for another run. The standalone `piano-study` and
`piano-fit` wrappers retain their historical overwrite behavior. The DWG
optimizer puts temporary work in the system temporary directory by default.

```sh
go test ./internal/lab/fit/...
```
