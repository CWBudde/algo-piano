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
