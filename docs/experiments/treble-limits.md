# What limits the keys from 93 up?

**23 December 2026 · Steinway B, MIDI 93, 98 and 101.** The model misses these keys
by about 0.65 on strikes it has not heard, against 0.26 from 60 to 88. A
[refitted acoustic field](field-refit.md) did not help. We tested whether the
soundboard or the string search is to blame. Neither explains more than a small part.

> **Corrected on 24 December 2026.** The string search in this study was too weak. A
> [better one](string-search.md) lowers the omitted distance of the same strings from 0.647 to 0.601.
> The measurements below stand, but not the conclusion that more fitting is no use.

**Decision.** By the preset rule, *more fitting of this model is no use on these keys*.
Leave them out when the field is fitted again. Most of what stays wrong at mf and ff
is how the fundamental rises and falls after the attack. That points to the string
model itself. On D7 (key 98) we found one likely cause. Its three wires seem to be tuned further
apart than the search allowed. Playback is unchanged.

[Verdict](../../internal/study/prediction/treble-limits-study/verdict.csv) ·
[Result per key](../../internal/study/prediction/treble-limits-study/result.csv) ·
[Where the error sits](../../internal/study/prediction/treble-limits-study/where.csv) ·
[Recordings alone](../../internal/study/prediction/treble-limits-study/floors.csv) ·
[Search](../../internal/study/prediction/treble_limits_test.go)

## The test

Every fit hears pp and one of mf and ff. All arms start from the fits that kept the
present field.

| Part | Arm | What changes |
|---|---|---|
| Soundboard | Own | Each key gets its own gains for the 112 present resonances |
| | Slow | And 80 more that ring four times as long |
| | **Rich** | And 200 more, a free level of the direct sound and an 8 ms delay |
| Strings | Near | Continue the present search |
| | **Global** | Start anywhere in the range of the strings, with the same number of trials |
| | **Wide** | As global, with the wires up to 28 cents apart instead of 8 and a free pitch |

Rich is far too free for an instrument. With 393 gains for one key it bounds what a
better linear soundboard could do with these strings.

The rule was fixed in the code before any omitted strike was scored. A part limits
the top keys if both points hold. Compare rich with the present fit, and global and wide
with near.

1. In every stream the mean distance on the omitted strikes falls by more than 0.03.
2. It falls on each of the three keys.

**Wide was added later.** After the verdict on the other arms we noticed that the resonances
of the [recorded D7](d7-modes.md) spread over about 20 cents. No arm could reach that. A trial on
training strikes confirmed that D7 wants more than 8. The rule for wide was fixed before its own
omitted strikes were scored, but not before those of the other arms.

## Result

Change of the mean distance on omitted strikes. Negative is better.

| | Stream 0 | Stream 1 | Stream 2 | Key 93 | Key 98 | Key 101 | Holds |
|---|---:|---:|---:|---:|---:|---:|---|
| Soundboard | −0.023 | −0.028 | −0.017 | −0.053 | −0.005 | −0.010 | No |
| Strings, global | −0.001 | +0.007 | +0.005 | +0.018 | −0.020 | +0.013 | No |
| Strings, wide | +0.005 | +0.005 | +0.016 | +0.060 | −0.031 | −0.003 | No |

| Mean distance, 93, 98 and 101 | Heard | Omitted |
|---|---:|---:|
| Present fit | 0.581 | 0.647 |
| Own gains | 0.574 | 0.640 |
| Slow | 0.548 | 0.632 |
| Rich | 0.541 | 0.624 |
| Strings, near | 0.580 | 0.646 |
| Strings, global | 0.575 | 0.650 |
| Strings, wide | 0.575 | 0.655 |

- **A better soundboard would help a little.** Rich is ahead in every stream and on each
  key, but it removes only 4% of the error. Most of that is on 93, where own
  gains alone already bring 0.040 of the 0.053. There the shared field is part of the
  problem.
