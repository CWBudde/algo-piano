# Measured Modal study of struck instruments

For the Mark II, start with the [Rhodes experiment summary](../../docs/experiments/rhodes.md).
It links the listening comparisons, keyboard fits and physical tests below
and explains which results apply to the playable instrument.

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

## ETI Roads MKII private sustain study

Use an authorized local copy of Eduard Telik's ETI Roads MKII 1.0 ZIP.
The Go commands require FFmpeg and [ncw-convert](https://github.com/monomadic/ncw)
0.4.0 on PATH for decoding. Keep all data and fits outside the repository.
From the repository root, with ZIP set to the absolute archive path:

```sh
D=$(mktemp -d "$HOME/.cache/eti-study.XXXXXXXX")
cargo install ncw-convert --locked --version 0.4.0 --root "$D/tools"
export PATH="$D/tools/bin:$PATH"
go build -o "$D/studies" ./cmd/studies
"$D/studies" struck eti-measure "$ZIP" "$D/analysis"
"$D/studies" struck eti-fit "$ZIP" "$D/fits"
"$D/studies" struck eti-score "$ZIP" "$D/fits" "$D/comparison"
"$D/studies" struck eti-report "$D/analysis/measurements.csv" "$D/comparison/scores.csv" "$D/report"
```

Open `$D/report/index.html` offline. Each step creates a new directory.
Use the same archive throughout. The decoder works on individual temporary
copies, leaving the ZIP untouched. The only required samples are SUS.
The study uses E0 = MIDI 28 and ranks all 42 strikes per key soft to loud
by the filename peak in tenths of a dB below full scale, breaking ties by
take number. These are relative ranks. They do not measure hammer speed.
See Telik's thesis, sections 4.2–4.4, for mechanical adjustment, editing,
denoising and Kontakt's separate gain and tuning changes.

Measurements use 96 kHz mono with 1 ms pre-roll at the first 2% peak crossing.
Keep the filename and decoded peak levels separate. The strongest Hann
peak within half a semitone over the opening two seconds estimates pitch.
Attack brightness is the power fraction above 1 kHz in the first 100 ms.
Durations use the last full 100 ms bin above each threshold relative to the
opening 200 ms. Censored durations are lower bounds. A final drop exceeding
15 dB or a last second spanning under 3 dB with median above −50 dB flags
possible editing or a noise floor. These are screening heuristics.
A peak on the pitch search boundary gets a pitch_edge flag.

Fit dB slopes above −40 dB from 0.2–1 s and from 1 s onward. Late residual
RMS includes modulation and curvature. For harmonics 1–3 measure Hann
projections at fixed multiples of the estimated fundamental in successive
200 ms windows from 0.2–5 s. Pitch drift and beating can affect these
slopes. Fewer than three usable bins give NaN.

All Modal fits use 48 kHz mono, a 30 Hz floor and opening RMS normalization.
The gap study uses independent 144-mode six-second fits with 12 refinement
passes at MIDI 64 and 86 for ranks 1, 11, 21, 31 and 42. Only these endpoint
fits enter the three existing gap methods. Use the same scoring definitions
as check-gap above. An ETI prediction tests the method on another instrument.

The dynamics pilot at MIDI 40, 74 and 92 uses 64 modes, two seconds and six
passes. Share frequencies and rates within each key, interpolating excitation
magnitudes and shortest-arc phases by rank. Train on ranks 1/21/42,
add 11/31 for five layers and 6/16/26/36 for nine. Score ranks 8/24/34
against each model. Direct fits of these nine targets measure reconstruction
only. A single-key fit, a short scoring window and the small pilot cannot
establish the best bank size for a complete instrument.

### Full nine-layer validation

Use the same ZIP and study binary as above. These commands create separate
outputs from the pilot. The fit uses up to six parallel jobs. Reduce
GOMAXPROCS to limit memory use. Score jobs are independent per key and can
be resumed by running only missing keys with fresh output paths.

```sh
"$D/studies" struck eti-full-fit "$ZIP" "$D/full-fits"
mkdir -m 700 "$D/full-scores"
for k in $(seq 28 100); do
  "$D/studies" struck eti-full-score "$ZIP" "$D/full-fits" "$k" "$D/full-scores/$k.csv" || break
done
"$D/studies" struck eti-full-report "$ZIP" "$D/full-fits" "$D/full-scores" "$D/full-report-data"
```

Each key uses 144 shared poles, 12 refinement passes, a 30 Hz lower bound
and a six-second window. The nine ranks match the pilot. Each JSON file
stores the poles in solver format, with excitation vectors ordered by the
ranks in training.csv. The other 33 ranks per key are predicted from the
adjacent anchors. The scores use the available first six seconds of each
strike, so comparisons to the two-second pilot have different time windows.
All levels are matched by opening RMS. This tests tone and envelope shape,
excluding the absolute loudness curve.

The report cross-checks the 657 training and 2,409 validation filenames
against the source archive, then writes scores.csv and summary.csv with
medians overall, by key and by held-out rank. The capped_pairs column counts
pairs with either signal at or above −40 dB in the last full bin. Interpret
duration errors on these pairs as window-limited.

### ETI bass diagnostics

Use the existing nine-layer fit for MIDI 28–47. Both commands keep the
144 frequencies and decay rates fixed and write only scores. Run one
key at a time to bound memory and resume missing files independently.

```sh
mkdir -m 700 "$D/bass" "$D/bass-split"
for k in $(seq 28 47); do
  "$D/studies" struck eti-bass "$ZIP" "$D/full-fits" "$k" "$D/bass/$k.csv" || break
  "$D/studies" struck eti-bass split "$ZIP" "$D/full-fits" "$k" "$D/bass-split/$k.csv" || break
done
```

Each key has nine training reconstructions and 33 withheld strikes. Compare
the six-second scores by key, rank and filename. All comparisons match
opening RMS. Rank follows peak level within each key.

- `polar` reproduces the full study. `complex` interpolates real and
  imaginary parts. `nearest` uses the closer anchor, choosing the higher
  rank on ties.
- The split run interpolates only magnitude or only phase, taking the
  remaining component from the nearest anchor. Compare each to `nearest`.
- `target` solves for complex amplitudes directly from each withheld
  recording by least squares with a 0.002 diagonal penalty. This measures
  reconstruction capacity and uses information unavailable at playback.
  It fits the rendered waveform including the onset, without the original
  solver's extra weighting of later samples.
- Compare `wide-*` with `adjacent-*` within each interpolation rule. Both
  use the same least-squares projection of the source strikes. Wide uses
  the nine original ranks. Adjacent uses ranks immediately below and above
  the target, excluding the target itself. This is a leave-one-out spacing
  control and draws on more recordings than the nine-layer predictor.

Expected totals are 273 rows per key in the main run and 66 in the split
run, excluding headers. Check all 660 polar predictions against the full
scores before interpreting changes. Avoid pooling training or direct
reconstruction errors with predictions.

### ETI bass phase alignment

Use the same nine fitted layers and six-second held-out strikes. Run with
a fresh output directory and the same ZIP and fit directory as above.

```sh
mkdir "$D/bass-phase" && for k in $(seq 28 47); do
  "$D/studies" struck eti-bass phase "$ZIP" "$D/full-fits" "$k" "$D/bass-phase/$k.csv" || break
done
```

- `lag` maximizes normalized cross-correlation of the rendered anchor
  openings (200 ms), searching within half a nominal fundamental period
  at sample resolution. Rotate modal phases toward the interpolated time
  and blend complex amplitudes. Keep onset and decay envelopes fixed.
- `lag-harmonic` also aligns the residual phase of each harmonic using
  the first 200 ms of its demodulated modal sum. The rotation is shared
  by all modes in the group. Both methods preserve the anchor endpoints.
- The console reports the estimated lag and absolute phase separation
  of the aligned fundamental groups in 200 ms windows starting at 0, 1,
  3 and 5 seconds. Values above 90 degrees indicate destructive interference
  in that group. Phase becomes unreliable when the group is weak.

Expect 66 rows per key. Join each method to the main bass run by key,
rank and filename. Compare with `complex` to isolate alignment, `polar`
for the original predictor and `nearest` for the layer selection baseline.
Only the scores use the withheld audio.

### ETI bass phase coherence

Run on the same nine fitted layers per key. Use a fresh directory.

```sh
mkdir "$D/bass-coherence" && for k in $(seq 28 47); do
  "$D/studies" struck eti-bass coherence "$ZIP" "$D/full-fits" "$k" "$D/bass-coherence/$k.csv" || break
done > "$D/bass-coherence/midpoints.txt"
```

For each harmonic, measure the real normalized inner product of the
two aligned analytic modal sums over six seconds before the onset ramp.
This includes beating within the group and weights the louder parts of
the decay more heavily. The fixed 0.95 threshold is experimental.

- At or above the threshold, use the existing lag and harmonic alignment
  blend. Groups silent at one end also use this path to fade in or out.
- Below it, keep the nearer anchor's entire group, choosing the louder
  rank at a tie. Apply one gain to interpolate its six-second analytic
  RMS linearly between the original anchor levels. Relative phase and
  decay within the selected group are preserved. Its shape can still
  change abruptly at the midpoint.

Join the 33 `coherence` scores per key to `nearest` by key, rank and
filename. Each `midpoint` line gives MIDI key, lower and upper ranks,
whether the fundamental used the nearer anchor, number of groups using
that fallback, then two triples of spectral difference (%), attack
difference (%) and envelope difference (dB). The first compares the
lower and upper anchors directly. The second compares the predictor
immediately below the midpoint with its value at the midpoint. Both
use the usual opening normalization and the lower side as reference.
These measure discontinuity across strikes independently of the held-out
recordings.

### ETI bass time-dependent energy interpolation

Use the same ZIP, nine-layer fits and held-out strikes as the coherence
study. Write the output to a fresh directory.

```sh
mkdir "$D/bass-trajectory" && for k in $(seq 28 47); do
  "$D/studies" struck eti-bass trajectory "$ZIP" "$D/full-fits" "$k" "$D/bass-trajectory/$k.csv" || break
done > "$D/bass-trajectory/midpoints.txt"
```

The coherence decision is unchanged. For groups below the threshold,
replace the single six-second gain with a curve derived from both anchors.

1. Compute analytic RMS before the onset ramp in 50 ms windows spaced
   25 ms apart. Include all cross terms within the harmonic group.
2. Interpolate the two RMS values linearly by rank at each window center.
   Divide by the nearer anchor's RMS, limiting gain to 4× through deep
   cancellations. Use unity gain for a silent window.
3. Interpolate gains linearly between centers and hold the outer gains
   to the edges. Apply the curve to the nearer group's rendered signal.
   This retains its phase evolution and can still switch phase at ties.

Compare the 33 `trajectory` rows per key with `nearest` and `coherence`
by key, rank and filename. Compare the last three fields of the
`midpoint` lines by key and rank pair. The first three measurements
should match the coherence run exactly. This offline renderer caches
anchor curves and renders groups separately. The fitted banks stay
unchanged. Real-time CPU and memory costs have not been evaluated.

### ETI bass separate attack and sustain

Use the same inputs and a fresh directory for this offline comparison.

```sh
mkdir "$D/bass-attack" && for k in $(seq 28 47); do
  "$D/studies" struck eti-bass attack "$ZIP" "$D/full-fits" "$k" "$D/bass-attack/$k.csv" || break
done > "$D/bass-attack/midpoints.txt"
```

The `attack` method uses the `lag-harmonic` prediction for 50 ms, then
a raised-cosine crossfade to `trajectory` from 50 to 100 ms. The two
signals can interfere during the fade. Solve for a single nonnegative
attack gain that matches the original trajectory's energy over the first
100 ms, including the cross term. Keep the trajectory for a silent
attack or an exact anchor. All samples from 100 ms onward are unchanged.

Compare the 33 held-out rows per key against `trajectory` by key, rank
and filename. Compare the `midpoint` lines by key and anchor ranks.
The 100 ms envelope bins and 200 ms opening normalization should match
the trajectory run. The attack and full-note spectral metrics can change
independently because they use different FFT window lengths. A smaller
midpoint jump measures smoother velocity transitions and does not by
itself establish better agreement with the recorded strikes.

### ETI bass transient-only alignment

Run the same held-out comparison in a fresh directory.

```sh
mkdir "$D/bass-transient" && for k in $(seq 28 47); do
  "$D/studies" struck eti-bass transient "$ZIP" "$D/full-fits" "$k" "$D/bass-transient/$k.csv" || break
done > "$D/bass-transient/midpoints.txt"
```

The `transient` method selects poles whose exponential decay alone drops
at least 20 dB within 100 ms (rate ≥ 23.026 per second, rounded). This
experimental cutoff uses only fitted anchor parameters. Coherent groups
already use aligned interpolation. In the remaining groups, isolate the
selected poles using the original full-group trajectory gains. Apply the
same aligned attack and 50–100 ms crossfade as `attack` to their combined
signal, matching its energy, then add the change to the trajectory output.
Slow poles retain their original gains and phases even in mixed groups.

Compare `transient` with `trajectory` and `attack` using the same joins as
above. The raw output from 100 ms onward is identical to `trajectory`.
Interference between fast and slow poles can change the total opening RMS
and therefore the normalized envelope scores. A pair with no selected
poles in fallback groups uses `trajectory` unchanged.

### ETI bass whole-group phase interpolation

Use the same fitted layers and a fresh output directory.

```sh
mkdir "$D/bass-group" && for k in $(seq 28 47); do
  "$D/studies" struck eti-bass group "$ZIP" "$D/full-fits" "$k" "$D/bass-group/$k.csv" || break
done > "$D/bass-group/midpoints.txt"
```

The `group` method keeps the trajectory gain curves. For each group
that switches anchors, integrate the upper analytic modal sum times the
complex conjugate of the lower sum over the first 50 ms before the onset
ramp. Its argument gives a single phase difference Δ for the whole group.
Use zero rotation for a zero product. At rank fraction t, rotate the lower
group by tΔ below the midpoint or the upper group by (t−1)Δ at and above
the midpoint. This preserves relative phases within the selected group.
Groups already using continuous aligned interpolation stay unchanged.

Hold the rotation for 50 ms and ease the angle to zero with a raised
cosine over the next 50 ms. The raw sustain then matches `trajectory`.
The changing phase can briefly shift instantaneous frequency. Differences
in the real opening waveform can affect normalization. A shared phase
offset cannot remove differences in the anchors' internal beating.

Join the 33 held-out rows per key by key, rank and filename and the
`midpoint` lines by key and anchor ranks. Compare against `trajectory`
for accuracy, `attack` for smoothness and `transient` for the effect of
keeping fast and slow modes together. This experiment runs offline.

### Private ETI listening comparison

Build the study CLI as above. With `ncw-convert` and `ffmpeg` on PATH,
use the original sustain archive, nine-layer fits and a fresh private
directory with at least 1.4 GB free.

```sh
"$D/studies" struck eti-listen "$ZIP" "$D/full-fits" "$D/listening"
```

Open `listening/index.html` directly in a browser. Keep the numbered
folders beside the page. These files contain recording excerpts and
belong outside the repository and public demo. No server is required.

- The reference is a trimmed mono recording. A and B are randomized per
  key and passage, stable for the current page session. Reveal after
  listening. Buttons 1, 2 and 3 restart each source. Esc stops playback.
- The sweep plays the 33 withheld ranks in ascending order at 500 ms
  intervals, preserving relative opening RMS. Start with low volume.
- Each repeated passage alternates six times between the two adjacent
  held-out ranks on opposite sides of one layer-selection boundary at
  400 ms intervals. These reuse the same two strikes. Listen for changes
  in timbre on successive notes.
- Individual strikes last six seconds. Compare onset character and decay
  with the recording. The two predictors share the same sustain after
  the first 100 ms.

The two predictors use the recording's first 200 ms RMS for level matching
only. Repeats and isolated notes use a fixed opening RMS within each
comparison. One common scale per triplet sets the highest peak to 85%
of full scale. Each strike ends with a 40 ms cosine fade and 20 ms of
silence. No release samples are added. Output is 48 kHz mono PCM16.
Files ending in `-0.wav`, `-1.wav` and `-2.wav` are the reference,
energy trajectory and separate attack respectively.

### Private ETI reconstruction diagnosis

This comparison covers E1, F1 and A2 (MIDI 28, 29 and 45, labeled E0,
F0 and A1 in the archive). Use the same ZIP, full-fits training manifest
and study CLI as above. Pick a fresh private output directory on the
system drive. Leave the existing listening directory untouched.

```sh
R="$D/diagnosis"
mkdir -m 700 "$R" &&
  "$D/studies" struck eti-direct "$ZIP" "$R/direct" &&
  for k in 28 29 45; do
    "$D/studies" struck eti-diagnose "$ZIP" "$D/full-fits" "$R/direct" "$k" "$R" || exit 1
  done &&
  "$D/studies" struck eti-diagnosis-report "$R"
```

The direct run fits all 126 individual recordings (144 modes, 12 passes,
30 Hz minimum, six seconds at 48 kHz). Limit fitting concurrency with
GOMAXPROCS, up to six workers. Each diagnosis process uses the 42
independent fits for one key. Keep FFT scoring serial within each process.
The report combines key results into scores.csv and listening/report.html.
Serve only the generated listening directory on loopback. Its index.html
is a private four-way player with 504 WAVs. The original recordings,
reconstructions, model parameters and study results stay off the public site.

- Native retains the single-strike solver's time weighting. Independent
  (direct) and shared both solve excitation on the target using the same
  unweighted regularized least squares and onset ramp. These three
  reconstructions have access to the target. Compare the nine anchors
  separately from the other 33 strikes per key to assess sharing versus
  generalization. These empirical fits are not theoretical error bounds.
- Trajectory and separate attack predict held-out ranks from the original
  nine layers. The player uses separate attack for E1 and A2 and trajectory
  for F1. Choose sustain only on individual notes to start 200 ms into
  the recording without renormalizing the tail. Model order is randomized
  per passage and key. Compare the reference with A/B/C before revealing.
- Metrics use the six-second signal before listening fades. The first
  200 ms sets the RMS reference. Alongside the existing spectrum, attack
  and envelope scores, compare third-octave power over 20 Hz–12 kHz in
  four time ranges. Each active band has equal weight in the mean absolute
  dB difference. Both sides are floored at −60 dB and a band at the floor
  in both is omitted. Empty values indicate unavailable estimates.
- Each key's results.json holds the detailed spectra and partial tracks.
  H1–H12 use 400 ms Hann frames every 100 ms from 200 ms onward, with
  bands extending 0.45 times the recording's measured F0 to either side
  of each harmonic. Cents measure departure from integer multiples of the
  frame's own fundamental. Weak, edge or ambiguous peaks are flagged.
  Early and late decay slopes use complete windows in 0.2–1 and 1–6 s.
  These diagnostics do not establish perceptual preference.

### ETI velocity-dependent poles

Use the independent fits from the reconstruction diagnosis. Only the nine
anchor files per key are loaded. Each anchor's amplitudes are re-estimated
on its own recording with the same least-squares solver as the independent
reconstruction. The other 33 recordings per key enter only after synthesis.

```sh
mkdir -m 700 "$D/morph" && for k in 28 29 45; do
  "$D/studies" struck eti-morph "$ZIP" "$D/diagnosis/direct" "$k" "$D/morph/$k" || break
done
```

Within each nominal harmonic, use a minimum-cost one-to-one assignment
between adjacent velocity layers. The experimental cost sums squared
frequency distance in linewidth-dependent units, squared log2 rate
distance weighted by 0.45 and squared log2 amplitude distance weighted
by 0.12. A dummy assignment costs 9. Fade unmatched poles at their own
frequencies and rates. For matches interpolate frequency and magnitude
linearly, decay geometrically and phase along the shortest arc. Apply the
existing 50 ms RMS trajectory correction to each interpolated group,
including the 4× gain ceiling. Each endpoint has 144 modes. Unmatched
poles increase the intermediate count, recorded in pairs.csv.

Join scores.csv to held rows in diagnosis/scores.csv by key, rank and
filename. Compare with trajectory and attack. Onset, transition, early
and late errors are third-octave dB differences over the same four
intervals. The comparison changes the anchor basis, excitation fitting,
matching and rendering together. It cannot isolate frequency movement
alone or establish a listener preference.

### Private velocity-dependent listening comparison

After fitting the three diagnosis keys, render the four-way comparison
into a new private directory with the same archive and fits.

```sh
"$D/studies" struck eti-morph-listen "$ZIP" "$D/full-fits" "$D/diagnosis/direct" "$D/morph/listening"
```

Serve this directory over loopback HTTP. Web Audio fetches the four WAVs
for the selected passage and starts them on one clock. Switch with the
source buttons or keys 1–4 during playback. Gain nodes crossfade with a
3 ms time constant. Use Stop or Esc to rewind, and Play to resume after
pausing. Opening the HTML directly via file URLs can block audio loading.
The source suffixes 0–3 correspond to the recording, independent fit,
energy trajectory and velocity-dependent model. The player randomizes
the three synthesized sources for each passage. The independent fit uses
the target recording. Both predictions use only the nine anchors for
synthesis, followed by the same opening level matching for playback.
Use Sustain only on single strikes to start all four sources at 200 ms.

### Private ETI modal capacity study

Use the diagnosis archive, decoder and independent fits above. Build the
current studies command and choose a fresh output directory under $D.

```sh
go build -o "$D/studies" ./cmd/studies
C="$D/capacity"
mkdir -m 700 "$C" &&
  "$D/studies" struck eti-capacity-fit "$ZIP" "$D/diagnosis/direct" "$C/fits" &&
  "$D/studies" struck eti-capacity "$ZIP" "$C/fits" "$C/analysis"
```

Each of E1, F1 and A2 contributes six seconds at ranks 8, 23 and 41.
Ranks describe ordering within a key. Each fit uses its own recording.
The 144-mode diagnosis basis grows to 288, 576 and 1152 modes. Each
step retains existing frequencies and decay rates, searches the residual
for additional modes and solves all amplitudes again. This measures the
benefit of extra modes under a fixed search procedure. It gives no bound
on optimal fitting or accuracy at unseen velocities.

Serve only analysis/listening over loopback HTTP. Switch sources and
mode counts during playback. The recording and four fits share a gain
per strike. Residual plays recording minus fit, so phase errors also
contribute. Start with boost at zero. Filters affect playback only.
The spectrogram shows the recording or unboosted difference relative
to the recording's opening RMS, using centered 16384-sample windows at
48 kHz with 1024-sample steps. Use results.html for peak tracks and
decay estimates. In analysis/results.json count zero denotes the
recording. In analysis/scores.csv residual dB compares RMS difference
to recording RMS within each window (full, first 100 ms, or 200 ms
onward). Keep the recordings, fits and analysis private.

### Private ETI dynamic comparisons

After building the current studies command and running eti-capacity-fit,
use the same archive, decoder and 1152-mode fit directory. Choose a fresh
destination outside the repository.

```sh
"$D/studies" struck eti-dynamic "$ZIP" "$D/capacity/fits" "$D/dynamic"
```

Serve only dynamic/listening over loopback. Keys A–E select a model
during playback. Recording, fit and difference share the same scale.
Every strike uses its own target for fitting. This experiment evaluates
reconstruction only.

- A renders the 1152 fitted poles.
- B fits at most 96 signed excitation gains on existing phase-locked
  modes over the first 16 ms.
- C fits up to 12 residual oscillators starting at 200 ms. Complex
  cubic spline controls every 50 ms allow pitch and amplitude changes.
- D applies B to C. Their correction intervals are disjoint.
- E fits two additional coefficients to the residual of D, using
  quadratic and cubic output terms at twice the sample rate with
  low-pass decimation and DC removal. This tests an output transfer
  on an already fitted signal. It cannot identify pickup physics.

Read results.html or use dynamic/scores.csv and dynamic/results.json.
Onset residuals use cumulative windows. Midrange errors integrate Hann
spectra from 2 to 4.5 seconds and compare error power with target power
in each band. Narrow bands were selected from F1 rank 41. Matched track
metrics omit missing detections. Check coverage alongside these metrics.
Parameter counts include four scalars per original mode. Times combine
baseline rendering and offline correction fitting on one run. The report
excludes initial pole fitting and measurement time.

### Model D reduction and validation

Use the current studies build, decoder and archive from the capacity
study. Keep the original dynamic directory available. Choose a fresh
destination for the reduction experiment.

```sh
"$D/studies" struck eti-reduction "$ZIP" "$D/capacity/fits" "$D/dynamic" "$D/reduction"
```

Serve reduction/listening on loopback. Click Play and use 1–4 to select
144, 288, 576 or 1152 base modes. Each smaller model fits the same attack
and track corrections against its own residual. The original D audio,
spectra and scores at 1152 are copied unchanged with a numeric model label.
The playback gain is inferred from the original recording file. All
errors use the recording as the target. Offline timings for 1152 come
from the original run.

Run the additional numeric checks from the repository root with the
decoder on PATH. The private checks skip unless their input variables
are set. Each uses six seconds at 48 kHz.

```sh
ETI_D_INTERPOLATION="$D" go test ./internal/study/struck -run '^TestETIDInterpolation$' -count=1 -v
ETI_ROADS_DIR="$D" go test ./internal/study/struck -run '^TestETIDRegisters$' -count=1 -v
GOMAXPROCS=1 go test ./internal/study/struck -run '^TestETIRealtimeBlocks$' -bench '^BenchmarkETIRealtime$' -benchmem -benchtime=512x -count=1
```

The velocity check needs diagnosis/direct and morph scores. It adds a
linear blend of adjacent 144-mode anchors' signed correction signals to
the morph prediction before scoring against the withheld strike. It
does not match individual moving tones across velocities. The register
check uses full-fits and measures how much D improves reconstruction of
36 additional training strikes on shared 144-mode bases.

The native Go benchmark uses synthetic oscillator states with up to 96
attack oscillators and 12 moving tones. Every mono block has 128 frames
and a 2.667 ms deadline. Budget percentages measure elapsed time relative
to that deadline. State bytes count active oscillator and spline data.
These timings exclude fitting, WebAssembly, effects and audio I/O.

### Model D adaptive selection

Use the existing reduction output and a new private destination. Build
the current studies command first. No strikes are refitted.

```sh
"$D/studies" struck eti-adaptive "$D/reduction" "$D/adaptive"
ETI_ADAPTIVE_CHOICES="$D/adaptive/choices.json" GOMAXPROCS=1 go test ./internal/study/struck -run '^TestAdaptive' -bench '^BenchmarkETIAdaptive$' -benchmem -benchtime=512x -count=1
```

Serve adaptive/listening on loopback. The selected size loads on each
strike change. Use keys 1–4 to override, then Use selected size to
restore it. Fit shows the spectrum of the actual synthesized waveform.
Recording and Residual remain available independently of the audio
source. Results lists selected rows and can expand to all sizes.

The selector is per recorded key and strike. Rank 41 keeps 1152 modes
because listeners reported artifacts on all smaller sizes. For other
ranks use the smallest available size within 0.15 percentage points of
the 1152 spectral error and 8 dB of its full and first 50 ms residuals.
Also limit the increase in weak plus excess peak counts relative to
the number of reference observations to two percentage points in each
of the full post-opening and 2–4.5 second windows. These are exploratory
limits. The comparison uses 400 ms windows every 100 ms and measures
power within six FFT bins of each resolved peak. A deficit over 6 dB
counts as weak, with the reverse comparison counting excess. Overlapping
frames can count a single persistent tone many times. No decision is
extrapolated to untested key or velocity combinations.

The benchmark mixes one synthetic voice per selected strike, compared
with nine 1152-mode voices on the same native single-thread block renderer.
It measures playback costs for this mix only. All-loud polyphony still
incurs the full cost.

### Alternative ETI Rhodes models

Rebuild the study tool from the repository root. Supply existing private
capacity fits, reduction scores and the adaptive listening directory's
parent. Choose a new destination outside the checkout. The command needs
the four previously rendered sizes in the adaptive study and does not
modify the input directories.

```sh
go build -o "$D/studies" ./cmd/studies
"$D/studies" struck eti-novel "$D/capacity/fits" "$D/reduction" "$D/adaptive" "$D/novel"
```

Serve only novel/listening over loopback. Start with F1 rank 41. Press 1
for recording, 2 for fit and 3 for the difference signal. The following
letters select a fit while the playback position continues. Each strike
uses the previous recording's playback gain and the same 48 kHz mono
six-second clock. The spectrogram source can be switched independently.

| Key | Synthesis |
| --- | --- |
| D | Original 1152-mode D |
| B | D with the same 288 poles used as the starting point for P, H and R |
| P | Slow near-fundamental modes give a displacement estimate. Position-dependent magnetic flux, its derivative and a filtered path model pickup voltage. Two alternating fits add modal detail, followed by D envelope and attack corrections. |
| H | Moving harmonics share a pitch curve inferred from phase increments in the first six partials. Up to 48 partials use 25 ms complex spline controls. Separate off-grid tracks and a 150 ms attack bank catch remaining detail. |
| R | Short and long overlapping resonances follow local residual peaks over a 288-mode foundation with independent attacks. |
| W | A common clock derived from cycle repetition makes drifting tones more stationary. A sparse fit selects up to 1440 windowed sinusoidal packets at five durations, then refines their complex gains. Rendering integrates the clock and applies windowed sinc interpolation. |
| X | W plus a separately estimated harmonic pitch curve and up to 2000 localized complex spline coefficients selected by residual energy. |

W and X have no piano pole basis. The private per-strike clock JSON
stores 300 speed values and packets as size, center, fractional bin,
real gain and imaginary gain. The harmonic JSON for X stores pitch and
sparse corrections. The experiment reloads both before rendering. These
patches use unit opening RMS. The WAV playback scale is separate.

Read novel/results.json for all scores. U is an additional numerical
control fitting the same maximum packet count as W on a uniform clock.
It has no listening files. Compare U with W to isolate the benefit of
time warping. Compare B with P to check the pickup hypothesis. Scores
are measured on the same strikes used for estimation. Loud F1 informed
development. This experiment provides no held-out velocity, release or
real-time polyphony validation.

The existing adaptive peak thresholds and counting conventions apply.
Oscillator updates omit windowing, interpolation, load filters, envelope
math and resampling. Counts of real values and indices describe model
size, excluding analysis buffers. Timing fields cover different offline
stages for different methods and are unsuitable for CPU comparisons.

### Shared harmonic clock and editable stems

Run from the repository root with D pointing to the private ETI directory.
Each output directory must be new.

```sh
go run ./cmd/studies struck eti-voice "$D/novel" "$D/voice-full"
go run ./cmd/studies struck eti-voice "$D/novel" "$D/voice" sparse
```

The phase estimate from H drives a common time grid for harmonic
oscillators and W's wave packets. Fit two sweeps of complex 25 ms
splines to the original strike, then fit up to 1440 packets to the
remaining error. Sparse keeps only the strongest 3200 complex knots
before fitting packets. The renderer reloads each JSON patch from disk.
H audio is only a comparison. No acoustic piano poles are required.

Serve only the private listening directory on loopback. Keys 1–4 switch
between the recording, H, the neutral model and the edited model.
Stems 1–3 are the fundamental, even and higher odd harmonics.
Stems 4–5 split the packets with a complementary 100–200 ms crossfade.
Upper damping applies additional dB per second to stems 2 and 3.
All edits use pre-rendered stems. The attack control only affects
the packet component. HarmonicResidual and TailResidual in results.json
are waveform error in dB relative to the recording before packet fitting,
over the full strike and from 200 ms onward. Each strike has its own
clock and envelopes. No velocity mapping or physical parameter
identification is implied.

### Shared response across strike ranks

With ncw-convert and ffmpeg on PATH, run the Go study into a fresh
private directory. The listener also needs the earlier voice-full
reference WAVs. It binds only to http://127.0.0.1:8136/.

```sh
go run ./cmd/studies struck eti-response "$D/ETI Roads MKII 1.0.zip" "$D/response-strike"
go run ./cmd/studies struck eti-response-listen "$D/response-strike" "$D/voice-full"
```

Per key, train on ranks 1, 6, 11, 16, 21, 26, 31, 36 and 42. The other
33 strikes are excluded from estimation. Ranks approximate recorded
level. They are not calibrated hammer velocities. Each response file
contains only a nominal frequency, modulation rate and rank anchors.
The clock deviation and log harmonic amplitudes use a constant, linear
trend, two exponential terms (75 and 750 ms) and a sinusoidal pair.
The shared modulation frequency minimizes fundamental log-level error
on training strikes. All three keys selected the lowest tested rate
(0.2 Hz), so this term may capture slow drift. Each harmonic adds a
relative phase and five short excitation levels at 25 ms spacing.
Interpolate coefficients by rank and phases along the shortest arc.
There are no stored waveform packets or sample-specific corrections.

Compare KEY-scores.json with KEY-no-strike.json (excitation set to zero)
and the existing full-scores/KEY.csv layers9 row for the same key and rank.
The six-second spectral and first-100-ms attack errors use relative
magnitude spectra in percent after matching the opening RMS. Envelope
error is mean absolute dB error in active 100 ms frames. Existing
listening examples informed development. These are exploratory scores.

The web player asks Go for a new six-second render after edits. It
crossfades between synchronized Web Audio buffers. Level matching and
peak protection apply. This is an offline parameter study, with no
real-time polyphony or release model.

### Hammer, tine and magnetic pickup

Run with the same private D directory and prerequisites as eti-response.
Both analysis commands create fresh output directories. The listener
needs the fitted response and the earlier novel listening examples.
It binds only to http://127.0.0.1:8137/.

```sh
go run ./cmd/studies struck eti-mechanics "$D/ETI Roads MKII 1.0.zip" "$D/mechanics"
go run ./cmd/studies struck eti-fork "$D/ETI Roads MKII 1.0.zip" "$D/mechanics" "$D/fork-fit"
go run ./cmd/studies struck eti-fork-listen "$D/fork-fit" "$D/response-strike" "$D/novel"
```

The mechanics survey extracts Blackman-Harris peaks at 48 kHz across
eight windows per strike. The threshold is −70 dB relative to opening
RMS. Frequency and centered phase are interpolated from the zero-padded
FFT. The analysis follows the distinction between mechanical modes and
pickup mixing in [Cantarini et al.](https://pubmed.ncbi.nlm.nih.gov/33261386/).
The mechanical-report.json survey considers ranks 1–14 for candidate
parents and 15–42 for conditional sideband phase consistency. One vote
per attack per frequency band, at least three votes within 3 Hz.
A phase-locking value near one is weak evidence with few matches.
The rank 41 middle counts use three 400 ms windows starting at 2, 3,
and 4 seconds. Harmonic means within 3 Hz of an integer multiple of
that frame's pitch. These are repeated peak observations. Close or
unresolved components and their mechanical origins remain ambiguous.
Use eti-mechanics-report MECHANICS only for an existing frame set
without a report.

The physical model fits independently of the survey report. Nine ranks
per key match eti-response. Only the five softer anchors supply higher
mode candidates, with two consistent hits required. Other ranks enter
validation only. All 99 held-out strikes are scored twice with identical
mechanics and linear or nonlinear flux. The listening examples informed
development. This is exploratory validation. H was fitted to the target.

The fit searches a Lorentzian flux profile with transverse offset, common
fundamental damping and monotone excursion across strike ranks. It
compares 32 harmonic magnitudes across six sustain windows using the
analytic coefficients for sinusoidal displacement. Effective hammer
hardness and position minimize combined opening spectral and attack
error over the training ranks, compensating the gap for changes in
fundamental participation. Position reached the upper search boundary
at 27% for all three keys. E1 and F1 hardness reached the lower bound.
Do not interpret these as recovered dimensions or material constants.

Rendering uses unilateral Hertz compression, a single hammer contact,
clamped-free mode shapes and exact damped free evolution. Upper-mode
decays and mass ratio are assumptions. The nonlinear output is a finite
difference of flux averaged at four substeps. The linear control uses
tip velocity. No independent tonebar, horizontal vibration, damper,
electrical circuit, or learned audio residual is included. This is
offline synthesis. The listener matches 200 ms opening levels subject
to peak protection, so compare timbre rather than absolute output level.

### Pickup profile and two-axis tine motion

Use the previous fork-fit and novel directories. The fitting command
requires a new output directory. The private Go player binds to
http://127.0.0.1:8138/ and leaves the original player intact.

```sh
go run ./cmd/studies struck eti-orbit "$D/ETI Roads MKII 1.0.zip" "$D/fork-fit" "$D/orbit-offset"
go run ./cmd/studies struck eti-orbit-listen "$D/orbit-offset" "$D/novel"
```

The five predictions keep the original hammer settings, pitch, speed
anchors and decay. Original reproduces the first physical model. Refit
optimizes gap and vertical offset. Geometry also varies the transverse
sampling width and curvature of the magnetic flux profile. Motion adds
an angular projection onto two bending axes with slightly different
fundamentals and allows lateral pickup offset. Both fits all parameters.
These are reduced-order approximations. The second direction uses a
second one-dimensional contact response. No coupled beam or measured
magnetic field is assumed. The lateral offset is in units of resting
distance. Zero angle or zero frequency split recovers single-axis motion.

The fit compares magnitudes across nine short windows per training
strike, using a single gain per strike and one flux sample per step.
The KEY-scores.json files cover all 99 held-out strikes and use the
full six-second renderer with four flux substeps. The player matches
opening levels with peak protection. Keys 1–7 switch synchronously.
Edits start from Both. The slider values are rounded for display.

### Mechanical resonator and hammer contact

Use the previous mechanics, orbit-offset and novel directories. The
first command creates a new private directory. The listener binds to
http://127.0.0.1:8139/ and leaves the earlier players running.

```sh
go run ./cmd/studies struck eti-resonator "$D/ETI Roads MKII 1.0.zip" "$D/mechanics" "$D/orbit-offset" "$D/resonator-low"
go run ./cmd/studies struck eti-resonator-listen "$D/resonator-low" "$D/novel"
```

The previous two-axis combined pickup is held fixed. The tonebar study
rotates the fundamental and one lower normal mode into tine and bar
coordinates. The same projection acts at the hammer and pickup. This
models reciprocal coupling in a mass-normalized two-oscillator system.
The unobserved bar motion is implicit. DI audio cannot uniquely identify
the mechanical source or prove independent energy transfer. See the
[ISMA measurements](https://www.conforg.fr/isma2014/cdrom/data/articles/000062.pdf)
and [laser vibrometry study](https://pubmed.ncbi.nlm.nih.gov/33261386/).

The dynamic model approximates frequency and decay as functions of
remaining squared amplitude in 5 ms blocks. Glide coefficients are
regressed on training pitch observations relative to 1.8 s, then
interpolated by rank. Tip loss multiplies the Hertz force by a
nonnegative compression-speed factor. With recontact enabled the
hammer moves freely for the first 20 ms. Repeated counts predicted
strikes with a second compression in the zero-loss control on the
primary axis. No key action, pedestal or escapement stop is modeled.

Candidate low modes come only from the nine anchors per key. Training
scores relative spectral error in nine windows plus one quarter of
attack error and 0.1 times absolute low-mode level error in dB. The
last term keeps the weak low mode visible during optimization. Its
level uses a Blackman-Harris projection at LowHz in 200–600 ms relative
to opening RMS, floored at −70 dB. A low-band improvement alone does
not imply better overall sound. KEY-scores.json reports all five
models over the same 33 held-out ranks per key. The 99 strikes have
been used in earlier development and are exploratory validation.

Keys 1–7 compare recording, previous model, coupling, dynamics, hammer,
combined and edited. An isolated fit can select zero change. Controls
start at Combined. Levels are matched for listening with peak protection.

### Tine mode shapes, excitation and decay

Use the previous resonator-low and novel directories. The fit creates
a private output directory. The listener binds to http://127.0.0.1:8140/.

```sh
go run ./cmd/studies struck eti-tine "$D/ETI Roads MKII 1.0.zip" "$D/resonator-low" "$D/tine"
go run ./cmd/studies struck eti-tine-listen "$D/tine" "$D/novel"
```

The previous combined resonator, two-axis pickup and hammer settings
are fixed. A Rayleigh–Ritz model uses nine clamped-free bending modes
and a root rotation. Fit a point mass, its location along the tine
and a root rotational compliance to the observed overtone frequency
ratios relative to the softest training fundamental. RatioError is RMS
log frequency ratio error on the fitted frequencies. The renderer
retains measured frequencies and the original fundamental. The fit
changes contact and tip participation only for the higher modes.

Relative effective mass scales contact and tip coefficients by its
inverse square root. Decay is the exponential amplitude loss rate in
inverse seconds. These are effective values inferred from pickup audio.
The mass and joint parameters are not unique measurements of the
instrument. In particular A2 has only two measured overtone ratios.
A boundary solution for compliance occurs on E1 and A2.

The original nine anchors per key supply all estimates. Minimize
half-second spectral error plus 0.35 times attack error and 1.5 times
mean absolute overtone-band level error. The joint fit starts from
whichever shape has the lower training cost. The separate mass and
decay controls start from the original beam. No parameters vary by
strike within a key. The 99 validation strikes have informed prior
development.

KEY-scores.json contains the six-second scores. Bands measures mean
absolute dB error around detected overtone frequencies in 4096-sample
windows starting at 0, 70, 180 and 360 ms. Bell uses only the first
window and first overtone. Each band covers five bins at FFT size
8192, floored at −60 dB relative to opening RMS. Nearby harmonic
energy can contribute, especially at high strike ranks.

Keys 1–7 switch between recording, previous, loaded beam, mass, decay,
combined and edited. Check E1 and F1 rank 8 for missing bell energy
and F1 rank 41 for sustain regressions. Sliders start at the combined
fit and update each overtone separately.

### Velocity-dependent hammer contact

Run with the previous tine and novel directories. The fit creates a
fresh directory. The private Go player binds to http://127.0.0.1:8141/.

```sh
go run ./cmd/studies struck eti-impact "$D/ETI Roads MKII 1.0.zip" "$D/tine" "$D/impact-speed"
go run ./cmd/studies struck eti-impact-listen "$D/impact-speed" "$D/novel"
```

Hold the combined tine, resonator and pickup fits fixed. Multiply the
original Hertz force by Stiffness times (compression / 0.0005) raised
to Exponent minus 1.5. Indentation is in internal simulation units.
Width is the contact half-width relative to tine length at reference
indentation. The radius follows the square root of central indentation,
capped at 18% of tine length. Three-point quadrature approximates a
semicircular pressure distribution on the same mode shapes used for
the tine. The averaged participation is used for both contact motion
and force. The duration is the sum of positive compression substeps on
the primary axis. It is a model prediction, not a sensor measurement.

Keys 1–8 select recording, prior combined tine, stiffness only, stiffness
and exponent, width only, combined, velocity-dependent and edited.
The previous tine objective gains an absolute first-overtone onset
level error term in dB. The same nine ranks per key are fitted. The
Velocity model then uses dynamic programming to choose stiffness on
a quarter-octave grid with a penalty on squared change in log stiffness
per octave of launch speed. Equal speeds share one setting. Intermediate
ranks use geometric interpolation. Strike speeds are inherited estimates.
These coefficients describe an effective response, not material constants.

KEY-scores.json compares all six predictions over the same 99 held-out
strikes. Bell is the error of the first overtone band during the initial
4096 samples. Nearby integer harmonics also contribute. TargetDB and
FitDB preserve its direction. As a listening diagnostic only, on E1
rank 8 set Edited stiffness to 10 with exponent 1.725 and width 0.
This setting was explored after validation and is excluded from fitting
and all aggregate scores.

### Joint hammer and modal excitation fit

Use the previous impact-speed and novel directories. The fit creates a
fresh private directory. The listener binds to http://127.0.0.1:8142/.

```sh
go run ./cmd/studies struck eti-joint "$D/ETI Roads MKII 1.0.zip" "$D/impact-speed" "$D/joint"
go run ./cmd/studies struck eti-joint-listen "$D/joint" "$D/novel"
```

All fits use the same fixed compression exponent, contact width, modal
masses, decay rates and pickup per key. Previous uses the fitted Velocity
curve. Hammer 9 and Hammer 21 optimize stiffness. Joint 9 and Joint 21
also optimize hammer participation for the first overtone and the higher
modes as a group. The effective coupling factors apply symmetrically to
modal force and contact feedback, including finite-width pressure averaging.

The dense ranks are 1, 3, 5, 6, 7, 9, 11, 13, 16, 18, 21, 22, 24, 26,
28, 31, 33, 36, 38, 40 and 42. The nine-anchor paths use only their
original ranks. All five models are compared on the same complementary
21 strikes per key. Ranks approximate level. Rank 8 influenced development
through earlier listening and diagnostics. This is exploratory validation.

Dynamic programming minimizes a weighted sum of relative spectral error
at five opening windows, 0.8 times onset error and 1.5 times absolute
first-overtone onset error in dB. A penalty favors smooth control changes
in log speed and unit excitation. Adjacent equal speeds share one state.
Controls interpolate geometrically. Onset uses 32 widening triangular
bands over 1024-sample Hann frames in the first 100 ms. Fourth-root band
power, a −60 dB floor and heavier early-frame weighting form a perceptual
proxy. Attack retains the previous 512-sample comparison. Both are percent
errors. Bell is a band level difference and may include other partials.
KEY-scores.json also includes six-second Spectrum and Envelope scores.

Keys 1–7 switch between recording, previous, hammer 9, joint 9, hammer 21,
joint 21 and edited. Edits start at Joint 21. Playback levels are matched
with peak protection. Compare E1 rank 8 and F1 rank 41 across the paths.

### ETI transition diagnostics

Run with the private decoder on PATH and the existing joint study directory.
Use a fresh private destination outside the repository.

    go run ./cmd/studies struck eti-transition "$ZIP" "$JOINT" "$NEWDIR"

Open report.html locally. The command writes e1.json (ranks 1–21),
contact.json (rank 8 stiffness sweep) and f1.json (ranks 36–42).
To build a missing report from those three files use
`go run ./cmd/studies struck eti-transition-report "$NEWDIR"`.

Telik §4.2 and Appendix A document gain settings 5 then 4 and a −6 dB
edit for the first two keys (E1 and F1 here). Avoid applying that correction
again. Peak order is a proxy for dynamics. Within-strike ratios cancel
constant recording gain. The 35 Hz high-pass and spectral denoising (§4.3)
can still affect low resonances and weak partials. E1's bell band overlaps
the seventh harmonic. Contact times are simulated. F1 motion rows measure
the primary axis before pickup conversion, normalized to its own opening
RMS. These ratios cannot establish mechanical energy transfer.

### Rhodes hammer and pickup checks

    go run ./cmd/studies struck rhodes-mechanisms "$ZIP" "$JOINT" "$MK2" "$RHODES_SRC" "$NEWDIR"

Use the same decoder and joint study as above. MK2 contains Tim Kahn's
notes.tsv and fit/ID.raw (trimmed 48 kHz mono float32 previews).
RHODES_SRC is the prepared jRhodes3d rhodes/src directory from struck fit.
Use a new private destination. No calibration or bank writes occur.

In attack.json compare each model with fixed at equal key and rank.
Exclude rank 7 (extra E1 transition diagnostic on all keys) from held-out
scores. Fixed keeps the existing per-key contact law and interpolated
speed and pitch. Hammer21 and joint21 use existing rank curves. Median
paired changes in the onset proxy in percentage points over 21 held-out
strikes per key were −4.04 and −4.01 (E1), +0.02 and +0.02 (F1),
−0.24 and −0.01 (A2). The bell band can include harmonics.

In phase.json each row compares adjacent nonoverlapping 400 ms windows
between 1 and 5 s. DriftDeg is the absolute change of harmonic phase
minus H times fundamental phase, wrapped modulo 180 degrees to allow
polarity reversals. RelativeDB is relative to the current frame power.
Both lines must clear −50 dB and exceed nearby sidebands by 10 dB in
both windows. Missing lines are unscored. ID denotes ETI rank, Kahn
recording ID or Learman layer index. Single sets the fixed model's
projection angle to zero without recalibrating the pickup.

Across recordings with at least four valid H2 pairs, median per-recording
median drift was 0.33° for ETI rank 41 (37 keys, MIDI 28–64), 0.73° for
Kahn (30 takes in that range) and 0.18° for Learman (15 takes, MIDI
45/55/65). Dynamics, processing and keys differ between sets.

Match eti, fixed, single, hammer21 and joint21 by key, ID, StartMS and H,
excluding rank 7. Median H2 drift for ETI / fixed / single in degrees
was 1.18 / 8.11 / 0.03 (E1), 1.35 / 2.25 / 0.02 (F1) and
0.11 / 1.38 / <0.01 (A2). Phase stability alone cannot identify the
motion or the pickup. Across matched H2–4 windows the median absolute
level error for fixed / single was 1.62 / 2.68 dB, 1.02 / 0.78 dB and
1.97 / 1.18 dB respectively. Do not infer independent observations from
repeated windows of a strike.

### Geometry of the Rhodes magnetic pickup

    go run ./cmd/studies struck rhodes-pole "$ZIP" "$JOINT" "$NEW_POLE_DIR"
    go run ./cmd/studies struck rhodes-forecast "$ZIP" "$MK2" "$RHODES_SRC" "$NEW_FORECAST_DIR"

Use fresh private destinations and inputs as above. The first experiment
uses identical primary and secondary displacement traces for every pickup.
The second tests just the sustain on three independent recording sets.

[DAFx 2017, §5.4, eqs. 4–8](https://www.dafx.de/paper-archive/2017/papers/DAFx17_paper_79.pdf#page=4)
uses a distributed pole surface. As a limiting case, collapse it to one
source, keep axial gap g fixed, and approximate linkage by the axial
field at the tine tip. With transverse separation ρ this gives

    Ψ ∝ g / (g² + ρ²)^(3/2)
    V ∝ −dΨ/dt

The rendering convention ignores a global sign. The orbit coordinate
system uses g² = 1 − Side² and ρ² = (x + Offset)² + (y + Side)².
Distances are relative. Absolute dimensions, pole face, arc motion,
magnetic feedback and electrical loading are unresolved.
[COMPUMAG 2019, Fig. 5](https://www.compumag.org/Proceedings/2019_Paris/files/papers/PC-A4-9.pdf#page=2)
illustrates the limitations of reducing three-dimensional geometry.

**Mechanical replay.** For each key use fixed hammer properties, the
existing two-axis motion, four flux evaluations per sample and a finite
difference. Recalibrate only gap and vertical offset on the nine anchor
ranks for legacy and pole, using identical local search steps. Original
retains the unchanged field. Score the common 21 withheld ranks over six
seconds. Pair phase rows across all four sources by rank (ID), StartMS
and H. Phase error is the absolute difference in unsigned drift, restricted
to resolved lines. Median errors and paired wins follow.

| Key | Legacy spectrum % | Pole spectrum % | Pole wins | Legacy H2–4 drift error ° | Pole H2–4 ° |
| --- | ---: | ---: | ---: | ---: | ---: |
| E1 | 18.72 | 19.76 | 8 | 7.09 | 8.01 |
| F1 | 13.33 | 15.84 | 3 | 1.50 | 1.87 |
| A2 | 9.25 | 8.93 | 7 | 1.14 | 1.45 |

**Sustain forecast.** Use ETI rank 41 and the Kahn takes over MIDI
28–64, plus all five Learman layers on MIDI 45, 55 and 65. For both
fields assume one sinusoid with exponentially decaying amplitude.
Use a 256-point cosine projection of flux and multiply harmonic h by h
to differentiate. Inverse is the basic 1/(1+x²) response with no focus
or width. Search the same grid of offset, amplitude and decay per take
on 1–3 s only. Forecast 3–5 s without updates. Persistence repeats the
last training spectrum. Score RMS Euclidean distance between unit-length
H1–12 magnitude vectors in five 400 ms windows, times 100. The observed
pitch locates recording bands only. Median test errors follow.

| Source | Takes | Persistence % | Inverse % | Pole % | Pole wins vs inverse |
| --- | ---: | ---: | ---: | ---: | ---: |
| ETI | 37 | 24.45 | 6.02 | 7.13 | 5 |
| Kahn | 38 | 3.13 | 1.86 | 1.69 | 20 |
| Learman | 15 | 1.83 | 0.29 | 0.40 | 5 |

Both static maps predict zero phase drift modulo sign for ideal stationary
cycles. In drift.json, taking H2–4 pairs wholly in the forecast interval
(StartMS ≥ 3400), the median of per-take medians was 0.29°, 0.74° and
0.37° respectively (37, 33 and 15 eligible takes). This check cannot
distinguish the two static maps. The forecast tests harmonic balance,
excluding absolute level, inharmonic content, attack and full audio phase.
The physical replay and forecast scores use different metrics.

### Lateral motion and finite pole face

    go run ./cmd/studies struck rhodes-motion "$ZIP" "$JOINT" "$NEW_MOTION_DIR"
    go run ./cmd/studies struck rhodes-surface "$ZIP" "$MK2" "$RHODES_SRC" "$NEW_SURFACE_DIR"

Use the same inputs and fresh private destinations as above. Motion
replays the fixed hammer on the same nine calibration and 21 test ranks
per key. The legacy field has its usual gap and offset calibration.
Angle halves the projection angle, split halves the frequency difference
by recomputing the secondary oscillator, and single removes its projection.
These are sensitivity tests. Each uses the same gap and offset search.
No additional rank curves are fitted. Compare drift on common resolved
rows across the recording and all six renders, including the original.

The surface calculation uses the grooved head 38d from
[US4040321A, Figs. 11–13](https://patents.google.com/patent/US4040321A/en).
The head radius is 0.125 inch. The 60° groove is 0.200 inch across
and 0.120 inch deep. The 0.060 inch axial clearance is an illustrative
spacing from Fig. 7. These are assumptions about geometry. None of the
recorded pickups has been identified as this design.

Assume uniform axial magnetization and integrate the axial point kernel
over the projected head. For a chord of half-length b at coordinate u,
local axial distance g and tip coordinate x, let A = g² + (x−u)².
The integral along the chord is 2gb/(A√(A+b²)). Numerical quadrature
across the head splits at each corner of the groove. Interpolate the
resulting flux along the centerline and differentiate as before.
The scale control converts simulation displacement to units of the fixed
clearance. The calculation omits the return field and magnetic back action.

Motion uses a local outward offset search for the single-axis surface
diagnostic. The independent sustain forecast checks both sides of the
groove edge, choosing the side from training error alone. Negative offsets
are inward. Each side has 40 intervals. The inverse and point fields are
symmetric so they need only one side. The three fields use the same
amplitude and exponential decay grid as rhodes-forecast.

Median six-second spectral error (%) followed by median absolute H2–4
drift error (degrees per 400 ms) on matched lines:

| Key | Legacy | Half angle | Half split | Single | Single with grooved head |
| --- | ---: | ---: | ---: | ---: | ---: |
| E1 | 18.72 / 6.64 | 17.19 / 4.14 | 19.64 / 10.16 | 17.16 / 4.00 | 20.11 / 4.01 |
| F1 | 13.33 / 1.49 | 11.77 / 1.05 | 11.13 / 1.04 | 11.15 / 1.35 | 26.62 / 1.37 |
| A2 | 9.25 / 1.15 | 10.33 / 0.56 | 10.89 / 0.67 | 12.20 / 0.23 | 18.66 / 0.24 |

Halving the angle reduced spectral error on 40/63 strikes with a median
paired change of −1.35 percentage points. Removing lateral motion also won
40/63 but increased A2's median error further. Halving the split won
35/63. The common phase mask differs from rhodes-pole because the set of
compared models changed. These three keys do not establish a universal
angle or an identifiable mode split.

Median H1–12 sustain forecast errors for inverse / grooved surface were
6.02 / 33.55% (ETI), 1.86 / 1.79% (Kahn) and 0.29 / 0.30% (Learman).
The surface won 5/37, 21/38 and 6/15 paired comparisons. Allowing inward
offsets reduced ETI median training error from 33.02% to 21.38% while
increasing forecast error from 28.79% to 33.55%. The results give no
reason to adopt this pole geometry for general use.

### One hammer and a shared tine–tonebar support

    go run ./cmd/studies struck rhodes-support "$ZIP" "$JOINT" "$NEW_SUPPORT_DIR"

Use the same private inputs as rhodes-motion and a new output directory.
This experiment tests a shared mechanical boundary without optimizing
individual notes. [Muenster and Pfeifle, ISMA 2014, §3.3](https://www.conforg.fr/isma2014/cdrom/data/articles/000062.pdf#page=5)
report different natural frequencies for tine and tonebar, with the bar
also responding at the driven tine frequency. Their measurements do not
establish the support stiffness or bar masses of these recordings.

In the compliant plane let x and z be the fundamental tine and bar
coordinates. Both flex relative to a massless common displacement u.
Normalize tine mass and stiffness to one, use bar mass ratio m and
squared uncoupled frequency ratio b, and denote support stiffness by R.

    2V = (x-u)² + m b (z-u)² + R u²
    u  = (x + m b z) / (1 + m b + R)

The eigenvectors after eliminating u set the contact and pickup
projections. Scale both frequencies together to keep the higher
tine-dominated mode at the existing pitch. Assume the perpendicular
plane has a rigid root. Its frequency then determines the split, which
can only be positive in this approximation. A single nonlinear hammer
uses the combined contact displacement and velocity. Project the same
impulse onto each mode using the strike position and the angle relative
to the support axes, including the contact-width quadrature.

The inherited bar frequency is a proxy for the uncoupled frequency.
The existing pitch, speed, loss, upper modes, hammer law and pickup are
retained. Only the fundamental pair and bar participate in the new
boundary. The undamped linear energy test applies before adding modal
loss, pitch glide and hammer contact. No new correction curves or pickup
recalibration are used.

Use m = 10 and a common 1.5° strike angle, with R = 30, 100 and 300
(soft, middle, stiff). Aligned uses R = 100 and 0°. These are sensitivity
assumptions. All 63 original spectral, attack and envelope scores match
the original rows from rhodes-motion. Median spectral errors (%) follow.

| Key | Original | Aligned | Soft | Middle | Stiff |
| --- | ---: | ---: | ---: | ---: | ---: |
| E1 | 18.39 | 18.64 | 18.54 | 18.32 | 18.66 |
| F1 | 13.05 | 11.21 | 11.58 | 11.30 | 11.63 |
| A2 | 9.25 | 12.21 | 11.46 | 10.77 | 10.35 |

The stiff setting improved 35/63 paired spectra by a median change of
−0.18 percentage points across all strikes. Attack improved in 23/63.
To check beating, remove a straight-line decay from 100 ms RMS levels
in dB between 1 and 5 seconds and measure the RMS difference of the
residuals. Any non-exponential decay can contribute to this measure.
For phase use common resolved rows across all five renders and the
recording, matching key, rank, window and harmonic as in rhodes-pole.

| Key | Median stiff split (Hz) | Ripple error (dB), original → stiff | H2–4 drift error (°), original → stiff |
| --- | ---: | ---: | ---: |
| E1 | 0.07 | 0.36 → 0.18 | 6.90 → 3.65 |
| F1 | 0.07 | 0.22 → 0.18 | 1.53 → 1.17 |
| A2 | 0.18 | 0.03 → 0.18 | 1.14 → 2.29 |

At R = 100, allowing lateral motion increased paired median ripple
error against aligned by 0.04, 0.02 and 0.13 dB respectively. The F1
spectral benefit also occurs for aligned motion. These data do not
identify a unique support stiffness or prove the origin of the beating.

### Geometry-derived tine, tonebar and mounting block

    go run ./cmd/studies struck rhodes-geometry "$ZIP" "$JOINT" "$NEW_GEOMETRY_DIR"

Use the private archive, decoder and joint study as above. The new
directory receives raw modes, scores and phase observations for each
key. No fitted bank is written. Positions are fractions of exposed length.
The finite element solver uses SI units, Hz and mass-normalized modes.

#### Geometry and assumptions

| Key | Exposed tine (mm) | Working bar (mm) |
| --- | ---: | ---: |
| E1 | 156.4 | 238 |
| F1 | 153.4 | 232 |
| A2 | 99.2 | 154 |

The lengths are estimates. Scale the [service cut chart](https://www.fenderrhodes.com/org/manual/fig6-2.gif)
by the 156.4 mm longest tine in [Sønderbo, §3.2.1](https://vbn.aau.dk/ws/files/719175589/Master_Thesis_Real_time_physical_model_of_the_Rhodes_Electric_Piano_Tobias_Sonderbo.pdf#page=14).
Use the [swaged tine drawing](https://www.fenderrhodes.com/org/manual/fig7-6.gif)
for the 2.540 to 1.524 mm linear taper over 12.7 mm. Assume steel at
200 GPa and 7850 kg/m³ for both beams. The [spring chart](https://www.vintagevibe.com/products/fender-rhodes-tine-spring)
distinguishes sizes for these keys, but individual masses were unavailable.
The shared 0.17 g point mass at 88% of length approximates the scale of
earlier fitted loads. It is not an independent hardware measurement.

[US3644656A](https://patents.google.com/patent/US3644656A/en) describes
0.490 × 0.125 inch stock with a 0.25 × 1 inch slot before a quarter twist.
Working lengths approximate the patent scale after subtracting the rear
arm. Drawing estimates in inches include a 1.75 rear arm, slot start 0.2
and twist start 1.55. Assume 0.5 for the twist length. Each bending plane
uses the projected section compliance. This omits torsion, the lateral
clearance bend and three-dimensional coupling through the twist.

Both beams share root translation and rotation. Include the rear arm's
mass, first moment and inertia, plus a surrogate 25 g block with the
inertia of a one-inch square section. The [mounting springs](https://www.fenderrhodes.com/org/manual/ch4.html)
are modeled as two equal springs 0.5 and 1.5 inches behind the joint.
Assume 1000 N/m total in each plane. The elastic center is one inch behind
the root and angular stiffness is 0.16129 N m/rad. Installed preload,
grommet stiffness, mount damping and block dimensions are unverified.

#### Calculation and results

Use 96 cubic Euler–Bernoulli elements per beam. Integrate the consistent
mass matrix with four Gauss points and solve the stiffness-normalized
eigenproblem separately in both planes. The first three tine-dominated
modes changed by less than 0.3% on doubling the mesh from 48 to 96.
Tine classification requires more than half of modal kinetic energy in
the tine and tuning mass. All modes below 6 kHz before pitch matching
participate, including the low mounting modes.

| Key | Raw fundamental / soft reference Hz | Predicted lateral minus vertical Hz | Pitch-matched first overtone / reference Hz |
| --- | ---: | ---: | ---: |
| E1 | 44.11 / 40.42 | +0.16 | 266.95 / 280.55 |
| F1 | 45.85 / 43.91 | +0.19 | 289.45 / 292.12 |
| A2 | 109.88 / 110.62 | +0.88 | 781.96 / 812.39 |

The soft reference is the first anchor. For audio comparisons scale all
frequencies by the ratio of the existing interpolated fundamental to the
raw vertical fundamental. Use the same nonlinear hammer, pressure
quadrature, speeds, damping assumptions, pitch glide and pickup as the
previous study. The vertical fundamental effective tip mass sets the
hammer mass unit. A single contact projects onto the assembled modes
using their displacement at the strike point. Vertical drives one
plane. Assembly drives both with the same 1.5° angle on all keys.

Median spectral error (%) across 21 held-out strikes per key:

| Key | Original | Previous stiff support | Vertical | Assembly |
| --- | ---: | ---: | ---: | ---: |
| E1 | 18.39 | 18.66 | 42.12 | 43.25 |
| F1 | 13.05 | 11.63 | 44.56 | 45.64 |
| A2 | 9.25 | 10.35 | 44.20 | 45.21 |

Original and stiff spectral scores exactly reproduced the previous run.
Assembly improved 5/63 paired spectra and 9/63 attacks. The median paired
spectral change was +27.43 percentage points. At 1.45, 1.50 and 2.55 Hz
the lowest vertical modes have large displacement per impulse, proportional
to the contact and tip shape product divided by frequency. This motion
can modulate pickup clearance before electrical filtering. Its magnitude
depends on the assumed suspension. The measurements do not identify
that motion or establish it as the cause of the audio errors.

### Suspension, pickup movement and modal energy

    go run ./cmd/studies struck rhodes-mount "$ZIP" "$JOINT" "$NEW_MOUNT_DIR"

Use the same inputs and decoder as rhodes-geometry. The [service manual,
chapter 3](https://www.fenderrhodes.com/org/manual/ch3.html) describes
separate tonebar and pickup rails secured to a common frame. The
[adjustment procedure](https://www.fenderrhodes.com/org/manual/ch4.html)
uses two springs. [Vintage Vibe](https://www.vintagevibe.com/blogs/news/why-tone-bar-screws-washers-and-grommets-are-important-to-a-fender-rhodes-piano)
describes the role of the screw, washer and rubber grommet in locating
and isolating the bar. None of these sources provides the installed
dynamic stiffness or the rail transfer function for the recorded piano.

Model the small-signal restraint at both screw locations by a shared
effective total stiffness K. Keep the 25.4 mm screw spacing and elastic
center fixed. Rotational stiffness is K times (0.0127 m)². With a
mass-normalized eigenmode, the fraction of modal strain energy in the
mount is

    f = (K (root + offset × slope)² + Krot slope²) / ω².

Approximate extra modal decay by η f ω / 2 using the pitch-matched
angular frequency. This neglects off-diagonal damping and nonlinear
rubber behavior. η is an effective loss factor for the combined support.

Grid search K = 1, 3, 10, 30, 100, 300, 1000 kN/m and η = 0, 0.04,
0.16, 0.4. Minimize mean spectral error on the first 1.2 s of nine
training ranks per key with no pickup following. The selected pair
(300 kN/m, 0.16) reduced training error from 48.57% to 24.72%.
Dropping each key in turn from the grid objective still selected
300 kN/m. The selected loss was 0.4, 0.16 and 0.4 respectively.
The full training mean at 0.4 was 24.77%. These are coarse model
estimates. Inherited key-specific hammer and pickup parameters remain.

For the six-second held-out comparisons decompose each modal tip into
rigid displacement (root + tine length × slope) and bending. The
hammer sees the full motion in every case. Before converting to voltage,
subtract a fixed share of projected rigid displacement in both planes.
Zero, half and full following are sensitivity checks only. Common
translation of the entire harp would cancel automatically. No physical
rail motion can be inferred uniquely from these direct recordings.

| Key | Original geometry | Fitted, 0% | Fitted, 50% | Fitted, 100% | Original → fitted rigid/bending RMS |
| --- | ---: | ---: | ---: | ---: | ---: |
| E1 | 43.25 | 25.17 | 25.12 | 25.04 | 1.31 → 0.04 |
| F1 | 45.64 | 27.59 | 27.34 | 27.17 | 1.34 → 0.04 |
| A2 | 45.21 | 30.47 | 30.56 | 30.66 | 2.51 → 0.05 |

Spectral values are median errors (%) over 21 withheld strikes per key.
RMS ratios are medians over the first 200 ms. Pooled, 56/63 spectra and
50/63 attacks improved with the fitted mount at zero following. Only
5/63 spectra beat the earlier fitted model from before the geometry
study. Full following beat zero following on 31/63 fitted strikes.

The output includes grid.json, per-key modes, scores, phase and energy.
The mode order in Handoff.Modes matches the corresponding mode array.
Energy at the transition to free response is normalized to the initial
hammer kinetic energy. For damped angular frequency ω and decay d use
(v² + (ω²+d²)q²)/2 for each unit-mass mode. Sum both planes. The
non-tine group contains mixed, bar and support modes. The rigid and
bending displacement components are correlated and are not energy shares.

For E1 and F1 the solver allows recontact until 20 ms. A2 switches at
separation (1.73–4.60 ms), so its energy cannot be compared at equal
time. Median shares of the energy in tine-dominated modes held by the
fundamental changed from 45.57% to 69.89% (E1), 29.68% to 49.20% (F1)
and 96.42% to 98.01% (A2). The first overtone accounted for 30.08%,
50.40% and 1.92% respectively after fitting. These are simulated
mechanical energies, not measured harmonic levels. All 126 energy
checks had remaining hammer plus modal energy below launch energy.

### Full Rhodes keyboard panel

    go run ./cmd/studies struck rhodes-panel "$MEASUREMENTS" "$MK2" "$JRHODES_MONO" "$NEW_CSV"

Use the eti-measure CSV, Kahn directory with notes.tsv and prepared
fit/*.raw recordings, and the original jRhodes3d-mono FLAC directory.
The CSV labels the 73 ETI keys (MIDI 28–100, C4 = 60) and counts
independent takes by source. The split uses pitch alone. Hold out one
key per three consecutive semitones, rotating the position each octave.
This reserves four keys per complete octave and two per pitch class.
Both endpoints and the three initial research keys stay in calibration.

For future cross-key fits use the nine etiTrain[2] ranks on each of
49 calibration keys (441 strikes), retaining the 21 ranks outside
jointDense for comparisons with earlier studies. The other 12 ranks
are available for development. Exclude all 42 ranks on each of the 24
whole-key test notes from optimization, including local calibration.
The held-out keys apply to new fits. Previous exploratory work already
used some of these recordings. Keep the two outside instruments separate
and weight keys equally within each instrument regardless of take count.

The descriptive T20 column excludes recordings ending above −20 dB
relative to opening RMS. Modulation is the residual variation around
the late decay slope. The last columns flag limited durations and source
coverage. Use only observed audio for short takes. Keep peak ranks
within keys because of recording level changes.

### First shared CMA-ES pilot

Use the same private ETI archive and decoder, with new output paths
outside the repository. The first step saves band measurements only.

    go run ./cmd/studies struck rhodes-pilot-data "$ZIP" "$TARGETS"
    go run ./cmd/studies struck rhodes-pilot "$TARGETS" "$PILOT_DIR"
    go run ./cmd/studies struck rhodes-pilot-check "$TARGETS" "$PILOT_DIR/summary.json" "$CHECK_CSV"

Use the nine etiTrain[2] ranks on all keys. Only 441 strikes on 49 keys
enter CMA-ES. The 216 strikes on the other 24 keys are scored after
selection. Kahn and Learman are outside this first pilot. A fixed seed
of 7311, initial sigma 0.28 and six generations of 11 candidates gave
66 evaluations. The initial setting remains eligible. The fit took
25.9 s locally excluding decoding and the finer mesh check.

This is a new keyboard-wide starting model. Use vertical bending only,
12 elements per beam, spring mass proportional to exposed tine length,
and approximate bar length 1.53 times tine length outside the measured
drawing estimates. Interpolate tine lengths geometrically between E1,
A2 and E7. Distinguish the three [patent stock groups](https://patents.google.com/patent/US3644656A/en)
at MIDI 53 and 81. Use an early twist in the middle and approximate
the treble working section as flat, narrower stock. Determine the
fundamental by mass-weighted overlap with the clamped beam shape.
Uniformly scale modal frequencies to the nominal MIDI fundamental
before rendering. The unscaled pitch errors remain in the check CSV.

Eleven shared variables govern spring load and position, suspension
stiffness and loss, hammer hardness and width, strike position, effective
pickup clearance, its pitch dependence, offset and damping. The rank
proxy spans 0.01 to 1 in log speed. The clearance, hardness and damping
laws reference A2. Effective parameters are model units. No per-key
optimization or observed pitch correction enters the fit.

Compare 38 triangular bands up to 12 kHz in five short attack frames,
three body frames and three later frames within 1.2 s. Each strike uses
its own opening RMS. Average the three RMS magnitude errors relative
to the recorded body norm (floor 0.25), multiplied by 100. Lower is
better. Values can exceed 100. This score differs from the earlier
six-second dense spectral error.

| Held-out band | Start, 48 elements | Fit, 48 elements |
| --- | ---: | ---: |
| E1–D♯2 | 44.06 | 41.02 |
| E2–D♯3 | 48.17 | 24.38 |
| E3–D♯4 | 40.31 | 25.38 |
| E4–D♯5 | 43.36 | 26.28 |
| E5–D♯6 | 75.64 | 44.43 |
| E6–D♯7 | 118.60 | 94.49 |

The 12-element test mean went from 61.29 to 42.64. With parameters
frozen, the 48-element check went from 61.69 to 42.66 and improved
21/24 key means and 169/216 strikes. The lowest band's attack score
worsened from 55.97 to 66.59. The four highest test keys were 245–446
cents sharp before pitch normalization. The pilot demonstrates transfer
of early spectral changes. Raw tuning, long decay and listening quality
remain unverified by this score.

### Register-dependent Rhodes fit

From the repository root, reuse the ETI pilot targets and fitted pilot.
Choose an output directory that does not yet exist.

```sh
go run ./cmd/studies struck rhodes-register-fit "$TARGETS" "$PILOT_DIR/summary.json" "$NEW_REGISTER_DIR"
```

The 24 parameters include five ordered [hammer hardness zones](https://rhodesmusic.com/rhodes-hammer-felt-kit-installation-procedure/),
four [spring groups](https://www.vintagevibe.com/products/fender-rhodes-tine-spring)
with ordered masses and independent positions, three effective
[tonebar length scales](https://patents.google.com/patent/US3644656A/en)
and eight shared controls. The construction groups are assumptions.
The fitted values are effective parameters, not measurements of the ETI instrument.

CMA-ES (seed 7324, 520 evaluations after initialization) uses 49 keys
at nine ranks on the 12-element mesh. Add 0.12 points per cent of mean
absolute natural pitch error against equal temperament (A4 = 440 Hz)
to the pilot's pitch-normalized 1.2 s spectral score. Freeze the best
parameters before scoring the 24 withheld keys at both mesh resolutions.
The 48-element results below compare with the fitted pilot.

| Held-out band | Pilot spectrum | Fit spectrum | Pilot MAE (cents) | Fit MAE (cents) |
| --- | ---: | ---: | ---: | ---: |
| E1–D♯2 | 41.02 | 37.72 | 33.16 | 48.74 |
| E2–D♯3 | 24.38 | 25.92 | 17.54 | 27.04 |
| E3–D♯4 | 25.38 | 24.42 | 43.85 | 23.82 |
| E4–D♯5 | 26.28 | 14.95 | 111.92 | 4.05 |
| E5–D♯6 | 44.43 | 23.44 | 193.48 | 3.72 |
| E6–D♯7 | 94.49 | 38.34 | 349.40 | 15.31 |
| All | 42.66 | 27.46 | 124.89 | 20.45 |

Spectral error fell on 19/24 key means and 155/216 strikes. The two
lowest bands lost tuning accuracy. A1 was 77 cents sharp. This check
does not establish long-decay quality or transfer to a second instrument.
See `comparison.csv` for individual strikes, `summary.json` for mesh checks,
`fit.json` for parameters and `training.json` for the evaluation history.

### Bass tuning audit

```sh
go run ./cmd/studies struck rhodes-bass-audit "$PILOT_DIR/summary.json" "$NEW_REGISTER_DIR/fit.json" "$NEW_REGISTER_DIR/bass-audit.csv"
```

For E1–D♯3, evaluate all 16 combinations of pilot and register spring
mass, spring position, mount stiffness and bar length. Average marginal
changes over all 24 switch orders (Shapley values). The four signed
columns sum to the change in cents. The four `abs_` columns sum to the
change in absolute error. Each key counts once because rank and gain
do not enter the free vibration calculation.

At 48 elements the eight held-out keys went from 25.35 to 37.89 cents
MAE. Mass contributed +7.43 cents, position +6.30, mount +0.07 and bar
length −1.26. The tuning residual jumps by 118.02 cents from G♯1 to A1
and 51.67 from A2 to A♯2. These are the two spring boundaries in this range.
The nominal tine lengths are identical between fits.

The final columns independently extend the tip by 1 mm or move the
clamp 1 mm into the existing taper, keeping spring distance from the tip
fixed. Across 24 keys the mean shifts were −31.18 and +5.17 cents.
A 96-element sensitivity check gave −31.22 and +5.22 cents and held-out
MAE of 25.97 and 38.69 cents. Individual clamp estimates vary with mesh
resolution. These are sensitivities of the assumed geometry, not estimates
of actual cutting or clamping errors.

### Tune by moving the spring

```sh
go run ./cmd/studies struck rhodes-spring-tune "$TARGETS" "$NEW_REGISTER_DIR/fit.json" "$NEW_REGISTER_DIR/spring-tune.csv"
```

Keep all four spring masses and the other fitted mechanical properties
fixed. Use the continuous geometric interpolation of exposed lengths
through E1, A2 and E7, dropping the pilot's isolated F1 length override.
This changes both length and spring position on F1 only. Bar lengths
stay unchanged. The [service manual](https://www.fenderrhodes.com/service-manuals/1979/ch5.html)
describes tuning by moving the spring. Assume the register fit's 78–96%
of exposed length for the center of the point mass. Actual coil dimensions
and travel on this instrument are unknown.

For each key, scan eight intervals and bisect sign changes in natural
pitch error relative to A4 = 440 Hz equal temperament. Keep the smallest
absolute residual evaluated on the 48-element mesh. No recordings enter
this step. Recheck the resulting positions at 96 elements without retuning.
Compare spectra on the 48-element mesh with the same pitch normalization
and 1.2 s windows on both sides. Each of the nine ranks repeats the key's
natural pitch result. Lower scores are better.

| Keys | Original MAE (cents) | Tuned MAE | 96-element MAE | Original spectrum | Tuned spectrum |
| --- | ---: | ---: | ---: | ---: | ---: |
| All 73 | 20.521 | 0.126 | 0.737 | 29.021 | 29.187 |
| Held-out 24 | 20.446 | 0.352 | 1.108 | 27.465 | 27.554 |
| Held-out bass 8 | 37.888 | 1.056 | 2.561 | 31.819 | 31.695 |

71 keys reached 0.001 cent tolerance at 48 elements. A1 and A♯1 hit the
outer stop at +8.45 and +0.75 cents (+11.46 and +2.86 at 96 elements).
Only 9 of 24 held-out key means improved spectrally. The test measures
mechanical tuning feasibility separately from pitch-normalized timbre.

### Joint fit with automatic spring tuning

```sh
go run ./cmd/studies struck rhodes-decay-data "$ZIP" "$NEW_DECAY_TARGETS"
go run ./cmd/studies struck rhodes-tuned-fit "$NEW_DECAY_TARGETS" "$NEW_REGISTER_DIR/fit.json" "$NEW_TUNED_DIR"
```

Use the ETI archive and decoder from the pilot. The longer targets keep
the pilot's opening normalization, bands and first 11 frames. Append
4096-sample frames starting at 1.5, 2.5 and 4 seconds. Require complete
frames for every strike. The four equally weighted spectral terms are
attack, body, early tail and late tail. Add 0.12 times mean absolute
natural tuning error in cents. As before, the spectral render scales
frequencies to nominal pitch so the separate tuning metric matters.

Use the automatically tuned register model as the initial point and
control. At every evaluation, solve the spring position separately for
each key on the current mesh before hammer contact. Keep the four masses
fixed. The inherited SpringLocation array in fit.json is superseded by
the solver. See comparison.csv for the realized positions.

CMA-ES varies 20 shared parameters. Eight describe ordered hammer
hardness, contact width, strike location and force exponent. Five set
three effective tonebar lengths, support stiffness and loss. Five control
pickup clearance and its pitch dependence, offset, pole width and flux
concentration. Two set the decay rate at A2 and its pitch dependence.
This is a joint search, so parameter changes alone cannot identify
individual causes. The pickup uses an approximate nonlinear flux law.

Seed 7325, 20 generations of 12 candidates, 12 elements, 49 training
keys at ranks 1, 21 and 42. Freeze the winner before comparing 48-element
renders at all nine ranks on all 73 keys. Solve the positions again at
48 elements and reuse them unchanged for a 96-element pitch check.

| Held-out metric, 48 elements | Automatic tuning control | Joint fit |
| --- | ---: | ---: |
| Attack | 41.77 | 39.17 |
| Body | 22.00 | 23.13 |
| Early tail | 18.89 | 21.78 |
| Late tail | 13.29 | 16.52 |
| Natural MAE (cents) | 0.35 | 0.39 |
| Combined objective | 24.03 | 25.20 |

On the 49 training keys, the objective at the three search ranks improved
from 35.09 to 33.81 at 48 elements, while the other six ranks worsened
from 21.57 to 22.87. On withheld keys, the four-window spectral average
improved on 84/216 strikes and 10/24 key means. Rank 42 improved from
27.36 to 23.91 and won 19/24 pairs. Every other rank lost on average.
All eight withheld key means in E3–D♯5 worsened. The fitted A2 decay
coefficient rose from 0.176 to 0.258 and the support loss from 0.345 to
0.462. These changes coincide with larger late errors. A1 and A♯1 still
hit the outer spring stop. At 96 elements the joint fit's held-out pitch
MAE was 1.21 cents. Retain the previous automatically tuned control.

### Damping and pickup diagnostic

Use a fresh private directory and the same nine ranks as the spring test.
The control reads the previous register parameters with automatic tuning.
No parameter search or new sound bank is involved.

```sh
go run ./cmd/studies struck rhodes-damping "$ZIP" "$AUDIT"
go run ./cmd/studies struck rhodes-damping-check "$AUDIT/tracks.csv" "$AUDIT/rates.csv"
go run ./cmd/studies struck rhodes-damping-control "$NEW_REGISTER_DIR/fit.json" "$AUDIT/control.csv"
go run ./cmd/studies struck rhodes-damping-summary "$AUDIT/rates.csv" "$AUDIT/control.csv" "$AUDIT/keys.csv"
```

Measure 400 ms Hann windows every 100 ms from center 0.4 to 3.8 s.
Use opening RMS per strike. Integrate 21 bins (about 15 Hz) around
each of the first three harmonics of the observed pitch. Reject a
peak near the edge or energy less than ten times either nearby skirt.
Track isolated peaks above 300 Hz separately using etiFollow. The
−60 dB sentinel includes failed detections. Fit straight lines in dB
only for complete windows above −45 dB, early 0.4–1.2 s and late
1.6–3.8 s. Positive rates mean faster decay. NaN means unavailable.
Peak rank is a proxy for strike strength. A constant gain change cancels
within a strike. Filtering, denoising and pickup distortion remain.

For each key subtract the median rate of ranks 1, 6, 11 from the median
of 31, 36, 42, requiring at least two valid observations per side. Take
medians over keys. Trace the same contact event before and after the
existing nonlinear pickup at 48 elements. The following contrasts are
in dB/s. Counts denote eligible recording, motion and pickup keys.

| Range | Time | Recording | Tine motion | Pickup | Counts |
| --- | --- | ---: | ---: | ---: | --- |
| E1–D♯4 | Early | −3.22 | 0.00 | −3.19 | 36/36/36 |
| E1–D♯4 | Late | −2.01 | 0.00 | −2.13 | 36/36/36 |
| E4–E7 | Early | +1.02 | 0.00 | −0.07 | 37/34/37 |
| E4–E7 | Late | +0.42 | 0.00 | −0.02 | 20/17/22 |

The register split describes the observed pattern. It is not a proposed
model breakpoint. All 36 lower keys had negative early contrasts and
26/37 upper keys had positive ones. Dropping ranks 1 and 42 gave −2.72
and +1.11 dB/s. Excluding E1 and F1 left −3.07 dB/s in the lower group.
Despite close lower-group medians, median absolute per-key disagreement
was 1.31 dB/s. The upper late result has limited coverage.

Across qualifying keys, H2 and H3 decayed 3.21 and 4.81 dB/s faster
than H1 early (51 and 50 keys) and 2.80 and 3.94 faster late (41 and
38 keys). These are medians of within-strike differences aggregated per
key. Pickup harmonics cannot identify separate mechanical loss rates.

Remove a quadratic trend from each complete fundamental envelope and
scan sinusoids from 0.9 to 3 Hz in 0.05 Hz increments. Require residual
RMS ≥0.2 dB and explained residual variance ≥60%. 11/517 strikes passed.
Only G♯1 and B1 repeated within 0.1 Hz on at least three ranks. Slower
beating and short attack modes are outside this check. Of 22 off-grid
tracks, 14 clustered near 8000.7 Hz on different keys at rank 1 only.
Treat these as possible interference. None of the other tracks supplied
a complete above-floor pair with the fundamental for a residual correlation.
This leaves tine–tonebar energy exchange unresolved. The results do not
justify a common amplitude-dependent mechanical loss across the keyboard.

### Separate mechanical loss and magnetic pickup identification

```sh
go run ./cmd/studies struck rhodes-staged "$NEW_REGISTER_DIR/fit.json" "$NEW_DECAY_TARGETS" "$AUDIT/rates.csv" "$STAGED"
go run ./cmd/studies struck rhodes-stage-loss "$STAGED/comparison.csv" "$STAGED/loss.csv"
```

Use a new private destination. Reuse the 48-element automatically
tuned control, nine ranks and whole-key split. Fit decay at 110 Hz,
its pitch exponent and the common support loss coefficient on 49 keys
by minimizing absolute log error against each key's median early H1
decay at ranks 6, 11 and 16. The mechanical rate in dB/s is
`20/ln(10) × (decay × (f/110)^slope + π f × support loss × strain fraction)`.
Low-level pickup output is a proxy for tine motion. The recordings
contain no direct mechanical measurements.

Freeze these coefficients and the rest of the mechanics. Replay identical
displacements through the inverse field and the finite grooved pole
described above. Each field receives 43 evaluations of the four-window
spectral score, varying displacement scale, pitch dependence and offset
on all nine training ranks. The groove clearance stays fixed. This is a
local search from the original settings. Flux interpolation and
differentiation use two samples of history for each separated frame.
Full replay reproduces the training scores of 39.5585 and 41.9926.

| 24 held-out keys, 216 strikes | Original | Separate inverse | Separate grooved |
| --- | ---: | ---: | ---: |
| Mean four-window error | 23.99 | 35.87 | 38.58 |
| Attack | 41.77 | 62.10 | 64.80 |
| Body | 22.00 | 43.66 | 47.23 |
| Early tail | 18.89 | 25.26 | 28.32 |
| Late tail | 13.29 | 12.46 | 13.98 |
| Upper 12 keys, four-window error | 21.49 | 43.99 | 44.00 |

The mechanical fit moved decay from 0.1756 to 0.1778, exponent
0.7500 to 0.7469 and support loss 0.3454 to zero. Median absolute
soft-strike H1 rate error fell from 2.04 to 0.55 dB/s on held-out
keys. Zero support loss also removes support damping from every other
mode. H1 alone proved inadequate for choosing this shared coefficient.
The original comparison changes both mechanics and pickup calibration.
Only the two separate fits isolate field geometry on identical motion.

On the 12 held-out upper keys, the median strong-minus-soft early H1
decay contrast was +1.28 dB/s, versus −0.16 for inverse and −0.10 for
grooved. Use the same rank groups as the damping audit. To check the
shape of the missing loss, divide the measured minus inverse contrast
by each predictor on 25 training keys from E4 to E7. Take the nonnegative
median ratio and evaluate on the 12 remaining upper keys. The support
predictor uses the original nonzero support contribution. This tests
the dependence across keys only. No correction enters the renderer.

| Upper contrast predictor | Median absolute error (dB/s) | Mean absolute error (dB/s) |
| --- | ---: | ---: |
| Inverse alone | 1.89 | 2.00 |
| Grooved alone | 1.67 | 1.89 |
| Inverse plus constant | 0.78 | 1.13 |
| Inverse plus pitch-dependent intrinsic term | 0.92 | 0.99 |
| Inverse plus support term | 1.16 | 1.30 |

The intrinsic term beats the support term by both metrics, but the
constant wins on median error. This small panel cannot distinguish
material loss from unmodeled transduction or other causes. Keep the
original model as reference.

### Mode-dependent damping and energy-dependent free decay

```sh
go run ./cmd/studies struck rhodes-modal-loss "$NEW_REGISTER_DIR/fit.json" "$NEW_DECAY_TARGETS" "$AUDIT/rates.csv" "$NEW_LOSS_DIR"
```

Use a new private destination. Hold the 48-element spring-tuned geometry,
hammer and original inverse pickup fixed. The original renderer remains
the control. No per-key loss parameters or changes to playback are used.

In stiffness-normalized coordinates the squared eigenvector components
give fractions of elastic energy. Sum these separately for tine bending
(T), bar bending (B), support translation (U) and support rotation (R).
They sum to one. For each mode use the linear amplitude decay rate

    d = a (f/110)^s T + b B + π f (u U + r R)

Here f is the rendered modal frequency in Hz. Fit the five shared
coefficients by six rounds of coordinate search on the four-window
spectral error over all 441 training strikes. The resulting values
(a, s, b, u, r) were (0.11421, 0.89, 1.02342, 1.0, 0.38948).
The translation loss reached its imposed upper bound. These are
effective simulation coefficients, not measured material constants.

Freeze that fit. After hammer separation only, let A be the modal
displacement envelope times angular frequency in simulation units.
Test additional loss proportional to tine strain energy using

    dA/dt = −(d + c A²) A
    c = energy × a (f/110)^s T²

Integrate the envelope exactly at 5 ms boundaries, interpolating
exponentially within each block. The handoff state sets amplitude.
No recorded level enters the equation. Choose energy from 0, 0.25, 1,
4, 16, 64 and 256 by mean absolute error in early strong-minus-soft
H1 decay contrast on the 25 upper training keys. Use the same groups
and floor as the damping audit. Apply the result across all 73 keys.
The best tested value was 256, the search endpoint. Training contrast
error fell from 2.057 to 1.996 dB/s. The optimum is unresolved.

| Held-out metric | Original | Mode-dependent | With energy term |
| --- | ---: | ---: | ---: |
| Four-window score | 23.99 | 23.32 | 23.09 |
| Attack | 41.77 | 38.49 | 38.44 |
| Body | 22.00 | 21.73 | 21.61 |
| Early tail | 18.89 | 19.04 | 18.76 |
| Late tail | 13.29 | 14.03 | 13.57 |
| Rank 42 score | 27.35 | 26.51 | 24.46 |
| Upper H1 contrast MAE (dB/s) | 1.97 | 1.97 | 1.89 |

Relative to the original, the linear fit improved 19/24 key means
and 134/216 strikes. The energy fit improved 20/24 and 143/216.
D3, E3, D♯5 and B5 regressed. The largest incremental gain was at
rank 42. Late spectral error rose in the lower half. Median upper
contrast across 12 withheld keys remained −0.03 dB/s versus measured
+1.28. This does not establish that amplitude-dependent material loss
explains the upper-register trend. The same ETI test keys have been
used across studies. Independent listening and transfer remain open.

See linear.json, selected.json and sweep.json for the fitted coefficients
and search results. comparison.csv contains scores per strike, while
contrasts.csv contains the measured and predicted rates per key and model.

### Listen to the mode-dependent damping comparison

```sh
go run ./cmd/studies struck rhodes-loss-listen "$ZIP" "$NEW_REGISTER_DIR/fit.json" "$NEW_LOSS_DIR"
```

Open [the local player](http://127.0.0.1:8147/). Put ncw-convert and
ffmpeg on PATH and point TMPDIR at a writable system-drive directory
with room to decode a full strike. Use the modal-loss directory with
linear.json and the positive energy fit in selected.json. The loopback
server renders on demand from the private ETI archive, using up to six
seconds of mono audio at 48 kHz. All 73 keys and 42 ranks are available.
F1 rank 41 is the starting example. The score tables cover nine ranks.

Press 1–4 to select the recording, original, mode-dependent or
energy-dependent signal. Web Audio starts all lanes together and ramps
their gains over 12 ms. R toggles the three model lanes between clean
audio and recording minus model. Space toggles playback. Click the
waveform or a spectrogram to seek. Drag across one to set a loop, or
edit In and Out in seconds. L toggles the loop. Full restores the
entire interval. Loop boundaries use a 6 ms blend.

Match the first 200 ms RMS of each signal and apply a shared peak ceiling
including the differences. No delay, phase or pitch correction is applied
to the recording beyond the usual onset trim. A residual may contain a
strong fundamental from imperfect alignment. Spectrograms share a
−90 to 0 dBFS scale with 8192-sample Hann windows below 600 Hz and
2048-sample windows above. Residuals have no separate normalization.

### Physical model capacity diagnostic

```sh
go run ./cmd/studies struck rhodes-substitute "$ZIP" "$NEW_REGISTER_DIR/fit.json" "$NEW_LOSS_DIR/selected.json" "$CAPACITY/analysis/listening" "$NEW_SUB_DIR"
go run ./cmd/studies struck rhodes-sub-listen "$NEW_SUB_DIR" "$CAPACITY/analysis/listening"
```

Open [the diagnostic player](http://127.0.0.1:8148/). Use the same
decoder setup and controls as the damping player. Listen with 1–7,
drag to loop and press R for differences. The existing 1152-mode
reference appears only for E1, F1 and A2. The recording is checked
against the archived take before including its 1152-mode fit.

This is a recording-assisted diagnostic. The instrument keeps its
existing mechanical parameters. Use ranks 8, 23 and 41 on the 24
panel keys and the three original listening keys. Keep the hammer
contact and the number of mechanical modes fixed. Join substituted
motion over 4 ms after separation. All steps retain previous changes.

1. Recording, onset trimmed and limited to six seconds.
2. Physical control with the energy-dependent damping fit.
3. Estimate the fundamental over 1.2 s. For other modes look for
   unique local maxima in the first 200 ms within 4% or 35 Hz,
   whichever is smaller, down to −50 dB relative to the strongest
   spectral peak. An output harmonic may be mistaken for a mode.
4. Estimate two initial quadratures per matched mode through the
   original static field on the first 200 ms. Use magnitude error plus
   0.35 times normalized waveform error. Preserve the baseline nonlinear
   envelope when changing the quadratures.
5. Freeze phase and excitation. Estimate one exponential rate change
   per matched mode from the first 1.2 s, keeping the total linear rate
   positive. No freely varying envelope or phase curves are used.
6. Search five widths and five flux concentrations with fixed offset,
   clearance and displacement on the same first 1.2 s.
7. Independent 1152-mode reconstruction fitted to the entire recording.
   This lane is excluded from prediction claims.

Use comparison.csv for the dense 4096-sample magnitude error through
12 kHz relative to the reference norm, times 100. Attack uses 512-sample
windows on the first 100 ms. Forecast scores the remaining audio after
1.2 s with opening normalization unchanged. This tests continuation
of each strike, not generalization to unheard strikes. Settings JSON
records the inferred quadrature factors, changes in decay and pickup
controls. Private float audio is level-matched in the player.

| Stage | Median full, 81 strikes | Attack | Forecast | Forecast, F1 rank 41 |
| --- | ---: | ---: | ---: | ---: |
| Physical | 29.47 | 32.38 | 40.36 | 91.08 |
| Frequencies | 28.93 | 32.57 | 39.75 | 92.80 |
| Excitation | 24.30 | 26.82 | 36.43 | 44.10 |
| Decay | 13.48 | 26.65 | 22.55 | 25.51 |
| Pickup | 12.69 | 24.40 | 19.83 | 21.61 |

The last step beat the physical control on 60/81 continuations.
On the original nine strikes the median continuation error actually
rose from 23.19 to 28.49 at the decay step. The inferred linear
fundamental rates varied by more than a factor of two across ranks
on 16/27 keys. The selected pickup settings differed across ranks
on 19/27 keys. These adjustments can absorb errors in other mechanisms.
They should not be read as measurements of hardware or exported as
a playable bank.

### Rhodes phase and pitch diagnostic

Use the substitution outputs above and a fresh output directory.

```sh
go run ./cmd/studies struck rhodes-phase-audit "$NEW_SUB_DIR" "$CAPACITY/analysis/listening" "$NEW_REGISTER_DIR/fit.json" "$NEW_LOSS_DIR/selected.json" "$NEW_PHASE_DIR"
go run ./cmd/studies struck rhodes-phase-listen "$NEW_SUB_DIR" "$CAPACITY/analysis/listening"
```

Open [the phase player](http://127.0.0.1:8149/), select a model
and drag a loop. R plays the direct difference and P plays the
difference after tracking the recorded fundamental. Repeat the
active shortcut to return to the model. The correction leaves the
first 200 ms intact. It rotates narrow bands around harmonics 1–12
below 12 kHz by the harmonic number times the fundamental phase
error, tapering through gaps. It uses the recording throughout
and cannot predict the phase of a new strike.

- pitch.csv estimates frequency from a 60 ms phase difference
  using 160 ms Hann windows every 10 ms. Weak or implausible
  fundamental estimates are excluded.
- coherence.csv compares harmonic phase drift over 100 ms before
  and after removing the corresponding fundamental drift.
- residual.csv compares sustained RMS errors relative to the
  recording in dB. The fixed control holds the first usable phase
  correction constant. It tests a phase offset at harmonic lines.
- glide.csv compares pitch at 0.30–0.60 and 1.00–1.30 seconds.
  Fit one slope against the change in predicted tine energy,
  withholding all ranks of the evaluated key. Compare absolute
  error with the zero-glide prediction.

### Bass mechanisms across hard strikes

Run the private Go studies from the repository root with ncw-convert
and ffmpeg on PATH. Use absolute paths and a fresh LOW_ROOT on the
system drive. Preparation caches about 600 MiB of private audio in
LOW_ROOT/audio. Each study creates new CSV files exclusively.

```sh
export LOW_ROOT="$HOME/.cache/keys-study/eti-roads/low-panel"
LOW_ZIP="$ZIP" LOW_REGISTER="$NEW_REGISTER_DIR/fit.json" LOW_LOSS="$NEW_LOSS_DIR/selected.json" \
  go test ./internal/study/struck -run '^TestLowPrepare$' -count=1 -timeout 30m
go test ./internal/study/struck -run '^TestLow((Hammer|Coupling|Pickup|Polar)Study|HammerFit)$' -count=1 -timeout 30m -v
unset LOW_ROOT
```

Use all MIDI keys 28–51 and eight upper controls (52, 55, 66, 69,
77, 80, 88, 91). Take ranks 6, 12, 18, 24 and 30–42. Reserve the
existing whole-key test split and ranks 18, 32, 35, 38 and 41.
Of the 312 hard bass strikes, 144 train, 72 hold out only the key,
64 only the rank and 32 both. Upper controls never train. The
holdouts apply to these new experiments. Earlier studies used the
same instrument and some of these recordings.

The baseline uses 48 elements, automatic spring tuning and the
selected modal loss law. Match RMS once over the first 200 ms
per strike. This cancels constant recording gain. Rank is a proxy
for impact speed. Filtering or denoising in the source can still
affect the lowest partials.

- polar.csv tests the forecast of complex H1 from 0.4–3.2 s to
  3.4–5.9 s. Compare one damped oscillation, two with a common
  frequency split and two with different losses at equal frequency.
  Fit initial conditions from each opening and select the shared
  differences on hard training strikes. Require tail H1 above
  −45 dB relative to the opening. Predicting zero scores 1.
- pickup-screen.csv tests shared clearance, offset, pole width and
  flux concentration on identical mechanical trajectories. Require
  a 2% reduction in mean four-window score and improvement on a
  majority of training keys before refining a shared parameter.
  If no probe qualifies, pickup.csv repeats the baseline as trial.
- bands.csv integrates power in 8192-sample Hann windows from 25 Hz
  to 12 kHz. Group H1, H2–5, H6 and higher, and remaining bins.
  Each nominal harmonic has half-width min(0.32 f0, 12 Hz + 1.2%
  of harmonic frequency). Tuning drift and leakage can contribute
  to between-harmonic energy. Times are window starts in seconds.
- hammer.csv tests contact stiffness and recontact. hammer-fit.csv
  sweeps one global stiffness multiplier from 2^−3 to 2 in half
  octaves using mean attack error on hard bass training strikes.
  Body and early tail use 0.1–0.385 s and 0.5–1.185 s.
- coupling.csv compares the baseline with ±5% tonebar length and
  support stiffness multiplied or divided by 1.2. Retune the spring
  after each change. Modal strain envelope shares exclude cross terms
  and cannot measure instantaneous energy transfer.

#### Bass results

On the 168 withheld hard bass strikes, the shared 0.2 Hz split
reduced median complex forecast error from 1.311 to 0.988. Only
90/168 forecasts beat predicting zero. No pickup probe reduced the
training score. Shortening tonebars by 5% reduced training error
2.25%, but increased the four-window score from 25.71 to 25.79
when both key and rank were withheld and from 15.98 to 25.53 on
hard upper strikes.

The attack-only fit selected a stiffness multiplier of 0.177.
Across the 84 withheld hard strikes per bass octave, mean attack
error fell from 56.33 to 28.41 on E1–D♯2 (83 wins) and from
26.92 to 25.37 on E2–D♯3 (30 wins). Across both octaves mean
body error rose from 21.69 to 23.87 and early tail error from
19.90 to 22.70. Hard upper attack error rose from 22.74 to 45.18.
Keep the original hammer. This multiplier can absorb errors in
excitation and transduction.

Median model minus recorded band levels at 4 s in dB relative to
the opening, for ranks 39–42 with key or rank withheld (24 each).

| Register | H1 | H2–5 | H6+ | Between |
| --- | ---: | ---: | ---: | ---: |
| E1–D♯2 | −6.82 | +1.89 | +8.67 | +2.23 |
| E2–D♯3 | +0.14 | +0.92 | −5.86 | +0.32 |

In the lowest octave all 24 had deficient H1 and excess H6+.
The median per-strike bias in the H6+ to H1 ratio was +17.70 dB,
independent of opening normalization. Combining H6+ with the
between-harmonic bins still gave +8.64 dB excess in that octave.

The modeled hammer and spring groups both change after A2. Across
held hard strikes, the softer hammer improved 110/126 attacks through
A2 and 3/42 above A2 within the bass panel. The shared boundary
limits attribution to the hammer alone.

### Bass contact, spring and velocity sensitivity

Reuse the prepared private panel. The sweep writes physics.csv and
the report writes physics-summary.csv. Both refuse to replace files.

```sh
export LOW_ROOT="$HOME/.cache/keys-study/eti-roads/low-panel"
go test ./internal/study/struck -run '^TestLowPhysicsStudy$' -count=1 -timeout 30m
go test ./internal/study/struck -run '^TestLowPhysicsReport$' -count=1
unset LOW_ROOT
```

Evaluate a control and 25 independent changes on all 544 strikes.
Select by mean four-window score on 144 hard training strikes. Use
the 168 hard bass validation strikes for transfer, plus the 48 held
lower ranks and all 136 upper controls. In the report low and next
split the hard bass validation set at E2, loud restricts to ranks
39–42. Groups overlap. H1 and H6+ scores are median signed errors
at four seconds. Balance is the median error of the within-strike
H6+ to H1 ratio. Very weak harmonics can give large dB errors.

- Backing adds a linear elastic deformation in series with local
  indentation. In reference units solve d = q + c q^1.6 for q.
  Use q for local force and patch growth and the original total
  closing velocity for the loss factor. The coefficient c is a
  dimensionless sensitivity parameter.
- Mass varies by ±10%. Rotary inertia adds J times the outer product
  of the beam slope shape, with J = mass times squared radius of
  gyration (1 or 2 mm). Retune the spring, recording the raw pitch
  error before common time scaling. These radii are assumptions.
- Position changes by ±3 or ±6 percentage points of tine length.
  Vary contact half-width at reference indentation by a factor
  of 0.5, 1.5 or 2, or use 3 or 6 mm across the register.
- Vary the log-speed slope by ±25% keeping rank 42 fixed, or
  multiply every launch speed by 0.70, 0.85, 1.15 or 1.30.
  Telik §4.2 describes peak-level grouping and an interface gain
  change after the first two keys. Compare level differences from
  rank 30 within each key, before opening normalization. Peak uses
  the first 4.17 s and RMS the first 200 ms. The measurements do
  not determine actual hammer speed.

Backing c = 2 won on training (25.62 to 23.35). On held hard bass
the score fell from 25.67 to 23.59, with attack 41.63 to 26.77,
body 21.69 to 23.09 and late decay 19.47 to 22.44. The upper hard
score rose from 15.98 to 19.07. On 24 loud lowest-octave strikes
23 attacks improved and all 24 late scores worsened. Mean simulated
higher tine mode energy at separation fell from 14.1% to 1.3% of
incoming hammer energy while the H6+ to H1 bias stayed near +18 dB.

Moving contact toward the root by 6% or reducing launch speed by
30% reduced that bias to +8.36 or +9.27 dB. Both worsened scores
across the full held hard bass set. These are exploratory subgroup
findings. Keep the existing playable model and rank curve.

### Isolating harmonics produced by the Rhodes pickup

Reuse the 544-strike private panel. Each command creates new CSVs.
The field and isolation studies can run independently before the report.

```sh
export LOW_ROOT="$HOME/.cache/keys-study/eti-roads/low-panel"
go test ./internal/study/struck -run '^TestLow(FluxIsolation|FieldStudy)$' -count=1 -timeout 30m
go test ./internal/study/struck -run '^TestLowFluxReport$' -count=1
unset LOW_ROOT
```

flux-isolation.csv compares simulated tip displacement, the derivative
of a linear flux map (velocity proxy), full nonlinear pickup voltage,
the same pickup driven only by the fundamental, and the recording.
Use the fundamental's own state at separation, its existing loss law
and its original projection. Compare H6+ to H1 in dB using the bass
panel bands. difference_h6_db measures H6+ power in the waveform
difference relative to the full modeled voltage's H6+ power. This
includes cross-products. The six windows start after contact.
Excursion is peak absolute modeled displacement divided by the
model gap scale. It is dimensionless. flux-motion.csv pools by group
and window. The recordings contain no isolated tip displacement.

flux-fields.csv holds mechanics fixed. Gap −1 is the original study
control, 0 the recalibrated inverse field, and positive values the
grooved face clearance in inches. Use the existing surface integral
with two illustrative spacings from [US4040321A, Fig. 7 and description](https://patents.google.com/patent/US4040321A/en).
The recorded pickup geometry is unknown. The [DAFx Rhodes model,
§5.4](https://www.dafx.de/paper-archive/2017/papers/DAFx17_paper_79.pdf#page=4)
motivates using a field map and flux differentiation. For normalized
field F, test F itself and tanh(s F)/tanh(s) for s = 1 or 2 before
differentiation. This [anhysteretic approximation](https://www.mdpi.com/1996-1073/16/9/3908)
tests compression of the flux proxy. It omits hysteresis, magnetic
back action, the return path and the electrical load.

For each of nine field settings, minimize mean four-window score
on 144 hard training strikes. Search shared displacement scale, its
pitch exponent and offset using the initial setting, nine starts and
four rounds of coordinate refinement. Offset is relative to the
groove edge for finite poles. Compare the same groups in
flux-summary.csv. Lowest and next refer to ranks 39–42 only. The
absolute balance statistic takes the absolute error per strike before
the median. Strong and weak excursions can have opposite signed errors.

At 4 seconds the fundamental alone reproduced the model H6+ to H1
ratio within 0.1 dB on all 168 held hard bass strikes. On the 24
strongest lowest-octave validation strikes the median full model
ratio was +18.10 dB against −0.83 dB recorded. The median paired
bias was +17.70 dB. The simulation establishes where it creates
harmonics. It cannot identify the real pickup from voltage alone.

| Field without saturation | Hard bass score | Hard upper score | Loud lowest octave H6+ to H1 bias |
| --- | ---: | ---: | ---: |
| Control | 25.67 | 15.98 | +17.70 dB |
| Recalibrated inverse | 23.66 | 21.50 | +14.92 dB |
| Grooved 0.030 inch | 29.52 | 20.32 | +6.70 dB |
| Grooved 0.060 inch | 38.20 | 34.71 | −1.37 dB |

Static saturation increased hard bass error for every matched field.
The recalibrated inverse improved 106/168 held hard bass strikes and
21/32 with both key and rank withheld. Keep the original instrument
given the upper-register regression and remaining bass bias.

### Finite tine, magnetic return path and Stage loading

Reuse the private bass panel. Run from the repository root with fresh
output names. The first two studies are independent. LoadedFields
reads volume-full.csv, then the report reads both sets of results.

```sh
export LOW_ROOT="$HOME/.cache/keys-study/eti-roads/low-panel"
go test ./internal/study/struck -run '^TestLow(Volume|Circuit)Study$' -count=1 -timeout 20m
go test ./internal/study/struck -run '^TestLowLoadedFields$' -count=1 -timeout 20m -v
go test ./internal/study/struck -run '^TestLowCircuitReport$' -count=1
unset LOW_ROOT
```

All fits use 144 hard training strikes and the previous mechanical
baseline. Compare 168 held hard bass strikes, including 32 with both
key and rank held out. The same ETI recordings have been used in
earlier studies. The eight upper keys and lower ranks are controls.

**Magnetics.** volume-full.csv compares the calibrated point inverse
control with the nominal full tine at clearances 0.030 and 0.060 inch.
Use the modeled length for each key, 0.060 inch diameter and linear
swage to 0.100 inch over the half inch at the root. Approximate the
whole volume as translating with the tip. Use cylindrical quadrature
over radius squared, azimuth and log axial distance. The field is
either an inverse squared distance proxy or the axial component from
the grooved pole above, including the off-axis chord integral.
The first 0.4 inch has the densest quadrature and lookup spacing.

The [coil perturbation energy relation, eq. 1.8](https://dvh.physics.illinois.edu/theses/yanoff.pdf#page=14)
motivates a first-order proxy with linear susceptibility and proportional
drive and sensing fields. Normalize the volume integral of squared
field to peak 1 to obtain P. With a fixed magnetomotive force F, return
reluctance R and leakage permeance G, total flux is proportional to
F (G + P)/(1 + R (G + P)). After subtracting the static part and
normalizing, use P (1 + beta)/(1 + beta P). Test beta 0, 0.5 and 2.
This is a lumped, one-way approximation. It omits self-consistent field
redistribution, hysteresis, eddy currents and force feedback. Use the
same three global calibration parameters and search as the point
study. Select one setting per field family before connecting the load.

**Electronics.** Telik §4.2 reports full volume and Bass Boost at noon.
Section 4.3 describes a steep 35 Hz high-pass. The exact taper, wiring,
component values and digital edit are unknown. Assume the
[73-key series/parallel circuit](https://medias.audiofanzine.com/files/rhodes-keyboard-instruments-service-manual-470656.pdf#page=68)
with one group of four and 23 triples, identical uncoupled coils
and 180 ohms per coil. Total resistance is 1425 ohms. Opening RMS
matching cancels the source voltage division. Sweep total inductance
0.3, 0.6 and 0.9 H. [David Morrin's Stage 88 measurement and control notes](https://sites.google.com/site/davidmorrinoldsite/home/trouble/trouble-keyboards/rhodes)
give an order of magnitude on a different instrument. Use a series
bass control (0, 10 or 50 kΩ shunted by 47 nF) feeding a 10 kΩ
volume load. See [Stage control values](https://retrolinear.com/stage-piano-controls.html).
The 10 kΩ case is an intermediate sensitivity test. Zero bypasses the
bass network. Ignore cable capacitance and assume high input impedance.
Use bilinear filters on continuous renders and test a separate fourth-
order Butterworth approximation to the high-pass, on and off.

loading.csv and loaded-*.csv each contain 20 conditions per strike.
Zero inductance denotes a disconnected network. windows-*.csv stores
six sustain windows for three representative conditions. Group them
using the original displacement-to-gap ratio so identical windows
stay together across models. circuit-summary.csv contains mean spectral
scores and median H6+ to H1 ratio errors at four seconds.
circuit-excursion.csv gives signed and absolute median errors by lower
bin edge. Repeated windows are correlated.

| Model | Held hard bass | Hard upper | Lowest octave ranks 39–42 bias |
| --- | ---: | ---: | ---: |
| Original | 25.67 | 15.98 | +17.70 dB |
| Calibrated inverse | 23.66 | 21.50 | +14.92 dB |
| Finite inverse, 0.060 inch | 25.37 | 20.19 | +14.94 dB |
| Finite groove, 0.060 inch | 37.61 | 49.75 | +12.43 dB |
| Calibrated inverse with training-selected load | 23.27 | 19.03 | +15.01 dB |

All finite field families favored zero added return reluctance in
training. Among electrical tests the minimum occurred at the 0.9 H
boundary with bass network bypassed and high-pass enabled. This does
not identify the recorded electronics. The loaded inverse scored 22.96
on the double holdout versus 25.71 originally. Its median signed bias
across the six windows still ran from −25.47 dB below 0.5 excursion to
+9.40 dB at 4 and above. Keep the original instrument unchanged.

### Joint identification of pickup shape and tine excursion

Use the same 544 private strikes. These Go studies create a fresh
identification-paired directory under LOW_ROOT and refuse replacement.

```sh
export LOW_ROOT="$HOME/.cache/keys-study/eti-roads/low-panel"
go test ./internal/study/struck -run '^TestLowIdentify$' -count=1 -timeout 20m -v
go test ./internal/study/struck -run '^TestLowIdentifyReport$' -count=1
unset LOW_ROOT
```

**Observation.** Use 8192-sample Hann windows centered every 200 ms
from 0.3 to 5.7 s at 48 kHz. Locate a common pitch within ±80 cents
using H1–5 only. Integrate separate harmonic powers through H12.
Stop at the end of the audio or when combined H1–5 falls below −45 dB
relative to opening RMS. All 408 bass and 126 of 136 upper strikes
had ten opening windows and at least one later window. frames.csv
stores raw file amplitudes, ratios, physical control excursion, the
early exponential fit extrapolated in time and a separate nearest
single-frame estimate which may jump branches.

**Within-key comparison.** cross.csv pairs each hard bass observation
with another rank on the same key at least 0.6 s away. Donors exclude
ranks reserved for validation and can be on a held key. This checks
common trajectories within keys, not transfer to unseen keys. Match
on H1 level, combined H1–5 level, or the unit vector of H1–5 RMS
magnitudes. Keep common windows with both level mismatches ≤0.5 dB
and shape distance ≤0.1. Compare H6–12 RMS divided by H1–12 RMS.
matched.csv reports mean absolute error times 100. Same-time uses
the shape donor at the target time. The 4,467 paired windows are
repeated observations of 168 held strikes.

Across those windows, errors were 4.00 for H1, 0.54 for H1–5 level,
0.28 for shape and 7.43 for same-time. The within-key comparisons
cancel a fixed gain change between keys. Shape is also insensitive to
constant gain within a strike. On all 84 held hard strikes in E1–D♯2,
H1 rose between 0.3 and 4.1 s while combined H1–5 fell. Median changes
were +6.84 and −4.30 dB. A rise in electrical H1 alone cannot identify
growth in mechanical energy.

**Identification.** For displacement x use flux proportional to
(1 + (offset + x)²)^−p. Project sinusoidal motion onto harmonics and
differentiate to predict voltage magnitudes. Fit 104 shared exponent
and offset combinations (kernel.csv) by minimizing squared error in
unit H1–5 magnitudes on 144 hard training strikes. For each strike
search log initial amplitude in steps of 0.02 and exponential loss
from 0 to 2 per second in steps of 0.02, using centers 0.3–2.1 s.
The selected p was 0.75 and offset 0.4. The control uses p = 1 and
the original offset. Amplitude is relative to each kernel's field
width. It cannot be converted to measured tine displacement from
these recordings. The fixed-field estimates are directly comparable
with the simulated control on the same assumed scale.

**Forecast.** In forecast.csv, physical uses the original mechanical
handoff and nonlinear damping envelope in the same sinusoidal
projection. The inferred methods see the opening of each test strike.
The predicted methods see only key and rank at test time. Fit log
starting amplitude and loss by separate linear regressions on key
and rank with an intercept, using hard training strikes only. Clamp
predicted loss at zero. Persistence repeats the last opening spectrum.
The score is 100 times RMS Euclidean distance between unit vectors
of H1–12 magnitudes for centers from 2.3 s onward. This is a harmonic
shape diagnostic, distinct from the broadband four-window score.
High-band error uses only the difference in H6–12 RMS share. No
H6–12 measurements enter fitting. summary.csv reports strike medians.

| Method | Held hard bass | Key and rank held | Lowest octave ranks 39–42 | Hard upper |
| --- | ---: | ---: | ---: | ---: |
| Physical control | 22.75 | 22.15 | 42.89 | 1.66 |
| Original field, inferred motion | 14.85 | 15.27 | 22.49 | 1.24 |
| Fitted field, inferred motion | 20.44 | 22.37 | 27.49 | 0.95 |
| Original field, predicted motion | 22.28 | 20.15 | 30.31 | 17.80 |
| Fitted field, predicted motion | 26.20 | 25.70 | 31.73 | 16.45 |

The original field with inferred motion improved 149/168 held hard
bass strikes, including 24/24 loud lowest-octave strikes. For those
24 the median estimated initial excursion was 2.89 versus simulated
4.34 and loss 0.20 versus an effective 0.138 per second. The fitted
field did better for high-band share alone on this subset (7.36 vs
10.08, control 24.32). Neither field uniquely identifies mechanics.
The key/rank regressions extrapolate poorly above the bass register.
Keep these estimates out of the playable model.

### Frozen pickup and mechanical calibration

Run with the prepared private panel. The slope diagnostic reads the
previous identification-paired/forecast.csv. The joint fit recomputes
training targets from audio and requires a fresh joint-motion directory
name (the test creates it). Outputs are parameters.csv and scores.csv.
See the [displacement audit](low-scaling.md) for units and assumptions.

```sh
LOW_ROOT="$HOME/.cache/keys-study/eti-roads/low-panel" go test ./internal/study/struck -count=1 -v -run '^Test(Low(DampingSlopes|Transfer|Scale|JointMotion)|JointSearch)$'
```

Within each key take the median pairwise slope of effective loss
from 0.3 to 2.1 s against rank, spanning at least four ranks. Across
the 12 lowest keys the median held slope was 0.00125/s per rank
inferred vs 0.00446 simulated. Six keys rose, three tied and three
fell in the inversion. For MIDI 40–51 all twelve rose, with median
0.00873 inferred vs 0.00497 simulated. The inversion grid steps by
0.02/s and rank only orders strikes. The data give limited support
for a single stronger dependence on amplitude across the bass.

Fit on 144 hard training strikes using the original field and H1–5.
Minimize the root mean across strikes of squared log excursion error
at 300 ms plus mean squared log change error at nine later centers
through 2.1 s. Use a bounded coordinate search in log2 multipliers
down to 1/64 octave. The linear tine rate spans 0.25–4, its quadratic
coefficient 0.125–8, launch speed and hammer inertia each 0.5–2.
Recompute contact for each evaluation. The contact force coefficient
and displacement reference stay fixed as inertia changes. Initialize
the joint search from the damping fit. These are local solutions.

| Fit | Linear | Quadratic | Speed | Mass | Training error |
| --- | ---: | ---: | ---: | ---: | ---: |
| Physical | 1 | 1 | 1 | 1 | 0.3385 |
| Damping | 0.25 | 6.442 | 1 | 1 | 0.3236 |
| Joint | 0.25 | 5.022 | 1.127 | 0.805 | 0.3123 |

Each cell below gives median late H1–12 shape error followed by
median broadband error. Lower is better. Broadband uses the full
render with one opening power normalization per signal and equal
weight for attack, body, early tail and late tail. Shape uses the
fundamental projection above. All 534 eligible baseline shape scores
matched the previous forecast at CSV precision. Broadband covers
all 544 strikes including training. No test recording enters prediction.

| Held group | Shape / broadband counts | Physical | Damping | Joint |
| --- | ---: | ---: | ---: | ---: |
| Hard bass | 168 / 168 | 22.75 / 23.23 | 20.13 / 23.15 | 20.05 / 25.34 |
| Both key and rank held, hard | 32 / 32 | 22.15 / 22.99 | 18.20 / 21.54 | 19.10 / 23.89 |
| MIDI 28–39 hard | 84 / 84 | 36.79 / 29.61 | 24.75 / 26.07 | 23.49 / 28.20 |
| MIDI 28–39 ranks 39–42 | 24 / 24 | 42.89 / 32.78 | 19.88 / 24.65 | 23.04 / 25.48 |
| MIDI 40–51 hard | 84 / 84 | 19.22 / 16.44 | 18.14 / 18.29 | 16.19 / 21.85 |
| Soft bass | 48 / 48 | 9.27 / 22.61 | 9.93 / 23.65 | 9.74 / 26.30 |
| Hard upper | 97 / 104 | 1.66 / 15.44 | 5.62 / 20.58 | 6.07 / 22.38 |
| Soft upper | 29 / 32 | 1.21 / 14.69 | 1.13 / 13.67 | 1.13 / 13.43 |

Damping improved broadband on 23/24 loud lowest strikes but only
80/168 hard bass and 21/104 hard upper strikes. Joint improved
114/168 hard bass harmonic scores and only 48/168 broadband scores.
Median hard bass attack error rose from 40.70 to 46.96 with joint.
Both fits hit the linear lower bound. The apparent low-end benefit
can reflect compensation for excessive launch excursion. Neither
fit warrants changing the instrument or inferring hardware values.

### Shared hammer inertia, displacement units and baseline damping

Use the prepared private low panel. TestLowUnits creates shared-units
with exclusive scores.csv and parameters.csv outputs. Run the report
alone to verify and summarize existing scores.

```sh
LOW_ROOT="$HOME/.cache/keys-study/eti-roads/low-panel" go test ./internal/study/struck -count=1 -v -run '^Test(SharedUnits|TineLossRates|LowUnits|LowUnitsReport)$'
```

Anchor both physical conversions to the existing 110 Hz reference
(A2, MIDI 45). Using the [normalization audit](low-scaling.md), set
the hammer inertia to 0.11218 g divided by each key's effective tip
mass in grams. For the distance intervention, set the effective field
length to 31.507 micrometres at the convention of 1 m/s per speed
unit. This changes displacement relative to the field. The flux law,
dimensionless offset, launch speeds and solver contact coefficients
stay frozen. The latter still use modal mass normalization. Neither
reference is a hardware measurement. Zero in a mass or width column
selects the previous per-key convention.

Compare mass and distance separately, together, then together with a
replacement linear tine loss. The two nonnegative loss terms are a
viscous rate times the kinetic fraction of the tine and tuning weight,
and a constant loss angle term proportional to frequency times the
elastic fraction of the tine. Preserve bar, mount and nonlinear rates.
Use 144 hard training strikes and minimize RMS error in log excursion
change from 300 ms to nine later centers through 2.1 s against the
fixed-field inversion. A coarse-to-fine grid over 0–0.4/s for each
coefficient selected 0.12422/s viscous and zero structural at 110 Hz.
Training error fell from 0.11335 for shared units to 0.08015
(original 0.10652). The boundary solution warrants caution outside
the training register.

Median held broadband errors, lower is better. The final column adds
the fitted loss to both shared quantities.

| Group | Original | Mass | Distance | Both | Both + loss |
| --- | ---: | ---: | ---: | ---: | ---: |
| Hard bass (168) | 23.23 | 23.69 | 24.98 | 24.36 | 23.63 |
| Both key and rank held, hard (32) | 22.99 | 22.50 | 24.56 | 24.20 | 23.39 |
| MIDI 28–39 hard (84) | 29.61 | 31.87 | 36.79 | 30.18 | 30.21 |
| MIDI 28–39 ranks 39–42 (24) | 32.78 | 27.04 | 43.11 | 30.46 | 27.92 |
| MIDI 40–51 hard (84) | 16.44 | 17.86 | 17.58 | 17.71 | 17.52 |
| Soft bass (48) | 22.61 | 25.40 | 23.23 | 23.71 | 25.36 |
| Hard upper (104) | 15.44 | 14.58 | 17.43 | 15.19 | 20.93 |
| Soft upper (32) | 14.69 | 16.67 | 14.69 | 17.64 | 19.31 |

The 544 original score rows matched joint-motion exactly. At the
loudest low strikes mass alone improved 21/24 broadband scores,
median attack 56.15 to 51.49 and late error 27.59 to 20.15.
Distance alone improved 0/24. Across held hard bass the combined
loss intervention reduced late error from 14.31 to 12.74 but raised
attack error from 40.70 to 45.37. Hard upper late error rose from
6.19 to 19.24. Keep the baseline. This experiment cannot distinguish
actual changes in pickup geometry from compensation for excitation
errors, and the zero fitted structural term does not establish that
material loss is absent.

### Hammer force, rebound and energy audit

Run from the repository root with the prepared private panel. The fit
and two evaluation tests create exclusive CSV files. Run the report
alone to read an existing run. No audio assets are written.

```sh
export LOW_ROOT="$HOME/.cache/keys-study/eti-roads/low-panel"
go test ./internal/study/struck -count=1 -v -run '^TestLowContactFit$'
go test ./internal/study/struck -count=1 -v -run '^Test(ContactRigid|LowContact(Scores|Audit|Work))$'
go test ./internal/study/struck -count=1 -v -run '^TestLowContactReport$'
```

**Force law.** Let M be the effective tip mass of the current key
and M₀ its A2 value. The baseline uses hammer mass 0.25 M. At the
reference indentation d₀ = 0.5 mm the baseline elastic force in N is

    F₀ = M × 0.25 × 5.5e7 × d₀^1.5 × hardness[zone] × sqrt(f / 110)
    F  = F₀ × (d / d₀)^n × max(0, 1 + b × closingSpeed)

These units use the [speed convention](low-scaling.md). Here n is
dimensionless and b has units of s/m. The solver receives F/M. This
distinction matters when the mass changes. Absolute newtons, metres
and joules are conditional on that convention. A negative closing
speed means unloading. The hammer escapes on first separation.
The pickup, launch ramp, pressure law and free decay stay at baseline.

* physical uses the original coefficients, n = 1.6 and b = 0.2.
* mass uses hammer mass 0.25 M₀ throughout. All following cases keep it.
* normalized also replaces M in F₀ by M₀, retaining sqrt(f / 110).
* zoned drops sqrt(f / 110), retaining the five existing tip zones.
* fitted scales the zoned F₀ by one global multiplier and selects n
  and b jointly. The same three parameters apply to every key and rank.

**Calibration.** contact-training.csv contains 125 trials on the
144 hard bass training strikes. Minimize mean attack error using five
1024-sample analysis frames starting at 0, 512, 1024, 2048 and 3584
samples. Use opening power and body normalization from pilotMetric.
No absolute file level is used as a strike velocity. The best training
score for each force multiplier, profiling over n and b, was

| Multiplier | 0.5 | 0.707 | 1 | 1.414 | 2 |
| --- | ---: | ---: | ---: | ---: | ---: |
| Mean attack error | 35.88 | 39.74 | 44.03 | 48.73 | 53.92 |

The selected point (0.5, 1.25, 0) hit three lower bounds. At the
same force multiplier and zero drag, n = 1.5 scored 35.8854 vs
35.8843. Even n = 1.6 and b = 0.2 scored 36.11. The force scale
dominates this grid. The scores do not identify an elastic exponent
or establish negligible hammer loss.

**Held-out audio.** Median broadband error from contact-scores.csv.
Original and mass controls matched the preceding study exactly on
all 544 strikes each. Wins compare fitted with original.

| Group | Original | Mass | Normalized | Zoned | Fitted | Wins |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Hard bass | 23.23 | 23.69 | 22.88 | 23.62 | 21.08 | 119/168 |
| Hard bass, both key and rank held | 22.99 | 22.50 | 21.47 | 22.51 | 20.20 | 24/32 |
| MIDI 28–39 hard | 29.61 | 31.87 | 30.35 | 31.81 | 28.99 | 55/84 |
| MIDI 28–39 ranks 39–42 | 32.78 | 27.04 | 26.39 | 27.02 | 25.51 | 23/24 |
| MIDI 40–51 hard | 16.44 | 17.86 | 17.24 | 17.87 | 15.83 | 64/84 |
| Soft bass | 22.61 | 25.40 | 24.46 | 25.41 | 25.71 | 19/48 |
| Hard upper | 15.44 | 14.58 | 16.66 | 14.47 | 14.83 | 52/104 |
| Soft upper | 14.69 | 16.67 | 12.93 | 16.68 | 15.97 | 14/32 |

Hard bass improved on 17/24 keys by median paired broadband change.
Attack improved on 144/168 strikes (median 40.70 to 29.62), while
late error rose from 14.31 to 15.70. Hard upper attack also worsened
from 22.31 to 24.64. The fitted law remains a diagnostic only.

**Independent checks.** contact-audit.csv reports solver quantities.
For each of 2,720 cases, integrate at 192 and 768 kHz. Count active
force steps, reconstruct hammer momentum from impulse, and sum each
mode's damped impulse response analytically from every force kick.
Maximum normalized modal state disagreement was 5.31e-15 or less.
Across rates, duration changed by at most 5.21 microseconds, fundamental
energy by 0.0018 percentage points of launch energy, higher tine energy
by 0.0345 points and net contact loss by 0.0030 points. TestContactRigid
also checks the nonlinear rigid-plane limit against the energy integral
for peak compression, contact time and elastic restitution.

On the 24 loud lowest strikes, median duration grew from 1.839 to
2.073 ms, peak force fell from 0.257 to 0.161 N and peak compression
grew from 485 to 581 micrometres. Median energy fractions follow.
Medians need not sum to one.

| Fraction of launch energy | Original | Fitted |
| --- | ---: | ---: |
| Rebounding hammer | 64.0% | 88.0% |
| Fundamental | 2.2% | 1.8% |
| Higher tine modes | 14.8% | 8.3% |
| Remaining modes | 1.8% | 1.2% |
| Modal loss during contact | 0.9% | 0.6% |
| Net contact loss | 16.5% | 0.02% |

Compute mechanical work from the exact change in modal kinetic energy
at each kick. Subtract final modal energy for free loss during contact.
Subtract work and rebound from initial energy for net contact loss.
Loading and unloading columns use pre-kick relative speed. Drag is the
estimated dissipative force times relative speed integrated over time.

**Passivity caveat.** With b = 0 the fine solver showed small negative
contact loss on 326/544 strikes. The maximum absolute residual was
0.0384% of launch energy. Holding the projection fixed at the strike
center reduced that maximum to 0.000030%. The moving pressure weights
change the definition of indentation while the closing velocity omits
the derivative of those weights. This control implicates the moving
patch. The imbalance is much smaller than the observed redistribution
of energy. Neither the solver checks nor the audio independently measure
real contact time, energy or restitution. In particular, the fitted
hammer retains a median 99.0% of launch energy on hard upper notes,
which opening normalization can conceal.

### Energy-consistent patch and relaxing hammer

Run the private study from the repository root. Fit and panel write
exclusive relax-fit.csv, relax-scores.csv and relax-audit.csv. The
report and player can reuse those files without refitting.

```sh
export LOW_ROOT="$HOME/.cache/keys-study/eti-roads/low-panel"
go test ./internal/study/struck -count=1 -run '^TestLowRelaxFit$'
go test ./internal/study/struck -count=1 -run '^TestLowRelaxPanel$'
go test ./internal/study/struck -count=1 -v -run '^TestLowRelaxReport$'
RELAX_LISTEN=1 go test ./internal/study/struck -timeout=0 -run '^TestLowRelaxListen$'
```

Open http://127.0.0.1:8150/ while the listener runs. The private
player offers all 32 keys and 17 ranks. Switch between 1 recording,
2 original, 3 elastic and 4 viscoelastic. Use 3 vs 4 to isolate the
relaxing branch. Inputs share opening RMS normalization and peak
protection. R plays raw differences, which include tuning and phase
errors. Drag a loop around the first 0.4 s and compare with 1–4 s.

**Patch.** For hammer position h and modal coordinates q, define
center compression c = h − S(0)·q and indentation d = h − S(c)·q.
Interpolate the pressure weights S with cubic Hermite polynomials
in squared radius. For b = S′(c)·q the hammer impulse multiplier is
1 − b and the modal projection is S(c) − b S(0). Both follow by
differentiating d. The power entering the contact is then F times
the rate of change of d. The default instrument path is unchanged.

**Material.** Use a standard linear solid in the nonlinear strain
coordinate e = (d/d₀)^1.25. For the relaxed fraction r, internal
strain z, time constant τ and instantaneous force scale F₀, use

    τ dz/dt = e − z
    U = F₀ d₀ / 2.5 × [r e² + (1 − r)(e − z)²]
    F = F₀ (d/d₀)^1.5 × [1 − (1 − r) z/e]

F is the derivative of stored energy with respect to d at fixed z.
Internal relaxation dissipates energy proportional to (e − z)²/τ.
Integrate z exactly over a linear ramp of e. End contact at zero
force on unloading, without tensile force or recontact. Unrecovered
stored energy at escape counts toward net contact loss. This is a
phenomenological model. Absolute units retain the speed convention
from the displacement audit.

**Selection.** Keep the shared A2 hammer inertia, five existing
hardness zones, launch ramp, decay and pickup. Fit three shared
parameters on the 144 hard bass training strikes. Search instantaneous
force scales 0.25, 0.354, 0.5, 0.707, 1, 1.414 relative to zoned,
relaxed fractions 0.25, 0.5, 0.75, 0.9 and times 0.1, 0.3, 1, 3,
10 ms. Require hammer plus modal energy at separation no greater
than launch energy on every training strike. Within each octave
require median paired modal energy fraction relative to original
between 0.5 and 2. This sensitivity guard is a modeling choice.

62 of 120 combinations passed. The best mean attack score without
the guard was 31.07 with only 0.256 times baseline transfer in the
lowest octave. The selected score was 35.00 at scale 0.5, r = 0.9,
τ = 0.1 ms, with transfer ratios 0.545 and 0.795. Both relaxation
parameters reached grid edges. The elastic control uses r = 1 at
identical instantaneous stiffness. The controls separate relaxation
from the combined changes to mass, stiffness and geometry.

**Held-out broadband medians.** The last column counts paired
viscoelastic improvements over elastic. Lower errors are better.

| Group | Original | Elastic | Viscoelastic | Wins |
| --- | ---: | ---: | ---: | ---: |
| Hard bass | 23.23 | 21.22 | 21.31 | 85/168 |
| Hard, key and rank held | 22.99 | 20.49 | 20.07 | 16/32 |
| MIDI 28–39 hard | 29.61 | 28.74 | 28.91 | 65/84 |
| MIDI 28–39 ranks 39–42 | 32.78 | 25.70 | 25.51 | 17/24 |
| MIDI 40–51 hard | 16.44 | 15.78 | 16.38 | 20/84 |
| Soft bass | 22.61 | 24.37 | 24.31 | 20/48 |
| Hard upper | 15.44 | 16.24 | 16.40 | 38/104 |
| Soft upper | 14.69 | 19.31 | 20.24 | 11/32 |

Hard bass attack medians were 40.70, 30.73 and 29.14 respectively.
Late errors were 14.31, 15.62 and 16.02. Viscoelastic improved
117/168 hard bass and 23/24 loud lowest broadband scores over the
original. Pairwise wins and differences of group medians measure
different things. Neither new law generalizes across the register.

**Strike response.** Viscoelastic medians over all 24 bass keys.
Rebound is outgoing hammer speed divided by incident hammer speed in
the instrument frame. It is not a measured material restitution
coefficient. Rank is a loudness ordering proxy.

| Rank | Active ms | Peak µm | Rebound | Net loss |
| --- | ---: | ---: | ---: | ---: |
| 6 | 4.630 | 27.3 | 0.979 | 2.11% |
| 18 | 3.539 | 79.6 | 0.974 | 2.70% |
| 30 | 2.716 | 232.9 | 0.968 | 3.37% |
| 36 | 2.378 | 397.6 | 0.960 | 3.74% |
| 42 | 2.076 | 678.6 | 0.946 | 4.13% |

All 544 original score rows matched the previous contact study.
The corrected elastic control's maximum absolute net contact loss at
768 kHz was 1.84e−7 of launch energy. Both new laws agreed between
192 and 768 kHz within 5.21 microseconds of contact time and 0.041
percentage points of modal energy. Every viscoelastic strike dissipated
energy. These numerical checks validate the implementation only.

### First second of the elastic and viscoelastic comparisons

From the repository root, use the existing private panel and relax-fit.csv.
Choose a fresh directory for the four spectrogram sheets. The second test
adds pitch-clock.csv there. The last test reads that CSV without rendering.

```sh
export LOW_ROOT="$HOME/.cache/keys-study/eti-roads/low-panel"
export RELAX_INSPECT="$LOW_ROOT/relax-inspect"
export RELAX_PITCH="$RELAX_INSPECT"
go test ./internal/study/struck -count=1 -run '^TestLowRelaxInspect$'
go test ./internal/study/struck -count=1 -run '^TestLowRelaxPitch$'
go test ./internal/study/struck -count=1 -run '^TestLowRelaxPitchReport$' -v
```

**Visual and listening review.** Each sheet shows one second left to right
per column, with frequency increasing upwards from 30 Hz to 12 kHz on a
log scale. Columns show recording, elastic, recording minus elastic,
viscoelastic, recording minus viscoelastic. Use the player's common scale
within a row. The rank is 41. Rows in the four sheets are MIDI 28/29/33/39,
40/45/51/52, 55/66/69/77 and 80/88/91. Inspect before auditioning.

G♯5 shows three deep fades on the residual fundamental despite steady
lines in both inputs. The recording measures 827.53 Hz against 830.61 Hz
rendered, giving about 3.08 beats per second. A4 has a slower fade
(439.23 vs 440 Hz). The E1 and F1 recordings retain a broader band of
upper partials after the attack. Both hammer models sound more alike
than either sounds like the recordings there. Listening checks used
the first second from the local player for E1, F1, A1, A2, G3, A4 and G♯5.

**Waveform controls.** Use 544 strikes and both existing models. Normalize
each track once by the first 200 ms RMS. This removes constant gain
differences. The reported 35 Hz high-pass and denoising still matter.
Render to 1.2 s for analysis context. Center the demodulator on the
recording's first-second H1 peak and on nominal pitch for the model.
Use 160 ms Hann windows at 10 ms intervals. Infer frequency separately
from each partial's 60 ms phase advance divided by harmonic number.
Reject weak lines and report missing estimates as NaN.

Compare RMS residual relative to recorded RMS over 0.25–1 s in dB.
Keep the raw subtraction. Then rotate narrow bands H1–12 up to 12 kHz
by harmonic order times the H1 phase error at 210 ms. For the tuned
control add the median frequency difference (difference of medians
over 0.25–0.95 s). For tracking use the measured H1 phase at each frame.
Require continuous valid H1 through 1.05 s for all three controls.
One soft viscoelastic upper strike lacks coverage. Medians below use the
viscoelastic model. Positive errors exceed the reference RMS.

| Group | n | Raw | Fixed | Tuned | Tracked |
| --- | ---: | ---: | ---: | ---: | ---: |
| E1–D♯2, ranks 39–42 | 48 | 3.23 | 2.95 | 3.03 | 2.84 |
| E1–D♯2, four soft ranks | 48 | 2.81 | 1.19 | −9.62 | −9.69 |
| Seven keys above E3, ranks 30–42 | 91 | 3.43 | 0.97 | −10.08 | −10.53 |

**Pitch and level.** In all 48 loud lowest recordings H2 is stronger
than H1, by a median 19.8 dB. Model pitch estimated via H2 is sharp
on 39/48, with median signed error +3.67 cents. The corresponding
soft-rank median is −10.77 cents. H2 and H4 agree on the change from
120–220 ms to 750–900 ms within a median 0.15 cents on loud lowest
strikes. H2 falls by over five cents on 19/48 recordings. F1/41 falls
8.63 cents and A1/41 falls 10.82 cents via H2. The model stays close
to nominal. These electrical traces alone cannot identify the cause.

Compare levels over centers 250–950 ms. Use demodulated RMS for H1
and integrate 8192-sample Hann power every 20 ms for the bands.
On the 48 loud lowest strikes, viscoelastic H1 is down 2.55 dB
(median), including −6.61 dB at F1/41 but +7.96 dB at D2/41.
Total 25–120 Hz differs by +0.34 dB. The 2–6 kHz band is down
16.47 dB, weaker on 45/48. Elastic gives −2.77, +0.24 and −14.77 dB.
On the previously held 24, viscoelastic gives −3.21, +0.10 and
−17.28 dB. A uniform bass boost would also raise the stronger H2
where it falls in the band.

**Pickup polarity.** [The 73-key grouping](https://www.fenderrhodes.com/service/pickups.html)
starts with four pickups then triples. [Shear §2.2.3 and Fig. 2.6](https://mat.ucsb.edu/Masters/GregShearMasters2011_12_5.pdf#page=19)
describe alternating group polarity. Use one overall sign convention
relative to our renderer, reversing MIDI 28–31, keeping 32–34,
reversing 35–37 and continuing to alternate. This pattern emerged
during inspection. The comparison is exploratory and the actual
recording chain has no independent polarity calibration.

Compare complex H1–12 vectors over 250–950 ms. Allow a common phase
per frame on a 0.5° grid, multiplied by harmonic order. Evaluate both
polarities with the same search. This separates a change of time origin
from reversing every harmonic. Report the sign dictated by the group.
As a lower bound allow each harmonic independent phase, leaving only
magnitude error. Sum squared errors and normalize by recorded line energy.
These dB values exclude off-grid sound and higher partials. They cannot
be compared directly with full waveform errors.

| Viscoelastic group | Raw lines | Common phase | Common phase and wiring | Magnitude only |
| --- | ---: | ---: | ---: | ---: |
| E1–D♯2, ranks 39–42 | 3.43 | −0.26 | −6.76 | −11.58 |
| E1–D♯3, ranks 39–42 | 3.39 | −0.26 | −8.18 | −13.02 |
| E1–D♯3, ranks 30–42 | 3.22 | −3.15 | −7.52 | −12.41 |

For each model, the expected polarity wins 96/96 loud bass comparisons,
94 by more than 1 dB. Across all hard bass ranks it wins 296/312
viscoelastic and 297/312 elastic. It wins only 62/96 soft bass cases
and 14/48 in the lowest soft octave. A single dominant sinusoid makes
polarity ambiguous under a free phase shift. The lowest soft results
also caution against inferring wiring from phase alone. Polarity cannot
restore missing spectral energy. All corrections here use the recording
for diagnosis. The player and synthesis path remain unchanged.

### Harp wiring, pitch movement and upper harmonics

Use the existing private panel and relax-fit.csv. Run from the repository
root. The first three studies create harp-pitch.csv, harp-band.csv and
harp-modes.csv exclusively. The two reports read these tables and the
previous relax-scores.csv. The player can run without the new CSVs.

```sh
export LOW_ROOT="$HOME/.cache/keys-study/eti-roads/low-panel"
HARP_STUDY=1 go test ./internal/study/struck -count=1 -run '^TestLowHarp(Pitch|Band|Modes)$' -v
HARP_STUDY=1 go test ./internal/study/struck -count=1 -run '^TestLowHarp(PitchReport|Report)$' -v
HARP_INSPECT="$LOW_ROOT/harp-sheets" go test ./internal/study/struck -count=1 -run '^TestLowHarpInspect$'
HARP_LISTEN=1 go test ./internal/study/struck -count=1 -timeout=0 -run '^TestLowHarpListen$'
```

**Wiring.** Apply the 73-key pattern above to the induced voltage in
orbitField.wired73. Keep the previous field available for comparison.
All 544 wired broadband scores match the earlier viscoelastic scores
exactly at CSV precision. Hold the viscoelastic hammer, velocity mapping,
nominal tuning, geometry and mode losses fixed. No stage fits an
individual key or recording. The same ETI material has informed earlier
experiments, so the existing key and rank splits are internal checks.

**Pitch.** Take median H2/2 and H4/4 frequencies in four windows
(120–220, 300–450, 750–900 and 1800–2000 ms). Subtract within a strike
in cents to eliminate static tuning. Keep changes where both estimates
are valid and agree within one cent, then average the two changes.
Fit a separate slope through the origin per interval on hard training
strikes. The predictor is the change in squared fundamental amplitude
divided by squared tine length, evaluated at the window centers from
the frozen mechanical handoff and nonlinear decay. Test against zero
change and the training median change per interval. No measured audio
level enters the predictor. Rank is a loudness proxy.

| Window centers | Train | Held hard bass | No change MAE | Amplitude MAE | Training median MAE |
| --- | ---: | ---: | ---: | ---: | ---: |
| 170 → 825 ms | 134 | 151/168 | 1.695 | 1.838 | 1.267 |
| 375 → 825 ms | 137 | 153/168 | 0.816 | 0.681 | 0.393 |
| 825 → 1900 ms | 132 | 150/168 | 1.983 | 1.335 | 0.591 |

Errors are in cents. The fitted slope changes sign after the attack.
At 170 → 825 ms, 8/19 eligible held strikes at ranks 39–42 in the
lowest octave fall over five cents. At 375 → 825 ms only 1/20 does.
F1/41 moves from +4.48 to +3.35 to −4.15 to −1.79 cents relative to
nominal via H2. The preceding rank on F1 is already at −3.22 cents by
375 ms. H2 and H4 are observations of the same electrical signal.
Their agreement cannot identify a mechanical nonlinearity. Keep
the amplitude rule out of synthesis.

**Upper band.** Integrate 2–6 kHz in 8192-sample Hann windows centered
every 20 ms from 250 to 950 ms. Match only the opening 200 ms RMS.
Count energy within ±min(10 Hz, 0.24 f0) of a harmonic and within the
same distance of the midpoint between harmonics. Use the measured
H2/2 and H4/4 mean where they agree within one cent locally. Require
75% valid centers for recorded contrast. Use nominal pitch for the model.
Total power uses all centers regardless of pitch confidence.

In E1–D♯2 ranks 39–42, 44/48 have usable harmonic contrast. Median
on-harmonic power relative to midpoint power is +17.38 dB recorded and
+6.36 dB modeled on those strikes. This is a measure of concentration.
The masks omit some bins, and noise and small frequency errors affect
the comparison. It does not isolate a pickup transfer function.

Reconstruct the projected free response of each mode from its handoff
and verify their sum sample by sample. Subtract one class of motion
before the nonlinear pickup. Retain the full strike normalization.
Removing tine overtones at or above 2 kHz changes median upper-band
power by −11.00 dB across E1–A1 ranks 39–42, −1.41 dB across A♯1–D♯2
and −0.09 dB in the following octave. At F1/41 it changes by −21.93 dB.
Across the lowest octave, removing lower tine overtones changes it by
−0.05 dB and removing the other modes by less than 0.01 dB in median.
Cross-products mean these differences do not add. The early bass
shortfall includes missing harmonic energy even where the model
already depends strongly on high mechanical modes.

**Field sensitivity.** Scale effective field width at fixed normalized
offset, without changing the strike. Mean four-window training errors
for 80%, 90%, 100%, 110% and 120% are 24.21, 23.32, 24.42, 26.72 and
29.67. The training minimum is a diagnostic probe. Absolute pickup
dimensions remain unknown.

| Group | n | Mean score 100% → 90% | Paired wins | Median 2–6 kHz error in dB |
| --- | ---: | ---: | ---: | ---: |
| Held hard bass | 168 | 23.90 → 22.69 | 113 | −6.86 → −5.18 |
| Held lowest octave ranks 39–42 | 24 | 28.66 → 30.66 | 7 | −17.28 → −12.66 |
| All lowest octave ranks 39–42 | 48 | 28.10 → 29.11 | 18 | −16.47 → −13.27 |
| Hard upper controls | 104 | 19.79 → 19.60 | 51 | +0.61 → +1.62 |

On the 24 critical holdouts the median body error improves from 20.54
to 17.51 but attack worsens from 40.72 to 42.26 and late error from
25.61 to 28.86. Keep nominal width in the wired reference.

**Listening.** Inspect the sheets before playback. Rows follow the
previous 15-key review. Columns are recording, wired, raw residual,
aligned residual, narrower field and its aligned residual. Upper-note
beats recede after alignment, especially at G♯5. On E1 and F1 a broad
upper residual remains. The change at 200–250 ms in the aligned maps
is the diagnostic fading in. The narrower field leaves the F1/41
upper-band deficit almost unchanged, while A2/41 gains about 5 dB.

Open [the private player](http://127.0.0.1:8151/). Use 1 for the
recording, 2 for the previous viscoelastic model, 3 for the wired
reference and 4 for the wired 90% field. Compare 3 and 4 for tone.
On reversed keys a crossfade between 2 and 3 briefly cancels. R plays
the raw difference. P estimates a common phase per frame from lane 3
and the recording on the same half-degree grid as above. Apply that
rotation times harmonic order to all three model lanes before
subtraction. This favors lane 3 by construction. The correction covers
at most twelve lines up to 12 kHz, tapers through gaps and leaves the
first 200 ms untouched. It never changes clean playback. The pitch trace
uses local H2/H4 agreement below E3 and H1 from E3 upwards.

### Bass harmonic decay and magnetic loading

The wired viscoelastic model sustains the middle harmonics too long at
the bottom, even as the earlier 2–6 kHz measurement shows too little
initial brightness. On F1, harmonics 6–24 occupy roughly 262–1048 Hz.
These observations concern different parts of the spectrum.

Use the same private panel, relax fit and harp-band.csv as above. The
first command creates harp-decay.csv, harp-loading.csv and
harp-loading-fit.csv exclusively. Run only the second command to read
existing results. Neither changes the player or the fitted instrument.

```sh
export LOW_ROOT="$HOME/.cache/keys-study/eti-roads/low-panel"
HARP_DECAY=1 go test ./internal/study/struck -count=1 -run '^TestLow(HarpDecay|FluxDecay)$' -v
HARP_DECAY=1 go test ./internal/study/struck -count=1 -run '^TestLowHarpDecayReport$' -v
```

**Measurement.** Average power in three 8192-sample Hann windows at
each center (0.5, 2.1, 3.9 and 5.5 s) and ±0.2 s around it. Locate the
recorded pitch with H1–5 within ±80 cents of nominal. Use nominal pitch
for synthesis. Sum power within ±min(0.35 f0, 14 Hz + 0.003 f) of each
harmonic at frequency f. Exclude groups extending beyond 12 kHz.
Express levels relative to the first 200 ms RMS of the same strike.
Compare each strike to its own 0.5 s window to cancel constant recording
gain. Rank remains a proxy for impact strength. This cannot compensate
for gain changes during a strike.

For each band, require both recording and wired reference to reach
−60 dB at both endpoints. Keep this selection fixed across alternatives.
All 48 E1–D♯2 strikes at ranks 39–42 qualify at 3.9 s. Positive excess
means slower modeled decay. Compute each difference before taking the
median, so the last two columns need not equal differences of medians.
Relative excess subtracts the excess in H1–5 on the same strike.

| Band | Recorded change, dB | Wired change, dB | Paired excess, dB | Relative excess, dB |
| --- | ---: | ---: | ---: | ---: |
| H1–5 | −2.71 | −0.56 | +1.72 | 0 |
| H6–12 | −11.67 | −5.66 | +5.22 | +3.75 |
| H13–24 | −20.98 | −12.30 | +6.16 | +4.55 |

Both higher groups decay too slowly on 48/48 strikes, including all
24 held out. At 2.1 s the excesses are +2.05 and +2.15 dB. At 5.5 s
they reach +8.39 dB (48/48 eligible) and +11.54 dB (40/48 eligible).
The 90% field width increases the 3.9 s excesses to +6.26 and +7.67 dB.

Across held ranks 30–42 at 3.9 s, H6–12 fade too slowly on 77/84
strikes in E1–D♯2. In E2–D♯3 only 45/84 meet the level threshold.
Of those, 37 fade too quickly. At rank 41, F1 retains 7.70 dB too much
and A2 loses 8.18 dB too much relative to their 0.5 s levels. The
six-second spectrograms and listening comparisons in lanes 1 and 3
are consistent with this reversal. The selection favors stronger tails
and limits conclusions about the rest of the second octave.

**Origin in the model.** Preserve contact and reconstruct just the free
fundamental from the handoff. Pass that motion through the same nonlinear
pickup, retaining the full model's opening reference. Across the 48 loud
lowest strikes the largest differences from the full model at 0.5 s are
0.0023 dB in H6–12 and 0.057 dB in H13–24 or less. Both are below
0.001 dB at 3.9 s. The pickup generates these harmonics from the main
oscillation. This isolates a mechanism in the simulation. The recording
alone cannot establish the real tine trajectory. The interaction column
group records full output minus fundamental-only output after conversion,
including cross-products.

**Loss experiment.** The [DAFx Rhodes pickup model, §5.4](https://www.dafx.de/paper-archive/2017/papers/DAFx17_paper_79.pdf#page=4)
relates voltage to changing flux and omits reciprocal current effects.
For this study, evaluate the existing inverse field along a sinusoidal
path u = offset + a cos θ in field widths. Compute harmonic voltages
from the Fourier series of 1/(1+u²), weighting by harmonic order. For
a resistive return path, induced current dissipates power proportional
to the squared flux derivative in time. See the [flux-gradient equations](https://pubs.aip.org/aip/adv/article/16/10/105037/3406723/Flux-gradient-symmetry-controls-harmonic)
for the general principle in a different apparatus.

Use a cycle-averaged additional log-amplitude loss γ S G(a), where
G is the angular mean of (flux′(u) sin θ)². S scales with
(n−1)/(n M W²) for n parallel coils, modal tip mass M and effective
field length W. Normalize S G(1) to unity at A2. Assume identical coil
resistances with no inductance or external load current. This is a
limiting test with uncalibrated coupling. It cannot rule out other
electromagnetic effects. TestHarpGradient checks the analytic series
against angular quadrature. TestHarpEnvelope checks the integration.

Hold the hammer, contact state, pitch, phase, pickup and other modes
fixed. Fit one shared coefficient per test on 144 hard training strikes.
Minimize RMS distance between changes in H1–5 magnitude vectors at
0.2 s steps from 0.3 to 2.1 s. Normalize each trajectory by its own
initial H1–5 norm. Reserve H6 and above and the later windows for
evaluation. Apply the envelope ratio to the full render's fundamental
after separation. Across 544 strikes both passes match all reference
band levels at CSV precision. The previous broadband scores agree
within 0.00000002. These are internal checks on previously studied data.

| Loss test | Training RMS | Held loud H6–12 MAE, dB | H13–24 MAE, dB | Held loud score | Held bass score | Upper score |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Wired | 0.115857 | 5.06 | 6.17 | 25.51 | 21.31 | 16.40 |
| Constant +0.02695/s | 0.113102 | 3.12 | 2.55 | 24.08 | 21.41 | 16.67 |
| Magnetic γ = 0.00156/s | 0.115852 | 5.02 | 6.09 | 25.48 | 21.30 | 16.44 |
| Tine exponent 0.89 → 0.00016 | 0.103246 | 1.69 | 3.75 | 23.33 | 20.91 | 24.84 |

MAE measures the 0.5–3.9 s change on the same 24 held loud lowest
strikes. Scores are medians of the four-window broadband error on
24, 168 and 104 strikes respectively. Lower is better. The exponent
test changes both linear and energy-dependent tine loss for the
fundamental. It reaches the search boundary, overshoots H13–24
(median excess −3.71 dB) and raises upper-register late error from
6.81 to 18.04. A global change would damage the upper register. Keep
the wired reference unchanged.

### Separate frequency exponents for tine losses

Test whether the linear and energy-dependent losses of the fundamental
need different powers of frequency. Keep both coefficients at 110 Hz
fixed. For r = f / 110 Hz, tine strain fraction S, and modal velocity
amplitude A, the tine contribution to −d log A / dt is

    Tine110 × S × (r^p + Energy × S × A² × r^q).

The original has p = q = 0.89. Compare it to a refit with p = q and
a refit with independent p and q. Search ±1.5 around 0.89 on a grid
with initial spacing 0.15, refining by factors of four. Keep all other
modes, bar and mount loss, hammer, handoff, phase, pitch, and pickup
unchanged. Project the free fundamental envelope as above. The
synthetic tests check independent recovery, unchanged loss at A2,
and omission of harmonics beyond Nyquist at the top of the keyboard.

Use the private panel and harp-loading.csv above, with ncw-convert
and ffmpeg on PATH. The first command writes harp-slopes.csv and
harp-slopes-fit.csv exclusively. The report only reads those tables.
Additional recordings are decoded temporarily from the archive.

```sh
export LOW_ROOT="$HOME/.cache/keys-study/eti-roads/low-panel"
export LOW_ZIP="$HOME/.cache/keys-study/eti-roads/ETI Roads MKII 1.0.zip"
HARP_SLOPES=1 go test ./internal/study/struck -timeout=15m -count=1 -run '^TestLowHarpSlopes$' -v
HARP_SLOPES=1 go test ./internal/study/struck -count=1 -run '^TestLowHarpSlopesReport$' -v
```

Use all 73 keys at ranks 6, 12, 18, 24 and 30–42. Reserve the existing
24 holdout keys and ranks 18, 32, 35, 38 and 41. This leaves 588
training strikes on 49 keys. Score the remaining 653 once each
(288 key only, 245 rank only, 120 both). All eight previous upper
controls stay held out. Give each training strike equal weight in
the same H1–5 change objective from 0.3 to 2.1 s. The previous
bass-only fit used just hard strikes. Compare against the shared
refit here to isolate the effect of separating the two powers.

| Measurement | Original | Shared refit | Separate refit |
| --- | ---: | ---: | ---: |
| Linear exponent p | 0.8900 | 0.8335 | 0.8361 |
| Energy exponent q | 0.8900 | 0.8335 | 0.6337 |
| Training RMS | 0.141536 | 0.140745 | 0.140739 |
| Held RMS | 0.13961 | 0.13816 | 0.13836 |
| Mean broadband, all 653 | 24.908 | 24.762 | 24.784 |
| Mean broadband, 408 on held keys | 24.578 | 24.377 | 24.405 |
| Mean broadband, 120 held by both | 23.957 | 23.774 | 23.803 |
| Mean broadband, 24 loud lowest | 28.659 | 28.510 | 28.343 |
| Mean broadband, 340 hard upper | 23.650 | 23.567 | 23.618 |
| Median late error, 104 previous upper controls | 6.807 | 6.748 | 6.520 |

Lower errors are better. The separate fit improves broadband error on
451/653 versus the original and 283/653 versus the shared refit. It
beats the shared refit on 23/24 loud lowest strikes and only 19/145
soft strikes. On the 340 hard strikes from E3 up, median broadband
error increases from 18.215 to 18.637 despite a small improvement in
the mean. The smaller upper control set alone misses this regression.

**Decay.** Mean absolute error in dB on held E1–D♯2 ranks 39–42.
Keep the same −60 dB mask for all methods, as above.

| Band and interval | Eligible | Original | Shared refit | Separate refit |
| --- | ---: | ---: | ---: | ---: |
| H1–5, 0.5–3.9 s | 24 | 1.96 | 1.92 | 1.89 |
| H6–12, 0.5–3.9 s | 24 | 5.06 | 4.86 | 4.66 |
| H13–24, 0.5–3.9 s | 24 | 6.17 | 5.75 | 5.33 |
| H6–12, 0.5–5.5 s | 24 | 8.39 | 8.04 | 7.74 |
| H13–24, 0.5–5.5 s | 19 | 12.20 | 11.49 | 10.86 |

Both upper harmonic groups improve on all 24 at 3.9 s, yet still
decay too slowly on all 24. At F1 rank 41, H6–12 excess falls from
+7.70 to +7.34 dB. A2 rank 41 stays at −8.18 dB to two decimals,
as expected at the fixed 110 Hz reference. Across the next octave,
H6–12 MAE is effectively unchanged (6.007 to 6.009 dB on 45/84
eligible hard strikes). The tiny training advantage of separate
powers disappears on held strikes. This experiment does not identify
two distinct physical exponents. Retain the current synthesis law.

### Joint fit of tine damping coefficients and exponents

Free both 110 Hz coefficients in the preceding experiment. For the
post-contact fundamental only, write the tine part of −d log A / dt as

    C × S × r^p + B × S² × A² × r^q.

Here C starts at Tine110 and B starts at Tine110 × Energy. Adjust them
independently in log space so changing C leaves B alone. Use the same
strain fraction, velocity units and frequency ratio as above. Leave
the contact, release state, phase, other modes, support losses and
magnetic pickup fixed. TestHarpJointRates checks the two coefficients
against the analytic envelope. TestHarpJointRecovery fits a known set
of four parameters to synthetic trajectories.

Use the same 588 training strikes and H1–5 objective through 2.1 s.
Keep the preceding exponent search intervals. Allow C to scale by
¼–4 and B by ⅛–8, matching the earlier coefficient search. Evaluate
a 5 × 5 × 5 × 5 grid, then refine around the best grid point and
around the previous separate-exponent fit. Compare the training
objectives before reading any of the 653 held strikes. These are
internal comparisons on the same ETI instrument. The fitted rates
depend on the assumed excitation and pickup calibration.

Use LOW_ROOT, LOW_ZIP and the decoder setup above. The first command
checks the previous training objective and verifies every held wired
row against harp-slopes.csv at CSV precision. It writes only the new
harp-joint-fit.csv and harp-joint.csv tables and refuses replacement.
The report reads both studies. Columns follow the order wired, shared
exponent, separate exponents, joint fit.

```sh
HARP_JOINT=1 go test ./internal/study/struck -timeout=15m -count=1 -run '^TestLowHarpJoint$' -v
HARP_JOINT=1 go test ./internal/study/struck -count=1 -run '^TestLowHarpJointReport$' -v
```

**Result.** The fit moves C from 0.11421 to 0.05357 and B from
29.2388 to 96.8105. The exponents move from 0.89 to 1.1873 for
linear loss and −0.5367 for energy-dependent loss. All four values
are inside the search intervals. At 110 Hz the model therefore loses
less energy at small excursions and more at large ones. The negative
exponent increases the quadratic coefficient toward the bass. Both
loss terms remain positive. This describes the fitted simulation,
without establishing the physical origin of those rates.

| Error measure | Wired | Shared | Separate | Joint |
| --- | ---: | ---: | ---: | ---: |
| Training RMS | 0.141536 | 0.140745 | 0.140739 | 0.135543 |
| Held RMS | 0.13961 | 0.13816 | 0.13836 | 0.13418 |
| Mean broadband, all 653 | 24.908 | 24.762 | 24.784 | 24.760 |
| Mean broadband, 408 on held keys | 24.578 | 24.377 | 24.405 | 24.348 |
| Mean broadband, 120 held by both | 23.957 | 23.774 | 23.803 | 23.853 |
| Mean broadband, 145 soft | 29.022 | 28.606 | 28.623 | 28.213 |
| Mean broadband, 168 hard bass | 23.904 | 23.862 | 23.831 | 23.497 |
| Mean broadband, 340 hard upper | 23.650 | 23.567 | 23.618 | 23.912 |
| Mean broadband, 24 loud lowest | 28.659 | 28.510 | 28.343 | 25.644 |
| Median late error, 24 loud lowest | 25.611 | 25.283 | 24.784 | 14.789 |

The joint fit improves broadband error over wired on 319/653 strikes
and over separate exponents on 316/653. It beats wired on 16/24 loud
lowest strikes. The median attack error there rises from 40.72 to
41.13. On 340 hard strikes from E3 up, median broadband error rises
from 18.22 to 18.90. Lower is better throughout.

**Loud bass.** The table shows mean absolute error in decay, in dB,
at ranks 39–42 on held strikes from E1 to D♯2. The last column is
the joint fit's median signed excess. Positive means too slow.

| Band and interval | Eligible | Wired | Separate | Joint | Joint excess |
| --- | ---: | ---: | ---: | ---: | ---: |
| H1–5, 0.5–3.9 s | 24 | 1.96 | 1.89 | 0.87 | +0.78 |
| H6–12, 0.5–3.9 s | 24 | 5.06 | 4.66 | 1.39 | −0.84 |
| H13–24, 0.5–3.9 s | 24 | 6.17 | 5.33 | 6.31 | −6.14 |
| H1–5, 0.5–5.5 s | 24 | 3.48 | 3.34 | 1.73 | +1.87 |
| H6–12, 0.5–5.5 s | 24 | 8.39 | 7.74 | 1.54 | +0.36 |
| H13–24, 0.5–5.5 s | 19 | 12.20 | 10.86 | 4.54 | −4.37 |

H6–12 improve on 19/24 at 3.9 s and 24/24 at 5.5 s. But H13–24
decay too quickly on all 24 by 3.9 s. Relative to each strike's opening
RMS, those harmonics already start 3.96 dB below the recording at
0.5 s and are 10.33 dB below at 3.9 s in median. On the 19 eligible
through 5.5 s, the median paired excess from 3.9 to 5.5 s is +1.46 dB.
The smaller final decay error partly reflects slower loss late in the
tail. The band still sits 9.32 dB below the recording at 5.5 s.

For H6–12 at rank 41, the 0.5–3.9 s excess on F1 falls from +7.70
to +1.76 dB while A2 shifts from −8.18 to −10.79 dB. Across the next
octave, 31/45 eligible hard strikes improve in that band. The opposite
errors between bands and registers make the joint fit unsuitable as a
general replacement. Keep the existing playable model.

### Can H1–5 predict the upper harmonics?

Use the same LOW_ROOT, LOW_ZIP and decoder setup. The first command
creates harp-transfer.csv exclusively. The report reads it without
decoding recordings. Both leave the instrument and player unchanged.

```sh
HARP_TRANSFER=1 go test ./internal/study/struck -timeout=15m -count=1 -run '^TestLowHarpTransfer$' -v
HARP_TRANSFER=1 go test ./internal/study/struck -count=1 -run '^TestLowHarpTransferReport$' -v
```

**Observation.** Use 17 ranks on all 44 keys with H24 and its
integration window below 12 kHz (748 strikes, E1–B4). Keep the
preceding key and rank split. It supplies 388 held targets. Measure
8192-sample Hann windows every 200 ms from 0.3 to 5.7 s, using the
H1–5 pitch search and harmonic masks above. Divide the H1–5 magnitude
vector by its own norm in each frame. The target is the level of
H13–24 in dB relative to simultaneous H1–5. This cancels constant
recording gain. Rank is only a proxy for impact speed. Filtering or
denoising can still change ratios.

**Matching.** For each center from 0.5 to 5.5 s, match three consecutive
unit vectors by RMS Euclidean distance. Require H1–5 at least −45 dB
relative to opening RMS on all three. Search a different, non-reserved
rank at least 0.6 s away. Compare two searches.

- Within a key, allow another rank of the target key even when that
  key was withheld. This measures repeatability on the same instrument.
- Across keys, exclude the target key and restrict donors to training
  strikes. This tests how well the relationship transfers to other keys.

For each match, also read the same donor at the target time as a
control. Require a valid low trajectory there too. No H6 or higher
measurement selects a donor. The donor can change between frames.
This diagnoses a relationship given recorded H1–5 on both sides of
the center. It does not forecast a new note from key and rank.

**Field check.** Independently give the existing inverse pickup a free
sinusoidal excursion in every frame. Use its fixed offset 0.29655 and
analytic voltage harmonics. Search 4,001 log amplitudes from −6.5 to
3.5 in effective field widths (natural log). Take the nearest unit H1–5
vector. Also find the minimum and maximum H13–24 ratio over *all*
excursions within distance 0.1 of the observed H1–5 vector. This allows
multiple inverse branches and removes the fitted damping trajectory
from the test. The pickup calculation isolates the fundamental and
omits other mechanical modes. Its error is distinct from full-render
decay error in the preceding study.

**Scoring.** Require the target's H13–24 to reach −60 dB relative to
opening RMS and exceed the preceding half-harmonic midpoints by 6 dB
in summed power. For contrast, use identical half-widths capped at
0.2 f0. Apply this mask after selection, retaining weak donor bands
and poor matches. Of 10,088 held centers, 2,669 qualify. Take the
mean absolute error per strike, then the median across strikes.
Adjacent windows share observations and multiple ranks share keys.

| Target group | Strikes | Centers | Same key, matched | Same donor at target time | Other key, matched | Inverse pickup |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| E1–D♯2 | 85 | 1,810 | 0.46 | 9.15 | 3.00 | 17.86 |
| E1–D♯2 ranks 30–38 | 60 | 1,200 | 0.37 | 10.62 | 3.34 | 19.49 |
| E1–D♯2 ranks 39–42 | 24 | 604 | 0.66 | 7.66 | 2.24 | 15.68 |
| E2–D♯3 | 78 | 784 | 0.60 | 12.25 | 2.30 | 12.60 |
| E3–D♯4 | 22 | 75 | 2.41 | 11.73 | 2.85 | 10.53 |
| Both key and rank held | 35 | 498 | 0.56 | 10.26 | 2.14 | 12.46 |

All errors are in dB. Groups overlap. Only one soft strike (six
centers) qualifies across the whole panel. No centers qualify at
E4–B4. The evidence is strongest for hard bass strikes. On all 24
loud lowest strikes the same-key match beats the target-time control.
Tightening the floor to −50 dB and contrast to 12 dB retains 561
centers and gives 0.69 dB versus 7.08 dB. Restricting the existing
matches to gaps of at least four ranks retains 332 centers on 22
strikes and gives 0.39 versus 10.62 dB. On the 24 loud lowest strikes,
median absolute error in the *change* of H13–24 relative to H1–5
from 0.5 to 3.9 s is 2.54 dB within key, 3.38 dB across keys,
11.64 dB for the field and 18.61 dB for constant spectral balance.

**Where the field fails.** On the 604 loud lowest centers, 594 have
a same-key H1–5 trajectory match within 0.1. Only 141 centers on eight
strikes admit even a single-frame field match within 0.1. On 118 of
those 141, every qualifying excursion underpredicts H13–24 by more
than 3 dB. On the 141 centers alone, median per-strike MAE is 0.69 dB
within key and 14.36 dB for the field.

Across both bass octaves, 973 centers admit a field match. The
recording exceeds the largest compatible prediction by more than
3 dB on 65/153 centers with nearest inferred excursion at least two
field widths and 730/820 with smaller excursions. Those are model
coordinates, not measured displacements. The mismatch extends well
into the decay. TestHarpTransferInversion checks the analytic prediction
against both continuous voltage and the four-substep sampled pickup.
The sampled inversion error stays below 0.09 dB at the three tested
bass pitches and reaches 0.67 dB at B4 for the largest test excursion.

The recorded relationship repeats across strikes, particularly within
a key. Varying amplitude alone in this fixed field cannot generally
recover it. These data cannot separate field geometry from missing
motion or the recording chain. No per-key correction is inferred.

### Finite pole geometry and phase of H13–24

Run after the transfer study with the same LOW_ROOT, LOW_ZIP and
decoder setup. This Go test reads the recordings and harp-transfer.csv,
checks the held levels and same-key matches against the recordings,
and prints the report. It writes no new banks, audio or CSV files.

```sh
HARP_POLE=1 go test ./internal/study/struck -timeout=15m -count=1 -run '^Test(LowHarpPole|HarpPole.*)$' -v
```

**Field experiment.** Keep the mechanical model unchanged. As in the
transfer study, isolate one sinusoidal motion and allow its excursion
to vary independently in each frame. This removes damping and hammer
calibration from the comparison. Integrate the axial field over the
grooved head 38d described above using the dimensions of
[US4040321A, Figs. 11–13](https://patents.google.com/patent/US4040321A/en).
Treat that field at the tine tip as proportional to linked flux and
differentiate in the Fourier domain. The [DAFx model, §5.4](https://www.dafx.de/paper-archive/2017/papers/DAFx17_paper_79.pdf#page=4)
motivates the point-tip approximation. Use fifth-order interpolation
and 1,024 samples per period. TestHarpPoleProjection compares this
calculation with direct quadrature and the analytic point field.
Neither the head design nor the clearance is known for these recordings.

Fit one shared offset for the inverse control and one offset and
clearance for the grooved head. Minimize RMS distance between unit
H1–5 vectors on 3,744 centers from 144 hard bass training strikes.
No H6 or higher information enters selection. Search clearances
0.020–0.120 inches in steps of 0.010. Measure offset from the groove
edge in clearances, positive outward. Search ±2 without crossing the
head center, in steps of 0.05, then ±0.05 in steps of 0.005. For the
symmetric inverse use positive offsets. Use the same log excursion
range as above with 401 samples, then 1,001 for refinement and 4,001
for evaluation. The point fit selected offset 0.350 (RMS 0.17789).
The grooved fit selected 0.080 inch and offset −0.485 (RMS 0.18366).

Median per-strike MAE in H13–24 relative to H1–5, in dB. The same
2,669 held centers qualify as in the transfer study. Rows overlap.

| Targets | Strikes | Fixed inverse | Refit inverse | Grooved | Grooved wins over refit |
| --- | ---: | ---: | ---: | ---: | ---: |
| E1–D♯2 | 85 | 17.86 | 15.28 | 18.55 | 31 |
| E1–D♯2 ranks 39–42 | 24 | 15.68 | 12.31 | 15.90 | 10 |
| E2–D♯3 | 78 | 12.60 | 9.26 | 21.93 | 7 |
| E3–D♯4 | 22 | 10.53 | 6.79 | 28.74 | 0 |
| Both key and rank held | 35 | 12.46 | 9.12 | 22.02 | 2 |

On the 604 loud lowest centers, 175 admit a refit inverse excursion
within 0.1 of recorded H1–5. All compatible excursions undershoot
H13–24 by over 3 dB on 140 of them. The grooved head qualifies on
97 and overshoots by over 3 dB on 82. On 61 of the 90 centers where
both qualify, the two errors occur together. The middle band H6–12
also suffers with the grooved head (5.99 versus 1.87 dB for the
refit). The inverse refit improves the high-band error while worsening
the median H1–5 distance on this group from 0.145 to 0.191. These
are single-frame diagnostics. Neither change is promoted.

**Phase experiment.** Refine the low comb by a power and order-squared
weighted average of log-parabolic H1–5 peak frequency estimates divided
by order. Project the same Hann window onto each predicted line. Require
−60 dB relative to opening RMS, 10 dB contrast over each neighboring
half-order midpoint, and coherent power at least half the integrated
line power. Use half-width min(0.18 f0, 12 Hz). Require the phase
reference to reach −30 dB. Apply these gates at both ends of a pair.

Compare the change of phase of order h minus h/2 times that of H2,
taking absolute distance to the nearest multiple of 180°. This ignores
upper-line sign reversals. A reversal of H2 itself can shift the odd
orders by 90°. Also use H1 as a reference on the same pairs. A shift
in time cancels, as do fixed per-order phase offsets at unchanged pitch.
The statistic measures local consistency modulo sign. It cannot
establish uninterrupted phase lock or absolute phase. TestHarpPolePhase
checks gain, polarity, timing and a known phase perturbation.
TestHarpPoleSingleMotion checks a synthetic inverse pickup across
changes of amplitude and pitch.

| Loud E1–D♯2, ranks 39–42 | Common line pairs | Median using H1 | Median using H2 |
| --- | ---: | ---: | ---: |
| Same strike, 200 ms later | 4,723 | 12.39° | 1.86° |
| Matched other rank, same key | 4,972 | 24.09° | 3.95° |

H2 alone resolves 4,953 temporal pairs over 588 centers and all 24
strikes. Of these, 4,144 have drift ≤15° and 181 reach 45°. Median
drift is 2.84° at 0.5–1.3 s and 1.54° at 3.5–5.5 s, with changing
coverage. Medians rise from 1.03° at H13 to 3.50° at H24. The change
in second phase difference across consecutive upper orders has median
4.55° on 3,218 triplets. This cancels phase changes linear in order
without relying on the accuracy of H2. Across E2–D♯3 the paired temporal
medians are 11.22° with H1 and 1.57° with H2.

Even summing only the projected lines that drift ≤15° relative to H2
over 200 ms, the result exceeds the maximum compatible refit inverse
prediction for the entire band by over 3 dB on 131 of 175 loud lowest
centers with a low-band match. Thus weak unresolved lines alone cannot
readily explain the shortfall. Phase consistency favors a shared periodic
source for much of the excess. Synchronized mechanical motion can produce
it too. H1 may have additional motion, poorer phase precision, or phase
changes from filtering near the reported 35 Hz cutoff. These recordings
alone do not identify which effect dominates. The result concerns
sustain, with little evidence for soft strikes or the upper keyboard.

### Independent phase estimate and a second component near H1

Use the same LOW_ROOT, LOW_ZIP and decoder setup. The test reads
the recordings directly and prints the results without changing the
mechanics, pickup, player or assets.

```sh
HARP_CLOCK=1 go test ./internal/study/struck -timeout=15m -count=1 -run '^Test(LowHarpClock|HarpClock.*)$' -v
```

**Clock.** Analyze 748 strikes from E1–B4. Use 8192-sample Hann
windows centered every 50 ms from 0.5 to 5.5 s. Locate a comb within
±80 cents using only H3–12 and refine it from local peak frequencies.
At each order require −60 dB relative to opening RMS and 10 dB
contrast over both half-order neighbors. Measure FFT phase at the
window center. For H1 and H2 also project directly at the unrounded
frequencies with a squared Hann to reduce leakage from neighboring
lines. These two observations never determine the clock.

For each hop, use the trapezoidal pitch estimate to resolve the
number of half-cycles. Divide each unwrapped phase advance by order.
Take the median of estimates within 0.5° of their initial median.
Require at least three agreeing lines and a strict majority of the
available lines. Repeat with H13–24. The phase observations are
separate but share a coarse pitch estimate for cycle counting.
Sum four consecutive accepted hops to compare phase changes over
200 ms. Require both clocks and H1 and H2 above −30 dB at the
endpoints. Fold changes modulo sign and express differences from
the H3–12 clock in equivalent fundamental degrees. This removes
the multiplication by harmonic order in the preceding study.

| Held group | Strikes | Pairs | H1 | H2 | H13–24 | H2 closer than H1 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| E1–D♯2 | 84/108 | 1,372 | 0.698° | 0.089° | 0.057° | 74/84 |
| E1–D♯2 ranks 39–42 | 24/24 | 501 | 0.772° | 0.071° | 0.039° | 24/24 |
| E2–D♯3 | 61/108 | 442 | 0.707° | 0.045° | 0.097° | 61/61 |
| Both key and rank held | 29/70 | 341 | 0.700° | 0.043° | 0.088° | 26/29 |

Take medians within each strike, then across strikes. Only 21 pairs
from nine strikes qualify in E3–D♯4 and none higher. Only one soft
pair qualifies across all registers. The estimates concern the
strong, resolved parts of sustain. Constant recording gain cancels.

Using ordinary Hann FFT bins for H1 gives 0.795° on the loud lowest
group. The locally stationary phase change predicted from the earlier
fourth-order 35 Hz high-pass approximation is 0.029° in median.
Subtracting the signed prediction leaves 0.772°. This sensitivity
check omits filter transients, changes of waveform inside a window,
denoising and uncertainty about the actual recording chain.

**Test for beating.** Integrate the H3–12 clock until the first
unresolved hop. Rotate complex H1 into this frame and require H1
above −40 dB. Fit a straight line through the origin by principal
axis on 0.5–2.8 s. The in-phase amplitude I may change arbitrarily.
The perpendicular component Q measures how much H1 departs from
a single phase modulo sign. Use 3.1–5.5 s for scoring, with at
least 38 early and 39 late observations. The analysis windows on
either side of the gap do not overlap.

For a second freely decaying tone of fixed frequency f, predict Q
by least squares on the early frames using I and the sine and cosine
of 2π f t minus the reconstructed phase, each sinusoid multiplied
by exp(−λ t). Here t is time since 0.5 s. The coefficient on I
allows for bias in the early axis caused by incomplete beat cycles.
Predict late Q conditional on the measured clock and I. Compare with
the initial axis alone (predict Q = 0), the fitted axis with its
oscillatory terms removed, and a smooth control using I and
(1, t) times exp(−λ t). The smooth control is the limiting shape of
a slow beat with no completed oscillation.

Calibrate one frequency and decay per key using at least four
non-reserved hard ranks, including on previously held keys. Center
the search on their median late comb pitch and test offsets ±0.40
through ±6.00 Hz in 0.05 Hz steps. Test λ of 0, 0.25, 0.5 and 1
per second. Minimize median late RMS error relative to Q across
these ranks. Select the smooth control decay independently. Evaluate
on reserved ranks 32, 35, 38 and 41. This tests repeatability across
strikes of a key. It cannot test prediction of an unseen key.

| Reserved hard ranks | Strikes | Late RMS Q/H1 | Full / initial | Smooth / initial | Full / fitted axis | Full wins over fitted axis |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| E1–D♯2 | 44/48 | 2.24% | 0.855 | 1.282 | 1.003 | 18/44 |
| E1–D♯2 rank 41 | 11/12 | 2.24% | 0.756 | 1.317 | 1.002 | 4/11 |
| E2–D♯3 | 36/48 | 0.51% | 0.758 | 1.220 | 1.007 | 14/36 |

Each ratio is a median of paired RMS ratios. A value below one
favors the numerator. The full fit improves on the initial phase
axis on 36/44 lowest strikes, but retaining only its revised axis
gives essentially the same median performance. The oscillating term
reduces RMS error by over 20% against all three controls on one of
44 lowest strikes and four of 36 in the next octave. The maximum
decay rate wins on 14 of 20 eligible keys. This limits the late
test's sensitivity to a rapidly disappearing component.

For an earlier check, keep the same frequency and decay, estimate
the phase axis and coefficients through 1.8 s, then score 2.1–3.1 s.
The full versus fitted-axis ratio is 1.013 on E1–D♯2 (19/44 wins),
1.008 on its rank 41 (5/11), and 0.855 on E2–D♯3 (22/36). The
second octave shows a possible early contribution. The evidence
does not justify a general extra oscillator in the lowest register.
A split below 0.4 Hz, a short attack mode, coupled motion or a varying
mode frequency could escape this check. Changes in electrical H1 alone
are insufficient to identify a mechanical source.

TestHarpClockWinding checks polarity changes, outliers, missing
lines and independence from H1 and H2. TestHarpClockSecondary injects
a known second tone alongside a gliding harmonic series, with and
without the high-pass. TestHarpClockTransient checks the smooth control.

### Does one flux curve explain different excursions?

Use the same LOW_ROOT, LOW_ZIP and decoder setup. The investigation
reads 748 recordings and prints the report. No audio, instrument,
player or fitted bank is changed.

```sh
HARP_CURVE=1 go test ./internal/study/struck -timeout=15m -count=1 -run '^Test(LowHarpCurve|HarpCurve.*)$' -v
```

**Measurement.** Use two consecutive H3–12 clock advances to estimate
the local period over 100 ms. At centers 0.55, 0.75, …, 5.35 s,
resample four complete cycles onto 512 points each by cubic interpolation.
Use complex Fourier coefficients of the mean cycle. Require H24 below
12 kHz, H1–5 at least −45 dB relative to opening RMS and RMS variation
between cycles at most 25% of the mean waveform through H24. This
retains 11,332 centers. For scoring require H13–24 above −60 dB
relative to opening RMS and RMS variation in that band at most 50%
of its coherent amplitude. Apply the same measured masks to every
electrical assumption. These criteria favor periodic sustain.

**Physical restriction.** Assume one sinusoidal displacement
x = A cos θ and negligible change of A and speed over a cycle.
For a static, single-valued flux F(x), the flux is even about a
turning point and the voltage is odd. After undoing the assumed
electrical response, choose the phase origin that minimizes cosine
power on H1–12. For the reference, use only rank 42 at 0.55 s.
Discard the even part of voltage, integrate each sine term by
dividing by harmonic order and use cos(hθ) = T_h(cos θ) to obtain
a polynomial in displacement. Use up to H48, limited to 12 kHz.
A global sign, scale and constant of integration are immaterial.

For a smaller excursion r relative to the reference, evaluate the
same polynomial at r cos θ and differentiate its Fourier series.
Search r from 0.05 to 1 in steps of 0.0025. Only the normalized
H1–5 magnitudes determine r. This tests whether the central part of
one measured flux curve accounts for other strikes and times. It
assumes the reference spans the target excursion and the same rest
position. Absolute displacement and field strength remain unknown.

**Comparisons.** Hold out ranks 18, 32, 35, 38 and 41. The same-key
curve can use rank 42 even on a previously held key. For a common
curve across keys, select one rank-42 reference among training bass
keys by minimum summed squared H1–5 shape distance on hard training
bass strikes. MIDI 38 was selected for the raw and combined cases.
This tests direct sharing without changes of pickup offset. It does
not exhaust possible common field shapes. A separate repeatability
control searches the entire rank-42 sustain of the same key for the
closest H1–5 shape and takes that cycle directly.

Use the earlier circuit assumptions, with no new electrical fitting.
Divide complex harmonic voltages by the assumed response before
inferring the curve and excursion. Reapply the response at the
target frequencies before scoring against the original recording.
The Stage approximation uses 0.9 H, a bypassed bass network and
10 kΩ load. The 35 Hz edit is approximated by a fourth-order
Butterworth high-pass. The true chain is unknown. A magnitude-only
check omits the high-pass phase rotation. These are sensitivity
tests on recordings also used in earlier research.

**Results.** Take the absolute error of H13–24 relative to H1–5
in dB, average within a strike, then take the median across strikes.
The same 1,554 reserved centers qualify for all comparisons. None
qualify at soft ranks or from E4 upward. E3–D♯4 has only 48 centers
on 15 strikes. The evidence is strongest for hard bass sustain.

| Assumed chain, same-key curve | E1–D♯2, 48 strikes | E1–D♯2 rank 41, 12 strikes | E2–D♯3, 46 strikes |
| --- | ---: | ---: | ---: |
| No correction | 9.19 | 7.78 | 6.05 |
| Stage load alone | 9.32 | 7.61 | 8.13 |
| High-pass magnitude alone | 9.10 | 7.92 | 6.05 |
| High-pass magnitude and phase | 1.80 | 1.38 | 2.74 |
| High-pass and Stage load | 0.68 | 0.58 | 0.91 |
| Common curve, both corrections | 7.94 | 6.75 | 6.96 |
| Closest measured rank-42 cycle, both corrections | 1.02 | 0.60 | 0.91 |

The large change comes from the high-pass phase assumption. It
changes the relative phases *within* a cycle, so it changes the
flux reconstructed from the odd voltage. The preceding clock test
compared changes *between* nearby frames where a nearly constant
filter phase cancels. In the lowest octave the smallest even RMS
fraction over all choices of time origin on H1–24 falls from 41.6%
raw to 4.6% with both corrections. The measured cycle scatter in
the original domain is 0.65%. These are medians of strike means.

A same-key curve beats the shared curve on 45/48 lowest and 44/46
next-octave strikes. For previously withheld keys and reserved
ranks in these octaves the errors are 0.97 and 7.11 dB respectively.
Only the shared test withholds the entire key. The same-key result
uses a different strike of that key. With both corrections, on 1,191
bass centers inferred at ≤75% of reference excursion, the same-key
error is 0.78 dB. On 147 centers at ≥95% it is 0.74 dB. These
subgroups use inferred amplitudes and have different coverage.

**Waveform and decay checks.** Choose gain, polarity and the remaining
half-cycle orientation on H1–5 after choosing the phase origin on
H1–12. With both corrections, the same-key complex RMS error for
H1–24 in the recorded domain is 5.58% in the lowest octave. On
H13–24 alone the error is 32.08% of that band's RMS. For matching
the measured rank-42 cycles the corresponding errors are 4.08% and
18.94%. Predicting summed upper-band power leaves appreciable line
and phase errors.

Separately, hold gain constant within each strike. Use the inferred
excursion at each endpoint and include the frequency factor from
flux differentiation. On 37 lowest strikes with both endpoints,
H13–24 changes by a median −21.60 dB from 0.55 to 3.95 s, versus
−21.26 predicted. Median absolute paired error is 1.50 dB. On all
12 rank-41 strikes the medians are −19.35 and −17.71 dB with paired
bias +2.11 dB. The loudest test rank still tends to fade too slowly.
Two bass strikes with both endpoints inferred near full excursion
have a median absolute error of 15.66 dB. The bounded single-frame
inversion can fail to track the excursion. Only six strikes in the
next octave pass the endpoint checks.

This supports testing a static field with differences in pickup
position or geometry across keys. The data do not establish the
actual electrical response or require an amplitude-dependent field.
The estimate uses recorded low harmonics at every center. It does
not predict tine displacement or decay from hammer velocity.
TestHarpCurveNested verifies compression of a known field and
independence from target upper harmonics. The remaining public tests
check cycle folding, broken symmetry and the complex circuit response
against sample-by-sample filtering.

### Can one pickup geometry explain the key-to-key differences?

Use the same LOW_ROOT, LOW_ZIP and decoder setup as for the cycle
study. The report runs in memory. It does not update the fitted
instrument, mechanical simulation or listening assets.

```sh
HARP_GEOMETRY=1 go test ./internal/study/struck -timeout=15m -count=1 -run '^TestLowHarpGeometry$' -v
```

**Assumed geometry.** The [Rhodes service manual, chapter 4](https://www.fenderrhodes.com/org/manual/ch4.html)
describes vertical voicing and pickup clearance as separate adjustments.
[US4040321A, discussion of Fig. 8](https://patents.google.com/patent/US4040321A/en)
describes an earlier pole with one symmetric ridge. This study tests
that topology. The recorded pickups have not been identified. Adopt
0.125 inch as a nominal half-width W for scale, using the diameter
of the different head 38d in the patent. Absolute distances scale
together and cannot be measured from these normalized cycles.

Approximate a long ridge transverse to the motion, with two uniformly
magnetized faces receding from the peak. At projected coordinate u,
the axial distance to the tip is d = g + s |u| where g is clearance
and s is a common slope. Integrate the normal field from line sources
across the face. Use it as a proxy for linked flux at the tine tip.

    F(x) ∝ ∫ from −W to W of d / (d² + (x−u)²) du
    x = vertical offset + excursion cos θ

Evaluate the integral analytically in ridgeFlux. Project one period
at 512 points and differentiate in Fourier space. This omits the
finite transverse length of the edge, magnetic feedback, finite tine
volume and return field. Slope ranges from 0 to 1.2 in steps of 0.1,
so the largest shoulder depth is 0.150 inch. These are modeling
bounds. They do not specify the construction of the ETI instrument.

**Calibration.** Use the preceding cycle measurements with both
electrical corrections. Use only the rank-42 cycle group centered
at 0.55 s for each key. Minimize error in signed H1–24 sine
coefficients after projecting out a real gain and allowing reversal
of displacement. One unknown reference excursion per key is needed
because the recording contains no calibrated displacement. It is
a motion estimate, separate from the two pickup coordinates. Its
search range is 0.005–1 inch. Offset magnitude spans 0–0.125 inch.

Fit a common slope on the 16 training keys in E1–D♯3 by minimizing
RMS normalized residual after individual positioning. Use this same
slope for three comparisons. Pool both pickup coordinates, pool only
clearance, or allow each key its own clearance and offset. For the
pooled coordinates minimize training loss on the grid, with 1/128
inch spacing for g and 0.005 inch for offset. Initialize excursion
on a natural-log grid from −4.5 to 0 at 0.05 spacing. Refine the
per-key coordinates and excursion by local search. No held strike
selects a setting. Keys excluded from slope fitting still provide
a rank-42 calibration, so the test measures transfer across strikes
on an individually voiced instrument.

**Scoring.** Keep all 1,554 qualifying reserved centers from the
cycle study. Infer motion between 5% and 100% of each reference
excursion from H1–5 magnitudes only and reapply the assumed circuit.
The table reports median per-strike mean absolute error in H13–24
relative to H1–5, in dB. Use the manual's usual clearance range
of 1/16–1/8 inch. The last column uses a separate measured curve
per key in place of the analytic field.

| Group | Strikes | Fixed position | Offset per key | Both per key | Measured per key |
| --- | ---: | ---: | ---: | ---: | ---: |
| E1–D♯2 | 48 | 7.57 | 2.64 | 1.99 | 0.68 |
| E1–D♯2 rank 41 | 12 | 6.34 | 1.61 | 1.55 | 0.58 |
| E2–D♯3 | 46 | 6.38 | 2.22 | 2.16 | 0.91 |
| Bass keys excluded from slope fitting | 31 | 6.75 | 2.77 | 2.00 | 0.97 |
| E3–D♯4 | 15 | 9.69 | 1.46 | 2.22 | 1.40 |

Only 48 centers qualify in the third octave. No soft or E4–B4
centers qualify. For E1–D♯2, changing both coordinates beats fixed
position on 37/48 strikes and offset alone on 39/48. But the median
complex RMS error on H1–24 is 7.01% with both, 6.86% with offset
alone and 5.58% with measured curves. On H13–24 alone those errors
are 43.74%, 45.65% and 32.08%. Matching summed power can hide errors
in individual lines.

**Decay and robustness.** Compare H13–24 from 0.55 to 3.95 s
at constant gain as in the cycle study. On the 37 qualifying lowest
strikes, median absolute change error is 6.23 dB with fixed position,
2.26 dB with individual offsets and 2.31 dB with both adjustments.
At rank 41, individual positioning gives 2.29 dB absolute error and
+1.04 dB paired bias. On the six qualifying next-octave strikes
absolute error reaches 13.35 dB with both adjustments, versus
1.76 dB for measured curves. The small sample limits inference but
the failure rules out treating the band-level results as a complete
decay solution.

The selected slope is 1.2, the upper limit. With ordinary clearance
limits 16/24 bass keys are within 0.0001 inch of a boundary.
The fixed-position fit selects clearance 0.0625 and offset 0.045
inch. With individual offsets, shared clearance is 0.0703 inch.
As a sensitivity check, extend the lower bound to 0.020 inch,
a spacing described in the manual for higher registers. This
is deliberately a wider range for the bass. The selected slope
stays at 1.2 and only one bass key remains at a clearance limit.
The lowest-octave errors become 1.72 dB with individual offsets and
1.98 dB with both adjustments. For rank 41 they become 1.41 and
1.37 dB respectively. Clearance's incremental benefit is sensitive
to the assumed range.

Repeat the calibration independently on rank 40, using the same
slope. Do not feed this check back into the predictions. On 24 bass
keys, median absolute differences between rank-42 and rank-40
estimates are 0.00039 inch for offset and zero for clearance in
the ordinary range, where many keys hit the same limit. With the
wider range the differences are 0.00047 and 0.00049 inch. The
corresponding median differences in offset divided by clearance are
0.0052 and 0.0064. These describe numerical repeatability under
the assumptions, not physical measurement precision.

F♯1 (MIDI 30) is a major exception. Its rank-42 calibration leaves
85.2% normalized residual, compared with a 3.7% median for the 24
bass keys. Its fitted clearance and reference excursion reach opposite
limits. On rank 40 its residual is 4.4%. Keep the rank-42 failure in
every primary score. A single calibration cycle group can be unreliable.

The evidence supports an adjustable vertical offset with one common
field shape. It leaves absolute clearance, pole slope and the relation
between physical motion and inferred excursion unresolved. The model
uses observed low harmonics during sustain, so these results cannot
establish how a free-running mechanical render will sound.

TestHarpGeometryLimit and TestHarpGeometryIntegral check the point
limit and direct quadrature. TestHarpGeometryProjection checks the
extreme search range against a denser projection. The recovery and
split tests check synthetic position recovery and exclusion of held
keys from the shared calibration loss.

### Does one pickup position per key recover the mechanical decay?

Use the same LOW_ROOT, LOW_ZIP and decoder setup as above. The
mechanical comparison also reads the existing viscoelastic fit from
the low panel. This test writes no fit or listening assets.

```sh
HARP_CALIBRATE=1 go test ./internal/study/struck -timeout=15m -count=1 -run '^TestLowHarpCalibration$' -v
```

**Calibration across strikes.** Freeze the previous ridge slope at
1.2, nominal half-width at 0.125 inch and both circuit corrections.
For each key with the previous reference, estimate just clearance
and absolute vertical offset. Both stay fixed across ranks and time.
Use ranks 30, 31, 33, 34, 36, 37, 39, 40 and 42, including all
usable four-cycle groups from 0.55 to 5.35 s at 0.20 s spacing.
The 24 bass keys provide 5,208 groups. Reserve 32, 35, 38 and 41.
Even keys excluded from slope fitting supply individual calibration
data. The comparison tests new strikes on those same keys.

At each candidate position, find the best excursion for each group
independently using the signed H1–24 residual from the geometry
study. Search 134 log-spaced excursions from 0.005 to 1 nominal
inch and interpolate between adjacent normalized spectra. For
relative RMS residual e, average log(1 + (e/0.05)²) within each
rank, then average the ranks equally. Refine clearance and offset
locally from the best grid point. Discard the calibration excursions.
Neither the mechanical envelope nor absolute recorded levels enter
this fit. A change of recording gain between strikes cancels.

For validation, recover excursion from the normalized H1–5 magnitudes
alone on a denser grid of 1,061 points. Preserve all 1,554 eligible
H13–24 centers on 109 reserved strikes. The table gives median
per-strike mean absolute error in H13–24 relative to H1–5 in dB.
The original search was limited to 5–100% of rank 42's estimated
initial excursion. The second column of errors uses the original
position with the same 0.005–1 range and grid as the robust fit.
The final column counts improvements over the original on paired
strikes. Use the usual 1/16–1/8 inch clearance range here.

| Group | Original | Original position, full range | Robust | Improved |
| --- | ---: | ---: | ---: | ---: |
| E1–D♯2 | 1.99 | 1.89 | 1.57 | 28/48 |
| E1–D♯2 rank 41 | 1.55 | 1.59 | 1.35 | 7/12 |
| F♯1 | 191.11 | 133.06 | 2.96 | 4/4 |
| E2–D♯3 | 2.16 | 2.16 | 1.74 | 20/46 |
| Bass keys excluded from slope fitting | 2.00 | 1.93 | 1.76 | 15/31 |
| E3–D♯4 | 2.22 | 2.25 | 2.04 | 10/15 |

The extreme F♯1 errors reflect effectively zero predicted high
power. Their precise size depends on the numerical floor. The
first rank-42 group still has 94.5% residual at the robust position,
against 4.5% median across that key's 216 calibration groups. It
can no longer determine the position by itself. Improvements are
uneven elsewhere. Lowest-octave complex RMS error drops from 7.01%
to 6.48% on H1–24 and from 43.74% to 42.91% on H13–24. Substantial
individual harmonic errors remain.

Split the calibration ranks into alternating groups and refit each
independently as a stability check. Across 24 bass keys the median
absolute offset difference is 0.00012 nominal inch. Median clearance
difference is zero, with 15/24 full fits at a bound. Extending the
lower clearance limit to 0.020 inch leaves one at a bound. Split
differences become 0.00026 inch for offset and 0.00031 for clearance.
The scaling ambiguity of the preceding study still applies.

**Motion check.** Use the frozen viscoelastic hammer and fundamental
tip envelope from [the displacement audit](low-scaling.md). A single
conversion between model and pickup units comes from the median dB
ratio at 0.55 s on the 144 training bass strikes. At that time the
median absolute errors on reserved strikes are 1.23 dB in the first
octave and 0.84 dB in the second. The increase from rank 32 to 41
is overpredicted by a paired median 1.71 and 1.47 dB respectively.
This comparison uses spectral shape, so the file volumes do not
set the implied strength of the strikes.

For decay, the conversion cancels. Use every pair with usable low
harmonics at 0.55 and 3.95 s, even when H13–24 are too weak to
score. Values are median amplitude changes in dB. The paired error
is the median of mechanical minus inferred change. Positive means
the simulation sustains too long. The last column repeats the paired
error with the wider clearance range.

| Group | Pairs | Inferred | Mechanical | Paired error | Wider range |
| --- | ---: | ---: | ---: | ---: | ---: |
| E1–D♯2 | 48 | −6.14 | −2.87 | +3.18 | +3.23 |
| E1–D♯2 rank 41 | 12 | −6.53 | −3.26 | +3.18 | +3.26 |
| E2–D♯3 | 44 | −7.99 | −8.02 | +0.28 | +0.40 |
| E3–D♯4 | 19 | −9.29 | −15.15 | −6.14 | −6.09 |

All 48 lowest-octave pairs decay too slowly in the simulation. All
19 qualifying third-octave pairs decay too fast. The latter sample
selects notes still measurable late in the sustain. No E4–B4 pairs
qualify. As a sensitivity check require H1–5 distance at most 0.10
at both ends. The excursions within 0.02 of each minimum distance
must avoid both limits and span a ratio no greater than 1.25.
The 41 remaining lowest pairs give +3.17 dB. All 19 third-octave
pairs pass this check.

**Consequence for the high harmonics.** Hold the inferred 0.55 s
excursion fixed. Compare two ways of obtaining the 3.95 s excursion
with the same robust position. Either infer it from H1–5 again or
multiply the starting value by the mechanical decay ratio. Use the
observed frequency and circuit at each end, with one constant gain
within the strike. Report median absolute error in the change of
H13–24 voltage level, in dB, only for pairs with a resolved high band.

| Group | Pairs | Original fit | Robust, inferred motion | Robust, mechanical decay |
| --- | ---: | ---: | ---: | ---: |
| E1–D♯2 | 37 | 2.31 | 1.25 | 12.06 |
| E1–D♯2 rank 41 | 12 | 2.29 | 0.77 | 10.42 |
| E2–D♯3 | 6 | 13.35 | 12.94 | 16.99 |

Mechanical decay leaves excess high energy on all 37 lowest pairs.
At rank 41 the inferred-motion prediction decays slightly too fast
(−0.77 dB paired bias). The wider clearance range gives −0.66 dB
with inferred motion and +10.61 dB with mechanical decay. The six
next-octave pairs remain poorly explained even with inferred motion.

The bass discrepancy is consistent with insufficient loss of fundamental
motion amplified by nonlinear pickup conversion. The inferred motion
is conditional on a sinusoidal trajectory and the assumed magnetic
field. It is not a displacement measurement. These results argue
against increasing damping uniformly or fitting independent harmonic
tails. They do not identify a loss mechanism or validate a free-running
render.

### Which mechanical losses explain the register change?

The same TestLowHarpCalibration run prints the loss breakdown from
rhodes_harp_dissipation_test.go. It uses the frozen hammer, assembly,
mode loss coefficients and two pickup calibrations above. There is
no parameter search for damping. Use positive dB for attenuation
throughout this section. A larger value means faster decay.

**Accounting for the fundamental.** Split the linear amplitude rate
d into the four contributions in modeLoss.rates. Over interval t
each contributes 20 dᵢ t / ln(10) dB. With A equal to the model's
fundamental displacement envelope times angular frequency at the
start of the interval, the additional attenuation from the existing
amplitude-dependent loss coefficient c is

    10 log10(1 + c A² (1 − exp(−2 d t)) / d).

The test checks the sum against the handoff envelope at both endpoints
to within 1e−9 dB on every strike. This partitions attenuation along
the modeled trajectory. The fractions of elastic energy alone would
not give the same numbers.

Median contributions in dB over 0.55–3.95 s, using the ordinary
clearance range. Each column is a separate median. The two mount
columns give translation and rotation at the elastic center.

| Group | Strikes | Tine | Bar | Translation | Rotation | Amplitude dependent | Total model | Inferred |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| E1–D♯2 | 48 | 1.84 | 0.50 | 0.16 | 0.10 | 0.27 | 2.87 | 6.14 |
| E1–D♯2 rank 41 | 12 | 1.84 | 0.50 | 0.16 | 0.10 | 0.73 | 3.26 | 6.53 |
| E2–D♯3 | 44 | 3.30 | 0.63 | 1.86 | 1.78 | 0.49 | 8.02 | 7.99 |
| E3–D♯4 | 19 | 5.32 | 0.16 | 0.005 | 8.88 | 0.36 | 15.15 | 9.29 |

For E3–D♯4 the four linear terms already exceed the entire inferred
loss on 19/19 strikes. The two mount terms alone exceed it on 12/19,
rotation alone on 8/19. Even eliminating all tine and bar dissipation
could not solve those 12 cases at fixed mode shapes and mount rates.
Only 19 strikes survive this late. Ending at 2.15 s instead gives 41,
of which 40 still lose too much from linear terms alone. At that
earlier endpoint the mount terms alone exceed the total on 7/41.

**Separating linear and amplitude-dependent loss.** Infer excursions
from the low harmonics as above. For two strikes on the same key
write x = 1 / excursion². Under the assumed free decay equation,

    x(end) = exp(2 d t) x(start) + K.

K is common to the strikes at a given interval and key. Take the
difference between ranks 32 and 41 at each endpoint. Ten times the
base-10 logarithm of the end difference divided by the start
difference gives the linear attenuation in dB. The unknown common
displacement scale cancels. Require at least 3 dB greater starting
excursion at rank 41 and no crossing at the end. No launch speed
or cross-file volume comparison enters this estimate. Keep estimates
inconsistent with nonnegative loss visible in the report.

Check this relation by interpolating x(end) at the starting x of
ranks 35 and 38 between the two outer strikes. Their end values
are reserved for scoring. This tests the assumed dependence on
amplitude over the observed range. It cannot independently verify
the extrapolation to infinitesimal motion.

Median linear attenuation in dB. The paired column is model minus
inferred, computed per key. The last column gives the median absolute
attenuation error for the intermediate ranks under the two-strike
relation, with the number of checked strikes in parentheses.

| End | Group | Keys | Inferred | Model | Paired | Intermediate error |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| 3.95 s | E1–D♯2 | 12 | 5.15 | 2.53 | −2.80 | 0.09 (24) |
| 3.95 s | E2–D♯3 | 9 | 6.41 | 6.40 | +0.26 | 0.17 (16) |
| 3.95 s | E3–D♯4 | 4 | 7.26 | 14.60 | +7.97 | 0.10 (8) |
| 2.15 s | E1–D♯2 | 12 | 2.47 | 1.19 | −1.34 | 0.11 (24) |
| 2.15 s | E2–D♯3 | 12 | 3.20 | 3.69 | +0.15 | 0.11 (22) |
| 2.15 s | E3–D♯4 | 10 | 3.90 | 7.03 | +3.18 | 0.07 (19) |

Two second-octave intermediate starts fall outside the bracketing
excursions at each endpoint and are excluded from interpolation.
One lowest-octave pair at 3.95 s is inconsistent with nonnegative
coefficients. The model still underestimates linear loss for all
12 lowest keys at both endpoints. Restricting the longer comparison
to eight keys with unambiguous inversions gives −2.81 dB. Extending
the clearance range gives −2.75 dB on all 12. The extra attenuation
at rank 41 relative to 32 is also underestimated, but by a paired
median of just 0.26 dB at 3.95 s in this octave.

At 2.15 s all ten qualifying third-octave keys have excessive linear
loss. Their rank-41 versus rank-32 difference is underestimated by
0.85 dB. Reducing the amplitude-dependent term would make this
contrast worse. The sign of the linear error is stable with wider
clearance, with median excess +3.24 dB.

**Where the model changes.** Near E3 the existing pilotFrame and
registerZones change the modeled bar section and length scale at
F3 (MIDI 53). Compare 0.55–2.15 s so all four ranks are present
for every key. The last two columns include amplitude-dependent loss.

| Key | Bar | Translation | Rotation | Model total | Inferred total |
| --- | ---: | ---: | ---: | ---: | ---: |
| D3 | 0.36 | 2.30 | 1.82 | 6.75 | 6.71 |
| D♯3 | 0.37 | 2.82 | 2.03 | 7.58 | 5.58 |
| E3 | 0.38 | 3.48 | 2.26 | 8.57 | 5.23 |
| F3 | 0.07 | 0.0035 | 4.36 | 7.11 | 4.93 |
| F♯3 | 0.07 | 0.0025 | 4.27 | 7.15 | 4.45 |
| G3 | 0.08 | 0.0015 | 4.18 | 7.21 | 4.80 |

The simulated elastic energy fraction in translation drops from
0.0004835 at E3 to about 0.0000005 at F3. The rotation fraction
rises from 0.0008061 to 0.0014672. The fundamental frequencies
before and after pitch correction agree to 0.01 Hz at both keys.
The loss change follows the mode shapes. The large excess already
at E3 rules out explaining the whole discrepancy by the F3 change.

These results isolate a problem with the simulated mount contribution
near this transition. The geometry and mount coefficients are both
uncertain. They do not establish which is responsible or where the
real instrument dissipates energy. In the bass the main discrepancy
is a missing baseline loss. The two-strike comparison cannot assign
it uniquely to the tine, tone bar or support. The same ETI recordings
have been examined in earlier studies, and all excursion estimates
remain conditional on the pickup.

### Can the suspension account for the missing bass loss?

Run with the same private LOW_ROOT, LOW_ZIP and decoder setup.
HARP_SUPPORT adds read-only diagnostics to the calibration study.

```sh
HARP_CALIBRATE=1 HARP_SUPPORT=1 go test ./internal/study/struck -timeout=15m -count=1 -run '^TestLowHarpCalibration$' -v
```

**What is known about the hardware.** The [Rhodes service manual](https://www.fenderrhodes.com/org/manual/ch4.html)
describes two adjustable springs per tone generator. The
[service note on sustain](https://www.fenderrhodes.com/service/upper-note-sustain.html)
identifies a possible bypass of the rubber isolation through screw
contact. [US3644656A](https://patents.google.com/patent/US3644656A/en)
places a slot and delayed twist on bars 1–25 and a different twist
on 26–53. This is the basis for the model's E3/F3 boundary. The
[ETI thesis](https://www.dropbox.com/s/cwtgvlb3xu7hul6/2023_ET_Bachelorarbeit_V5.3_DIGI.pdf?dl=0)
by Eduard Telik, appendix C, photos 9 and 10, shows both geometries.
The photos do not establish the exact transition key or dimensions.

Telik reports tightening some tine attachment screws to improve
sustain and resting a screwdriver on the height adjustment screw for
two notes (printed p. 34). His C3 is MIDI 60 (p. 14), so his D4 and
D♯4 are MIDI 74 and 75, outside the present panel. This is evidence
of sensitivity to the mounting conditions. There are no measured
grommet stiffnesses or rail responses here.

**Scope.** Keep the register fit, tuning weight positions, hammer,
loss coefficients and pickup assumptions fixed. Use the preceding
two-strike estimate of linear attenuation from ranks 32 and 41.
The comparison starts at 0.55 s and uses the ordinary clearance
range unless stated otherwise. The 2.15 s endpoint has more upper
keys than 3.95 s. All displayed register summaries are medians over
eligible keys. Positive missing loss means the simulation rings too
long. These are diagnostics of the fundamental in the small-motion
limit. They do not predict the entire voltage waveform.

**Does modal coupling change the answer?** The existing approximation
multiplies each undamped elastic support fraction by its loss factor
and half the modal angular frequency. The fitted factors are 1 for
translation and 0.38948 for rotation. Check the approximation using
the full elastic eigenbasis, including modes above the render cutoff.
Represent the two restraints by their local complex stiffnesses with
the same loss factors. This is a frequency-local diagnostic.

Let vⱼ be the signed translation and rotation components of the
stiffness-normalized eigenvector, D the diagonal matrix of i times
the loss factors, and 0 the tracked tine fundamental. Condense all
other modes into the two support coordinates and solve near ω₀.

    C(z) = Σⱼ≠₀ vⱼ vⱼᵀ / (1 − z² / ωⱼ²)
    z² / ω₀² = 1 + v₀ᵀ (I + D C(z))⁻¹ D v₀

With exp(i z t), Im(z) gives the support decay rate. Apply the same
frequency scaling as the original model and add the existing linear
tine and bar rates separately. The calculation includes coupling
through the support only. Tests check a direct two-mode determinant,
rotation of the coordinate basis, completeness of the support
projection and agreement with the original elastic fractions.

| End | Group | Keys | Inferred linear dB | Original mount dB | Coupled mount dB | Missing original dB | Missing coupled dB |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 2.15 s | E1–D♯2 | 12 | 2.47 | 0.10 | 0.08 | +1.34 | +1.36 |
| 2.15 s | E2–D♯3 | 12 | 3.20 | 1.79 | 1.36 | −0.15 | +0.25 |
| 2.15 s | E3–D♯4 | 10 | 3.90 | 4.04 | 3.99 | −3.18 | −3.02 |
| 3.95 s | E1–D♯2 | 12 | 5.15 | 0.22 | 0.16 | +2.79 | +2.85 |
| 3.95 s | E2–D♯3 | 9 | 6.41 | 2.81 | 2.23 | −0.26 | +0.32 |
| 3.95 s | E3–D♯4 | 4 | 7.25 | 9.17 | 8.94 | −7.97 | −7.27 |

In E2–D♯3 the median absolute linear error at 3.95 s falls from
1.12 to 0.60 dB. The shift in signed error shows why the absolute
error matters. At E3 the 2.15 s mount contribution falls from 5.74
to 4.00 dB, whereas F3 moves from 4.36 to 4.34 dB. Thus the apparent
drop in total mount loss at the bar transition is sensitive to the
diagonal approximation. Neither note loses little enough.

**Mesh check.** Recompute the same assembly with 96 elements per beam
at the original 48-element tuning weight location. Compare rates in
1/s after pitch normalization. Translation and rotation columns use
the original approximation. The coupled rate includes both motions.

| Key | Elements | Translation | Rotation | Coupled |
| --- | ---: | ---: | ---: | ---: |
| D♯3 | 48 | 0.2030 | 0.1461 | 0.2491 |
| D♯3 | 96 | 0.2026 | 0.1458 | 0.2486 |
| E3 | 48 | 0.2503 | 0.1626 | 0.2880 |
| E3 | 96 | 0.2601 | 0.1773 | 0.3077 |
| F3 | 48 | 0.00025 | 0.3135 | 0.3126 |
| F3 | 96 | 0.00024 | 0.3126 | 0.3116 |

The change from translation to rotation persists. The coupled rates
at E3 and F3 nearly coincide on the finer mesh. Individual slotted
bars can be mesh sensitive. At D♯2 the coupled rate moves from
0.0283 to 0.0210/s. Two resolutions establish sensitivity, not
convergence of the slot approximation.

**Can the grommets supply the whole residual?** Keep the elastic
shapes and the original tine and bar rates. Attribute everything
else in the inferred linear loss to two identical restraints.
Let K be total installed reference stiffness (396,418 N/m), U and R
the support energy fractions, and d the inferred linear decay rate.
The common loss stiffness divided by reference stiffness required
by this first-order calculation is

    ηreq = (d − dtine − dbar) / [ω (U + R) / 2].

This replaces both original mount terms in the accounting. The
normalization is a fixed stiffness, independent of frequency. Large
values signal a breakdown of the assumed explanation. They are
not measurements of rubber loss tangent.

A [generalized Maxwell material](https://msecore.northwestern.edu/331/331text.pdf)
with positive branch strengths contributes loss stiffness terms
proportional to x/(1+x²), x = ωτ. For a frequency ratio r ≥ 1,
each term can change only by a factor between 1/r and r. The sum
obeys the same necessary condition. Compare keys of the same pitch
class one or two octaves apart, starting in E1–D♯2.

| End | E1–D♯2 median ηreq | E2–D♯3 | E3–D♯4 | Incompatible one octave | Incompatible two octaves |
| --- | ---: | ---: | ---: | ---: | ---: |
| 2.15 s | 7.79 | 0.515 | 0.077 | 12/12 | 10/10 |
| 3.95 s | 7.99 | 0.496 | 0.075 | 9/9 | 4/4 |

The same pairs fail with wider pickup clearance. The short comparison
also fails on 8/8 and 7/7 pairs passing the ordinary unambiguous-motion
check. These are point estimates with no independent measurement
of their uncertainty. This excludes a single shared relaxation
spectrum as the sole explanation **under fixed elastic shapes and
reference stiffness**. Frequency-dependent storage stiffness can
move the modes. Installed [rubber isolation properties](https://eprints.soton.ac.uk/487483/1/Measurement_modeling_and_analysis_of_the_dynamic_properties_of_resilient_elements_used_for_vibra_1_.pdf)
can also depend on preload and amplitude.

**Power transferred to the harp.** For peak force phasors F at the
screws and rail mobility matrix Y, average power is
Re(Fᴴ Y F)/2. The [mobility formulation](https://dael.euracoustics.org/confs/acoustics2008/data/articles/002408.pdf)
requires the contact responses and their cross terms. No rail
measurement is available. To gauge the required scale only, use
the frozen spring forces at two independent equal contacts, each
with stiffness k = K/2. Their squared amplitudes sum to k times
twice the modal energy times (U + R). Dividing power by twice the
modal energy gives the amplitude decay rate. The implied real
mobility is 2 ω ηreq / K. At 2.15 s the octave medians are 0.01268,
0.00175 and 0.00062 m/s per N.

The frozen-force approximation cannot be used when the rail moves
appreciably. For a lossless spring in series with a purely resistive
receiver of real mobility Y, the normalized loss stiffness seen at
the moving attachment is x/(1+x²), x = kY/ω. It cannot exceed 0.5
even with perfect impedance matching. All 12 lowest keys exceed
this limit at both endpoints. A reactive rail resonance, correlated
motion between mounts, or a changing source mode shape falls outside
this bound. The recordings alone do not identify the harp impedance
or separate energy entering the harp from local dissipation.

**Baseline loss in air.** Apply [Sader's oscillating cylinder result](https://ampc.ms.unimelb.edu.au/afm/ref_files/Sader_JAP_1998.pdf)
locally along the bare tine. Use still air with assumed density
ρ = 1.20 kg/m³ and dynamic viscosity μ = 1.81 × 10⁻⁵ Pa s. At radius
a use Re = ρ ω a² / μ, z = √(−i Re), and imaginary hydrodynamic
response Im[4 K₁(z) / (z K₀(z))]. Integrate half of ρ π a² ω times
that response times squared mass-normalized mode displacement along
the tine. Check quadrature against a finer integral and the high-Re
asymptote. This estimates small-motion drag. It omits aerodynamic
loading of the tuning spring and bar, finite-amplitude wakes and
nearby surfaces. The existing fitted losses could already absorb
some of this contribution.

| End | Median missing bass rate | Missing bass dB | Air dB | Paired remainder dB | Higher keys with insufficient room for bass rate |
| --- | ---: | ---: | ---: | ---: | --- |
| 2.15 s | 0.0961/s | 1.34 | 0.25 | 1.08 | 7/12 second, 7/10 third |
| 3.95 s | 0.0946/s | 2.79 | 0.53 | 2.30 | 6/9 second, 4/4 third |

On all 12 lowest keys the missing loss exceeds the air estimate at
both endpoints. The final column tests whether adding the median
missing rate to the original tine and bar rates would exceed inferred
linear loss even with zero mount dissipation. With wider clearance
the 2.15 s counts are 6/12 and 8/10. A uniform extra rate cannot
explain the keyboard with the existing intrinsic rates.

**Conclusion.** Support coupling matters for the transition but does
little for the bass. The evidence points to revisiting how the tine
and joint share baseline loss before fitting more grommet parameters.
The current assembly treats the tine-to-block attachment as rigid.
These measurements do not identify joint friction as the cause.

### Can rotation or microscopic slip at the tine root explain the decay?

Use the same LOW_ROOT, LOW_ZIP and decoder environment as above.
The diagnostic prints its results without saving a fit or audio.
The regular assembly calculation retains a rigid root.

```sh
HARP_CALIBRATE=1 HARP_ROOT=1 go test ./internal/study/struck -timeout=15m -count=1 -run '^TestLowHarpCalibration$' -v
go test ./internal/study/struck -count=1 -run '^Test(HarpRoot|Assembly)'
```

**Two different interfaces.** [Rhodes' patent, US3418417A](https://patents.google.com/patent/US3418417A/en)
describes the force fit between wire and block. The
[service manual, chapter 6](https://www.fenderrhodes.com/service-manuals/1979/ch6.html)
shows a separate screw clamping the generator assembly to the tone bar.
The screw adjustment reported by [Telik, p. 34](https://www.dropbox.com/s/cwtgvlb3xu7hul6/2023_ET_Bachelorarbeit_V5.3_DIGI.pdf?dl=0)
concerns this second contact. Neither the installed stiffness nor the
friction law of either contact has been measured on the ETI instrument.

**Elastic test.** Add a relative rotation φ to the 48-element assembly.
The bar side keeps the original root angle. A point at distance x on
the tine gains displacement xφ, including the tuning weight. Translation
at the joint is continuous. For the force fit only the tine moves
relative to the bar side. For the screw contact the centered 25 g block
also follows φ. Its existing inertia J contributes the cross term
with the bar-side angular velocity and the extra Jφ̇²/2 kinetic energy.
Leave the rear arm on the bar side. Both are idealizations with the
pivot at the root and no opening or sliding translation.

Set rotational stiffness Kθ = EI(0)/ℓ. Here EI(0) = 0.409 N m² for the
modeled 2.54 mm steel root. The three decade-spaced values of ℓ are
equivalent lengths in bending, used only to probe sensitivity. They
are not measured contact lengths. Keep the existing tuning mass and
its position. Match each flexible mode to the corresponding rigid
tine mode by the mass-weighted displacement overlap on the tine
and tuning mass within 0.5–1.5 times its original frequency.

For each mode the added coordinate gives the joint fraction S of
elastic energy. Verify the sum of fractions, static tip compliance
increment L²/Kθ, rigid limit, and the eigenfrequency identity
∂ ln f / ∂ ln Kθ = S/2. For decay use the original nominal-pitch
normalization, recomputing tine, bar and mount rates on the changed
mode. An additional small joint loss factor η would contribute
ω S η/2 to linear amplitude decay. Divide the remaining required
rate by ω S/2 using the preceding two-strike estimate with p = 2.
This is a sensitivity diagnostic. Large inferred η values exceed
the small-loss approximation and negative ones require adding energy.

Median results for all 12 E1–D♯2 keys. Frequency shifts are relative
to the rigid model at fixed tuning weight. The overtone column gives
the shift of the first tine overtone relative to the fundamental.
The last column uses the 0.55–3.95 s interval.

| Contact | Kθ (N m/rad) | Fundamental (cents) | Overtone ratio (cents) | Joint energy | Required η |
| --- | ---: | ---: | ---: | ---: | ---: |
| Force fit | 4,086 | −0.38 | −0.16 | 0.044% | 1.343 |
| Force fit | 409 | −3.77 | −1.53 | 0.435% | 0.135 |
| Force fit | 40.9 | −37.01 | −13.26 | 4.192% | 0.014 |
| Screw | 4,086 | −0.38 | −0.09 | 0.044% | 1.343 |
| Screw | 409 | −3.77 | −1.01 | 0.435% | 0.135 |
| Screw | 40.9 | −37.31 | −26.73 | 4.257% | 0.014 |

At 409 N m/rad, elastic rotation alone leaves 2.80 dB missing
in the lowest octave versus 2.79 dB with the rigid joint. The same
force-fit compliance shifts the fundamental by −5.78 cents in the
second octave and −9.07 in the third. The screw contact gives −5.82
and −9.00 cents. The corresponding absolute overtone-ratio shifts
in the third octave are 5.19 and 36.80 cents. Mode mixing makes
overtone comparisons less certain, especially at the softer screw
settings. These shifts quantify model sensitivity, not errors against
measured overtone frequencies.

For **both contacts at every tested stiffness**, all 10 qualifying
third-octave keys at 2.15 s and all four at 3.95 s already have too
much linear loss before adding joint damping. The wider pickup
clearance gives the same sign. This conflicts with a shared positive
joint loss as a standalone correction. The two contacts give almost
identical fundamental shifts in the bass, limiting identification
from fundamental decay alone.

**Microscopic slip.** [Deaner et al.](https://engrsd.wiscweb.wisc.edu/wp-content/uploads/sites/709/2014/10/Deaner_Allen_Starr_Segalman-IwanViscousDamping_paper.pdf)
describe amplitude-dependent dissipation in bolted structures. Test
one specific hypothesis, cubic work per cycle, without assuming that
all frictional joints follow that power. At fixed mode shape the peak
moment scales with excursion A and stored energy scales with A².
Cubic work therefore gives an extra decay rate proportional to A.
Compare p = 1 with the existing p = 2 dependence using

    dA/dt = −(d + b A^p) A
    X = A^(−p)
    X(t) = exp(p d t) X(0) + b [exp(p d t) − 1] / d.

Use the continuous limit at d = 0. Keep pickup calibration independent
of these comparisons. Rank is an ordering of strikes, never a velocity
or voltage multiplier. The common excursion scale cancels in inferred
linear loss and relative decay forecasts.

First keep d fixed at the original model value. Attribute all additional
loss on rank 32 to cubic work and predict rank 41 on the same key.
Clamp a negative extra term to zero. No bass key needs clamping.
The predicted rank-41 attenuation is too large on all 12 lowest keys
at both endpoints. Median paired excess is 0.83 dB at 2.15 s and
1.19 dB at 3.95 s. For the eight clear pairs it is 0.69 and 1.29 dB.
The wider clearance gives 0.81 and 1.12 dB on all 12. Even allowing
p = 1, the two-rank estimate still calls for 2.12 dB more linear
loss in the bass by 3.95 s.

Next use only the 0.55 and 2.15 s excursions of ranks 32 and 41 to
determine both step coefficients per key. Predict ranks 35 and 38
from their starting excursion, including a forecast through 3.95 s.
Require the start to be bracketed and both laws to have nonnegative
coefficients. All 34 eligible outer pairs pass this sign check. The
table gives median absolute error of excursion change in dB. The
per-key coefficients are diagnostic and discarded.

| Group | 2.15 s strikes | p = 1 | p = 2 | 3.95 s strikes | p = 1 | p = 2 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| E1–D♯2 | 24 | 0.098 | 0.109 | 24 | 0.094 | 0.157 |
| E2–D♯3 | 22 | 0.068 | 0.110 | 21 | 0.109 | 0.205 |
| E3–D♯4 | 19 | 0.022 | 0.074 | 10 | 0.060 | 0.055 |

The wider clearance gives late errors of 0.110 versus 0.174 dB
in the lowest octave and 0.109 versus 0.212 in the second. These
are small differences on the same piano and conditional on the
magnetic inversion. They test an amplitude dependence, without
locating the physical dissipation.

**Can the same slip explain the pitch change?** Check one explicit
weakly softening contact. Let the initial restoring law be
F(x) = kx − c x|x|, with branches obtained by the
[Masing reversal rule](https://www.sciencedirect.com/science/article/abs/pii/S0020746207002004).
For harmonic displacement of amplitude A the loop area is 4cA³/3
and the in-phase stiffness is k − cA. With linear stored energy kA²/2
the equivalent extra amplitude decay rate h = bA gives fractional
pitch depression 3πh/(4ω) to first order. TestHarpRootSoftening
checks the relation by numerical integration of both branches.
It applies to this hysteresis law and does not bound every form of
contact friction.

Take b from the early p = 1 estimate above, with no pitch fit. Use
the observed change in inferred excursion at 0.55 and 3.95 s to
compute the associated change in h. This is a conditional pitch
check, separate from the late decay forecast. Compare the median
rise in cents from the H3–12 phase clock. The rank-41 early decay
participated in estimating b. The intermediate ranks did not.

| Group | Ranks | Strikes | Observed rise | Predicted rise | Median absolute error |
| --- | --- | ---: | ---: | ---: | ---: |
| E1–D♯2 | 35, 38 | 24 | 7.60 | 0.40 | 7.31 |
| E1–D♯2 | 41 | 12 | 5.64 | 0.56 | 4.87 |
| E2–D♯3 | 35, 38 | 21 | 6.45 | 0.51 | 5.69 |
| E2–D♯3 | 41 | 12 | 5.65 | 0.82 | 4.66 |
| E3–D♯4 | 35, 38 | 10 | 2.15 | 0.54 | 1.49 |
| E3–D♯4 | 41 | 5 | 2.79 | 0.78 | 1.93 |

All qualifying strikes rise between these centers. This interval
differs from the earlier attack study, which found downward motion
between 0.17 and 0.825 s for some strikes. As a cross-check use H2
alone, excluded from the H3–12 clock, in 0.50–0.60 and 3.90–4.00 s
windows. Use the same prepared private bass panel.

```sh
HARP_ROOT=1 go test ./internal/study/struck -count=1 -run '^TestLowHarpRootClock$' -v
```

H2 gives a 7.98-cent median rise for the 24 lowest intermediate
strikes and 5.61 cents for the 12 at rank 41. Median absolute
differences from the H3–12 changes are 0.11 and 0.10 cents. The
wider pickup clearance gives predicted rises of 0.38 and 0.53 cents.
Both pitch estimates use electrical recordings and cannot separate
mechanical motion from changes in pickup phase or recording speed.

**Decision.** Keep the rigid reference. The compliance probes show
why an extra lossy joint with one shared setting would aggravate
the higher-register error. A rate proportional to amplitude merits
further study alongside baseline loss. Its small forecast advantage
does not identify the contact and its associated softening explains
only a fraction of the observed pitch rise. No fitted bank, render
or listening comparison changed.

### Does the pickup pull the pitch up as the tine settles?

Use the prepared LOW_ROOT, LOW_ZIP and decoder setup above. The
Go study reads the existing assembly and recordings without writing
a fit or render.

```sh
go test ./internal/study/struck -count=1 -run '^TestHarpRestoring'
HARP_RESTORING=1 go test ./internal/study/struck -timeout=15m -count=1 -run '^TestLowHarpRestoring$' -v
```

**Check the observation first.** Use 36 keys from E1 through D♯4,
the same nine calibration ranks per key and the same two circuit
corrections as the pickup study. Estimate excursion from normalized
H1–5 magnitudes and pitch from the H3–12 phase clock. A constant
change of recording gain cancels. Require the ordinary cycle quality
checks without requiring a measurable H13–24 band. A clear excursion
requires a distance at most 0.10 and all matches within 0.02 of the
best distance to span a ratio of at most 1.25, clear of the grid ends.

For each of the six pairs of reserved ranks 32, 35, 38 and 41 on
a key, take the lower rank at 0.55 s as the target. Compare the
higher rank at that time and again when it first decays through
the target excursion. Require a larger starting excursion, clear
starts and clear bracketing points. Interpolate log pitch against
log excursion between adjacent 0.20 s centers, stopping at a missing
frame. No force model or pitch fitting enters this check.

| Group | Keys | Pairs | Median absolute difference at 0.55 s (cents) | At equal excursion | Closer |
| --- | ---: | ---: | ---: | ---: | ---: |
| E1–D♯2 | 11 | 53 | 2.824 | 0.076 | 53 |
| E2–D♯3 | 12 | 70 | 1.803 | 0.048 | 70 |
| E3–D♯4 | 12 | 72 | 0.676 | 0.031 | 68 |

The higher ranks initially sound lower in pitch on median. The
median signed differences at equal excursion are −0.003, −0.024
and −0.031 cents respectively. Allowing clearance down to 0.020 inch
also gives 0.065 cent median absolute mismatch on 55 bass pairs.
Pairs share strikes. These are repeatability figures conditional on
the pickup inversion, with no independent measurement of displacement.
The two estimators use different features of overlapping harmonics
and the pitch clock also sets the cycle length.

**Bending and inertia.** Use the 48-element fundamental of the
rigid assembly. Follow the competing terms in
[Venstra, Westra and van der Zant, Eq. 2](https://repository.tudelft.nl/file/File_a51ea5e8-f158-404d-9e63-884810e7aaec?preview=1#page=2)
and compute the coefficients for each modeled tine. Normalize its
shape φ to unit tip displacement. Write y = qφ, J(s) = ∫₀ˢ φ′² ds
and axial retraction = q²J(s)/2 to leading order. For modal mass M
and stiffness k, the energy terms are

- kinetic energy (M + Bq²) q̇²/2 with B = ∫ρₗJ² ds + mₛJ(sₛ)²,
  including the tuning mass at its fitted position,
- elastic energy (kq² + Cq⁴)/2 with C = ∫EI φ″²φ′² ds.

Keep the bar and support linear. At peak tip motion A the leading
fractional frequency shift is (3C/4k − B/4M)A². Six-point Gaussian
quadrature integrates the element polynomials. For a uniform
clamped-free beam the numerical check recovers the small difference
(0.306682 − 0.287298)(A/L)².

**Magnetic attraction.** [Rhodes' MK8 guide, chapter 5](https://rhodesmusic.com/wp-content/uploads/2023/07/MK8-User-Guide.pdf#page=29)
warns of upward pitch changes on long bass tines near the pickup.
That observation on a different model provides a direction to test.
[Shear and Wright](https://www.mat.ucsb.edu/Publications/Shear_Wright_NIME_2011.pdf#page=2)
describe the position dependence of the electrical signal. For the
mechanical force, approximate the tip as a small linearly induced
moment with potential −E|H|², following the field dependence in
[Bruus, §10.3](https://homes.nano.aau.dk/lg/Lab-on-Chip2008_files/HenrikBruus_Microfluidics%20lectures.pdf#page=187).
Here H is dimensionless. Use both field components of the same
two sloping faces as the sensing calculation. In units of half-width
W = 3.175 mm, the axial component reproduces the slope-1.2 ridge
integral. Keep the existing fixed-gap sensing inversion. For force
only, include the gap increase q²J(tip)/2 along the tip trajectory.

With u = q/W, a = A/W and F = d|H|²/du along that path, the first-order
fractional shift is −E ⟨cos θ F(a cos θ)⟩/(a k W²). Average over
512 midpoint angles on a half cycle. Treat static pull as included
in the calibrated offset. Check the derivative by finite differences,
the projection with a known cubic force and convergence against
2,048 angles. This approximation neglects the finite magnetic extent
of the steel, saturation and changes in orbit shape.

**One force scale.** Fit E ≥ 0 by least squares on the change in
pitch from 0.55 to 2.15 s after subtracting the bending prediction.
Use only clear pairs on the 16 training keys below E3 and the nine
calibration ranks. Keep E fixed for all other times, strikes and
keys. Both endpoint excursions come from the recording. This tests
the restoring law conditional on motion. It cannot forecast decay.

With nominal clearance constrained to 1/16–1/8 inch, 134 of 144
training strikes qualify and E = 41.70 µJ in this field normalization.
The largest estimated static displacement across keys is 0.098 mm,
the largest absolute change in small-signal stiffness is 6.8% and the
largest magnetic shift across clear frames is 43.64 cents. These
are model estimates. First-order averaging may leave appreciable
error at this scale. Absolute tuning cancels in the pitch differences.

The table covers **reserved strikes** from 0.55 to 3.95 s. Each
pitch column is a separate median in cents. Errors are medians of
absolute errors per strike. The final column counts improvements
over constant pitch. The first three rows require clear excursion
at both ends. The last two include ambiguous excursions.

| Group | Strikes | Measured rise | Bending | Bending + pull | Flat error | Combined error | Improved |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| E1–D♯2 | 41 | 7.18 | −0.13 | 7.76 | 7.18 | 2.58 | 40 |
| E2–D♯3 | 44 | 5.73 | −0.13 | 6.76 | 5.73 | 1.28 | 44 |
| E3–D♯4 | 19 | 2.17 | −0.10 | 3.58 | 2.17 | 0.61 | 19 |
| E1–D♯2 all | 48 | 6.95 | −0.14 | 7.66 | 6.95 | 2.34 | 47 |
| E1–D♯2 rank 41 all | 12 | 5.64 | −0.29 | 5.35 | 5.64 | 2.19 | 12 |

For the lowest octave the combined error is 0.92 cent over the early
interval on 41 clear reserved strikes. During 2.15–3.95 s, outside
the fitting interval, it is 1.23 cents versus 4.34 for constant
pitch on 47 clear strikes. All 47 improve. Only 19 of 48 strikes in
the highest octave retain usable observations at both ends of the
long interval, so interpret that register cautiously.

**Sensitivity.** Relaxing minimum clearance to 0.020 inch and
repeating the same training procedure gives 21.80 µJ on 132 strikes.
On the same 48 bass strikes the predicted rise drops to 4.30 cents
with 2.92 cents error. At rank 41 it drops to 3.34 cents with 2.90
cents error. Both fits improve the same count of bass strikes. The
force scale depends strongly on the inferred pickup position.

**Decision.** The repeatable link between excursion and pitch is
stronger evidence than the numerical value of the magnetic force.
Bending alone predicts the wrong direction in the median. Attraction
explains much of the rise, with substantial errors on individual
keys. A conservative field supplies no net energy loss per closed
cycle, so the missing damping remains unresolved. This check also
leaves the attack before 0.55 s open. The instrument and listening
assets are unchanged.

### Can the magnetic field predict a complete strike?

Run the time-domain test with the same LOW_ROOT, LOW_ZIP and decoder
as the preceding study. It writes no audio or model files.

```sh
go test ./internal/study/struck -count=1 -run '^TestHarpCoupled'
HARP_COUPLED=1 go test ./internal/study/struck -timeout=15m -count=1 -run '^TestLowHarpCoupled$' -v
```

**What changes.** Start each strike with the existing rank-dependent
hammer speed and stationary assembly. Keep the 48-element mode shapes,
viscoelastic hammer, spreading contact and loss coefficients. Recompute
the field and currents during contact and throughout the free response.
All retained vertical modes contribute to the total displacement x and
receive the corresponding magnetic forces. Use the fundamental tip
displacement q for axial retraction. The same curved trajectory now
enters both sensing and force. There is no measured pitch, phase,
excursion or decay envelope supplied during playback.

For the fundamental, transform to a constant-mass coordinate
u = q + Bq³/(6M) to the order of the preceding energy expansion.
Use q = u − Bu³/(6M) and apply dq/du to the contact and field forces.
The extra restoring force per mass in physical units is
−(8/3)ω²(3C/(4k) − B/(4M))u³. Propagate each damped linear oscillator
exactly for a half step on either side of the nonlinear impulses.
Apply the existing energy-dependent loss as a velocity force
−2b[(v + d u)² + ω²u²]v in solver units. Its weak-loss cycle average
gives the earlier amplitude law.

**One field and two current paths.** Evaluate H at the moving tip
with the preceding pole geometry. With fixed effective inductance,
use static potential −E|H|² and linkage λ = D Re(H). Subtract the
static force at rest because the fitted offset includes the static
pull. For the [reciprocal transducer](https://iopscience.iop.org/article/10.1088/0964-1726/21/10/105039),
the induced source e = −dλ/dt and reaction force i∇λ use the same
gradient. This is a reduced model with an axial coil sensitivity.
It does not solve a three-dimensional magnetization problem.

For n parallel coils in the active group, let iₗ be its circulating
current contribution and iₛ the current in the volume load. Set
n = 4 for MIDI 28–31 and 3 elsewhere. With S = 1/4 + 23/3, use
R = 180 Ω per coil, L = 0.9 H / S per coil and a 10 kΩ load.

    L diₗ/dt + R iₗ = (1 − 1/n)e
    SL diₛ/dt + (SR + 10000)iₛ = e/n
    i = iₗ + iₛ/n

Solve for the two midpoint currents and the induced voltage together.
The voltage depends on the velocity after half the current impulse.
The load sees 10000 iₛ with the existing wiring polarity. Average
four substeps per 48 kHz sample and apply the assumed 35 Hz edit
after the circuit. The control keeps the same pickup, mechanics and
voltage calculation with the two magnetic forces disabled. It is an
isolation test and draws no mechanical energy for its output.

**Checks.** Verify the two field gradients by finite differences and
the circuit work against resistive heat plus inductor energy. In a
two-mode test with no hammer or mechanical loss, the worst relative
energy imbalance stays below 2 × 10⁻⁶ at four substeps and falls by
more than 65% on doubling from two. A prescribed sinusoidal motion
checks time-domain electrical power against the harmonic sum below
within 0.04% at three excursions in both group sizes.

**Calibration.** Keep the ordinary clearance range, existing per-key
pickup positions and training split of the preceding study. Estimate
three shared scales on 134 training strikes with clear excursions at
0.55 and 2.15 s. No per-key pitch, launch or damping correction is
fitted. Same-key calibration strikes still supply pickup positions.
Absolute recording gain cancels.

1. Reuse E = 41.70 µJ from the first-order pitch calculation.
2. Set U to the median ratio of inferred displacement at 0.55 s to
   the frozen mechanical envelope in [solver units](low-scaling.md).
3. Regress the excess log amplitude loss over the same interval on
   the electrical loss per D². For each of eight 0.20 s midpoint
   intervals interpolate log excursion between the two endpoints.
   Sum harmonic power for a sinusoid of amplitude A using the real
   part of the circuit admittance seen by the active coil. Divide by
   Mω²A² for the log amplitude rate. Use the unforced mechanical loss
   as the baseline. This approximation gives D = 1.060 mWb turns.
   Under a linear induced-moment approximation, completing the square
   in E|H|² + Di Re(H) + Li²/2 gives a consistency condition D² ≤ 2EL.
   The estimate is 12% of this limit in squared units.

**Scale warning.** U = 117.69 m/s per launch unit would imply that
speed at rank 42. The earlier E1/42 viscoelastic audit at U = 1
gave 0.672 mm compression. Direct rescaling would imply 79 mm.
The shared effective hammer mass from the earlier A2 reference is
0.112 g. For context, [Sønderbo, table 3.2](https://vbn.aau.dk/ws/files/719175589/Master_Thesis_Real_time_physical_model_of_the_Rhodes_Electric_Piano_Tobias_Sonderbo.pdf#page=18)
uses 11 g and a maximum speed of 4 m/s in a different Rhodes model.
Neither quantity was measured on the ETI instrument. The fitted
conversion is incompatible with a literal hammer interpretation.
The dimensions, speed, contact and magnetic scales must be treated
as conditional. The electrical estimate can also absorb errors in
mechanical damping.

**Reserved strikes.** Render ranks 32, 35, 38 and 41 on all 36 keys
for 4.2 s, starting at impact. Compare each voltage signal with the
recording using its own H3–12 clock. Use uncorrected voltage spectra
because the model includes the load and edit. Require the previous
cycle quality checks on all three traces. For H13–24 also require
the recording to pass the high-band checks at both ends. Retain weak
model harmonics when the clock remains available. The fractions below
give paired strikes over usable recordings. All errors are medians
of per-strike absolute differences. Each other column is also a
separate median. Improvements count paired reductions in error.

| Group | Pitch interval (s) | Pairs | Measured change (cents) | Coupled | Error without forces | Coupled error | Improved |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| E1–D♯2 | 0.55–2.15 | 48/48 | 3.08 | 1.37 | 3.18 | 1.75 | 48 |
| E1–D♯2 | 0.55–3.95 | 48/48 | 6.95 | 2.75 | 7.15 | 4.19 | 46 |
| E1–D♯2 rank 41 | 0.55–3.95 | 12/12 | 5.64 | 0.87 | 5.94 | 4.25 | 12 |
| E2–D♯3 | 0.55–2.15 | 47/48 | 2.64 | 3.15 | 2.79 | 0.80 | 44 |
| E2–D♯3 | 0.55–3.95 | 37/44 | 6.15 | 6.29 | 6.19 | 1.17 | 37 |
| E3–D♯4 | 0.55–2.15 | 24/41 | 1.40 | 2.07 | 1.49 | 0.68 | 18 |
| E3–D♯4 | 0.55–3.95 | 0/19 | — | — | — | — | — |

The third octave has no valid three-way late comparison. A failed
clock prevents scoring even if the recording still sustains. Selection
can favor the longer-lived model outputs. The weak-field synthetic
test reproduces the preceding first-order estimate within 10⁻⁹ in
fractional frequency. Repeating F1, F2 and F3 rank 41 at eight
substeps gives relative waveform RMS differences of 0.0067%, 0.0100%
and 0.0208% over 4.2 s and heat differences below 0.002%.

**Attack.** Use the earlier five-frame spectral score on the first
96 ms with one opening RMS per signal. Independently estimate the
pitch change from H2 between 120–220 ms and 750–900 ms. All 144
reserved strikes yield an estimate.

| Group | Attack score without forces | Coupled | Improved | Recorded H2 glide (cents) | Coupled glide | Glide error without forces | Coupled error |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| E1–D♯2 | 40.04 | 40.33 | 7/48 | +0.75 | +0.42 | 1.41 | 0.79 |
| E1–D♯2 rank 41 | 37.65 | 37.57 | 4/12 | −7.13 | +0.05 | 7.04 | 7.15 |
| E2–D♯3 | 12.89 | 12.94 | 22/48 | +1.00 | +1.07 | 1.10 | 0.25 |
| E3–D♯4 | 14.60 | 14.35 | 15/48 | +0.57 | +0.78 | 0.65 | 0.26 |

**Harmonic decay.** Measure the change in each band's coherent
power in dB from 0.55 s. A less negative change means more sustain.

| Group | Band | End (s) | Pairs | Measured change | Coupled | Error without forces | Coupled error | Improved |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| E1–D♯2 | H6–12 | 3.95 | 48/48 | −13.62 | −7.15 | 7.53 | 5.68 | 48 |
| E1–D♯2 | H13–24 | 3.95 | 37/37 | −21.60 | −11.89 | 12.04 | 9.92 | 37 |
| E1–D♯2 rank 41 | H13–24 | 3.95 | 12/12 | −19.35 | −8.30 | 11.98 | 11.26 | 12 |
| E2–D♯3 | H6–12 | 3.95 | 37/44 | −22.06 | −28.53 | 3.83 | 4.78 | 19 |
| E2–D♯3 | H13–24 | 2.15 | 23/23 | −16.27 | −15.28 | 6.57 | 3.82 | 19 |
| E2–D♯3 | H13–24 | 3.95 | 6/6 | −29.28 | −30.82 | 14.78 | 12.07 | 3 |
| E3–D♯4 | H6–12 | 2.15 | 24/41 | −22.64 | −34.59 | 10.03 | 11.88 | 0 |

**Decision.** Feedback helps the pitch rise, especially in the
second octave. In the lowest octave it leaves a large deficit at
rank 41. The preceding calculation supplied inferred excursions at
both ends and gave a 5.35-cent rise there. The complete simulation
predicts just 0.87 cent. Several assumptions change together,
including the trajectory, the sensor gap during motion and the
current feedback. The difference cannot be attributed to one of
them alone. The early downward glide is absent. Increasing electrical
loss globally would risk aggravating the fast upper decay. Keep this
as a research solver. Establish a consistent hammer-to-tip motion
scale before interpreting magnetic parameters or changing the player.

### Where does the 118 m/s hammer scale come from?

Use the same LOW_ROOT, LOW_ZIP and decoder. This audit traces the
viscoelastic strikes **before magnetic feedback**, the exact reference
that set the speed scale in TestLowHarpCoupled. It reads 468 strikes
on 36 keys, including 144 reserved strikes. It writes no fit or audio.

```sh
go test ./internal/study/struck -count=1 -run '^TestHarpEnergy'
HARP_ENERGY=1 go test ./internal/study/struck -timeout=15m -count=1 -run '^TestLowHarpEnergy$' -v
```

**What the recordings constrain.** [Telik, pp. 31–32](https://www.dropbox.com/s/cwtgvlb3xu7hul6/2023_ET_Bachelorarbeit_V5.3_DIGI.pdf?dl=0)
reports sorting dynamics by peak level without measuring key force
or speed. Use the same normalized H1–5 magnitudes at 0.55 s and
pickup calibration as before. A change of recording gain cancels.
Multiplying clearance, offset, half-width and excursion by any common
factor c divides the ridge field by c. Normalizing the spectrum removes
this change too. Absolute displacement therefore inherits the assumed
3.175 mm half-width. The following energy requirements depend on that
choice and on the sinusoidal inversion.

On the same 134 clear training pairs the inferred excursion divided by
the mechanical envelope reproduces U = 117.692 m/s per launch unit.
The 10th and 90th percentiles are 93.94 and 151.46. U scales the
entire mechanical trajectory, including indentation. It is the speed
at rank 42 under this convention. Multiplying only hammer speed in
the nonlinear solver would change the contact itself.

**Check the normalization.** For a mass-normalized fundamental, let
T and P be tip and strike-point amplitudes. The tip mass M = 1/T²
and force projection g = P/T give the single-mode driving-point mass
M/g² = 1/P². The existing hammer mass is 0.25 times the A2 *tip*
mass, giving 0.11218 g for every key. It is independent of the mass
seen at the strike point. For the lowest octave the median tip mass
is 0.623 g, g = 0.1665 and M/g² = 22.48 g. The last figure concerns
one mode. Other modes participate in the short contact.

With all modes of each 48-element assembly before pitch scaling, sum
PⱼTⱼ/ωⱼ² and compare with static displacement at strike x per unit
tip force. For support offset b and tip distance L the independent
solution is

    1/K_translation + (L−b)(x−b)/K_rotation + ∫₀ˣ (L−s)(x−s)/EI(s) ds.

The maximum relative discrepancy is 4.9 × 10⁻¹⁵ over 36 keys.
This verifies the projection and units within the assumed assembly.

**Trace the actual impulses.** Record every hammer impulse and modal
velocity jump at 192 kHz. At each step add the signed fundamental
jump to a complex accumulator, then rotate and attenuate it by
exp((iω−d)Δt). Define C as its final magnitude divided by the sum of
absolute jumps. Define G as that sum divided by |g|J/M, where J is
total hammer impulse. With launch speed v, hammer mass m, rebound
energy fraction R and envelope ratio D from separation to 0.55 s,

    A(0.55) = v (1 + √R) (m/M) |g| G C D / ω.

Each strike rebounds. This reconstruction agrees with the handoff
envelope within 10⁻⁹ relative error for all 468 strikes. On the 12
lowest rank-41 strikes the median pressure-patch correction G is
1.0049, C is 0.9890 and D is 0.9345. Finite pulse cancellation in
the fundamental and early free decay are small here. The dominant
reduction occurs in projecting hammer momentum onto that mode.

Median percentages of launch energy at separation follow. Columns
are independent medians. Higher tine modes and the remaining bar and
support modes are separated by the existing mode classification.

| Group | Strikes | Rebound | Fundamental | Higher tine | Other | Contact loss | Modal loss |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| E1–D♯2 | 48 | 86.29 | 1.82 | 6.46 | 1.03 | 3.72 | 0.62 |
| E1–D♯2 rank 41 | 12 | 83.58 | 1.81 | 8.72 | 1.22 | 4.02 | 0.62 |
| E2–D♯3 | 48 | 93.09 | 2.19 | 0.03 | 0.38 | 3.87 | 0.28 |
| E3–D♯4 | 48 | 93.76 | 1.72 | 0.002 | 0.28 | 4.12 | 0.12 |

**Energy test.** Take 4 m/s as a generous speed for every strike,
using [Sønderbo, table 3.2](https://vbn.aau.dk/ws/files/719175589/Master_Thesis_Real_time_physical_model_of_the_Rhodes_Electric_Piano_Tobias_Sonderbo.pdf#page=18)
as a comparison model. Its 11 g and 4 m/s are assumptions for a
different hammer. At that speed the current hammer carries 0.897 mJ.
Estimate the energy required in the linear fundamental at 0.55 s
as E = M(ωA)²/2 using nominal pitch. Even perfect transfer with no
subsequent loss would require m ≥ 2E/v². All values below are medians.
The last column counts strikes exceeding the current launch budget.

| Group | Inferred A (mm) | E (mJ) | Ideal minimum mass (g) | Ideal minimum speed with 0.112 g (m/s) | Over budget |
| --- | ---: | ---: | ---: | ---: | ---: |
| E1–D♯2 | 9.63 | 3.40 | 0.425 | 7.79 | 48/48 |
| E1–D♯2 rank 41 | 13.30 | 6.71 | 0.839 | 10.94 | 12/12 |
| E2–D♯3 | 5.46 | 3.06 | 0.382 | 7.38 | 48/48 |
| E3–D♯4 | 2.82 | 2.61 | 0.326 | 6.82 | 46/48 |

The stricter inversion check leaves 41/41, 48/48 and 46/48 over
budget in the three octaves. The alternative 11 g energy budget
of 88 mJ covers all 144. This establishes energy availability only.
Changing the absolute field length by c scales E by c². Keeping the
current dimensionless trajectories and forcing U down to 4 m/s by
field rescaling alone would require a half-width of just 0.108 mm.

**Can a heavier hammer deliver that energy through the same pulse?**
Hold the time course of force and its modal projections fixed up
to a common multiplier. Calculate modal work W by summing
M Δvⱼ(vⱼ + Δvⱼ/2) at each kick. This includes modal loss during
contact. For this fixed pulse define Mₚ = J²/(2W) and let f be the
fraction of W remaining in the fundamental. Passivity requires

    W ≤ vJ − J²/(2m)
    J ≤ 2v / (1/m + 1/Mₚ)
    E_fund ≤ f J_max²/(2Mₚ).

On the lowest rank-41 strikes Mₚ has median 3.32 g and f is 14.6%.
Removing contact loss at the current mass raises the available
fundamental energy by only 2.1% in median. With 11 g and the same
normalized pulses, even zero contact loss and no subsequent decay
leave 3/12 below the required energy, including 2/8 clear inversions.
One ambiguous case still fails as m tends to infinity. Across all
reserved strikes the 11 g pulse bound fails on four lowest-octave
strikes and none higher. A different mass would change contact
duration and the impulse spectrum. These bounds isolate the role of
the existing pulse and do not predict the response of an 11 g hammer.

**Check without an absolute ruler.** Compare same-key excursion at
0.55 s between ranks. Global speed and field-length conversions cancel.
These are median dB increases from rank 32, with 12 keys per row.
The last column gives the paired median excess at rank 41.

| Group | Inferred 35 / 38 / 41 | Mechanical 35 / 38 / 41 | Excess at 41 |
| --- | ---: | ---: | ---: |
| E1–D♯2 | 2.82 / 5.80 / 6.86 | 2.89 / 5.76 / 8.58 | +1.71 |
| E2–D♯3 | 2.65 / 4.82 / 7.06 | 2.93 / 5.79 / 8.53 | +1.47 |
| E3–D♯4 | 2.37 / 4.39 / 6.10 | 3.10 / 6.03 / 8.71 | +2.75 |

The eight clear lowest pairs at rank 41 give +2.33 dB. A common
rescaling cannot fix this relative discrepancy. Impact, rank mapping,
early damping and inversion error can all contribute.

**Decision.** The current hammer inertia and pickup length cannot
jointly support a literal physical interpretation at the comparison
speeds. The projection checks found no missing unit conversion.
Constrain effective hammer inertia and contact duration together
before refitting magnetic parameters. The recording alone cannot
identify a unique mass, speed or pole dimension. No change was made
to hammer parameters, the coupled solver or the listening assets.

### Can a hammer specified in SI units drive the coupled tine?

Use the prepared LOW_ROOT, LOW_ZIP and decoder. This Go experiment
runs in memory and leaves the player and fitted banks unchanged.

```sh
go test ./internal/study/struck -count=1 -run '^TestHarp(SI|Coupled)'
HARP_SI=1 go test ./internal/study/struck -timeout=20m -count=1 -run '^TestLowHarpSI$' -v
```

**Fitted quantities.** Specify one effective moving mass m in kg, a
rank-42 speed V in m/s and the lowest zone's instantaneous contact
force F₀ in newtons at d₀ = 0.5 mm. For an ideal pivot with inertia I
and normal tip speed r times angular speed, equating kinetic energies
gives m = I/r². A measured part weight alone need not give this mass.
The fitted value describes the contact coordinate in the model.

Keep the rank ramp v = V × 0.01^((42−rank)/41), the existing relative
hardnesses of the five zones, the spreading patch, the 3/2 exponent
and the standard linear solid with relaxed fraction 0.9 and time
constant 0.1 ms. The instantaneous elastic term is F₀(d/d₀)^1.5
in the lowest zone. Multiply by relative zone hardness, relaxation
and the indentation gradient. Apply the resulting impulse divided
by m to the hammer and the projected opposite impulse divided by the
common modal mass 1/T² to the assembly. Displacements throughout
this contact are in metres.

The hammer can unload while still travelling upwards. Track it
through gaps in contact until it retreats below the starting plane
without loading the tine. Count positive-force episodes, with no
tension and no reset of the relaxation state between episodes.
This approximates escape. The model omits the rest of the action
and its mechanical stops.

Use the same tuned modes, strike point, pickup positions, magnetic
scales, circuit and modal loss as the coupled study. Converting
modal velocities to m/s requires dividing the old coefficient of
squared velocity by U². The earlier U = 117.692 survives only in
that unit conversion and in the comparison run. It never multiplies
the new launch speed. Integration uses four substeps at 48 kHz.

**Search.** Use the same 134 clear training strikes. The starting
force reference is 85.74 N, obtained by evaluating the different
power law in [Sønderbo, table 3.2](https://vbn.aau.dk/ws/files/719175589/Master_Thesis_Real_time_physical_model_of_the_Rhodes_Electric_Piano_Tobias_Sonderbo.pdf#page=18)
at 0.5 mm. This establishes a search scale only. Test nine masses,
seven maximum speeds from 1 to 4 m/s by 0.5 and six force multipliers
from 1/16 to 2 by powers of two. Refine the best speed and force at
each mass over ±0.25 m/s in 0.125 steps and ±1 octave in half-octave
steps, retaining the speed bounds and upper force bound. This gives
378 initial and 176 local combinations.

Screen each setting with the coupled solver through escape. Require
escape within 50 ms, contact loss fraction between −0.0001 and 1
and compression below the reference depth corresponding to the
patch limit. Estimate excursion at 0.55 s by propagating the
fundamental envelope analytically after escape using the existing
loss coefficients. Select by RMS error of the excursion ratio in dB.
For the leading setting at each mass, repeat with the full coupled
simulation through 0.60 s. Measure half the peak-to-peak primary
displacement over four nominal periods centered on 0.55 s. Select
the smallest coupled training RMS. The spectral attack score has no
role in selection. Neither speed nor contact is adjusted per strike.

**Mass profile.** Each row uses its own best screened speed and force.
The last column reports median attack error on the same training
strikes. The full coupled calculation only compares these finalists.

| Mass (g) | V (m/s) | F₀ (N) | Screen RMS (dB) | Coupled RMS (dB) | Attack |
| ---: | ---: | ---: | ---: | ---: | ---: |
| 2.750 | 4.000 | 2.68 | 3.168 | 3.296 | 31.58 |
| 4.125 | 4.000 | 10.72 | 1.704 | 1.719 | 17.06 |
| 5.500 | 3.125 | 3.79 | 1.714 | 1.729 | 15.10 |
| 6.875 | 2.625 | 5.36 | 1.733 | 1.746 | 14.91 |
| 8.250 | 2.375 | 171.49 | 1.749 | 1.752 | 15.85 |
| 9.625 | 2.125 | 5.36 | 1.848 | 1.851 | 17.50 |
| 11.000 | 2.125 | 3.79 | 2.135 | 2.125 | 20.64 |
| 16.500 | 2.750 | 2.68 | 2.213 | 2.237 | 28.87 |
| 22.000 | 4.000 | 2.68 | 2.859 | 2.919 | 44.18 |

The selected 4.125 g setting hits the speed ceiling. Its rank-42
momentum is 16.5 mN s, compared with 17.2, 18.0 and 19.6 mN s for
the next three masses. Those four fits span just 0.033 dB in
coupled RMS despite large changes in stiffness. The grid establishes
a tradeoff. It cannot identify the original hammer mass or construct
a confidence interval. Selection also depends on the assumed pickup
half-width and the unmeasured speed ramp.

**Reserved strikes.** Freeze 4.125 g, 4 m/s and 10.718 N. Compare
against the previous coupled study with magnetic feedback enabled
in both runs. Each starts from rest and renders 4.2 s. Report
median absolute excursion error at 0.55 s and the earlier five-frame
spectral attack score. Lower is better. Wins count paired reductions.
The rank-41 subset is included in the first row.

| Group | n | Previous excursion (dB) | SI (dB) | Wins | Previous attack | SI attack | Wins |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| E1–D♯2 | 48 | 1.32 | 1.13 | 25 | 40.33 | 21.22 | 46 |
| E1–D♯2 rank 41 | 12 | 1.58 | 1.54 | 9 | 37.57 | 25.51 | 11 |
| E2–D♯3 | 48 | 0.87 | 0.89 | 23 | 12.94 | 13.45 | 13 |
| E3–D♯4 | 48 | 1.54 | 1.20 | 34 | 14.35 | 12.55 | 25 |

The 41 clear bass inversions give 1.08 dB median absolute error.
At rank 41 the signed bass excursion bias is +1.32 dB. The SI
hammer still drives these hard strikes too strongly on median.

**Impact checks.** Report medians over all reserved strikes. Duration
sums positive-force time. Force and depth are per-strike maxima.
Rebound and modal energies are fractions of launch energy at hammer
escape. Modal columns use the quadratic energy in the corresponding
canonical coordinate. Contact loss is launch energy less rebound
and integrated contact work on the modes. The table omits other
modes, field storage and losses in the assembly and circuit.

| Group | Active (ms) | Depth (mm) | Force (N) | Rebound | Contact loss | Fundamental | Higher tine |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| E1–D♯2 | 2.54 | 0.498 | 9.95 | 28.41% | 2.19% | 41.77% | 10.08% |
| E1–D♯2 rank 41 | 2.47 | 0.728 | 17.85 | 26.88% | 2.50% | 41.12% | 11.53% |
| E2–D♯3 | 1.94 | 0.608 | 13.44 | 24.97% | 1.93% | 48.09% | 4.28% |
| E3–D♯4 | 1.46 | 0.701 | 17.67 | 33.80% | 2.95% | 51.26% | 0.32% |

Three bass and two second-octave strikes have multiple force episodes.
The other 139 have one. Repeated loading alone cannot account for
the broader bass attack improvement. The largest compression is
1.083 mm or less. All 144 strikes lose energy at the contact.
[Muenster and Pfeifle, §3.1.1](https://www.conforg.fr/isma2014/cdrom/data/articles/000062.pdf#page=3)
report 6.42 ms average contact from high-speed video of a Mk I.
Our positive-force times are shorter. The instruments, velocities
and definitions of contact differ, so this is an unresolved check
on contact duration rather than an ETI training target.

The tests cover the rigid-plane elastic limit, impulse projection,
unit conversion, unloading, recontact and escape. With no damping
or field the elastic assembly recovers launch energy within 0.01%
at 16 substeps in the synthetic tests. Doubling the study rate from
four to eight substeps on rank 41 at F1, F2 and F3 changes contact
time by at most 2.61 μs and the fundamental energy fraction by less
than 0.000007. Relative waveform RMS error is below 0.026%.

**Remaining errors.** On the 12 lowest rank-41 strikes the measured
early H2 glide is −7.13 cents in median, versus +0.06 cents in SI.
Between 0.55 and 3.95 s the recording rises 5.64 cents, the previous
model 0.87 and SI 0.95. H13–24 falls 19.35 dB, 8.30 dB and 8.42 dB
respectively. Across the 37 comparable second-octave strikes the
late pitch-change error goes from 1.17 to 1.34 cents. The third octave
still has no valid three-way 3.95 s pitch comparison. The SI hammer
improves the bass transient while leaving the critical sustain errors
largely intact. Keep this in the study tooling. The player, fitted
banks and listening assets are unchanged.

### Does effective hammer mass vary with the tip?

Run with the same LOW_ROOT, LOW_ZIP and decoder as the SI study.

```sh
go test ./internal/study/struck -count=1 -run '^TestHarpInertia$'
HARP_INERTIA=1 go test ./internal/study/struck -timeout=20m -count=1 -run '^TestLowHarpInertia$' -v
```

**What is known.** I found no hammer weight or pivot inertia in the
[Rhodes service manual](https://www.fenderrhodes.com/org/manual2.pdf).
[Chapter 4](https://www.fenderrhodes.com/service-manuals/1979/ch4.html)
specifies tip heights and hardness for escapement and voicing. It also
allows changes to the transition keys. [Sønderbo, §3.3 and table 3.2](https://vbn.aau.dk/ws/files/719175589/Master_Thesis_Real_time_physical_model_of_the_Rhodes_Electric_Piano_Tobias_Sonderbo.pdf#page=18)
uses 11 g in the impact model. I found no weighing procedure or
uncertainty for that value. [Telik, pp. 30–34 and appendix C](https://www.dropbox.com/s/cwtgvlb3xu7hul6/2023_ET_Bachelorarbeit_V5.3_DIGI.pdf?dl=0)
identifies a 1980 Mark II Seventy Three with uneven action and
documents gain changes. Its tip dimensions and strike speeds remain
unknown.

A scale reading for the moving assembly would still leave the mass
distribution unknown. For a rigid pivot, [rotational kinetic energy](https://openstax.org/books/university-physics-volume-1/pages/10-4-moment-of-inertia-and-rotational-kinetic-energy)
gives effective mass I/r², where r is the normal tip speed per unit
angular speed. A point mass halfway along an arm contributes one
quarter as much as the same mass at its end for a tangential strike.
Keep 11 g in the search. A ±1 g constraint would need a defensible
estimate of effective mass and its uncertainty.

**Conditional test.** Map the manual's 88 positions by pitch, with
A0 as 1 and E1 as 8. Use the specified fractions of an inch. The
printed metric conversion for 3/8 inch differs from 9.525 mm.
The three heights covered by the coupled panel are 1/4 inch through D3,
5/16 from D♯3 through C4 and 3/8 from C♯4 through D♯4.
Keep the existing stiffness zones based on the [Rhodes replacement
guide, p. 3](https://rhodesmusic.com/wp-content/uploads/2024/02/Rhodes-Hammer-Tip-Kit-Installation-Procedure-v.2.pdf#page=3)
fixed in both fits. Those transitions differ from the historical
table. This isolates the mass effect without assuming the ETI
instrument has a particular set of replacement tips.

Assume a common arm, lever, tip footprint and density. For bass
effective mass m and fraction f contributed by its tip, use
m(key) = m × [1 + f × (height(key)/bass height − 1)]. Test f from
0 to 1 in eighths. Zero gives the shared model. One is an extreme
limit with no arm inertia. Actual tip shape and composition could
violate this scaling. No weight is fitted separately for any key.

Use all 206 clear 0.55 s training observations on 24 keys from the
36-key panel. The previous 134-strike calibration of magnetic and
loss parameters stays fixed. Removing the 2.15 s requirement and
including the third octave gives 125, 63 and 18 hammer observations
across the three heights. As above, constant recording gain cancels
from the normalized spectra, while peak rank remains a proxy for
speed. Pickup geometry uses other ranks on each key.

Screen the shared model over 378 global and 156 local settings.
At each of the nine base masses retain its best screened speed and
force. Evaluate every tip fraction on those same nine settings with
the fully coupled solver through 0.60 s, checking contact feasibility.
This profiles a common set of speed and force choices across fractions.
A separate continuous optimum for each fraction could differ. Select
the best shared and best strictly positive fits by training excursion
RMS alone. Reserve ranks 32, 35, 38 and 41 on all 36 keys for comparison.

**Training.** The extra observations change the optimum relative to
the narrower SI study. Use the same expanded panel for both fits.

| Profile | Base mass (g) | Speed (m/s) | Force (N) | Tip fraction | Excursion RMS (dB) |
| --- | ---: | ---: | ---: | ---: | ---: |
| Shared optimum | 5.500 | 3.250 | 171.49 | 0 | 1.8151 |
| Graded optimum | 8.250 | 2.375 | 121.26 | 0.625 | 1.7995 |
| Graded settings with height effect off | 8.250 | 2.375 | 121.26 | 0 | 1.8622 |
| Published mass with fitted speed and force | 11.000 | 2.375 | 10.72 | 0 | 2.3672 |

The shared optimum hits the force ceiling. The graded optimum
assigns 5.16 g of effective mass to the bass tip alone, yielding
8.25, 9.54 and 10.83 g across the three groups. These are fitted
values under the stated assumptions. They provide no independent
evidence for the weight of the actual parts. At the 11 g setting,
every positive tip fraction increases training error.

**Reserved ranks.** Compare the separately selected optima. Report
RMS excursion error at 0.55 s and median normalized spectral attack
error, both lower-is-better. Wins count lower absolute errors per
strike for the graded fit. The three groups partition the panel.

| Keys | n | Shared RMS (dB) | Graded RMS (dB) | Wins | Shared attack | Graded attack | Wins |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| E1–D3 | 92 | 1.661 | 1.675 | 39 | 19.93 | 14.51 | 82 |
| D♯3–C4 | 40 | 1.562 | 1.698 | 23 | 14.63 | 11.89 | 35 |
| C♯4–D♯4 | 12 | 2.202 | 2.139 | 6 | 19.29 | 25.74 | 7 |
| All | 144 | 1.687 | 1.725 | 68 | 17.92 | 13.96 | 124 |

Restricting to the 137 clear inversions gives 1.686 versus 1.725 dB.
On the 52 strikes above D3, nine of 13 keys improve in mean absolute
excursion error, but the pooled RMS increases from 1.731 to 1.809 dB.
The attack improvement on 82 of 92 lower strikes comes entirely from
the change in shared parameters. The height term is zero there.

**Isolate the height effect.** Freeze 8.25 g, 2.375 m/s and 121.26 N
and switch only f from zero to 0.625 on the 52 affected strikes.
Excursion RMS increases from 1.770 to 1.809 dB, median absolute
error from 1.131 to 1.271 dB and median attack error from 12.97 to
13.22. The height term reduces absolute excursion error on 25 of
52 strikes and attack error on 25 of 52. The other 92 strikes are
identical by construction.

Retain a shared effective mass. These results give no consistent
predictive advantage to scaling mass by the manual's tip heights.
They cannot exclude real inertia differences, especially outside
E1–D♯4. A measurement of pivot inertia and strike lever arm on a
matching action would give a physical basis for narrowing the fit.
The study leaves the player and fitted banks unchanged.

### Can magnetic relaxation explain both pitch and decay?

Run with the same LOW_ROOT, LOW_ZIP, prepared viscoelastic panel
and decoder as the coupled study. The experiment reads the private
recordings into memory. It creates no renders or fitted banks.

```sh
go test ./internal/study/struck -count=1 -run '^TestHarpLag'
HARP_LAG=1 go test ./internal/study/struck -timeout=15m -count=1 -run '^TestLowHarpLag$' -v
```

**Hypothesis.** The pickup pulls on the vibrating steel. An instantaneous
response can shift pitch but does no net work over a closed cycle.
A delayed magnetic response could also dissipate energy. This is separate
from current flowing in the pickup winding. [Rhodes' MK8 guide, chapter 5](https://rhodesmusic.com/wp-content/uploads/2023/07/MK8-User-Guide.pdf#page=29)
reports pitch sensitivity to pickup distance on long bass tines of a
different instrument. [Topping and Blundell, equations 23–27](https://arxiv.org/pdf/2203.00989#page=5)
give the linear relaxation law used below. Neither source supplies a
measured magnetic response for the ETI tine.

The earlier magnetic force calculation reproduced much of the pitch
rise when given the inferred motion. Test a necessary condition on
the loss from that same field. Can the harder strike decay faster?
Compare two strikes on one key, keeping the geometry and material fixed.
No relaxation time, field strength, damping coefficient or launch speed
is fitted to these pairs.

**Bound.** Use sinusoidal motion with slowly changing amplitude A and
angular frequency ω. Evaluate the axial and transverse field on the
existing curved tip path. Let Hₙ be the vector cosine coefficient at
harmonic n of this field. Assume the induced moment relaxes toward the
field with a single time constant τ, equally in both directions. The
out-of-phase response at harmonic n is proportional to
nωτ / (1 + (nωτ)²). Multiply by nω to obtain mean dissipated power
per squared field coefficient, then divide by Mω²A², twice the modal energy,
to obtain log-amplitude loss. Up to positive constants common
to both strikes the rate is

    Σₙ [n² |Hₙ|² / A²] τ / (1 + (nωτ)²),  n ≥ 1.

Integrate each bracketed term with trapezoidal weights at 0.20 s
centers. At fixed frequency, the remaining weights decrease with n.
Every such nonnegative sequence is a sum of nonnegative multiples of
prefixes (ones up to a cutoff and zeros above it). Hence the largest
strong/weak ratio of cumulative sums over harmonics bounds the ratio
of integrated losses for **any** τ and any positive mixture of those
relaxations. Allow for pitch movement by multiplying the bound by
max(1, (maximum weak frequency / minimum strong frequency)²). This
bounds the worst possible change of the denominator weights. A
nonnegative, amplitude-independent background on the key can move the
total ratio toward one, so the total upper limit is max(1, bound).
These are numerical bounds for the sampled motion and field model.

**Data.** Reuse the 36 keys from E1 to D♯4. Calibrate pickup positions
on nine ranks per key. Compare reserved ranks 32 and 41, then 35 and
38. Infer excursion from normalized H1–5 and pitch from the H3–12
phase clock. Keep pairs only when every center passes the earlier
clear-excursion test, the higher rank starts at greater excursion and
the lower rank decays. Attenuation is 20 log10(start / end) in dB
within each strike. Comparing these attenuations cancels constant
recording gain. The ratio below divides two dB attenuations, which
are proportional to integrated log losses.

**Results.** From 0.55 to 2.15 s at the original clearance range,
the stronger strike loses more inferred motion on all 29 usable keys.
The magnetic contribution must be smaller on the stronger strike on
every one of them. The columns give separate medians for ranks 32
and 41. The last column subtracts only the existing linear mechanical
loss from the weaker strike.

| Register | Keys | Rank 41 pitch rise (cents) | Extra attenuation at rank 41 (dB) | Observed ratio | Magnetic upper bound | Rank 32 less linear (dB) |
|---|---:|---:|---:|---:|---:|---:|
| E1–D♯2 | 8 | 1.85 | 0.59 | 1.22 | 0.59 | +1.44 |
| E2–D♯3 | 12 | 2.53 | 1.11 | 1.29 | 0.67 | +0.15 |
| E3–D♯4 | 9 | 1.47 | 1.56 | 1.35 | 0.86 | −2.55 |

28 of 29 differences exceed 0.25 dB. The exception is F1 at 0.087 dB.
For scale, the excursion grid has 0.0434 dB steps. The margin checks
sensitivity to rounding, without estimating systematic inversion error.
At ranks 35 and 38 the direction disagrees on 29/30 keys, with 26
above the margin. Extending to 3.95 s gives 20/21 and 25/25 contrary
pairs respectively. Reducing minimum clearance from 1/16 to 0.020 inch
gives 28/28 and 29/30 contrary pairs at 2.15 s. The windows overlap,
and several strikes on a key share the same pickup calibration.

**Could lag explain just the missing loss?** Restore the existing
linear and energy-dependent mechanical law, then include winding and
load resistance. Evaluate both on the inferred motion. For the
fundamental use the cycle-average rate d + b(ω₀ A/U)² with A in metres,
nominal angular frequency ω₀ and the previous coupled conversion
U = 117.69 m/s per solver speed unit. Evaluate the circuit harmonic
sum at the measured pitch using the earlier linkage of 1.060 mWb turns.
Use the same trapezoidal integration. The 134 training strikes set
these scales. The known uncertainty in U applies to this check only.

Subtract those losses before applying the same bound. A negative
remainder on either strike already precludes an exact passive addition.
Otherwise allow magnetic lag to fill the weaker strike's entire deficit
and calculate the remaining shortfall on the stronger one. The table
covers ranks 32 and 41 through 2.15 s.

| Existing losses | Pairs with excess loss on at least one strike | Other pairs above bound | Median remaining lowest-octave shortfall on rank 41 |
|---|---:|---:|---:|
| Mechanical | 16/29 | 13/13 | 0.88 dB |
| Mechanical and electrical | 19/29 | 10/10 | 0.93 dB |

All eight lowest-octave pairs need extra loss on both ranks in both
checks. All nine third-octave pairs already lose too much at rank 32
from linear mechanics alone. No single positive adjustment addresses
both. TestHarpLagGradient independently checks the fast-response limit
against the field derivative. Changing from 512 to 1,024 samples per
cycle changed the computed bounds by less than 10⁻¹² on this panel.

**Decision.** Keep magnetic attraction as a pitch hypothesis. Do not
add a linear magnetic relaxation time to fix sustain. The test assumes
an isotropic linear response, slow envelope variation and the existing
single-axis field inversion. It leaves nonlinear hysteresis, other
geometry and additional motion open. These electrical recordings cannot
independently measure tine motion. The initial pitch dip before 0.55 s
is outside this comparison.

### Can nonlinear air drag account for the faster decay of hard strikes?

Run the two independent checks below with the same LOW_ROOT, LOW_ZIP
and decoder as the magnetic relaxation study. They read the existing
register and loss fits. No coefficients, banks or renders are written.

```sh
go test ./internal/study/struck -count=1 -run '^TestHarp(Air|Support)'
HARP_AIR=1 go test ./internal/study/struck -timeout=15m -count=1 -run '^TestLowHarpAir$' -v
```

**Drag work.** Use a transverse force per length of
−ρ Cᴅ D |v| v / 2 in still air at ρ = 1.20 kg/m³. D is the projected
width normal to motion. The time average of |sin|³ is 4/(3π).
For mass-normalized mode shapes φ along the tine and bar, peak tine
tip excursion A in metres and nominal angular frequency ω, dividing
power by twice the modal energy gives

    −d ln A/dt = Cᴅ b A
    b = 2 ρ ω ∫ D(s) |φ(s)|³ ds / (3π |φ_tip|).

Use the 48-element assembly and its tuning weight position. Recover
the bar shape at the elastic eigenfrequency from its root displacement
and angle via the consistent mass and stiffness matrices. Check the
recovered tip against the coupled eigenvector on all 36 keys. Include
the tine taper and the projected outer width of the rectangular bar
through its twist. Ignore the slot opening for projected area. Doubling
spatial quadrature from 384 to 768 points changes the combined b by
less than 0.01%. Public tests check modal mass and sinusoidal drag work.

This is a scale estimate. Cᴅ = 1 specifies the result per unit drag
coefficient. The real coefficient depends on flow regime. See
[oscillating-cylinder flow regimes](https://users.monash.edu.au/~bburn/pdf/EBS-JFM-550.pdf#page=2)
and [Petersen et al., single-cylinder measurements](https://backend.orbit.dtu.dk/ws/portalfiles/portal/207010860/Oscillatory_loads_on_cylinder_with_secondary_structures_outline_accepted_ver_before_proof.pdf#page=26).
Their flow conditions differ from a piano. At 0.55 s the median rank-41
tip Reynolds numbers ρ ω A D / μ are 466, 564 and 576 in ascending
octaves, using μ = 1.81 × 10⁻⁵ Pa s. Corresponding Keulegan–Carpenter
numbers 2π A/D are 52, 32 and 18. Both vary along the beam and over
the decay. This estimate omits nearby boundaries, the wake around the
tuning spring, other modes and interaction between the two wakes.
The spring mass enters the mode. Do not add the earlier small-motion
air estimate directly to this one because both account for fluid drag.

**Contrast.** Use the same clear, reserved pairs as the magnetic test.
Integrate A every 0.20 s from 0.55 to 2.15 s using trapezoidal weights.
Subtract the weaker strike's attenuation from the stronger strike's.
Any common linear rate cancels. The required Cᴅ divides this observed
difference by the unit-drag prediction on each key. It assigns the
entire contrast to drag. No such coefficient enters the simulation.
These are separate medians for ranks 32 and 41.

| Register | Keys | Rank 41 start (mm) | Observed extra loss (dB) | Unit drag (dB) | Required Cᴅ | Median absolute error (dB) |
|---|---:|---:|---:|---:|---:|---:|
| E1–D♯2 | 8 | 12.55 | 0.59 | 0.39 | 1.50 | 0.19 |
| E2–D♯3 | 12 | 7.81 | 1.11 | 0.45 | 2.20 | 0.57 |
| E3–D♯4 | 9 | 4.46 | 1.56 | 0.39 | 4.16 | 1.17 |

Unit drag beats zero contrast on 29/29 keys. On ranks 35 and 38
it wins 27/30 and the required coefficients are 1.82, 2.44 and 4.07.
Through 3.95 s, ranks 32 and 41 require 1.66, 2.14 and 4.01 on
8, 9 and 4 keys. The lowest octave's late median absolute error
reaches 0.71 dB despite the near agreement of the group medians
(0.69 dB observed and 0.68 dB calculated). Reducing the minimum
clearance to 0.020 inch gives 1.49, 2.77 and 4.04 on the shorter
interval. The recording gain cancels within strikes. The inferred
physical excursion scale still depends on the magnetic geometry.

The median tonebar share of unit drag is below 0.006% in each
octave when both sections have the same coefficient. The tine
dominates because drag power weights speed cubed. In the first octave
rank 41 loses 0.77 dB to unit drag against 2.02 dB remaining after
the original linear rates over 1.60 s. In the third octave those
linear rates already exceed observed loss by 0.94 dB. The estimates
use inferred motion throughout and cannot establish how a freely
decaying instrument would sound.

### Is the rotational suspension loss too large?

Test the support independently of the drag magnitude. Keep both
elastic restraints, all beam modes, the spring position and the
intrinsic linear tine and bar rates. Recompute the coupled support
pole with both loss factors, then omit only the imaginary rotational
stiffness, then only the imaginary translational stiffness. The
separate effects need not add because the two motions interact.

Infer linear attenuation from ranks 32 and 41 using the two-strike
relation in the tine-root study. Assume −d ln A/dt = d + b Aᵖ.
For p = 1 the nonlinear term has the form of quadratic drag. For
p = 2 it has the form of the existing energy law. Both eliminate b
and the unknown common scale. This comparison needs only endpoints,
at least 3 dB initial separation and no reversal by the end. Include
ambiguous endpoints as in the earlier suspension study. At 2.15 s,
8/12, 12/12 and 10/10 qualifying keys have clear endpoints.

Median absolute error in **linear attenuation** from 0.55 to 2.15 s
in dB. The last column counts improvements after removing rotational
loss for p = 1 and p = 2 respectively.

| Register | Keys | p = 1 full | p = 1 without rotation loss | p = 2 full | p = 2 without rotation loss | Improved keys |
|---|---:|---:|---:|---:|---:|---:|
| E1–D♯2 | 12 | 1.02 | 1.11 | 1.36 | 1.38 | 0 / 0 |
| E2–D♯3 | 12 | 0.55 | 0.45 | 0.38 | 0.96 | 6 / 2 |
| E3–D♯4 | 10 | 4.39 | 0.62 | 3.02 | 0.74 | 10 / 9 |

In the third octave the support contributes 3.99 dB in median with
both losses and 3.95 with rotation alone. The result persists with
wider clearance (4.42 to 0.66 and 3.06 to 0.71 dB), and on all
four keys measurable through 3.95 s. The remaining error changes
sign between the two decay laws. A specific replacement value for
rotation is poorly constrained.

**Can unequal damping at the screws explain this?** On the frozen
elastic mode let u and r be the signed normalized support components.
With two independent equal elastic restraints the screw motions are
proportional to u ± r. At fixed total loss stiffness the smallest
first-order decay rate is ω ηₜ min((u − r)², (u + r)²)/2. This
puts all damping on the quieter screw. Even this minimum plus the
intrinsic rates exceeds the inferred linear loss on 9/10 third-octave
keys for both powers. This is a fixed-shape check at ηₜ = 1, where
coupling can matter. It does not bound a moving rail.

At E3 the coupled support loss falls from 4.00 to 1.58 dB when
rotational loss is removed. At F3 it falls from 4.34 to 0.002 dB.
This sharp change in sensitivity coincides with the modeled change
of bar section and twist. The original excess starts before it.
Keep the playback model unchanged. The results point to checking
the actual motion at the two mounts and the bar geometry near E3/F3
before assigning a different rubber loss factor to each register.

### Do the tonebars and two mounts explain the E3 to F3 change?

**Working length has the most leverage of the changes tested.** The
patent drawing and the fitted lengths disagree even on the direction
of the step. The two-plane model predicts more loss on F3. Unequal
screw damping at fixed total loss still leaves too much attenuation
on nine of ten eligible keys in E3–D♯4. No playback changes.

Run the Go checks from the repository root. The second command uses
the existing private LOW_ROOT, LOW_ZIP and decoder setup.

```sh
go test ./internal/study/struck -count=1 -run '^TestHarpBar'
HARP_BAR=1 go test ./internal/study/struck -timeout=15m -count=1 -run '^TestLowHarpBar$' -v
```

**What the geometry supports.** [US3644656A](https://patents.google.com/patent/US3644656A/en)
gives 0.490 × 0.125 inch stock in this range. Bars 1–25 have a
centered 0.25 × 1 inch slot before a delayed quarter turn. Bars
26–53 turn next to the block screw. The model approximates the
rounded slot with a rectangular cut from 0.2 to 1.2 inches, and
spreads the rotation over half an inch starting at 1.55 or 0
inches. Those exact positions and the twist profile are assumptions.
The lowest twelve patent bars have a double bend for clearance,
absent from the existing straight beam. Including the assumed
1.75 inch rear arm, the fitted lengths for bars 1 and 12 are 11.42
and 8.99 inches against the patent's 11.12 and 8.62.

[Telik, appendix C, photos 5, 6, 9 and 10](https://www.dropbox.com/s/cwtgvlb3xu7hul6/2023_ET_Bachelorarbeit_V5.3_DIGI.pdf?dl=0)
show the ETI mounting hardware, slotted and unslotted regions, bass
offsets and early twists. The overhead view starts at stamp 33 (F3)
with its tip cropped. Near stamp 41 the projected bolt-to-tip span
is roughly four mounting-screw spacings, consistent in scale with
the modeled 4.01 inches at MIDI 61. Perspective, height and cropping
prevent precise measurements of the change, twist length or last
offset bar. The patent describes an earlier design.

**Mounting springs and tuning weights.** The [Mark II parts table](https://www.vintagevibe.com/products/fender-rhodes-tone-bar-springs)
specifies bass springs at both holes on stamps 8–32, middle at both
on 33–64. The [Rhodes replacement kit](https://rhodesmusic.com/product/tonebar-spring-kit/)
also changes groups there. On a 73-key Mark II, 32/33 map to
positions 25/26, MIDI 52/53. The tuning weight on the tine has
a separate schedule. The installed mounting springs, rates and
preloads on the ETI piano remain unverified.

The [service manual](https://www.fenderrhodes.com/org/manual/ch6.html)
distinguishes the block fastener from the two screws, washers,
rubber grommets and mounting springs. In a small vertical displacement
with contact maintained, compression on one side increases while
the opposing load relaxes. Both contribute restoring stiffness.
[Direct contact with the screw](https://www.fenderrhodes.com/service/upper-note-sustain.html)
can bypass the rubber. The model represents the pair by one real
translation stiffness K ≈ 396 kN/m and a rotation stiffness K h²,
where h = 0.5 inch. This is equivalent to equal point stiffnesses
K/2 at 0.5 and 1.5 inches behind the block screw on a rigid rail.
There is no distinct spring, rubber, preload, screw contact or rail
motion in that reduction. Its fitted loss factors 1 and 0.389 for
translation and rotation cannot come from two identical independent
contacts, which would give the same factor in both coordinates.

**Check independent contacts.** Rotate the signed support components
into (u − r)/√2 and (u + r)/√2. Keep the two real stiffnesses equal.
Recompute the complex pole with all modes for 201 contact loss pairs
(1 + δ, 1 − δ), δ from −1 to 1 by 0.01. This keeps the translation
loss stiffness fixed. The minimum over the grid is a sensitivity
limit within this assumption, selected by smallest predicted loss
on each key without looking at the recordings. It is not a shared
hardware setting. The minimum falls to 0.10 dB on E3 but only to
3.93 dB on F3. The earlier fixed-mode conclusion survives the
coupled calculation for both decay laws.

**Check lateral and torsional motion.** Integrate both flexural
curvatures in the rotating principal axes and project into two
bending planes. Use identical block properties and restraints in
each plane as a control. Track the mode with highest vertical tine
mass overlap with the clamped fundamental, including the tuning
weight. The minimum overlap was 0.957. Solve the complex pole by
condensing the other modes onto all four support coordinates.
The public tests recover the original pole with mixing disabled,
check invariance under axis rotation and mirror the bass offset.

[Beam theory](https://www.sciencedirect.com/science/article/pii/S0022460X14000327)
distinguishes mixing of bending planes from coupling into torsion.
Here the straight centered bar has zero torsional participation by
symmetry. Add Saint-Venant twist with roll fixed at the block, polar
rotary inertia and [rectangular torsion constants](https://www.mdpi.com/2075-5309/15/21/3926)
with Poisson ratio 0.30. Approximate the slot by two independent
strips in torsion. For the lowest twelve, offset the mass by 0.25
inch over a two-inch run with half-inch ramps and interpolate the
patent's return position from 6.50 to 5.30 inches. This isolates
eccentric inertia on a straight elastic axis. It omits curved-axis
stiffness, warping, block roll and mounting asymmetry. The maximum
torsional strain energy share was 0.0021% and the extra change in
loss from that offset alone was under 0.004 dB. This test concerns
the fundamental only.

**Results.** Keep the prior tuning positions, intrinsic attenuation,
pickup inference and pitch normalization fixed. Use ranks 32 and 41
over 0.55–2.15 s as above. The inferred linear term cancels common
excursion scale. Rank is not calibrated velocity. Values are median
absolute errors in linear attenuation in dB. Each pair uses p = 1
then p = 2. The screw experiment uses the original bending plane.
The two-plane experiment uses the original support law.

| Register | Keys | Original | Equal contacts | Minimum contact loss | Both planes with bass offset |
|---|---:|---:|---:|---:|---:|
| E1–D♯2 | 12 | 1.02 / 1.36 | 0.99 / 1.25 | 1.13 / 1.41 | 1.02 / 1.36 |
| E2–D♯3 | 12 | 0.55 / 0.38 | 1.79 / 1.23 | 0.62 / 1.19 | 0.55 / 0.37 |
| E3–D♯4 | 10 | 4.39 / 3.02 | 10.51 / 9.19 | 3.61 / 2.41 | 4.75 / 3.38 |

All ten upper keys worsen with both planes for both powers. On
seven, the p = 1 estimate already falls below the fixed intrinsic
loss. No passive mount alone can reconcile those assumptions.

**Why length matters.** In [Fig. 3 on sheet 2](https://patentimages.storage.googleapis.com/5b/1a/f6/13bfe158f6a3e8/US3644656.pdf#page=3)
the cap-screw center to tip spans roughly 297 and 362 pixels for
bars 25 and 26 with the page scaled to 4096 pixels high. Test that
ratio of about 1.22 at F3 against the model's 0.975. Hold E3 fixed.
These are predicted vertical bar motions at the two screw locations
relative to the fixed rail. Far and near refer to distance from
the block screw. Phase uses exp(iωt). Loss is the support contribution
alone in dB over 1.6 s, with both planes active.

| Key | Working inches | Far / near amplitude | Relative phase | 48 elements | 96 elements |
|---|---:|---:|---:|---:|---:|
| E3 | 5.107 | 0.52 | −136° | 4.01 | 4.29 |
| F3 | 4.977 | 0.92 | 178° | 4.63 | 4.61 |
| F3 drawing ratio | 6.231 | 2.10 | 115° | 1.28 | 1.28 |

With 48 elements and the original lengths, sideways motion of the
beams and tuning weight accounts for 0.07% of total kinetic energy
at E3 and 3.16% at F3. Mixing adds 0.013 and 0.287 dB. At 96 elements
it adds 0.013 and 0.279 dB. Absolute E3 loss is more sensitive
to the mesh at the slot edges. The longer F3 moves away from
nearly equal and opposite support motion. Inferred room for F3
support loss is 0.36 or 1.34 dB depending on the nonlinear law.
Agreement with the latter alone cannot validate a schematic length.

The most useful independent check would be a calibrated overhead
measurement of bolt-to-tip length, slot and twist for stamps 30–36,
with spring identification and, if available, simultaneous motion
at both mounts relative to the rail. Keep the existing coefficients
until those quantities can be separated.

The [follow-up measurements](rhodes-bar-measurements.md) compare
seven adjacent bars in two photographs and estimate the stiffness
scale of the mounting coils. Both images show a longer F3 arm.
The installed lengths and spring rates on the ETI piano remain open.

### Does a photograph-based length progression improve decay?

**Yes above E3, with a tuning cost.** All nine eligible F3–D♯4
keys improved under both decay assumptions, in both bending models.
The new lengths lowered the predicted fundamental by about six
cents. These are small-motion tests on the same ETI recordings.
The length ratios came independently from [photographs of other
instruments](rhodes-bar-measurements.md).

Run from the repository root. The second command uses the same
private LOW_ROOT, LOW_ZIP and decoder setup as the preceding study.

```sh
go test ./internal/study/struck -count=1 -run '^TestHarpBar'
HARP_LENGTH=1 go test ./internal/study/struck -timeout=15m -count=1 -run '^TestLowHarpLength$' -v
```

**One progression fixed before scoring.** Keep E3 at 5.107 inches
from the block screw to the tip. For D3 through G♯3 divide each
photograph's pixel spans by its E3 span, average the two ratios
per key and multiply by the reference length. Retain the slight
increase from F3 to F♯3 in the readings. Above G♯3 preserve the
existing percentage change per semitone relative to G♯3. This
extrapolation lengthens A3–D♯4 by 17.7%. Leave the 22 keys below
D3 unchanged. Rebuild the beam sections so the slot and twist
stay at fixed distances from the block.

| Key | Original inches | Test inches | Support dB before | Support dB after | Pitch change in cents |
|---|---:|---:|---:|---:|---:|
| D3 | 5.389 | 5.426 | 3.01 | 3.29 | −0.41 |
| D♯3 | 5.246 | 5.257 | 3.47 | 3.56 | −0.12 |
| E3 | 5.107 | 5.107 | 4.01 | 4.01 | 0.00 |
| F3 | 4.977 | 5.626 | 4.63 | 1.91 | −4.80 |
| F♯3 | 4.845 | 5.662 | 4.55 | 1.62 | −5.87 |
| G3 | 4.717 | 5.559 | 4.48 | 1.63 | −6.11 |
| G♯3 | 4.591 | 5.402 | 4.40 | 1.72 | −6.04 |

The table shows two-plane support attenuation over 1.6 s and
the shift in the real part of the unnormalized complex pole.
Use the original 48-element tuning spring positions in every
calculation. Keep the tine, support stiffness, pickup inference
and all loss coefficients fixed. Recompute the strain shares
for the material loss terms in each geometry. This also accounts
for the small difference from the preceding two-plane baseline,
which held the one-plane intrinsic loss fixed. As before, scale
the pole's decay rate by nominal pitch divided by elastic frequency
for the loss comparison. Report the raw pitch change separately.

**Decay comparison.** Use ranks 32 and 41 from 0.55 to 2.15 s
and the preceding two-strike estimator. A common amplitude scale
cancels. The two columns give median absolute error in inferred
linear attenuation, original → test, for the two assumptions
about amplitude-dependent loss. Positive attenuation means decay.

| Model and range | Eligible | Quadratic drag, p = 1 (dB) | Energy law, p = 2 (dB) |
|---|---:|---:|---:|
| One plane, E3–D♯4 | 10 | 4.39 → 2.29 | 3.02 → 1.04 |
| Two planes, E3–D♯4 | 10 | 4.75 → 2.37 | 3.38 → 1.14 |
| Two planes, D3–G♯3, photo range | 7 | 4.27 → 2.36 | 3.28 → 1.15 |
| Two planes, A3–D♯4, extrapolated | 5 | 4.72 → 2.38 | 3.38 → 1.12 |

E3 is the unchanged anchor. C♯4 and D♯4 fail the strike-pair
eligibility check. All four eligible notes from F3 to G♯3 and
all five eligible extrapolated notes improved, though all nine
still decay too fast. D♯3 got worse under both assumptions.
D3 got worse under p = 1 and slightly better under p = 2. The
22 lower controls were unchanged by construction.

**Checks.** In the two-plane E3–D♯4 comparison, freezing the
intrinsic rates as well gives 2.36 and 1.13 dB. The improvement
comes mainly from the supports. Doubling the mesh from 48 to
96 elements changes the two new medians by less than 0.01 dB.
The minimum two-plane fundamental overlap across D3–D♯4 was
0.957. Across the 13 changed keys the median absolute pitch
shift was 5.99 cents and the largest was 6.11. Only four pairs
in D3–D♯4 qualify through 3.95 s. Three improve and E3 ties.

The strongest result is the direction of the length step.
The absolute lengths remain uncertain. Before adopting the
progression, check whether the existing tuning weights can
recover pitch without losing the decay improvement. No playback
parameters changed.

### Can the existing tuning weights recover pitch after lengthening the bars?

**Retuning procedure.** Keep the [photograph-based lengths](#does-a-photograph-based-length-progression-improve-decay),
all damping coefficients, mount properties and tuning masses fixed.
Only the 13 changed keys get new positions. Each has a 0.1618 g
tuning weight in the register fit. Leave E3 and the 22 lower controls
below D3 untouched. Use the same private inputs as the length study.

```sh
go test ./internal/study/struck -count=1 -run '^Test(HarpRetunePole|SpringTravel)$'
HARP_RETUNE=1 go test ./internal/study/struck -timeout=15m -count=1 -run '^TestLowHarpRetune$' -v
```

Target A4 = 440 Hz equal temperament using the real part of the
two-plane fundamental pole before pitch normalization. On the
48-element mesh, scan eight intervals and bisect sign changes
over the [existing travel range](#tune-by-moving-the-spring).
Use the same selected positions to check both bending models and
the finer mesh. No recordings enter the tuning objective.

All 13 poles reached the 0.001 cent solver tolerance at 48 elements.
The median absolute error against equal temperament was 0.444 cents
with the old bars, 5.447 with the new bars and 0.00055 after retuning.
The earlier 5.99 cents measured the change relative to the original
model, which was already slightly sharp on these upper notes.

From F3 through D♯4 the weights moved 0.298–0.460 mm toward the
block. At D3 and D♯3 the movements were −0.029 and +0.003 mm
respectively, positive toward the tip. All new centers were
81.69–85.30% along the exposed tine, inside the assumed 78–96%
range. These are point-mass simulation results. Actual coil travel,
positioning precision and lengths on the ETI Rhodes are unmeasured.

**Resolution check.** Replaying the same weight positions at 96
elements without retuning gave a median absolute error of 0.384
cents and a maximum of 1.889 cents at A3. Eleven of 13 were within
one cent. A3 and C♯4 were the exceptions. Both were already sharp
on that mesh with the original geometry (+2.33 and +1.95 cents).
The revised and retuned model stayed within 0.65 cents of the
original model on every changed key at that resolution. The
0.001 cent figure describes the solver tolerance only.

**Decay after retuning.** Reuse the same inferred ETI excursions,
rank pair, nominal pitch normalization for attenuation and
0.55–2.15 s window as above. The table gives median absolute error
in linear attenuation in dB over ten eligible keys E3–D♯4. The
unchanged E3 anchor is included. Each row uses the same three
geometries and positions. Only the two-plane model drove tuning.

| Bending model | Nonlinear loss | Original | Longer bars | Longer bars retuned |
|---|---|---:|---:|---:|
| One plane | Quadratic drag | 4.385 | 2.293 | 2.303 |
| One plane | Energy law | 3.024 | 1.044 | 1.044 |
| Two planes | Quadratic drag | 4.748 | 2.375 | 2.383 |
| Two planes | Energy law | 3.377 | 1.139 | 1.136 |

The retuned two-plane errors at 96 elements were 2.380 and 1.133 dB.
Across both resolutions and both laws, all nine eligible notes
above E3 still improved relative to the original. All nine still
decayed too fast. The median paired increase in error from moving
the weights was under 0.004 dB on these nine in the two-plane model.
D♯3 still worsened relative to the original, and D3 still depended
on the assumed law. At 3.95 s just four pairs qualified across
D3–D♯4, with three improvements and one tie.

The tuning weights can compensate for the modeled pitch change
while preserving the decay improvement. This result is limited to
the fundamental. It leaves the higher partials and attack untested.
Playback and the stored fits remain unchanged.

### How does the retuned geometry affect attack and higher harmonics?

Use the [retuned two-plane assembly](#can-the-existing-tuning-weights-recover-pitch-after-lengthening-the-bars)
as the research baseline for this comparison. The control has the
original bar lengths and spring positions. The 22 keys below D3
and the E3 anchor are identical by construction. The experiment
uses the existing private LOW_ROOT, LOW_ZIP and decoder setup.
It writes no audio or new fit.

```sh
go test ./internal/study/struck -count=1 -run '^TestHarp(Bar|Retune|Strike|SI|Coupled)'
HARP_STRIKE=1 go test ./internal/study/struck -timeout=15m -count=1 -run '^TestLowHarpStrike$' -v
```

**From modes to strikes.** Project both bending planes onto vertical
tine motion at the hammer patch and pickup. Keep the full generalized
mass of each elastic mode through 6 kHz. Use the unscaled fundamental
pole with its coupled support loss, plus the same material and
energy-dependent loss laws. Higher modes retain the elastic frequencies
and diagonal modal loss approximation. The nonlinear shortening and
stiffness calculation uses the vertical fundamental shape. This
retains a single direction of hammer force and pickup sensing.

Use the [expanded shared hammer](#does-effective-hammer-mass-vary-with-the-tip)
at 5.5 g, 3.25 m/s at rank 42 and 171.49 N in the lowest hardness
zone at 0.5 mm indentation. Reuse the original pickup calibration
for both geometries. Update the tip mass, contact projections and
shortening with geometry. Keep hammer settings, pickup gap, offset,
magnetic constants, electrical load and loss coefficients fixed.
Integrate with four substeps at 48 kHz including magnetic feedback.
The original-length control also uses the two-plane solver, so its
scores need not match earlier single-plane SI results.

**Scoring.** Compare ranks 32, 35, 38 and 41 against their own ETI
recordings. These are reserved strike ranks on 36 keys with pickup
calibration from other strikes. Rank indicates relative strength,
without measured hammer speed. Normalize each signal by its own
first 200 ms RMS to cancel constant gain. Use the existing five
short spectral frames over 0–96 ms for attack. Also measure 2–6 kHz
energy with a Hann window over the first 85 ms including sound
between harmonics.

At 0.10, 0.55, 1.15 and 2.15 s use centered 8192-sample Hann
windows with a 16384-point FFT. Estimate pitch in each frame from
H3–12. Sum power around H6–12 and H13–24 separately within ±18 Hz
or ±0.22 times the fundamental, whichever is smaller. Require the
recorded band to reach −60 dB relative to opening RMS and four times
the power in matching windows halfway between harmonics. Floor
predicted levels at −60 dB. For decay require both recorded endpoints
to qualify. All scores compare the same strikes between geometries.

**Results above E3.** Of 144 reserved strikes, 44 are on F3–D♯4,
eight on D3–D♯3 and 92 on unchanged keys. The table gives median
absolute errors for F3–D♯4. Attack is the spectral score. Other
entries are dB. Fall means attenuation from 0.10 s to the time
shown. Wins count lower error for the retuned geometry.

| Metric | All ranks, original → retuned | Wins | Rank 41, original → retuned | Wins |
|---|---:|---:|---:|---:|
| Attack | 14.28 → 16.07 | 11/44 | 17.07 → 19.68 | 1/11 |
| Early 2–6 kHz level | 7.00 → 8.67 | 6/44 | 3.00 → 4.26 | 2/11 |
| H6–12 level at 0.10 s | 2.93 → 2.98 | 18/44 | 2.49 → 3.04 | 3/11 |
| H6–12 fall to 0.55 s | 2.41 → 0.80 | 35/44 | 1.58 → 1.34 | 7/11 |
| H6–12 fall to 1.15 s | 6.77 → 1.50 | 36/43 | 3.63 → 2.12 | 8/11 |
| H6–12 fall to 2.15 s | 8.23 → 2.96 | 23/28 | 10.01 → 2.35 | 7/9 |
| H13–24 level at 0.10 s | 7.82 → 6.36 | 13/25 | 5.13 → 5.63 | 4/10 |
| H13–24 level at 0.55 s | 6.06 → 6.59 | 6/12 | 3.82 → 6.53 | 2/7 |
| H13–24 fall to 0.55 s | 3.90 → 1.43 | 10/12 | 2.80 → 1.68 | 5/7 |

The hardest reserved strikes illustrate why level and fall need
separate scores. For H6–12, median attenuation to 2.15 s was
33.50 dB recorded, 42.21 original and 30.40 retuned. The original
faded too quickly. The revision now sustains slightly too long
and starts bright. The old model also reached the −60 dB floor
on some strikes, which limits the measured fall. For H13–24
only five recordings qualified at 1.15 s and none at 2.15 s.
The late behavior of that band remains unresolved.

At rank 41 the median early 2–6 kHz levels were −22.80, −19.65
and −18.54 dB relative to opening RMS. F3 alone improved in
overall attack (9.85 → 8.76). Across ranks 32, 35, 38 and 41 the
attack wins were 5, 3, 2 and 1 of 11. The median active contact
time at rank 41 changed from 0.958 to 0.948 ms. Duration alone
cannot identify the source of the brightness error.

**Where the evidence comes from.** In the directly photographed
range F3–G♯3, H6–12 attenuation to 1.15 s improved on all 16
strikes and attack improved on seven. In the extrapolated A3–D♯4
range these counts were 20/27 and 4/28. On D3 and D♯3 the median
attack score changed from 19.19 to 19.26 with no wins. Below D3,
rank-41 H13–24 fell by 14.14 dB in the recordings versus 6.37 dB
in the identical controls through 2.15 s (19 pairs). The earlier
bass sustain problem remains.

**Numerical checks.** Repeating the 11 hardest upper strikes
with eight substeps, then separately with 96 beam elements and
the original four substeps, gave retuned attack scores of 19.69
and 19.70. H6–12 attenuation errors to 2.15 s were 2.35 and
2.32 dB. The public tests check projected compliance against the
single-plane solver and harmonic levels under a 200-fold gain change.

**Decision.** Keep the retuned geometry as a research reference
for sustain. The attack regression rules out treating it as a
general sound improvement. The next diagnostic would separate
the spectrum of the hammer force, the tine-tip motion and the
electrical signal over the first 100 ms before changing any
coefficients. The playable instrument is unchanged.

### Where does the extra attack brightness enter the model?

The increase is already present in the vertical velocity of the
tine tip for all 44 reserved F3–D♯4 strikes. Conversion to voltage
reduces the increase at rank 41. The ETI recordings only let us
check the final signal. They cannot tell us the actual hammer force
or tip velocity.

Use the same private inputs, decoder, 36 keys and ranks 32, 35, 38
and 41 as in the [strike comparison](#how-does-the-retuned-geometry-affect-attack-and-higher-harmonics).
Keep the calibration fixed. Rank orders strikes within a key and
does not measure hammer speed.

```sh
go test ./internal/study/struck -count=1 -run '^TestHarpAttack'
HARP_ATTACK=1 go test ./internal/study/struck -timeout=15m -count=1 -run '^TestLowHarpAttack$' -v
```

**Measurement.** Read contact force from the hammer momentum change
per substep. Capture displacement and the individual contributions to
vertical velocity at the same instant as the pickup calculation.
Record induced voltage before the load and line voltage after the
10 kΩ load and assumed 35 Hz high-pass filter. Average four substeps
per 48 kHz sample. Preserve the onset by weighting the first 80 ms
uniformly and tapering the final 20 ms to zero with a half cosine.
Integrate 2–6 kHz power using an 8192-point FFT with window energy
correction. Divide output RMS in this band by each signal's own
full-band RMS over the opening 200 ms to cancel constant recording
gain. Retain the previous 85 ms Hann measurement as a cross-check.

**Paired changes on F3–D♯4.** Each entry is the median change in dB
from original to retuned within one channel. The last two columns
count increases. Medians are taken separately.

| Quantity | Four ranks (dB) | Rank 41 (dB) | Increases, four ranks | Increases, rank 41 |
|---|---:|---:|---:|---:|
| Total hammer impulse | −0.01 | −0.01 | 12/44 | 3/11 |
| Hammer force, 2–6 kHz | −0.07 | −0.05 | 14/44 | 4/11 |
| Tip displacement, 2–6 kHz | +2.47 | +3.63 | 40/44 | 11/11 |
| Tip velocity, 2–6 kHz | +3.25 | +4.19 | 44/44 | 11/11 |
| Induced voltage, 2–6 kHz | +2.67 | +2.56 | 44/44 | 11/11 |
| Line voltage, 2–6 kHz | +1.95 | +1.71 | 43/44 | 11/11 |
| Opening RMS | +0.34 | +0.25 | 44/44 | 11/11 |
| Normalized line level, 2–6 kHz | +1.60 | +1.46 | 41/44 | 11/11 |

The median tip velocity increase was 3.21 dB on the four keys covered
by the photographs and 3.27 dB on the seven extrapolated keys. On
D3 and D♯3 it was only 0.04 dB. The 92 strikes below D3 or on E3
reuse identical trajectories by construction.

**Which motion changed?** For each mode, integrate the band power of
its vertical velocity contribution separately. At rank 41 the strongest
mode's median share of the sum rose from 69.0% to 99.2%. The median
fraction of its strain energy in the tine was 97.6% and 99.0%
respectively. These shares exclude interference between modes. The
strongest mode moved by at most 23 Hz on F3–D4. On D♯4 the leading
contribution switched from 2245 to 5721 Hz. Checking the force
spectrum relative to total impulse at the original leading frequency
gave a median change of +0.23 dB. Evaluating each geometry at its own
leading frequency gave +0.25 dB. Total force alone leaves the spatial
distribution of contact pressure unresolved.

**What reaches the pickup?** Evaluate the flux derivative on the
actual fundamental motion alone. Subtract that voltage from the full
induced voltage, keeping all other motion and nonlinear interactions
in the remainder. Pass each through a separate copy of the linear
load. At rank 41 the median fundamental-only contribution to output
band power went from 62.3% to 57.3%, the remainder from 34.2% to
42.7% and the signed interference term from +3.3% to about zero.
They sum to 100% per strike before taking medians. A single dominant
mechanical mode in the band can coexist with substantial high-frequency
voltage generated by the fundamental through the nonlinear pickup.

**Recording check.** At rank 41 the median normalized levels were
−22.17 dB recorded, −19.62 original and −18.42 retuned. Median absolute
error grew from 2.55 to 3.75 dB, with two improvements in 11 strikes.
Across the four ranks it grew from 7.18 to 8.55 dB, with seven
improvements in 44. The previous Hann score reproduced the rank-41
errors of 3.00 and 4.26 dB.

**Checks and decision.** The public tests check the unobserved render,
hammer impulse, voltage reconstruction and spectral window. Across
the private runs the relative RMS reconstruction errors at the coil
and load were below 2 × 10⁻¹⁵. Doubling substeps and separately
doubling beam resolution to 96 elements gave rank-41 tip velocity
changes of +4.19 and +4.20 dB and normalized output changes of
+1.46 dB in both cases. This locates the increase in the simulation.
It does not establish the cause of the original recording mismatch.
Keep the fitted parameters and player unchanged. The next test would
replay identical force histories at the same contact patch on both
assemblies and compare the affected modes' excitation and decay.

### What changes when both assemblies receive the same hammer force?

Use the [attack study](#where-does-the-extra-attack-brightness-enter-the-model)
panel, calibration, solver and 100 ms window. Reuse the private
LOW_ROOT, LOW_ZIP and decoder setup. The forces come from the coupled
simulation. ETI provides only the recorded output.

```sh
go test ./internal/study/struck -count=1 -run '^TestHarpReplay'
HARP_REPLAY=1 go test ./internal/study/struck -count=1 -timeout=15m -run '^TestLowHarpReplay$' -v
```

**Replay.** At every substep record the change in hammer momentum
and the spatial distribution of the impulse. Zero-displacement
probe coordinates in the contact calculation recover the coefficients
of the pressure patches, including the derivative of the contact
width. This preserves the timing and distribution of repeated contact
as well. Apply that history to both assemblies using each receiver's
own mode shapes, mass and shortening Jacobian. Leave magnetic feedback,
the circuit and the existing losses active. Repeat with the retuned
assembly supplying the history. Check each self-replay against its
original line signal before downsampling.

**Modal accounting.** For each higher mode, take the squared magnitude
of the projected impulse train at its eigenfrequency in mass-normalized
coordinates. Compare this ideal undamped excitation with the actual
squared envelope at the end of the last loaded substep, using the
solver's convention `M ((v + d q)² + (ω q)²)` for mass M and linear
decay rate d. Multiply by squared mass-normalized tip shape to obtain
the projected squared velocity envelope. Sum over modes, then repeat
50 ms later to measure attenuation in the coupled simulation.

For a separate estimate of the linear loss contribution, average
each projected envelope squared times `exp(−2 d t)` from release to
100 ms. The difference from the individual simulated band powers
also includes the contact interval, taper, nonlinear loss, feedback
and band limits. Compare the power of the summed traces with the sum
of their powers to measure interference. The final comparison includes
all remaining modes in the simulated 2–6 kHz tip signal.

Use both the full set of modes in 2–6 kHz and a narrower group within
5% of the retuned mode with the largest vertical tip shape above
3 kHz. Apply the same frequency limits to both assemblies. Grouping
avoids assuming one-to-one mode identity when resonances split or the
strongest mode switches.

**The brightness increase survives identical forcing.** On F3–D♯4,
tip velocity rose on all 44 reserved strikes with either force history.
The table gives paired median changes in 2–6 kHz level, in dB. Line
voltage is before any gain normalization. The first row reproduces
the previous simulation with each geometry driving its own hammer.

| Hammer history | Tip, all 44 | Tip, rank 41 | Line, all 44 | Line, rank 41 |
|---|---:|---:|---:|---:|
| Each assembly's own | +3.25 | +4.19 | +1.95 | +1.71 |
| Original for both | +3.47 | +3.89 | +2.26 | +1.69 |
| Retuned for both | +3.44 | +3.93 | +2.21 | +1.69 |

**The same excitation produces more tip motion.** For the upper
group (centers 3417–5721 Hz) at rank 41, the median change in
undamped excitation was −0.03 dB with the original history. The
change in projected squared velocity per unit of release energy was
+4.40 dB. The leading mode's median share of that projected squared
velocity rose from 63.8% to over 99.9% before interference. Across
all modes in 2–6 kHz the corresponding gain was +3.93 dB.

For example, on B♭3 at rank 41 the original assembly distributed
most of the upper response across 4358, 4423 and 4482 Hz. Their
mass-normalized vertical tip shapes were 33.9, 51.7 and 40.5
kg^(−1/2). The retuned assembly concentrated it at 4419 Hz with a tip
shape of 74.7 kg^(−1/2). The upper group's excitation changed by
−0.03 dB while its projection increased by 4.40 dB.

For a breakdown that adds up, use **means** of paired dB changes
with the original force history and the upper group. The last contribution
includes interference with modes outside this group.

| Contribution to tip velocity change | All 44 | Rank 41 |
|---|---:|---:|
| Undamped excitation | −0.22 | −0.07 |
| Change from ideal excitation to release | 0.00 | 0.00 |
| Tip projection per unit of release energy | +4.28 | +4.27 |
| Linear free decay estimate | −0.10 | −0.13 |
| Remaining change in individual band powers | +0.02 | +0.01 |
| Interference within the upper group | −0.15 | −0.10 |
| Including the remaining modes | −0.63 | −0.36 |
| **Total, before rounding** | **+3.19** | **+3.62** |

**Decay depends on register.** With the original force history,
median upper-group attenuation over 50 ms went from 1.90 to 1.82 dB
at rank 41. On F3 alone the retuned group lost an extra 2.11 dB.
Across ranks, the photographed F3–G♯3 keys lost 0.35 dB more in
paired median, while the extrapolated A3–D♯4 keys lost 0.19 dB
less. Tip projection increased on all 16 and all 28 strikes
respectively. A uniform reduction in damping cannot explain the
brightness increase.

**Checks and limits.** The 144 strikes include eight on D3–D♯3 and
92 unchanged controls. The maximum self-replay error was below
2 × 10⁻¹⁴ relative RMS. With the original force history, doubling
substeps and separately doubling beam resolution gave median rank-41
tip increases of 3.88 and 3.90 dB. Upper-group projection gains were
4.40 and 4.43 dB. Public tests cover impulse conservation, replay,
free decay, tip projection and constructive and destructive interference.

This identifies redistribution among modes in the simulated assembly.
The replay prescribes an external load, so the receiving hammer cannot
respond to the changed motion. The recordings do not establish which
set of modes is physically correct. Keep the hammer, loss and pickup
parameters fixed. The next comparison would check whether ETI resolves
the predicted neighboring peaks or a single strong resonance, allowing
for pickup harmonics and the recording noise floor.

### Does ETI resolve the predicted neighboring resonances?

Measure all 462 ETI sustains on F3–D♯4 (MIDI 53–63, 42 ranks per key).
For ranks 32, 35, 38 and 41 also analyze the **electrical output** of
both [assemblies](#what-changes-when-both-assemblies-receive-the-same-hammer-force)
after the existing pickup, circuit and high-pass filter. The 44 matched
strikes are a subset of the 462. Keep all fitted parameters fixed.

[Telik's thesis](https://www.dropbox.com/s/cwtgvlb3xu7hul6/2023_ET_Bachelorarbeit_V5.3_DIGI.pdf?dl=0)
documents direct recording, the gain adjustment after two keys and
the subsequent editing, including spectral denoising and a 35 Hz
high-pass filter (sections 4.2–4.3, printed pp. 33–39). I found no
frequency measurements resolving the candidate modes. Each take's
first 200 ms RMS supplies its own reference level. This cancels
constant gain. It cannot undo denoising or identify hammer speed.

Use the same private inputs and decoder as for the replay study.
The test logs measurements and leaves the archive unchanged.

```sh
go test ./internal/study/struck -count=1 -run '^TestHarpPeaks'
HARP_PEAKS=1 go test ./internal/study/struck -count=1 -timeout=15m -run '^TestLowHarpPeaks$' -v
```

**Detection.** Use 48 kHz mono with the standard onset trim. Apply
Blackman windows over 0–120, 40–280 and 240–480 ms. Zero-pad to
32768 samples, scale to sinusoidal RMS and interpolate local maxima
in log power. Estimate the fundamental separately in each frame from
H1–5. Exclude lines within 2.5 window cycles of a harmonic (20.8 Hz
in the first window, 10.4 Hz later). Require peaks to exceed the
median bin power within ±250 Hz by 12 dB and reach −65 dB relative
to opening RMS. Repeat at −55 and −75 dB.

Use the previous upper group's retuned center and the three original
modes within 5% of it with mass-normalized vertical tip shape above
10 kg^(−1/2). Adjacent predicted frequencies differ by 46–71 Hz.
Allow ±12 Hz per target. To test persistence, require another
qualifying peak within 8 Hz in the second, overlapping window. The
test also searches for a common frequency shift by anchoring one
peak within 5% of the group's center and checking the other spacings.

**Opening window, 44 matched strikes.** Columns are separate tests.
The first two count direct matches to the original three frequencies.
The last counts a direct match to the retuned frequency.

| Signal | At least two original | All three original | Retuned center |
|---|---:|---:|---:|
| ETI | 0 | 0 | 1 |
| Original simulation | 25 | 14 | 20 |
| Retuned simulation | 0 | 0 | 32 |

Across all 462 recordings no strike had two direct matches even at
−75 dB. At −65 dB allowing a common shift gave one pair and no
triples. Requiring persistence left zero direct matches to either
prediction in the recordings. Among the simulations, 24 original
strikes retained at least two peaks and 31 retuned strikes retained
the center. The detector also separated two synthetic peaks around
a stronger harmonic under a 200-fold gain change.

**Pickup sidebands.** A mechanical frequency can also appear displaced
by one fundamental in the pickup output. Count a target once if any
of these three positions qualifies. In the opening window the original
simulation then showed at least two original targets in 44/44 strikes
and ETI in 0/44. Restrict the retuned comparison to the 33 strikes
where the ±12 Hz interval around the target clears the harmonic mask
in both signals. The retuned simulation gave 33/33 hits and ETI 1/33,
rising to 3/33 at −75 dB.

To remove the peak detection threshold from this comparison, take
the strongest FFT bin across the same three ±12 Hz windows on those
33 strikes. Median levels were −82.94 dB recorded and −29.98 dB
retuned. The median paired excess was 51.96 dB. This is a narrow
frequency comparison. A shifted peak can fall entirely outside these
windows. It does not imply a 52 dB excess across the 2–6 kHz band
or identify the damping error.

**Which weaker lines recur?** As an exploratory check for
weaker or displaced lines, search ranks 30–42 at −85 dB and 10 dB
above the local median. Within 5% of the retuned frequency, find the
observed peak with the most strikes matching within ±12 Hz. Break ties
by median level. Take the strongest such line per strike. The table
gives medians over detections. A companion is another peak separated
by one measured fundamental within 8 Hz. A later match is within
8 Hz of the opening detection in the 40–280 ms window.

| Key | Retuned Hz | Observed Hz | dB | Hits of 13 | Companion | Later match |
|---|---:|---:|---:|---:|---:|---:|
| F3 | 3417 | 3398 | −54.7 | 8 | 2 | 7 |
| F♯3 | 3594 | 3627 | −62.0 | 9 | 8 | 9 |
| G3 | 3786 | 3830 | −67.8 | 13 | 3 | 7 |
| G♯3 | 3986 | 3996 | −65.6 | 9 | 7 | 7 |
| A3 | 4191 | 4376 | −68.2 | 2 | 2 | 0 |
| B♭3 | 4419 | 4495 | −66.3 | 12 | 12 | 12 |
| B3 | 4656 | 4712 | −81.3 | 4 | 0 | 0 |
| C4 | 4901 | 4942 | −70.3 | 8 | 5 | 6 |
| C♯4 | 5152 | 5217 | −69.6 | 12 | 12 | 2 |
| D4 | 5430 | 5512 | −79.5 | 8 | 4 | 0 |
| D♯4 | 5721 | 5694 | −83.7 | 4 | 1 | 0 |

Eight keys show a recurring line in at least eight strikes. On B♭3,
the median companion spacing is 233 Hz and the median level falls
8.4 dB between windows. None of the selected lines still qualified
within 8 Hz in the 240–480 ms window. These are detection limits.
A line can drift, merge with a harmonic or fall below the threshold.

**Decision.** Neither assembly reproduces the observed early spectrum.
ETI gives little support for the original strong, closely spaced
triplet or the retuned strong, persistent single resonance. Weak lines
a fundamental apart could arise from pickup mixing. They cannot by
themselves establish the number of mechanical modes. The next check
would test whether their phase differences follow the fundamental
across strikes and time before changing mechanical losses or geometry.
The player and fitted parameters are unchanged.

### Do the ETI companions track fundamental phase?

Yes, most clearly on B♭3. Each companion has a repeatable phase
relationship to the central peak and the fundamental. On this key the
relationship also survives into a separate time window. The electrical
recording alone cannot tell us where the coupling happens.

Use the [peak study](#does-eti-resolve-the-predicted-neighboring-resonances)
inputs (`LOW_ROOT`, `LOW_ZIP` and the decoder on `PATH`). No new fits
or audio files are produced.

```sh
go test ./internal/study/struck -count=1 -run '^TestHarpClosure$'
HARP_CLOSURE=1 go test ./internal/study/struck -count=1 -timeout=15m -run '^TestLowHarpClosure$' -v
```

**Selection.** Reuse the opening 0–120 ms detections from ranks
30–42 on all 11 keys. Of 143 takes, 89 had the recurring peak and
56 also had a companion. The previous count kept the spacing closest
to one fundamental. Here keep the strongest qualifying companion
on each side within the same ±8 Hz tolerance. There were 32 takes
with both sides, giving 88 pairs from the 56 strikes. The two sides
of a strike share a peak and are dependent.

**Measurement.** Project the recording onto each measured frequency
with a Blackman window centered in time. Use the measured low harmonic
pitch for H1. For each pair compute the wrapped angle
`φ(high) − φ(low) − φ(H1)`, called phase closure. If the spacing
equals H1, shifting the time origin cancels out. Frequencies are
measured independently so a mismatch can accumulate phase. Constant
positive recording gain cancels. The concentration R is the length
of the mean unit vector across strikes of one key and side. It reaches
one when all angles coincide. A fixed phase offset is allowed.

**Controls.** Shuffle the higher line across strikes of the same key
and side 19,999 times. First use the recorded onset as reference.
Then subtract n times the H1 phase from the lower line and n+1 times
from the higher one before shuffling, with n the rounded median
lower frequency divided by pitch (median of ratios). This keeps the
observed closure and reduces sensitivity to strike timing. Both
comparisons are descriptive. Ranks are ordered by level and may
share systematic trends. Synthetic checks recover a known phase
offset over a 200-fold gain change, reject dispersed phases at exact
spacing, and show that a repeatable onset can give high R even for
a detuned pair. Its 2 Hz mismatch gives 86.4° drift over 120 ms.

All groups with at least five strikes are shown. The side is relative
to the recurring peak. The two shuffle columns give mean R.

| Key | Side | Strikes | Mean closure | R | Onset shuffle | H1 shuffle | Both peaks at 120–240 ms |
|---|---|---:|---:|---:|---:|---:|---:|
| F♯3 | lower | 8 | +63.6° | 0.9991 | 0.314 | 0.373 | 0 |
| G♯3 | lower | 5 | −114.4° | 0.9997 | 0.596 | 0.641 | 0 |
| G♯3 | upper | 6 | −105.2° | 0.9894 | 0.357 | 0.367 | 1 |
| B♭3 | lower | 11 | −108.9° | 0.9997 | 0.275 | 0.276 | 7 |
| B♭3 | upper | 12 | +79.5° | 0.9985 | 0.261 | 0.259 | 12 |
| C4 | lower | 5 | +71.4° | 0.9975 | 0.730 | 0.869 | 0 |
| C♯4 | lower | 11 | −106.4° | 0.9984 | 0.292 | 0.288 | 0 |
| C♯4 | upper | 12 | +67.0° | 0.9983 | 0.278 | 0.262 | 0 |

**Persistence.** Redetect both peaks independently within 8 Hz of
their opening frequencies in the nonoverlapping 120–240 ms window,
using the same level, local floor and harmonic gates. Do not select
again on spacing or phase. On B♭3 the median absolute closure change
was 1.7° below and 1.4° above. All 19 surviving pairs changed by
less than 10°. Only one pair elsewhere passed the later gates
(G♯3, 8.4°). C♯4 supports repeatability across strikes only.
Its peaks could have faded or moved outside the gates.

**Physical interpretation.** When both companions qualified, the
median angular separation between their closures was 172.0° on
B♭3 and 173.4° on C♯4 (11 strikes each). G♯3 gave 13.2° in four
strikes. A single fixed phase rule would miss this difference.
Treat the peaks as a linked family when counting possible resonances.
Pickup mixing is plausible, but shared excitation or coupling in the
mechanical system could also preserve phase. The measurements give
no reason to add an independent mechanical pole for each companion.
Keep the model unchanged. A useful next test would compare these
two-sided phase patterns before and after the existing pickup on
identical simulated motion.

### Where do the companion phases appear in the simulation?

Trace both existing assemblies through the same 143 strikes as the
[ETI phase check](#do-the-eti-companions-track-fundamental-phase).
Reproduce the existing SI calibration on its usual panel and keep
the strike settings, losses, geometry and pickup fixed throughout.
These are diagnostics across ranks 30–42, including training ranks.

```sh
go test ./internal/study/struck -count=1 -run '^TestHarpStage'
HARP_STAGES=1 go test ./internal/study/struck -count=1 -timeout=15m -run '^TestLowHarpStages$' -v
```

With the same private inputs and decoder as above, collect three
signals from each coupled trajectory at four substeps per sample.

1. Total vertical tip displacement in meters, including feedback.
2. Flux linkage in weber-turns, subtracting its value at rest.
   Evaluate the axial field at the actual tip and fundamental
   displacements before averaging substeps.
3. Jack voltage after the circuit, wiring polarity and modeled 35 Hz
   high-pass filter.

The probe reproduces the normal voltage samples exactly in the
synthetic test at both four and eight substeps. A second test
recovers equal and opposed side phases under gain and polarity changes.

Use the same peak gates, opening RMS per signal and two disjoint
120 ms windows. First select the recurring peak on displacement,
then look for it within 8 Hz in flux and voltage. Repeat using
the recurring voltage peak as the reference, as in the direct
recordings. Match both frequencies within 8 Hz when tracing a pair
between stages or comparing the simulated output to ETI at the same
rank. The latter comparison searches the voltage at the recorded
center regardless of the model's preferred peak.

For strikes with both sides, subtract the lower pair's closure from
the upper pair's closure. The result is
`φ(upper) + φ(lower) − 2φ(center)` modulo 360°. H1 phase and any
overall polarity cancel. Report the median absolute wrapped angle.
This distinguishes a common rotation of both closures from a change
in their separation.

**Where pairs first qualify.** Each side counts as a pair with its
center. The same strike can contribute two pairs. The two selection
methods examine the same trajectories and must not be added together.

| Assembly | Center selected from | Voltage pairs | Also in tip | Also in flux | Still in voltage at 120–240 ms |
|---|---|---:|---:|---:|---:|
| Original | Tip | 230 | 0 | 230 | 230 |
| Original | Voltage | 244 | 0 | 244 | 235 |
| Retuned | Tip | 218 | 0 | 210 | 218 |
| Retuned | Voltage | 218 | 0 | 210 | 218 |

The pickup already produces linked companions. The absolute closures
rotate through differentiation, loading, wiring and filtering. For
two-sided groups measurable in flux and voltage, the per-key median
change in their separation was just 0.09–0.12°. Eight retuned voltage
pairs missed the flux gates. Each signal has its own RMS and noise
floor, so a failed gate cannot locate the origin of those pairs.

**Which line is the center?** Each cell gives the median center
frequency in Hz and median separation on two-sided detections.
The original assembly gives a very different answer on identical
motion when the voltage selects the peak. The recording supplies
only the voltage view.

| Key | ETI | Original, tip selects | Original, voltage selects | Retuned, voltage selects |
|---|---:|---:|---:|---:|
| G♯3 | 3996.1 / 13.2° | 3983.8 / 0.1° | 3834.5 / 177.5° | 3985.7 / 0.1° |
| B♭3 | 4494.7 / 172.0° | 4482.0 / 0.4° | 4248.7 / 179.5° | No pair |
| C♯4 | 5216.5 / 173.4° | 5163.6 / 0.4° | 4953.9 / 179.7° | 5152.2 / 0.2° |

For example, the original B♭3 voltage selects a peak 233.3 Hz
below the tip-selected line, almost exactly one fundamental. Its
two closures are +72.5° and −106.9°, while ETI gives −108.9° and
+79.5°. The separation looks similar even though the order and
frequencies differ. The retuned B♭3 target near 4419 Hz is close to
H19 and the harmonic mask limits what can be resolved there.

**Agreement with ETI.** Only 7 of the 88 recorded pairs matched both
frequencies in the original voltage (one on G3 and six on D4).
The retuned voltage matched three, all on G♯3. Neither matched a
pair on B♭3 or C♯4. Just 20 of the 88 recorded pairs qualified
in the second window. The much higher persistence of the simulated
pairs is consistent with the earlier level discrepancy. These counts
alone cannot distinguish slower decay from a louder initial signal.

**Decision.** The current pickup can give both phase patterns.
The striking difference between keys may partly reflect which
member of a frequency family is visible. The DI recordings cannot
identify a mechanical carrier from phase separation alone. Keep the
model unchanged. A useful next test would track the whole family
across ranks and time, including lines two fundamentals away, to
check which carrier assignment predicts the other lines and their
signed closures.

### Which line is the mechanical carrier?

The [stage measurements](#where-do-the-companion-phases-appear-in-the-simulation)
showed how easily a sideband can become the most repeatable voltage
peak. Test five possible carrier positions on the same F3–D♯4 panel
of 143 ETI takes and both fixed simulations. Use the same private
inputs and decoder. This analysis creates no audio assets.

```sh
go test ./internal/study/struck -count=1 -run '^TestHarpFamily'
HARP_FAMILY=1 go test ./internal/study/struck -count=1 -timeout=15m -run '^TestLowHarpFamily$' -v
```

**Prediction.** Let C be the recurrent voltage peak measured on one
strike and F the measured fundamental. Inspect C + jF for j from
−2 through +2. Keep the existing level, local noise and harmonic
gates. Require C plus at least one companion within 8 Hz of its slot.
This admits pairs separated by 2F even if the intervening peak is
undetectable. Redetect C within 8 Hz in the separate 120–240 ms
window and apply the same gates there.

For a weak mechanical oscillation, the first-order change in flux
is its displacement times the pickup slope along the fundamental
trajectory. Probe that slope on the existing simulations at the same
key, rank and time. Only the fundamental displacement enters this
derivative. For carrier position m, predict line j from slope harmonic
j−m, including negative orders by conjugation. Apply the voltage
derivative, load response, substep averaging and modeled high-pass
phase. Reference both spectra to their own H1 voltage phase. The
calculation assumes one weak carrier and approximately stationary
motion within each window. It does not impose a new pole on the model.

**Scoring.** Project the five complex voltage coefficients onto each
predicted pattern. The squared normalized inner product ranges from
zero to one. It removes one common amplitude and phase per frame.
It measures the shape of these five slots only. Include subthreshold
slots in the projection so that predicting a strong absent line costs
something. For phase checks use only pairs passing both detection
gates. All coefficients use the exact grid C + jF at the Blackman
window midpoint. A signed phase error near 180° indicates opposite
sign even when stronger lines dominate the projection.

For the split check, leave ranks 32, 35, 38 and 41 out of both
recurring peak selection and choice of m. Choose one m per key by
mean opening score on the other nine ranks. Keep it fixed for the
reserved strikes and later window. This split checks the assignment
within the existing calibrated system. The later window also includes
nonreserved ranks. Log groups 0, 1 and 2 give selection, reserved
and later frames. The all-ranks view uses the earlier peak selection
for comparison.

**Simulation check.** Select m on each simulated voltage frame and
look independently for a single detected tip line within 8 Hz of
one of the five slots. The two agree in 143/143 original and 109/109
retuned opening frames with a unique tip reference. The other
34 retuned strikes lack a qualifying family or unique reference.
The original assembly places the carrier one slot above C in 104
cases and one below in 39. The retuned assembly places it at C
in all 109. This checks recovery within the same physical model.
It cannot validate the pickup physics against ETI. A separate
synthetic test recovers all five positions when a sideband is
stronger than the carrier. Reading the slope leaves the three
simulated signals sample-identical in the probe test.

**ETI.** With all ranks available, 85 opening frames qualified.
In order from C−2F to C+2F the detection counts were 45, 47, 85,
41 and 73. The wider search explains the increase from 56 strikes
in the immediate-neighbor study. The split retained 58 selection
and 26 reserved opening frames. Only 37 frames qualified in the
later window.

A large score sometimes concealed an almost 180° error on the
weaker adjacent lines. On B♭3 the original assembly's pickup slope
gave a median absolute error of 175.1° on adjacent pairs and 2.6°
on pairs spaced by 2F in the all-ranks opening view. As a sensitivity
check, reverse the **entire** recording convention. On the H1 clock
this changes the sign of odd offsets relative to the center.
It leaves phase differences two slots apart unchanged. Run the same
selection and evaluation for each global convention. Never select
polarity by key or rank.

The table reports mean scores on the same 26 reserved strikes.
The center column fixes the carrier at C. The selected column uses
the offset chosen on the other ranks. Errors are median absolute
wrapped errors over detected pairs, which can share a strike.

| Assembly | Global sign | Center | Selected | F error, 45 pairs | 2F error, 46 pairs |
|---|---|---:|---:|---:|---:|
| Original | Existing | 0.037 | 0.518 | 173.7° | 9.9° |
| Original | Reversed | 0.048 | 0.824 | 6.3° | 9.6° |
| Retuned | Existing | 0.035 | 0.527 | 174.1° | 9.5° |
| Retuned | Reversed | 0.048 | 0.823 | 5.9° | 9.1° |

The small change in 2F error comes from reselecting m on the
nonreserved strikes under each sign. The measured 2F phases are
invariant. With the original assembly and the existing assignments
held fixed, reversing the sign alone gives approximately 0.81.

Here are the original assembly's assignments under the reversed
control. Frequencies are medians inferred from C + mF on reserved
strikes. The later column applies the same assignment in the second
window wherever measurable, across all ranks.

| Key | Reserved strikes | m | Inferred Hz | Reserved score | Later score |
|---|---:|---:|---:|---:|---:|
| F3 | 3 | +1 | 3574.1 | 0.223 | 0.202 |
| F♯3 | 3 | +1 | 3811.7 | 0.949 | 0.928 |
| G3 | 3 | +1 | 4025.3 | 0.934 | 0.949 |
| G♯3 | 3 | +1 | 4204.5 | 0.904 | 0.888 |
| A3 | 1 | 0 | 4374.9 | 0.417 | — |
| B♭3 | 4 | +1 | 4726.2 | 0.855 | 0.884 |
| B3 | 1 | +1 | 4957.4 | 0.913 | — |
| C4 | 3 | +1 | 5204.1 | 0.965 | 0.960 |
| C♯4 | 3 | −1 | 4940.5 | 0.953 | — |
| D4 | 2 | +1 | 5801.8 | 0.944 | — |

D♯4 lacked eligible reserved strikes. F3 and A3 remain weak.
On G♯3 the median adjacent phase error was still 81.6° on the
reserved strikes despite the high score. The C♯4 estimate falls
below C4. A good within-key match does not establish that the same
mechanical mode has been followed across the register.

Treat this as a clue about the sign convention. We inspected the
phase discrepancies before adding this control, so the reserved
ranks are a check on the assignments. They cannot provide a blind test of polarity.
The [earlier wiring study](#harp-wiring-pitch-movement-and-upper-harmonics)
found support for the existing polarity in the bass. The direct
recordings have no independent absolute polarity reference.

**Decision.** A repeatable peak is often consistent with a sideband.
Do not retune a mechanical mode to that peak, or infer a new mode
from every neighbor. Even the higher scores describe relative
levels and phases around a measured frequency. They do not predict
the absolute pitch, attack energy or decay. Keep the renderer and
wiring unchanged. The next discriminating check would estimate the
sign independently from low harmonics on these same keys, without
using any of the five upper lines, and see whether it predicts the
odd-offset phases.

### Do the low harmonics predict upper sideband polarity?

Use the same 143 ETI takes, assemblies and private inputs as the
[five-line study](#which-line-is-the-mechanical-carrier). All
measurements are in memory.

```sh
go test ./internal/study/struck -count=1 -run '^TestHarpPolarity'
HARP_POLARITY=1 go test ./internal/study/struck -count=1 -timeout=15m -run '^TestLowHarpPolarity$' -v
```

**Independent sign estimate.** Compare H2–H5 in the 120–240 ms
window on every strike, regardless of which upper lines are present.
The pitch estimate uses low harmonic magnitudes. Neither the phase
of H1 nor any of the five upper coefficients enters the sign choice.
Normalize each complex vector to unit length to cancel constant gain.
For each sign minimize the squared error over one shared time shift,
in half-degree steps of the fundamental phase. Each harmonic rotates
by its order times that shift. The margin in dB is ten times the
base-ten logarithm of reversed error divided by existing error.
Negative values favor reversal.

Select a single sign per renderer from the median margin on nine
ranks per key (99 strikes). Reserve ranks 32, 35, 38 and 41 on
all 11 keys (44 strikes). Check the opening window, H1–H5 and the
time-invariant phase combination `2φ(H2) − φ(H4)` separately.
A single sinusoid can trade sign for time shift. The synthetic test
checks this ambiguity for odd harmonics and verifies that H2 and
H4 together distinguish the two signs under gain and timing changes.

**Sign convention.** The earlier viscoelastic renderer calls
[`orbitField.readFlux`](../../internal/study/struck/eti_orbit.go),
which takes current flux minus previous flux. The
[coupled solver](../../internal/study/struck/rhodes_harp_coupled_test.go)
computes induced voltage as the *negative* time derivative of flux
linkage. Both apply the same alternating pickup groups. To isolate
this distinction, feed the earlier difference operator the same
linkage along a single free mode as the coupled solver. Before load
and wiring, the sum of the two derivative estimates has relative
RMS below 0.0001. This test isolates a global sign difference
independently of the recordings.

**Low harmonics.** Replay the earlier viscoelastic readout on the
same keys with the same 73-key winding pattern. The selected global
sign won every H2–H5 comparison by more than 1 dB, including all
44 reserved strikes. The opening H2–H5 and later H1–H5 checks gave
the same decisions. The last column counts reserved strikes where
the even-only phase check favored reversal.

| Renderer | Selected sign | Selection median dB | Reserved median dB | H2/H4 reversed |
|---|---|---:|---:|---:|
| Earlier viscoelastic | Existing | +12.41 | +12.76 | 7/44 |
| Coupled original | Reversed | −21.19 | −20.68 | 42/44 |
| Coupled retuned | Reversed | −20.13 | −20.59 | 40/44 |

This reconciles the [bass result](#harp-wiring-pitch-movement-and-upper-harmonics)
with the upper-register measurements. The two readouts have opposite
output conventions. Absolute polarity at the recording input remains
unknown.

**Prediction on upper lines.** Lock the global sign from the low
harmonics. Select the carrier per key on the nonreserved opening
frames as before. On the 26 eligible reserved strikes, compare that
sign with its opposite at the **same carrier**. This changes only
the odd offsets on the H1 phase reference. The earlier five-line
table allowed carrier selection to change with the sign, so its
opposite-sign scores differ slightly.

| Assembly | Score with predicted sign | Opposite | Median adjacent error | Opposite | Median 2F error, either sign |
|---|---:|---:|---:|---:|---:|
| Original | 0.824 | 0.515 | 6.27° | 173.73° | 9.55° |
| Retuned | 0.823 | 0.522 | 5.91° | 174.09° | 9.05° |

For each assembly the predicted sign improved the score on 25/26
strikes and gave the smaller error on 40/45 adjacent pairs. All 46
pairs spaced by 2F were invariant. The original assembly's errors on
B♭3 and C♯4 fell to 4.9° and 7.1°. F3 and G♯3 still gave 104.1°
and 81.6°. Pairs within a strike share lines. This checks a prediction
from disjoint frequencies and times on a previously examined dataset.
It is not a new independent recording or a test of absolute tuning.

**Decision.** Preserve the alternating winding pattern and the
reciprocal signs of voltage and force inside the coupled solver.
For future comparisons with ETI, use one global inversion at the
coupled output. The diagnostic applies it algebraically to the
recording, which gives the same relative sign. No playback code,
physical parameters or banks changed. A sign correction affects
phase comparisons and subtraction. It cannot change the spectral
magnitudes or explain the excessive persistence of upper partials.

### Do inferred carriers follow one mode across the register?

**Output reference.** The ETI stage and frequency-family comparisons
now invert the simulated jack voltage once, after the winding map,
load and high-pass filter. The polarity audit still requests the raw
solver output. The older tables above use the original sign labels.
For the five-line test, `opposite 0` now means the ETI reference
(formerly reversed) and `opposite 1` the solver reference. On 26
reserved strikes the default reproduces 0.82401 and 0.82323 for
the original and retuned assemblies. At a fixed carrier, the inversion
shifts the H1-referenced phase difference between adjacent lines by
180° and leaves the difference across 2F unchanged. The tip trajectory, flux, feedback and player are unchanged.

Use the same private inputs as the [sign test](#do-the-low-harmonics-predict-upper-sideband-polarity).

```sh
go test ./internal/study/struck -count=1 -run '^TestHarp(ETIReference|Register)'
HARP_REGISTER=1 go test ./internal/study/struck -count=1 -timeout=15m -run '^TestLowHarpRegister$' -v
```

**Cross-check without a center peak.** On the same 143 strikes,
look for two off-harmonic peaks separated by twice the measured
fundamental F within 8 Hz. Search midpoints from 16F to 23F,
covering the earlier register estimates. Use the same opening
120 ms, −85 dB threshold and 10 dB margin above the local floor. The 1.8–7 kHz detector
must resolve both members. This limits coverage at the top.
The midpoint is a possible mechanical frequency if these peaks
are the first sidebands.

Select the most recurrent midpoint within ±12 Hz on the nine
nonreserved ranks per key. Each strike gets one vote, breaking ties
by the median level of the weaker peak. Other sideband orders can
give the same spacing. On F♯3, for example, counting recurrence
alone favored 4181 Hz and gave 165° median phase error on the
reserved strikes. After seeing this failure we required the training
pair to agree with the predicted phase across the two first
sidebands to within 90°. This is an exploratory refinement on the
same dataset. Apply no phase gate to ranks 32, 35, 38 and 41.

Measure the five complex voltage coefficients again, now centered
on the pair midpoint. Score that midpoint as the carrier. Compare
with the prior voltage-peak method, which can select a carrier off
its center. The two methods share the recordings and pickup
response. Agreement checks the choice of spectral lines and cannot
by itself prove which part of the assembly is moving.

**Results.** In simulated voltage, every eligible reserved midpoint
had a detected tip-motion peak within 8 Hz (44/44 original and 36/36
retuned). In ETI, 24/44 reserved strikes qualified. Only 11 of those
24 had a detected voltage peak at the midpoint itself. Both pickup
templates gave the same per-key median frequencies. The table uses
the original template for the score (median fraction of complex
energy explained in the five lines) and the phase error across 2F.
The model column is the retuned mode with the largest tip coefficient
above 3 kHz.

| Key | Training / 9 | Reserved / 4 | Reserved midpoint Hz | Model Hz | Score | Phase error |
|---|---:|---:|---:|---:|---:|---:|
| F3 | 5 | 2 | 3605.5 | 3417.0 | 0.975 | 12.6° |
| F♯3 | 6 | 3 | 3811.5 | 3594.0 | 0.987 | 5.2° |
| G3 | 9 | 3 | 4024.7 | 3785.7 | 0.933 | 6.4° |
| G♯3 | 6 | 3 | 4204.6 | 3985.7 | 0.919 | 11.0° |
| A3 | 1 | 0 | — | 4191.3 | — | — |
| B♭3 | 8 | 4 | 4726.2 | 4419.5 | 0.895 | 2.2° |
| B3 | 3 | 1 | 4957.4 | 4656.3 | 0.953 | 9.9° |
| C4 | 5 | 3 | 5204.0 | 4900.5 | 0.972 | 13.4° |
| C♯4 | 9 | 3 | 4941.0 | 5152.2 | 0.951 | 9.4° |
| D4 | 5 | 2 | 5802.2 | 5429.9 | 0.948 | 18.1° |
| D♯4 | 0 | 0 | — | 5720.6 | — | — |

The two methods overlapped on 23 reserved strikes. Outside F3 the
median absolute difference on each shared key was at most 0.51 Hz.
F3 moved from 3574.1 Hz (three strikes, score 0.235) to 3605.5 Hz
(two, 0.975). Just one strike was common, with a 28.44 Hz difference.
The G♯3 result across 2F leaves the earlier adjacent-line phase error
open. Neither A3 nor D♯4 has a reserved estimate.

**Continuity check.** Predict each interior key by the geometric
mean of its neighbors' training medians, requiring at least three
training matches on each side. Compare the nearest carrier position
in the same five lines with the measured midpoint. The prediction
never enters the selection. On F♯3, G3 and B3 both chose the same
position. On C4 the neighbor prediction favored one position below
the midpoint and the score fell from 0.972 to 0.035.

On C♯4 the training median was 4938.3 Hz and all three qualifying
reserved strikes had a direct peak near the midpoint. C4 and D4
predicted 5495.5 Hz, two fundamental spacings higher. Assigning that
position dropped the score from 0.951 to 0.024 (retuned template,
0.948 to 0.020). No C♯4 pair recurred within 12 Hz in the 120–240 ms
window, so the opening evidence cannot establish its persistence.

**Decision.** Eight keys put the midpoint 5.5–6.9% above the model
frequency. C♯4 puts it 4.1% below. The median across all nine keys
is +6.2%. Keep the model parameters fixed. The opening supports a
repeatable group of spectral lines at C♯4, but identifying a single
mechanical mode across this break would require separate evidence.
A smooth correction would obscure that distinction.

### Do two carrier families coexist from C4 to D4?

**Question.** On C♯4 the neighbor prediction is about 2F above the
selected carrier, where F is the measured fundamental. The two
candidates can share a first sideband. A single moving tine can also
produce a third sideband at the other candidate's outer first
sideband. Counting peaks alone cannot distinguish these explanations.

Use the [register study](#do-inferred-carriers-follow-one-mode-across-the-register)
inputs and the same two assemblies. The [Go diagnostic](../../internal/study/struck/rhodes_harp_coexist_test.go)
stores no recordings or fitted parameters.

```sh
go test ./internal/study/struck -count=1 -run '^TestHarpCoexist'
HARP_COEXIST=1 go test ./internal/study/struck -count=1 -timeout=15m -run '^TestLowHarpCoexist(Peaks)?$' -v
```

**Recordings.** Scan all 126 sustains, ranks 1–42 on each key.
Use the previous training medians of 5201.7, 4938.3 and 5806.0 Hz.
Look one F below on C4 and D4, one F above on C♯4, for the shared
peak M within 12 Hz. Test for companions at M−2F and M+2F within
8 Hz, using the previous off-harmonic, level and local noise gates.
These give candidate carriers at M−F and M+F. Rank orders the takes
within a key. It does not measure hammer speed. All level comparisons
use ratios within a strike to cancel changes in recording gain.

| Key | Lower pair | Upper pair | Both | Ranks with both | Stronger outer line |
|---|---:|---:|---:|---|---|
| C4 | 3 | 8 | 3 | 36, 37, 39 | Upper by 15.0, 12.4, 9.5 dB |
| C♯4 | 12 | 2 | 2 | 41, 42 | Lower by 16.0, 9.7 dB |
| D4 | 0 | 7 | 0 | — | — |

All pairs were in ranks 30–42. In the separate 120–240 ms window
only four C4 upper pairs remained. A missing pair is inconclusive.
For example, 18/29 lower-rank C♯4 openings had a direct peak within
16 Hz of 4938.3 Hz even though none had a qualifying pair. This
wider window allows frequency drift in the direct count only.

**Predict one line at a time.** Use the two existing pickup slope
templates separately on ranks 30–42. Compare the earlier assignment,
the opposite assignment, and both together on the same five complex
coefficients from M−2F to M+2F. Omit each coefficient in turn.
Estimate one complex amplitude per carrier by least squares on the
other four and predict the omitted coefficient. Sum the five squared
errors per strike. Report the median of 10 log10(joint error / earlier
error). Positive values favor the earlier single carrier. Also check
the shared coefficient alone. The synthetic test recovers known
mixtures under a 200-fold gain change.

| Key | Detected / 13 | Reserved / 4 | Error change, original | Retuned | Competitor dB, ranks 30–35 | Ranks 36–42 |
|---|---:|---:|---:|---:|---:|---:|
| C4 | 8 | 3 | +3.67 dB | +3.53 dB | −30.5 (1) | −25.5 (7) |
| C♯4 | 12 | 3 | +1.97 dB | +1.87 dB | −25.6 (6) | −27.9 (6) |
| D4 | 7 | 2 | +1.89 dB | +1.82 dB | −19.2 (4) | −19.4 (3) |

The last two columns give the median amplitude of the competing
carrier relative to the earlier one in the joint projection of all
five lines, using the original template. Counts are in parentheses.
They describe how the projection splits the signal. They cannot
establish the physical level of a second mode.

Adding the second carrier increased the total prediction error on
all 27 qualifying openings, including all eight reserved strikes,
with both templates. The competing carrier alone also lost all 27
comparisons. For the shared line alone, the joint prediction improved
on one strike with the original template and two with the retuned
template. As a control, fix M from the training medians and each
strike's low pitch without detecting any upper peak. Adding the
second carrier still increased total prediction error on all 39
strikes with each template.

**Separate lines.** After inspecting the opening peaks, search the
same band (±2.5F around the predicted M) for three consecutive lines
each more than 25 Hz from the proposed grid. Require each adjacent
spacing to agree with F, and the total span with 2F, within 8 Hz.
Count overlapping triplets once per strike. Only C♯4 ranks 37–41
qualified, all in the opening. Four of these five strikes also
contained the lower pair. Triplet centers fell near 17.5F, 18.5F or
19.5F. At ranks 39–41 the line near 5.13 kHz was 10.5–12.2 dB below
the shared peak. This exploratory observation does not establish
a mechanical origin or exact half-integer locking.

**Decision.** Keep the single assignment on each key. The outer
lines become more similar in level in the five dual detections,
but the complex predictions give no evidence of a rank-dependent
handover between these two carriers. The test assumes exact 2F
separation and a common pickup response within 120 ms. It cannot
exclude a weak or detuned mode, or identify the separate C♯4 lines.
No change to the mechanical model follows from this check.

### Are the C-sharp 4 lines locked to half the fundamental?

The [coexistence study](#do-two-carrier-families-coexist-from-c4-to-d4)
found a second group of peaks on C♯4 ranks 37–41. Test three possible
explanations. Period doubling predicts lines tied to odd multiples of
F/2. Modulating an off-harmonic oscillation by the fundamental predicts
a shared frequency offset and a repeatable phase relation between
adjacent lines. Several independent oscillations need not have either
property. A common mechanical excitation can also correlate phases.

Use the same private inputs. The [Go tests](../../internal/study/struck/rhodes_harp_half_test.go)
check known phase drift, a shared offset, independent detuning, a
direct F/2 tone and prediction of an omitted line. The phase controls
vary gain by a factor of 200.

```sh
go test ./internal/study/struck -count=1 -run '^TestHarpHalf'
HARP_HALF=1 go test ./internal/study/struck -count=1 -timeout=10m -run '^TestLowHarpHalf(Pickup)?$' -v
```

**Phase evolution.** Scan all 42 C♯4 attacks at half orders 7.5–24.5
using the previous peak gates within 16 Hz of each target. Measure the
complex coefficient at the target, with F from the first five harmonics
of the opening 120 ms. In overlapping 80 ms Blackman windows advancing
10 ms, subtract the expected phase advance and the corresponding
multiple of the measured H1 drift. Report the average residual rate
between window centers at 40 and 80 ms. A positive value means the
line runs faster than the target. For the strongest recurring pair,
both lines passed the opening gates together on ranks 36–41.

| Rank | F, Hz | Peak near 17.5F, Hz | Peak minus 17.5F, Hz | Phase drift, Hz | 18.5F drift, Hz | Adjacent phase |
|---|---:|---:|---:|---:|---:|---:|
| 36 | 276.934 | 4851.0 | +4.66 | +4.52 | +5.32 | 74.8° |
| 37 | 276.936 | 4850.9 | +4.48 | +4.57 | +5.19 | 65.8° |
| 38 | 277.026 | 4850.4 | +2.45 | +2.72 | +4.51 | 67.9° |
| 39 | 277.106 | 4850.5 | +1.15 | +1.42 | +1.29 | 90.4° |
| 40 | 277.168 | 4851.4 | +0.99 | +1.24 | +0.67 | 82.9° |
| 41 | 277.444 | 4850.1 | −5.16 | −4.84 | −5.57 | 99.1° |

The lower line passed the peak gates within 24 Hz at both endpoints
on all six strikes. The upper line did so on ranks 36, 37 and 40.
Treat its other drift values cautiously. The lower line's drift kept
the same sign with 60 ms windows, though only rank 38 passed both
short-window gates. H2, H3 and H5 gave fundamental rates within
0.022 Hz of H1 on the 80 ms check. H4 disagreed by up to 1.8 Hz.

**Locking and mixing.** For order q, subtract q times the H1 phase
from the upper phase at the opening midpoint. Double this angle
before testing half-order locking to remove the two possible signs.
Circular concentration (length of the mean unit vector) was 0.395
and 0.468 for the two lines. Subtracting the lower phase and H1
phase from the upper gave 0.978 at 80.1°. On just ranks 37–41 this
gave 0.975 at 81.2°. Median absolute drift difference was 0.67 Hz
on the six strikes.

Exchanging upper lines between strikes gave mean concentration 0.760
with the onset reference and 0.380 after subtracting 17 times the H1 phase from
both terms, using the [phase shuffle](#do-the-eti-companions-track-fundamental-phase).
Even without subtracting H1 the original pair reached 0.956.
The lines move together, but a repeatable attack and six neighboring
ranks limit how well this separates pickup mixing from another
common source.

**Direct half-rate check.** On ranks 30–42 compare the F/2 coefficient
with the median level 30–90 Hz to either side in three consecutive
120 ms windows. Reestimate F in each. Only rank 40 exceeded the local
median by 10 dB in the opening. Its strongest point within ±20 Hz
was 15 Hz above F/2. No strike cleared 10 dB in either later window.
This check cannot exclude a brief or weak half-rate component.

**Pickup prediction.** On all 13 high ranks, project five complex
coefficients onto the [existing pickup slope predictions](#which-line-is-the-mechanical-carrier).
Choose the carrier position by mean score on nine ranks. Report
the mean fraction of those five lines' energy explained on ranks
32, 35, 38 and 41. All ranks were previously examined. This checks
consistency within the dataset.

| Five-line center | Selected carrier | Original | Retuned |
|---|---|---:|---:|
| 17.5F | 16.5F slot | 0.626 | 0.654 |
| 16.5F | 16.5F slot | 0.610 | 0.632 |
| 18.5F | 16.5F slot | 0.673 | 0.701 |
| 4851 Hz | 4851 Hz − F | 0.635 | 0.663 |

The position is one F below the strongest peak. Subtracting F from
its measured frequency gives 4572.7–4574.2 Hz across ranks 36–41.
Ranks 37 and 38 also have direct peaks at 4575.5 and 4575.1 Hz.
The remaining four lack a direct detection there. The slot label
specifies the order in the projection. It does not impose exact
half-order locking on the measured peak.

With the 17.5F grid the original template predicts the adjacent
phase between the two strongest recurring lines to within 20° on
ranks 36–41. Some lower slots disagree by nearly 180°. As a stricter
test, predict each omitted coefficient using the other four. Divide
the sum of squared errors by the energy of the five observations.
A value below one improves on predicting zero for each missing
coefficient. On the four reserved strikes, in rank order, this gives
1.578, 0.359, 1.008 and 0.573 for the original assembly and 1.233,
0.310, 0.970 and 0.551 for the retuned assembly.

**Decision.** Exact period doubling is a poor explanation for the
observed drift. The best-supported hypothesis is an oscillation
near 4.57 kHz mixed with the fundamental. The electrical recordings
alone do not establish which part vibrates, where mixing occurs or
whether a common attack drives multiple nearby modes. Keep the
physical model unchanged.

### Does the assembly predict the 4574 Hz carrier?

The [C♯4 phase test](#are-the-c-sharp-4-lines-locked-to-half-the-fundamental)
gave a candidate carrier one fundamental below the peak near 4851 Hz.
This is an inference from voltage. Check it against the existing
mechanics with no change to the oscillators, strike or calibration.
Use the same private inputs as the preceding study.

```sh
go test ./internal/study/struck -count=1 -run '^TestHarpBranch'
HARP_BRANCH=1 go test ./internal/study/struck -count=1 -timeout=15m -run '^TestLowHarpBranch(Modes|Sidebands)?$' -v
```

**Mechanical inventory.** Inspect every mode through the 6 kHz
strike cutoff. Neither assembly has a C♯4 mode near 4574 Hz. The
table gives the closest mode and the mode with largest vertical
tip coefficient above 3 kHz in each assembly. The last two columns
use the usual 48 elements. The product of mass-normalized vertical
shapes at hammer and tip measures the point-force coupling to tip
motion. The actual hammer has a finite contact patch.

| Assembly and mode | 48 elements, Hz | 96 elements, Hz | Tine strain energy | Contact × tip, kg⁻¹ |
|---|---:|---:|---:|---:|
| Original, nearest | 5100.48 | 5102.69 | 43.1% | 1055 |
| Original, strongest tip | 5163.62 | 5165.19 | 97.8% | 1474 |
| Retuned, nearest | 4232.68 | 4225.33 | 0.87% | 22.8 |
| Retuned, strongest tip | 5152.18 | 5153.88 | 99.3% | 3778 |

**Pickup check.** The [diagnostic](../../internal/study/struck/rhodes_harp_branch_test.go)
runs the coupled strike at four substeps. Reevaluate the pickup at
each midpoint with the selected mode's displacement and velocity
removed, keeping the hammer motion, feedback and all other coordinates
fixed. Pass the difference in induced voltage through the same linear
load and high-pass filter. The difference includes nonlinear
interactions. Contributions from different modes need not add.
Synthetic checks verify identical full render samples, a null result
for zero tip coupling and invariance to constant recording gain.

Measure the first and second upper sidebands at C+F and C+2F, using
each channel's H1–5 estimate of F in the first 120 ms. Use the same
−85 dB and 10 dB local prominence gates. Require both peaks within
12 Hz of prediction and their spacing within 8 Hz of F. For level
comparisons combine the two exact-frequency coefficients in quadrature,
including weak lines, relative to each complete strike's opening
200 ms RMS.

**Could another mode produce the same two lines?** For every mode
with nonzero vertical tip motion, test adjacent sideband orders
from −4 through +4 at nominal pitch. Select the closest pair by
frequency alone. Then measure the actual coupled output on ranks
36–41, where the ETI pair recurs on all six strikes. Offsets below
use simulated pitch. Levels are medians at the ETI target C = 4574 Hz
with each signal's own F. The difference column measures the change
when the selected mode is omitted from the pickup readout.

| Assembly | Elements | Mode Hz | Orders | Offset Hz | Full output dB | Difference dB |
|---|---:|---:|---|---:|---:|---:|
| Original | 48 | 5702.37 | −3, −2 | +18.4 to +18.9 | −96.4 | −99.0 |
| Original | 96 | 5694.75 | −3, −2 | +9.9 to +10.4 | −79.3 | −79.2 |
| Retuned | 48 | 5146.62 | −1, 0 | +17.7 to +17.9 | −85.8 | −98.2 |
| Retuned | 96 | 5148.35 | −1, 0 | +19.0 to +19.2 | −98.1 | −103.1 |

ETI measured −71.6 dB. No simulation resolved both peaks at the
target on any of the six strikes. The original upper bar mode on
the finer mesh contributed appreciable energy. Its level at the
target is sensitive to mesh resolution. There is also a phase and
amplitude check independent of that frequency error. The previous
18.5F-centered projection includes both 16.5F and 20.5F as candidate
sources. On four reserved ranks the original template explained
0.673 of the five-line energy with the lower source and 0.043 with
the higher one. The retuned template gave 0.701 and 0.051.

**Transfer to other keys.** Use the same 143 strikes on F3–D♯4,
ranks 30–42. Track the two C♯4 modes per assembly by maximum squared
dot product of the full unit stiffness vectors on identical meshes,
including both bending planes and bar twist. The minimum match
across the ten other keys was 0.945. This checks continuity in the
simulations only. Exclude windows where either pitch puts any part
of the ±12 Hz search inside the harmonic mask. The counts below
exclude C♯4. Rows reuse recordings and have different eligible sets.

| Tracked C♯4 mode | Eligible | ETI pairs | Simulated pairs | ETI pairs using C♯4 frequency ratios |
|---|---:|---:|---:|---:|
| Original, nearest | 78 | 0 | 78 | 0/71 |
| Original, strongest tip | 87 | 5 | 86 | 0/74 |
| Retuned, nearest | 61 | 0 | 22 | 0/93 |
| Retuned, strongest tip | 95 | 7 | 95 | 0/91 |

The last column asks whether a common frequency correction would
transfer. Search the recordings at 4574 Hz times the ratio of each
mode frequency to its C♯4 frequency. This changes only the search
location. The few matches at the unmodified frequencies were on
F3 and G♯3. On G♯3 the retuned strong mode predicted a median pair
level of −26.6 dB against −72.1 dB in ETI.

**Partial matches.** With the strongest retuned mode's frequency
ratios, C4 predicts 4350.6 Hz and D4 predicts 4820.5 Hz. C4 ranks
40–41 have peaks at 4347.1–4348.8 Hz. D4 ranks 37–40 have peaks at
4814.0–4816.9 Hz. Each has a companion two fundamentals **below**
the peak within 8 Hz, 6.8–11.1 dB stronger. None has a qualifying
companion one fundamental above. On C♯4 seven strikes have direct
peaks within 12 Hz of 4574 Hz, with both upper companions on just
two of those strikes. Six have the upper pair regardless of direct
detection. A peak at the predicted position may itself be a sideband.

**Decision.** Neither assembly accounts for the C♯4 family or
reproduces its upper pair across the register. A common shift of
the existing frequencies lacks support. The neighboring lower
companions leave the identity of the mechanical source open.
Keep the geometry, losses, pickup and player unchanged.

### Which line drives the lower companions?

Return to the [partial matches](#does-the-assembly-predict-the-4574-hz-carrier)
on C4 and D4. Use the same 143 ETI openings (F3–D♯4, ranks 30–42),
the existing coupled simulations and the same private inputs. The
[Go diagnostic](../../internal/study/struck/rhodes_harp_lower_test.go)
checks synthetic pairs under changes of gain and time origin, rejects
harmonics and incorrect spacing, and recovers known source positions.

```sh
go test ./internal/study/struck -count=1 -run '^TestHarpLower'
HARP_LOWER=1 go test ./internal/study/struck -count=1 -timeout=15m -run '^TestLowHarpLower(Peaks|Pickup)$' -v
```

**Phase.** Keep the previous target T from the frequency ratios of
the strongest retuned mode. Look for an upper peak U within 12 Hz of
T and a lower peak L within 8 Hz of U−2F. Independently search within
12 Hz of T−2F, including strikes without U. Use the original off-harmonic,
−85 dB and 10 dB prominence gates. For a pair, measure both complex
coefficients one F to either side of its midpoint. Subtract twice
the H1 phase from their phase difference. R is the length of the
mean unit vector across strikes. The last column omits the H1
correction.

| Key | Lower / 13 | Upper / 13 | Both | Mean phase | R | Raw R |
|---|---:|---:|---:|---:|---:|---:|
| C4 | 5 | 2 | 2 | −33.7° | 1.000 | 0.999 |
| C♯4 | 3 | 7 | 3 | −23.9° | 0.923 | 0.875 |
| D4 | 6 | 4 | 4 | −36.6° | 0.989 | 0.993 |

No other key gave a detection in these windows. The harmonic mask
limits coverage, especially for G3–A3. None of the nine pairs passed
both gates again at 120–240 ms, or at both ends of the opening with
80 ms windows. These are brief attack measurements. The strong raw
phase agreement limits what can be inferred about mixing from R alone.

**Local carrier test.** On all 14 strikes selected by L alone, use
nine frequencies from L−3F to L+5F. Compare seven possible carrier
positions from L−2F to L+4F with both [pickup templates](#which-line-is-the-mechanical-carrier).
Include the weak and missing lines. Select a position per key by
mean fraction of complex energy explained on nonreserved ranks.
Report this fraction on the two available reserved ranks per key.
The split is exploratory because these recordings were examined
in previous studies.

| Key | Selection ranks | Reserved ranks | Selected position | Original | Retuned |
|---|---|---|---|---:|---:|
| C4 | 39, 40, 42 | 38, 41 | L+F | 0.139 | 0.149 |
| C♯4 | 34 | 35, 38 | L+2F | 0.566 | 0.584 |
| D4 | 36, 37, 39, 40 | 38, 41 | L | 0.172 | 0.172 |

Fixing L at T−2F gives the same selections. Predicting each line
from the other eight increased total squared error relative to
predicting zero on all four reserved C4 and D4 strikes with either
template. Both improved on zero on C♯4 rank 35 and failed on rank 38.

There is also a check independent of the fitted pickup excursion.
A real slope has conjugate coefficients at opposite orders. After
removing the electrical response, a source at L would predict equal
magnitudes at L−2F and L+2F. On the six C4 and D4 pairs the lower
mirror was 15.2–18.6 dB stronger. A source at U would require a
mirror at U+2F matching L. That line was 12.9–38.1 dB weaker.
A source at their midpoint missed the level balance by 7.0–11.3 dB
and the original template missed the pair phase by 147–171°.

**Can a lower source predict the pair?** Extend the search on the
same frequency grid after seeing the local mismatch. On the two
C4 pairs, a peak near L−7F (1995–1996 Hz) was 20.5–21.9 dB stronger
than L. On the four D4 pairs a peak near L−8F (1880–1881 Hz) was
25.6–34.2 dB stronger. These are individual peaks within 8 Hz of the
grid in the existing 1.8–7 kHz detector. Their relative levels rule
out recording gain as an explanation for the differences within a
strike.

Use the same simulated pickup slope through order 15. Choose a
source between L−10F and L−5F on the selection ranks. Fit one complex
amplitude on each strike using only L−12F through L−4F, including
coefficients below the peak scanner's band. Predict L and L+2F
without using their amplitudes or phases. Fixing L at T−2F also
removes its measured frequency from the prediction.

| Key | Selected source | Reserved lower-band score, original | Reserved pair error, original | Retuned |
|---|---|---|---|---|
| C4 | L−6F | 0.039, 0.096 | 15.80, 7.89 | 22.85, 9.95 |
| C♯4 | L−10F | 0.053, 0.048 | 0.99, 0.97 | 0.98, 0.95 |
| D4 | L−7F | 0.080, 0.060 | 1.47, 1.10 | 1.27, 1.05 |

Values follow the same reserved rank order as above. Pair error is
squared complex prediction error divided by observed pair energy.
Predicting zero gives one. C♯4's near-unit errors accompanied a
22–35 dB underestimate of L. The C4 and D4 predictions remained
worse than zero on the fixed grid. The low scores also warn that
other energy may dominate the lower band.

As a control, assume the strong line near 1995 Hz on C4 or 1880 Hz
on D4 is itself the source. Use its complex coefficient alone at
L−7F or L−8F to set the amplitude. Both templates gave pair errors
above one on all 11 lower detections, also on the fixed grid.
This estimate divides by the modeled response at the source, so a
weak direct response can amplify errors considerably. It tests that
specific assignment. It cannot exclude a contribution from these
lines through other mechanisms.

**Decision.** The C4 and D4 peaks have repeatable relative phase,
but a single weak carrier through the existing pickup fails to
predict their other lines. The C♯4 assignment near 4574 Hz retains
some support on this smaller subset. The selection used just one
rank and the reserved results disagree. Leave the mechanical
frequencies and pickup unchanged.

### Does first-order pickup mixing miss the observed pairs?

The [lower companion test](#which-line-drives-the-lower-companions)
used the pickup slope along the fundamental to interpret a weak
mechanical oscillation. The coupled solver already evaluates the
full nonlinear field. The [Go measurement](../../internal/study/struck/rhodes_harp_mixing_test.go)
compares both descriptions on the same simulated motion for the
original and retuned assemblies. Reuse the private LOW_ROOT, LOW_ZIP
and decoder setup for the second command.

```sh
go test ./internal/study/struck -count=1 -run '^TestHarpMixing'
HARP_MIXING=1 go test ./internal/study/struck -count=1 -timeout=20m -run '^TestLowHarpMixing$' -v
```

**Isolate the pickup.** Let q be the fundamental displacement and r
the sum of the other vertical displacements. With flux linkage
λ(tip, fundamental), the first-order flux is
λ(q, q) + r ∂₁λ(q, q). Take its negative time derivative, including
the change of slope as q moves. This retains mixing between each
higher mode and the fundamental. Use the same midpoint velocities
and electrical load for four observations.

1. Read the fundamental alone.
2. Read the first-order expansion.
3. Add each higher mode's exact voltage increment over the fundamental
   separately. Subtracting observation 2 isolates each mode's own
   higher-order terms, summed as voltages.
4. Read the full solver output. Subtracting observation 3 isolates
   interactions involving at least two distinct higher modes.

Only the full solver drives the motion and feedback. The two
correction signals can interfere, so their powers need not add.
Synthetic tests check the derivative, a single higher displacement,
two-tone sum and difference products, gain invariance and identical
full output samples.

**Band measurement.** Use 143 strikes on F3–D♯4, ranks 30–42. Divide
each recording by its own first 200 ms RMS and all its simulated
observations by the full simulation's first 200 ms RMS. This removes
constant recording gain. Use 120 ms Hann windows with an 8192-point
FFT. For the off-harmonic result omit bins within 20.83 Hz of any
harmonic of either measured pitch. Error is the Euclidean distance
between the recorded and simulated magnitude spectra in 2–6 kHz.
Report medians of paired dB differences in the first 120 ms.

| Assembly and bins | Full level minus ETI | Full minus first, relative to full | Self relative to full | Cross relative to full | Error change, full vs first |
|---|---:|---:|---:|---:|---:|
| Original, all | +8.48 | −26.49 | −35.68 | −28.22 | −0.053 |
| Retuned, all | +10.71 | −31.37 | −44.69 | −31.48 | −0.026 |
| Original, off harmonic | +16.85 | −25.12 | −53.41 | −25.12 | −0.057 |
| Retuned, off harmonic | +16.90 | −29.21 | −53.60 | −29.19 | −0.023 |

Negative error changes favor the full field. The full-band changes
on the 44 reserved strikes were −0.075 and −0.042 dB. On ranks
38–42 they were −0.183 and −0.080 dB. At 120–240 ms across all ranks
they were −0.005 and +0.003 dB. Doubling the substeps from four to
eight on every rank-41 strike changed the opening full-band
correction ratio by at most 0.05 dB and the error change by less
than 0.001 dB.

**Individual peaks.** Repeat the earlier lower and upper pair
detectors with each signal's own pitch. Across all 143 strikes,
the first-order, separate and full observations gave identical
pair decisions within each assembly. Neither reproduced any of the
nine recorded lower pairs or six C♯4 upper pairs on the corresponding
strikes. The original assembly produced 12 lower and seven upper
detections on F3 alone. The retuned assembly produced none.

Measure combined pair level even below threshold using the previous
Blackman window, at the two measured lower-pair frequencies or at
4574 Hz plus one and two recorded fundamentals for the upper pair.
The median full output fell 17.2 and 17.4 dB below ETI on the lower
pairs, and 24.5 and 16.2 dB below ETI on the upper pairs. Individual
lines can be sensitive to mixing. On retuned D4 rank 37 the full
field raised the lower pair by 18.2 dB and still fell 17.4 dB short.
On retuned C♯4 rank 35 the full lower pair was 14.8 dB too strong.
Combined level alone cannot establish that both peaks are present.

**Weak probe on the complete motion.** Repeat the nine-line test
with the previously selected carrier positions and the same output
phase convention. Evaluate the slope along the full trajectory
instead of the fundamental alone. This still tests an infinitesimal
additional displacement. The table gives mean explained fractions
on the two reserved ranks per key.

| Key | Original, fundamental → full motion | Retuned, fundamental → full motion |
|---|---:|---:|
| C4 | 0.139 → 0.146 | 0.149 → 0.151 |
| C♯4 | 0.566 → 0.589 | 0.584 → 0.593 |
| D4 | 0.172 → 0.171 | 0.172 → 0.171 |

Predicting each omitted line from the other eight still beat zero
only on C♯4 rank 35. The split remains exploratory.

**Decision.** Keep the exact pickup in the solver. First order is
useful for screening these families, with limited accuracy for weak
individual lines. Within this field and these motions, higher-order
mixing cannot explain the excess broad-band energy alongside missing
pairs. ETI measures output voltage, so the test cannot establish
whether the assumed field or the mechanical trajectories are correct.
