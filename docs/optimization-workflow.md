# Optimization Workflow: Systematic Piano Fitting

This workflow optimizes shared presets and impulse responses against a reference. For per-key fits and chord tests, see the [model guide](README.md#how-the-fits-evolved).

## Goal

Get progressively closer to a reference recording without regressions, using alternating optimization stages with different knob groups via `pianolab fit preset`.

## Architecture Overview

`pianolab fit preset` optimizes different parameter groups selected via `--optimize`:

| Groups                      | What it optimizes                                                     | IR handling                           |
| --------------------------- | --------------------------------------------------------------------- | ------------------------------------- |
| `piano,mix`                 | Piano synthesis knobs (hammer, unison, per-note, output gain, IR mix) | Fixed IR loaded from preset           |
| `coupling`                  | Five physical coupling knobs shared across notes                      | Fixed IR loaded from preset           |
| `body-ir,mix`               | Body IR synthesis knobs + mix levels                                  | Generates mono body IR per eval       |
| `body-ir,room-ir,mix`       | Body + room IR synthesis knobs + mix                                  | Generates body + room IRs per eval    |
| `piano,body-ir,room-ir,mix` | Piano, body, room and mix with fixed inter-note coupling              | Generates IRs + optimizes piano knobs |

The idea: alternate between piano-only and IR stages so each builds on the previous best result.

`--body-transfer path/to/body-modal-transfer.json` selects the offline
structural body tier for any run. The artifact is loaded and validated once.
When `body-ir` is optimized, its geometry, eigenfrequencies and signed residues
stay fixed; the body group contains only `body_transfer_gain`,
`body_loss_scale`, `body_duration` and `body_fadeout`. Omitting the flag keeps
the existing analytical rectangular body knobs and results unchanged. A run
using a transfer still requires `--output-ir`, because the fitted mono IR and
its preset path are part of the reproducible output.

### Key flags

- `--no-resonance`: Disables the resonance engine during optimization. Use for stages 1-3 to avoid the CPU cost of sympathetic resonance (27x speedup). Only enable resonance for final polish stages.
  It is a fitting-speed knob, not a model change: the written preset keeps the
  input preset's own `resonance_enabled`, so a staged pipeline never hands the
  next stage a preset with resonance permanently switched off. `pianolab fit preset-modal`
  accepts the same flag with the same semantics — there it silences resonance on
  both sides of the match, the DWG references and the modal candidates alike.
- `--cpuprofile <file>`: Write CPU profile for performance analysis.
- `--score-constraint <profile>:<max>`: A secondary-profile ceiling every
  candidate must respect. Repeatable, and completely inert unless given — with
  no constraint the search path is unchanged, which is what keeps every tracked
  report comparable. The candidate is rendered once and then compared a second
  time under the constrained profile (the same trick `--sweep` uses: the render
  dominates the per-evaluation cost, so an extra `analysis.CompareWithOptions`
  against the same buffer is nearly free). A breach replaces the aggregate with
  a large **finite** penalty ordered by the size of the breach — finite because
  mayfly v0.1.0 only sanitises `+Inf` on its initial population and would
  otherwise feed it into the MPMA weighted-median normalisation; ordered so the
  infeasible region still slopes back towards the feasible one. `--polish`
  honours it too, because the polish stage accepts a step only when the
  aggregate improves and a breaching step's aggregate is the penalty.
  The constrained compare is always **full-signal**, even when `--pass-window`
  narrows the primary score, so the ceiling stays comparable to
  `just distance-c4`. The run report records `score_constraints`,
  `constraint_rejections` and `best_constraint_scores` (the winner's score under
  every constrained profile) — all three are needed to audit the run. The gate
  (`assets/thresholds/*.json`) stays a separate post-hoc check.
  Two things happen at the very end of a constrained run. The winner's
  post-`--match-output-gain` re-render **re-measures every ceiling on that same
  render**, so `best_constraint_scores` always describes the preset that was
  actually written rather than the candidate as the search last saw it. Under
  the default `--decay-relative` that is a confirmation; under
  `--decay-relative=false` it is load-bearing, because there a louder render
  crosses the absolute stop threshold later and is scored over a longer window.
  The re-measurement is not counted as a rejection, and a breach found there
  leaves the reported primary score readable instead of replacing it with the
  search penalty. And a run that ends on a breaching candidate — the seed
  was infeasible and the budget found nothing feasible, or the post-match
  re-measurement pushed the winner over its ceiling — **exits non-zero**. The
  preset and the report are still written in that case, deliberately: they are
  the only evidence of what the run explored. The non-zero exit is what stops
  downstream tooling from treating a known-breaching preset as a result.
- `--gate-thresholds <path>` and `--metric-constraint <json_tag>:<max>`: The
  same fence as `--score-constraint`, but on the **raw** metrics rather than on
  a profile score. `--gate-thresholds assets/thresholds/c4.json` enforces every
  non-`null` entry of that file's `max` block on each candidate — the exact set
  `just gate-c4` enforces afterwards, resolved by the same code
  (`internal/gate`), so the search optimises inside the fence it is later
  measured against instead of discovering the breach at the end.
  `--metric-constraint` adds or overrides one ceiling ad hoc and is repeatable.
  Both default off, and with both empty the search path is unchanged.

  **Why a raw-metric fence has to exist at all.** `legacy-v1` **saturates** its
  spectral component: `clamp01` pins it at 1.0 for everything above
  `analysis.NormSpectral = 30.0`, and every preset in the repo measures 47.8-68.6
  dB. `spectral_rmse_db` therefore contributes a _constant_ to `legacy-v1`'s
  `score`, with no gradient — so a `--score-constraint legacy-v1:<floor>` cannot
  see the one metric that actually fails `just gate-c4`, and neither can the
  pass profiles that steer the search. The gate checks it as a raw dB value.
  It is a raw-metric problem, so the fix is a raw-metric constraint; the two
  flags are complementary, not alternatives.

  **One extra compare, not one per metric.** Every raw field of
  `analysis.Metrics` is profile-independent — the weights only ever enter
  `Score` and `Similarity` — so one comparison yields all of them. It cannot be
  an arbitrary comparison, because `score` _is_ a gated key in `c4.json` and
  `score` does depend on the weights: the constrained metrics come from an
  **unwindowed `legacy-v1`** compare of the same rendered buffer, the same
  comparison `just distance-c4` makes. A run that also carries a `legacy-v1`
  score constraint reuses that one comparison rather than repeating it.

  **The violation is relative.** A breach adds `got/max - 1` per metric, not
  `got - max`. Score violations live in `[0,1]` while a `spectral_rmse_db`
  violation is tens of dB, so a raw sum would let the dB metric own the entire
  penalty gradient. The ratio is scale-free: 10% over budget costs the same
  whether the budget is `0.569` or `62.3`. It folds into the same finite
  `constraintPenaltyBase + violation` aggregate the score constraints use, for
  the same mayfly reason, and a candidate breaching both kinds is charged both
  violations but counted as **one** rejection.

  **NaN cannot clear a fence.** `got > max` is false for `NaN`, and unlike
  `Score` — which `Sanitized()` maps to the worst case 1.0 — the raw dB fields
  carry no such mapping, so an unmeasurable render is tested explicitly and
  breaches. The winner's post-`--match-output-gain` re-render re-measures every
  raw ceiling too, is not counted as a rejection, leaves the reported primary
  score readable, and makes the run exit non-zero if it breaches — exactly as
  for the score ceilings. The report records `gate_thresholds`,
  `metric_constraints` and `best_metric_values` alongside
  `constraint_rejections`. The path alone would not be enough: threshold files
  get re-baselined, so the enforced numbers are recorded with it.

- `--sweep`: Replaces the optimizer with a deterministic sensitivity + Pareto
  sweep over whatever knobs the current `--pass`/`--optimize` selection leaves
  active. It renders, measures, writes one JSON report and exits — no preset, no
  run report, no checkpoint, and no RNG anywhere (a fixed inclusive grid plus a
  Halton fill), so the report is reproducible from the flags alone.
- `--sweep-samples` / `--sweep-joint-evals` / `--sweep-joint-skip` /
  `--sweep-joint-max-dims` / `--sweep-profiles` / `--sweep-out`: inert unless
  `--sweep` is set. Every sample is scored under **all** requested profiles from
  one render, which is what makes a trade-off between two profiles measurable.
- In `--sweep` mode `--time-budget` and `--resume` are deliberately **ignored**
  (each prints a notice): a wall-clock cutoff would make the report
  irreproducible, and a stale checkpoint would silently move the baseline off
  `--preset`. For the same reason the optimizer-only flag validation is skipped
  in sweep mode: `--output-ir`, `--output-preset`, `--max-evals` and a positive
  `--time-budget` are not required, so `--sweep --optimize body-ir` runs without
  a dummy output IR and `--time-budget 0` is accepted rather than rejected.
- `constrained_best` is the lowest-primary sample that **strictly improves** the
  primary profile over the baseline **and** scores the secondary profile no
  worse than the baseline. Both halves are required: without the primary test a
  run in which every non-regressing sample is worse on the primary objective
  would still report a `constrained_best`, which reads as "a non-regressing
  improvement region exists". `constrained_count` is the plainer number of
  sampled points that hold the secondary line, improvement or not.

## Workflow

### Start a clean run

Use a fresh output directory to keep old artifacts available for comparison.

```bash
just fit-c4-stages 600 "$(mktemp -d)"
```

The recipe defaults to `out/stages`. Each stage has its own work directory
and disables resume. When running `pianolab fit preset` directly, pass `--resume=false`
to ignore knob snapshots from earlier renderer or parameter versions.
Each search uses `--fixed-render` to hold velocity at 118 and release at
3.5 seconds. Presets cannot store these two controls. The joint search
also enforces the raw spectral ceiling because the legacy score stops
penalizing spectral differences above 30 dB.
A body-only fit preserves the fixed room path through rendering and export.
A room-only fit likewise keeps the body.

```
Stage 1: --optimize=piano,mix         (piano knobs, default IR, no resonance)
    ↓ output preset
Stage 2: --optimize=body-ir,mix       (body IR, fixed piano from Stage 1, no resonance)
    ↓ output preset + body IR WAV
Stage 3: --optimize=piano,mix         (piano knobs, fixed body IR from Stage 2, no resonance)
    ↓ output preset (preserves body IR)
Stage 4: --optimize=piano,body-ir,room-ir,mix  (joint optimization)
    ↓ output preset + body IR WAV + room IR WAV
Stage 5: --optimize=piano,mix         (final polish with dual IR)
    ↓ final preset
```

Each stage's output preset becomes the next stage's input. Preset fields carry forward. The joint stage initializes the IR generators from their synthesis defaults. Its warm start seeds subsequent swarms from the best joint candidate.

### Stage 1: Initial Piano Fit

Optimize piano synthesis against reference with the default IR.

```bash
go run --tags asm ./cmd/pianolab fit preset --overwrite \
    --fixed-render \
    --reference reference/c4.wav \
    --preset assets/presets/default.json \
    --output-preset out/stages/stage1.json \
    --optimize piano,mix \
    --no-resonance \
    --note 60 \
    --time-budget 600 \
    --max-evals 5000 \
    --workers auto --resume=false
```

**What this does:** Finds best hammer parameters, per-note tuning (loss, inharmonicity, strike position), output gain, and IR mix levels using the default IR. Resonance is disabled for speed.

### Stage 2: Body IR Fit

Optimize a short mono body IR using the piano knobs from Stage 1.

```bash
go run --tags asm ./cmd/pianolab fit preset --overwrite \
    --fixed-render \
    --reference reference/c4.wav \
    --preset out/stages/stage1.json \
    --output-preset out/stages/stage2.json \
    --output-ir out/stages/stage2-ir.wav \
    --optimize body-ir,mix \
    --no-resonance \
    --note 60 \
    --time-budget 600 \
    --max-evals 2000 \
    --workers auto \
    --resume=false
```

**What this does:** Synthesizes body coloration IR (short, mono) while keeping piano knobs fixed from Stage 1.

Generate a structural transfer from a soundboard model with the pinned
`algo-pde` v0.3.0 producer, then pass the cached artifact to the fitter:

```bash
just generate-body-transfer \
    model=path/to/soundboard.json \
    output=out/body-modal-transfer.json

go run --tags asm ./cmd/pianolab fit preset --overwrite \
    --fixed-render \
    --reference reference/c4.wav \
    --preset out/stages/stage1.json \
    --output-preset out/stages/stage2.json \
    --output-ir out/stages/stage2-ir.wav \
    --optimize body-ir,mix \
    --body-transfer out/body-modal-transfer.json
```

The recipe runs `github.com/cwbudde/algo-pde/cmd/plate-modes` from the
`algo-pde v0.3.0` module required by `go.mod`. Structural data still crosses
the runtime boundary through the strict `body-modal-transfer-v1` JSON schema;
the eigensolver is never called during fitting.

The run report records the transfer path, model SHA-256, bridge source ID and
the applied gain/loss/duration/fade controls. The artifact is never reloaded or
re-solved during candidate evaluation.

### Stage 3: Refine Piano with Body IR

Re-optimize piano knobs now that we have a better body IR.

```bash
go run --tags asm ./cmd/pianolab fit preset --overwrite \
    --fixed-render \
    --reference reference/c4.wav \
    --preset out/stages/stage2.json \
    --output-preset out/stages/stage3.json \
    --optimize piano,mix \
    --no-resonance \
    --note 60 \
    --time-budget 600 \
    --max-evals 5000 \
    --workers auto \
    --resume=false
```

**What this does:** The body IR changes the tonal character, so piano knobs that were optimal with the default IR may no longer be optimal. This stage re-tunes them.

### Stage 4: Joint IR + Piano Refinement

Joint optimization of both IR synthesis and piano parameters.

```bash
go run --tags asm ./cmd/pianolab fit preset --overwrite \
    --fixed-render \
    --reference reference/c4.wav \
    --preset out/stages/stage3.json \
    --output-preset out/stages/stage4.json \
    --metric-constraint spectral_rmse_db:30.5152 \
    --mayfly-warm-start \
    --output-ir out/stages/stage4-ir.wav \
    --optimize piano,body-ir,room-ir,mix \
    --note 60 \
    --time-budget 600 \
    --max-evals 3000 \
    --workers auto \
    --resume=false
```

**What this does:** Jointly optimizes IR synthesis AND piano knobs (30 knobs total). This can find interactions between IR shape and piano parameters that alternating stages miss. Give it more time since the search space is larger.

### Stage 5: Final Polish

One more piano-only pass to fine-tune with the joint-optimized IR.

```bash
go run --tags asm ./cmd/pianolab fit preset --overwrite \
    --fixed-render \
    --reference reference/c4.wav \
    --preset out/stages/stage4.json \
    --output-preset out/stages/final.json \
    --optimize piano,mix \
    --note 60 \
    --time-budget 300 \
    --max-evals 5000 \
    --workers auto \
    --resume=false
```

## Local C4 refinement with CMA-ES

The [five-seed comparison](optimizer-audit.md#c4-local-optimization-december-13-2026)
favored `--search cma-sep` for the local piano and mix fit. Full and
block covariance are available via `cma` and `cma-block`. The general
default stays Mayfly DESMA. The optimizer benchmark used the existing
local `out/stages-20261213/refined.json` and its stage 2 body WAV.
Use fresh paths for new runs. These are local experiments, with no change
to the shipped presets or thresholds.

From the repository root, the following Bash commands reproduce the two
starting points and the two final fits with the local recording and
December 13 starting preset present. For the other benchmark cells,
substitute the seed and search flags in the first two calls. The Mayfly
arms all use warm starts. All fits keep resonance on.

```bash
export GOMAXPROCS=1
start=out/stages-20261213/refined.json
knobs=$(jq -r '.best_knobs | keys | join(",")' "$start.report.json")
dir=$(mktemp -d)
go build -tags asm -o "$dir/pianolab" ./cmd/pianolab
fit_c4_local() {
    local input=$1 name=$2 seed=$3
    shift 3
    "$dir/pianolab" fit preset --overwrite --preset "$input" --output-preset "$dir/$name.json" \
        --work-dir "$dir/$name" --resume=false --fixed-render --optimize piano,mix \
        --seed "$seed" --workers 1 --time-budget 3600 --checkpoint-every 0 \
        --gate-thresholds assets/thresholds/c4.json "$@"
}
fit_c4_local "$start" sep 43 --search cma-sep --max-evals 600
fit_c4_local "$start" mpma 43 --mayfly-variant mpma --mayfly-warm-start --max-evals 600
for pair in sep-82 mpma-77; do
    fit_c4_local "$dir/${pair%-*}.json" "$pair" "${pair#*-}" \
        --search cma-sep --max-evals 1500 --polish --polish-evals 720 \
        --polish-rounds 24 --polish-step 0.002 --polish-min-step 0.000025 \
        --polish-knobs "$knobs" --metric-constraint spectral_rmse_db:22.11846 \
        --metric-constraint attack_rise_diff_ms:7.35
    just gate-c4 "preset=$dir/$pair.json"
done
```

The refinement used seeds 60–83. Remainders 0, 1 and 2 modulo three
started from the incumbent, separable CMA-ES seed 43 and MPMA seed 43
respectively. The extra bounds held spectral and attack errors close to
or below the incumbent. Sixteen exports passed all seven limits. Eight
failed the experiment's stricter criteria. The fitter writes the preset
and returns a failure for an infeasible result, including MPMA-started
seed 77. Replay it separately to check the original five limits.

| Export                            | Legacy score | Spectral dB |  Time RMSE | Rise error ms |
| --------------------------------- | -----------: | ----------: | ---------: | ------------: |
| Incumbent                         |     0.418230 |     22.1185 | 0.10201403 |          7.35 |
| Seed 82, best under extra limits  |     0.413982 |     22.0530 | 0.10249993 |          3.77 |
| Seed 77, best under original gate |     0.413098 |     21.5417 | 0.10249438 |          7.45 |

Both exports passed independent assembly and pure Go replays. Seed 82
has only about 0.00000007 time RMSE margin. Seed 77 missed the additional
attack ceiling by 0.10 ms. Neither meets the 4.9 targets. Local presets
and listening WAVs are in `out/finetune/cma-sep-{77,82}.{json,wav}`.
Keep the relative path to `out/stages-20261213/stage2-ir-body.wav`
when loading either preset.

## C4 pipeline replay, December 2026

The run used `just fit-c4-stages 600` with a fresh output directory and
the default seed 1. The time limit applies separately to each stage.
Parallel workers can finish in a different order between runs. The
first three stages disable resonance during search. All replay columns
use the exported WAVs and presets with resonance restored at 48 kHz,
MIDI 60, velocity 118 and note-off at 3.5 s. The search column is the
optimizer's in-memory score. Stage 4 changes slightly on export because
the synthesized stereo room is serialized to WAV.

| Stage | Evaluations | Search | Replay legacy-v1 | Spectral dB | Time RMSE | Envelope dB | Decay error dB/s |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Shipped gate | — | — | 0.483714 | 28.255 | 0.094978 | 9.503 | 2.134 |
| 1 Piano and mix | 5,000 | 0.469746 | 0.469418 | 27.148 | 0.075878 | 11.424 | 3.117 |
| 2 Kirchhoff body and mix | 2,000 | 0.474613 | 0.474017 | 23.985 | 0.099780 | 12.395 | 2.971 |
| 3 Piano and mix | 5,000 | 0.415283 | 0.415113 | 22.260 | 0.107503 | 7.247 | 0.830 |
| 4 Joint, warm start | 2,346 | 0.505308 | 0.506947 | 26.818 | 0.087228 | 13.729 | 5.249 |
| 5 Piano and mix | 3,563 | 0.483890 | 0.483890 | 33.425 | 0.085791 | 9.640 | 0.162 |
| 3 with all five constraints | 368 | 0.433209 | 0.433209 | 23.647 | 0.10249995 | 8.803 | 0.101 |

The joint search rejected 457 candidates for exceeding 30.5152 dB.
The final polish improved the joint score but failed the spectral gate.
Stage 3 improved spectral and envelope error but exceeded the time limit
of 0.1025. A constrained coordinate search on the stage 3 preset found
86 improvements over 367 trials following the initial evaluation. It
ran to its round limit. Assembly and pure Go replays both passed, but
time RMSE had less than 0.00000006 of margin. Rise error increased from
0.68 to 3.76 ms. Keep the existing gate preset and thresholds.

To reproduce the constrained check, set `dir` to the stage output directory.

```bash
go run -tags asm ./cmd/pianolab fit preset --overwrite --reference reference/c4.wav \
    --preset "$dir/stage3.json" --output-preset "$dir/constrained.json" \
    --work-dir "$dir/constrained" --resume=false --fixed-render \
    --optimize piano,mix --polish-only --polish-evals 400 --polish-rounds 12 \
    --polish-step 0.02 --polish-min-step 0.00025 \
    --polish-knobs "$(jq -r '.best_knobs | keys | join(",")' "$dir/stage3.json.report.json")" \
    --gate-thresholds assets/thresholds/c4.json --time-budget 1800
just gate-c4 "preset=$dir/constrained.json"
```

The two targets remain open. To locate the spectral error, split the
weighted squared differences in `spectralRMSEDBMulti` at 22,050 Hz,
the Nyquist frequency of the original 44.1 kHz recording. Divide each
sum by the full bin count and total window weight before taking the
square root. The stage 3 contributions below and above this boundary
are 17.59 and 13.65 dB respectively. They combine in quadrature to
22.26 dB. Both contributions separately exceed 10 dB. The gate uses
the full spectrum throughout.

## Preventing Regressions

### The automatic gate: `just gate-c4`

`pianolab diagnose piano-distance --thresholds <file>` compares a rendered candidate against
the reference and checks the resulting metrics against a calibrated threshold
file. It exits `0` on pass and `2` on breach, so it works as a CI/pre-commit
gate. `just gate-c4` wraps it with the canonical C4 render settings:

```bash
just gate-c4
# gate: PASS 5 enforced metrics within thresholds
# gate: worst headroom decay_diff_db_per_s 3.18/3.45 (92% of budget used)
```

On a breach it names the metric and the overshoot on stderr:

```
gate: FAIL time_rmse=0.13 > max 0.12 (+8.9%)
gate: 1 of 5 enforced metrics breached
```

`gate-c4` is part of the `ci` recipe. It is deliberately **not** part of
`.github/workflows/ci.yml`: `reference/c4.wav` is gitignored (`.gitignore` has a
blanket `*.wav` with only `!assets/ir/*.wav`), so CI has no reference to gate
against. For the same reason the recipe **skips with exit 0** when the reference
file is missing, which keeps `just ci` green on a fresh clone.

The headroom line is the part that earns its keep on a _passing_ run: a metric
drifting from 70% to 97% of budget is a regression in progress, and you want to
see it before it trips.

### The threshold file

`assets/thresholds/c4.json` holds the caps under a `max` block plus a `recorded`
block documenting when, against what, and with which render settings the values
were measured.

- A **number** is enforced.
- **`null`** means _not yet calibrated_: the metric is listed so its existence is
  visible, but it is not enforced. Calibrating one later is a one-line diff, not
  a new file.
- An **unknown key is an error**. The gate resolves metric names by reflecting
  over the JSON tags of `analysis.Metrics`, so any new `float64` metric becomes
  gateable with no code change — and a typo cannot silently disable a cap.
  `TestMetricsByJSONTagCoversAllFloatFields` keeps that mapping complete.

Currently enforced: `score`, `time_rmse`, `envelope_rmse_db`,
`spectral_rmse_db`, `decay_diff_db_per_s`. The six newer metrics
(`partial_level_rmse_db`, `partial_freq_rmse_cents`, `tristimulus_distance`,
`attack_rise_diff_ms`, `attack_centroid_rmse_oct`,
`decay_segment_rmse_db_per_s`) are present as `null` pending calibration.

The [double-decay revoice](double-decay-fit.md) tightened all five
limits with at most 8% headroom. The gate checks raw spectral error.
At 28.255 dB the revised preset also falls below the frozen 30 dB
`legacy-v1` clamp. Four of the twelve calibration renders still reach that
clamp. The other scoring profiles use the December 45 dB scale, which
covers all twelve. See [the audit](optimizer-audit.md#renderer-and-search-update).

> **Recorded scores are comparable only within a renderer/metric generation.**
> `analysis/distance.go` changed six times between 2026-02-14 and 2026-08-16
> (phase detection, normalisation), so numbers written into older
> `*.report.json` files were produced by a different metric implementation.
> Separately, every fix to the renderer changes every render: the DWG
> treble-collapse fix (#14), the resonator normalisation, the relative auto-stop,
> the per-sample resonance loop and the unison coupling fix all did. A number
> measured before any of them describes a different synthesizer.
> Re-measure rather than compare across such a boundary; the current reference is
> `just gate-c4` against `assets/thresholds/c4.json`.

> **Historical resonance sensitivity.** On the August renderer the
> whole range from 0 to 0.002 moves `spectral_rmse_db` by 1.2 dB, and the engine
> clamps at 0.00037 (`maxResonanceGain`) long before that. The large effect older
> notes describe was block-rate imaging masking the high band, not resonance.

### How the spectral metric is built

`spectral_rmse_db` samples up to 8 windows across the aligned signal. The
reference's RMS envelope splits it into attack, sustain and decay, weighted 40%,
35% and 25%. The same windows also give the ungated per-band values
`spectral_low_rmse_db` (0-500 Hz), `spectral_mid_rmse_db` (500 Hz-2 kHz) and
`spectral_high_rmse_db` (2 kHz and up), printed by `piano-distance`,
`spectral-compare` and `pianolab fit preset`.

### Inspecting one preset by time window and band

`pianolab diagnose spectral-compare` shows _where_ in time and frequency a preset is off, which
a single score cannot:

```bash
go run -tags asm ./cmd/pianolab diagnose spectral-compare \
    --reference reference/c4.wav \
    --preset assets/presets/fitted-c4-mayfly.json \
    --note 60 --velocity 118 --release-after 3.5 --sample-rate 48000
```

It prints peak and RMS levels, aligns the two signals, then gives a band table for
each of five windows: attack (0-20 ms), early (20-100 ms), sustain (100-500 ms),
decay (0.5-2 s) and late (2-4 s). Bands with more than 15 dB RMSE are marked
`<<<`. The optimizer's own metrics follow at the end. The level gap in the header
is worth a look first: a large one points at the signal chain, not at timbre.

### Per-stage manual check

To compare stages against each other by hand:

```bash
for stage in stage1 stage2 stage3 stage4 final; do
    just gate-c4 "preset=out/stages/${stage}.json"
done
```

If a stage regresses, discard it and re-run with a different seed or a longer
budget. The previous stage's output is always intact.

### Why regressions can happen

1. **Piano-only after IR change:** The new IR changes what's "optimal" for piano knobs. The optimizer explores from defaults, not from the previous best in the old IR space. The fix is ensuring `--preset` carries forward the previous piano knobs as starting points.

2. **Joint optimization (all groups):** Joint optimization has 30 dimensions. With limited budget, it may not find solutions as good as the separated stages. Use longer budgets for joint runs.

3. **Different mix knob semantics:** Legacy (`ir_wet_mix`) vs dual-IR (`body_dry`, `room_wet`) use different mix logic. A preset switching between formats can produce different audio even with "equivalent" values.

## The Polish Stage

`--polish` runs a deterministic coordinate-descent sweep after the Mayfly
search. `--polish-only` skips the search entirely and runs only the sweep;
paired with `--resume` it is the standard **finishing move** on an existing
best:

```bash
go run -tags asm ./cmd/pianolab fit preset --overwrite \
    --reference reference/c4.wav \
    --preset out/stages/final.json \
    --output-preset out/stages/final.json \
    --polish-only --resume \
    --polish-evals 200
```

Properties worth relying on:

- **It cannot regress.** A coordinate step is accepted only when it improves the
  score, so the output is never worse than the input.
- **It is deterministic.** Same input, same knobs, same result — unlike the
  seeded-but-stochastic Mayfly rounds.
- **It has a hard eval budget** (`--polish-evals`, default 200), so it costs a
  bounded amount of wall time.

Tuning knobs: `--polish-knobs` (default
`render.velocity,render.release_after,hammer_initial_velocity_scale`),
`--polish-rounds`, `--polish-step`, `--polish-shrink`, `--polish-min-step`. When
none of the default polish knobs are active for the current `--optimize`/`--pass`
selection, polish disables itself with a message rather than erroring.

`output_gain` is deliberately absent from the default polish knobs — see below.

### Output gain is solved, not searched

`analysis.Compare` RMS-normalises both signals before scoring, and — since
2026-08-22 — the render auto-stop is taken relative to the render's own running
peak rather than to full scale, so the render LENGTH no longer depends on the
absolute level either. Together those two make `output_gain`
**score-invariant**: searching it burns budget on a perfectly flat dimension.
`--match-output-gain` (default on) therefore drops the knob from the searched
dimensions entirely and solves it in closed form after the search, so the
written preset lands at the right absolute level without ever having been
optimized for it. Because it is no longer a knob, the match is also free of the
`[0.01, 5.0]` search bounds and can reach whatever level the reference actually
needs.

Both halves are load-bearing and both are tested.
`TestOutputGainIsScoreInvariant` covers the analysis stage;
`TestOutputGainDoesNotMoveTheScoreThroughRenderLength`
(`internal/lab/fit/dwg/gain_invariance_test.go`) covers the render length, and it fails
against the pre-2026-08-22 absolute auto-stop. Before that change the claim was
simply false: a louder render crossed the absolute −90 dBFS threshold later,
produced a longer candidate and scored differently — measured on one fitted
preset, same knobs otherwise, `output_gain` 7.096 scored 0.5208 and 1.357 scored
0.5061.

`--decay-relative=false` (in `pianolab fit preset`, `piano-distance`, `pianolab fit preset-modal`
and `pianolab render preset`) restores the absolute threshold, so any number measured
before the change can be reproduced exactly. It also restores the
level-dependence, so do not use it while comparing candidates rendered at
different output gains.

Pass `--match-output-gain=false` to get the old behaviour: `output_gain` returns
to the knob set and is searched like any other dimension. Reports written in
either mode resume into the other, since resume matches knobs by name.

## Per-Aspect Passes

A pass does two things: it restricts which knobs may move, on top of whatever
`--optimize` selected, and it scores with the weighting profile that describes
the aspect being fitted. Everything else keeps its value from the input preset.
`--pass-window start:end` (seconds) additionally narrows the comparison to a
time window.

Both halves are needed. Restricting the knobs without changing the objective
would let the optimizer spend the attack knobs on whatever the full-signal
legacy score happens to reward; changing the objective without restricting the
knobs would let it reach the same target through parameters that belong to a
different aspect.

| Pass            | Knobs it may move                                                                                           | Profile            | Typical window          |
| --------------- | ----------------------------------------------------------------------------------------------------------- | ------------------ | ----------------------- |
| `none`          | everything `--optimize` selected                                                                            | `legacy-v1`        | whole signal            |
| `attack`        | `hammer_*_scale`, `attack_noise_level`, `attack_noise_duration_ms`, `attack_noise_color`, `render.velocity` | `attack-v1`        | `--pass-window 0:0.35`  |
| `sustain`       | `per_note.*.loss`, `high_freq_damping`, `unison_detune_scale`, `unison_crossfeed`, `render.release_after`   | `decay-v1`         | whole signal            |
| `inharmonicity` | `per_note.*.inharmonicity`, `per_note.*.strike_position`, `unison_detune_scale`                             | `inharmonicity-v1` | `--pass-window 0.2:2.0` |

`--profile <name>` overrides the pass default and works with `--pass none` too,
so an unrestricted run can be scored with `balanced-v2`. An unknown name is an
error rather than a silent fallback. The profile a run used is recorded as
`score_profile` in its report; a report without that key is a `legacy-v1`
report, which is what every report written so far is.

The `sustain` pass deliberately gets **no** window: `decay-v1` weights the
segmented decay metric at 0.55 and its late segment measures out to 5 s, so
cutting the tail off would remove the very thing the pass is fitting.

`just fit-c4-passes` retains `attack.json` as its final artifact and measures
sustain separately. The inharmonicity pass is retired from this recipe.
Replaying the saved attack and inharmonicity outputs on the corrected renderer
(48 kHz, velocity 118, 3.5 s hold, historical zero bridge coupling) moved
partial frequency error from 35.835 to 34.642 cents, at a spectral cost of
23.314 to 28.475 dB and a legacy score regression from 0.4952 to 0.5301.
The standalone pass remains available for reproducing experiments.

```bash
# 1. Attack pass on the first 350 ms
go run -tags asm ./cmd/pianolab fit preset --overwrite \
    --preset out/stages/final.json --output-preset out/passes/attack.json \
    --pass attack --pass-window 0:0.35 --time-budget 180

# 2. Sustain pass, chained from the attack pass OUTPUT PRESET
go run -tags asm ./cmd/pianolab fit preset --overwrite \
    --preset out/passes/attack.json --output-preset out/passes/sustain.json \
    --pass sustain --time-budget 180 --resume=false
```

Two caveats that will bite otherwise:

- **Windowed pass scores are NOT comparable to full scores.** The window slices
  _both_ signals before `Compare`, so `trimLeadingSilence`, `normalizeRMS` and
  lag estimation all re-run inside the window. A pass score of 0.31 and a full
  score of 0.52 are measurements of different things. Judge a pass by re-running
  the full compare (`just gate-c4`) on its output preset, never by its own
  reported score.
- **Chain passes via `--preset`, not via `--resume`.** A pass run's report
  contains only _that pass's_ knobs under `best_knobs`. Resuming a later stage
  from a pass report alone would seed it with a partial knob set; feed the
  previous stage's **output preset** forward instead (and pass `--resume=false`).

### Measured results (2026-08-22, 180 s per pass, from `fitted-c4-mayfly.json`)

> **Stale baseline, kept for the relative comparison.** The `0.5330` in the
> table below is `fitted-c4-mayfly.json` on the pre-#26 renderer. That preset
> then moved to `0.5249` with the `noteResonator` normalisation (#26) and was
> re-fitted on 2026-08-22 to **`0.5182`** — see
> "[Deterministic sweep chain](#deterministic-sweep-chain-how-the-2026-08-22-c4-re-fit-was-done)"
> below. The pass numbers here stay useful as a _relative_ comparison between
> passes; do not quote them against the current gate.

Re-measured on the post-#14 renderer under `analysis.CalibratedNorms()`. Judged
the only honest way — by re-running the full `legacy-v1` compare on each pass's
output preset, so the column is comparable across passes and against the C4
baseline:

| Stage                            | legacy score | what its own profile did                |
| -------------------------------- | ------------ | --------------------------------------- |
| baseline (`fitted-c4-mayfly`)    | 0.5330       | —                                       |
| after `attack`                   | **0.5214**   | attack centroid 0.545 → 0.130 oct       |
| after `attack` → `inharmonicity` | 0.5234       | partial-freq RMSE unmoved at 36.6 cents |
| `sustain`, chained from `attack` | 0.5436       | decay diff 5.2 → 2.8 dB/s               |

The `attack` pass is still the only net win, and it is now a bigger one: at
0.5214 it beats the tracked C4 gate baseline and clears every threshold in
`assets/thresholds/c4.json`. That is an improvement over the fitting baseline,
not over the preset users receive — `pianolab render preset` still defaults to
`assets/presets/default.json`.

**The `sustain` pass still regresses, and the earlier explanation was only half
right.** The old diagnosis was that `NormSpectral = 30.0` was saturated, so
`decay-v1` could not see a spectral degradation and had no restoring force
against it. `decay-v1` now uses `CalibratedNorms()` with `Spectral = 80.0`, that
blind spot is genuinely gone — and the pass makes the same trade anyway. It buys
decay diff (5.2 → 2.8 dB/s) and envelope (10.1 → 9.3 dB), and pays with time
RMSE (0.0978 → 0.1299), spectral (51.7 → 56.0 dB) and partial level (11.3 → 19.0
dB). The time RMSE alone breaches the gate's `0.112`, so the result could not
ship regardless of the score.

Treat that as an **observed trade-off under this search**, not as a proven
limitation of the string model. What the run actually establishes is narrower
than it first looks: one 180 s stochastic search, one seed, one strategy, over
the restricted sustain knob set, found no candidate that improves decay without
costing spectrum and time. A different budget, seed, search strategy or a wider
knob surface could still find one, so "the model cannot do it" is not yet
supported.

Keep the pass out of the chain on the evidence — but the sweep below shows the
trade-off is **not** a property of the sustain box. A non-regressing region
exists; the 180 s stochastic search simply did not land in it.

Run `inharmonicity` from the attack-pass preset rather than the sustain-pass
preset. Done that way it is very slightly negative (0.5214 → 0.5234) and leaves
partial-frequency RMSE at 36.6 cents. Its three knobs simply have too little
leverage at C4 — which is why the recipe's chained artifact is marginally worse
than the attack pass on its own.

### Sensitivity and Pareto sweep over the sustain knobs

```bash
just sweep-sustain-c4
# equivalently:
#   go run ./cmd/pianolab fit preset --overwrite --sweep --pass sustain \
#       --preset out/passes/attack.json --reference reference/c4.wav \
#       --sweep-out out/sweep/sustain-note60.json \
#       --sweep-samples 9 --sweep-joint-evals 2048 --workers auto \
#       --note 60 --velocity 118 --release-after 3.5 --sample-rate 48000 \
#       --decay-dbfs -90 --decay-hold-blocks 6 --min-duration 2.0 --max-duration 30
```

2093 evaluations in 199 s on a 12-core box (~10.5 evals/s): one baseline, a
9-point one-at-a-time scan of each of the five sustain knobs, and 2048 Halton
points filling the 5-D box (primes 2/3/5/7/11, index offset 64). Every sample is
rendered once at the **final** settings `just distance-c4` uses and then scored
twice, under `decay-v1` and under `legacy-v1`, so the `legacy-v1` column is
directly comparable to the table above.

**Baseline** (`out/passes/attack.json`, note 60, velocity 118, release-after
3.5 s): `decay-v1 = 0.4380`, `legacy-v1 = 0.5189`, time RMSE `0.0958`, envelope
`10.15` dB, spectral `51.95` dB, decay diff `5.16` dB/s. That `legacy-v1` is
byte-identical to what `just distance-c4` reports on the same preset, which is
the sweep's correctness check. (It is `0.5189`, not the `0.5214` quoted in the
table above: the attack pass is stochastic, and the `out/passes/attack.json`
this sweep ran against is a different run of the same recipe. The comparison
here is always sweep-baseline against sweep-sample, so nothing depends on which
attack run is on disk.)

| knob                   | range            | `decay-v1` span | `legacy-v1` span | argmin (`decay-v1`) | monotonic |
| ---------------------- | ---------------- | --------------- | ---------------- | ------------------- | --------- |
| `high_freq_damping`    | [0, 0.6]         | 0.0605          | 0.1212           | 0.225               | no        |
| `unison_detune_scale`  | [0, 2]           | 0.1455          | 0.0334           | 1.00                | no        |
| `unison_crossfeed`     | [0, 0.005]       | 0.0619          | 0.0506           | 0.004375            | no        |
| `per_note.60.loss`     | [0.985, 0.99995] | 0.4568          | 0.3012           | 0.994344            | no        |
| `render.release_after` | [0.2, 3.5]       | 0.5620          | 0.3268           | 3.5                 | yes       |

`per_note.60.loss` and `render.release_after` dominate both objectives — they
are the knobs that decide how much tail exists at all. `unison_detune_scale` is
the interesting one: it moves `decay-v1` four times as far as it moves
`legacy-v1`, which is exactly the shape a knob needs to buy decay cheaply.

Pareto front on (`decay-v1`, `legacy-v1`), both minimised — 7 points:

| index | `decay-v1` | `legacy-v1` | time RMSE | stage                     |
| ----- | ---------- | ----------- | --------- | ------------------------- |
| 419   | 0.3230     | 0.5521      | 0.1405    | joint                     |
| 14    | 0.3273     | 0.5264      | 0.0933    | OAT `unison_detune_scale` |
| 650   | 0.3298     | 0.5237      | 0.1146    | joint                     |
| 17    | 0.3508     | **0.5141**  | 0.0947    | OAT `unison_detune_scale` |
| 1244  | 0.3765     | 0.5123      | 0.0989    | joint                     |
| 26    | 0.4143     | 0.5003      | 0.0982    | OAT `unison_crossfeed`    |
| 34    | 0.4404     | 0.4979      | 0.1002    | OAT `per_note.60.loss`    |

**`constrained_best` = sample #17, `constrained_count` = 22 of 2092.** Twenty-two
sampled points score `legacy-v1` no worse than the baseline; the best of those
that also improve `decay-v1` is #17, which changes exactly **one** knob:

```
unison_detune_scale 0.7743 -> 1.75    (everything else at baseline)
decay-v1   0.4380 -> 0.3508
legacy-v1  0.5189 -> 0.5141
time RMSE  0.0958 -> 0.0947     (gate cap 0.112: clears it)
envelope   10.15  -> 9.77 dB
spectral   51.95  -> 49.02 dB
decay segment RMSE 14.55 -> 10.16 dB/s
```

Confirmed independently: writing that preset out and running `just distance-c4`
on it reports `0.5141`, the same number the sweep recorded. Twelve of the 22
qualifying points improve `decay-v1` **and** keep time RMSE under the gate's
`0.112`, so this is a region, not a single lucky sample.

**What this licenses, and what it does not.** Across 2048 low-discrepancy
samples of the 5-D sustain box plus a 45-point one-at-a-time scan, all at final
render settings, there exists a non-empty region that improves `decay-v1`
without regressing `legacy-v1` — so the sustain pass's regression is a property
of _that search_, not of the sustain knob set and not of the string model. It
does **not** say the region is large (22 of 2092 samples, ~1%), that the
improvement is big (`legacy-v1` moves by 0.005), or that a constrained re-fit
will find something better than #17. 2048 samples in 5-D is only ~4.6 effective
grid levels per axis, so the region's true shape is undersampled.

The follow-up is therefore a **constrained re-fit**, not string-model work: re-run
`--pass sustain` with a `legacy-v1` floor, or simply start it from the #17
neighbourhood, and judge it with `just gate-c4` as always.

### Constrained sustain re-fit (2026-08-22)

```bash
# out/passes/attack-sample17.json is out/passes/attack.json with
# unison_detune_scale = 1.75, i.e. sweep sample #17.
just fit-sustain-constrained-c4
# equivalently:
#   go run -tags asm ./cmd/pianolab fit preset --overwrite --pass sustain \
#       --preset out/passes/attack-sample17.json --reference reference/c4.wav \
#       --output-preset out/passes/sustain-constrained.json \
#       --score-constraint legacy-v1:0.5183 \
#       --gate-thresholds assets/thresholds/c4.json \
#       --note 60 --velocity 118 --release-after 3.5 --sample-rate 48000 \
#       --time-budget 180 --workers auto --seed 1 --resume=false
```

The `--gate-thresholds` half arrived on 2026-08-22; the runs in the table below
it predate it and were fenced by the floor alone. See
"Constraining what the gate measures" at the end of this section.

**First, the renderer moved — twice.** Commits #23/#26/#29 landed after the
sweep above, and #30 then made the render auto-stop relative to the render's own
peak, which moves every score again. Re-measured on the post-#30 renderer,
sample #17 still behaves as the sweep described, only from a different origin:

| preset                        | `decay-v1` | `legacy-v1` |
| ----------------------------- | ---------- | ----------- |
| `attack.json` (sweep numbers) | 0.4380     | 0.5189      |
| `attack.json` (post-#30)      | **0.4948** | **0.5222**  |
| sample #17 (sweep numbers)    | 0.3508     | 0.5141      |
| sample #17 (post-#30)         | **0.3927** | **0.5183**  |

`pianolab fit preset`'s own `legacy-v1` agrees with `just distance-c4` to four decimals on
both presets, so the sweep and the fitter measure the same thing; the offset is
the renderer, not the tooling. The floor follows the seed, so it is `0.5183`
today, not the `0.5086` the pre-#30 runs used.

**The runs.** 180 s, seed 1, `--workers auto`, seeded from sample #17, floor set
to sample #17's own `legacy-v1` so the constraint forbids regressing the seed
rather than merely the pass baseline. ~95% of all evaluations are rejected by
the constraint, the same order as the ~1% feasible fraction the sweep measured,
now seen from inside the search. The seed itself sits right on the rounded floor
and can be reported as an opening breach; the ordered penalty carries the search
back into the feasible region within the first round.

Two runs on the post-#30 renderer, every number measured on the **written**
preset with `just distance-c4` / `just gate-c4` and a one-evaluation `pianolab fit preset`
probe for `decay-v1`:

| run                    | evals | rejected | `decay-v1` | `legacy-v1` | `just gate-c4`                      |
| ---------------------- | ----- | -------- | ---------- | ----------- | ----------------------------------- |
| baseline `attack.json` | —     | —        | 0.4948     | 0.5222      | —                                   |
| sample #17 (seed)      | —     | —        | 0.3927     | 0.5183      | —                                   |
| run 1                  | 2239  | 2137     | 0.3781     | 0.5130      | **FAIL** (`spectral_rmse_db` 63.29) |
| run 2                  | 2293  | 2186     | 0.3715     | 0.5175      | **FAIL** (`spectral_rmse_db` 65.50) |

Both runs hold the floor and improve the pass baseline on **both** axes, so the
constraint works exactly as designed. The gate is the part that does not
reproduce. Two pre-#30 runs failed the same way (`spectral_rmse_db` 61.88 and
63.77 against the then-61.00 cap), and the one 180 s run that ever passed —
`decay-v1 0.3625` / `legacy-v1 0.5024` at `spectral_rmse_db` 59.49 — got only
1364 evaluations out of its budget. The recipe is wall-clock budgeted and runs
parallel workers, so a faster machine spends the same 180 s on ~60% more
evaluations, converges further on `decay-v1`, and drives `spectral_rmse_db`
through the fence. Read the gate column as a property of the run's budget, not
of the method. Constraining what the gate actually measures is the missing
piece; re-running until a run passes is not. That piece is below.

**History: `--match-output-gain` used to move the score.** Until #30 the render
auto-stop was an absolute `-90 dBFS` threshold, so a louder render simply ran
longer and a different number of samples reached the comparison — the first
recorded constrained run scored `decay-v1 0.3533` / `legacy-v1 0.5002` in run
while its written preset scored `0.3625` / `0.5024`. That is why the winner's
constrained scores are measured on the post-match re-render: with
`--decay-relative=false` the effect is still live, and under the default
relative auto-stop the re-measurement simply confirms what the search saw (run 2
reported `legacy-v1` 0.5175 and `just distance-c4` measured 0.5175 on the
written preset).

A pre-#30 run with the floor at the pass baseline rather than at the seed landed
at `decay-v1 0.3164` / `legacy-v1 0.5124` and **failed** the gate on
`spectral_rmse_db` (64.46 > the then-61.00 cap). The floor choice is therefore
not cosmetic: constrain against the seed you actually started from.

The report at `out/sweep/sustain-note60.json` carries the full
`analysis.Metrics` and the per-profile `analysis.Components` breakdown of every
sample, so the gate constraint stays a post-hoc filter rather than something the
sweep has to know about:

```bash
jq '[.oat[],.joint[]] | map(select(.metrics.time_rmse <= 0.112)) | length' out/sweep/sustain-note60.json
```

One caveat baked into the tool: the sustain pass currently has an **empty**
window, so both profile scores are full-signal and comparable to
`just distance-c4`. If that ever changes, the scores become windowed and stop
being comparable to anything in this document. The report records `pass_window`
and the tool prints a warning when it is set.

### Constraining what the gate measures (2026-08-22)

The runs above name their own next step: fence the metric that actually fails,
rather than re-running until one passes. `--gate-thresholds` is that fence.
`just fit-sustain-constrained-c4` now passes `assets/thresholds/c4.json` to it
by default, on top of the unchanged `legacy-v1` floor.

Re-measured floor first, because a stale floor constrains nothing:
`just distance-c4 reference/c4.wav out/passes/attack-sample17.json ""` gives
`legacy-v1 0.518264` on the current renderer, so the recipe's `0.5183` default
still holds. Sample #17 itself clears the gate with almost nothing to spare —
`spectral_rmse_db` 60.90 against the 62.30 cap, 98% of budget.

Two 180 s runs, `--workers auto`, seeded from sample #17, floor `0.5183`, and
`--gate-thresholds assets/thresholds/c4.json`. Every figure is measured on the
**written** preset:

| run                       | evals | rejected | `decay-v1` | `legacy-v1` | `spectral_rmse_db` | `just gate-c4`                |
| ------------------------- | ----- | -------- | ---------- | ----------- | ------------------ | ----------------------------- |
| sample #17 (seed)         | —     | —        | 0.3927     | 0.5183      | 60.90              | PASS (98% of budget)          |
| seed 1, gated             | 2505  | 2433     | **0.3903** | **0.5092**  | 56.46              | **PASS** (91% of budget)      |
| seed 7, gated             | 2521  | 2437     | **0.3788** | **0.5106**  | 61.01              | **PASS** (98% of budget)      |
| seed 1, floor only (twin) | 2512  | 2367     | 0.3689     | 0.5180      | 65.64              | **FAIL** (`spectral_rmse_db`) |

The last row is the control, and it is the whole argument: same seed, same
budget, same machine, same floor — only the raw fence removed. It lands at
`spectral_rmse_db` 65.64, 5.4% past the cap, exactly the failure mode the two
earlier runs showed. With the fence, both seeds clear the gate, improve
`decay-v1` on the seed, and hold the floor with room to spare. A gate PASS is
now a property of the method rather than of how many evaluations the wall clock
happened to buy.

What it costs, honestly. The fence is **binding**, not slack: seed 7 finishes at
98% of the `spectral_rmse_db` budget and seed 1 at 91%, so the search is now
shaping itself against the fence and the un-gated metrics are where the payment
shows. Against sample #17, seed 7 moves `partial_level_rmse_db` 15.20 → 15.15,
`attack_centroid_rmse_oct` 0.178 → 0.110 and `decay_segment_rmse_db_per_s`
11.51 → 11.61, and pays `partial_freq_rmse_cents` 35.64 → 36.40. Seed 1 is the
worse trade of the two: `partial_level_rmse_db` 15.20 → 15.49,
`attack_centroid_rmse_oct` 0.178 → 0.243, `decay_segment_rmse_db_per_s`
11.51 → 12.49. Neither run's `decay-v1` gain over #17 is large — 0.0024 and
0.0139 — and this is two seeds on one machine, not a distribution.

Nothing was shipped from these runs and no threshold was touched. Promoting one
of them would mean replacing the tracked gate baseline preset and re-baselining
`assets/thresholds/c4.json` with it, which is a separate change with its own
evidence requirements — not something to fold into the commit that builds the
fence.

### First joint sweep over the attack knobs (2026-08-22)

This is a **measurement of the sweep tool**, not a claim about the attack pass:
nothing here was fitted, applied or gated. It is recorded because it is the
first `--sweep --pass attack` run with a joint stage that could execute at all —
before the base table was extended to 32 primes it aborted with
`halton: 9 dimensions exceed the 8-prime base table`.

```bash
go run ./cmd/pianolab fit preset --overwrite --sweep --pass attack \
    --preset out/passes/attack.json --reference reference/c4.wav \
    --sweep-out out/sweep/attack-note60.json \
    --sweep-samples 9 --sweep-joint-evals 2048 --workers auto \
    --note 60 --velocity 118 --release-after 3.5 --sample-rate 48000 \
    --decay-dbfs -90 --decay-hold-blocks 6 --min-duration 2.0 --max-duration 30
```

2130 evaluations, 0 errors, 342 s on a 12-core box: one baseline, a 9-point
one-at-a-time scan of each of the nine attack knobs, and 2048 Halton points
filling the **9-D** box (primes 2/3/5/7/11/13/17/19/23, index offset 64).
Baseline (`out/passes/attack.json`, note 60, velocity 118): `attack-v1 = 0.3923`,
`legacy-v1 = 0.5121`. The joint stage put 14 points on the (attack-v1,
legacy-v1) Pareto front and 1893 of 2129 sampled points held
`legacy-v1 <= baseline`; the constrained best was joint sample #1237 at
`attack-v1 = 0.3416`, `legacy-v1 = 0.5030`.

Read that as evidence the 9-D stage runs and produces a populated front, nothing
more. These numbers were measured on `main`'s renderer with its **absolute**
−90 dBFS auto-stop; any change to the auto-stop moves all of them.

## Two-machine sustain check (2026-12-12)

Reconstruct sample 17 from the historical attack output with
`unison_detune_scale=1.75` and `bridge_coupling=0`. Use the original room
IR. The corrected renderer gives legacy 0.50299060955 and decay 0.34996323.
The seed fails the previous envelope and decay fences at 14.167 dB and
7.578 dB/s. Freeze the pre-revoice gate for the comparison (time 0.109,
envelope 11.62, spectral 78.3, decay 4.19, score 0.568).

Run the same amd64 assembly build on both machines with two workers per
seed, seeds 1 through 5 in parallel, 180 seconds, 5000 evaluation cap,
`--pass sustain --score-constraint legacy-v1:0.50299061`, that gate file,
velocity 118, 48 kHz, release 3.5 s, resume off. The recording hashes matched.
The search used the December norms and corrected DESMA round budget.

| Seed | Local evals | Local decay | Laptop evals | Laptop decay |
|---|---:|---:|---:|---:|
| 1 | 289 | 0.4094 | 540 | 0.4094 |
| 2 | 248 | infeasible | 518 | 0.3565 |
| 3 | 286 | 0.5503 | 528 | 0.5209 |
| 4 | 336 | infeasible | 573 | infeasible |
| 5 | 288 | 0.5772 | 540 | 0.5467 |

All seven feasible winners scored worse than sample 17. The other three
failed the floor and a raw fence. Retire this sustain pass from the C4
shipping chain. These are time-budget results under different concurrent
loads. They establish no advantage for this recipe across the tested
machines and seeds. They do not rule out a better point in the box.

## Deterministic sweep chain: how the 2026-08-22 C4 re-fit was done

The C4 re-fit that closed the widened `spectral_rmse_db` fence was produced by a
chain of `--sweep` runs, **not** by `fit-c4`, `fit-c4-stages` or
`fit-c4-passes`. Six 300 s Mayfly runs were tried first and all lost: the best
(`legacy-v1`, seed 1) reached `score` 0.4937 with `spectral_rmse_db` 47.5 but
`time_rmse` 0.1158 against a 0.112 fence. The sweep chain won because it is
deterministic, reproducible from the flags alone, and — crucially — lets the
selection criterion be chosen _after_ the samples exist.

The recipe, repeated until no direction improves `balanced-v2`:

```bash
# One box at a time, always from the current best preset, always at the
# settings `just distance-c4` uses, always scored under both profiles.
go run -tags asm ./cmd/pianolab fit preset --overwrite --sweep --pass none --optimize mix \
    --preset out/refit/<current>.json --reference reference/c4.wav \
    --sweep-out out/sweep/<name>.json --sweep-samples 9 --sweep-joint-evals 2048 \
    --sweep-profiles legacy-v1,balanced-v2 \
    --workers auto --note 60 --velocity 118 --release-after 3.5 --sample-rate 48000 \
    --decay-dbfs -90 --decay-hold-blocks 6 --min-duration 2.0 --max-duration 30
# then --pass sustain / --pass inharmonicity with --optimize piano,mix,
# and --pass attack with --sweep-joint-evals 0 — that box could not run joint at
# the time, because of the 8-dimension cap. It can now; see the attack-pass
# measurement below.
```

Pick the winner with `jq`, filtering on the gate's raw metrics and sorting on
`balanced-v2`, then apply the winning knobs with `jq` and **verify by direct
measurement** — knob effects compose only approximately:

```bash
jq -r '[.oat[],(.joint//[])[]]
  | map(select(.metrics.time_rmse <= 0.1018938
               and .metrics.envelope_rmse_db <= 10.1561
               and .metrics.spectral_rmse_db <= 62.287
               and .metrics.decay_diff_db_per_s <= 4.8003))
  | sort_by(.scores["balanced-v2"]) | .[0:3]' out/sweep/<name>.json
```

Four rules that this round paid for:

- **Select on `balanced-v2`, never on `legacy-v1` alone.** `legacy-v1` saturates
  its spectral component and puts _no_ weight on partial level, partial
  frequency, tristimulus, attack or the segmented decay, so a chain steered by
  it pays those six to buy the four it sees. Continuing this exact chain under
  `legacy-v1` reached 0.4654 with `spectral_rmse_db` 48.1 and
  `decay_diff_db_per_s` 1.54 — better on every gated metric than what shipped —
  while pushing `partial_level_rmse_db` 10.88 → 24.20 and
  `attack_centroid_rmse_oct` 0.544 → 2.445. That is gate-gaming, and it is what
  the `balanced-v2` criterion exists to catch.
- **Exclude samples that move `render.velocity` or `render.release_after`.**
  Neither is stored in the preset, so the gate renders at 118 / 3.5 s regardless
  and a sample that moved them is not reproducible from the written preset.
  Filter with `.knobs["render.velocity"]==118 and .knobs["render.release_after"]==3.5`
  — both, not just the velocity: `release_after` is not serialised into the preset
  either, so a sample that moved it reports metrics the gate cannot reproduce.
- **`output_gain` used to be gain-dependent; since 2026-08-22 it is not.** The
  auto-stop was an **absolute** −90 dBFS threshold, so a louder render crossed
  it later, yielded a longer candidate and scored differently: measured on one
  fitted preset, same knobs otherwise, `output_gain` 7.096 scored 0.5208 and
  1.357 scored 0.5061. The stop threshold is now taken relative to the render's
  own running peak and the dependence is gone (see _Output gain is solved, not
  searched_). Sweep reports produced before that date were measured under the
  old rule, so compare their fitted presets only after normalising `output_gain`
  to the tracked preset's value — or re-measure them.
- **The joint stage used to cap at 8 dimensions** — the `attack` pass exposes 9
  knobs, so `--sweep --pass attack` with a joint stage failed with
  `halton: 9 dimensions exceed the 8-prime base table`. The base table now holds
  the first 32 primes and `--sweep-joint-max-dims` defaults to 16, so the attack
  box runs joint. The cap is still a deliberate guard: this Halton
  implementation does not scramble, so the high-base coordinates of a
  high-dimensional point stay poorly distributed until the sample count grows
  large. Raise `--sweep-joint-max-dims` knowingly, not reflexively.

**What it found.** The dominant term was the wet level of the legacy single-IR
stage, not the string model. This preset sets `ir_wav_path`, so `ApplyDefaultRoomIR`
leaves it alone and the engine loads it as the **room** stage: `ir_wet_mix` and
`ir_gain` are room controls here, not body-IR controls. The old preset carried `ir_wet_mix` 1.1888 with `ir_gain` 1.7203, an
effective wet factor of 2.045. The first 2076-sample mix sweep
(`out/sweep/mix-mayfly.json`) contained **887 samples that improve all four
gated raw metrics at once** — a region, not a lucky sample. The shipped preset
sits at `ir_wet_mix` 0.2328 / `ir_gain` 1.0912 / `ir_dry_mix` 0.2107, plus
`high_freq_damping` 0 → 0.05 and `unison_crossfeed` 0.00236 → 0.0025 from the
sustain box and `per_note.60.strike_position` 0.2945 → 0.45 from the
inharmonicity box. `resonance_gain` was not touched.

| metric                | before  | after   | gate cap        |
| --------------------- | ------- | ------- | --------------- |
| `score` (`legacy-v1`) | 0.5249  | 0.5182  | 0.57 → 0.559    |
| `time_rmse`           | 0.10189 | 0.10113 | 0.112 → 0.109   |
| `envelope_rmse_db`    | 10.156  | 9.593   | 11.75 → 10.34   |
| `spectral_rmse_db`    | 62.287  | 56.572  | 67.0 → **61.0** |
| `decay_diff_db_per_s` | 4.800   | 4.503   | 5.9 → 4.85      |
| `balanced-v2`         | 0.47391 | 0.42687 | not gated       |

All five gated rows are measured at the shipped `output_gain` 7.096. The
`balanced-v2` row is the selection-time figure at the comparison gain 1.357 and
was not re-measured, because `piano-distance` has no `--profile` flag; treat it
as the criterion the search was steered by, not as a current measurement.

## Multi-Note Fitting

`--notes` fits several notes jointly against one shared parameter set:

```bash
go run -tags asm ./cmd/pianolab fit preset --overwrite \
    --notes 48,60 \
    --reference-map "48=reference/c3.wav,60=reference/c4.wav" \
    --aggregate mean \
    --preset assets/presets/default.json \
    --output-preset out/multi/c3c4.json \
    --time-budget 900
```

- `--reference-map "note=path,..."` supplies a per-note reference and wins over
  `--reference`.
- `--aggregate mean|max|mean-max` combines per-note scores. `max` optimizes the
  worst note; `mean-max` blends the mean with the spread.
- `--note-weights "48=1,60=2"` biases the aggregate (empty means uniform).

**Budget:** every evaluation renders every note, so an N-note run costs N times
the wall time of a single-note run at the same eval count. The report records
this as `renders_per_eval` — check it before choosing `--time-budget`.

**Which notes to pick.** `defaultUnisonForNote` (`piano/utils.go:22-31`) buckets
notes by string count:

| Note range | Strings | Detune            |
| ---------- | ------- | ----------------- |
| `< 40`     | 1       | none              |
| `40..69`   | 2       | -1.8 / +1.8 cents |
| `>= 70`    | 3       | -3 / 0 / +3 cents |

C3 (48) and C4 (60) share a bucket; C5 (72) does not. A single shared
`unison_detune_scale` across all three therefore settles on a compromise that is
optimal for neither bucket. **Start with `--notes 48,60`** and only add C5 once
the unison knobs are made per-bucket.

## File Layout

```
out/stages/
├── stage1.json                        # Piano knobs + default IR
├── stage1.json.report.json            # Resume data
├── stage2-ir-body.wav                 # Mono body IR
├── stage2-ir-room.wav                 # Stereo room IR
├── stage2.json                        # Piano knobs + body IR path
├── stage2.json.report.json            # Resume data
├── stage3.json                        # Refined piano knobs + body IR
├── stage4-ir-body.wav                 # Refined body IR
├── stage4-ir-room.wav                 # Refined room IR
├── stage4.json                        # Joint-optimized everything
└── final.json                         # Final polished preset
```

## Resuming Within a Stage

`pianolab fit preset` supports `--resume` (default: true). To continue a run that was interrupted:

```bash
# Just re-run the same command — it reads the report and continues
go run --tags asm ./cmd/pianolab fit preset --overwrite \
    --preset out/stages/stage1.json \
    --output-preset out/stages/stage1.json \
    --optimize piano,mix \
    --time-budget 600   # more time
    # --resume is true by default
```

The report file (`*.report.json`) stores the best knob values under `best_knobs`. On resume, these become the initial candidate, so the optimizer starts from the previous best rather than from scratch.

Resume works across optimization modes: knob names are shared, so a report from `--optimize=piano,mix` can seed a `--optimize=piano,body-ir,room-ir,mix` run (the piano/mix knobs carry over, IR knobs start from defaults).

## Quick Smoke Test

To verify the full pipeline works end-to-end with minimal time:

```bash
# Stage 1: piano knobs
go run --tags asm ./cmd/pianolab fit preset --overwrite \
    --reference reference/c4.wav \
    --preset assets/presets/default.json \
    --output-preset out/smoke/s1.json \
    --optimize piano,mix \
    --no-resonance \
    --note 60 --time-budget 30 --max-evals 100 --workers auto

# Stage 2: body IR
go run --tags asm ./cmd/pianolab fit preset --overwrite \
    --reference reference/c4.wav \
    --preset out/smoke/s1.json \
    --output-preset out/smoke/s2.json \
    --output-ir out/smoke/s2-ir.wav \
    --optimize body-ir,mix \
    --no-resonance \
    --note 60 --time-budget 30 --max-evals 100 --workers auto --resume=false

# Stage 3: refine piano with body IR
go run --tags asm ./cmd/pianolab fit preset --overwrite \
    --reference reference/c4.wav \
    --preset out/smoke/s2.json \
    --output-preset out/smoke/s3.json \
    --optimize piano,mix \
    --no-resonance \
    --note 60 --time-budget 30 --max-evals 100 --workers auto --resume=false
```

## Fit string settings from a recording

Use an isolated note with a clean attack and a sustained decay. Trim unrelated
sounds and key release before analysis. Run from the repository root.

```sh
go run ./cmd/pianolab diagnose piano-string-fit -reference reference/c4.wav -note 60 -string-model dwg > /tmp/c4-string-fit.json
```

The command writes a deterministic JSON preset fragment to standard output.
Load it with the existing preset reader or copy the fitted `per_note` entry
into a working preset. The recording's native sample rate and the measurements
are included in the same file. No preset or recording is modified.

- `decay_fit` gives the extrapolated T60 from the post-peak RMS slope. DWG
  `loss` is the retained amplitude per pitch period. With `-string-model modal`
  the fit uses retention per sample and accounts for default high-frequency
  damping at the first partial. The fitted `modal_undamped_loss` applies to
  the whole instrument. Use the recording's sample rate for this modal fit.
- `dispersion_fit` gives the partial count and stiff-string coefficient B.
  The fit regresses squared partial frequency divided by squared harmonic
  order against squared order. At least three usable partials are required.
  The preset uses `inharmonicity = B / 0.12` from the modal model. This
  is a starting value for the DWG allpass, whose phase law differs.

Use these settings to initialize a fit. The simple loss estimate omits the
additional decay from the waveguide filters, unison coupling and radiation.

## Calibrate physical coupling across notes

The `coupling` group enables the physical inter-note graph and fits one set
of five parameters across the recordings. It leaves the within-note bridge
coupling and string settings fixed. The default optimization groups are unchanged.

1. Record separate strikes at the same velocity and hold time with the pedal
   up. Include bass, middle and treble notes and repeated takes. Retain the
   natural tail, use the same microphones and gain, and keep a second take
   of each pitch for validation. Reserve additional recordings of octaves,
   fifths and less closely aligned intervals with the pedal down. Log the
   MIDI events, including note releases and pedal changes. The example below
   assumes MIDI velocity 100 and a two-second hold. Supply the WAVs locally.
2. Start from a preset whose individual notes and radiation chain already
   match the instrument. Run a joint fit on the isolated recordings.
   `--notes` renders each pitch separately. Use the same sample rate and
   block size throughout because the coupling force is applied once per block.

```sh
go run ./cmd/pianolab fit preset --overwrite --preset assets/presets/default.json \
  --optimize coupling --pass none --profile decay-v1 --pass-window 0.1:3.0 \
  --notes 36,48,60,67,72,84 --aggregate mean-max \
  --reference-map '36=reference/c2.wav,48=reference/c3.wav,60=reference/c4.wav,67=reference/g4.wav,72=reference/c5.wav,84=reference/c6.wav' \
  --velocity 100 --release-after 2 --sample-rate 48000 --render-block-size 128 \
  --no-resonance --match-output-gain=false --resume=false \
  --seed 1 --workers 1 --max-evals 512 --time-budget 3600 \
  --work-dir /tmp/coupling-fit --output-preset /tmp/coupling.json \
  --report /tmp/coupling-report.json
```

3. Inspect the aggregate and per-note results and the five values in
   `best_knobs`. The search ranges below describe this fitting group.

| Knob | Search range | What to check |
| --- | --- | --- |
| `coupling_amount` | 0–1 | Overall energy transferred. Zero disables the graph. |
| `coupling_harmonic_falloff` | 0.25–3 | Transfer via higher shared partials versus octaves. |
| `coupling_detune_sigma_cents` | 4–112 cents, logarithmic | Sensitivity to imperfect partial alignment. |
| `coupling_distance_exponent` | 0–3 | Relative transfer over short and wide intervals. |
| `coupling_max_neighbors` | 1–24, integer | Number of retained destinations per source and CPU cost. |

4. Compare the result against the starting preset and a control with
   `coupling_amount=0` on the held-out strikes. Keep the preset's original
   resonance setting for all validation renders. For simultaneous intervals,
   load each preset with `preset.LoadJSON`, instantiate a fresh `piano.NewPiano`,
   call `SetSustainPedal`, `NoteOn` and `NoteOff` at the logged times and
   collect `Process(128)` blocks. Compare the mono downmix against the
   recorded interval with `analysis.Compare` at the same rate. Check the
   late RMS decay and partial levels after the first key releases. A chord
   WAV cannot serve as a single-pitch entry in `--reference-map`.
5. Keep the fit only if held-out mean and worst-note errors improve beyond
   take-to-take variation and the intervals retain their decay. Compare
   repeated seeds with identical evaluation counts. If the results are
   indistinguishable, keep the starting settings. The graph normalizes each
   source's outgoing weights, so a change in relative edge strength can have
   little effect on total energy. Save the input file hashes, preset, report,
   event log, seed, evaluation count and render settings with the comparison.

### Six-note physical coupling calibration

The calibration used Alexander Holm's [Salamander Grand Piano V3](https://github.com/sfzinstruments/SalamanderGrandPiano/tree/3382bf9496bba2486f5ab0de55a264d1dfc38404)
recordings of C2, A2, C3, C4, C5 and A5 (MIDI 36, 45, 48, 60, 72 and 81).
Each input was the first 3.5 seconds of the stereo sample at 48 kHz. The
corresponding render held the note for all 3.5 seconds without pedal or key
release. Layer v13 at velocity 100 supplied the fit. Layers v14 and v15 at
velocities 108 and 118 supplied validation at the same pitches.

Starting from `assets/presets/default.json`, use the coupling command above
with the six MIDI numbers and their matching v13 WAVs. Set
`--velocity 100 --min-duration 3.5 --max-duration 3.5 --release-after 3.5`,
`--pass-window 0.1:3.5 --search halton --seed 1 --max-evals 32 --workers 2`.
The fit disables sympathetic resonance. For validation, restore it in all
three arms and change only inter-note coupling relative to the starting
preset. Compare the original static graph, coupling switched off and the
fitted physical graph. The score is the same windowed `decay-v1` distance
for each note. Lower is better. The joint objective weights the six-note
mean by 75% and the worst note by 25%.

The 32 evaluations included the initial physical graph and 31 Halton
points. The Halton scores spanned just 0.00000155. The lowest score
(0.515332187) used amount 0.2265625, harmonic falloff 1.3930041, detune
sigma 92.93455 cents, distance exponent 0.12390671 and 10 neighbours.

| Layer | Coupling | Mean | Worst | Joint |
| --- | --- | ---: | ---: | ---: |
| v13 fit | Static | 0.439479319 | 0.742892478 | 0.515332609 |
| v13 fit | Off | 0.439479123 | 0.742892045 | 0.515332353 |
| v13 fit | Physical | 0.439478917 | 0.742891998 | 0.515332187 |
| v14 validation | Static | 0.437296821 | 0.731818774 | 0.510927309 |
| v14 validation | Off | 0.437299406 | 0.731820313 | 0.510929633 |
| v14 validation | Physical | 0.437298439 | 0.731818902 | 0.510928555 |
| v15 validation | Static | 0.436264067 | 0.707567002 | 0.504089801 |
| v15 validation | Off | 0.436269425 | 0.707564045 | 0.504093080 |
| v15 validation | Physical | 0.436269351 | 0.707566418 | 0.504093618 |

**Retain static coupling.** The physical graph's small training advantage
reversed on both held-out velocities for mean and joint error. The worst
note improved only on v15. The single seed and isolated strikes provide
little evidence for choosing particular edge weights. These files contain
no simultaneously played intervals or repeated takes at a fixed velocity,
so transfer under the pedal and repeatability remain unmeasured.
