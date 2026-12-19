# Optimizer audit: is the Mayfly search doing its job?

`PLAN.md` 4.9 wants the whole fitting pipeline re-run once the model fixes land.
Before spending that time we need to know whether `pianolab fit preset`'s Mayfly search
is a competent optimizer or an expensive random sampler — otherwise 4.9 would
attribute optimizer failure to the model. **Nothing in this audit tries to
improve the piano sound.** The deliverable is evidence about the search.

The audit starts from one damning data point already in the repo: six 300 s
Mayfly runs lost to the deterministic Halton sweep in `sweep.go`. That was
recorded in prose and never followed up.

Two documents hold the measurements, and both are generated rather than
transcribed:

- [`optimizer-screening.md`](optimizer-screening.md) — Stage 0, render-free
  screening over closed-form objectives (`just opt-screen`).
- [`optimizer-benchmark.md`](optimizer-benchmark.md) — Stages A and B, the real
  audio matrix (`just opt-bench` then `just opt-bench-report`).

## C4 local optimization, December 13, 2026

Use **separable CMA-ES** for local refinement of a fitted C4 preset.
The earlier matrix below tested a broader search over several objectives.
These results apply to the 18 piano and mix parameters near the previous
best passing C4 export. They do not establish which method wins from the
default preset or while synthesizing new IRs.

The incumbent scored 0.41822957 with 22.11846 dB spectral RMSE. All arms
used the same preset, renderer, full legacy-v1 objective and five raw
limits. Each used seeds 1, 7, 19, 31 and 43 and 600 search evaluations per
seed including the initial point. Each run used one fit worker and
`GOMAXPROCS=1` with the assembly build. The comparison used 60 independent
processes on the same host. Every exported preset passed a separate
`piano-distance` replay with resonance. The replay scores agreed with the
fit reports to within 0.00001. No coordinate polish was included in this
ranking. The decision uses the median score across all five seeds.

| Algorithm                            | Median score | Best score | Median spectral dB | Seeds improving score |
| ------------------------------------ | -----------: | ---------: | -----------------: | --------------------: |
| Original DESMA v0.5.1                |     0.418230 |   0.418225 |             22.118 |                     1 |
| MA v0.7.1                            |     0.418230 |   0.418005 |             22.118 |                     2 |
| DESMA v0.7.1                         |     0.418230 |   0.418204 |             22.118 |                     1 |
| OLCE                                 |     0.417784 |   0.417318 |             22.118 |                     3 |
| MPMA                                 |     0.418230 |   0.416504 |             22.118 |                     1 |
| EOBBMA, GSASMA, HMMA, AOBLMOA (each) |     0.418230 |   0.418230 |             22.118 |                     0 |
| Full CMA-ES                          |     0.417092 |   0.416431 |             22.191 |                     5 |
| Block CMA-ES                         |     0.417222 |   0.416891 |             22.282 |                     5 |
| Separable CMA-ES                     |     0.416915 |   0.415960 |             22.176 |                     5 |

All updated Mayfly variants use v0.7.1 and `--mayfly-warm-start`.
The original control uses the previous fitter and module versions.
CMA-ES v0.1.0 uses reflected bounds, a normalized initial standard
deviation of 0.01 and the incumbent as its mean. Block mode groups four
consecutive coordinates at a time. Each worker owns a distribution and
restarts from the latest incumbent after convergence. For a reproducible
trajectory use one worker. This test compares the configured search
strategies, including their different initialization and restart rules.
The modest lead across five seeds is specific to this task.

The old fitter could return a seed-only success after Mayfly setup
failed or repeatedly retry invalid rounds. Both errors now fail the run.
The updated DESMA configuration uses 20 initial points and 52 calls
per generation (20 moves, 20 crossover children, two mutants, ten
elites). Four generations cost 228 evaluations. Additional operations
specific to other variants still share the global evaluation cap.
The Mayfly upgrade also incorporates upstream corrections to female
best tracking, ranked initialization and the variant update rules.

## Renderer and search update

