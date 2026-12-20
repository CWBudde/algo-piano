# Steinway B · bridge force, wire geometry and shared radiation

**20 December 2026 · Round 43 passed the promotion checks.**
The one-second spectral distance fell from **0.46292 to 0.40196**
on withheld velocities, a **13.17%** reduction. Of 24 keys,
21 improved over the [fixed-tuning reference](fixed-tuning.md).
Median pitch error moved from 1.78 to 1.99 cents and median decay
error from 1.24 to 1.12 dB. The maximum measured energy excess
was 5.38 × 10⁻¹⁷ J. The **0.25 spectral goal remains open**.
This is a research calibration. Playback and public banks are unchanged.

[Round decisions](../../internal/study/prediction/bridge-loop/campaign-ledger.csv) ·
[Training and starting points](../../internal/study/prediction/bridge-loop/training.csv) ·
[Per-strike measurements](../../internal/study/prediction/bridge-loop/campaign-scores.csv)

## How far did the loop get?

The external worker completed **71 challengers** after the baseline.
The ledger counts 4,256,928 training renders and 10,368
withheld predictions, including the baseline. Optimizer steps reusing
the same simulated strikes incur no additional mechanical renders.
The separate diagnostic controls below are excluded from those counts.
The round timings total approximately 106 minutes on the 64-worker host.
This includes the initial searches. The final continuous worker invocation
ran for 97 minutes. The worker received prepared spectral targets and
private calibration data. Its temporary files were removed after
checksum verification.

A local replay regenerated all 10,368 predictions and the 72 training
costs per checkpoint from the saved parameters. They matched the
worker output exactly, excluding timings. The numerical archive also
reproduced the branch choices and acceptance decisions without the
private files. This checks reproducibility on the same development data.
The eight reserved keys and listening quality remain untested.

The accepted rounds are shown below. The percentage compares with the
starting fit. Key wins compare with the previous accepted calibration.

| Round | Change | Training | Withheld | Reduction | Key wins | Mono attack | Mono sustain |
|---:|---|---:|---:|---:|---:|---:|---:|
| 0 | Fixed tuning, 248 steps | 0.41537 | 0.46292 | 0.00% | — | 0.49729 | 0.47766 |
| 2 | Bridge force and 24 modes | 0.40000 | 0.45169 | 2.43% | 18 | 0.48271 | 0.46797 |
| 6 | 56 shorter modes | 0.38548 | 0.44121 | 4.69% | 18 | 0.46978 | 0.45462 |
| 11 | Wire geometry and bridge corner | 0.37668 | 0.43324 | 6.41% | 15 | 0.46968 | 0.44397 |
| 19 | Joint mechanical and board refit | 0.36332 | 0.42544 | 8.09% | 16 | 0.45966 | 0.43948 |
| 21 | Mixed decays and wire balance | 0.35164 | 0.41552 | 10.24% | 17 | 0.45696 | 0.43266 |
| 28 | Joint search | 0.34139 | 0.41102 | 11.21% | 16 | 0.44757 | 0.43492 |
| 31 | Differential wire loss and geometry | 0.33858 | 0.40683 | 12.11% | 18 | 0.44649 | 0.42993 |
| 43 | Joint search | 0.33113 | 0.40196 | 13.17% | 15 | 0.44284 | 0.42479 |

## Which predictions improved?

| Withheld group | Starting distance | Round 43 | Reduction |
|---|---:|---:|---:|
| MIDI 25–46 | 0.48965 | 0.40703 | 16.9% |
| MIDI 50–76 | 0.36273 | 0.32487 | 10.4% |
| MIDI 81–101 | 0.59424 | 0.52367 | 11.9% |
| Soft | 0.48844 | 0.43466 | 11.0% |
| Medium | 0.40939 | 0.34647 | 15.4% |
| Loud | 0.49091 | 0.42474 | 13.5% |
| Modal | 0.46478 | 0.39965 | 14.0% |
| DWG | 0.46105 | 0.40427 | 12.3% |

