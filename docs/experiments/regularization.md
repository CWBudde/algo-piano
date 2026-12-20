# Steinway B · mechanical regularization in near-ties

**20 December 2026 · Keep the fixed-tuning 248-step research reference.**
The lowest withheld error with regularization was 0.46957 at 504
steps, **1.44% higher** than the reference's 0.46292. No checkpoint
improved even half of the 24 keys against that reference. Soft E6
became more stable, but the improvement did not carry over to the
rest of the treble. Playback and fitted banks are unchanged.

[Ledger](../../internal/study/prediction/multistart/regularized/campaign-ledger.csv) ·
[Training scores](../../internal/study/prediction/multistart/regularized/training.csv) ·
[Withheld scores](../../internal/study/prediction/multistart/regularized/campaign-scores.csv) ·
[Local decisions](../../internal/study/prediction/multistart/regularized/choices.csv) ·
[Peak offsets](../../internal/study/prediction/multistart/regularized/peaks.csv)

## What changed?

In the [fixed-tuning search](fixed-tuning.md), a small improvement
on the two training dynamics of E6 went with a doubling of the error
on the missing soft strike. Could we avoid such jumps by preferring
smaller changes to the mechanics when training scores are close?

We set one [selection rule](../../internal/study/prediction/multistart_regularized_test.go)
before running the experiment. At the end of each search block, for
each key and withheld dynamic, take the best result from each of four
paths. Include the previous block's settings, starting with the joint
calibration. Keep choices within **0.25% of the lowest training error**
and select the one closest to those previous settings. Prefer retaining
the previous fit if eligible. Break equal distances among paths by
lower training error.

Distance is the root mean square of changes in twelve coordinates,
scaled by coarse search steps. A doubling of stiffness, a factor of
1.15 in hammer mass, a strike position change of 0.012 string lengths
and a change of 0.6 cents in unison spacing each count as one step.
Changing hammer preset counts as one step regardless of the index.
The scales express the optimizer's notion of a small move. They have
no independent calibration as uncertainties in the real instrument.
The reference for each move is the preceding **training** result.
Neither withheld scores nor promotion decisions steer the search.

