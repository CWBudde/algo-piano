# Steinway B physical-model experiment

The [full-range study](full-range/) contains the prepared A0–C8 banks
for both Steinway B and Yamaha C5. The original C3–B5 study follows.

This is an offline study against the piano engine at df545a7. Go overlays
apply the DSP changes in temporary builds. The native and web presets,
public APIs, spectral gates and compact synth stay unchanged. These fitters
assume known inputs, fixed controls, and MIDI 48–83. They allocate at note-on.
They have not been profiled for browser use.

The listening comparison uses the 38-second three-octave Prelude in C♯ minor,
474 MIDI events, 48 kHz, left channel before web effects and limiter, 128 frames
per block. A is the previous physical study and B is this revision. C is the
refined Steinway B synth. The fixed gains measure −22.3 LUFS with true peaks
at or below −1.6 dBTP. The time grid in midi.json comes from the two MIDI
parts in web/. See web/README.md for the arrangement and sample provenance.

## What changed

* Modal's previous web preset applies a C4 loss factor per sample that
  would make sense per round trip. Its stiffness also shifts that key
  roughly a semitone. [Modal notes](modal/README.md) cover the audit and
  the 96-pole comparison. The selected accuracy run uses 144 measured
  damped modes per key with shared frequencies and losses across strikes,
  and complex excitation per layer. Its nominal hammer response is
  compensated. Poles may represent string, board or recording resonances.
  This is a more flexible measured model than an ideal stiff string.
* DWG's native dispersion sign bends the upper partials down. The previous
  experiment removed dispersion and evaluated the output at exact harmonics.
  [Waveguide notes](AUDIT.md) explain the phase solver, delayed feedback
  instability and corrected strike projection. The new study models three
  strings per key. A joint CMA-ES search fits frequency, stiffness, loss
  and treble damping per string to demodulated recordings. For each velocity
  we render 72 basis responses through the real loop, two quadratures for
  each of 12 spatial orders on each string. Alternating phase projection
  and regularized least squares fit the short spatial force distribution.
  The final CMA-ES pass adjusts loop loss, low-pass damping and pitch against
  full renders. Level correction uses one scalar per key, velocity and rate.
  It is calibrated for 44.1 and 48 kHz. Neither engine stores PCM or a
  time-varying amplitude track.
* Sustained or coupled keys skipped the radiation rise on 181 of 209
  strikes in the previous demo. During a fresh rise, a temporary copy
  advances the preceding vibration so its tail remains continuous.
  The extra state lasts 21 ms for DWG and 16 ms for Modal. Impacts within
  one rise still share it. A guard also handles a noise event outlasting
  its prepared pulse. At both sample rates the sum of an isolated old
  tail and new attack agreed with a retrigger to within 0.000004 peak
  in the tested cases with inter-key coupling off.

## Results

All 108 strikes use the same trimmed, high-passed University of Iowa MIS
Steinway B recordings by Lawrence Fritts as the refined web voice. The
first 200 ms are level matched per strike. The spectral column is the
mean relative L2 distance of linear FFT magnitudes below 12 kHz in
4096-sample Hann frames, 50% overlap over two seconds. Each frame has a
0.003 floor on reference spectral energy. This comparison uses identical
frequency bins for every engine. Lower is better. The two dB columns give
mean absolute level error relative to the first 200 ms. The previous
physical study is the baseline. These figures do not use the C4 gate.

| Model or stage | Spectral error | 1–2 s (dB) | 3.5–5 s (dB) |
| --- | ---: | ---: | ---: |
| Previous DWG | 0.681 | 1.379 | 16.61 |
| Corrected stretch seed | 0.637 | 1.362 | — |
| Direct two-seed CMA-ES | 0.316 | 0.952 | — |
| Separate strike per string | 0.331 | 1.189 | — |
| Fitted loops and strike | 0.240 | 1.237 | — |
| Phase alignment and attack weighting | 0.245 | 1.396 | 7.01 |
| Stronger quiet-frame weighting | 0.247 | 1.717 | — |
| **Final DWG** | **0.201** | **0.426** | **7.14** |
| Previous Modal | 0.658 | 1.587 | 11.87 |
| Modal 48 modes, 30 passes | 0.070 | 0.078 | — |
| Modal 96 modes, 24 passes | 0.042 | 0.036 | 2.48 |
| **Modal 144 modes, 36 passes** | **0.034** | **0.030** | **2.48** |
| Refined compact Steinway B | 0.043 | 0.043 | — |