C4, D4 and G4 regressed by 0.00048, 0.01746 and 0.00061 respectively.
All eight bass keys improved. Even there the median fundamental peak
error remained 7.52 cents, illustrating how an aggregate pass can hide
a register-specific problem. Only the G4 and E5 whole-key means fell
below the 0.25 target.

### Why keep round 43 after 71 rounds?

Round 38 improved on round 31 by less than 1%. Its settings provided
a useful starting point for round 43, which cleared all checks. The
next 28 challengers produced no further promotion. The lowest raw
mean came from round 67 at **0.39940**. It improved 18 keys against
round 43 but gained only 0.64%. Round 68 reduced training error further
to 0.32803 while its withheld score rose to 0.39973.

The time reserve stopped the worker before round 72. At 0.40196 the
accepted fit would still need a 37.8% reduction to reach 0.25. Extrapolating
the early gains to a completion date would be misleading.

### Where does the soft treble still differ?

For soft D7 and F7, the largest [10 ms energy shares](../../internal/study/prediction/bridge-loop/attack.csv)
are still about 83% and 75% in both solvers. The recorded values are
40% and 37%. The [stereo-power residuals](../../internal/study/prediction/bridge-loop/residual.csv)
show two different problems.

| Soft note | Power distance, start → round 43 | Fundamental contribution | Below 1.2 kHz contribution |
|---|---:|---:|---:|
| A6 | 0.725 → 0.597 | 0.634 → 0.498 | 0.070 → 0.073 |
| D7 | 1.021 → 0.889 | 0.230 → 0.073 | 0.581 → 0.592 |
| F7 | 1.028 → 0.861 | 0.346 → 0.125 | 0.496 → 0.535 |

The [decomposition](../../internal/study/prediction/bridge_residual_test.go)
averages both solvers and weights the four windows by their respective
2, 3, 7 and 10 frames. The two displayed bands are additive parts of
the full distance. The remaining bands are omitted. On D7 and F7 the
fundamental improved substantially, yet the low-frequency contribution
increased to 67% and 62% of what remains. On A6 the fundamental still
dominates.

For D7 and F7 about 96% of the simulated energy in the first 200 ms
is already below 1.2 kHz. But the brief pulse decays quickly. In the
seven middle frames, the low band is about 24 and 27 dB weaker than
the reference after attack normalization. The time distribution of
this energy needs attention. These measurements cannot isolate action
noise, body motion, room sound or the recording noise floor.

## What produced the improvement?

### Most of the early gain came from sound radiation

With the original eight-mode soundboard frozen, the [bridge observation
test](../../internal/study/prediction/bridge-loop/probe.csv) lowered mean
error from 0.46292 to 0.46007. Only six key means improved. Delaying the
signals by 8 ms to allow for the pre-roll in the recording crop gave
0.46701 and 0.46374 respectively. A shared time offset did not help.

The solvers do agree more closely on the soft D7 transient when we observe
the force at the same end of the string. The largest 10 ms share of the
first 200 ms of output energy changed from 67.7% to 90.2% for Modal and
stayed near 91.2% for DWG. The [recording](soft-treble.md) gives 40.0%.
Solver agreement exposed a shared error.

Fitting 56 more soundboard resonances reduced the score to 0.44121 with
the force estimate and 0.44309 with the original signal at the same
budget. Either input benefited from the bank. Adding eight modes driven
by hammer force gave 0.44173 with the force estimate. That addition
failed to improve the fit at this budget.

### Relative wire timing and tuning both matter

The [interventions](../../internal/study/prediction/bridge-loop/ablation.csv)
start from round 11 and remove one change at a time without refitting.

| Settings | Withheld distance | Mono sustain |
|---|---:|---:|
| Round 6, before wire search | 0.44121 | 0.45462 |
| Round 11, all changes | 0.43324 | 0.44397 |
| Equal hammer clearances | 0.43737 | 0.44798 |
| Symmetric tuning around the centre wire | 0.43745 | 0.44725 |
| Original bridge corner frequency | 0.43611 | 0.44904 |
| Restore changed wire counts, spacing and associated geometry | 0.43576 | 0.44785 |

