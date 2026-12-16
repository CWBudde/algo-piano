# PianoLab strike datasets

```sh
pianolab dataset list
pianolab dataset inspect rhodes
pianolab dataset fetch rhodes
pianolab dataset prepare rhodes
pianolab dataset prepare ./my-instrument.json
```

Only `fetch` contacts the network. It retrieves the selected files from GitHub
and verifies their SHA-256 hashes against [the original recordings](checksums.json).
Repeated fetches reuse intact files. Use `inspect` to see the file order and
attribution without downloading anything. The bundled paths are relative to
the upstream sample folder. `fetch` prints a JSON manifest with cached local
paths. `prepare` prints one with paths to 48 kHz mono PCM16 WAVs.

## Selections

| Name | Recorded MIDI keys | Velocity anchors |
|---|---|---|
| rhodes | 45, 55, 65 | 24, 60, 84, 103.5, 119.5 |
| rhodes-prelude | 29, 35, 40, 45, 50, 55, 59, 62, 65, 71, 76, 81 | 24, 84, 119.5 |
| vibraphone-hard and vibraphone-soft | 57, 67, 81 | 32, 96 |
| glockenspiel | 79, 91, 96 | 32, 80, 127 |
| tubular-bells | 60, 67, 72 | 32, 96 |

The [jRhodes3d](https://github.com/sfzinstruments/jlearman.jRhodes3d)
recordings are Jeff Learman's mono samples under CC BY 4.0. The Prelude
selection uses three layers across all twelve roots, substituting available
recordings at high pitches. It uses a common 30 Hz search floor and 0.4 s
release for new fits. The [original listening bank](../../../scripts/struck-study/README.md)
had key-specific release times and mixed search floors.

The [VCSL](https://github.com/sgossner/VCSL/tree/c1ea7bcc3c7309650ab0da9d15c9cd1fbc4a4c7e)
selections are CC0. Vibraphone and glockenspiel use measured roots one octave
above their filename labels. Tubular Bells 2 follows the filename labels.

## Local manifests

```json
{
  "name": "My instrument",
  "credit": "Recording credits and reuse terms",
  "notes": [48, 60],
  "velocities": [32, 96],
  "files": [
    ["audio/C3-soft.wav", "audio/C3-loud.wav"],
    ["audio/C4-soft.wav", "audio/C4-loud.wav"]
  ],
  "release": 0.4,
  "min_hz": 30,
  "bark": 0
}
```

Use one row per ascending MIDI key (21–108), with one local file per
ascending velocity (1–127). Relative paths start at the manifest directory.
Choose shared velocity anchors across the rows. The last three fields are
optional. Defaults are 0.4 s release, the solver's standard frequency floor
and no bark.

## Cache

Recordings live under `$XDG_CACHE_HOME/pianolab` or `~/.cache/pianolab` on
Linux. The input digest, decoder choice and preparation version identify each
prepared strike. Updating one file preserves the other cached WAVs. Changing
fit parameters does not require decoding again.

Go handles WAV input and resampling. Other formats including FLAC need FFmpeg.
Preparation keeps 1 ms before the first crossing of 2% peak amplitude and
scales the peak to 32000 PCM units. The historical Python study used FFmpeg
for all inputs, so resampled WAVs may differ slightly. Solver duration and
RMS normalization are separate from recording preparation.
