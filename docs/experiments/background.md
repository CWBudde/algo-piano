# Is the low sound of the top keys background noise?

**25 December 2026 · Steinway B, all 24 development recordings.** On 98 and 101 the largest error at pp
lies [far below the note](top-field.md#where-the-remaining-error-sits) and shrinks with the strike. We
suspected noise of the recordings. No change to the model could remove that.

**Decision.** By the preset rule, *no*. Most of the low sound belongs to the strike, and the model gets it
wrong. The background still causes about a quarter of the whole error at pp on these two keys. Keep the
distance as it is. Playback is unchanged.

[Verdict](../../internal/study/prediction/background-study/verdict.csv) ·
[Result per key and dynamic](../../internal/study/prediction/background-study/result.csv) ·
[Levels](../../internal/study/prediction/background-study/levels.csv) ·
[Comparison of the low sound](../../internal/study/prediction/background-study/match.csv) ·
[Test](../../internal/study/prediction/background_test.go)

## The test

The background is measured twice in every recording, just before the strike and 2.5 to 3.1 seconds after
it. It passes the same filter, crop and gain as the strike. The first window may contain the movement of
the key, the second a remaining tone. The smaller estimate counts. "Late" means
all frames centred at 128 ms and later, and "low" more than half an octave below the fundamental.

Both points have to hold at pp on 98 and on 101.

| Point | 98 | 101 | Needed | Holds |
|---|---:|---:|---:|---|
| Share of the background in the late low sound | 0.37 | 0.21 | 0.50 | **No** |
| Fall of the late low error when the background is added to the model | 24% | 23% | 25% | **No** |

- **The rule differs from the published proposal.** That one asked for a fall by half. Noise is random, so
  even a low band of pure noise would only allow 52%. We noticed this before measuring any level and
  replaced the rule. The result would have failed the older one too.
- **It was not blind.** An [earlier study](soft-treble.md#why-the-first-few-milliseconds-matter) had found
  the late low band within 2 dB of a later window at pp. That study looked only at the end of the first
  second, where the note has almost faded. Here all late frames count.

## The low sound comes with the strike

Level of the low band in dB, on the scale of the files.

| Key, dynamic | Before the strike | 2.5 s after | Frames at 128–300 ms | Frames at 770–940 ms |
|---|---:|---:|---:|---:|
| 98 pp | −32.5 | −31.9 | −11.0 | −30.4 |
| 98 mf | −30.5 | −31.3 | −2.8 | −25.5 |
| 98 ff | −30.2 | −30.2 | 9.0 | −13.6 |
| 101 pp | −35.0 | −32.5 | −9.7 | −31.4 |
| 101 mf | −31.9 | −32.4 | −0.6 | −22.7 |
| 101 ff | −32.9 | −29.5 | 9.4 | −14.4 |

- **The background is steady.** Before the strike it lies between −35 and −30 dB on 93, 98 and 101 at every
  dynamic. This suggests that all were recorded with the same gain.
- **The low sound starts more than 20 dB above it, even at pp,** and grows by about 20 dB from pp to ff.
- **The fundamental grows by 34 to 37 dB.** That is why the low sound shrinks relative to the note. It is
  not constant, as we had assumed.

## What the background does to the distance

Mean distance on heard strikes, with the present field and nothing fitted.

| Key, dynamic | As before | With background | Late low part | With background |
|---|---:|---:|---:|---:|
| 93 pp | 0.356 | 0.330 | 0.067 | 0.042 |
| 98 pp | 0.754 | 0.547 | 0.445 | 0.339 |
| 98 mf | 0.503 | 0.443 | 0.211 | 0.171 |
| 98 ff | 0.451 | 0.446 | 0.117 | 0.113 |
| 101 pp | 0.745 | 0.582 | 0.422 | 0.326 |
| 101 mf | 0.496 | 0.479 | 0.174 | 0.160 |
| 101 ff | 0.446 | 0.444 | 0.093 | 0.091 |

- **At pp on 98 and 101 the total falls by 0.21 and 0.16.** Both the low band and the band above the note
  contribute.
- **Elsewhere the background hardly matters.** From 60 to 88 no strike changes by more than 0.01.
- Read the two pp values with care. The rule failed, so the distance used for decisions stays.

## What is wrong with the low sound of the model

Added after the verdict. It decides nothing. The mismatch is what remains of the late low band after the best
common gain, from 0 to 1. Two random sounds with the same envelope reach about 0.62.

| Key, dynamic | Level of the model | Mismatch, model | Same key, other dynamic | Neighbour, same dynamic |
|---|---:|---:|---:|---:|
| 98 pp | −7 dB | 0.74 | 0.66 | 0.57 |
| 98 mf | −4 dB | 0.85 | 0.55 | 0.47 |
| 98 ff | −6 dB | 0.94 | 0.77 | **0.32** |
| 101 pp | −6 dB | 0.78 | 0.70 | 0.56 |
| 101 mf | −7 dB | 0.89 | 0.63 | 0.47 |
| 101 ff | −9 dB | 0.91 | 0.77 | **0.32** |

- **D7 and F7 make nearly the same low sound at ff.** So much of it does not depend on the key. That fits a
  knock of the action or the case, passed on by the same body and room.
- **The model has a knock of its own,** 16 frequencies from 160 to 720 Hz with two decays each, driven by the
  hammer. It is too weak, and its pattern is worse than that of two random sounds.
- **The same key at another dynamic matches less well** than the neighbour. The sound changes with the
  strike, not only in level.
- On 88 and 93 the neighbour is also closer than the model, with 0.44 to 0.56 against 0.70 to 0.85.

## Next

Test whether one low knock shared by the top keys predicts a key it has not heard. The
[handoff](c6-handoff.md#proposed-next-experiment) has the plan.

## Method and limits

- The recomputed spectra of all 72 recordings agree with the targets of the fits to 10⁻⁶.
- The background before D7 and F7 at pp fills a single window of 85 ms. Its level in the low band is
  well determined, its spectrum less so. It is smoothed over nine bins.
- The background is added as mean power per frequency. It cannot reproduce the scatter of real noise.
- The models are the fits with a [second direction](string-search.md) from 88 up and the existing ones below,
  in three streams and two splits. Only heard strikes are scored.
- The window after the strike may still hold a tone. This is why keys below 98 show a larger share there.
- The neighbour of 88 is 93, that of 98 is 101. The comparison has two pairs of keys and one
  recording each.
- One recording per key and dynamic exists. These keys have been studied repeatedly, so this is a
  development check.
- The [eight reserved keys](campaign.md#reserved-keys) remain untouched. Their recordings were not opened.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction background-report background-study
go test -count=1 -run '^(TestBackground|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, use the FIELD_RUN directory of the [string search](string-search.md#reproduction)
with its results in it, and set IOWA_DIR and IOWA_CENTRAL to the original recordings as for the
[identification](identification.md).

```sh
set -e
export FIELD_RUN IOWA_DIR IOWA_CENTRAL
go test -count=1 -v -timeout 2h -run '^TestBackground(Measure|Low)$' .
go run ../../../cmd/studies prediction background-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr background-study "$FIELD_RUN/report"
```
