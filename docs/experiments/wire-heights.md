# Do fitted wire heights predict a strike they never heard?

**23 December 2026 · Steinway B, MIDI 64, 67, 70 and 73.** The
[refit](c6-refit.md) left one question open. With the soft strike in the
training set, free wire heights and a free hammer face seemed to predict the
omitted strike better. We noticed that after scoring, so this is the test on
four keys which that series had not fitted. The advantage did not repeat.

**Decision.** By the preset rule, use *equal heights and an even face* in every
prediction. The test found no benefit. It does not show that real heights
are equal. Playback is unchanged.

[Verdict](../../internal/study/prediction/wire-heights-study/verdict.csv) ·
[Prediction](../../internal/study/prediction/wire-heights-study/predict.csv) ·
[Training](../../internal/study/prediction/wire-heights-study/train.csv) ·
[Every fit](../../internal/study/prediction/wire-heights-study/result.csv) ·
[Search](../../internal/study/prediction/wire_heights_test.go)

## The rule

Every fit hears pp and one of mf and ff, and minimizes the mean distance. Four
arms refit strings and hammer with the same search.

| Arm | Wire heights and hammer face |
|---|---|
| Even | Equal heights, even face |
| Free | Fitted |
| Own | Copied from the free fit of this key for the other split |
| Other | Copied from the free fit of another key for this split |

The rule was fixed in the code before any omitted strike was scored.

1. **Prediction.** In every stream free has a lower mean distance than even on
   the omitted strikes, by more than the larger range between streams. It
   is also lower on at least three of the four keys.
2. **Identity.** The same two conditions for own against other, on the training
   strikes.

Only the first part decides. The second tells whether the values belong to
the key or merely add freedom.

The refit had proposed one set of heights for both splits. Such a set has
heard both omitted strikes, so it cannot be used to test prediction. The two
copied arms replace it. Own is never scored on the omitted strike for the same
reason.

## Strikes the fit never heard

Mean distance in streams 0–2. Lower is better. "All" decides.

| | Existing | Even | Free | Other |
|---|---:|---:|---:|---:|
| **All** | 0.289 | 0.266, 0.272, 0.269 | 0.276, 0.272, 0.280 | 0.279, 0.282, 0.271 |
| mf omitted | 0.260 | 0.250, 0.257, 0.253 | 0.248, 0.256, 0.257 | 0.258, 0.254, 0.246 |
| ff omitted | 0.318 | 0.283, 0.288, 0.285 | 0.304, 0.289, 0.303 | 0.300, 0.310, 0.295 |
| Key 64 | 0.350 | 0.316, 0.332, 0.324 | 0.318, 0.301, 0.316 | 0.327, 0.327, 0.306 |
| Key 67 | 0.222 | 0.210, 0.212, 0.216 | 0.213, 0.204, 0.215 | 0.215, 0.215, 0.217 |
| Key 70 | 0.317 | 0.291, 0.294, 0.288 | 0.311, 0.308, 0.307 | 0.319, 0.316, 0.294 |
| Key 73 | 0.268 | 0.249, 0.251, 0.248 | 0.261, 0.275, 0.283 | 0.254, 0.269, 0.266 |

- **Free fails both conditions.** It is behind by 0.009 and 0.011 in two streams
  and level in the third. It needed a lead of more than 0.008 in each. It is ahead on
  64 and 67 and behind on 70 and 73.
- **The loss is at ff.** With mf omitted, free and even are level.
- **Heights of the wrong key predict about as well as fitted ones.** The means over
  streams are 0.277 for other and 0.276 for free.
- **The even fits beat the existing ones on all four keys.** The existing fits had
  free heights, but also another goal and another search. This is not a clean
  comparison of the two models.

## Strikes the fit heard

| | Existing | Even | Free | Own | Other |
|---|---:|---:|---:|---:|---:|
| **All** | 0.227 | 0.221, 0.223, 0.221 | 0.203, 0.206, 0.207 | 0.216, 0.217, 0.215 | 0.218, 0.218, 0.219 |

- **Free fits better in all 24 cases.** Again pp gains most, from 0.213 to 0.188.
- **Key 73 shows overfitting.** It has the largest gain in training, from 0.220 to
  0.184, and the largest loss in prediction, from 0.249 to 0.273.
- **Identity is not shown.** Own is ahead of other on all four keys and in every
  stream, but by only 0.001–0.004. It needed more than 0.002 in each.
  The donor of own had also heard the same pp strike, which helps it.
- **Most of the gain is not specific to the key.** Copied values keep 36%
  of the free fit's gain over even with the own key's values and 20% with
  another key's.

