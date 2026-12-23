# Does the acoustic field improve without the top keys?

**23 December 2026 · Steinway B, the ten development keys from MIDI 60 to 88.**
The [last refit of the field](field-refit.md) predicted these ten keys better and 93, 98
and 101 worse. The three top keys have [problems of their own](treble-limits.md), and
we suspected that they spoil the field for the others. So we refitted it without them.

**Decision.** By the preset rule, *keep the present field*. The new one is better on
seven of ten keys, and the rule asks for eight. The suspicion was wrong too: the ten keys
gain no more without the top keys than with them. Playback is unchanged.

[Verdict](../../internal/study/prediction/middle-field-study/verdict.csv) ·
[Result per key](../../internal/study/prediction/middle-field-study/result.csv) ·
[Every strike](../../internal/study/prediction/middle-field-study/scores.csv) ·
[Search](../../internal/study/prediction/middle_field_test.go)

## The rule

Every fit hears pp and one of mf and ff. The field, the strings and the hammers are fitted to
those strikes, then scored on the omitted one. Everything but the set of keys repeats
the earlier refit. Use the new field up to key 88 only if all four points hold.

| Point | Result | Needed | Holds |
|---|---|---:|---|
| Lower mean distance in every stream | −0.002, −0.004, −0.007 | all below 0 | Yes |
| Keys that get closer | 7 of 10 | 8 | **No** |
| Largest loss of one key | +0.002 on key 84 | at most 0.01 | Yes |
| Failed level or velocity checks | none in either arm | no more than before | Yes |

**The rule was not blind.** We fixed it before scoring this field, but knew that the earlier
one meets the first three points on these keys. That makes the failure more telling.

## Result

Change of the mean distance on the omitted strikes against the present field. Lower is better.

| Key | Present field | Without the top keys | With them (earlier study) |
|---|---:|---:|---:|
| 60 | 0.295 | −0.002 | −0.002 |
| 62 | 0.251 | −0.005 | −0.007 |
| 64 | 0.319 | −0.022 | −0.022 |
| 67 | 0.212 | +0.000 | −0.001 |
| 70 | 0.289 | −0.003 | −0.003 |
| 73 | 0.247 | −0.004 | −0.003 |
| 76 | 0.162 | +0.001 | +0.001 |
| 81 | 0.365 | −0.010 | −0.009 |
| 84 | 0.262 | +0.002 | −0.008 |
| 88 | 0.212 | −0.000 | −0.005 |

- **Leaving out the top keys does not help.** The gain falls from about 0.006 to 0.004. Only
  84 and 88 differ much, the keys closest to the ones left out.
- **Half of the gain comes from key 64.** Without it the mean is 0.002 lower.
- **It helps only one split.** With ff omitted the new field is 0.010 better, with mf omitted
  0.001 worse.
- **Training improves by 0.003,** from 0.231 to 0.228. A shared field has little left to give.

Two refits have now gained at most 0.007 on these keys, with a mean distance of 0.26.
The field is not what limits them. We stop refitting it until the strings or the hammer change.

## Method and limits

- Two splits and three streams give six fields, each refitted in three rounds of 768 steps. They
  start from the present field of their split, which never heard the omitted dynamic.
- The new arm spent 3,267,000 trials. The present field's arm is the one of the earlier
  study, and the report checks that all its scores agree.
- Only the last four of the twelve supports along the bridges move, as before.
- There is one recording per key and dynamic. These keys have been studied
  repeatedly, so this is a development check.
- The [verification](../../internal/study/prediction/middle_field_verify_test.go) is the only step
  that reads an omitted strike. It solves 360 strikes directly. The largest energy residual is
  3.2 × 10⁻¹³ J and the largest relative waveform difference 2.7 × 10⁻¹³.
- The [eight reserved keys](campaign.md#reserved-keys) remain untouched.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction middle-field-report middle-field-study
go test -count=1 -run '^(TestMiddleField|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, use the FIELD_RUN directory of the [earlier refit](field-refit.md#reproduction)
with its results in it. It takes about two and a half hours on twelve threads.

```sh
set -e
export FIELD_RUN
go test -c -o "${FIELD_RUN:?}/middle.test" .
for name in Fit Verify; do
  "$FIELD_RUN/middle.test" -test.v -test.timeout=24h -test.run="^TestMiddleField$name\$"
done
go run ../../../cmd/studies prediction middle-field-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr middle-field-study "$FIELD_RUN/report"
```
