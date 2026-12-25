# Do the top keys share one low knock?

**25 December 2026 · Steinway B, MIDI 88, 93, 98 and 101.** The late sound far below the top notes
[comes with the strike](background.md), and the model misses it. We asked whether it is one knock that all of
these keys share, and whether the hammer could drive it.

**Decision.** *Yes to both, by the preset rules.* A pattern learned from three keys predicts the fourth and
removes 59 to 86% of the late low error on D7 (98) and F7 (101) at mf and ff. The model needs a new knock. Its
present one ends at 720 Hz, and most of the missing sound lies above that. That it grows with the
hammer is only roughly confirmed. Nothing is built into the model yet. Playback is unchanged.

[Verdict](../../internal/study/prediction/shared-knock-study/verdict.csv) ·
[Result per key and dynamic](../../internal/study/prediction/shared-knock-study/result.csv) ·
[Growth](../../internal/study/prediction/shared-knock-study/steps.csv) ·
[Bands](../../internal/study/prediction/shared-knock-study/bands.csv) ·
[Test](../../internal/study/prediction/shared_knock_test.go)

## The test

For each dynamic one pattern over time and frequency is fitted to the recordings of three keys, with one
level per key. It replaces the late low sound of the model on the fourth key. That key's own recording sets one
level and nothing else. "Late" means all frames centred at 128 ms and later, and "low" more than half an
octave below the fundamental. No mechanics are involved.

| Point, mf and ff | Worst case | Needed | Holds |
|---|---:|---:|---|
| Closer than the model with the best level of its own, on all four keys | 42% closer | 0 | **Yes** |
| Fall of the late low error on 98 and 101 | 59% | 33% | **Yes** |
| Closer than its own smoothed version on 98 and 101 | 26% closer | 0 | **Yes** |

The third point was added to the [published proposal](background.md#next) before any score. The knock of the
model is worse than chance on these keys, so any rumble with about the right spectrum could have passed the first two.

## Result

Late low part of the distance. Lower is better.

| Key, dynamic | Model | Shared knock | Smoothed | Nearest key alone | One pattern for mf and ff |
|---|---:|---:|---:|---:|---:|
| 98 mf | 0.211 | **0.069** | 0.100 | 0.082 | 0.078 |
| 98 ff | 0.117 | **0.017** | 0.066 | 0.018 | 0.028 |
| 101 mf | 0.174 | **0.072** | 0.097 | 0.077 | 0.070 |
| 101 ff | 0.093 | **0.031** | 0.054 | 0.028 | 0.032 |
| 93 mf | 0.018 | **0.007** | 0.009 | 0.011 | 0.007 |
| 93 ff | 0.033 | **0.002** | 0.003 | 0.004 | 0.003 |

- **The whole distance of 98 and 101 falls by 0.04 to 0.09** at mf and ff. The best new soundboard
  gains per key [could save only 0.009](top-field.md).
- **A new level does not help the model.** Its pattern is wrong.
- **Mean of the recordings.** A plain mean of the three recordings does as well as the fitted pattern.
- **At pp** the error falls by 38 to 58%, but on 98 the smoothed version is better. There the
  [background](background.md) hides the detail.
- **On 88 the low part is tiny** at mf and ff, below 0.005. It decides little there.

## Could the hammer drive it?

A knock with a new pattern for each dynamic would be a stored correction. A linear one driven by the hammer
keeps its pattern and grows with the strike. This second rule was fixed after the first had passed and
with rough levels known.

| Point | Value | Needed | Holds |
|---|---:|---:|---|
| Fall on 98 and 101 with one pattern for mf and ff | 60% | 33% | **Yes** |
| Growth compared with the momentum of the hammer | 2.8 dB off | 3 dB | **Yes, narrowly** |
| Growth compared with its energy | 15 dB off | 3 dB | No |

| Key | pp to mf, recorded | By momentum | pp to ff, recorded | By momentum |
|---|---:|---:|---:|---:|
| 88 | +4.8 dB | +8.4 | +14.6 dB | +17.3 |
| 93 | +8.0 dB | +9.9 | +16.7 dB | +17.7 |
| 98 | +6.4 dB | +11.4 | +15.7 dB | +15.7 |
| 101 | +6.8 dB | +9.0 | +16.0 dB | +13.4 |

- **Momentum fits far better than energy,** but the check is weak. The real hammer speeds are unknown,
  and those of the model differ between fits. We average three independent fits per split, as planned. One by
  one they are 3.0, 4.7 and 6.6 dB off, and only the first would pass.
- **From pp to mf the sound grows 2 to 5 dB less than momentum** on all four keys. From pp to ff there is no
  such gap on average.

## Where the knock of the model is wrong

Added after both verdicts. Level in thirds of an octave from 128 to 300 ms, model against recording, at ff.

| Third from | 98 recorded | 98 model | 101 recorded | 101 model |
|---|---:|---:|---:|---:|
| 160 Hz | 23 dB | 19 dB | 31 dB | 23 dB |
| 254 Hz | 21 dB | 25 dB | 30 dB | 30 dB |
| 403 Hz | 20 dB | 28 dB | 28 dB | 32 dB |
| 640 Hz | 20 dB | 17 dB | 29 dB | 25 dB |
| 806 Hz | 24 dB | **9 dB** | 33 dB | **11 dB** |
| 1016 Hz | 27 dB | **4 dB** | 34 dB | **8 dB** |
| 1280 Hz | 32 dB | **2 dB** | 39 dB | **2 dB** |

- **Between about 800 Hz and the note the model is nearly silent,** 15 to 40 dB too quiet on 98 and 101 at mf and
  ff. Its knock has 16 frequencies from 160 to 720 Hz. At ff the recordings are loudest above them.
- **Below that its level is about right** on 98 and 101, within 9 dB at mf and ff.
- **On 93 at ff it is up to 13 dB too loud** from 200 to 500 Hz.

## Next

Give the knock of the model frequencies up to the note and learn their strengths from some of the top
keys. The [handoff](c6-handoff.md#proposed-next-experiment) has the plan.

## Method and limits

- The pattern replaces magnitudes of spectra. It is not a sound yet. A real knock adds to the other sound with
  a phase.
- **Few keys reach the upper part.** Only 98 and 101 have a low band above 1,245 Hz, so there each is predicted
  from the other alone. Above 1,660 Hz the sound of the model stays for 101.
- The [similarity of D7 and F7](background.md#what-is-wrong-with-the-low-sound-of-the-model) was known before
  the rule. The outcome was not a complete surprise.
- Each key has one recording per dynamic. All come from one piano, room and pair of microphones. The knock may
  belong to any of them.
- The models are the fits with a [second direction](string-search.md) in three streams and two splits. They are
  scored on strikes they have heard, which favours them.
- The smoothed version averages 17 bins, about 200 Hz.
- These keys have been studied repeatedly, so this is a development check. The
  [eight reserved keys](campaign.md#reserved-keys) remain untouched.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction shared-knock-report shared-knock-study
go test -count=1 -run '^(TestKnock|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, use the FIELD_RUN directory of the [string search](string-search.md#reproduction)
with its results in it. Each of the three tests takes about five minutes on 12 threads.

```sh
set -e
export FIELD_RUN
go test -count=1 -v -timeout 1h -run '^TestKnock(Shared|Source|Shape)$' .
go run ../../../cmd/studies prediction shared-knock-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr shared-knock-study "$FIELD_RUN/report"
```