- **More rounds of the present string search do not help.** Another 93 rounds per chain lower
  the training error by 0.0004 on average. We first read this as convergence. That was wrong. A
  [search that changes the strings far more often](string-search.md) finds better ones on all
  three keys.
- **Very different strings do almost equally well.** Global starts end within 0.034 of near
  in training in all 18 cases, and nine of them behind it. On 93 and 101 the recordings
  hardly determine the strings in this model.

## D7 needs a wider unison

Distance between the outermost wires in cents, for the winners of arm wide.

| Key | mf omitted, streams 0–2 | ff omitted, streams 0–2 |
|---|---:|---:|
| 93 | 14.4, 7.2, 6.4 | 5.2, 7.0, 4.5 |
| **98** | **16.9, 16.8, 16.9** | **17.2, 11.1, 17.4** |
| 101 | 3.9, 3.1, 2.3 | 3.8, 2.9, 8.0 |

- **On D7 five of six fits agree on about 17 cents.** They started at random and
  heard different strikes. In the [earlier analysis](d7-modes.md) the two outer resonance groups
  also lie 17 cents apart. It used another method, but partly the same recordings. The fits do
  not agree on the middle wire.
- **D7 also predicts better.** Its omitted distance falls from 0.591 to 0.560, by 0.027–0.035 in
  every stream. The later fundamental gains most, from 0.32 to 0.26 at mf.
- **This is one key, picked after scoring.** Global already gains 0.020 on D7 without the wider range.
  On 93 wide fits the heard strikes better and loses 0.060 on the omitted ones.

## Where the error sits

The distance of the present fit on strikes it heard, split by time and frequency. The
first 128 ms are the attack. "Low" lies more than half an octave below the
fundamental.

| Key, dynamic | Attack | Later, low | Later, fundamental | Later, above | Total |
|---|---:|---:|---:|---:|---:|
| 93 pp | 0.05 | 0.06 | 0.31 | 0.03 | 0.44 |
| 93 mf | 0.04 | 0.01 | 0.32 | 0.01 | 0.38 |
| 93 ff | 0.06 | 0.03 | 0.36 | 0.01 | 0.45 |
| 98 pp | 0.06 | 0.44 | 0.15 | 0.12 | 0.77 |
| 98 mf | 0.05 | 0.19 | 0.32 | 0.03 | 0.59 |
| 98 ff | 0.04 | 0.10 | 0.37 | 0.00 | 0.52 |
| 101 pp | 0.07 | 0.42 | 0.15 | 0.10 | 0.74 |
| 101 mf | 0.07 | 0.14 | 0.39 | 0.01 | 0.61 |
| 101 ff | 0.07 | 0.08 | 0.39 | 0.00 | 0.53 |

- **At mf and ff the later fundamental is the largest part on all three keys.** Rich changes
  it by at most 0.01. Global gains up to 0.03 and wide up to 0.06, both on D7 at mf. A linear
  soundboard only filters what the strings deliver.
