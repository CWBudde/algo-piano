# Steinway B · multi-start calibration with fixed tuning

**20 December 2026 · Use the 248-step fit as the isolated-note research
reference.** Holding nominal frequency and inharmonicity at their
training estimates reduced withheld spectral error from 0.50256 to
**0.46292**, a **7.89% improvement**. Twenty of 24 keys improved. The
fit passed every promotion check against both the previous accepted
checkpoint and the original calibration. Median fundamental error
was 1.78 cents and decay error was 1.24 dB. The 0.25 spectral target
remains open. No shipping model or playback default changed.

[Ledger](../../internal/study/prediction/multistart/fixed/campaign-ledger.csv) ·
[Training observations](../../internal/study/prediction/multistart/fixed/training.csv) ·
[Withheld predictions](../../internal/study/prediction/multistart/fixed/campaign-scores.csv) ·
[Fixed peak offsets](../../internal/study/prediction/multistart/fixed/peaks.csv) ·
[Unrestricted peak offsets](../../internal/study/prediction/multistart/fixed/free-peaks.csv)

## How much search is useful?

Lower distances are better. The gain and key count in this table
compare with the original joint calibration. The ledger and acceptance
decision compare with the last accepted fit. The first five budgets
match the [unrestricted run](multistart.md). The last two extend only
the fixed-tuning search.

| Steps per path | Cumulative training renders | Training | Withheld | Gain | Keys improved | Pitch error, cents | Decay error, dB | Decision |
|---:|---:|---:|---:|---:|---:|---:|---:|---|
| 0 | 288 | 0.46972 | 0.50256 | — | — | 1.63 | 1.56 | Original |
| 8 | 15,240 | 0.45173 | 0.49478 | 1.55% | 14 | 1.72 | 1.50 | Accept |
| 24 | 39,432 | 0.43959 | 0.48624 | 3.25% | 17 | 1.81 | 1.44 | Accept |
| 56 | 82,080 | 0.42990 | 0.48401 | 3.69% | 17 | 1.79 | 1.33 | Reject |
| 120 | 161,568 | 0.42169 | 0.47580 | 5.32% | 18 | 1.78 | 1.24 | Accept |
| 248 | 314,736 | 0.41537 | 0.46292 | 7.89% | 20 | 1.78 | 1.24 | Accept |
| 504 | 615,360 | 0.40902 | 0.46635 | 7.21% | 18 | 1.93 | 1.29 | Reject |
| 1,016 | 1,210,920 | 0.40419 | 0.46331 | 7.81% | 19 | 2.11 | 1.27 | Reject |

**Why 56 and 504 failed.** At 56 steps the extra gain over 24 was
only 0.46%, and soft error rose 3.10%. The 504-step fit improved
17 key means against 248, but soft E6 (MIDI 88) drove the overall
average in the other direction. In that fold the cost of fitting
medium and loud E6 moved from 0.296744 to 0.296515, a gain below
0.08%. Error on the withheld soft E6 jumped from 0.45073 to
0.90783. Excluding E6 from the summary, the other 23 keys improved
from 0.46737 to 0.46447 on average. The two training strikes barely
distinguish the two settings. They make very different predictions
at lower hammer speeds.

**At 1,016 steps**, soft E6 recovered to 0.48417. Soft D7 went the
other way, from 1.00204 at 248 to 1.18216 at 1,016. Bass and middle
register means improved, while treble worsened from 0.59424 to
0.61252. Sixteen key means improved relative to 248, but the
overall error was 0.085% higher and median pitch error rose by
0.33 cents, exceeding the permitted 0.25-cent regression. The
training loss kept falling. The extra 896,184 renders did not
produce a better accepted prediction.

## Did fixing the tuning cost us accuracy?

At the same 248-step budget, **the fixed fit performed better on
withheld strikes even though it had a higher training error**. The gap
between training and withheld scores was 0.04754 with fixed tuning and
0.06242 with free tuning. The two fits differ in the proposals they
tested as well as which parameters could move.

| At 248 steps per path | Original joint fit | Unrestricted | Fixed tuning |
|---|---:|---:|---:|
| Training distance | 0.46972 | 0.41144 | 0.41537 |
| Withheld distance | 0.50256 | 0.47386 | **0.46292** |
| Soft | 0.50791 | 0.51062 | 0.48844 |
| Medium | 0.46342 | 0.40592 | 0.40939 |
| Loud | 0.53636 | 0.50505 | 0.49091 |
| Modal | 0.50173 | 0.47512 | 0.46478 |
| DWG | 0.50340 | 0.47260 | 0.46105 |
| Median fundamental error, cents | 1.63 | 2.55 | 1.78 |
| Predictions within 3 cents, of 144 | 94 | 79 | 92 |
| Median decay error, dB | 1.56 | 1.34 | 1.24 |

The strongest advantage over the unrestricted search came at the soft
and loud endpoints. The unrestricted fit retained a slight advantage
at the middle dynamic. Both solvers and all three registers improved
relative to the original. Omitting any one key from the summary left
a gain of 7.11–8.64% for the fixed 248-step fit. The largest regression
was A6 at +0.0323 distance. Despite the lower overall decay error, the
treble median rose from 3.82 to 4.13 dB at that checkpoint.

## Did the upper partials stay in tune?

The median absolute bass offset inferred from partials 2–8 was
0.53 cents originally, 1.35 cents with unrestricted tuning at
248 steps and 0.60 cents with fixed tuning at 248 steps. All 48
fixed-tuning bass predictions were within 3 cents by this measure
at every budget. The bass fundamental by itself still had a median
error of 7.52 cents at 248. It remains a poor proxy for alignment
of the upper components on these notes.

