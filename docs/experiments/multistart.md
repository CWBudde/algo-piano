# Steinway B · does a longer joint search improve prediction?

**20 December 2026 · Yes, with a pitch tradeoff.** The largest budget
reduced training error by **12.41%** and withheld spectral error by
**5.71%**. Nineteen of 24 keys improved. The model still missed the
0.25 goal by a wide margin. Median fundamental peak error increased
from 1.63 to 2.55 cents. This search retained the original reference.
The [fixed-tuning follow-up](fixed-tuning.md) subsequently improved it. Playback is unchanged.

[Budget and decisions](../../internal/study/prediction/multistart/campaign-ledger.csv) ·
[Training observations](../../internal/study/prediction/multistart/training.csv) ·
[Withheld predictions](../../internal/study/prediction/multistart/campaign-scores.csv)

## Progress with computation

Each row adds a block of training to the preceding row. The same
[training versus withheld comparison](fit-gap.md) applies throughout.
Distances are lower when the normalized spectrum matches better.

| Cumulative steps per path | Cumulative renders | Training | Withheld | Reduction vs reference | Keys improved | Pitch error, cents | Decay error, dB |
|---:|---:|---:|---:|---:|---:|---:|---:|
| 0 | 288 | 0.46972 | 0.50256 | — | — | 1.63 | 1.56 |
| 8 | 15,240 | 0.45021 | 0.50165 | 0.18% | 15 | 1.89 | 1.35 |
| 24 | 39,504 | 0.43701 | 0.49307 | 1.89% | 15 | 1.94 | 1.47 |
| 56 | 82,224 | 0.42704 | 0.48790 | 2.92% | 17 | 2.15 | 1.35 |
| 120 | 161,736 | 0.41839 | 0.48141 | 4.21% | 18 | 2.52 | 1.26 |
| 248 | 314,904 | 0.41144 | 0.47386 | 5.71% | 19 | 2.55 | 1.34 |

The final block consumed 49% of the total renders and reduced withheld
distance by a further 0.00755. The search was still improving at the
budget limit. Training gains per render diminished. Roughly half the
total absolute training improvement carried over to withheld dynamics,
and the mean gap widened from 0.03284 to 0.06242. The evidence supports
spending more effort on identification. It cannot establish the best
possible fit of the current physics.

In the last block, one of the three perturbed paths beat the continuing
path on 40 of 72 key-folds before shared updates. This is one
deterministic run. A single path with the same total compute was
not tested, so the results measure the whole search procedure.

## Where the gains transfer

| Subset | Original withheld | Final training | Final withheld | Change in withheld error |
|---|---:|---:|---:|---:|
| Soft, pp | 0.50791 | 0.41775 | 0.51062 | +0.53% |
| Medium, mf | 0.46342 | 0.40610 | 0.40592 | −12.41% |
| Loud, ff | 0.53636 | 0.41048 | 0.50505 | −5.84% |
| Bass | 0.52473 | 0.44021 | 0.49755 | −5.18% |
| Middle | 0.39014 | 0.32301 | 0.36653 | −6.05% |
| Treble | 0.66038 | 0.52046 | 0.62117 | −5.94% |
| Modal | 0.50173 | 0.40945 | 0.47512 | −5.30% |
| DWG | 0.50340 | 0.41343 | 0.47260 | −6.12% |

* Withholding the middle dynamic tests interpolation. On that subset
  the final training and withheld means are almost equal. The endpoints
  both show gaps around 0.094. Soft strikes got slightly worse overall.
* Leaving any single key out of the **summary** gives gains between
  4.96% and 6.72%. F7 and C7 improved by 0.127 and 0.119 respectively.
  A6 worsened by 0.076. These are absolute differences in key means.
* Both microphone views improved. The larger gain came from stereo
  power (0.50432 to 0.45527), with a smaller gain in mono (0.50081
  to 0.49246). Mono attack fell from 0.51596 to 0.50045 and sustain
  from 0.50140 to 0.49511.

## Why the reference stays

At both 120 and 248 steps, pitch was the only failed check. The
provisional goal allows a median up to 3 cents, but adopting a change
also requires that it add at most 0.25 cents relative to the incumbent.
The final increase was 0.92 cents. The number of predictions within
3 cents dropped from 94 to 79 of 144. All six evaluations passed the
2,592 repeat energy checks in total, with maximum positive excess below
7.64 × 10⁻¹⁶ J. The loop ended at five consecutive rejections.

| Register | Median peak error, cents | Predictions within 3 cents | Final tuning shifts at ±2 cent bound |
|---|---:|---:|---:|
| Bass | 7.47 → 7.79 | 10 → 4 of 48 | 10 of 24 fits |
| Middle | 0.76 → 0.78 | 56 → 54 of 60 | 0 of 30 fits |
| Treble | 1.66 → 2.63 | 28 → 21 of 36 | 9 of 18 fits |

