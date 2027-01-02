# How close can any prediction come?

**2 January 2027 · Steinway B, 28 plain keys from MIDI 43 to 88.** With [a soundboard of its own](own-board.md), a key has a mean distance of 0.281 at a loudness that no fit has heard.
The goal is 0.25. Here we put the recordings themselves in the place of the model and look at what they reach.

**Finding.** *A recording of the same key at another loudness reaches 0.252.* The model is at 0.281, and was at 0.336 without a soundboard. So at an unheard loudness, the goal
asks for as much as a real recording of this piano gives. This also speaks against the plan to test a plate that drains the high notes less. Playback is unchanged.

[All strikes](../../internal/study/prediction/recorded-limits-study/recorded-limits.csv) ·
[Means](../../internal/study/prediction/recorded-limits-study/result.csv) ·
[Counts](../../internal/study/prediction/recorded-limits-study/counts.csv) ·
[Code](../../internal/study/prediction/recorded_limits_test.go)

## What was compared

Each of the 56 cases is one key and one strike, mf or ff, that the fit has not heard. Five sounds stand in for the model:

- **Lower limit:** the best single sound for this strike. The distance compares it with two views of the recording, the sum of both microphones and their power. No sound matches both.
- **One pattern for all:** the best sound that stays the same at all three loudnesses. It has heard them all.
- **Both heard:** the best such sound for the two strikes that the fit has heard.
- **Louder heard:** just the louder of these two, halfway between its views. That is ff for mf, and mf for ff.
- **No soundboard:** the model without one.

There is no rule and no verdict. We saw the same numbers in a first look before writing this down.

## Result

Mean distance at the unheard strike. Lower is better.

| Keys | Lower limit | One pattern for all | Both heard | Louder heard | Model | No soundboard |
|---|---:|---:|---:|---:|---:|---:|
| 43 to 57 | 0.152 | 0.200 | 0.277 | 0.245 | 0.284 | 0.413 |
| 58 to 76 | 0.113 | 0.173 | 0.257 | 0.232 | 0.248 | 0.272 |
| 79 to 88 | 0.115 | 0.207 | 0.320 | 0.304 | 0.346 | 0.359 |
| **All 28** | 0.126 | 0.189 | 0.277 | **0.252** | **0.281** | 0.336 |

Only the fundamental, after the first two frames:

| Keys | Lower limit | One pattern for all | Both heard | Louder heard | Model |
|---|---:|---:|---:|---:|---:|
| 43 to 57 | 0.073 | 0.082 | 0.104 | 0.094 | 0.118 |
| 58 to 76 | 0.052 | 0.081 | 0.123 | 0.111 | 0.110 |
| 79 to 88 | 0.099 | 0.163 | 0.255 | 0.234 | 0.286 |

- **The model is close to a real recording of another loudness.** 0.029 are missing. Without a soundboard it was 0.084.
- **Mf is easier than ff.** At mf the model is at 0.259 and the louder recording at 0.252. At ff they are at 0.302 and 0.251.
- **The fundamental of the high notes changes from strike to strike.** One pattern for all three loudnesses cannot get below 0.163 there, even if it has heard them all. Two recordings
  predict the third with 0.255. The model is at 0.286.

## What this means

**At most about 0.03 to 0.05 can be gained on the fundamental of the high notes** by a better prediction from two strikes. The model gives nearly the same pattern at every loudness. Another
plate would only replace it by another fixed pattern.

**The high notes do lose energy fast.** An [earlier page](smooth-plate.md) gave them 8 to 28 dB per second. That was one straight line through the first second. In fact the
fundamental falls by 6 to 20 dB in the first 0.2 seconds, and then levels off and beats. So the plate is not clearly too strong. In a first look at one fit per key,
a plate with a quarter of the effect was worse on all six keys at all loudnesses. Strings and hammer did not follow there, and the numbers are not archived.

**We do not know why the pattern changes.** It may depend on loudness or differ between any two strikes. There is one recording per loudness, so these data cannot tell.

## Next

Use what works: [fit soundboards to all three strikes and listen to them](c6-handoff.md#proposed-next-experiment).

## Method and limits

- The stand-ins are free in every frame and every frequency. They know the room and the microphones of this piano. A model has to earn both.
- A single pattern cannot follow how the tone gets brighter with loudness. So *one pattern for all* is a limit for the fundamental, but not for a model with a hammer.
- The part for the fundamental is relative to the whole spectrum. It is not the same split as in the earlier pages, so the numbers differ a little.
- The distances of the model agree with the [archived ones](own-board.md) to six digits.
- No recording was opened that was closed before. One piano, one room and one pair of microphones.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction recorded-limits-report recorded-limits-study
go test -count=1 -run '^(TestRecordedFrame|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, use the FIELD_RUN directory of the [own soundboards](own-board.md#reproduction) with its results in it. IOWA_DIR and
IOWA_CENTRAL hold the recordings.

```sh
set -e
export FIELD_RUN IOWA_DIR IOWA_CENTRAL
RECORDED_LIMITS=1 go test -count=1 -timeout=0 -v -run '^TestRecordedLimits$' .
go run ../../../cmd/studies prediction recorded-limits-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr recorded-limits-study "$FIELD_RUN/report"
```
