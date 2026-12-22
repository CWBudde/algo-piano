# Calibrating C6 against the brightness of the strike itself

**22 December 2026 · Steinway B, MIDI 84.** The recorded strike gets
*less* bright from soft to medium, then brighter at loud. We added this
to the C6 calibration and limited how much accuracy the fundamental (H1)
may lose. One of two random streams beat the previous
[joint fit](c6-joint.md) by 0.1%. The other was 2.0% worse. The rule set
before the run required both to agree.

**Decision.** Keep the joint fit as the research baseline and playback
unchanged. Keep the H1 limit for future searches. The largest remaining
problem is predicting loud strikes from softer ones, which fails on all
three keys tested.

[Results](../../internal/study/prediction/c6-contrast-study/result.csv) ·
[Means](../../internal/study/prediction/c6-contrast-study/mean.csv) ·
[Dips](../../internal/study/prediction/c6-contrast-study/dips.csv) ·
[Recorded steps by key](../../internal/study/prediction/c6-contrast-study/steps.csv) ·
[Fit](../../internal/study/prediction/c6_contrast_test.go)

## Is the dip a property of the piano?

Measure the second partial (H2) relative to H1 in the first window
(0–85 ms) of every development recording from C4 upwards. Constant
recording gain cancels. Values are changes in dB.

| Key | 32 → 80 | 80 → 127 |
|---|---:|---:|
| 60 | +7.9 | +2.0 |
| 62 | +8.3 | +1.2 |
| 64 | +3.1 | +1.9 |
| 67 | +4.9 | +1.8 |
| 70 | +10.7 | +1.5 |
| 73 | +9.4 | +2.8 |
| 76 | +21.1 | +0.3 |
| 81 | +10.4 | +7.7 |
| **84** | **−14.8** | **+10.3** |
| 88 | −5.5 | +8.5 |
| 93 | −8.2 | +3.0 |
| 98 | −2.1 | +6.2 |
| 101 | −6.2 | +4.2 |

The ratio rises at both steps on all eight keys up to 81. On all five
from 84 it falls first and then rises. That makes a minimum near medium a
treble pattern in this set. C6 has the largest fall. There is one
recording per key and dynamic, so the size of an individual step
may reflect the particular strike.

This is what a contact pulse with a spectral null at H2 would do as it
shortens with speed. It does not prove that mechanism or locate the
null between recordings. The previous advice to treat a dip as
unsupported was wrong.

## Did the new target help on C6?

