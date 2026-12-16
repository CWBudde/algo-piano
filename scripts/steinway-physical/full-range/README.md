# Full 88-key physical fits

Ten native banks cover A0–C8 (MIDI 21–108). Each key has three
excitation layers, at velocities 32, 80 and 127. For Steinway B and Yamaha C5, the measured coefficients
for C3–B5 are the exact middle octaves from the [web instruments](../../../web/README.md).
The other 52 keys extend the native range. Compact uses separate banks.

| Piano | Waveguides | 144 damped modes |
| --- | --- | --- |
| Steinway B | [DWG](banks/dwg.json.gz) | [Modal](banks/modal.json.gz) |
| Headroom Piano (Yamaha C3) | [DWG](banks/dwg-yamaha-c3.json.gz) | [Modal](banks/modal-yamaha-c3.json.gz) |
| Yamaha C5 | [DWG](banks/dwg-salamander.json.gz) | [Modal](banks/modal-salamander.json.gz) |
| Kawai Grand | [DWG](banks/dwg-kawai-grand.json.gz) | [Modal](banks/modal-kawai-grand.json.gz) |
| Meta Upright | [DWG](banks/dwg-meta-upright.json.gz) | [Modal](banks/modal-meta-upright.json.gz) |

Each file is a gzip-compressed JSON object keyed by MIDI number using
the [physicalfit.Note](../../../internal/physicalfit/bank.go) fields.
It contains coefficients only. Native builds embed all ten files.
Web builds embed the original smaller Steinway B and Yamaha C5 banks and
use C3–B5 from the full Yamaha C3, Kawai and Meta banks.

## Current calibration

The [approved Yamaha C3 DWG joint fit](../decay-study/results/README.md)
is shared by native and web playback. It updates MIDI 60–83 while preserving
the other 64 keys. The [F4 and E5 follow-up](../decay-study/results/focus.md)
uses experimental overlays only.

The [extended Kawai Grand DWG fit](../../kawai-dwg/README.md) uses 48
spatial excitation orders on 16 bass keys and 24 on the other 11.
The other four DWG banks use 24 throughout A0–B2. All five use up to
12 above B2. Modal retains 144 modes by default.

Meta Upright uses the [measured level curves](../globalfit/README.md)
with 75% of each key's local deviation in both physical engines. Its
first 200 ms levels differ between keys. The new tables use the existing
`Adjust` and `Adjust44` fields and replace the experimental `StudyGain`
multiplier. DWG phase rotations were refreshed on Meta. Other sounds
keep the common 0.26, 0.55 and 1 level anchors. Only Meta had a full
88-pitch set with preserved relative levels and a validated held-out
velocity test. The browser uses C3–B5, so it gets the Meta level change.
The extra bass orders apply to native playback below its range.

### Bass measurements before the extended Kawai fit

Means over 27 keys and three training strikes per piano. Spectrum and
attack are relative linear magnitude distances below 12 kHz over two
seconds and the first two 4096-sample frames respectively. Late error
measures absolute level mismatch at 1–2 seconds relative to the first
200 ms. Each cell compares 12 → 24 orders. Lower is better.

| Piano | Spectrum | Attack | Late error (dB) |
|---|---:|---:|---:|
| Steinway B | 0.3440 → 0.2371 | 0.3924 → 0.3023 | 0.2543 → 0.2775 |
| Yamaha C5 | 0.2326 → 0.1681 | 0.2835 → 0.2328 | 0.1845 → 0.2027 |
| Yamaha C3 | 0.2629 → 0.1984 | 0.3430 → 0.2856 | 0.2209 → 0.2896 |
| Kawai Grand | 0.2541 → 0.1761 | 0.3188 → 0.2531 | 0.1752 → 0.1819 |
| Meta Upright | 0.2770 → 0.1758 | 0.3844 → 0.2958 | 0.1404 → 0.2259 |

[Per-key measurements](bass24.csv) show lower composite and spectrum
errors on all 135 keys and lower attack errors on 133. Late error rose
slightly on average. For the 75 held-out Meta strikes at assumed velocity
56, mean one-second spectral error fell from 0.25094 to 0.22105 in DWG
and stayed near 0.10276 in Modal. Both engines reduced median absolute
level error from 6.15 to 1.48 dB, with 70 of 75 keys improving.
The largest remaining error was 8.62 dB on B4.