On 2026-12-12 the corrected renderer and re-fitted modal preset yielded
21.26–37.12 dB spectral RMSE over the 12 renders in `analysis/norms.go`.
The original gate preset measured 31.45 dB. After revoicing the five tracked DWG fits,
the gate preset measured 28.255 dB. Four of 12 renders exceeded the
frozen 30 dB scale, including the modal calibration. All 12 fit inside
the new 45 dB scale for attack and decay. The August scales remain
identifiable by generation. Compare reports only within one generation.

With Mayfly v0.5.1, the default DESMA round reserved 20 evaluations for initialization and
charged 46 per iteration. Four iterations cost 204 calls. A fifth would cost
250 and exceed the 240-call target. The test compares this accounting with
the optimizer's returned call count for two offspring ratios. Stage 4 now
seeds the optimizer from the incumbent.

### Updated matrix

`just opt-bench 1500 5 8 /tmp/piano-matrix` ran four cases, three searches
and seeds 1–5. All 60 final reports and completion logs recorded 1,500
evaluations apiece, for 90,000 evaluations. Each run used one fit worker
and the assembly build. The table gives median final distances, with
lower values preferred. Compare within rows because the first two
use different windows and profiles.

| Case | DESMA | Random | Halton |
| --- | ---: | ---: | ---: |
| Sustain | **0.322854** | 0.368407 | 0.363728 |
| Attack | 0.210263 | 0.209365 | **0.208764** |
| Piano and mix | **0.475049** | 0.497313 | 0.499001 |
| Joint IR | **0.494421** | 0.540306 | 0.540533 |

Five detailed traces were truncated when temporary storage ran out.
Repeating those cells with the same binary and seeds reproduced the
exact winning scores and parameter values. Each of the 60 verified
traces covers evaluations 2 through 1,500 after the initial evaluation.

The corrected search still wins three cases. Its five joint winners
measure 43.36–52.48 dB spectral RMSE. The legacy spectral term has
saturated for every one. Stage 4 therefore enforces the raw spectral
limit in addition to using a warm start. The matrix itself uses the
standard baseline configuration, with render controls free to vary.
It measures performance under the new accounting. The renderer and
parameter changes prevent attributing the difference from August
solely to round length.

## The four suspected mechanisms (original audit)

1. **The per-round evaluation budget is wrong.** `roundIterations` derives
   `iters = roundEvals / (2*pop)`, which assumes a round costs `NPop + NPopF`
   evaluations per iteration. The library also evaluates every crossover
   offspring and every mutant, and DESMA evaluates its elites on top.
2. **Rounds are far too short for the algorithm's own annealing schedule.**
   Twelve iterations against the library's `MaxIterations: 2000` default. With
   `DanceDamp 0.8` the nuptial dance is at `0.8^12 ≈ 0.07` by the end of a round
   that is then discarded.
3. **The incumbent is never seeded into the swarm.** `mayfly.Optimize` takes no
   run options, so `WithInitialPopulation` was never reachable. Every round
   restarts from a uniformly random population; `--preset` chaining, `--resume`
   and cross-round progress survive only in the external best tracker and the
   polish stage.
4. **Two conditioning problems that would masquerade as optimizer weakness.**
   `per_note.*.loss` is linear over `[0.985, 0.99995]` although decay time goes
   as `1/(1-loss)`, and under `legacy-v1` the spectral component is saturated
   across the whole preset population, so the term meant to dominate the score
   carries almost no gradient.

## Instrumentation

Every flag added for the audit defaults to the tool's prior behaviour, so
existing recipes and every tracked report reproduce bit for bit.
`TestSearchOptionsZeroValueIsTodaysBehaviour` pins that invariant, and it was
also checked end to end: binaries built from `main` and from this branch, run at
`--pass sustain --seed 1 --max-evals 300 --workers 1 --resume=false`, produce the
same `best_score`, `best_knobs` and `best_metrics`.

