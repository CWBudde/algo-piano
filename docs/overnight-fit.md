# C4 fitting study, December 13–14, 2026

All scores use legacy-v1. Lower is better. The two 4.9 targets are distance
below 0.25 and raw spectral RMSE below 10 dB. The existing five C4 limits
remain independent acceptance tests. No production preset, IR, default
parameter or threshold changes in this study.

## Findings

**Keep 4.9 open.** The best native experimental waveguide reached
0.31572 and 17.80 dB. Simulating the original recording bandwidth
improved the best score to 0.26394 and 12.72 dB. The strongest existing
production-compatible fit remains seed 77 from the previous study at
0.41310 and 21.54 dB. No new waveguide crossed either target.

For inexpensive reference reconstruction, use the compact voice.
It gave 0.11099 and 9.83 dB at around 15 ms per complete strike.
The dense reference reached 0.09981 and 8.76 dB in 34 ms. Both
encode the particular C4 take. The compact model uses about 1.5%
of the dense numeric payload. The multi-note waveguide performed
best among the tested waveguides on average held-out distance,
with problematic bass timing. No candidate is ready for production.

| Local WAV under out/night13     | Purpose                             |
| ------------------------------- | ----------------------------------- |
| compact.wav                     | 12 harmonics and 512 control points |
| accurate.wav                    | Dense C4 reference                  |
| revised/tuned-p32-1.wav         | 32 damped oscillators               |
| dwg-77-.04-2.wav                | Stricter production-model search    |
| band-77-false-.045-3-1.2-19.wav | Best native waveguide distance      |
| combined-fit-true-1-2.4-19.wav  | Best captured waveguide distance    |
| joint-82-false-.14-2-.1-19.wav  | Joint training winner               |

## Experimental design

The [earlier optimizer comparison](optimizer-audit.md) selected separable
CMA-ES for local fitting across five seeds. The follow-up used one worker
per process and GOMAXPROCS=1 with the Go assembly build on a Xeon Gold
5520+ server. Search radii below are fractions of the normalized bounds.
The original C4 comes from reference/c4.wav at 44.1 kHz. All metrics are
computed at 48 kHz. WAVs use a peak of 0.9 for listening. The objective
normalizes level, so the tests give no evidence of calibrated loudness.

### Production renderer

Two warm starts from out/finetune, cma-sep-77 and cma-sep-82, had
scores 0.413098 and 0.413982 respectively. The former had 7.45 ms rise
error, the latter time RMSE 0.10249993 against a 0.1025 ceiling.
We crossed each start with initial sigma 0.002, 0.01 and 0.04 and seeds
2, 5, 11, 23, 37 and 53. Each run allowed 3,000 evaluations plus up to
650 coordinate trials. Constraints included the five existing limits,
time RMSE at most 0.1014 and rise error at most 4 ms. This asks for
better timing and some headroom on replay. The stronger constraints
exclude both initial points. The existing IRs stayed fixed.

### Waveguide radiation and decay

The offline-only `studies c4 radiation` step changes the struck unison's
tuning, damper loss per second, diffuse level, diffuse corner and decay,
upper-mode level and release rate. It varies five existing settings
(damping, detune, crossfeed, bridge coupling and contact) and adds two
one-pole crossovers at 400 and 2500 Hz. The middle and high gains follow
separate exponential curves that freeze at key release. This is a
single-strike study. Applying the same time-varying EQ to the summed
output of overlapping notes would change the sound of previous notes.

The first 32 searches crossed both warm-start presets, native and
44.1 kHz capture simulation, sigma 0.045 and 0.14, and seeds 1–4.
Each used a common initial point for the 16 study controls and up to
300 generations. Loss was score plus 0.002 per millisecond of rise
error plus proportional overshoot for each violated limit. Capture
round-trips the render through 44.1 kHz with the same resampler.
It tests the contribution of the recording chain. The licensed 48 kHz
holdouts use native output.

