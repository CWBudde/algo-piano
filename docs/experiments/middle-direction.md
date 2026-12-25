# Does the second direction of vibration also help below 88?

**25 December 2026 · Steinway B, the nine development keys from MIDI 60 to 84.** A second direction of
vibration [predicted omitted strikes better](string-search.md) on 88, 93, 98 and 101. On 88 nothing had
seemed to be missing. If it helps on all keys, it belongs in the model.

**Decision.** The preset rule holds, but *the gain is too small to matter.* The error on omitted
strikes falls from 0.267 to 0.263, and on C6 (84) it rises by 0.030. The rule asked for no minimum
gain, which was a mistake. Use the second direction from 88 up and keep the present fits below. This
choice was made after the result. Playback is unchanged.

[Verdict](../../internal/study/prediction/middle-direction-study/verdict.csv) ·
[Result per key](../../internal/study/prediction/middle-direction-study/result.csv) ·
[Fading](../../internal/study/prediction/middle-direction-study/falls.csv) ·
[Every strike](../../internal/study/prediction/middle-direction-study/scores.csv) ·
[Every setting](../../internal/study/prediction/middle-direction-study/chains.csv) ·
[Rule](../../internal/study/prediction/middle_direction_test.go)

## The test

- **One** gets the [new search](string-search.md#the-test) of the same strings. **Two** gets the same
  search and the second direction, five more numbers per key.
- The strings keep the range of the earlier fits, up to 8 cents apart and without a free pitch, as on 88.
- Every fit hears pp and one of mf and ff. The third strike is omitted and scored at the end.
- The rule was fixed before the first fit. On omitted strikes two must be closer than one in every
  stream and on at least seven of nine keys, with no more fits that fail the level and velocity checks.

## Result

| Point | Result | Needed | Holds |
|---|---|---:|---|
| Change in streams 0–2 | −0.0051, −0.0022, −0.0046 | all below 0 | Yes |
| Keys that are closer | 8 of 9 | 7 | Yes |
| Fits that fail the checks | 0 | at most 0 | Yes |

| Mean distance | Heard, existing | One | Two | Omitted, existing | One | Two |
|---|---:|---:|---:|---:|---:|---:|
| 60 | 0.283 | 0.263 | 0.253 | **0.295** | 0.310 | 0.309 |
| 62 | 0.205 | 0.200 | 0.180 | 0.251 | 0.240 | **0.223** |
| 64 | 0.214 | 0.203 | 0.187 | 0.319 | 0.319 | **0.302** |
| 67 | 0.149 | 0.143 | 0.141 | 0.212 | 0.203 | **0.201** |
| 70 | 0.301 | 0.298 | 0.291 | 0.289 | 0.286 | **0.281** |
| 73 | 0.220 | 0.219 | 0.166 | 0.247 | 0.246 | **0.235** |
| 76 | 0.117 | 0.114 | 0.107 | **0.162** | 0.165 | 0.163 |
| 81 | 0.272 | 0.270 | 0.219 | 0.365 | 0.358 | **0.348** |
| 84 | 0.317 | 0.314 | 0.289 | **0.262** | 0.275 | 0.304 |
| **Mean** | 0.231 | 0.225 | 0.204 | 0.267 | 0.267 | **0.263** |

## Why this is not a success

- **Most of the gain does not carry over.** Two improves heard strikes by 0.021 and omitted ones by
  0.004. On 88 to 101 omitted strikes gained at least as much on average as heard ones.
- **It helps only at mf.** Averaged over the keys, omitted mf strikes improve by 0.010 and omitted ff
  strikes get worse by 0.002.
- **It leads in only 35 of 54 pairs of fits.** In the treble it was 23 of 24. From key to key the
  change scatters by 0.014, more than three times its mean.
- **On C6 it is worse in five of six pairs,** although it matches the heard strikes better there.
- **The settings are poorly determined.** Its tuning, decay and angles mostly differ from stream to
  stream, often in sign, and some lie at the edge of their range.

## What else it shows

- **The new search does not help here.** One and the existing fits are equally close, 0.267. The old
  search held back the treble but not these keys.
- **Better strings are not what the middle needs most.** With either arm an omitted ff strike stays
  0.07 to 0.08 further away than a heard one. Most of that lies above the fundamental, after the attack.
  So the open question is how the upper tones change with the strength of the strike.

## Next

The next step was to fit the acoustic field again with the new strings of the top keys. A
[quick bound](top-field.md) showed that it has almost nothing to gain.

## Method and limits

- **The test cannot prove a second direction in the real strings.** The strings of the model are
  linear. They act the same at every dynamic, so an omitted strike of the same key tests them only
  mildly. This also holds for the [study of the treble](string-search.md).
- The omitted strikes are not entirely new. The field, the level limits and the existing hammers come
  from fits that heard them. This is the same for every arm.
- The breakdown by dynamic, pair and part of the spectrum was made after the verdict and decides nothing.
- Two has more freedom than one but gets the same number of trials.
- The complete run was rehearsed with throwaway fits before the start. The code was not changed
  afterwards. The 108 fits took just over nine hours on a shared computer with 80 threads.
- There is one recording per key and dynamic. These keys have been studied repeatedly, so this is a
  development check.
- The [verification](../../internal/study/prediction/second_direction_verify_test.go) is the only step
  that reads an omitted strike. It solves 486 strikes directly. The largest energy residual is
  8.7 × 10⁻¹³ and the largest relative waveform difference 1.4 × 10⁻¹¹.
- The [eight reserved keys](campaign.md#reserved-keys) remain untouched.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction middle-direction-report middle-direction-study
go test -count=1 -run '^(TestMiddleDirection|TestSecond.*|TestDamagedMeasurements)$' . ./coupling ./calreport
```

For a private rerun, copy the checkpoints of the [field refit](field-refit.md#reproduction)
to a new FIELD_RUN directory. It needs several hundred hours of processor time. `REFIT_SHARD=i/n` gives
one process every nth fit, so that several can run side by side.

```sh
set -e
export FIELD_RUN
go test -c -o "${FIELD_RUN:?}/middle.test" .
for name in Fit Verify; do
  "$FIELD_RUN/middle.test" -test.v -test.timeout=0 -test.run="^TestMiddleDirection$name\$"
done
go run ../../../cmd/studies prediction middle-direction-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr middle-direction-study "$FIELD_RUN/report"
```