One exception, added after the matrix ran: `--search halton`'s sampler changed.
It is now a scrambled, burnt-in randomized QMC control rather than the raw
sequence the tables below were measured against. Only `joint-ir` was re-measured
under it; see [Does the search beat the controls?](#does-the-search-beat-the-controls).

| flag                                                                              | purpose                                                                                                                                                                                                                           |
| --------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `--search mayfly\|random\|halton`                                                 | control conditions, sharing the objective, budget accounting and best-tracking with the real search. `halton` is now randomized QMC — random-digit scrambling seeded from `--seed`, 64-point burn-in — so it varies with the seed |
| `--trace <path>`                                                                  | JSONL, one record per evaluation, for convergence curves                                                                                                                                                                          |
| `--mayfly-iters <n>`                                                              | round length set directly instead of derived from the wrong evaluation model                                                                                                                                                      |
| `--mayfly-warm-start`                                                             | seeds one male and one female at the incumbent                                                                                                                                                                                    |
| `--mayfly-stagnation <n>`                                                         | ends a round when it stops improving, via the library's own `ConvergenceConfig`                                                                                                                                                   |
| `--mayfly-nc-ratio`, `--mayfly-dance-damp`, `--mayfly-fl-damp`, `--mayfly-g-damp` | the settings the audit needed to vary                                                                                                                                                                                             |

## Finding 1, confirmed: a round costs 47.7 evaluations per iteration, not 20

Measured, not derived — `mayfly.Result.FuncEvalCount` and `IterationCount` are
now read instead of discarded. At the tool's own defaults (`--mayfly-pop 10`,
DESMA) the median is **47.7 evaluations per iteration against the 20 the
derivation assumes, a factor of 2.38**. The measurement scales with population
exactly as the unaccounted operators predict: 92.7 at `pop 20` and 193.7 at
`pop 40`, and dropping the crossover offspring count to `NC = pop` brings it
down to 37.9.

The consequence is not a slow round; it is a round that never finishes. The
budget runs out roughly 5 iterations into a 12-iteration round, `reserveEval`
poisons the objective, and the partial round is discarded.

`TestMeasuredEvalsPerIterationExceedsTheDerivation` asserts this so it cannot
regress silently.

## Stage 0 results (synthetic, 5/9/20/30 dimensions, 20 seeds)

Full tables in [`optimizer-screening.md`](optimizer-screening.md). The
substance:

**The search does beat the controls, decisively.** On every objective and every
dimensionality, stock Mayfly lands one to three orders of magnitude below both
random and Halton at the same evaluation budget — e.g. sphere at 5 dimensions,
`0.0029` against Halton's `2.354`. Whatever went wrong in the recorded
piano-fit-versus-sweep comparison, "a metaheuristic that cannot beat a
low-discrepancy sequence" is not the explanation.

These tables were regenerated after the Halton control was fixed, so their
halton rows are the scrambled sampler and will not line up with the three audio
cases below, which are still the unscrambled one. The re-run moved them more
than it moved the audio matrix — sphere at 5 dimensions from 2.051 to 2.354,
Rosenbrock at 30 from 6598 to 12330 — and that is not a defect being corrected.
At 5 to 30 dimensions the unscrambled sequence was not broken; the correlation
failure is a high-dimension, low-sample effect. What changed is the statistic.
An unscrambled sequence is one deterministic draw, so all 20 seeds returned it
and the "median" was that single draw. The scrambled control is a different draw
per seed, so the median is now a median. It landed worse, which widens the
search's margin here rather than narrowing it.

**Round length is the dominant setting, by a wide margin.** Raising
`--mayfly-iters` from the derived 12 improves every cell of every table:

| objective  | dimensions |  stock | long round |
| ---------- | ---------: | -----: | ---------: |
| sphere     |          5 | 0.0029 |  0.0000010 |
| sphere     |         30 |   15.9 |        3.4 |
| rastrigin  |         20 |  122.9 |       74.0 |
| rosenbrock |         30 |  553.2 |      251.8 |