The pilot checked the stop threshold on mono. On start 82 that extended
the render by 384 frames and moved the score from 0.413982 to 0.418476.
The corrected command checks interleaved stereo before downmixing and
reproduces 172,288 frames and 0.41398249 on that start. It uses 128-frame
blocks, a relative −90 dB cutoff for six blocks and a release at the
first block boundary at or after 3.5 s. All comparisons use corrected
replays. Pilot outputs are retained locally to audit selection.

### Modal reference

The offline `pianolab fit compact` command finds one dominant peak per harmonic
interval on a 32,768-point FFT grid. Hann-windowed quadrature projection
extracts a slowly varying complex amplitude for each peak. Independently,
a 2,048-sample Hann analysis estimates diffuse power from the lower
quartile of each band assuming Rayleigh magnitudes. Overlapping inverse
FFTs synthesize independent Gaussian coefficients with a sine window.
This estimates a background from the whole signal. Tonal energy can leak
into that estimate. No original noise phases are saved.

Three representations share this analysis.

- Dense controls interpolate complex amplitudes on a uniform grid.
  The 784 cases crossed 4–48 harmonics, hops of 128–4096 samples,
  zero or 8–128 noise bands and gains 0.45, 0.7 and 1. Zero bands ran once
  per harmonic count and hop. Best distance was 0.107026 at 9.488 dB
  (48 modes, hop 128, eight bands, unity gain). Best spectral error
  was 8.671 dB at 0.107492 (128 bands and gain 0.7), with a worse
  9.57 ms attack error versus 1.30 ms. The first uses about 204,000
  32-bit words. Its storage approaches the original mono recording.
- Damped poles replace those trajectories with fixed frequency, complex
  gain, loss and extra damping after 3.5 s. Six matching-pursuit passes
  solve gain analytically and refine the other parameters by coordinate
  search, weighting late errors by exp(weight × seconds) capped at exp(5).
  The attack follows a smoothstep. Diffuse levels keep at most 15 time
  knots per band with log interpolation. Of 2,880 fits, 62 met both
  targets at seed 1. The lowest score among these was 0.156405 at
  9.910 dB (32 × 5 poles, hop 128, rise 25 ms, weight 0.45, 128 bands,
  gain 1). The lowest score overall was 0.154876 at 10.115 dB.
  Another 2,304 trials ranked poles by amplitude times the square root
  of integrated exponential power times frequency raised to a tilt.
  No 12-, 20- or 32-pole trial reached 10 dB. Of the 48- and 72-pole
  trials, 70 and 108 respectively did. These counts include redundant
  choices when different source banks retain the same poles.
- Sparse controls keep both ends of each trajectory, then repeatedly
  split the segment with the largest time-weighted complex interpolation
  error across all harmonics. They use the same reduced diffuse envelopes
  as the poles. This retains measured beating and phase modulation
  without storing every control frame.

### Independent notes

See [recording preparation and licensing](multinote-validation.md) for
the CC BY 3.0 Salamander Grand Piano excerpts by Alexander Holm.
Only C2, C3 and C5 at layer 14 were analyzed for the cross-note modal
test. No holdout audio entered the voice fit. The six other velocities
at these pitches use the same voice unchanged. A2, C4 and A5 at all
three velocities use C3, C3 and C5 respectively, transposing oscillator
frequencies and keeping diffuse bands fixed. The C4 tie goes to the
lower anchor. All 18 comparisons use exactly 3.5 s held, without
release. Each cell gives mean distance and mean spectral error in dB.

| Model                              |      3 anchors | 6 unseen velocities | 9 unseen pitch/layer pairs |
| ---------------------------------- | -------------: | ------------------: | -------------------------: |
| Shipped DWG                        | 0.5186 / 22.47 |      0.5187 / 22.58 |             0.5667 / 24.68 |
| DWG 77                             | 0.4806 / 20.63 |      0.4761 / 20.59 |             0.5255 / 21.28 |
| DWG 82                             | 0.4657 / 20.33 |      0.4612 / 20.29 |             0.5230 / 21.17 |
| Dense 48, hop 128, 8 bands         | 0.1238 / 10.35 |      0.1276 / 10.49 |             0.3269 / 13.08 |
| 32 × 5 poles, hop 256, 128 bands   | 0.1961 / 14.05 |      0.1984 / 14.22 |             0.3333 / 14.17 |
| Sparse 32, 1,024 points, 128 bands | 0.1956 / 14.37 |      0.1981 / 14.53 |             0.3405 / 14.41 |