- **At pp on 98 and 101 the later low band is the largest part.** In the recording
  this band falls by only 4 and 7 dB between 0.4 and 0.9 seconds, while the fundamental
  falls by 11 and 15 dB. [Earlier measurements](soft-treble.md#why-the-first-few-milliseconds-matter)
  found it within 2 dB of a later background window. Much of this error may be background
  noise and says little about the piano. A [later measurement](background.md) found that it explains 37% and
  21% of this sound. The rest comes with the strike.

## Is a lower error possible?

Two numbers from the recordings alone, for mf and ff.

| Mean distance | 93 | 98 | 101 |
|---|---:|---:|---:|
| Two microphone views, lower bound | 0.17 | 0.11 | 0.19 |
| The other recording, mf for ff and back | 0.58 | 0.40 | 0.46 |
| Present fit, omitted | 0.72 | 0.59 | 0.63 |

- **Yes.** Every model produces one signal, which is compared with both the mono and
  the power view. Where these differ, the error cannot reach zero. That explains less than a
  third.
- **A recording at another loudness predicts mf and ff better than the model.** It has
  an advantage, since it supplies both views and the same room. But the way the
  sound develops clearly repeats between the dynamics, and the model does not capture it.
- **The target of 0.25 is out of reach here for now.** It may still be reachable as a mean
  over all keys.

## What to do next

1. **Give the strings of the top keys more freedom, in steps.** Real strings
   also vibrate parallel to the soundboard, so three wires can give six
   close resonances. The recorded D7 needs more than three. First bound the gain without
   mechanics. Fit three and six decaying tones per key to the band around the fundamental,
   shared by both heard strikes, and predict the omitted one. Build the second direction
   into the string model only if six tones predict better on each key.
2. **Raise the limit on the detuning** in every later string search on these keys. Eight cents
   exclude the best D7. Keep the limit as a guard on 93, where more freedom hurts.
3. **Leave 93 and above out of the next field.** The new field was ahead on 60 to 88 in all
   three streams. Refit it without the top keys and test that alone.
4. **Weight late frames by their distance from the background,** or report pp on the
   top keys separately. This needs a noise measurement from the original
   recordings.

## Method and limits

- The arms follow from trials on training strikes in stream 0. They showed that own
  gains hardly help, that richer soundboards reach 0.58–0.61 on 98 and 101 and that base
  damping and strike point add nothing to the search. They also ruled out tuning. Shifting the
  pitch by up to 12 cents never lowered the error of any of 26 fits by more than
  0.012. These trials are not in the archive.
- Soundboard gains are limited to ±3 for own and ±30 otherwise. Fitting one heard strike
  and predicting the other chooses the penalty from four values. Each fit takes 800
  steps. Rich may not have fully converged. On key 98 with ff omitted it ends behind
  slow in training.
- Rich keeps the strings of the present fit. A joint search of both parts was not run.
- Keys 81, 84 and 88 are a control for the soundboard. Rich lowers their omitted
  distance from 0.280 to 0.272 but makes 84 worse.
- Global and wide draw 1,500 random sets of strings with 20 hammers each, then improves the best
  eight in 60 rounds. Near improves the present three finalists in eight chains of 93
  rounds.
- The three string arms spent 4,845,312 trials. No winner fails the level or velocity check.
- The limit of 0.03 is a choice. With a limit of 0.015 the soundboard would have passed.
- There is one recording per key and dynamic. These keys have been studied
  repeatedly, so this is a development check.
- The [verification](../../internal/study/prediction/treble_limits_verify_test.go) is
  the only step that reads an omitted strike. It scores 594 strikes, and all objectives
  repeat. The largest relative waveform difference is 2.1 × 10⁻¹³. A second run on
  another processor, before wide was added, agreed within 10⁻¹². The
  [report](../../internal/study/prediction/calreport/limits.go) recomputes winners,
  penalties, checks and the verdict.
- The [eight reserved keys](campaign.md#reserved-keys) remain untouched.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction treble-limits-report treble-limits-study
go test -count=1 -run '^(TestTrebleLimits|TestTrebleFloor|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, use the FIELD_RUN directory of the
[field refit](field-refit.md#reproduction) with its results in it. The measurements of both
studies share file names, so export the field refit first. The soundboard fits need about
40 GB of memory at 60 threads.

```sh
set -e
export FIELD_RUN
go test -c -o "${FIELD_RUN:?}/limits.test" .
for name in Strings Body Verify; do
  "$FIELD_RUN/limits.test" -test.v -test.timeout=48h -test.run="^TestTrebleLimits$name\$"
done
go run ../../../cmd/studies prediction treble-limits-report "$FIELD_RUN/limits-report" --export-from "$FIELD_RUN"
diff -qr treble-limits-study "$FIELD_RUN/limits-report"
```