Both arms start from the three joint fits and use the
[two-partial search](c6-dual.md#how-the-calibration-works). *Margin*
keeps the two-partial objective and limits the late H1 RMS on the two
training strikes to 0.2 dB above the joint fit. *Contrast* also gives half of
the weight to the error in first-window H2/H1. Each arm has two random
streams. All values below are for the omitted strikes. H1 and H2
pool the 17 later windows of all three.

| Fit | Whole-note distance | Late H1 RMS | Late H2 RMS | First-window ratio RMS |
|---|---:|---:|---:|---:|
| Joint fit | 0.28698 | 1.95 | 8.26 | 4.10 |
| Two-partial fit, no H1 limit | 0.30876 | 2.43 | 7.55 | 4.81 |
| Margin, stream 0 | 0.28901 | 2.08 | 7.42 | 4.29 |
| Margin, stream 1 | 0.29567 | 2.28 | 7.71 | 4.39 |
| Contrast, stream 0 | **0.28665** | **1.93** | 7.75 | 4.73 |
| Contrast, stream 1 | 0.29274 | 2.08 | 8.09 | 4.98 |

- **The H1 limit works.** It removes 60–91% of the distance regression of the
  unrestricted two-partial fit and keeps an H2 gain in both streams.
- **The contrast target is inconclusive.** It lowers distance and H1
  error relative to margin in both streams, but gives back part of the
  H2 gain. Its own quantity, the ratio on the omitted strike, got worse
  than in the joint fit.
- **The random stream matters as much as the objective.** Streams differ
  by 0.006–0.007 in distance. The two arms differ by 0.002–0.003. Earlier
  C6 searches used one stream, so differences of this size between them
  should not be interpreted. The original joint gain of 0.020 and the
  two-partial loss of 0.022 are larger.

### The preset rule

Replacing the baseline required mean distance no higher than the joint
fit, no omitted late H1 RMS more than 0.2 dB higher and a lower pooled
late H2 RMS, in both streams.

| Contrast stream | Distance | Largest H1 increase | H2 | Pass |
|---|---:|---:|---:|---|
| 0 | −0.0003 | +0.1998 dB | −0.51 dB | Yes, barely |
| 1 | +0.0058 | +0.3545 dB | −0.17 dB | No |

Neither margin stream passes.

### Which split can reproduce the dip?

The change in first-window H2/H1 from 32 to 80 is −14.8 dB in the
recording. Each entry is the same piano played at both speeds.

| Omitted | Joint | Contrast, stream 0 | Contrast, stream 1 | Trained on this step |
|---|---:|---:|---:|---|
| 32 | −4.9 | −5.8 | −7.8 | One side |
| 80 | −10.9 | −16.5 | −18.3 | One side |
| 127 | −5.0 | −6.0 | −5.9 | **Both sides** |

With loud omitted, both recordings of the step are in the training
set and count directly. The fit still finds only 40% of it. Changing the
objective cannot fix that. The search starts from a hammer about 20 times
stiffer than in the other splits and never leaves that region.
The two other splits do have a deep first-window minimum, at velocity
61–64 and 39–50 dB below H1. Its depth remains untested.

## Is C6 a special case?

We ran one shorter procedure on keys 81, 84 and 88 from their
[contact checkpoints](combined-calibration.md): eight rounds against late
H1, then eight against the contrast target with the same limit. This
tested the suspicion that the soft C6 recording is an outlier.

| Key | Late H1, omitted 32 | Late H1, omitted 80 | Late H1, omitted 127 | Late H2/H1 error, omitted 127 | Mean distance |
|---|---:|---:|---:|---:|---:|
| 81 | 6.01 → 4.11 | 2.23 → 2.40 | 2.67 → 2.72 | −26.2 → −25.4 | 0.3599 → 0.3709 |
| 84 | 6.25 → 5.52 | 1.46 → 0.95 | 1.21 → 1.18 | −11.8 → −12.7 | 0.3144 → 0.3148 |
| 88 | 2.74 → 2.62 | 1.86 → 1.34 | 0.45 → 0.79 | −7.1 → −5.3 | 0.2277 → 0.2419 |

- **Soft C6 is not clearly an outlier.** The soft strike is the hardest
  one for H1 on all three keys. Before fitting, key 81 is almost as bad.
  Afterwards C6 stays 1.4 dB worse. Its first-window ratio error is
  smaller than at 81, 4.4 against 9.5 dB. This does not settle the question.
- **Loud is too dull on every key when it is omitted.** The late ratio
  is 5–25 dB too low after fitting. C6 is in the middle.
- **The method did not transfer.** Mean distance rose on all three keys
  under this short budget, although pooled late H1 fell on all three.
  The budget is well below that of the joint study, so this does not
  contradict its result. It gives no support for applying the procedure
  across the keyboard.

## Limits that the search ran into

All 12 C6 winners in this experiment have a felt force exponent of 2, the
lowest allowed. So do the 20 best fits per split in both the joint and
the two-partial study. Every C6 search also started there, so this may
be a preference or a search that got stuck. Winners at 81 and 88 use
2 to 3. With soft omitted the C6 stiffness is also at its lower bound of
10⁹. All 12 winners came from the final round, so none has converged.

## What to do next

This has been run. The [shared law](c6-law.md) failed its preset rule.

Study the hammer law across the treble instead of tuning C6 alone.

1. Fit keys 81, 84, 88 and 93 with one force law and launch curve that
   vary smoothly with key. The change of sign between 81 and 84
   is a strong constraint that a single key cannot provide.
2. Start from hammers drawn over the whole range of stiffness and
   exponent, plus the existing fit. Extend both lower and upper
   bounds and report any winner on a bound.
3. Judge it first with loud omitted. Do not borrow settings from
   the other splits, because those have heard the loud recording.
4. Keep the 0.2 dB H1 limit. Use at least three streams and only accept
   gains larger than their spread.

## Method and verification

- The contrast objective is √(½D² + ½R²) with the strikes averaged
  before taking the root. D is the two-partial RMS over 22 windows and
  R the error in first-window H2/H1. Attack level, spectral and touch
  limits are unchanged. Dips between recordings are reported and
  never penalized.
- The rule, margin, streams and rounds were fixed in the code before
  scoring an omitted strike. C6 recordings have been studied repeatedly,
  so this remains a development check.
- The [ledger](../../internal/study/prediction/c6-contrast-study/search.csv)
  has 2,160 string trials, 202,641 hammer evaluations and 985 feasible
  trials. The fits took 45 minutes on 12 threads.
- The [verification](../../internal/study/prediction/c6_contrast_verify_test.go)
  rebuilds each parent choice and string proposal, then solves
  135 strikes directly. The largest energy residual is
  5.8 × 10⁻¹⁵ J and the largest relative waveform difference
  1.1 × 10⁻¹³. The largest step over nine let-off gaps is 2.850 dB.
- The [report](../../internal/study/prediction/calreport/contrast.go)
  recomputes objectives, limits and winners from the direct
  strikes and checks the two earlier fits against their archive.
- Only development keys were used. The [eight reserved keys](campaign.md#reserved-keys)
  remain untouched.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction c6-contrast-report c6-contrast-study
go test -count=1 -run '^(TestC6ContrastObjective|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, extract the [45 handoff inputs](c6-handoff.md) into
a fresh absolute FIELD_RUN directory. The two fits are independent.

```sh
set -e
export FIELD_RUN GOMAXPROCS=12 GOMEMLIMIT=2500MiB
go test -c -o "${FIELD_RUN:?}/contrast.test" .
for step in Fit Transfer Source Verify; do
  "$FIELD_RUN/contrast.test" -test.v -test.timeout=100m -test.run="^TestC6Contrast${step}$"
done
go run ../../../cmd/studies prediction c6-contrast-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr c6-contrast-study "$FIELD_RUN/report"
```