The heights and face are not random. As a mean share of their search range they differ
between splits by 0.14 on 67 and 0.19 on 70, against 0.36 and 0.39 between
keys. On 64 and 73 the splits differ by 0.42 and 0.33, nearly as much
as the keys at 0.40 and 0.41. The comparison lets the outer wires swap, since the fit
hardly tells them apart.

## How firm is this?

The rule is strict. A small real benefit would fail it too. The
older keys also point the other way. We compared both studies after
scoring, on mf and ff with pp in training and the distance goal.

| Free minus even, omitted mf and ff | Stream 0 | Stream 1 | Stream 2 |
|---|---:|---:|---:|
| 76, 81, 84 and 88 (refit, suggested the test) | −0.007 | −0.035 | −0.014 |
| 64, 67, 70 and 73 (this test) | +0.009 | −0.000 | +0.011 |
| All eight | +0.001 | −0.017 | −0.002 |

Over all eight keys, free is level with even in two streams and ahead
in one. Its advantage may be real on some keys. We cannot tell which without
hearing the omitted strike, so a prediction cannot rely on it.

The setup favours free. Acoustic field, starting strings and the reference for the
level all come from fits with free heights.

## What to do next

The first point has been run. The [new field](field-refit.md) failed its rule because of the
top three keys.

1. **Refit the acoustic field with equal heights and an even face.** It is the last
   part that still depends on free heights. Include 93, 98 and 101, whose error
   is [not in the hammer](c6-omit.md).
2. Then repeat the prediction of omitted keys with one smooth hammer law. Its
   largest loss came from the local heights, which no longer count.
3. Accept the loss at pp for now. If it stays, look for a cause that all keys
   share before adding parameters per key.

The [handoff](c6-handoff.md#proposed-next-experiment) has the full proposal.

## Method and limits

- Hammer, strings, starts and search are those of the [refit](c6-refit.md#method-and-limits)
  with the distance goal. The level may span at most 2 dB against its reference. The
  velocity check applies. All 96 fits and all eight existing ones pass both.
- Four arms, four keys, two splits and three streams give 96 fits with
  25,309,440 trials. The search took about 84 hours of processor time.
- The donor of other is a different key in each stream. In half of the starts
  of both copied arms the outer wires are swapped.
- The hammer law has coordinates at keys 81 and 93. It is read at key 84 here, as in
  the search there. Only one key follows each law.
- A run with a tiny budget tested the code first. Its verdict was visible, but
  the rule was already fixed and did not change.
- The exponent is still not determined. Winners cover 1.5–4.5 in every arm.
- There is one recording per key and dynamic, and the acoustic field was fitted
  to development keys. This is a development check.
- The [verification](../../internal/study/prediction/wire_heights_verify_test.go)
  is the only step that reads an omitted strike. It solves 312 strikes directly
  and scores 288. The largest energy residual is 5.5 × 10⁻¹³ J and the largest
  relative waveform difference 1.1 × 10⁻¹³. All objectives repeat. The
  [report](../../internal/study/prediction/calreport/heights.go) recomputes
  winners, limits and the verdict.
- The archive contains the spread of the fitted heights, not their values.
- The [eight reserved keys](campaign.md#reserved-keys) remain untouched.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction wire-heights-report wire-heights-study
go test -count=1 -run '^(TestHeights|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, extract the [45 handoff inputs](c6-handoff.md) into
a fresh absolute FIELD_RUN directory. Set `SHARDS` to about half the number of
threads. The copied arms need every free fit, so they run second.

```sh
set -e
export FIELD_RUN GOMEMLIMIT=1500MiB GOGC=400
SHARDS=${SHARDS:-6}
go test -c -o "${FIELD_RUN:?}/heights.test" .
for name in Fit Copy; do
  jobs=()
  for ((i = 0; i < SHARDS; i++)); do
    REFIT_SHARD=$i/$SHARDS GOMAXPROCS=2 "$FIELD_RUN/heights.test" \
      -test.v -test.timeout=48h -test.run="^TestWireHeights$name\$" > "$FIELD_RUN/$name-$i.log" 2>&1 &
    jobs+=($!)
  done
  for job in "${jobs[@]}"; do wait "$job"; done
done
GOMAXPROCS=$((2 * SHARDS)) GOMEMLIMIT=6GiB "$FIELD_RUN/heights.test" \
  -test.v -test.timeout=3h -test.run='^TestWireHeightsVerify$'
go run ../../../cmd/studies prediction wire-heights-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr wire-heights-study "$FIELD_RUN/report"
```

Finished stages are kept. As in the refit, the search only repeats exactly on
the same type of processor.
A second verification of the same winners on another
processor differed only in rounding, by less than 10⁻¹³ dB in five rows of `settings.csv`.