The [fixed-tuning protocol](fixed-tuning.md#method) otherwise stays
the same, including the seeds, random streams and seven budgets.
Nominal frequency and inharmonicity stay fixed. Both physical solvers
share the local settings. The launch law shared by all 24 development
keys and the radiation response shared by each six-key panel are
updated after the local choice in each fold. Once choices differ,
later searches can follow different paths even with the same random
streams.

## Comparing predictions

Each fold trains on two Iowa dynamics and withholds the third across
the whole panel. Soft, medium and loud refer to nominal velocities
32, 80 and 127. Error averages normalized mono and stereo-power
spectral distances for one second of each strike on both solvers.
Lower is better. The eight reserved keys remain closed. These scores
cannot establish absolute level accuracy, perceived realism or
generalization to new keys.

The [ledger](../../internal/study/prediction/multistart/regularized/campaign-ledger.csv)
tracks acceptance **within this run**, starting at the original joint
calibration. A separate comparison applies the [same checks](../../internal/study/prediction/campaign.md#predeclared-decisions)
to every checkpoint against the established 248-step fixed-tuning
reference. To replace it, mean error must fall at least 1%, at least
13 keys must improve and all regression checks must pass.

The fixed column shows the previous search at the **same budget**.
The training and three dynamic columns describe the regularized run.
The last column counts improvements against the **fixed 248-step
reference** at every budget.

| Steps per path | Training | Fixed withheld | Regularized withheld | Soft | Medium | Loud | Keys improved |
|---:|---:|---:|---:|---:|---:|---:|---:|
| 8 | 0.45180 | 0.49478 | 0.49018 | 0.50219 | 0.45110 | 0.51726 | 4 |
| 24 | 0.43979 | 0.48624 | 0.48922 | 0.51413 | 0.44099 | 0.51253 | 3 |
| 56 | 0.42978 | 0.48401 | 0.48373 | 0.51784 | 0.43181 | 0.50153 | 5 |
| 120 | 0.42111 | 0.47580 | 0.47859 | 0.51561 | 0.42231 | 0.49784 | 4 |
| 248 | 0.41327 | **0.46292** | 0.46979 | 0.51352 | 0.40726 | 0.48858 | 6 |
| 504 | 0.40753 | 0.46635 | **0.46957** | 0.51848 | 0.40694 | 0.48327 | 8 |
| 1,016 | 0.40043 | 0.46331 | 0.46966 | 0.51670 | 0.40864 | 0.48364 | 10 |

At 248 steps, training error improved from 0.41537 to 0.41327. Error
on the withheld soft strikes **rose 5.13%**, outweighing improvements
of 0.52% on medium and 0.48% on loud strikes. Just six key means
improved. Omitting any single key from the summary still left a
1.05–1.70% increase in overall error.

Extending to 1,016 steps reduced training error by another 3.11%
from 248. The withheld mean barely changed. Median fundamental error
reached 2.14 cents, up 0.35 cents from the reference, above the allowed
increase of 0.25 cents. Median decay error was 1.32 dB. The bass
diagnostic remained good, with a median absolute offset of 0.54 cents
from partials 2–8 and all 48 predictions within 3 cents.

## What happened to soft E6?

| Soft strike | Fixed 248 | Regularized 248 | Fixed 504 | Regularized 504 | Fixed 1,016 | Regularized 1,016 |
|---|---:|---:|---:|---:|---:|---:|
| E6 | 0.45073 | 0.45079 | 0.90783 | 0.45075 | 0.48417 | 0.45071 |
| D7 | 1.00203 | 1.12059 | 0.97113 | 1.12059 | 1.18216 | 1.16035 |
| F7 | 1.04830 | 1.30624 | 1.06699 | 1.41714 | 1.12035 | 1.41714 |

The large error at 504 steps disappeared. The two searches had already
diverged in earlier blocks. On the regularized path, the lowest-cost
local choice at 504 steps would have scored **0.45031** on soft E6
before the shared updates. Keeping the prior mechanics scored
**0.45079**, then the board update brought it to **0.45075**. Both
local options already predicted this strike about equally well. The
decision at 504 alone cannot explain the difference from 0.90783.

At the same budget, soft D7 and F7 worsened by 0.14946 and 0.35015.
F7's error rose on both solvers even though both fundamental peaks
were within half a cent of their recorded counterparts. Omitting
E6 from both 504-step means leaves 0.46447 for fixed tuning and
0.47421 with regularization.

## Did choosing the smaller move help directly?

The [local replay](../../internal/study/prediction/multistart_choice_audit_test.go)
scores each lowest-cost choice and the selected alternative on the same
withheld recording **before** the shared updates. This isolates the
immediate effect within the regularized run. The two full searches
also differ in later proposals and shared settings. The 504 decisions
reuse keys and recordings across checkpoints.

The rule changed **180 of 504** local decisions. It retained the
previous settings in 94 of those cases and switched to another path
in 86. Of the changed choices, 74 helped and 106 hurt. The median
change in error was +0.00072. Averaging over all 504 decisions gave
a small decrease of 0.000072. Only nine keys benefited in aggregate.

One large benefit came from loud A6 at 24 steps. Keeping the previous
mechanics gave up 0.22% on training error and reduced withheld error
from 0.92466 to 0.74462. Omitting A6 turns the mean decrease into
an increase of 0.000299. In the [decision log](../../internal/study/prediction/multistart/regularized/choices.csv),
paths 0–3 are the local search results and 4 means retaining the parent.
If a path already returned the parent, choosing 4 counts as no change.

## Cost and verification

The 64-worker search completed 1,211,040 one-second training renders
in 18 minutes 12 seconds. The number of shared renders can vary when
an option already equals the current setting. The local audit verified
the checkpoint chain, fixed tuning, bounds and sharing rules. All
2,016 path costs and 576 final key and fold costs agreed with fresh
renders within 10⁻⁹. It scored 1,152 withheld predictions and checked
3,456 repeated strikes. The maximum measured positive energy excess
was below 4.03 × 10⁻¹⁶ J.

The [soft D7 and F7 comparison](soft-treble.md) traces the largest
regressions to the level of the fundamental. Both solvers concentrate
too much energy into a brief initial pulse.

## Reproduce

Check the numerical observations from the repository root without recordings.

```sh
study=internal/study/prediction
go run ./cmd/studies prediction multistart "$study/multistart/regularized"
go test -count=1 -run 'Test(Multi|Regularized|MechanicalMove)' "./$study"
```

For a full run, set `IOWA_DIR`, optionally `IOWA_CENTRAL`, and
set `base` to the absolute path of the [first campaign's private
seed directory](../../internal/study/prediction/campaign.md#reproduce-or-resume).
Reuse the same work directory to resume.

```sh
work=$(mktemp -d "$HOME/.cache/steinway-regularized.XXXXXXXX")
MULTI_FIXED=regularized sh "$study/multistart/run.sh" "$base" "$work"
```

For a [separate worker](multistart.md#reproduce), set
`MULTI_FIXED=regularized` on both machines and return all eight
checkpoints. The private checkpoints include the four path results.
Only numerical observations belong in the repository.