The modal voices have access to three recordings of this instrument.
The DWG controls had no such calibration in this test. The gap on new
pitches shows the cost of transposing a single anchor. The velocity
test measures similarity across nearby layers with level normalization.
It does not demonstrate a velocity response, free release timing, pedal
behavior, polyphony or transfer to silently held strings.

## Reproduction

Run in the repository root with this dependency set and the local warm
starts available. Their relative paths point to the existing stage 2
body IR and default room. Use fresh output prefixes to preserve results.

```bash
B=$(mktemp -d)
D=out/night13
mkdir -p "$D"
go build -tags asm -o "$B/pianolab" ./cmd/pianolab
go build -tags 'asm offline' -o "$B/studies" ./cmd/studies
refine() { "$B/pianolab" fit compact --overwrite "$@"; }
stereo() { "$B/studies" c4 radiation "$@"; }
export GOMAXPROCS=1
refine -modes 48 -hop 128 -bands 8 -out "$D/dense"
refine -modes 32 -hop 256 -bands 128 -rise .035 -tail-weight .63 \
  -poles 5 -limit 48 -tilt 1.3 -out "$D/small"
refine -modes 32 -hop 128 -bands 128 -tail-weight .63 \
  -points 1024 -out "$D/thin"
refine -load "$D/small.voice.json" -seed 13
"$B/pianolab" diagnose piano-distance --candidate "$D/small.wav" --thresholds assets/thresholds/c4.json
stereo -preset out/finetune/cma-sep-82.json
refine -train "$samples/C3v14.wav" -source-note 48 \
  -ref "$samples/A2v13.wav" -note 45 -modes 48 -hop 128 -bands 8
stereo -held -ref "$samples/A2v13.wav" -note 45 -velocity 100
```

The samples variable follows the licensed download instructions above.
The modal command reads the evaluation WAV for metrics. Loading a voice
replays its parameters, seed and diffuse gain without refitting. Pass
-noise or -seed to override. The reference length and rate belong to
the fitted voice. For the radiation command, -load also restores the
capture flag. Explicit -capture=false forces native playback.

The local out/night13 directory holds CSVs, voice parameters and WAVs.
The study kept these outputs outside version control. The local runs
directory contains the experiment drivers. The original pilot used a
mono detector, and the original grids predate the final CSV metadata
fix. Replaying a saved voice in those grids printed defaults for the
fit settings. Use its source filename and the leading limit and tilt
columns for prune.csv. For the seed checks use the leading voice path.
The score and audio used the loaded parameters. Base modal CSV columns
are poles per mode, rise, source and destination MIDI notes, mode count,
hop, bands, gain, noise seed, score, spectral dB, time RMSE, envelope dB,
decay error, rise error, render time divided by duration, approximate
32-bit payload words and tail weight. The older modal-grid.csv omits
the first two and last columns. Sparse runs prefix the point count.
Waveguide CSVs contain preset, capture, pitch, velocity, evaluations,
score, spectral dB, time RMSE, envelope dB, decay error, rise error,
render seconds and frames. The validation files prefix method, note
and layer for modal rows or the input path for waveguides.

## Cost and stochastic repeatability

All five selected C4 voices cleared both numerical targets on each
of 32 diffuse seeds (1–32, including the selection seed). They are
repeat renders of one strike. The samples are not independent piano
performances. Attack error in particular moves with the diffuse seed.

