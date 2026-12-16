# PianoLab

Build with `just pianolab` or `go build -o out/pianolab ./cmd/pianolab`.
The executable embeds the full-keyboard score, four measured banks and the
native piano banks. It runs from any directory. Paths are relative to the
working directory. Use `out/pianolab --help` or append `--help` to a command.

## Play a fitted instrument

```sh
out/pianolab render midi rhodes web/prelude.mid --out out/performance.mp3
out/pianolab render note rhodes --note A3 --velocity 100 --out out/a3.wav
out/pianolab render demo vibraphone-hard --out out/vibes.mp3
out/pianolab render demo steinway --model modal --dynamics measured
out/pianolab render demo steinway --model modal --dynamics balanced
out/pianolab render demo steinway --model dwg --out out/steinway-dwg.flac
out/pianolab render demo meta-upright --model compact --normalize=false --out out/meta.wav
```

| Sounds | Model |
|---|---|
| `rhodes`, `glockenspiel`, `vibraphone-hard`, `vibraphone-soft`, measured `.json.gz` file | Measured Modal |
| `steinway`, `salamander`, `yamaha-c3`, `kawai-grand`, `meta-upright` | `modal` (default), `dwg`, `compact` |

Acoustic piano renders default to `--dynamics balanced` on all three engines.
Use `normalized` or `measured` to select a different curve.
This changes the [response to each strike](../../web/README.md#dynamics).
The separate `--normalize` flag adjusts the gain of the finished recording.
The default output name includes `-balanced` so `--reuse` skips older renders.
Existing scripts can still use `--dynamics original` for the previous bank
calibration and unsuffixed filenames.

A note is a dry held strike for six seconds by default. Change its length with
`--duration`. Pitches accept MIDI 21–108 or A0–C8 (middle C is C4).
The demo is the 40-second Prelude in C-sharp minor excerpt, including all 302
attacks and sustain pedal events. Its default stereo room and constant loudness
gain can be disabled independently with `--room=false` and `--normalize=false`.
Normalization targets −17.6 LUFS with a −1.5 dBTP pre-encoding ceiling. Loud
attacks can limit the gain. Unnormalized exports fail if the sample peak exceeds
full scale. The [study notes](../../scripts/struck-study/README.md) document
recording credits, velocity mapping and transposition outside sampled ranges.

For MIDI input, pass the file before flags. Standard format 0 and 1 files
use PPQ timing with tempo changes and CC64 sustain. Channels share a keyboard.
Pitch bend and instrument changes are ignored. Overlapping held strikes on
the same key, notes outside A0–C8 and SMPTE timing are unsupported. Files are
limited to 16 MiB, 200,000 messages and five minutes plus a two-second tail.

Outputs default to `out/`. Explicit filenames must be unused. `just prelude rhodes`
preserves the original shortcut's `--reuse` behavior, returning an existing
default file without checking its age or settings. Use a fresh output name
when comparing changes.

WAV input, 48 kHz float stereo WAV output and loudness normalization work in Go.
PianoLab uses algo-dsp for integrated loudness and 4× true-peak measurement.
Peak estimates can differ slightly from FFmpeg, especially at abrupt clip
boundaries. MP3 and FLAC reports measure the decoded output, so encoding can
shift the reported peak above the pre-encoding ceiling.

Non-WAV input and MP3 or FLAC output need FFmpeg on PATH.
Compressed output uses its seekable `fd:` protocol and MP3 uses libmp3lame.
The main CLI needs neither Python nor a C compiler at runtime.

## Prepare recordings and reuse previous fits

```sh
out/pianolab dataset list
out/pianolab dataset inspect rhodes
out/pianolab dataset fetch rhodes
out/pianolab dataset prepare rhodes
out/pianolab fit rhodes --modes 144 --jobs 3 --out out/my-rhodes.json.gz
out/pianolab render demo out/my-rhodes.json.gz --out out/my-rhodes.mp3
```

The `rhodes` dataset uses three pitches with five dynamics for the strike study.
The built-in playback bank called `rhodes` uses twelve pitches with three
dynamics for the Prelude. To fit those twelve pitches, fetch and fit
`rhodes-prelude`. The [dataset guide](../../internal/lab/dataset/README.md)
lists the six selections, checksums and local JSON manifest format.
Use a manifest path in place of the dataset name for local recordings.
Only `dataset fetch` downloads audio. Fitting automatically prepares inputs.

The default location on Linux is `~/.cache/pianolab`. Preparation uses source
checksums. Modal fitting caches each pitch by its ordered audio samples,
solver settings and solver version. If you change one recording, only that
pitch needs refitting. Bark, release, velocity anchors and credit changes
reuse the poles. Use a fresh output filename to assemble a new bank. The
default is one worker. Increase `--jobs` to fit pitches in parallel.

## Fit a measured Modal bank

Supply isolated strikes, ordered by ascending pitch and then softest to
loudest at each pitch. Put all flags before the recordings.

```sh
out/pianolab fit "Two bars" --notes A3,G4 --velocities 32,96 \
  --modes 144 --passes 12 --out out/bars.json.gz \
  a3-soft.wav a3-loud.wav g4-soft.wav g4-loud.wav

out/pianolab render demo out/bars.json.gz --out out/bars.mp3
out/pianolab evaluate out/bars.json.gz --note A3 --velocity 64 a3-held-out.wav
```

The same velocity anchors apply to every root. A single recording defaults to
C4 at velocity 80. For each pitch the solver jointly estimates the frequencies
and decay rates across strikes, with independent complex excitations.
The nearest recorded root supplies intermediate pitches across A0–C8.
Specify `--release` in seconds (default 0.4), `--credit` for attribution and
`--bark` from 0 to 1 for the Rhodes upper-partial curve (default off).
For low bass, `--min-hz 30` lowers the default 75 Hz search / 70 Hz refinement
floors. The fit window defaults to six seconds, truncating or padding as needed.

Both fit and evaluate convert to 48 kHz mono. By default they keep 1 ms
before the first 2%-of-peak crossing and scale to the study PCM range.
Use `--prepared` for recordings that already have their onset aligned and
levels prepared. WAV resampling uses the project's Go resampler. Use prepared
48 kHz files for exact comparisons with historical FFmpeg-based preparations.

## Interpret an evaluation

Evaluation compares a measured strike to one recording at the given key and
velocity. It can interpolate between fitted anchors, including fractional
velocities. To measure prediction, exclude the reference from fitting.
The dry comparison matches the first 200 ms RMS and reports JSON using the
[original study windows](../../scripts/struck-study/README.md#method).

| Field | Error |
|---|---|
| `spectral_pct` | Relative magnitude spectrum error over up to six seconds |
| `attack_db` | First 50 ms RMS level |
| `tail_db`, `late_db` | RMS level at 3.5–6 and 6–10 seconds |
| `upper_db` | Share of first 100 ms energy at or above 1 kHz |

Lower is better. A tail field is null if less than 500 ms is available
or the reference window falls below −60 dB. The evaluation window stays
fixed when changing the fit duration.

## Compare fitted instruments and listen

```sh
out/pianolab sweep rhodes --modes 16,32,64,144 --jobs 3 --out out/levels
out/pianolab evaluate rhodes --holdout velocity --jobs 3 --out out/held
out/pianolab compare rhodes --baseline rhodes --candidate out/my-rhodes.json.gz --out out/pair
out/pianolab report out/pair
out/pianolab listen out/pair
```

Each batch writes `index.html`, matched WAV clips, `measurements.csv` and
`summary.txt` in a new directory. Without `--out` the directory is
`out/lab/NAME`, also accessible as `pianolab report NAME` and
`pianolab listen NAME`. Use a new directory for a different experiment.
The HTML opens directly. `listen` starts a loopback server and opens the
browser. `serve DIR` prints the URL without opening it. Stop with Ctrl+C.
Use `--port` to select a fixed port.

Sweep defaults to 16, 32, 64 and 144 modes and scores the fitting recordings.
Add `--holdout velocity` to exclude alternating interior layers from each fit
and score those layers only. This requires at least three velocities and
always retains both endpoints. For five layers, train on 1, 3 and 5, test on
2 and 4. The `evaluate` holdout shortcut defaults to 144 modes. In contrast,
`compare` loads existing models, does no fitting and scores all the references.
Use `--baseline original` to compare just the candidate with the recordings.

Both single-strike evaluation and comparison accept measured banks, acoustic
piano IDs such as `steinway:dwg` or `steinway:compact`, fitted Compact
`.voice.json` files and `preset:path/to/preset.json`. Piano velocities round
to MIDI integers. An individual Compact voice represents one dynamic and is
padded with silence if it ends before the reference. The report's matched
levels measure timbre and relative decay, not absolute loudness.

## Compact, DWG and diagnostics

```sh
out/pianolab fit compact --ref reference/c4.wav --out out/compact/c4
out/pianolab fit dwg --reference reference/c4.wav --output-preset out/dwg/c4.json --max-evals 20
out/pianolab evaluate out/compact/c4.voice.json --note C4 reference/c4.wav
out/pianolab evaluate preset:out/dwg/c4.json --note C4 --velocity 118 reference/c4.wav
out/pianolab diagnose string-fit --reference reference/c4.wav
out/pianolab diagnose --help
```

Run these examples from the repository root for the reference and base
preset. [Compact and DWG](../../internal/lab/fit/README.md) use the existing
per-strike Compact fitter and DWG preset optimizer. Packaging a whole native
Compact bank and the historical full-range DWG solver remain separate.
The [diagnostic commands](../../internal/lab/diagnostic/README.md) share
code with the old executables and keep the distance gate's exit code 2.
