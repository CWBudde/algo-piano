# Does a knock up to 2 kHz predict unheard keys?

**26 December 2026 · Steinway B, thirteen keys from MIDI 60 to 101.** The top keys
[share one low knock](shared-knock.md), but the knock of the model ends at 720 Hz. We gave the hammer one more knock, with
frequencies up to 2 kHz and the same strengths for every key. We asked whether it predicts a key and a dynamic
that it has not heard.

**Decision.** *Yes, by the preset rule. It is a small, real step.* On omitted strikes the distance falls from 0.514 to
0.481 on D7 (98) and from 0.528 to 0.483 on F7 (101). No other key gets worse. D7 passes only narrowly, and at ff
it gains little. The next step is to refit strings and hammers with this knock. Playback is unchanged.

[Verdict](../../internal/study/prediction/wide-knock-study/verdict.csv) ·
[Result per key](../../internal/study/prediction/wide-knock-study/result.csv) ·
[Strikes](../../internal/study/prediction/wide-knock-study/strikes.csv) ·
[Choice of the settings](../../internal/study/prediction/wide-knock-study/choice.csv) ·
[Levels](../../internal/study/prediction/wide-knock-study/levels.csv) ·
[Test](../../internal/study/prediction/wide_knock_test.go)

## The test

Strings, hammers, soundboard and the present knock stay as they are. The added knock has evenly spaced
frequencies, each with a short and a long decay, and is driven by the force of the hammer in the model. Its
strengths are learned from heard strikes of 60 to 84 and of three of 88, 93, 98 and 101. The fourth key is
predicted. No level is set for any key or dynamic.

The control has as many frequencies but only up to 720 Hz. It shows whether the range helps or just the number.

| Point, on omitted strikes | 98 | 101 | Needed | Holds |
|---|---:|---:|---:|---|
| Fall of the whole distance | 0.033 | 0.045 | 0.030 | **Yes, narrowly on 98** |
| Closer than the control | 0.036 | 0.043 | above 0 | **Yes** |

The third point allowed no other key from 60 to 101 to get worse by more than 0.005. The largest rise is 0.0001.

**Changed from the published plan.** The plan was to replace the present knock. We kept it and added
to it, because its strengths vary over the keyboard and also serve the lower keys. This was decided
before the first fit.

## Result

Whole distance on omitted strikes. Lower is better.

| Key | Present model | Up to 720 Hz | Up to 2 kHz |
|---|---:|---:|---:|
| 88 | 0.178 | 0.179 | 0.178 |
| 93 | 0.634 | 0.636 | **0.625** |
| 98 | 0.514 | 0.517 | **0.481** |
| 101 | 0.528 | 0.526 | **0.483** |

| Strike | Omitted: present | Omitted: new | Heard: present | Heard: new |
|---|---:|---:|---:|---:|
| 98 pp | – | – | 0.754 | **0.676** |
| 98 mf | 0.528 | **0.477** | 0.503 | **0.441** |
| 98 ff | 0.499 | 0.484 | 0.451 | **0.419** |
| 101 pp | – | – | 0.745 | **0.665** |
| 101 mf | 0.545 | **0.489** | 0.496 | **0.430** |
| 101 ff | 0.510 | **0.477** | 0.446 | **0.412** |

"Heard" describes the dynamic. The added knock has never heard the key itself.

- **More frequencies below 720 Hz do not help.** The gain comes from the new range.
- **From 60 to 84 nothing changes,** by less than 0.001 on omitted strikes.
- **D7 at ff is the weak point.** It falls by 0.015 on average, and by only 0.009 in the worst of three fits.
- **On 88 heard strikes get worse** by 0.007, mostly at pp. The rule counted omitted strikes only.
- **The knock learned from the three upper keys alone** does as well on 98 and 101, with 0.484 and 0.482. It decides nothing.

## What is still missing

Added after the verdict.

**The level is now about right,** within 6 dB from 800 Hz up on 98 and 101, apart from 98 at omitted ff. Level in thirds of an octave from 128 to 300 ms on omitted ff strikes:

| Third from | 98 recorded | Present | New | 101 recorded | Present | New |
|---|---:|---:|---:|---:|---:|---:|
| 640 Hz | 20 dB | 25 dB | 28 dB | 28 dB | 26 dB | 27 dB |
| 806 Hz | 24 dB | 12 dB | 35 dB | 33 dB | 10 dB | 32 dB |
| 1016 Hz | 27 dB | 10 dB | 36 dB | 34 dB | 7 dB | 35 dB |
| 1280 Hz | 32 dB | 3 dB | 37 dB | 39 dB | −1 dB | 38 dB |

- **On 98 at ff the new knock is 4 to 11 dB too loud** in the new range, and the present one is too loud below 720 Hz as well.
  Another level helps little: the best one, 3 to 6 dB lower, saves only 0.010.
- **The pattern is only partly right.** On heard dynamics the new knock achieves 32 to 71% of
  what the [shared pattern](shared-knock.md#result) did. That one had a level of its own per key and is
  no sound, so it had an easier task.
- **Around the note after the attack** the distance rises slightly, by 0.005 on 98 and 0.018 on 101. The fall far below
  the note outweighs that.
- **Different fits find much the same sound.** The fine course of their spectra correlates by 0.77 to 0.86 on average. With
  shuffled strengths it is 0.36. The strengths themselves agree poorly, by 0.13 to 0.27. They
  are not measured resonances of the piano.

## Next

Refit strings and hammers of the top keys with the new knock in place. They were fitted without it and may have made up for the missing sound. The
[handoff](c6-handoff.md#proposed-next-experiment) has the plan.

## Method and limits

- **Choice of the settings.** Each arm chose among 32, 64 and 106 frequencies and three penalties. The choice used heard
  strikes of the key that was left out, in one of three streams. So this key had a small say in two numbers,
  but its omitted strikes had none.
- **The best setting lies at the edge.** The wide arm took the most frequencies and the largest penalty that were on
  offer. More of either might do better.
- The strings and hammers of each key were fitted to its own heard strikes, as before. Only the added knock is
  new to the key.
- At pp the [background](background.md) hides part of the low sound. pp is never omitted.
- The rule averages both splits and three independent fits. Each key has one recording per dynamic. All
  come from one piano, room and pair of microphones. The knock may belong to any of them.
- 144 fits chose the settings and 96 decided. They took under an hour on a shared computer with 80 threads.
- These keys have been studied repeatedly, so this is a development check. The
  [eight reserved keys](campaign.md#reserved-keys) remain untouched.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction wide-knock-report wide-knock-study
go test -count=1 -run '^(TestWideKnock|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, use the FIELD_RUN directory of the [string search](string-search.md#reproduction) with its
results and those of the [second direction below 88](middle-direction.md) in it. `WIDE_SHARD=i/n` gives one process every
nth of twelve groups. Each process needs about 4 GB of memory.

```sh
set -e
export FIELD_RUN
go test -c -o "${FIELD_RUN:?}/wide.test" .
for name in Choose Fit Verify Level Agreement; do
  "$FIELD_RUN/wide.test" -test.v -test.timeout=0 -test.run="^TestWideKnock$name\$"
done
go run ../../../cmd/studies prediction wide-knock-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr wide-knock-study "$FIELD_RUN/report"
```