At the 1500-evaluation budget `--mayfly-iters 40`, `120` and "never restart"
give _identical_ results, which is finding 1 seen from the other side: the round
is always ended by the budget, never by its iteration count. Repeating the sweep
at 8000 evaluations — where 40 iterations really does mean several restarts —
keeps the ordering and widens the gap (rastrigin at 30 dimensions: 197.8 stock,
101.7 at `iters 40`, 78.2 never restarting), so this is not an artifact of a
small budget. Restarting the search is costing more than it buys.

**Warm start is the second-largest effect**, and it is largely independent of
the first: rastrigin at 30 dimensions goes 197.8 → 78.9 on warm start alone at
the 8000-evaluation budget, and the combination is at or near the best cell in
almost every column.

**Three settings turned out not to matter**, which is worth recording so they
are not revisited:

- `--mayfly-stagnation 15` is _exactly_ baseline in every cell. Rounds are only
  12 iterations long, so a 15-iteration stagnation window can never fire.
- `--mayfly-dance-damp` at 0.95 and 0.99 is within seed noise of 0.8.
- The variant choice barely moves the result. `olce` is marginally ahead of the
  shipped `desma` on the smoother objectives and `aoblmoa` is far behind
  everything, but no variant is worth a default change on this evidence.

Larger populations are clearly _worse_ at these budgets (`pop 40` is 4-8× worse
than `pop 10` on sphere), which is the same finding again: a bigger population
costs proportionally more evaluations per iteration, so it buys fewer
iterations.

A synthetic landscape is not the piano landscape, and none of this is a
conclusion about the fitting pipeline. Its job was to cut the configuration
matrix down to what is worth spending real renders on: **warm start, round
length, and their combination.**

## Stages A and B — real audio

Generated tables: [`optimizer-benchmark.md`](optimizer-benchmark.md) at 600
evaluations across all four cases, and
[`optimizer-benchmark-2400.md`](optimizer-benchmark-2400.md) at 2400
evaluations on `sustain` and `attack`.

The second document exists because of a mistake worth recording. The first
matrix was budgeted at 600 evaluations, chosen to match what a real
`just fit-c4-passes` run actually spends. But a round is about 47.7 evaluations
per iteration and the derived round length is 12 iterations, so 600 evaluations
is _one round_. At that budget "restart every 12 iterations" and "never
restart" are the same configuration — and three of five `sustain` seeds
returned bit-identical scores under both, which is how it was noticed. The
round-length question needs a budget several rounds long, hence the 2400-eval
re-run.

### Does the search beat the controls?

Medians of five seeds at 600 evaluations, lower is better:

| case        | knobs | `baseline` | `warm-start` |  `halton` | `random` |
| ----------- | ----: | ---------: | -----------: | --------: | -------: |
| `sustain`   |     5 |      0.354 |    **0.346** |     0.412 |    0.441 |
| `attack`    |     9 |      0.443 |        0.446 | **0.437** |    0.445 |
| `piano-mix` |    20 |  **0.537** |        0.538 |     0.561 |    0.569 |
| `joint-ir`  |    39 |      0.513 |    **0.494** |     0.547 |    0.557 |

**On three of four cases the search earns its cost comfortably**, and on
`joint-ir` warm start beats Halton by 0.053. `attack` is the exception, and it
is the case that matters most for interpreting the earlier record of Mayfly runs losing to
the deterministic sweep: there, Halton beats every Mayfly configuration tried.

The `halton` column needs a caveat, because the control was defective when three
of these four rows were measured. The generator did not scramble, so over 39
knobs and 600 points the high-base dimensions had not left their first period and
were still walking a linear ramp: adjacent coordinates correlated at **0.81**,
and the control was not filling its box. What looked at the time like the
determinism check passing — the unscrambled Halton control returned bit-identical
scores across all five seeds of every case — was in fact the symptom. The
generator has since been extracted to `github.com/cwbudde/qmc` and fixed;
`--search halton` now applies random-digit scrambling seeded from `--seed` plus a
64-point burn-in, which takes the worst adjacent-pair correlation to **0.14**
over five seeds.

