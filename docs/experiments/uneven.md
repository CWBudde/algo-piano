# Does uneven hammer contact change the mixture of the wires?

**28 December 2026 · Steinway B, 18 keys from MIDI 43 to 101.** The partials of a loud note [glide against those of a soft
one](loud-pitch.md), each in its own way. The mixture of the three wires seems to change with loudness. If the wires are not level, a soft
hammer reaches them in other proportions than a loud one. The existing fits have such heights. We tested whether they predict the glide.

**Decision.** *They do not.* The heights of the existing fits do no better than those of other keys. This adds to the earlier
finding that [wire heights do not predict unheard strikes](wire-heights.md). Uneven contact remains possible, but these
heights are not evidence for it. Keep level wires in every prediction. Playback is unchanged.

[Verdict](../../internal/study/prediction/uneven-study/verdict.csv) ·
[Scores](../../internal/study/prediction/uneven-study/scores.csv) ·
[Every partial](../../internal/study/prediction/uneven-study/result.csv) ·
[Test](../../internal/study/prediction/uneven_test.go)

## The test

The *glide* is how much sharper a loud strike is than pp during the first 0.2 seconds, less the same between half a second and one second. No
fit ever aimed at it. For mf we use the fit that has not heard mf, for ff the one that has not heard ff. We compute partials 1 to 3
of all keys and compare them with the recordings by rank correlation. Then we give each key the fit of a random other one, 10,000 times. The control
has level wires and an even hammer face, with everything else unchanged.

The rule was fixed before the first computation. All four points had to hold.

| Point | mf | ff | Needed |
|---|---:|---:|---|
| Random assignments beaten | 83% | **8%** | more than 95% |
| Lead over level wires | 0.25 | **−0.18** | above 0 |

## Result

| | mf | ff |
|---|---:|---:|
| Rank correlation, fitted heights | 0.13 | −0.19 |
| Rank correlation, level wires | −0.12 | −0.01 |
| Median size of the glide in cents, fitted heights | 0.16 | 0.14 |
| Level wires | 0.01 | 0.01 |
| Recordings | 0.52 | 0.90 |

- **Uneven heights can make partials glide.** With them the glide is about twenty times that of level wires. It is still three to seven times
  smaller than in the recordings.
- **They do so on the wrong keys.** At ff the correlation is even slightly negative.
- **The heights look like spare freedom.** In 22 of 36 fits at least one lies at the limit of 0.15 mm, and the two fits of a key often disagree.

## What we know now

| Possible cause of the change with loudness | Finding |
|---|---|
| Hammer law | [A hammer of its own at ff hardly helps](three-dynamics.md) |
| Higher tension of loud strings | [Loud notes do not start sharp together](loud-pitch.md) |
| Uneven contact, with the heights fitted so far | Not predicted |
| Second strings per dynamic | [They describe it](own-strings.md), but do not explain it |

The effect is limited. Own strings at ff lower the mean distance from 60 to 84 by 0.011, while one setting per key that hears all three dynamics already
reaches 0.223. We stop looking for the cause here and return to the goal of the campaign.

## Method and limits

- The glide of a single key is uncertain. The two microphones agree on its direction for only 10 to 12 of 18 keys. A weak relation could therefore be
  missed. A strong one should have shown.
- The heights were fitted to the size of the spectra. A fit that also aims at the glide could find others.
- Each key has one recording per dynamic. All come from one piano, room and pair of microphones. The
  [eight reserved keys](campaign.md#reserved-keys) remain untouched.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction uneven-report uneven-study
go test -count=1 -run '^(TestUneven|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, use the FIELD_RUN directory of the [string search](string-search.md#reproduction).

```sh
set -e
export FIELD_RUN
go test -count=1 -timeout=0 -run '^TestUnevenMeasure$' .
go run ../../../cmd/studies prediction uneven-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr uneven-study "$FIELD_RUN/report"
```
