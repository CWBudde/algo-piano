# Single-note diagnostics

Run from the repository root with the fitted preset files and WAV reference
available.

| Tool | Alias | Output |
| --- | --- | --- |
| `piano-distance` | `distance` | Weighted optimizer metrics and optional regression gate |
| `spectral-compare` | `spectral` | Error by time window and frequency band |
| `piano-string-fit` | `string-fit` | JSON with initial decay and dispersion settings for one note |
| `c4-attribution` | `c4` | JSON comparing dry and full C4 radiation paths |
| `body-ir-audit` | `body-ir` | Table or JSON separating a body response's level from its coloration |

```sh
pianolab diagnose distance --reference reference/c4.wav --preset assets/presets/default.json --json
pianolab diagnose spectral --preset assets/presets/default.json
pianolab diagnose string-fit --reference reference/c4.wav --note 60 --string-model modal
pianolab diagnose c4 assets/presets/fitted-c4-mayfly.json
```

Use `pianolab diagnose <tool> --help` for the original flags. Some defaults
point to historical study outputs. Pass an explicit preset as above when
those files are unavailable.

Distance accepts `--candidate` for an existing WAV. For a rendered comparison,
`--write-candidate` saves stereo PCM16 to a new file. Add `--overwrite` to
replace an existing one. With `--thresholds`, a passing gate appends text
even when `--json` is set. A breach writes diagnostics to stderr and
`pianolab` exits with status 2.