Only `joint-ir` was re-measured against the fixed control. The `sustain`,
`attack` and `piano-mix` halton numbers here and in every table below still come
from the unscrambled sampler, which is why those three rows keep the degenerate
`median = min = max` signature in the generated tables and `joint-ir` no longer
does.

The re-measurement did not move the verdict. Halton's median went 0.548282 →
0.547191, so warm start's margin over it went 0.053869 → 0.052778 and baseline's
0.035366 → 0.034275. The conclusion no longer rests on a control that was failing
to fill its box.

It did give the control a real seed spread, 0.512794 to 0.549689, where every
seed previously returned the identical 0.548282. Halton's **best** seed, 0.512794,
essentially ties baseline's **median**, 0.512916. The counterweight is that
median against median is the right comparison and that gap is 0.034, and that
baseline's worst seed, 0.534487, still beats halton's worst, 0.549689. The
control is now a real control on the widest case, and the search still wins it.

### Why `attack` is different

Not because it is high-dimensional — the search wins at both 5 and 20 knobs and
loses at 9. The proposed-score distributions say what actually happens:

| `attack`, 600 evals    |    min | median |   p95 |        IQR |
| ---------------------- | -----: | -----: | ----: | ---------: |
| `halton` (unscrambled) | 0.4366 | 0.4729 | 0.660 | **0.0626** |
| `random`               | 0.4452 | 0.4747 | 0.663 | **0.0612** |
| `baseline`             | 0.4433 | 0.4470 | 0.497 | **0.0041** |
| `warm-start`           | 0.4425 | 0.4470 | 0.498 | **0.0034** |

The samplers, which probe the box evenly, see an interquartile range of ~0.062.
Every Mayfly configuration sees ~0.004. Every trace record counts towards these
quantiles: the objective sums clamped components, so 1.0 is a genuine worst-case
score rather than a sentinel, and filtering it out would remove exactly the wide
tail that distinguishes a flat objective from a concentrated swarm. The convergence table shows the swarm is
already inside that band at 10% of the budget and never leaves it, while Halton
is still improving at the halfway mark. That is premature convergence: with
`DanceDamp 0.8` over ~12 iterations the nuptial dance is at `0.8^12 ≈ 0.07`, and
at a one-round budget no restart ever restores diversity.

The contrast across cases is what makes this specific to `attack` rather than a
property of the search. Taking each case's search IQR against its own control's:
`sustain` is x1.07 — the swarm ranges slightly _wider_ than the sampler and
still converges better — `joint-ir` x0.42 against the scrambled control,
`piano-mix` x0.24, and `attack` x0.07.

The 2400-evaluation re-run adds the other half of the picture. **The unscrambled
Halton control on `attack` returned exactly 0.436636 at 2400 evaluations — the
identical value it found at 600.** Four times the budget bought a space-filling
sequence nothing at all. So `attack` is a nearly flat landscape with one good
pocket that Halton happens to cover early and the swarm never reaches. Under the
scrambled control a bit-for-bit repeat would no longer be expected, but the
argument does not depend on the repeat being exact: what it rests on is that four
times the sampling budget buys no better pocket.

That also disposes of the equal-wall-clock objection. Mayfly runs generally cost
more wall time than the samplers at the same evaluation count, because the
candidates it favours render longer: measured baseline-over-halton, `sustain` is
1.48×, `piano-mix` 1.53×, `joint-ir` 1.67×, and `attack` 0.96× — there the swarm
is marginally the cheaper of the two. So on three cases Halton would get roughly
1.5 to 1.7 times the evaluations at equal wall clock. It would not help. On
`sustain`, quadrupling the unscrambled control's budget moved it from 0.4118 to
0.4096 — 0.002 against a 0.06 gap. Extra evaluations are not what the control is
missing.

### Round length and warm start on real audio

At 2400 evaluations, where restart policy is finally expressible:

