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
