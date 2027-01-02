# Does a soundboard of its own help a key at an unheard loudness?

**2 January 2027 · Steinway B, 28 plain keys from MIDI 43 to 88.** [No soundboard suits all keys](shared-board.md). One fitted to a single key lowers its distance, but it may
only have learned the recordings by heart. So we fitted it to two strikes of a key and judged it on a third that is softer or louder.

**Decision.** *Yes. Give each key its own soundboard. At a loudness that no fit has heard, the mean distance falls from 0.336 to 0.281.* That is 0.055 better, where 0.015
was needed. Most of the gain is on the keys from 43 to 57. From 79 upwards there is almost none. Playback is unchanged so far.

[Verdict](../../internal/study/prediction/own-board-study/verdict.csv) ·
[Result per key](../../internal/study/prediction/own-board-study/result.csv) ·
[Costs for loud resonances](../../internal/study/prediction/own-board-study/costs.csv) ·
[Parts of the distance](../../internal/study/prediction/own-board-study/parts.csv) ·
[Test](../../internal/study/prediction/own_board_test.go)

## The test

Each fit hears two strikes of a key: pp and mf, or pp and ff. It is judged on the one left out. Strings, hammer and soundboard do not hear that one.

1. Strings and hammer follow without a soundboard, from earlier fits to the same two strikes.
2. The gains of 112 resonances are fitted to these two strikes. The other 27 keys choose the cost for loud resonances.
3. Strings and hammer follow once more, with this soundboard and with none. Both have the same start, effort and random numbers.

The rule was fixed before any of these fits. At the unheard strike, the own soundboard had to be at least 0.015 better than none in the mean of all keys and both choices, better at both mf
and ff, and keep all limits. A short trial on 60 and 72 then led to another set of costs. The rule did not change.

## Result

Mean distance. Lower is better.

| Strike | Keys | No soundboard | Own soundboard |
|---|---|---:|---:|
| **Not heard** | **All 28** | 0.336 | **0.281** |
| Not heard, mf | All 28 | 0.311 | 0.259 |
| Not heard, ff | All 28 | 0.360 | 0.302 |
| Not heard | 13 fresh keys | 0.335 | 0.290 |
| Not heard | 15 development keys | 0.336 | 0.273 |
| Heard | All 28 | 0.286 | 0.237 |

The gain depends on the range. These are strikes that were not heard:

| Keys | No soundboard | Own soundboard |
|---|---:|---:|
| 9 keys from 43 to 57 | 0.413 | 0.284 |
| 13 keys from 58 to 76 | 0.272 | 0.248 |
| 6 keys from 79 to 88 | 0.359 | 0.346 |

- **It is not learned by heart.** The gain at an unheard loudness, 0.055, is as large as at the heard ones, 0.049.
- **It helps almost everywhere.** 26 of the 28 keys improve. 79 loses 0.002 and 84 loses 0.013. At ff all 28 improve.
- **Fresh keys gain too,** 0.045 in the mean.
- **The gain is above the fundamental.** That part of the distance falls by about a quarter. How the fundamental swells and fades does not change at all.

## What this means

**A key needs a soundboard that fits it, and two strikes are enough to find one.** What it learns also holds at another loudness. It need not be the true soundboard. It can also make
up for errors of the strings that stay the same at every loudness.

**The unheard strikes still miss the goal of 0.25,** with a mean of 0.281. 10 of the 28 keys reach it, against 5 without a soundboard.

**From 79 upwards the error lies elsewhere.** There, 0.264 of the 0.346 come from how the fundamental swells and fades. Below 79 this part is only 0.07. It
[changes from strike to strike](recorded-limits.md) in the recordings too.

## Next

We compared the model [with the recordings themselves](recorded-limits.md) next. Now [fit soundboards to all three strikes and listen to them](c6-handoff.md#proposed-next-experiment).

## Method and limits

- One recording per key and loudness. Another recording of the same key at the same loudness was not tried.
- Each pair of heard strikes includes pp. Mf lies between the two that were heard, ff lies above them.
- Limits and starting values come from earlier studies, and some of those had heard all three strikes. Both sides of the comparison share them.
- All 56 choices took the same cost, 0.00002. With no cost at all the soundboards are almost as good.
- Strings and hammer used the present plate. The soundboard was fitted once and did not follow the strings again.
- All settings keep the limits of level and velocity. A fast and a complete solver agree on every best fit.
- The run took 49 minutes on up to 64 threads of a shared computer.
- No recording was opened that was closed before. One piano, one room and one pair of microphones.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction own-board-report own-board-study
go test -count=1 -run '^(TestOwnBoard|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, use the FIELD_RUN directory of the [shared soundboards](shared-board.md#reproduction) with its results in it. IOWA_DIR and
IOWA_CENTRAL hold the recordings. `REFIT_SHARD=i/n` gives one process every nth of 56 and then 112 fits.

```sh
set -e
export FIELD_RUN IOWA_DIR IOWA_CENTRAL
go test -c -o "${FIELD_RUN:?}/own.test" .
REFIT_SHARD=0/1 "$FIELD_RUN/own.test" -test.v -test.timeout=0 -test.run='^TestOwnBoardBare$'
OWN_GAINS=1 "$FIELD_RUN/own.test" -test.v -test.timeout=0 -test.run='^TestOwnBoardGains$'
REFIT_SHARD=0/1 "$FIELD_RUN/own.test" -test.v -test.timeout=0 -test.run='^TestOwnBoardFit$'
OWN_VERIFY=1 "$FIELD_RUN/own.test" -test.v -test.timeout=0 -test.run='^TestOwnBoardVerify$'
go run ../../../cmd/studies prediction own-board-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr own-board-study "$FIELD_RUN/report"
```