| Local prefix | Mean score | Mean spectral dB | Worst spectral dB | Mean rise error ms | 32-bit words | Render ms |
| ------------ | ---------: | ---------------: | ----------------: | -----------------: | -----------: | --------: |
| dense        |    0.10629 |            9.431 |             9.557 |               1.20 |       203514 |     33.84 |
| dense-band   |    0.10763 |            8.636 |             8.754 |               6.22 |       235074 |     34.56 |
| bank         |    0.15588 |            9.849 |             9.945 |               4.92 |         3537 |     70.57 |
| small        |    0.15525 |            9.893 |             9.993 |               4.59 |         2417 |     26.86 |
| thin         |    0.12531 |            9.907 |             9.990 |               5.40 |         5073 |     26.41 |

The costs are median single-thread Go benchmark times across five
500 ms batches on a Ryzen 5 4600H, assembly enabled. They include
allocating and synthesizing the entire 6.08 s mono voice at 44.1 kHz.
They exclude fitting, resampling, scoring, I/O and additional room
processing. Payloads count numeric parameters, excluding metadata,
JSON overhead and buffers. Even the compact voices allocate a full
output slice. These are offline measurements, not callback benchmarks.

The 48-pole oscillator loop alone went from 25.41 to 18.96 ms in
short local benchmarks by advancing four complex states at stride
four, splitting at the exact release frame. The numerical test
compares against the closed form including the damper. At these
costs the study used the existing assembly FFT and portable Go.
There is no new machine-specific kernel or shared library dependency.

```bash
PIANO_STUDY_VOICE="$D/small.voice.json" GOMAXPROCS=1 \
  go test -tags asm ./internal/lab/fit/compact -run '^$' -bench '^BenchmarkRender$' \
  -benchtime 500ms -count 5
```

Of 1,080 sparse trials, 133 met both targets. The best such distance
went from 0.13230 with 256 total points to 0.12566 at 512 and 0.12450
at 4,096. The 512-point case used just 12 harmonics, hop 128, 128 bands,
weight 0.55 and unity diffuse gain. It motivated a smaller refinement
alongside the 48-harmonic comparisons.

## Local refinement and attack consistency

Separable CMA-ES tuned diffuse gains below 500 Hz, from 500 to
2,000 Hz and above 2,000 Hz. Each band has log gains at 0, 0.4
and 3.5 seconds, bounded to ±1.5 octaves. Pole models also vary
amplitude, loss and release per register. The objective adds 0.002
per millisecond of rise error and 0.01 per dB over 9.5 to distance.
We used sigma 0.09, 150 generations and search seeds 1 and 11,
keeping the diffuse seed at 1 for fitting. The four local 512-point
fits (12 and 24 harmonics) scored 0.12210–0.12232. The 12-harmonic
seed 1 model gave 0.28 ms attack error on the selection seed but
6.80 ms mean and 31.27 ms worst across seeds 33–64.

A separate sweep attenuated diffuse bands during the first 80 ms
and restored their levels by 180 ms at the stored control points.
The 21 combinations covered cutoffs 500, 1000, 2000 and 6000 Hz
and gains 0.05, 0.15, 0.3, 0.5 and 0.75 plus unity. The lowest mean
score across seeds 1–16 occurred at 2000 Hz and 0.05. Extending
that attenuation to 6000 Hz raised mean spectral error to 10.27 dB.
On untouched seeds 65–96 the paired results were as follows.

| 512-point model                   | Mean score | Mean spectral dB | Worst spectral dB | Mean rise ms error | Worst rise ms error |
| --------------------------------- | ---------: | ---------------: | ----------------: | -----------------: | ------------------: |
| Tuned                             |    0.12193 |            9.706 |             9.794 |               7.31 |               26.55 |
| Tuned with diffuse attack reduced |    0.11033 |            9.756 |             9.832 |               1.19 |                1.36 |

Independent WAV replay of the second model at seed 1 passed all five
limits at 0.11099 and 9.828 dB. It uses about 3,497 32-bit words.
The original C4 comparison is a reconstruction of one measured strike.
There is no standalone instrument preset with this performance.

The following commands recreate that voice using the binaries above.

```bash
refine -modes 12 -hop 128 -bands 128 -points 512 -tail-weight .55 \
  -generations 150 -search-seed 1 -onset-low .05 -out "$D/compact"
"$B/pianolab" diagnose piano-distance --candidate "$D/compact.wav" --thresholds assets/thresholds/c4.json
```

