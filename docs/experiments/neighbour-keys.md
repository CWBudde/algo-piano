# Can a key take its strings and hammer from its neighbours?

**31 December 2026 · Steinway B, 13 keys: MIDI 46, 50, 53, 57, 60, 62, 64, 67, 70, 73, 76, 81 and 84.** Every plain development key from 43 to 88 has one
setting for pp, mf and ff, from the fits [between 60 and 84](three-dynamics.md) and [outside](outer-keys.md). We took the setting of a key away and replaced
it by a mixture of those of the fitted keys on both sides.

**Decision.** *No. With strings and hammer from its neighbours the mean distance of a key doubles, from 0.237 to 0.482.* That is far above
the limit of 0.25 and worse than the 0.257 that these keys had before they were fitted to all three dynamics. Playback is unchanged.

[Verdict](../../internal/study/prediction/neighbour-keys-study/verdict.csv) ·
[Result per key](../../internal/study/prediction/neighbour-keys-study/result.csv) ·
[Means and parts of the distance](../../internal/study/prediction/neighbour-keys-study/arms.csv) ·
[Every strike](../../internal/study/prediction/neighbour-keys-study/neighbour-scores.csv) ·
[Test](../../internal/study/prediction/neighbour_keys_test.go)

## The reason for the test was wrong

We proposed this test because playback needs all 88 keys and only some could be fitted. That is not so. The original recordings hold all three
dynamics of every key from 24 to 107. A key does not have to borrow from others. It can be fitted to its own recordings, as an
[earlier study](middle-law.md#what-this-means) had already noted. We noticed this after the result was known.

The result still tells us something about the model. The strings and hammers of a piano should change little from key to key where the design does not
change. The fitted ones do not behave that way.

## The test

The rules were fixed before the first score. They concern "both", the mean over 13 keys, three dynamics, two soundboards and three independent fits.

| Point | Value | Needed | Holds |
|---|---:|---:|---|
| Mean distance | 0.482 | at most 0.25 | No |
| Closer than the settings before the fits to three dynamics | 0.482 | below 0.257 | No |

Lower is better. Pitch and soundboard always stay those of the key.

| Setting | Mean distance |
|---|---:|
| Own | 0.237 |
| Before the fits to three dynamics | 0.257 |
| Hammer from neighbours | 0.352 |
| Strings from neighbours | 0.429 |
| **Both from neighbours** | **0.482** |
| Everything copied from the nearer neighbour | 0.523 |

All three independent fits agree, with 0.490, 0.479 and 0.477. No key comes close to its own setting. 46 loses least, 0.076, and 60 and 57 lose most, 0.392.

## Which part causes the loss

Here only one part comes from the neighbours. The parts interact, so their losses do not add up.

| Part | Added distance |
|---|---:|
| Stretch of the partials | 0.002 |
| Felt of the hammer and speed of the strike | 0.035 |
| Decay of the strings | 0.089 |
| Strike point and hammer mass | 0.091 |
| Tuning of the three wires | 0.163 |
| Load of the bridge | 0.176 |

- **Only the stretch carries over.** It costs almost nothing.
- **The tuning of the wires cannot carry over.** A tuner sets it for each key. A few tenths of a cent change the beats. The distance
  counts a different pattern of beats as an error, even if both would sound like a good piano. So part of the loss may not be audible as one.
- **Bridge load, strike point and hammer mass should carry over but do not.** On the real piano we expect them to change smoothly. It seems that each fit uses
  them to make up for errors elsewhere in the model, so that they only work together with the other numbers of the same key.
- **The hammer agrees with the [earlier test](middle-law.md).** There, hammers between two neighbours lost 0.031.

With both parts from neighbours, 38% of the strikes also break the limits on level and hammer speed that all fits had to meet.

## Next

Fit keys to their own recordings instead. The [next test](c6-handoff.md#proposed-next-experiment) asks whether the method works on keys that no study has used.

## Method and limits

- No fit was made. Each key uses the best of its stored fits to all three dynamics. The neighbours are the next keys in the list from 43 to 88, up to six
  semitones away. Their numbers are mixed by distance in semitones. Closer neighbours could do better.
- No key uses the second direction of vibration, so 88 lends its setting from the [first run](outer-keys.md#corrected-after-the-first-result) without it.
- The soundboard has heard the key. So this would not have been a test of an unrecorded key even if it had passed.
- "Own" repeats the archived distances of both studies. A fast and a complete solver agree on the strikes of "own" and "both".
- Each key has one recording per dynamic, from one piano, room and pair of microphones. These keys have been studied repeatedly. The
  [eight reserved keys](campaign.md#reserved-keys) remain untouched.

## Reproduction

Verify the numerical archive from the repository root without audio. It reads the archives of the two studies that made the fits.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction neighbour-keys-report neighbour-keys-study
go test -count=1 -run '^(TestNeighbourKeys|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, use the FIELD_RUN directory of the [outer keys](outer-keys.md#reproduction) with its results in it. It must also hold the
fits of the [three dynamics](three-dynamics.md#reproduction).

```sh
set -e
export FIELD_RUN
go test -count=1 -timeout=0 -run '^TestNeighbourKeysVerify$' .
go run ../../../cmd/studies prediction neighbour-keys-report "${FIELD_RUN:?}/report" --export-from "$FIELD_RUN"
diff -qr neighbour-keys-study "$FIELD_RUN/report"
```