Removing either the gaps or unequal tuning gives back about half the
improvement. The effects overlap and cannot be added. Five of 72 key
calibrations changed effective wire count. Mono attack moved only from
0.46978 to 0.46968. Most of the mono gain occurred later in the note.

### Matching attack duration alone can mislead

A [delay-line allpass](../../internal/study/prediction/bridge_timing_test.go)
with coefficient 0.65 spreads the arrival while preserving the magnitude
response at infinite duration. The benchmark still crops at one second
and normalizes the attack. This control uses the same round 19 strikes
throughout. The [peak fractions](../../internal/study/prediction/bridge-loop/timing.csv)
average the two solvers for soft strikes.

| Delay | D7 peak | F7 peak | Panel attack distance | Panel whole note |
|---|---:|---:|---:|---:|
| Bypass | 88.1% | 80.9% | 0.45966 | 0.42544 |
| 6 ms | 61.7% | 40.0% | 0.46282 | 0.43243 |
| 12 ms | 37.2% | 34.2% | 0.47509 | 0.43933 |
| 18 ms | 37.2% | 34.2% | 0.50558 | 0.46566 |
| Recorded stereo power | 40.0% | 37.4% | — | — |

At 12 ms the soft D7 and F7 attack scores improved from 0.911 and
0.972 to 0.873 and 0.947. The full panel got worse at every delay.
The two treble examples alone would have given the wrong recommendation
for a global filter.

### How low could one output score against two recording views?

The [lower bound](../../internal/study/prediction/bridge-loop/floor.csv)
is **0.14049** averaged over the 72 recorded strikes. It is 0.16530
for bass, 0.13066 for the middle register and 0.12378 for treble.
This measures disagreement between the normalized mono and stereo-power
targets, including cancellation in the mono signal.

For a frame with target magnitude vectors *a* and *b*, the triangle
inequality bounds the equally weighted distance of any one prediction
from below by `‖a − b‖ / (2 max(1, ‖a‖, ‖b‖))`. The bound even allows
a separate arbitrary prediction per overlapping frame. It leaves the
0.25 target open. A playable model has the additional constraints of
causal motion, shared parameters and consistency across frames.

## Can we keep a consistent physical instrument?

These follow-ups freeze the starting point at round 31. They are
diagnostics and do not enter the server's promotion loop.

### One wire count per note

On 11 of the 24 keys the search inferred a different number of wires
depending on which strike was withheld. There were also 11 such keys at
round 0. One instrument cannot change its string count with the training
set. The search has found effective degrees of freedom whose literal
interpretation needs checking.