The two-rate check replayed 72,136 strikes from packed files, covering
every changed key and velocity 1–127 at 44.1 and 48 kHz. All adjacent
levels increased, by as little as 0.00059 dB. The largest error against
the new curves was below 0.00044 dB. Four-note repeats with and without
sustain also passed with all 88 keys loaded.

### Rebuild this revision

Use [adopt.sh](../globalfit/adopt.sh) from the repository root with Go,
Bash and FFmpeg. Set `META`
to the original Meta WAV directory and `TAKES` to a directory with five
subdirectories or symlinks named `steinway`, `salamander`, `kawai-grand`,
`meta-upright` and `yamaha-c3`. Each needs the original prepared mono
48 kHz PCM16 bass strikes `I21-0.wav` through `I47-2.wav`. The script
combines the current fitter with archived 12-order banks from `7075db1`
in scratch. It recalibrates both rates and saves six files and a CSV
in the printed directory without installing them. For the current Kawai
DWG bank, use the [selected coefficients](../../kawai-dwg/results/dwg-kawai-grand.json.gz)
instead of the 24-order output. For Yamaha C3 DWG, use the
[approved joint bank](../decay-study/results/dwg-yamaha-c3.json.gz).

The sections below document the original 12-order measurements.

## Headroom Piano (Yamaha C3)