| case      | `baseline` | `long-round` | `warm-long-round` | `halton` (unscrambled) |
| --------- | ---------: | -----------: | ----------------: | ---------------------: |
| `sustain` |     0.3438 |   **0.3386** |            0.3381 |                 0.4096 |
| `attack`  | **0.4399** |       0.4413 |            0.4438 |                 0.4366 |

Neither 2400-evaluation case was re-measured against the scrambled control; both
halton cells are the unscrambled sampler.

Round length helps on `sustain` and slightly hurts on `attack`. Warm start at
600 evaluations wins clearly on `sustain` (0.346 vs 0.354) and `joint-ir`
(0.494 vs 0.513), and loses slightly on `attack` (0.446 vs 0.443) and
`piano-mix` (0.538 vs 0.537).

**Neither change clears the promotion rule** — beat baseline on at least three
of four cases and regress none — so **no default changes.** Both stay behind
their flags with the measurement recorded as the reason. This is the rule doing
its job: on the synthetic objectives both looked like large, unambiguous wins,
and on real audio they are case-dependent.

### Finding 4b, confirmed on every case

`spectral_saturated` is true for the winning candidate of every single case, and
`piano-mix` additionally saturates `partial_level`:

| case        | search profile | spectral RMSE | that profile's norm | saturated weight |
| ----------- | -------------- | ------------: | ------------------: | ---------------: |
| `sustain`   | `decay-v1`     |       81.8 dB |                80.0 |              10% |
| `attack`    | `attack-v1`    |       82.0 dB |                80.0 |              20% |
| `piano-mix` | `legacy-v1`    |       68.2 dB |                30.0 |              30% |

So between a tenth and a third of the objective's weight carries no gradient at
the current model quality. `just gate-c4` passes, but its own breakdown of the
gated preset states the problem plainly:

```
Time RMSE        0.106971      42.8%  x0.30   -> 0.1284
Envelope RMSE    10.9 dB       36.2%  x0.25   -> 0.0905
Spectral RMSE    77.4 dB      100.0%  x0.30   -> 0.3000  <-- pinned
Decay diff       3.9 dB/s       9.8%  x0.15   -> 0.0146
Score:            0.5335
WARNING: spectral component saturated (77.4 dB >= NormSpectral 30.0) - this component provides no gradient
```

The largest single contributor to the score, 0.3000 of 0.5335 — 56% of it — is
a constant. An optimizer moving any knob that affects spectral RMSE sees no
change in the objective at all.

The shape matters: on the calibrated profiles the norm is exceeded by two
decibels, not by an order of magnitude. This is model distance, not a
normalization bug — `analysis/norms.go` already says as much about the
attack-rise metric — and **it should be re-checked after the model work rather
than "fixed" now.** Changing `analysis` norms is out of scope for this branch.

## Verdict for the pipeline re-run (PLAN.md 4.9)

**The optimizer is fit to run 4.9, and it is not the thing to fix first.**

At an equal evaluation budget the search beats both trivial controls on three of
four cases, decisively on the widest one — and the widest case is the one whose
control has since been fixed and re-measured, where the margin held at 0.034. The
one case it loses is a nearly flat
landscape where 2400 Halton evaluations find nothing better than 600 do, so no
optimizer would have distinguished itself there.

What should be checked before 4.9 is the objective, not the search. A fifth of
the `attack` profile's weight and a third of `legacy-v1`'s is pinned at the
clamp, which is a consequence of the model still sitting far from the reference.
Re-measure saturation once the model fixes land; if the spectral term comes back
inside its norm, the search has more signal to work with than anything measured
here.

Two smaller items are worth carrying forward (both tracked in PLAN.md 4.8):

- The evaluation accounting is wrong by 2.38×, so `--mayfly-round-evals` does
  not mean what it says and rounds are truncated. Fixing the derivation is a
  one-line change, but it changes the search's behaviour, so it belongs to a
  branch that can re-run the matrix rather than this one.
- `--mayfly-warm-start` is worth trying on the joint IR fit specifically, where
  it was the largest single improvement measured (0.513 → 0.494).