The last column comes from the private checkpoints. The two solvers
share each fitted tuning. In the treble the median absolute movement
of the model's nominal fundamental was 1.97 cents. The search can
trade tuning for a better overall spectrum. Changes in unison, loss
and radiation can also move the strongest measured peak. The
[previous bass analysis](identification.md#does-the-bass-need-retuning)
shows why that distinction matters. These scores cannot by themselves
establish how audible the pitch change is. No listening test was run.

**[Fixed-tuning follow-up completed](fixed-tuning.md).** At 248
steps the constrained search reduced withheld distance to 0.46292
with a median fundamental error of 1.78 cents. It passed the promotion
checks. Extending to 504 and 1,016 steps improved training error only
in aggregate and neither later fit passed.

## Cost and verification

Training used 64 Go workers on a Linux x86-64 server. The five blocks
and baseline took 285.4 seconds of measured computation. Input
extraction, transfer and local verification are separate. A local
restart read all six checkpoints without fitting. The audit replayed
1,728 in-sample predictions and 864 withheld predictions. All 432
training costs agreed with the worker within 10⁻⁹. Baseline scores
matched the archived comparison at reported precision.

## How the search works

The [training loop](../../internal/study/prediction/multistart_input_test.go)
starts with the same twelve joint calibrations as the [first
campaign](campaign.md). Each of the four six-key panels has one board
per fold. Each fold excludes a complete nominal Iowa dynamic across
the keyboard. The launch law is shared over all 24 keys in the fold.
All strikes and both solvers use the same mechanics for a given key
and fold. The eight reserved keys remain closed.

The [search](../../internal/study/prediction/multistart_search_test.go)
uses five blocks of 8, 16, 32, 64 and 128 steps. At each block, one
path continues from the lowest training error so far. The other three
perturb that starting point with two, four or six parameter changes.
Each path alternates single-coordinate and joint proposals, accepting
strict decreases in training error. The scale of continuous moves
shrinks within a block, with a large probe every eighth step. A fixed
random stream for each key, fold, block and path makes proposals
independent of worker scheduling.

* Local parameters cover hammer mass, contact law, width preset,
  stiffness, position, losses, bridge loading, wire count, detuning,
  tuning and inharmonicity. The search uses the prior campaign's ranges.
  Tuning is limited to ±2 cents from the seed and inharmonicity to
  ±0.25 octaves inside the original limits. The loss filter delay stays
  fixed. Hammer mass is bounded at 0.8–1.25 times the seed frequency's
  nominal mass. The governing equations are unchanged.
* Choose each key's lowest-cost path, then search the nine shared
  speed laws and finally the shared radiation parameters. Include the
  current settings at each step. Evaluate the full causal render for
  both solvers on both training velocities. The
  [objective](../../internal/study/prediction/campaign_search_test.go)
  gives equal weight to normalized mono and stereo-power distance.
  It includes no explicit fundamental-pitch penalty.
* Each block continues from its training result irrespective of its
  withheld score. The [local audit](../../internal/study/prediction/multistart_audit_test.go)
  verifies the input and checkpoint chain, parameter bounds, board and
  speed sharing, and independently recomputes all training costs. It
  scores each withheld recording with both solvers and runs the
  [original promotion checks](../../internal/study/prediction/campaign.md#predeclared-decisions).
  The public numerical archive contains no waveforms or fitted mechanics.

One training render means one second on one solver at one velocity.
Counts include the baseline replay and shared searches. They exclude
the original seed calibration and the independent local audit.
Each training strike appears in two folds. The
[report](../../internal/study/prediction/reports/multistart.go) pairs
their mean with the withheld score for the identical recording and
solver. The development recordings have informed earlier experiments.
The nominal dynamics are not measured hammer speeds. The study makes
no claim about absolute gain, perceived similarity or independent
validation.

## Reproduce

Check the numerical archive from the repository root without recordings.

```sh
study=internal/study/prediction
go run ./cmd/studies prediction multistart
go test -count=1 -run '^TestMulti' "./$study"
```

For a new search, set IOWA_DIR and optionally IOWA_CENTRAL as in the
[first campaign](../../internal/study/prediction/campaign.md#reproduce-or-resume).
Set `base` to the absolute path of its private seed directory. Reuse
the same work directory to resume the same protocol.

```sh
work=$(mktemp -d "$HOME/.cache/steinway-multi.XXXXXXXX")
sh "$study/multistart/run.sh" "$base" "$work"
```

To split work across machines, run the preparation and audit locally
with the same inputs. Only the compiled test executable and the private
`input.gob` containing normalized spectra and seeds are required on the
worker. Compile for its OS and architecture. Run only
`TestMultiTrain` there with MULTI_TRAIN pointing to its private directory.
Return all six `fit-*.json` files to the local work directory and
run the script above. It will reuse the completed fits. Keep private
inputs and checkpoints outside the repository.
