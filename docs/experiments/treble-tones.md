# How many tones does the treble fundamental need?

**23 December 2026 · Steinway B, MIDI 93, 98 and 101, with 88 as a control.** The string
model misses [how the fundamental fades](treble-limits.md) on these keys. It has three wires
that each move in one direction, so about three tones. We measured how many decaying tones the
recordings need, without any mechanics.

**Decision.** The preset rule failed, because it asked for all three keys and 93 did not pass.
*The string model stays as it is.* But on D7 (98) and F7 (101) six tones clearly beat three. On D7
the string model already does as well as three free tones, so no better setting of
three wires can help it much. Test a second direction of vibration there. On 93 the recording
changes its character with loudness, which is a different problem.

[Verdict](../../internal/study/prediction/treble-tones-study/verdict.csv) ·
[Result](../../internal/study/prediction/treble-tones-study/result.csv) ·
[Every number of tones](../../internal/study/prediction/treble-tones-study/order.csv) ·
[Pitches and decays](../../internal/study/prediction/treble-tones-study/tones.csv) ·
[Fit](../../internal/study/prediction/treble_tones_test.go)

## The test

A tone has one pitch and one steady decay, which belong to the key. Every strike and microphone gets its
own level and phase. Fit one to eight tones to pp and one of mf and ff, and score the omitted
strike with the same distance as the string model. It covers the time from 85 ms on
and half an octave on each side of the fundamental.

| Score | Where the levels come from | What it asks |
|---|---|---|
| Copied | The other loud strike | Can the fit predict a strike? |
| Own | The omitted strike itself | Do the learned tones fit it at all? |
| Random | Own, but with random pitches in the same range | Would any six tones do? |

The rule was fixed after trials on heard strikes and before any omitted strike was scored. Six
tones pass on a key if both points hold, and in total if they pass on 93, 98 and 101.

1. Copied, six beat three in both splits, and by more than 0.03 on average.
2. Own, six learned tones beat at least 95% of 400 random sets in both splits.

## Result

| Key | Six ahead of three, mf | ff | Random sets beaten | Passes |
|---|---:|---:|---:|---|
| 93 | 0.067 | **−0.071** | 100%, 99.75% | No |
| 98 | 0.140 | 0.117 | 100%, 100% | **Yes** |
| 101 | 0.006 | 0.119 | 100%, 100% | **Yes** |
| 88, control | 0.003 | 0.001 | 94.5%, 99.75% | No |

Distance on the omitted strikes. Lower is better.

| Key, strike | String model | Copied, three | Copied, six | Other recording | Own, three | Own, six |
|---|---:|---:|---:|---:|---:|---:|
| 88 mf | 0.17 | 0.13 | 0.12 | 0.12 | 0.06 | 0.03 |
| 88 ff | 0.21 | 0.15 | 0.14 | 0.14 | 0.08 | 0.03 |
| 93 mf | 0.44 | 0.48 | 0.41 | 0.38 | 0.21 | 0.12 |
| 93 ff | 0.90 | 0.64 | 0.72 | 0.71 | 0.29 | 0.17 |
| 98 mf | 0.41 | 0.41 | 0.27 | 0.20 | 0.37 | 0.21 |
| 98 ff | 0.44 | 0.40 | 0.29 | 0.24 | 0.43 | 0.26 |
| 101 mf | 0.48 | 0.41 | 0.40 | 0.43 | 0.39 | 0.22 |
| 101 ff | 0.53 | 0.50 | 0.38 | 0.34 | 0.49 | 0.29 |

- **88 needs three tones.** More add nothing to the prediction. The string model
  does well there too.
- **D7 needs more than three.** Even with levels fitted to the strike itself three tones miss it by
  0.37–0.43, and the string model by 0.41–0.44. With six tones both ways of scoring improve by
  29 to 44%.
- **F7 also needs more,** though five tones already predict as well as six or better. At mf
  five copied tones reach 0.33 and six only 0.40.