We also repeated the 12-harmonic procedure independently on each of
the three Salamander anchors. These follow-ups reuse the earlier split
after inspecting it, so they are exploratory. Each cell gives mean
distance, spectral dB and rise error in ms.

| Procedure                           |   6 unseen velocities | 9 unseen pitch/layer pairs |
| ----------------------------------- | --------------------: | -------------------------: |
| Initial                             | 0.2025 / 14.50 / 5.27 |     0.3310 / 13.46 / 21.68 |
| Initial with attack reduced         | 0.1913 / 14.73 / 5.35 |      0.3318 / 13.63 / 9.79 |
| 150 generations                     | 0.1646 / 12.41 / 1.97 |     0.3200 / 12.38 / 17.44 |
| 150 generations with attack reduced | 0.1601 / 12.62 / 5.19 |      0.3216 / 12.59 / 9.54 |

Retain the per-anchor refinement for study. Making the C4 diffuse
attack adjustment universal would lose spectral accuracy on both splits
and more than double the velocity holdout rise error.

### Higher-detail and pole controls

Applying the 2 kHz attack adjustment to the five earlier controls at
four diffuse gains (0.6, 0.75, 0.9 and 1) and four seeds (1, 5, 9 and 13)
favored the dense 128-band model at 0.75. Its independent WAV replay
gave **0.099806 and 8.758 dB**. On seeds 97–128 the mean was 0.09940,
8.706 dB and 1.16 ms, with 8.812 dB worst. The median full render took
33.96 ms, versus 15.03 ms for compact. The same adjustment pushed the
bank and small controls above 10 dB on average at unity gain.

```bash
refine -modes 48 -hop 128 -bands 128 -noise .75 -onset-low .05 -out "$D/accurate"
refine -modes 32 -hop 256 -bands 128 -poles 5 -rise .025 \
  -tail-weight .45 -limit 32 -tilt .65 -generations 150 -search-seed 11 \
  -out "$D/tuned-p32-11"
```

The other 12 refinement runs used two seeds each, with 1,801 calls for
poles and 1,501 for sparse trajectories. The 32-, 72- and 160-pole cases
used the command above with different limits. The sparse fits used 48
harmonics at hop 128, 128 bands and weight 0.55. Values below give the
lower-distance seed, then the mean for that fitted voice on noise seeds
65–96 where measured.

| Representation | Search seed |   Score | Spectral dB | Repeat score / dB / rise error ms |
| -------------- | ----------: | ------: | ----------: | --------------------------------: |
| 32 poles       |          11 | 0.15359 |       9.875 |            0.15374 / 9.792 / 6.90 |
| 72 poles       |           1 | 0.15234 |       9.740 |            0.15354 / 9.661 / 6.67 |
| 160 poles      |           1 | 0.15204 |       9.686 |            0.15230 / 9.613 / 6.90 |
| 256 points     |          11 | 0.12706 |       9.839 |                                 — |
| 1,024 points   |          11 | 0.12152 |       9.760 |                                 — |
| 4,096 points   |          11 | 0.12067 |       9.679 |            0.12022 / 9.594 / 7.65 |

The refined 32-pole model passed both targets on all 32 repeats.
Its near-zero rise error on seed 1 did not persist. It is the smallest
of the refined pole banks. Unlike the sparse trajectories it keeps no
measured phase track, but still uses recorded diffuse envelopes and
fixed release timing.

## Waveguide results

### Search radius

All 36 production-model exports passed the five unchanged limits in
piano-distance replay. Of 122,314 total evaluations including polish,
the best export was dwg-77-.04-2. Local replay matched the server at
0.41539567, 22.0965 dB, time RMSE 0.10139999 and rise error 3.81 ms.
It improves the timing of start 77 at a cost in distance and spectral
error. Neither previous distance record fell. The median column includes
all six seeds. The final column includes only runs clearing both extra
constraints.