The final DWG uses the phase-aligned bank as its starting point. The
direct search evaluated 99,432 candidates across two seeds and 36 keys.
The independent loop search produced a better starting point. Stronger
weighting of quiet frames hurt both primary metrics and was discarded.
The final polish improved 1–2 s levels and slightly worsened late levels.
DWG still loses about 6.34 dB too much on average in the late segment.
All 108 strikes improved on the long-frame spectral metric in each engine
relative to its previous fit. The 144-mode waveform residual averaged
−29.46 dB over two seconds. Both selected banks passed 9,144 isolated
velocity renders each with strictly increasing attack RMS.

The late window is a time extrapolation on the same takes. DWG optimized
the first two seconds and Modal the first 3.5. DWG also uses preexisting
frequency estimates from the refined analysis. This is not a blind test
on new recordings. Mode counts and pass budgets varied together.
Spectral scores do not settle the listening preference. In particular,
DWG's first two 512-point frames still have 0.654 mean linear magnitude
error, compared with 0.188 for the 144-mode bank.

## Replay

Use the study snapshot at commit `e3c02ff` for replay. Its overlays target
the engine before the fitted voices were integrated into the web demo.
Extract the snapshot into a separate directory so the current checkout
stays untouched.

```sh
export S="$PWD/scripts/steinway-physical"
snapshot="$(mktemp -d "$HOME/.cache/steinway-source.XXXXXXXX")"
git archive e3c02ff | tar -x -C "$snapshot"
cd "$snapshot"
```

Run from that source root with the module's Go toolchain.
Use a fresh directory under the home cache. The staging script expects
the web study's mono PCM16 48 kHz WAVs with 44-byte headers under
~/.cache/pianojudge, with octave/ for the low 12 keys, and corresponding
refine/polish/I*.voice.json files. Only frequencies are read from those
JSON files. The raw recordings stay outside the repository. The fitting
runs used an 80-logical-CPU Linux host via an existing SSH hop. All
temporary remote files were removed after copying results back.

```sh
export D="$(mktemp -d "$HOME/.cache/steinway-study.XXXXXXXX")"
. "$S/../studies.sh" "$D"
bash "$S/build.sh"
"$STUDIES" physical steinway-input "$D"
ln -s ../src "$D/modal/src"

"$D/seed/study" seed
"$D/study" loops
"$D/study" spatial loops dwg
"$D/study" loss
"$D/study" eval dwg final > "$D/final.csv"
"$D/study" tail dwg final > "$D/final-tail.csv"
"$D/study" sweep > "$D/sweep.log"
NEWONLY=1 "$D/study" demo
"$D/study" eval compact > "$D/compact.csv"

(
  export D="$D/modal"
  PASSES=36 POLES=144 "$D/study" fit > "$D/poles.log"
  "$D/study" align > "$D/align.log"
  export ALIGNED=1
  "$D/study" render
  "$D/study" demo
  "$D/study" sweep > "$D/sweep.log"
)
"$D/study" eval raw modal/eval > "$D/modal144.csv"
"$D/modal/study" tail modal modal/aligned > "$D/modal-tail.csv"
"$STUDIES" physical test "$D"
"$STUDIES" physical verify-modal "$D/modal"
```