- **On 93 the string model is far from the limit of three tones,** 0.44 and 0.90 against 0.21 and
  0.29. There the levels and decays are wrong, not only the number of tones.

## Why 93 fails

Copying needs two strikes that develop alike. On 93 they do not. Level of the fundamental
in decibels between 0.09 and 0.85 seconds
([measured](../../internal/study/prediction/treble-tones-study/fades.csv)):

| Key | pp falls by | mf | ff |
|---|---:|---:|---:|
| 88 | 19 | 21 | 23 |
| **93** | **14** | **21** | **29** |
| 98 | 42 | 38 | 41 |
| 101 | 29 | 24 | 24 |

The louder A6 is played, the faster it fades. Even the mf recording itself misses the ff strike
by 0.71. The six learned tones still fit that strike to 0.17, so mostly their mixture
changes. Linear strings that are excited in the same proportion at every speed cannot do that. We should have checked this before fixing the rule. Point 1 could hardly pass there.

## What this does and does not show

- **Six is a lower limit, not a count of modes.** The remaining error of the fit keeps falling up
  to eight tones on all three top keys.
- **The tones need not come from the string.** Keys this high have no dampers, so
  neighbouring strings ring along, and the soundboard may have a resonance in the band. The
  [earlier analysis of D7](d7-modes.md) found the same groups when other keys were struck.
- **A richer string model can fail all the same.** These tones have free levels per strike
  and microphone. A mechanical model must explain them.

## Next

1. Give the wires of 98 and 101 a second direction of vibration, with a rule of its own. Compare
   it with three wires at the same number of trials and up to 28 cents apart. This was
   [tried on D7](d7-polar.md) with an older model. It lowered the error at mf and ff by 6% but did not
   explain the six tones. Only [wires tuned further apart](d7-tension.md) produced three pairs,
   and not for every training set. So the wide tuning must be part of the test from the start.
2. On 93, look for what changes the mixture with loudness before adding anything to
   the strings.

## Method and limits

- The stereo recordings are cut and filtered exactly like the reference. A check compares both.
- A 50 ms window sampled every 5 ms extracts the band. It turns a decaying tone into the same
  tone with another level, so the fit is exact after the attack. Each moment is weighted like
  in the distance.
- Pitches stay within 20 cents of the tuning, decays between 0.3 and 60 per second. The slowest
  tones of 88, 93 and 101 reach the lower limit.
- For each number of tones the best of 96 random starts counts, or of 240 for three and six. With
  many tones the search may miss the best fit.
- Tones fit both microphones, while the string model has only one signal. That
  puts its error at 0.05 to 0.18 at least, depending on the key.
- Copied strikes are scaled by their own first 200 ms, as the string model is.
- There is one recording per key and dynamic. These keys have been studied
  repeatedly, so this is a development check.
- The first scoring run was stopped before it wrote anything, because it loaded the string fits
  eight times. The [verification](../../internal/study/prediction/treble_tones_verify_test.go) then
  changed only in that point. It is the only step that reads an omitted strike.
- The [eight reserved keys](campaign.md#reserved-keys) remain untouched.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction treble-tones-report treble-tones-study
go test -count=1 -run '^(TestTrebleTones|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, copy the checkpoints of the [previous study](treble-limits.md#reproduction)
to a new FIELD_RUN directory and set IOWA_DIR to the original stereo recordings. It takes about
ten minutes on twelve threads.

```sh
set -e
export FIELD_RUN IOWA_DIR
go test -c -o "${FIELD_RUN:?}/tones.test" .
for name in Prepare Fit Verify Fades; do
  "$FIELD_RUN/tones.test" -test.v -test.timeout=6h -test.run="^TestTrebleTones$name\$"
done
go run ../../../cmd/studies prediction treble-tones-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr treble-tones-study "$FIELD_RUN/report"
```