| Start | Sigma |   Median | Extra constraints passed | Best qualifying score |
| ----- | ----: | -------: | -----------------------: | --------------------: |
| 77    |  .002 | 0.420798 |                        5 |              0.418108 |
| 77    |   .01 | 0.419943 |                        3 |              0.418773 |
| 77    |   .04 | 0.418568 |                        6 |              0.415396 |
| 82    |  .002 | 0.420148 |                        6 |              0.419585 |
| 82    |   .01 | 0.420079 |                        6 |              0.417284 |
| 82    |   .04 | 0.419129 |                        2 |              0.419623 |

### Radiation pilot

Corrected stereo replay passed all five limits for all 32 candidates.
Median score was 0.359148 native and 0.296127 with capture. Best native
was check-82-false-.14-2 at 0.351841 and 19.908 dB. Best with capture
was check-77-true-.045-3 at 0.288511 and 13.418 dB. Its rise error
of 4.08 ms would narrowly miss the additional production search target.
Only two captured models and 14 native models met both extra limits.

Across all 18 Salamander excerpts at native rate the shipped DWG
averaged 0.54266 and 23.61 dB. Start 82 averaged 0.49284 and 20.73 dB.
The stricter production winner averaged 0.49153 and 20.64 dB. The native
and captured pilot winners yielded 0.46615 / 18.69 and 0.47251 / 20.01
with capture disabled. The native winner's C2 rise errors reached
469–530 ms. The rise calculation uses the first 10% and 90% crossings
relative to the peak in the first second after leading silence. Late peaks make this metric
sensitive to beating. Only the centroid trajectory is limited to 80 ms.

### Stereo refinement and ablations

Within each preset and capture setting we ranked pilot records by
corrected loss. For each of the top two we ran sigma 0.005 and 0.025
with seeds 17 and 47 for 200 generations. All 32 cleared the five
limits. The two best records used start 77, rank zero, sigma 0.005,
seed 17. Native median was 0.338649 and captured median was 0.277274.
Thirteen native fits and no captured fits met both additional constraints.
The best captured rise error was 4.07 ms at the lowest distance.
The table reports score and dB after removing one group at a time
without refitting. Each column uses the bandwidth employed in training.

| Replay                                     |      Native fit |     Capture fit |
| ------------------------------------------ | --------------: | --------------: |
| Full                                       | 0.33714 / 19.39 | 0.27561 / 13.20 |
| Disable time-varying EQ                    | 0.37664 / 20.85 | 0.30510 / 14.16 |
| Restore unison, damper and upper radiation | 0.46815 / 28.51 | 0.42880 / 25.29 |
| Restore five piano settings                | 0.40601 / 21.80 | 0.34477 / 15.22 |

Switching only the bandwidth moved the native fit to 0.29090 / 14.87
and the capture fit to 0.35171 / 20.83. The largest ablation effect is
the group containing unison tuning, damper and upper radiation. This
experiment cannot separate their individual contributions. Across all
18 licensed notes with capture off the winners scored 0.46712 / 18.31
and 0.46961 / 20.05 respectively.

### Implementation review

A review found that 192-band synthesis assigned boundary bins differently
from analysis. The corrected inverse mapping uses the same integer
partitions. A test covers every band count through 256. The 8- and
128-band results are unaffected. A separate issue delayed the first
release damping in the fit until the next amplitude frame. Fitting now
accounts for the fraction of a hop after release. Synthesis has always
switched at the exact sample. Historical results above use the original
grids. Saved parameters remain available for replay. The revised runs
are stored separately under out/night13/revised.

The study records now preserve transposed playback pitch separately
from source pitch. Old modal files default to their source note, with
unit gain and seed 1 when absent. On a new same-file fit, -note also
sets the source pitch unless specified separately. Radiation records
save note, velocity, reference path and hold behavior, with explicit
flags taking precedence. A new replay record counts its own evaluations
and names its parent. Retain the fit JSON for the original search seed
and counts. Supply -anchors again to reproduce a joint training loss.
Held-out tests deliberately omit it. New fits charge a finite 0.3
penalty for unavailable attack metrics. This avoids aborting a search
on NaN or treating a missing metric as a perfect rise.

