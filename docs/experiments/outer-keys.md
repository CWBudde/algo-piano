# Does one setting per key also work outside 60 to 84?

**31 December 2026 · Steinway B, nine keys: MIDI 43, 46, 50, 53, 57, 88, 93, 98 and 101.** The keys from 60 to 84 each have
[one setting for pp, mf and ff](three-dynamics.md). We gave the other nine plain development keys one in the same way and asked how
close all eighteen come.

**Decision.** *One setting is enough on eight of nine keys. The goal of 0.25 is missed, because the model does not fit the three highest keys.*
Key 93 needs too much of a compromise, so the rule for all nine fails. The mean over eighteen keys is 0.273. Without 93, 98 and 101
it is 0.232. A setup mistake on 88 and 93 was [corrected after the first result](#corrected-after-the-first-result). It changes neither answer. Playback is unchanged.

[Verdict](../../internal/study/prediction/outer-keys-study/verdict.csv) ·
[Result per key](../../internal/study/prediction/outer-keys-study/result.csv) ·
[Parts of the distance](../../internal/study/prediction/outer-keys-study/parts.csv) ·
[Independent fits](../../internal/study/prediction/outer-keys-study/streams.csv) ·
[Best and worst fit](../../internal/study/prediction/outer-keys-study/spread.csv) ·
[First run](../../internal/study/prediction/outer-keys-study/first.csv) ·
[Test](../../internal/study/prediction/outer_keys_test.go)

## The test

Each key is fitted three times with the same effort: to pp and mf, to pp and ff, and to all three. The cost is how much further away the fit to
all three is than the other two on the strikes that those heard.

The rules were fixed before the first fit.

| Question | Point | Value | Needed | Holds |
|---|---|---:|---:|---|
| Is one setting enough? | Keys with a cost of at most 0.015 | 8 | 9 of 9 | No |
| Is the model close enough? | Mean of 18 keys and three dynamics | 0.273 | at most 0.25 | No |

The campaign aims at 0.25 on strikes that were *not* heard. These were all heard, so reaching it here would only have been a first step.

## Result

Mean distance over pp, mf and ff. Lower is better. "Before" is the setting that each key had before this study.

| Key | Before | Fits to two strikes | One setting | Cost |
|---|---:|---:|---:|---:|
| 43 | 0.258 | 0.227 | 0.232 | 0.005 |
| 46 | 0.266 | 0.241 | 0.243 | 0.003 |
| 50 | 0.246 | 0.227 | 0.230 | 0.002 |
| 53 | 0.303 | 0.230 | 0.232 | 0.002 |
| 57 | 0.380 | 0.356 | 0.360 | 0.004 |
| 88 | 0.182 | 0.161 | 0.171 | 0.011 |
| 93 | 0.456 | 0.371 | 0.406 | **0.035** |
| 98 | 0.529 | 0.513 | 0.513 | 0.000 |
| 101 | 0.523 | 0.501 | 0.508 | 0.007 |

| Keys | pp | mf | ff | All three |
|---|---:|---:|---:|---:|
| 43 to 57 | 0.275 | 0.248 | 0.255 | 0.259 |
| 60 to 84 | 0.248 | 0.203 | 0.220 | 0.223 |
| 88 to 101 | 0.496 | 0.343 | 0.360 | 0.400 |
| All 18 | 0.311 | 0.246 | 0.260 | 0.273 |

- **One setting is not what limits the model.** Even fits to only two strikes have a mean of 0.266 on the strikes that they heard.
- **The three highest keys fail for other reasons.** Their distance is 0.41 to 0.51. On 93 three quarters of it is the swelling and fading of
  the note itself, on 98 and 101 about half. On these two more than half of the distance at pp is sound below the note. Part of that is
  [background noise](background.md) of the recording, about a quarter of the whole error at pp.
- **57 is the worst of the low keys.** 0.214 of its 0.360 also lies in the swelling and fading of the note.
- **On 93 the cost depends on the soundboard.** There are two, one fitted without mf and one without ff. With the first the cost is 0.018,
  with the second 0.052. Both are too much, in all three independent fits. We have not tested whether a soundboard that has
  heard all three dynamics lowers it.

Strikes that neither fit nor soundboard have heard have a mean distance of 0.289 at mf and 0.337 at ff. They decide nothing here.

## Corrected after the first result

The first run left the [second direction of vibration](string-search.md) out on 88 and 93, although the earlier study had recommended it from 88 up. We noticed this
only when the result was known. 36 more fits give these two keys the second direction, with rules, effort and random numbers unchanged. All tables above
use them. [Both](../../internal/study/prediction/outer-keys-study/firstkeys.csv) are archived.

| | First run | Corrected |
|---|---:|---:|
| 88, one setting | 0.209 | 0.171 |
| 88, cost | 0.008 | 0.011 |
| 93, one setting | 0.431 | 0.406 |
| 93, cost | 0.035 | 0.035 |
| Mean of 18 keys | 0.276 | 0.273 |

## Next

Settings exist for 43 to 88. The [next test](c6-handoff.md#proposed-next-experiment) asks whether a key between two of them can take over their
strings and hammer. The three highest keys need a change of the model first.

## Method and limits

- The distance, ranges and random numbers are those of the [earlier fits](three-dynamics.md), without second hammers or strings. Every fit
  searches strings, hammer, strike point, stretch and pitch.
- 88 to 101 have the [second direction of vibration](string-search.md). 98 and 101 also have the [added knock](wide-knock.md) in the version that
  has not heard the key. Below 88 the second direction brought little, and the knock was clearly better only on 98 and 101.
- 43 to 57 had no fit with level wires. They start from their present calibration and 4,000 random strings instead of 1,000, half of them with a
  random hammer, and get a longer search.
- Pitch may move by 5 cents, and by 8 cents above 88, because earlier fits had already used that much there.
- A fast and a complete solver agree on every best fit.
- The code of the earlier fits was extended for this study. Repeating the whole earlier scoring and three of its fits gave the
  same numbers.
- The 162 fits of the first run took seventeen and a half hours on 64 threads of a shared computer, the other 36 under two hours.
- Each key has one recording per dynamic. All come from one piano, room and pair of microphones. These keys have been studied
  repeatedly, so this is a development check. The [eight reserved keys](campaign.md#reserved-keys) remain untouched.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction outer-keys-report outer-keys-study
go test -count=1 -run '^(TestOuterKeys|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, use the FIELD_RUN directory of the [knock up to 2 kHz](wide-knock.md#reproduction) with its results in it.
`REFIT_SHARD=i/n` gives one process every nth of 198 fits.

```sh
set -e
export FIELD_RUN
go test -c -o "${FIELD_RUN:?}/outer.test" .
for name in Fit Verify; do
  "$FIELD_RUN/outer.test" -test.v -test.timeout=0 -test.run="^TestOuterKeys$name\$"
done
go run ../../../cmd/studies prediction outer-keys-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr outer-keys-study "$FIELD_RUN/report"
```