The [paired test](../../internal/study/prediction/bridge_layout_test.go)
locks each inherited count in one arm and imposes the
[project's default regions](../../piano/utils.go) in the other. The
default uses one string below MIDI 40, two from 40 to 69 and three
above. This control is independent of the recordings. The recorded
instrument's actual string map remains unknown.

When the count changes, the test resets relative clearances and tuning
asymmetry. A former single string starts with 0.85 cents of spacing.
Both arms retain the same soundboard throughout. Both train two paths
of 48 steps, then two of 96 more with the same random seeds. Nominal
pitch and inharmonicity stay fixed. Each arm uses 84,096 mechanical
training renders plus direct scoring.

| Steps per path | Inherited training | Fixed training | Inherited withheld | Fixed withheld |
|---:|---:|---:|---:|---:|
| 0 | 0.33858 | 0.40742 | 0.40683 | 0.46305 |
| 48 | 0.33812 | 0.34597 | 0.41005 | 0.42000 |
| 144 | 0.33737 | 0.33438 | 0.40788 | 0.40800 |

At equal budget the [mean difference](../../internal/study/prediction/bridge-loop/layout.csv)
ended at just 0.00012. Individual differences remain. The fixed layout
lowered the mean on 10 keys, including a 0.064 drop on MIDI 73. Error
rose by 0.041 on MIDI 25 and 0.038 on MIDI 31. The result supports
constraining wire count early in future searches. It cannot establish
the correct bass transition or statistical equivalence.

### One soundboard across the keyboard

[Exchanging the complete soundboard](../../internal/study/prediction/bridge-loop/transfer.csv)
between the four six-key panels gives a quick check on how dependent
each fit is on its original board. For every strike, try all four
boards from the same withheld dynamic. Keep the receiving key's exact
hammer and string motion. Each row averages 144 native predictions and
432 transfers to other boards.

| Round | Own panel | Other panels | Increase |
|---|---:|---:|---:|
| 0 | 0.46292 | 0.53303 | 0.07012 |
| 6 | 0.44121 | 0.57842 | 0.13721 |
| 31 | 0.40683 | 0.56813 | 0.16129 |

The received sound depends increasingly on the panel. This test breaks
the joint calibration on purpose. The groups span mixed registers,
so the increase alone cannot distinguish physical position dependence
from a filter compensating for mechanical error.

For a [matched comparison](../../internal/study/prediction/bridge_shared_test.go),
start all panels with one common eight-mode board per fold. Average
the gains arithmetically and take geometric means of cutoff frequencies
and decay. Keep the round 31 mechanics and the same 80 additional
resonances. Start their signed gains at zero. Use 92 Adam steps and
the same average squared-gain penalty across gain vectors. No test
dynamic contributes to a fit.

* **Panel** gives each original group an independent set of gains.
* **Uniform** uses one vector across all keys.
* **Spatial** learns four vectors at equally spaced positions between
  MIDI 25 and 101. Between adjacent positions each resonance's signed
  gain varies linearly. This has the same 320 adjustable gains as the
  panel fit. Key number approximates position along the bridge. The
  shape of the real bridge and individual mode shapes remain unknown.
  All velocities excite the same response at a given position.

| Response | Training | Withheld | Mono attack | Mono sustain |
|---|---:|---:|---:|---:|
| Panel | 0.34167 | 0.40823 | 0.44770 | 0.43219 |
| Uniform | 0.38855 | 0.44697 | 0.48670 | 0.48101 |
| Spatial | 0.36181 | 0.42735 | 0.46916 | 0.45313 |
| Spatial, inherited counts, 48 mechanical steps | 0.35636 | 0.42425 | 0.46724 | 0.44717 |
| Spatial, inherited counts, 144 steps | 0.35432 | 0.42235 | 0.46758 | 0.44541 |
| Spatial, fixed counts, 48 steps | 0.36418 | 0.43589 | 0.47599 | 0.45851 |
| Spatial, fixed counts, 144 steps | 0.35170 | 0.42358 | 0.47195 | 0.44420 |

The [position-dependent fit](../../internal/study/prediction/radiation/spatial.go)
recovered 51% of the difference between uniform and panel responses,
improving 18 of 24 keys over the uniform response. Against the panel
response it improved four keys. MIDI 25 and 31 accounted for the two
largest losses, 0.091 and 0.072. The initial mechanical parameters had
already been optimized for separate panels, which favours that approach.

The last four rows freeze the spatial response and repeat the two-path
wire-count experiment using the same seeds and budgets. The final fixed
layout cost 0.00123 against inherited counts. It improved nine key means
with the largest loss at MIDI 25. Median pitch and decay errors were
1.99 cents and 1.14 dB. The [full measurements](../../internal/study/prediction/bridge-loop/shared.csv)
repeat the two-velocity training mean for both solver rows.

**Implication for the physical model.** A fixed string layout costs
little here once the contact and wire parameters adapt. How the bridge
drives the body matters more. A useful next test would anchor the string
map and bridge breaks to measured geometry, then compare position along
each bridge against the current single continuous key axis. The result
so far is a position-dependent observation of isolated notes. It still
lacks a common dynamic body that transfers energy between keys.

## What changed in the model?

### Observing the bridge

The [earlier attack study](action-loop.md) compared a signed sum of
modal velocities with a DWG wave leaving the hammer patch. Those signals
can differ even when the mechanical states agree. The new
[observer](../../internal/study/prediction/physical/reaction.go)
estimates transverse force at a fixed support, summed across the strings.
It runs alongside the original signal with no change to mechanical feedback.

* For Modal, evaluate minus tension times the endpoint slope of each
  displacement mode. With the solver's stretch convention, tension per
  unit length is `4 M f₁² / (1 + B)`. Each modal position state is angular
  frequency times displacement. This estimate omits bending shear.
* For DWG, propagate the outgoing wave from the edge of the contact patch
  by its nominal one-way delay. Multiply incident velocity by twice the
  wave impedance, giving `4 M f₁` times velocity. Dispersion and loss
  remain lumped on return. The observer leaves the solver's existing
  feedback timing intact.
* The force estimate is an approximation to the drive of a soundboard.
  The loaded bridge, its spatial geometry and the acoustic pressure at
  the microphones have yet to be identified. The ideal-string test uses
  a known 100 Hz pulse arrival, reflection sign and amplitude. Both
  solvers reproduce it within the test tolerances. The old dry output
  and summed hammer force remain identical.

### Radiation driven by the simulated strike

The new [response](../../internal/study/prediction/bridge_fit_test.go)
adds causal damped velocity modes to the previous eight-mode board.
A given bank has logarithmically spaced frequencies and prescribed decay
times. Its signed coefficients describe radiation. Six keys share every
coefficient across both solvers and both training dynamics in a fold.
The four panels remain a calibration convenience. A single physical
soundboard covering all 88 keys remains an open problem.

The [fitter](../../internal/study/prediction/radiation/fit.go) caches the
complex Hann spectra of each simulated response and the inner products
over the first 200 ms. It can then recompute the RMS-normalized spectrum
of any mixture, including phase cancellation. Projected Adam minimizes
the original training distance plus a squared-gain penalty. Weights stay
within ±3. Tests compare against direct rendering and finite-difference
gradients. Full waveform synthesis is still required for final scoring.

The bridge bank spans 75 Hz to below 8.2 kHz. Decay times to −60 dB
scale as `T400 × (400 / frequency)^0.35` within 35–850 ms. Mixed banks
multiply alternate times by four, capped at 850 ms. Some comparisons add
eight modes driven by hammer force from 145 Hz to below 1.05 kHz. Each
note generates its own excitation. No recorded impulses, velocity-layer
interpolation or per-partial target envelopes enter the synthesizer.

### Mechanical search

The [search](../../internal/study/prediction/bridge_search_test.go)
evaluates both training velocities in both solvers for each mechanical
proposal. It tries several independent paths with bounded, progressively
smaller perturbations. Every seventh step probes a larger range.
The filters are fixed during a mechanical pass, so linear convolution
with their simulated impulse responses accelerates evaluation. The
131,072-point transform prevents circular wrap for the one-second tests.
Every checkpoint is scored again with the direct causal implementation.

* The detuning offsets of three strings can move by `[s, −2s, s]`
  in cents around the original symmetric spacing. This preserves mean
  tuning and keeps the strings ordered. Nominal tuning and stretch stay
  fixed throughout the campaign.
* Outer wires can have different hammer clearances. The smallest active
  gap is subtracted before contact. Changes in effective wire count
  remain possible, so the results need verification against actual
  instrument construction.
* The common bridge load can change corner frequency. Differential
  wire loss and bridge participation use exponential gradients across
  the group with log slopes bounded by ±0.6. The reciprocal projection
  uses the same normalized weights for driving and receiving.
* The energy screen uses the selected physical parameters on a loud
  strike followed by each target velocity after 125 ms, at one, two
  and four times the base rate. It checks mechanical work. Radiation
  and microphone coefficients are downstream observers.

### Controller and stopping rule

The [loop](../../internal/study/prediction/bridge_loop_test.go)
uses the [same development split](../../internal/study/prediction/campaign.md#experimental-design)
and [promotion rules](../../internal/study/prediction/campaign_metrics_test.go)
as before. Each change must lower the mean by at least 1% and improve
at least 13 of 24 keys. Separate guards check individual keys, both
solvers, each dynamic, both microphone views, attack and sustain, pitch,
decay and energy. Every round has 144 predictions. Both solvers share the
calibrated mechanics and continuous launch curve. Only the medium strike
tests interpolation. The eight reserved validation keys remain excluded.

Rounds 1–10 test the force proxy, board size, decay and a matched
legacy control. Rounds 11–14 compare groups of mechanical changes
starting with the same accepted board. Rounds 15–19 alternate the
winning mechanics and board fits. From round 20 the
[adaptive controller](../../internal/study/prediction/bridge_adapt_test.go)
repeats five steps.

1. Change the spacing or decay of the shared resonances. After five
   rejections or more, begin this step at the accepted reference.
2. Fit differential loss, coupling or both alongside unison geometry.
3. Focus on the weaker attack or sustain window. Alternate the choice
   on successive cycles to check the other window.
4. Search the combined mechanical parameters from four starting paths.
5. Check a further joint search, penalizing the larger deterioration on
   the two training velocities when the preceding generalization gap is
   large or its mean missed the reference.

Intermediate improvements can accumulate on an experimental branch.
The controller selects one complete checkpoint from the current or
previous cycle, never individual winners from withheld keys. It excludes
rounds that failed any safety or regression guard. Only promoted
checkpoints change the comparison reference. Development measurements
therefore influence later hypotheses. They cannot establish independent
generalization or perceptual quality.

The ambitious goal is mean normalized spectral distance at most 0.25,
median fundamental peak error at most 3 cents, median decay error at most
3 dB and maximum measured energy excess at most 10⁻¹⁰ J. The earlier
five-rejection and 18-round stops would prevent continued investigation.
This overnight run instead used the server time window with a margin for
the next round and cleanup. The implementation also caps a run at 99
challengers. Only a promoted result can meet the goal.

## Reproduction

From the repository root, check the measurement archive without private
recordings or fitted coefficients.

```sh
study=internal/study/prediction
go test -count=1 -run 'Bridge|Campaign|Reaction|Gradient|Fit' \
  "./$study" "./$study/physical" "./$study/radiation"
```

For a new run, prepare a private input directory as in the
[hammer study](action-loop.md#reproduce) through `TestActionPrepare`.
Use a fresh directory containing that `input.gob` only. Keep the
recordings local. Build the binary for the worker and set `BRIDGE_UNTIL`
to a future RFC 3339 timestamp if there is a machine deadline.

```sh
CGO_ENABLED=0 go test -c -o "$work/fit.test" "./$study"
GOMAXPROCS=64 GOMEMLIMIT=35GiB GOGC=120 BRIDGE_RUN="$work" BRIDGE_LIMIT=99 \
  "$work/fit.test" -test.v -test.timeout=4h -test.run='^TestBridgeLoop$'
```

Set `BRIDGE_LIMIT` to the last round of the archived ledger to reproduce
the same budget. Repeat the worker command to resume. Each atomic
checkpoint checks the protocol, inputs, preceding digest, proposal
and promotion decision. Keep private checkpoints on trusted machines.
For full training and withheld replay use the original architecture.
Then generate the numerical summaries. The ablation assumes that
round 11 compared the wire search to round 6 as in this run. The
layout and shared-board controls use round 31. Allow about an hour for
the complete local replay and diagnostic runs. A shared fit can require
more than 3 GiB of RAM.

```sh
BRIDGE_RUN="$work" BRIDGE_REPLAY=1 BRIDGE_REPORT="$work" \
BRIDGE_ABLATION="$work" BRIDGE_RESIDUAL="$work" BRIDGE_TIMING="$work" \
BRIDGE_TRANSFER="$work" BRIDGE_SHARED="$work" \
BRIDGE_LAYOUT="$work" BRIDGE_FLOOR="$work" REACTION_PROBE="$work" \
  GOMAXPROCS=7 GOMEMLIMIT=3450MiB go test -count=1 -timeout=2h -run '^Test(Bridge|Reaction)' "./$study"
go run ./cmd/studies prediction campaign-report "$work"
```
