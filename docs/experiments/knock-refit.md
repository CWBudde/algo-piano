# Do refitted strings and hammers improve with the new knock?

**27 December 2026 · Steinway B, MIDI 88, 93, 98 and 101.** The [knock up to 2 kHz](wide-knock.md) predicts unheard
keys better, but strings and hammers were fitted without it. They may have made up for the missing sound. We refitted
them with the knock in place and asked whether omitted strikes come closer.

**Decision.** *No. Keep the old strings and hammers.* The refit describes heard strikes better, with 0.404 instead
of 0.412. Omitted strikes get slightly worse, with 0.449 instead of 0.442. The new knock with the old strings remains
the best model of these keys. The rule for playback was not met, so playback is unchanged.

[Verdict](../../internal/study/prediction/knock-refit-study/verdict.csv) ·
[Result per key](../../internal/study/prediction/knock-refit-study/result.csv) ·
[Independent fits](../../internal/study/prediction/knock-refit-study/streams.csv) ·
[Strikes and parts](../../internal/study/prediction/knock-refit-study/strikes.csv) ·
[Failed fits](../../internal/study/prediction/knock-refit-study/fails.csv) ·
[Test](../../internal/study/prediction/knock_refit_test.go)

## The test

Each key uses the knock that has not heard this key. Knock and soundboard stay fixed. Only strings and hammers
move.

| Name | Strings and hammers | New knock |
|---|---|---|
| Old | from the [string search](string-search.md) | no |
| Added | the same | yes |
| Longer search | searched on from old | no |
| Refit | searched on from old | yes |
| Fresh | the whole search again from random strings | yes |

The longer search is the control. It and the refit start from the same strings and get the same number of trials and the
same random numbers. Fresh decides nothing.

| Point, on omitted strikes | Value | Needed | Holds |
|---|---:|---:|---|
| Refit closer than added, mean of the four keys | −0.007 | at least 0.020 | **No** |
| Its gain minus the gain of the longer search | −0.007 | above 0 | **No** |
| Largest rise on one key | 0.014 | at most 0.005 | **No** |
| Fits that fail the level or velocity check | 0 | at most 0, as in the control | Yes |

The rule was fixed before the first fit. The last point was not in the published plan. We added it before the
first fit, and it only makes the rule stricter.

## Result

Distance on omitted strikes. Lower is better.

| Key | Old | Longer search | Added | Refit | Fresh |
|---|---:|---:|---:|---:|---:|
| 88 | 0.178 | 0.178 | 0.178 | 0.177 | 0.178 |
| 93 | 0.634 | 0.636 | **0.625** | 0.640 | 0.647 |
| 98 | 0.514 | 0.513 | **0.481** | 0.487 | 0.490 |
| 101 | 0.528 | 0.528 | **0.483** | 0.493 | 0.492 |
| Mean | 0.463 | 0.464 | **0.442** | 0.449 | 0.452 |
| Mean of heard strikes | 0.444 | 0.442 | 0.412 | **0.404** | 0.405 |

- **The old strings did not make up for the missing knock.** Otherwise they would improve once it is there. Even a fresh
  search with the knock ends no better.
- **The loss lies around the note after the attack.** This part rises from 0.332 to 0.340. The low part, which the
  knock was made for, stays at 0.059.
- **The mean is worse in all three independent fits,** by 0.004 to 0.012. The amount is uncertain. Single fits
  of 93 and 101 change by −0.04 to +0.07.
- **A longer search without the knock changes nothing** on average. The strings were already searched far enough.
- **The refit repairs the level.** With the added knock, 5 of 24 old fits miss a level limit. After the refit none does.
  That costs a little accuracy on omitted strikes.

## Next

Strings and hammers of the top keys learn more about the strikes they hear without predicting the others better. More
search does not help here. The same gap between heard and omitted strikes is large at ff from 60 to 84, where the model is
more accurate and the cause easier to isolate. The [handoff](c6-handoff.md#proposed-next-experiment) has the plan.

## Method and limits

- Refit and longer search continue from the eight best stored fits with 16 searches of 1,000 trials and then 8 of 2,000.
  Fresh starts from 4,000 random strings and repeats all stages of the string search.
- Fits hear pp and either mf or ff. The other one is omitted and read only after the last fit. The rule averages both
  splits and three independent fits.
- The strengths of the knock were learned with the old strings of other keys. We did not refit both together.
- The strike point, hammer mass and stretch of the partials stay at early estimates, as in all earlier studies. They differ
  between the two splits of a key and may limit the prediction.
- 72 fits took six and a half hours on a shared computer with 80 threads.
- Each key has one recording per dynamic. All come from one piano, room and pair of microphones. These keys have been studied
  repeatedly, so this is a development check. The [eight reserved keys](campaign.md#reserved-keys) remain untouched.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction knock-refit-report knock-refit-study
go test -count=1 -run '^(TestKnockRefit|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, use the FIELD_RUN directory of the [string search](string-search.md#reproduction) with the fits of the
[wider knock](wide-knock.md#reproduction) in it. `REFIT_SHARD=i/n` gives one process every nth of 24 combinations of key, split
and random start.

```sh
set -e
export FIELD_RUN
go test -c -o "${FIELD_RUN:?}/refit.test" .
for name in Fit Verify; do
  "$FIELD_RUN/refit.test" -test.v -test.timeout=0 -test.run="^TestKnockRefit$name\$"
done
go run ../../../cmd/studies prediction knock-refit-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr knock-refit-study "$FIELD_RUN/report"
```
