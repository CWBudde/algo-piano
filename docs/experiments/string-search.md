# Does a second direction of vibration explain the treble?

**24 December 2026 · Steinway B, MIDI 88, 93, 98 and 101.** From 93 up the model misses how the
fundamental beats and fades. [Free tones](treble-tones.md) showed that D7 (98) and F7 (101) need more
tones than three wires can make in one direction. While preparing that test we found that the earlier
searches had hardly searched the strings. So this study asks three questions.

**Decision.** Two of three preset rules hold. *A better search of the same strings and a second
direction of vibration both predict strikes better that no fit has heard.* Together they lower the
error on the three top keys from 0.647 to 0.558. Uneven hammer contact fails on 93. Use the new
search from now on, and test the second direction on the keys below 88 before it becomes part of the
model. Playback is unchanged.

[Verdict](../../internal/study/prediction/string-search-study/verdict.csv) ·
[Result per key](../../internal/study/prediction/string-search-study/result.csv) ·
[Fading](../../internal/study/prediction/string-search-study/falls.csv) ·
[Every strike](../../internal/study/prediction/string-search-study/scores.csv) ·
[Every setting](../../internal/study/prediction/string-search-study/chains.csv) ·
[Search](../../internal/study/prediction/second_direction_test.go)

## The test

- **The search.** Earlier fits tried about 120 hammers for each change of the strings and changed the
  strings less than a thousand times. In the treble a fraction of a cent decides how the fundamental
  beats. The new search changes the strings 99,200 times per fit and adjusts the hammer now and then.
- **A second direction.** Real wires also vibrate across the line of the bridge. This gets its own
  tuning, decay, line of the bridge and line of the hammer, five numbers in all.
- **Uneven contact.** On 93 the fundamental fades faster the louder it is struck. Linear strings that
  are always excited in the same proportion cannot do that. A hammer that reaches the wires one after
  the other can. This frees two wire heights and two numbers for the hammer face.

| Arm | Strings | Hammer contact |
|---|---|---|
| Existing | [Earlier fit](field-refit.md) with the present field, wires up to 8 cents apart | Even |
| One | New search, above 88 up to 28 cents apart with a free pitch and wider decays | Even |
| Two | One, and the second direction | Even |
| Uneven | As one | Free |

Every fit hears pp and one of mf and ff. The third strike is omitted and scored at the end. The new
arms get the same number of trials and random starts. The rules were fixed before any omitted strike
was scored. An arm must be closer on the omitted strikes in every stream and in every part, with no
more fits that fail the level and velocity checks.

## Result

Change of the mean distance on omitted strikes. Negative is better.

| Question | Keys | Streams 0–2 | Parts | Holds |
|---|---|---|---|---|
| Search, one against existing | 93, 98, 101 | −0.039, −0.052, −0.047 | Keys −0.034, −0.066, −0.037 | **Yes** |
| Second direction, two against one | 98, 101 | −0.036, −0.051, −0.029 | Keys −0.013, −0.065 | **Yes** |
| Uneven contact, uneven against one | 93 | +0.071, +0.040, +0.092 | mf +0.066, ff +0.069 | **No** |

No fit fails the checks.

| Mean distance | Heard, existing | One | Two | Uneven | Omitted, existing | One | Two | Uneven |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| 88 | 0.231 | 0.226 | 0.184 | 0.190 | 0.212 | 0.212 | **0.178** | 0.200 |
| 93 | 0.425 | 0.389 | 0.367 | 0.363 | 0.719 | 0.685 | **0.634** | 0.752 |
| 98 | 0.663 | 0.623 | 0.615 | 0.615 | 0.592 | 0.526 | **0.514** | 0.524 |
| 101 | 0.654 | 0.632 | 0.608 | 0.625 | 0.630 | 0.592 | **0.528** | 0.593 |

- **The second direction leads on all four keys.** It is closer than one in 23 of 24 pairs of fits.
  Only 98 and 101 decide the rule.
- **It also helps on 88, which was meant as a control.** [Three free tones](treble-tones.md) are enough
  there. So the gain does not prove that the missing tones come from a second direction. It may be a
  better description of how the wires decay in general.
- **The gain of the search is not only its wider range.** The [arm wide](treble-limits.md) had nearly
  the same range and the old search. It reached 0.655 on the three top keys, one reaches 0.601.
- **On 93 the new search helps only at mf.** There it gains 0.083. At ff it loses 0.014.

## The fundamental against free tones

Distance of the fundamental alone on omitted strikes, the mean of mf and ff. Free tones have no
mechanics and serve as a yardstick.