The table reports median absolute error in cents **per matched upper
partial**. The first column counts peaks shared across all fits out
of eligible recording peaks, counting both solver comparisons.

| Register | Shared H2–H8 peaks | Original | Unrestricted 248 | Fixed 248 | Fixed 1,016 |
|---|---:|---:|---:|---:|---:|
| Bass | 327 / 334 | 1.00 | 1.36 | 0.97 | 0.97 |
| Middle | 278 / 330 | 0.80 | 0.82 | 0.77 | 0.82 |
| Treble | 27 / 54 | 2.51 | 2.07 | 2.36 | 2.11 |

The bass result supports keeping the original tuning estimates. In
the treble the unrestricted fit had slightly better upper-peak
alignment on a small subset. Only half the eligible treble comparisons
survived the common screen. The treble fundamental improved from
2.63 cents unrestricted to 1.78 cents fixed at 248 steps.

## Cost and verification

Training used 64 Go workers for 18 minutes 16 seconds, including
checkpoint handling. Reaching the selected checkpoint took about
4 minutes 39 seconds. The local audit reproduced all 576 key-fold
training costs within 10⁻⁹ and scored 1,152 withheld predictions.
All 3,456 repeated-strike energy checks passed. Maximum measured
positive excess was below 4.58 × 10⁻¹⁶ J. A replay of the unrestricted
search reproduced its complete numerical ledger, training archive
and all 864 withheld observations excluding runtime.

The [mechanical regularization follow-up](regularization.md) tests
whether favoring smaller moves in near-ties improves soft E6 and
generalizes across the development panel.

## Method

The [search](../../internal/study/prediction/multistart_search_test.go)
uses the same private seeds, normalized targets, four starting paths,
objective and sharing rules as the [unrestricted run](multistart.md#how-the-search-works).
The two frozen quantities are the string group's nominal fundamental
and inharmonicity coefficient from **each training fold**, including
the original tuning offsets. Fixing them does not impose equal
temperament or force unison wires to have identical frequencies.

The fixed run samples from the eleven remaining axes at every step
and restart. Unison count and spacing, hammer properties, losses,
bridge loading, the shared launch law and board can still change.
This can move the strongest spectral peak even with fixed nominal
tuning. The runs have the same random seeds. Changing the available
axes changes the proposal sequence. One paired run compares two
search procedures and cannot isolate the effect of any individual
parameter. The shared searches skip unchanged options, so the exact
render counts can differ slightly.

Only training costs select trial settings. Each block builds on its
training winner whether or not its withheld predictions passed.
The [audit](../../internal/study/prediction/multistart_audit_test.go)
replays all training and withheld strikes locally, verifies exact
equality of both frozen parameters with each seed, and tests the
[existing acceptance criteria](../../internal/study/prediction/campaign.md#predeclared-decisions)
against the last accepted fit. A direct comparison against the original
checks for cumulative drift. The eight reserved keys remain closed.
These are development scores on reused recordings. No listening
judgment or absolute level prediction is implied.

### Pitch measurement

Use the original fundamental peak test on every withheld prediction.
The [upper-partial diagnostic](../../internal/study/prediction/multistart_peaks_test.go)
also measures signed frequency offsets of partials 2–8 using the
same one-second Hann window, zero padding, ±70 cent peak search and
interpolation. All models and the recording use the same search
centers for a given key and fold, derived from nominal equal-tempered
pitch and the seed's stretch. Missing CSV values indicate that the
search window extends above 12 kHz.

1. For continuity with the [bass study](identification.md#does-the-bass-need-retuning),
   take the median signed offset over H2–H8 for each bass prediction,
   then the median absolute value across the 48 predictions. This
   includes weak peaks. The baseline reproduces all 48 original
   signed offsets at archived precision.
2. To compare individual upper partials across registers, require a
   peak inside the search window and within 40 dB of the strongest
   bin below 12 kHz in that signal. Each mask in the CSV is ordered
   H1 through H8. Keep the same recording, solver and partial for
   every budget of both searches. Pool absolute H2–H8 offsets only
   on that common set. This favors persistent, strong peaks and
   excludes missing components. The report also counts usable peaks
   for each fit. These diagnostics do not enter optimization or
   acceptance.

## Reproduce

From the repository root, verify the numerical results without recordings.

```sh
study=internal/study/prediction
go run ./cmd/studies prediction multistart "$study/multistart/fixed"
go test -count=1 -run '^TestMulti' "./$study"
```

For the full search use the [first campaign's](../../internal/study/prediction/campaign.md#reproduce-or-resume)
source paths and private seed directory as `base`. Keep separate work
directories for the two protocols. Resume with the same directory.

```sh
work=$(mktemp -d "$HOME/.cache/steinway-fixed.XXXXXXXX")
MULTI_FIXED=1 sh "$study/multistart/run.sh" "$base" "$work"
```

For a separate worker, follow the [multi-start instructions](multistart.md#reproduce).
Set `MULTI_FIXED=1` on both machines and return all eight training
checkpoints. The unrestricted peak archive can be reproduced locally
from the previous private work directory `free` without refitting.

```sh
MULTI_BASE="$base" MULTI_FITS="$free" MULTI_PEAKS="$work" \
  go test -count=1 -run '^TestMultiPeaks$' "./$study"
cmp "$work/free-peaks.csv" "$study/multistart/fixed/free-peaks.csv"
```
