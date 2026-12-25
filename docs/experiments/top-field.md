# Can a new acoustic field still help the top keys?

**25 December 2026 · Steinway B, MIDI 88, 93, 98 and 101.** The present field was fitted with
strings that had hardly been searched in the treble. The [new search and the second
direction](string-search.md) found much better ones. That could leave something for a new field to
gain. A complete refit takes hours, so we first asked how much *any* field could gain.

**Decision.** By the preset limit, *do not refit the field*. Even gains that serve a single key lower the
distance on heard strikes by only 0.009, and the limit asked for 0.03. Keep the present field.
Playback is unchanged.

[Verdict](../../internal/study/prediction/top-field-study/verdict.csv) ·
[Result per key](../../internal/study/prediction/top-field-study/result.csv) ·
[Every fit](../../internal/study/prediction/top-field-study/bound.csv) ·
[Test](../../internal/study/prediction/top_field_test.go)

## The test

- **Strings and hammers stay.** They are the best fits with a second direction, in three streams and two
  splits. The same is repeated with the older strings for comparison.
- **Each key gets gains of its own** for the same resonances, fitted to the two strikes it has heard. A
  shared field has to serve all keys, so with these strings it cannot fit them better.
- **The limit was fixed before the run.** Refit the shared field only if the mean distance on the heard
  strikes of 93, 98 and 101 falls by at least 0.03.

## Result

Mean distance on heard strikes. Lower is better.

| Keys | Strings | Present field | Own gains | Own gains up to 30 | Predicts the other heard strike |
|---|---|---:|---:|---:|---:|
| 93, 98, 101 | Older | 0.581 | 0.573 | 0.569 | 0.606 |
| 93, 98, 101 | Second direction | 0.530 | **0.521** | 0.518 | 0.557 |
| 88 | Second direction | 0.184 | 0.182 | 0.181 | 0.191 |
| 93 | Second direction | 0.367 | 0.355 | 0.355 | 0.403 |
| 98 | Second direction | 0.615 | 0.609 | 0.606 | 0.636 |
| 101 | Second direction | 0.608 | 0.600 | 0.594 | 0.634 |

- **Better strings did not make room for a better field.** The possible gain is 0.009 with the new strings
  and 0.008 with the older ones.
- **The limit on the gains is not the reason.** Ten times the range adds 0.003.
- **The small gain does not look real either.** The last column fits the gains to one heard strike and
  scores the other. The result is worse than the present field on every key. That comparison
  favours the present field, because its strings and the field itself have heard both strikes.

## Where the remaining error sits

The same strikes with the present field, split as in the [limits of the treble](treble-limits.md#where-the-error-sits).
"Low" lies more than half an octave below the fundamental, and the attack is the first 128 ms.

| Key, dynamic | Attack | Later, low | Later, fundamental | Later, above | Total |
|---|---:|---:|---:|---:|---:|
| 93 pp | 0.05 | 0.07 | 0.21 | 0.03 | 0.36 |
| 93 mf | 0.04 | 0.02 | 0.27 | 0.01 | 0.34 |
| 93 ff | 0.07 | 0.03 | 0.31 | 0.00 | 0.42 |
| 98 pp | 0.06 | 0.45 | 0.13 | 0.12 | 0.75 |
| 98 mf | 0.05 | 0.21 | 0.21 | 0.04 | 0.50 |
| 98 ff | 0.04 | 0.12 | 0.29 | 0.00 | 0.45 |
| 101 pp | 0.06 | 0.42 | 0.16 | 0.10 | 0.75 |
| 101 mf | 0.07 | 0.17 | 0.24 | 0.01 | 0.50 |
| 101 ff | 0.06 | 0.09 | 0.29 | 0.00 | 0.45 |

- **On D7 and F7 the largest part at pp is sound far below the note.** At mf it is as large as the
  fundamental on D7 and still a third of the error on F7.
- **It shrinks the louder the strike.** Background noise of a constant level would do that. So would the
  knock of the action, if it depended little on the strike. This table cannot tell them apart.
- **If it is noise, no change to the model can remove it.** The fits then spend part of their effort on
  something that is not the piano.

The split was made after the verdict and decides nothing.

## Next

The [background of the original recordings](background.md) was then measured. It explains only a smaller part of
the low sound. Most of it belongs to the strike.

## Method and limits

- **Strings and gains were not searched together.** The strings were fitted to the present field, so a
  joint search could find a little more. The limit does not cover that.
- The resonances themselves stay. A [much richer soundboard](treble-limits.md) failed its rule with
  the older strings and was not repeated.
- Each fit takes 1,536 steps from the present gains, without a penalty and within ±3 like the shared
  field. For one heard strike the archive also lists three penalties. The table shows the fit without one.
- No omitted strike was read. The 96 heard strikes were solved directly, and their distances agree with
  the [archive of the strings](string-search.md) to 10⁻⁶.
- The present field comes from strings that heard the same strikes. This holds for every column.
- The run took nine minutes on 48 threads.
- There is one recording per key and dynamic. These keys have been studied repeatedly, so this is a
  development check.
- The [eight reserved keys](campaign.md#reserved-keys) remain untouched.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction top-field-report top-field-study
go test -count=1 -run '^(TestTopField|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, use the FIELD_RUN directory of the [string search](string-search.md#reproduction)
with its results in it.

```sh
set -e
export FIELD_RUN
go test -count=1 -v -timeout 3h -run '^TestTopFieldBound$' .
go run ../../../cmd/studies prediction top-field-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr top-field-study "$FIELD_RUN/report"
```