The native C3 fits derive from [Headroom Piano](https://github.com/sfzinstruments/BengtNilsson.HeadroomPiano/tree/2a7df3f7252227a3484202c1d61bc1bfe352a971)
by Bengt Nilsson, SFZ mapping by kinwie, under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
We downmixed the CLOSE recordings at levels 1, 3 and 5 to 48 kHz mono,
high-pass filtered and trimmed them, then fitted both models to all 88 keys.
The 30 recorded pitches span MIDI 21–108 in minor thirds. Intervening keys
use a one-semitone shift from the nearest recording. Mean spectral errors
were 0.0412 for Modal and 0.1960 for DWG. Mean 1–2 s level errors were
0.0722 and 0.2131 dB respectively.

## Kawai Grand and Meta Upright

These CC0 instruments were fitted across all 88 keys, including the middle
octaves. Both used the same solvers and selection criteria described below.
The input was downmixed to 48 kHz mono with the octave-dependent high-pass
filter used for Steinway.

* [Versilian Community Sample Library](https://github.com/sgossner/VCSL/tree/c1ea7bcc3c7309650ab0da9d15c9cd1fbc4a4c7e/Chordophones/Zithers/Grand%20Piano%2C%20Kawai)
  player sustains use layers 1, 3 and 4, with layer 2 replacing 1 for MIDI
  21–22. C3 maps to MIDI 60. The fourth partial of the A#-1 recordings
  was near MIDI 45, so they map to A0. Missing keys use the nearest
  recording in each layer, transposed by resampling.
* [Meta Piano v1.0.0](https://github.com/facebookincubator/Meta-open-sound/releases/tag/meta-piano-v1.0.0)
  uses layers 1, 3 and 4 on every key, substituting 2 for 1 from C7 upward
  due to background energy in the quietest takes.

| Piano | Model | Mean spectral error | Mean 1–2 s level error (dB) |
| --- | --- | ---: | ---: |
| Kawai Grand | Modal | 0.0603 | 1.0565 |
| Kawai Grand | DWG | 0.2276 | 0.4866 |
| Meta Upright | Modal | 0.0767 | 0.2797 |
| Meta Upright | DWG | 0.2391 | 0.2174 |

The remaining sections and reproduction scripts cover the original
Steinway B and Yamaha C5 study.

## Results

The table covers the 52 newly fitted keys. Spectral error is the mean
relative distance of linear FFT magnitudes below 12 kHz over two seconds
using 4096-sample Hann frames. The first run uses m36 or d1. The last
column measures absolute 1–2 s level error relative to the first 200 ms
of the selected strikes. Lower is better for both metrics.

| Piano | Model | Range | First spectral error | Selected spectral error | Selected level error (dB) |
| --- | --- | --- | ---: | ---: | ---: |
| Steinway B | Modal | A0–B2 | 0.0486 | 0.0478 | 0.008 |
| Steinway B | Modal | C6–C8 | 0.1483 | 0.1412 | 1.268 |
| Steinway B | DWG | A0–B2 | 0.3608 | 0.3440 | 0.254 |
| Steinway B | DWG | C6–C8 | 0.4661 | 0.3404 | 1.034 |
| Yamaha C5 | Modal | A0–B2 | 0.0425 | 0.0423 | 0.004 |
| Yamaha C5 | Modal | C6–C8 | 0.3797 | 0.3173 | 0.282 |
| Yamaha C5 | DWG | A0–B2 | 0.2397 | 0.2326 | 0.184 |
| Yamaha C5 | DWG | C6–C8 | 0.5339 | 0.5418 | 1.656 |

Modal matched the recordings more closely on average in each register.
DWG struggled most with the high Yamaha notes, especially B7 and C8.
For Yamaha DWG treble, spectral error rose slightly while average attack
error fell from 0.491 to 0.461 and level error fell from 17.45 to 1.66 dB.
Steinway Modal treble attack error increased from 0.099 to 0.122 as level
error fell from 10.26 to 1.27 dB. The highest keys decay rapidly, leaving
low-frequency energy in the reference that a short waveguide cannot
reproduce well. A small level error alone can hide a different timbre.

[Per-key measurements](selection.csv) include every evaluated pass.
I denotes Steinway and S denotes Yamaha. The selected row has a 1
in the selected column. Attack uses the first two long FFT frames.
The final Modal polish won on all 104 new piano/key pairs.

Across the fitting runs, 288,544 isolated renders checked the velocity
curves. The smallest adjacent level increase was 0.074 dB. With all
88 keys loaded, 2,112 two-second renders covered both instruments,
both models, both sample rates and three anchor velocities. The worst
attack level deviation was 0.0077 dB or less, and the maximum absolute
sample was 0.818 or less. All original middle-key coefficients matched
the web banks. Verification was numerical. No listening test was performed.

## Recording preparation

* Steinway B uses the [University of Iowa MIS](https://theremin.music.uiowa.edu/MISpiano.html)
  recordings by Lawrence Fritts at pp, mf and ff. We measured the mf files
  labeled G7 through C8 at approximately one semitone below their labels
  relative to the softer and louder layers. Their strongest peaks over
  the first 200 ms were roughly 39–75 cents below equal temperament
  while the other layers were about 24–51 cents above it. They map to
  G♭7 through B7. The mf C8 layer transposes the resulting B7 up one
  semitone. Missing pp A0 uses B♭0 and missing mf A0 and B♭0 use B0.
  The three lowest ff attacks begin around four seconds into their files.
  The onset search extends to six seconds there. A double high-pass filter
  follows the octave, with a maximum cutoff of 155 Hz.
* Yamaha C5 uses Alexander Holm’s [Salamander Grand Piano](https://sfzinstruments.github.io/pianos/salamander/)
  under [CC BY 3.0](https://creativecommons.org/licenses/by/3.0/),
  [revision 3382bf9](https://github.com/sfzinstruments/SalamanderGrandPiano/tree/3382bf9496bba2486f5ab0de55a264d1dfc38404).
  We use v4, v10 and v15 every minor third. Intervening keys use the
  nearest recording shifted one semitone. The source tuning, including
  the considerable stretch on the last two keys, is retained.
* Both sets were downmixed to 48 kHz mono. The trim starts 8 ms before
  the first three consecutive 2 ms frames above 23% of maximum frame RMS.
  Transposition changes playback rate before resampling. The analysis
  windows are two seconds for DWG and 3.5 seconds for Modal. Short takes
  are padded with silence. These are training measurements on the
  processed recordings, including transposed targets.

## Fit and selection

The [middle-register study](../README.md) defines the solvers and metrics.
The bass fundamental search now includes A0. The waveguide fitter estimates
pitch and inharmonicity from all three strikes using a stretched harmonic
comb. Spatial projection skips frequencies above 19.404 kHz and uses at
most floor((kernel length − 1) / 2) harmonic pairs plus DC. Without that
limit the highest keys have too few delay samples to solve the projection.

* DWG runs d1–d4 each refine the previous pitch and losses with 38
  CMA-ES generations. The joint pass j1 starts from d4, widens the
  search, adds nine per-string strike gains and spends up to 120 generations.
  The gains are folded into the spatial forces. The real-time model
  still has three dispersive loops and at most 12 spatial orders.
  The force pass recomputes the spatial basis on the chosen loops.
  It keeps the best full render for each strike across two phase
  initializations and 144 alternating projections. The final attack
  pass on C6–C8 also fits the common tuning and relative strike phases.
  It increases the weight of the first five long analysis frames and
  runs up to 165 generations. Interpolation rotations and gain tables
  are recalculated after the fit. The resonance pass starts up to two
  of the three waveguides at measured onset resonances within 2.4% of
  the pitch, then repeats the spatial and attack optimization. Only the
  starting estimates come from the Modal fit. Playback still uses DWG.
* Modal runs m36 and m240 use 36 and 240 coordinate sweeps. On C6–C8
  the t144 pass searches down to 20 Hz and reduces high-frequency
  preference. It can capture lower resonances underneath rapidly decaying
  high strings. The b144 pass changes the residual weighting according to
  a smoothed three-layer amplitude envelope, capped at 20 dB gain.
  Both use 144 sweeps at the same 144 modes per key. A final polish
  groups modes by decay rate and frequency relative to pitch. It fits
  the layer gains by coordinate descent, preserving phase, decay and
  frequency, then realigns the layers and checks the result in the engine.
* Each run renders all 127 nonzero velocities at 44.1 and 48 kHz.
  Selection requires strictly rising first-200-ms RMS at both rates and
  anchor levels within 0.25 dB at 48 kHz. A key keeps all three layers
  from one run. [The selection](../../../internal/study/physical/pack.go) scores compressed and
  linear spectral distance, attack distance and level errors. The 1–2 s
  error is capped at 15 dB **only for selection** to limit the influence
  of the background after a high note has faded.

## Verify the prepared files

From the repository root with the module’s Go toolchain,
build the isolated reader and run it from this directory. The checker
loads all 88 keys at once and prints piano, model, sample rate, note,
velocity, attack level error in dB and peak over two seconds.

```sh
S="$PWD/scripts/steinway-physical"
check=$(mktemp -d "$HOME/.cache/piano-check.XXXXXXXX")
go run ./cmd/studies physical check-tool "$check"
(cd "$S/full-range" && "$check/check88" > "$check/results.txt")
```

## Reproduce the fits

Build the isolated fitters from the repository root. The patches target
the pre-integration study snapshot. Keep each build separate.
The fits ran on an 80-logical-CPU Linux machine.
Only the binaries, input manifests, middle banks and study scripts are
needed there.

```sh
set -eu
S="$PWD/scripts/steinway-physical"
work=$(mktemp -d "$HOME/.cache/piano88.XXXXXXXX")
mkdir -p "$work/source" "$work/internal/physicalfit"
git archive e3c02ff | tar -xf - -C "$work/source"
cp internal/physicalfit/*.json.gz "$work/internal/physicalfit/"
. scripts/studies.sh "$work"
"$STUDIES" physical check-tool "$work/verify"
cd "$work/source"
"$STUDIES" physical patch dwg
"$STUDIES" physical patch modal
D="$work" bash "$S/build.sh"
"$STUDIES" physical patch refine
D="$work/extended" bash "$S/build.sh"
"$STUDIES" physical patch balance
D="$work/balanced" bash "$S/build.sh"
"$STUDIES" physical patch force
D="$work/force" bash "$S/build.sh"
"$STUDIES" physical patch polish
D="$work/polish" bash "$S/build.sh"
"$STUDIES" physical patch attack
D="$work/attack" bash "$S/build.sh"
```

Use FFmpeg, curl and Bash on a little-endian machine.
The input step checks Salamander blob hashes. It downloads only the
opening portion of each Iowa file and closes the partial AIFF at a
complete stereo frame before decoding.

```sh
cd "$work"
curl -fsSL https://theremin.music.uiowa.edu/MISpiano.html -o index
curl -fsSL 'https://api.github.com/repos/sfzinstruments/SalamanderGrandPiano/git/trees/3382bf9496bba2486f5ab0de55a264d1dfc38404?recursive=1' -o tree
for bank in I S; do
    bash "$S/full_run.sh" "$bank" prepare
    bash "$S/full_run.sh" "$bank" modal 36 240
    bash "$S/full_run.sh" "$bank" treble 144
    bash "$S/full_run.sh" "$bank" balance 144
    bash "$S/full_run.sh" "$bank" polish
    bash "$S/full_run.sh" "$bank" dwg 1 2 3 4
    bash "$S/full_run.sh" "$bank" joint 1
    bash "$S/full_run.sh" "$bank" force
    bash "$S/full_run.sh" "$bank" attack
    bash "$S/full_run.sh" "$bank" resonance
done
"$STUDIES" physical pack
./verify/check88 > results.txt
```