The two engine builds must use separate overlays. The seed build keeps
the initial harmonic force kernel and bridge convention only for deriving
starting weights. Demo playback reads final.json for DWG and aligned.json
with ALIGNED=1 for Modal. The model evaluation files are whitespace
separated, one row per key and velocity layer in arbitrary order.
Columns 1–2 identify key and layer. Each window size (512 then 4096)
contributes compressed magnitude, linear magnitude and absolute dB
error for all frames, then the same three for the first two frames.
Columns 15–16 give 1–2 s absolute level error and signed attack error.
The tail files give key, layer, reference dB, render dB and signed error.
Independent runs can vary slightly with CPU floating-point behavior.

## Yamaha C5 web banks

The same DWG and 144-mode Modal solvers use Alexander Holm’s
[Salamander Grand Piano](https://sfzinstruments.github.io/pianos/salamander/)
([CC BY 3.0](https://creativecommons.org/licenses/by/3.0/)). See the
[web study](../../web/README.md#compact) for the source revision, trimming
and refinement. The inputs are 39 recordings and their measured partial
frequencies, covering MIDI 48, 51, …, 84 at v4, v10 and v15. For each
of the 36 playable keys the nearest recording is at most one semitone
away. FFmpeg shifts the entire signal by changing playback rate and
resampling back to 48 kHz. The staged names start with I because the
original binaries use fixed filenames. Use a fresh D for Yamaha.

For replay, build the three binaries from the e3c02ff snapshot as above.
Use the yamaha-input step in place of steinway-input, then run seed, loops and
spatial as above. These preparation steps were done locally. The remaining
fits and velocity sweeps ran on the 80-CPU server. Run the following in
the study directory with D set to its absolute path and the two binaries
at study and modal/study.

```sh
set -eu
cd "$D"
export GOMAXPROCS=36
for passes in 36 240; do
    run="$D/m$passes"
    mkdir "$run"
    ln -s ../src "$run/src"
    D="$run" PASSES=$passes POLES=144 ./modal/study fit > "$run/poles.log"
    D="$run" ./modal/study align > "$run/align.log"
    D="$run" ALIGNED=1 ./modal/study render
    ./study eval raw "m$passes/eval" > "$run/metrics.csv"
    D="$run" ALIGNED=1 ./modal/study sweep > "$run/sweep.log"
done

previous="$D/dwg.json"
for round in 1 2 3 4; do
    run="$D/d$round"
    mkdir "$run"
    ln -s ../src "$run/src"
    cp "$previous" "$run/dwg.json"
    D="$run" ./study loss > "$run/loss.log"
    D="$run" ./study eval dwg final > "$run/metrics.csv"
    D="$run" ./study sweep > "$run/sweep.log"
    previous="$run/final.json"
done
```

Omit the five-second tail analysis because the C6 source lasts four
seconds. From the current checkout with D pointing to the parent study
directory, run `go run ./cmd/studies physical pack-yamaha "$D"`.
It selects a complete key including all three layers, requiring strictly
increasing attack RMS at 44.1 and 48 kHz. It minimizes the DWG loss
objective on all 4096-sample evaluation frames, averaged over the three
strikes. The terms are compressed spectral error, 0.7 times linear
spectral error, 0.02 times frame level error and 0.045 times 1–2 s
level error. These are training measurements on the same recordings.
The Steinway coefficients stay unchanged.

| Yamaha fit | Combined score | Spectral error | 1–2 s error (dB) |
| --- | ---: | ---: | ---: |
| DWG first round | 0.38377 | 0.17023 | 0.483 |
| DWG fourth round | 0.37786 | 0.16810 | 0.441 |
| DWG selected | 0.37783 | 0.16809 | 0.441 |
| Modal 36 passes | 0.28852 | 0.10882 | 0.535 |
| Modal 240 passes | 0.28843 | 0.10862 | 0.539 |
| Modal selected | 0.28811 | 0.10868 | 0.531 |

The four DWG rounds contributed 6, 6, 13 and 11 keys. Modal retained
12 keys from 36 passes and 24 from 240. All runs passed the velocity
checks. Gains from longer fitting were small, especially for Modal.
Soft strikes on MIDI 80–83 still had large spectral errors in both
models. The extended runs kept the same runtime model sizes.
