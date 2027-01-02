# A soundboard for every open key, fitted to all loudnesses

**2 January 2027 · Steinway B, 28 plain keys from MIDI 43 to 88.** [A soundboard of its own helps a key](own-board.md), even at a loudness that it has not heard. Here each
key hears all three strikes, so that the model can be listened to.

**Result.** *With its own soundboard, a key has a mean distance of 0.241 at strikes that it has heard. The goal there is 0.25.* Without one it is 0.291. But one of the four rules
fails by a hair, and the keys do not get louder as they should. Playback is unchanged, and nobody has judged the sound yet.

[Verdict](../../internal/study/prediction/every-board-study/verdict.csv) ·
[Result per key](../../internal/study/prediction/every-board-study/result.csv) ·
[Loudness](../../internal/study/prediction/every-board-study/louder.csv) ·
[Between the strikes](../../internal/study/prediction/every-board-study/between.csv) ·
[Parts of the distance](../../internal/study/prediction/every-board-study/parts.csv) ·
[Test](../../internal/study/prediction/every_board_test.go)

## The test

1. Start from strings and hammers that were fitted to pp, mf and ff [without a soundboard](smooth-plate.md).
2. Fit the gains of 112 resonances to the three strikes of each key, with the cost that won before.
3. Strings and hammer follow with this soundboard and with none. Both have the same start, effort and random numbers.

Each key has two fits with different early calibrations. Four rules were fixed before any of these fits:

| Rule | Value | Needed | Holds |
|---|---:|---:|---|
| Mean distance | 0.241 | at most 0.25 | yes |
| Better than no soundboard at pp, mf and ff | 0.038, 0.055, 0.058 | above 0 | yes |
| Within the limits of level and velocity | all 56 fits | all | yes |
| A louder strike is never softer by more than | 0.057 dB | 0.05 dB | **no** |

The last one fails for one of the two fits of 84, between the velocities 40 and 43. Without a soundboard the same fit misses by more, 0.077 dB. In the other 55 fits with a soundboard, a
louder strike is never softer at all.

## Result

Mean distance at strikes that were heard. Lower is better.

| Keys | No soundboard | Own soundboard |
|---|---:|---:|
| 9 keys from 43 to 57 | 0.382 | 0.264 |
| 13 keys from 58 to 76 | 0.225 | 0.204 |
| 6 keys from 79 to 88 | 0.297 | 0.285 |
| 13 fresh keys | 0.286 | 0.245 |
| 15 development keys | 0.295 | 0.237 |
| **All 28** | 0.291 | **0.241** |

- **All 28 keys improve.** 18 of them reach 0.25, against 9 without a soundboard.
- **The keys from 43 to 57 gain most,** as before. They miss 0.25 mostly because of 55 and 57, both near 0.37.
- **From 79 upwards little changes.** There the fundamental swells and fades differently [from strike to strike](recorded-limits.md).
- **The tone changes evenly between the strikes.** From one velocity to the next, the spectrum never moves by more than 0.033 with the soundboard. Without one the largest step is 0.051.

## The keys do not get louder as they should

The distance compares sounds of equal loudness. So no fit was told how much louder ff is than pp. We measured it afterwards, without a rule.

| From pp to | Recorded: least, median, most | Model with own soundboard | Mean error | Largest error |
|---|---:|---:|---:|---:|
| mf | 6, 14, 24 dB | 6, 14, 23 dB | 3.6 dB | 9.4 dB |
| ff | 19, 24, 33 dB | 9, 21, 32 dB | 5.1 dB | 14.9 dB |

On 10 of the 28 keys, ff is wrong by more than 6 dB. The worst are 88, 57, 84 and 53, which are 10 to 15 dB too soft at ff. In a scale that would be plain to hear. Without a soundboard it
is no better, with a mean error of 6.1 dB at ff. The cause is not the soundboard. Each fit was free to pick its own hammer speeds for pp and ff.

This needs recordings that share one gain, and they seem to. In a quick look, the noise before the strike lay between −93 and −83 dB in all 78 of the 84 takes where it could be measured,
while the notes differ by up to 40 dB. We did not archive these numbers. [Three other keys](background.md) had shown the same.

## Listening

A private page hides the recording, the model with its soundboard and the model without behind A, B and C. The listener rates how close each is to the recording. There are 84 such trials,
and the first 12 cover all ranges. Nine keys can also be heard from soft to loud in eight steps, five of them at loudnesses that no fit has heard.

For each key the page uses the fit that is closer to the recordings. The clips of a trial are made equally loud, so they do not show the error in loudness. The page holds
recordings and stays outside Git. **It has not been rated yet.**

## What this means

**Own soundboards bring the heard strikes to the goal.** This is no forecast. At a loudness that was not heard, [the distance is 0.281](own-board.md).

**They are not ready for playback.** The loudness has to come first, and then the verdict of a listener.

## Next

[Fit the loudness as well](c6-handoff.md#proposed-next-experiment).

## Method and limits

- All distances here are at strikes that the fits have heard.
- The soundboard was fitted once and did not follow the strings again.
- Clips last one second, like the fits. What comes after was not tested.
- The model has no room noise, so a listener can tell the recording from it by its noise.
- The levels between the strikes come from the fast solver. Both solvers agree at the three strikes.
- The run took 55 minutes on up to 64 threads of a shared computer.
- No recording was opened that was closed before. One piano, one room and one pair of microphones.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction every-board-report every-board-study
go test -count=1 -run '^(TestEveryBoard|TestEveryOrder|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, use the FIELD_RUN directory of the [own soundboards](own-board.md#reproduction) with its results in it. It also needs the fits of the
[plates](smooth-plate.md#reproduction). IOWA_DIR and IOWA_CENTRAL hold the recordings. `REFIT_SHARD=i/n` gives one process every nth of 112 fits. EVERY_LISTEN is the
file for the page, which should lie outside the repository.

```sh
set -e
export FIELD_RUN IOWA_DIR IOWA_CENTRAL EVERY_LISTEN
go test -c -o "${FIELD_RUN:?}/every.test" .
run() { "$FIELD_RUN/every.test" -test.v -test.timeout=0 -test.run="^$1\$"; }
EVERY_GAINS=1 run TestEveryBoardGains
REFIT_SHARD=0/1 run TestEveryBoardFit
EVERY_VERIFY=1 run TestEveryBoardVerify
EVERY_SOUNDS=1 run TestEveryBoardSounds
run TestEveryBoardListen
go run ../../../cmd/studies prediction every-board-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr every-board-study "$FIELD_RUN/report"
```
