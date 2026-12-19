# Measured Modal study of struck instruments

[Measurements](measurements.csv) cover 42 strikes. The separate Rhodes prediction test
uses six of the same recordings as unseen targets. The [Go modal solver](../../internal/lab/fit/modal) implements the
[Steinway pursuit and refinement](../steinway-physical/modal/main.go.in).
No piano playback code, preset, web build or piano processing cost changes.

## Render the full-keyboard Prelude

Run `just prelude` from the repository root. It uses the bundled Rhodes bank
and prints the MP3 path. An existing default output is reused without checking
for changes. To request a fresh render, supply an unused filename.
Explicit output paths are never overwritten.

```sh
just prelude glockenspiel
just prelude vibraphone-hard
just prelude vibraphone-soft
just prelude rhodes out/rhodes-listening.mp3
just prelude path/to/instrument.json.gz out/instrument-listening.mp3
```

The shortcut builds [PianoLab](../../cmd/pianolab/README.md) with Go.
The MP3 export needs FFmpeg with libmp3lame and the fd protocol.
No fitting, network, sample library or study cache is required.
The renderer uses the [full-keyboard score](../kawai-dwg/listen/prelude.txt)
(302 attacks on 43 pitches, MIDI 25–83), pedal events, and the same
[stereo room](../../internal/lab/export/room.go) as the piano comparisons.
Export is 40 seconds at 48 kHz, stereo 320 kb/s MP3. A constant gain
targets −17.6 LUFS, capped at −1.5 dBTP before encoding. The command
reports the decoded loudness and peak.