| Key | Existing | One | Two | Three free tones | Six free tones |
|---|---:|---:|---:|---:|---:|
| 88 | 0.190 | 0.190 | 0.154 | 0.136 | 0.134 |
| 93 | 0.670 | 0.624 | 0.576 | 0.561 | 0.564 |
| 98 | 0.424 | 0.366 | 0.346 | 0.405 | 0.277 |
| 101 | 0.506 | 0.446 | 0.386 | 0.455 | 0.392 |

- **On F7 the strings now do as well as six free tones.**
- **On D7 they beat three free tones but stay behind six.** The second direction recovers less than
  a quarter of what one still lacked.

## Why uneven contact fails on 93

Fall of the fundamental between 85 and 853 ms, in dB.

| Key 93 | pp heard | mf omitted | ff heard | ff omitted |
|---|---:|---:|---:|---:|
| Recording | 13.9 | 20.8 | 28.9 | 28.9 |
| One | 13.3 | 13.2 | 13.4 | 13.1 |
| Two | 13.4 | 13.2 | 13.2 | 13.5 |
| Uneven | 14.1 | 20.4 | 23.6 | 15.1 |

- **Uneven contact can fade faster when struck harder.** No other arm can. Between two heard strikes
  it even finds the right fall.
- **It cannot tell from pp and mf what ff does,** and the distance is worse even at mf, where the fall
  is right.
- **The heights disagree.** They scatter over the whole range of ±150 µm from fit to fit. This is the
  same trouble as in the [test of the wire heights](wire-heights.md).

What makes 93 fade faster is still open.

## What this does and does not show

- **The settings of the second direction are poorly determined.** Its tuning, decay and angles differ
  from fit to fit, often in sign. Only on 101 do five of six fits put it 9 cents away. Read the
  gain as evidence for the prediction, not the numbers as properties of the piano.
- **On D7 all six fits put the outer wires about 18 cents apart** without a second
  direction, close to the 17 cents found [before](treble-limits.md).
- **An earlier conclusion was wrong.** The [limits of the treble](treble-limits.md) stated that the
  string search had converged. It had only stopped finding better hammers.
- **Results below 88 may change too.** In trials on heard strikes the new search gained 0.001 to
  0.009 on 64, 73 and 84, far less than in the treble.

## Next

Test the second direction on the nine keys from 60 to 84 with the new search. If it predicts
better there too, it belongs in the model, and the field can be fitted again with it. The
[handoff](c6-handoff.md#proposed-next-experiment) has the plan.

## Method and limits

- **Trials on heard strikes chose the arms and the budget.** They used stream 0 with mf omitted on
  64, 73, 84, 93, 98 and 101 and read no omitted strike. They already showed the gains on heard strikes.
- **The omitted strikes are not entirely new.** The field, the level limits and the existing
  hammers come from fits that heard them. This is the same for every arm.
- One has more freedom than the existing fit. That explains part of its lead on heard strikes, but not
  on omitted ones.
- On 88 the strings keep the earlier range, so that only the search differs.
- Each fit draws 4,000 random strings with four hammers each. The best 128 are improved in 400 rounds,
  the best 32 of them in another 1,000 and the best 8 in another 1,500. Every 50 rounds 40 hammers are
  tried. The 72 fits took just under six hours on a shared computer with 80 threads.
- The chains of a fit end within 0.03 of each other in training, but with different settings.
- A mistake in one column of the report was found in a rehearsal with throwaway fits and corrected
  after the fits had started. The rehearsal printed no score. Search and rules were not changed.
- The comparison with wide and with free tones was made after the verdict and decides nothing.
- There is one recording per key and dynamic. These keys have been studied
  repeatedly, so this is a development check.
- The [verification](../../internal/study/prediction/second_direction_verify_test.go) is the only step
  that reads an omitted strike. It solves 288 strikes directly, with a separate solver for the second
  direction. The largest energy residual is 4.3 × 10⁻¹⁴ and the largest relative waveform
  difference 6.0 × 10⁻¹¹.
- The [eight reserved keys](campaign.md#reserved-keys) remain untouched.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction string-search-report string-search-study
go test -count=1 -run '^(TestSecond.*|TestFastSupport|TestDamagedMeasurements)$' . ./coupling ./calreport
```

For a private rerun, copy the checkpoints of the [field refit](field-refit.md#reproduction)
to a new FIELD_RUN directory. It needs several hundred hours of processor time. `REFIT_SHARD=i/n` gives
one process every nth fit, so that several can run side by side.

```sh
set -e
export FIELD_RUN
go test -c -o "${FIELD_RUN:?}/strings.test" .
for name in Fit Verify; do
  "$FIELD_RUN/strings.test" -test.v -test.timeout=0 -test.run="^TestSecondDirection$name\$"
done
go run ../../../cmd/studies prediction string-search-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr string-search-study "$FIELD_RUN/report"
```