Byte comparisons passed for saved and reloaded compact and accurate
voices, a C3-to-A2 transposition with 192 bands, and an A2 held waveguide
render. The local runs/held driver handles all radiation record types.
The earlier runs/dwg-validation driver only handles pilot and second
records alongside ordinary production presets.

### Corrected grids

All affected C4 sweeps were repeated with the corrected implementation.
Use these numbers for comparisons. Earlier values explain how the
shortlist was selected.

| Corrected sweep                          | Cases | Below both targets | Best score below both | Spectral dB at that score |
| ---------------------------------------- | ----: | -----------------: | --------------------: | ------------------------: |
| Pole fit                                 |  2880 |                 62 |              0.156423 |                     9.908 |
| Pole pruning including unpruned controls |  2304 |                250 |              0.155145 |                     9.911 |
| Sparse trajectories                      |  1080 |                142 |              0.124495 |                     9.900 |

The best qualifying pole fit moved to hop 256. At 12, 20, 32, 48
and 72 retained poles the corrected success counts were 0, 0, 6, 88
and 108, with 48 unpruned controls also qualifying. The smallest
passing count is now 32 even before refinement. Corrected sparse
success counts for 256 through 4,096 points were 18, 24, 28, 36 and 36.

Both seeds for each of the three pole refinements were repeated.
All six corrected models met both numerical targets on each of
32 noise seeds (65–96). Search seed 1 gave the lowest score for all
three budgets. Corrected seed 1 scores were 0.15363, 0.15237 and
0.15203 at 9.881, 9.736 and 9.684 dB respectively. The 32-pole
case averaged 0.15383 and 9.802 dB with 6.90 ms rise error.
Use search seed 1 in the earlier command for the corrected winner.

### Finer radiation controls

The next comparison kept the eight selected pilot models fixed.
It added nine parallel band-pass filters with additive corrections.
Four follow the first four multiples of the nominal pitch, and five
sit at 1.6, 3.2, 6.4, 12 and 18 kHz. Each has three gain settings in
±12 dB at 0, 125 ms and 3.5 s, with linear interpolation in amplitude.
Gains are relative to the direct path and the filters overlap.
The 32 runs crossed Q 1.2 and 4 with seeds 3 and 19, sigma 0.09 and
220 generations. Both lowest-distance models used start 77, pilot
sigma 0.045 and seed 3, then Q 1.2 and seed 19.

| Condition |  Median |    Best | Best spectral dB | Score with extra filters bypassed | Native mean over 18 notes |
| --------- | ------: | ------: | ---------------: | --------------------------------: | ------------------------: |
| Native    | 0.32136 | 0.31572 |           17.795 |                           0.35440 |        0.44980 / 18.96 dB |
| Capture   | 0.26641 | 0.26555 |           12.749 |                           0.28851 |        0.47486 / 19.79 dB |

All passed the shipping fence. None met both stricter production
constraints. The best native and capture rise errors were 4.31 and
4.14 ms at the respective lowest scores. All-note mean rise errors
of 74.1 and 56.0 ms still lagged the shipped 11.9 ms. Captured C4
success alone would therefore be a poor reason to ship a change.

### Repeating the waveguide comparisons

The gate checks WAV exports with the unmodified distance command.
Radiation JSON contains a link to a base piano preset and requires
the experimental renderer. The original mono-detector pilot is
superseded. Starting from scratch with the same flags now optimizes
with stereo stopping, so the search trajectory can differ. Here is
a native run followed by the finer filter fit.

```bash
stereo -preset out/finetune/cma-sep-77.json -sigma .045 -seed 3 \
  -generations 300 -out "$D/pilot"
stereo -load "$D/pilot.json" -band-q 1.2 -sigma .09 -seed 19 \
  -generations 220 -out "$D/colored"
stereo -load "$D/colored.json" -ablate bands
"$B/pianolab" diagnose piano-distance --candidate "$D/colored.wav" --thresholds assets/thresholds/c4.json
stereo -load "$D/colored.json" -capture=false -held -note 45 \
  -velocity 100 -ref "$samples/A2v13.wav"
```