The included [Rhodes bank](rhodes.json.gz) derives from Jeff Learman’s
[jRhodes3d](https://github.com/sfzinstruments/jlearman.jRhodes3d)
under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
It contains 144 fitted modes per zone at 12 recorded roots, with three
velocity layers, bark 1 and no extra high-frequency boost. This packages
the listening render's coefficients. The three original study roots use
the prediction bank. Nine extra roots use the same fitting approach
with the low frequency bound lowered to 30 Hz for bass coverage.
The upper three roots use suffixes 5/4/1, 5/4/1 and 5/4/2 respectively.
Intermediate pitches use the source key zones and transposed frequencies.

The three VCSL banks use the existing 144-mode fits with bark off.
Measured pitches are one octave above the study's filename labels.
Vibraphone roots are MIDI 57, 67 and 81. Glockenspiel roots are 79, 91
and 96. Nearest-root mapping means this excerpt uses only the lowest
glockenspiel root, transposed down up to 54 semitones. This is a keyboard
adaptation outside the acoustic instruments' ranges. The two vibraphone
layers use velocity anchors 32 and 96, and glockenspiel uses 32, 80 and
127. All three use a 0.4 s release after key and pedal release.

For another struck instrument, supply gzip-compressed JSON following
`rhodes.json.gz`. Inspect it with `gzip -dc scripts/struck-study/rhodes.json.gz | python3 -m json.tool | head -40`.
This is the offline study format, separate from the native piano banks.

* Set `name` and `credit` for the MP3 tags. Set `velocities` to increasing
  MIDI anchors and `bark` to 0–1 (defaults to off).
* Each entry in `zones` specifies a recorded MIDI `root`, inclusive upper
  MIDI key `high`, `release` in seconds and the measured `poles` array.
  The first zone covers the lowest score note. Each subsequent zone starts
  above the previous high key. Cover at least through MIDI 83.
* Each pole uses the study solver's `Hz`, decay `Rate` per second and
  `X` and `Y` excitation arrays with one value per velocity anchor.
  The renderer normalizes the first 200 ms before applying velocity gain
  and exponential note release. Room and export settings stay fixed.

## Results

Mean relative magnitude spectrum error in percent (lower is better).
The rightmost columns show mean absolute level errors in dB at 64 modes.

| Source | 16 | 32 | 64 | 144 | First 50 ms | 3.5–6 s | 6–10 s |
|---|---:|---:|---:|---:|---:|---:|---:|
| Rhodes, fitted | 7.93 | 4.81 | 2.74 | 1.41 | 0.38 | 0.11 | 1.60 |
| Rhodes, predicted | 18.52 | 18.38 | 17.82 | 18.11 | 0.36 | 2.68 | 2.28 |
| Rhodes, predicted with bark curve | 17.77 | 17.35 | 16.62 | 16.78 | 0.41 | 2.46 | 2.38 |
| Hard vibraphone | 4.19 | 2.86 | 2.08 | 1.45 | 0.10 | 0.09 | 5.34 |
| Soft vibraphone | 2.48 | 1.76 | 1.35 | 0.98 | 0.03 | 0.04 | 5.09 |
| Tubular Bells 2 | 13.05 | 9.56 | 7.13 | 4.70 | 0.21 | 0.18 | 0.92 |
| Glockenspiel | 12.93 | 10.27 | 8.25 | 6.00 | 0.09 | 4.53 | 12.57 |

The Rhodes benefits from keeping recorded dynamics. At 64 modes the largest
prediction error is A2 layer 4, around 35% with either curve. G3 layer 4 improves
from 18.86% to 12.85%. Across the six predictions the bark curve increases mean
upper-band attack error from 3.28 to 5.34 dB at 64 modes, but reduces it from
4.14 to 3.16 dB at 144. Treat it as adjustable. The sample is small and the
source velocity regions only approximate playing force.

Vibraphone gives low in-window error even at 32 modes. Beyond six seconds,
increasing mode count does little to improve decay. Only two glockenspiel
and five hard vibraphone recordings qualify for the last column. All other
groups have full coverage. These numbers measure level-matched isolated
notes and cannot establish perceived realism or performance in chords.

## Method

* Jeff Learman's [jRhodes3d](https://github.com/sfzinstruments/jlearman.jRhodes3d)
  mono samples ([CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)),
  A2, G3, F4, all five dynamics. SFZ suffixes 5 through 1 run soft to hard.
  The prediction bank only sees suffixes 5, 3 and 1. Targets use suffixes
  4 and 2. The full five-layer fit is independent.
* [Versilian Community Sample Library](https://github.com/sgossner/VCSL/tree/c1ea7bcc3c7309650ab0da9d15c9cd1fbc4a4c7e)
  (CC0). Vibraphone A2, G3, A4 with two dynamics per mallet. Tubular bells
  C4, G4, C5 with two dynamics. Glockenspiel G4, G5, C6 with three.
  Labels follow filenames and serve as identifiers. The solver searches
  measured peaks freely, so octave conventions do not determine tuning.
* Mono 48 kHz, trim to 1 ms before the first 2%-of-peak crossing when possible.
  Normalize the first 200 ms. Fit six seconds jointly across dynamics with
  12 refinement sweeps, minimum decay rate 0.045 per second, no forced
  fundamental, and the original 16 ms onset shape. Three short glockenspiel
  takes are zero-padded for fitting. Score only available audio.
* Render the damped complex poles directly, with no hammer or soundboard.
  Compare 2048-point Hann STFT magnitudes at 50% overlap over up to six
  seconds using the Frobenius norm of the difference divided by the reference
  norm. Level errors use window RMS relative to the first 200 ms.
  Exclude tail windows shorter than 0.5 s or quieter than −60 dB relative
  to that reference. Upper-band error compares the fraction of energy above
  1 kHz in the first 100 ms using a Hann window. All averages weight strikes
  equally. Listening WAVs have common headroom per comparison and a 50 ms
  end fade applied after measurement.

## Rhodes controls

The three-layer bank interpolates magnitudes and shortest-arc phases at
SFZ velocity midpoints 24, 84 and 119.5. The bark curve blends linear
amplitude growth toward logarithmic growth for increasing upper partials,
phasing in from 500 Hz to 1 kHz. This delays their bloom until harder
strikes and preserves the fitted anchors. The separate bark gain adds
upper partials progressively above velocity 84, reaching its full dB value
at 119.5. Both default to zero. The test compares curve 0 and 1 with gain
zero. This is a note-on approximation of velocity-dependent timbre.
It cannot generate new pickup distortion products during a note.

With D set to the study cache, render a strike to stdout.
The keys are 45, 55 and 65. The output is level matched for timbre comparison.

```sh
go run ./cmd/studies struck rhodes -modes 64 -bark 1 -bark-db 3 "$D" 55 110 | ffplay -nodisp -autoexit -i -
```

## Reproduction

Run from the repo root with Go, curl and FFmpeg.
The matrix driver calls PianoLab for each joint fit. It retains
the original study file layout for the plots and listening comparisons.

```sh
export D="$(mktemp -d "$HOME/.cache/struck-study.XXXXXXXX")"
. scripts/studies.sh "$D"
curl -fsSL https://codeload.github.com/sfzinstruments/jlearman.jRhodes3d/tar.gz/refs/heads/master |
  tar -xz -C "$D" --wildcards '*/jRhodes3d-mono/*' '*/jRhodes3d-mono-no-xfade.sfz' '*/LICENSE'
"$STUDIES" struck fit "$D"
"$STUDIES" struck metals "$D" fetch
"$STUDIES" struck metals "$D"
"$STUDIES" struck evaluate "$D"
"$STUDIES" struck report "$D"
"$STUDIES" struck verify "$D"
```

Open `$D/listen/index.html` locally. Banks, recordings and WAVs live in
the cache. The combined CSV is also written to `$D/measurements.csv`.

## Rhodes DWG

The [web DWG bank](../../internal/physicalfit/dwg-rhodes.json.gz) covers
C3–B5. It derives from Jeff Learman’s [jRhodes3d](https://github.com/sfzinstruments/jlearman.jRhodes3d)
([CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)). The fitter
transposes eight recorded roots using the Modal bank's zones and takes
three recordings per root. It uses the strongest sustained fundamental
near nominal pitch from the Modal fit to initialize three harmonic loops.
The [DWG solver](../kawai-dwg) fits 12 complex excitation orders per loop,
attack rise and decay against the audio. The bank contains coefficients only.
DWG uses velocity anchors 32, 80 and 127 and the standard DWG level curve.
Changes in brightness come from the fitted layers. The Modal bark curve
is specific to Modal.

Run from the repository root with Go and FFmpeg.
Supply the directory containing the mono FLAC files and an unused output path.

```sh
go run ./cmd/studies struck dwg /path/to/jRhodes3d-mono ~/.cache/dwg-rhodes.json.gz
```

On the 108 training strikes at 48 kHz, mean relative magnitude error
below 12 kHz was 4.84% over two seconds and 8.51% over the first two
4096-sample frames. Mean absolute level error at 1–2 seconds relative
to the first 200 ms was 0.087 dB. These metrics use the DWG solver's
windows and normalization and are separate from the Modal study above.

## Test modal decay between measured keys

The offline `struck gap` command predicts a hidden strike using two endpoint
fits. For each endpoint supply its MIDI key, measured fundamental in Hz,
zero-based layer and JSON array of poles from `modal.Fit` (Hz, Rate, X, Y).
Use the same strike strength at both ends. The target key must be strictly
between them. For example, from the repository root with an external study
directory in `$study` and an unused output path:

```sh
go build -o "$study/studies" ./cmd/studies
"$study/studies" struck gap 60 261.63 0 "$study/lower.json" \
    64 329.63 0 "$study/upper.json" 62 "$study/pair.npy"
```

The two rows are five seconds each of 48 kHz mono float64 samples, normalized
to the interpolated opening RMS. Allow headroom before listening. Row 0 mixes
phase-aligned harmonic groups at the target pitch. Row 1 preserves the first
200 ms, then changes damping without resetting oscillator state. Within each
harmonic, the strongest mode at 200 ms defines the decay rate, provided its
amplitude exceeds 1% of the opening RMS at each endpoint. Both groups scale
their rates to match the linearly interpolated dominant rate while preserving
ratios within the group. Unmatched groups keep their rates.

For the experimental adaptive rule, insert `adaptive` immediately after
`gap`. Row 1 then applies only increases in damping. The correction for
each contributing root is zero through six semitones of transposition and
ramps linearly to full strength at 18. The weight also includes the smaller
of the two dominant modes' fractions of their harmonic group's summed
squared amplitudes at 200 ms. This reduces the correction where several
poles compete. These distances are study heuristics. Neither rule affects
the playback engine.

### Compare with recorded strikes

The commands below use the same Go binary. They refuse to overwrite output
files. Run from the directory containing the study data. All paths in
manifests resolve from the working directory. Supply onset-aligned 48 kHz
mono little-endian float32 raw files at least 200 ms long. Endpoint audio
may be the fitted render. Verify the fundamental is within half a semitone
of equal temperament. The reference must be the hidden original recording.
Exclude all takes and layers of a hidden key from the endpoint fits.

Prepare a catalog with one row per strike. The group is the reporting label.
Within a group, assign a separate series to each instrument, velocity and
test window. Use one policy throughout each series.

- `neighbors` hides each interior key in turn and uses the next recorded
  key on either side.
- `bounds` hides all interior keys together and uses the extreme keys.

A series needs at least three distinct keys. Repeated takes of a hidden key
are scored separately. The first listed take supplies an endpoint.

```csv
group,series,policy,key,audio,layer,json,reference
example,mf,neighbors,60,60.fit,0,60.json,60.raw
example,mf,neighbors,62,62.fit,0,62.json,62.raw
example,mf,neighbors,64,64.fit,0,64.json,64.raw
```

```sh
"$study/studies" struck gap-cases catalog.csv cases.csv
"$study/studies" struck check-gap cases.csv results.csv
```

Existing case manifests can go straight to `check-gap`. Use this exact header.

```csv
group,lo,lo_audio,lo_layer,lo_json,hi,hi_audio,hi_layer,hi_json,target,reference
example,60,60.fit,0,60.json,64,64.fit,0,64.json,62,62.raw
```

Only the endpoints provide tuning and model parameters. Predictions are
rendered in memory. The command checks equal opening samples, prints group
medians and writes three rows per case (`original`, `damped`, `adaptive`).
Each signal is normalized by its first 200 ms RMS. Spectral error is the
relative magnitude STFT error below 12 kHz over up to five seconds (4096
samples per Hann window, half overlap). Attack uses the first 100 ms and
512-sample windows. Envelope error is mean absolute dB difference in 100 ms
bins where the reference exceeds −40 dB. The two duration columns give the
end of the last bin at or above −40 dB. A duration at the final full bin
can indicate a truncated decay. Overlapping gaps reuse targets, so report
the number of comparisons separately from the number of unique recordings.

### Inspect a gap with no reference recordings

```sh
"$study/studies" struck gap-profile 60 60.fit 0 60.json 64 64.fit 0 64.json profile.csv
```

Each endpoint takes the same four fields as in the generated case manifest.
The profile includes the fitted roots and all three methods for every
interior key. It reports tuning in cents from equal temperament, relative
RMS levels for the 100 ms ending at each of the first four seconds, the
4.5–5 second tail level and the −40 dB duration. Use this to spot jumps.
Only a comparison with independent recordings tests prediction accuracy.
