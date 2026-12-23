# Does the acoustic field improve with equal wire heights?

**23 December 2026 · Steinway B, the 13 development keys from MIDI 60 up.**
The present field was fitted together with free wire heights. The
[test of those heights](wire-heights.md) dropped them from predictions, so the field
was the last part that still depended on them. We refitted it with equal heights and
an even hammer face.

**Decision.** By the preset rule, *keep the present field*. The new one predicts keys
60 to 88 slightly better and 93, 98 and 101 worse. Playback is unchanged.

[Verdict](../../internal/study/prediction/field-refit-study/verdict.csv) ·
[Prediction](../../internal/study/prediction/field-refit-study/predict.csv) ·
[Training](../../internal/study/prediction/field-refit-study/train.csv) ·
[Every fit](../../internal/study/prediction/field-refit-study/result.csv) ·
[Search](../../internal/study/prediction/field_refit_test.go)

## The rule

Every fit hears pp and one of mf and ff, and minimizes the mean distance. The field
is shared, so it must not have heard the omitted strike of any key. Both arms
continue the same fits with the same rounds and the same random numbers.

| Arm | Acoustic field |
|---|---|
| Old | The present one |
| New | Refitted before each of three rounds to the strings and hammers found so far |

The rule was fixed in the code before any omitted strike was scored. Use the new
field only if all four points hold.

1. **Prediction.** In every stream new has a lower mean distance than old on the
   omitted strikes, by more than the larger range between streams.
2. **No loss.** No key from 60 to 88 loses more than 0.01.
3. **Attack.** The attack error falls on each of 93, 98 and 101.
4. **Checks.** New has no more fits that fail the level or velocity check.

## Result

| Point | Stream 0 | Stream 1 | Stream 2 | Needed | Holds |
|---|---:|---:|---:|---:|---|
| Prediction | −0.004 | −0.002 | +0.006 | below −0.007 | No |

| Point | Value | Needed | Holds |
|---|---|---:|---|
| Largest loss from 60 to 88 | +0.001 on key 76 | at most 0.01 | Yes |
| Attack on 93, 98, 101 | −0.033, +0.010, −0.023 | all below 0 | No |
| Failed checks | none in either arm | no more than old | Yes |

Mean distance on the omitted strikes in streams 0–2. Lower is better.

| | Existing | Old field | New field |
|---|---:|---:|---:|
| **All** | 0.341 | 0.350, 0.354, 0.347 | 0.346, 0.352, 0.353 |
| Keys 60 to 88 | 0.263 | 0.261, 0.265, 0.259 | 0.254, 0.260, 0.252 |
| Keys 93, 98 and 101 | 0.602 | 0.646, 0.652, 0.643 | 0.652, 0.660, 0.689 |

- **Below 93 the new field is ahead in every stream,** by 0.005–0.007. Nine of the ten keys
  gain on average. Key 64 gains most, 0.022, and all of it with ff omitted. We noticed
  this split of the keys after scoring. The lead is also no larger than the range between
  streams, so it would not pass the first point on its own.
- **From 93 up it is behind in every stream.** The largest loss is 0.065 on
  key 98 in stream 2.
- **Training improves everywhere but little,** from 0.312 to 0.308.
- **The existing fits still predict the top keys best.** Free wire heights cannot be
  the reason to keep them, but it shows that the even fits of these keys are not good.

## Could any field fix the top keys?

This part explains the result and does not decide anything. It uses training strikes only.
Give each key gains of its own for the same resonances and compare
with the shared field.

| Mean distance on training strikes | Shared | Own gains | Own gains up to 30 |
|---|---:|---:|---:|
| Keys 60 to 88 | 0.228 | 0.224 | 0.223 |
| Keys 93, 98 and 101 | 0.576 | 0.572 | 0.569 |

**No.** Even a field that serves a single key removes less than 0.01 of 0.58. The 12
supports are not the problem, and neither is the limit on the gains. The attack error
sits below the fundamental on 101 (82%), around it on 93 (76%) and in both places
on 98.

The next study asks [what limits these keys](treble-limits.md) instead.

## Method and limits

- Two splits and three streams give six fields. Every field starts from
  the present one of its split, which never heard the omitted dynamic.
- The field has twelve supports along the bridges. Only the last four move. The one
  before also carries key 57, so no key below 60 changes.
- Each refit takes 768 steps over 26 strikes. A trial on training strikes set that number.
  192 stopped short and 3072 gained nothing more.
- Eight keys start from the even fits of the [refit](c6-refit.md) and the
  [test of the wire heights](wire-heights.md). Keys 60, 62, 93, 98 and 101 got new
  ones with the same search.
- The two arms spent 8,494,200 trials after the base fits.
- A run with a tiny budget tested the code first, after the rule was fixed.
- There is one recording per key and dynamic. These keys have been studied
  repeatedly, so this is a development check.
- The [verification](../../internal/study/prediction/field_refit_verify_test.go)
  is the only step that reads an omitted strike. It solves 780 strikes directly. The
  largest energy residual is 5.5 × 10⁻¹³ J and the largest relative waveform
  difference 2.4 × 10⁻¹³. A second run on another processor gave the same scores. The [report](../../internal/study/prediction/calreport/board.go)
  recomputes winners, checks and the verdict.
- The [eight reserved keys](campaign.md#reserved-keys) remain untouched.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction field-refit-report field-refit-study
go test -count=1 -run '^(TestFieldRefit|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, use the FIELD_RUN directory of the [refit](c6-refit.md#reproduction)
with the results of the [wire heights](wire-heights.md#reproduction) in it. Set `SHARDS`
to about a sixth of the number of threads for the first step.

```sh
set -e
export FIELD_RUN GOGC=300
SHARDS=${SHARDS:-6}
go test -c -o "${FIELD_RUN:?}/field.test" .
for step in Base:$SHARDS Fit:6; do
  name=${step%:*} count=${step#*:} jobs=()
  for ((i = 0; i < count; i++)); do
    REFIT_SHARD=$i/$count GOMAXPROCS=$(( ($(nproc) + count - 1) / count )) GOMEMLIMIT=9GiB "$FIELD_RUN/field.test" \
      -test.v -test.timeout=48h -test.run="^TestFieldRefit$name\$" > "$FIELD_RUN/$name-$i.log" 2>&1 &
    jobs+=($!)
  done
  for job in "${jobs[@]}"; do wait "$job"; done
done
for name in Verify Bound; do
  "$FIELD_RUN/field.test" -test.v -test.timeout=6h -test.run="^TestFieldRefit$name\$"
done
go run ../../../cmd/studies prediction field-refit-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr field-refit-study "$FIELD_RUN/report"
```