### Combining both refinement stages

We ranked the stereo refinements by objective within each bandwidth,
froze the best two from each and fit the nine-band stage at Q 0.65,
1.2 and 2.4 with seeds 3 and 19 for 300 generations at sigma 0.09.
All 24 passed the five limits. None met both extra production constraints.
Median distance was 0.31921 native and 0.26447 with capture.
The best native WAV replay gave 0.31633 and 17.76 dB, slightly behind
the earlier 0.31572 on distance. The best captured WAV reached
0.26394 and 12.72 dB. It used the second-ranked captured parent
(second-77-true-0-.025-17), Q 2.4 and seed 19. Its rise error was
4.08 ms. Both winners rendered 176,128 frames before comparison,
about 3.67 seconds at 48 kHz. The longer modal voices compare over
6.08 seconds. The different scoring windows and degree of access to the
recording limit comparisons between the two families.

### Multi-note waveguide training

The four selected native pilot models were each refined with initial
sigma 0.02 and 0.1 and seeds 3 and 19 for 140 generations. Each
evaluation weighted the original C4 objective and the mean across
three Salamander anchors equally. Each anchor loss added
0.08 × ln(1 + rise error in ms / 10) to distance, using 0.3 for
unavailable attack. The median objective over 16 runs was 0.38690.
The selected record joint-82-false-.14-2-.1-19 minimized training loss
at 0.377869, reproduced locally. Its original C4 replay was 0.34662
and 19.77 dB. The following comparisons exclude the three anchors and
disable capture. These exploratory tests reuse the same 15 holdouts.

| Waveguide                                | Mean score | Mean spectral dB | Mean rise error ms |
| ---------------------------------------- | ---------: | ---------------: | -----------------: |
| Shipped                                  |    0.54747 |            23.84 |              11.40 |
| Start 82                                 |    0.49827 |            20.81 |              56.15 |
| Native pilot parent of joint fit         |    0.46960 |            18.58 |              79.38 |
| Native nine-band winner                  |    0.45622 |            18.89 |              56.98 |
| Native combined winner                   |    0.46389 |            19.14 |              80.59 |
| Captured combined winner played natively |    0.47755 |            19.70 |              62.02 |
| Multi-note training                      |    0.42529 |            17.12 |              70.48 |

The joint fit improved average distance and spectral error. C2 rise
error was 2.80 ms on the trained layer but 408 and 454 ms on the
other two. This is a material regression relative to the shipped model.
The 15 holdout rows are from just one additional instrument. Neither
their mean nor C4 distance warrants promoting a candidate.

```bash
stereo -preset out/finetune/cma-sep-82.json -sigma .14 -seed 2 \
  -generations 300 -out "$D/native"
stereo -load "$D/native.json" -anchors "$samples" -sigma .1 \
  -seed 19 -generations 140 -out "$D/multi"
stereo -load "$D/multi.json" -held -note 36 -velocity 118 \
  -ref "$samples/C2v15.wav" -capture=false
```

### Run accounting and verification

The pilot, stereo refinement, nine-band, combined and joint studies
recorded 115,232, 76,832, 91,552, 93,624 and 26,896 objective
evaluations respectively. Each joint evaluation includes four strikes.
These totals exclude replays. The server ran only the experiment
binaries, temporary inputs and run drivers. We verified transferred
results against SHA-256 manifests, compared the final local replays
byte for byte and checked selected float WAVs through piano-distance.
After all jobs exited we removed the temporary access entry, cleanup
timers and server workspace at 01:21 CET. The active session confirmed
the entry and directory were gone. A fresh SSH check through the
MacBook was denied after removal.

Both ordinary and assembly plus offline Go suites passed, along with
targeted race tests, vet, lint, module tidiness and the production C4
gate. Listening quality remains unverified. The earlier listener choice
of 1.58 contact scale applies to the earlier hammer comparison. The
experimental fitted contact values have not been auditioned.
