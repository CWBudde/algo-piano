# Why does A6 fade faster the louder it is struck?

**31 December 2026 · Steinway B, MIDI 93, with 88, 98 and 101 for comparison.** The fundamental of 93 falls by 14 dB between 0.09 and 0.85 seconds at pp, by
21 at mf and by 29 at ff ([measured](treble-tones.md#why-93-fails)). Either a loud strike excites the same tones in another mixture, or the tones
themselves decay faster. We tested which of the two predicts what a second microphone recorded.

**Decision.** *Still open by our rule, but one answer is out.* Faster decay does not explain 93. It predicts the other microphone worse than no change at all.
Another mixture predicts it clearly better with six tones and just misses the limit with three. Do not add a loss that grows with loudness to the
model. Playback is unchanged.

[Verdict](../../internal/study/prediction/faster-fade-study/verdict.csv) ·
[Result per key](../../internal/study/prediction/faster-fade-study/result.csv) ·
[Every fit](../../internal/study/prediction/faster-fade-study/fade.csv) ·
[Test](../../internal/study/prediction/faster_fade_test.go)

## The test

The band around the fundamental is described by decaying tones, as [before](treble-tones.md). More freedom always fits better. So each answer has to predict
something it has not heard. It hears all three strikes in one microphone and only pp in the other. From this it predicts mf and ff in the other microphone.
Both microphones take turns.

- **Mixture:** the share of each tone changes as in the first microphone. The decays stay.
- **Loss:** the shares stay. All tones decay faster by a factor and a rate that the first microphone shows.
- **Same:** only the common level and phase change. This is the control.

The rule was fixed before 93 was measured. An answer holds if its error is at most 0.7 of the control and at most 0.8 of the other answer, with three
tones for the three wires and also with six.

| Answer | Tones | Error | Of the control | Of the other answer | Holds |
|---|---:|---:|---:|---:|---|
| Loss | 3 | 0.98 | 1.10 | 1.52 | No |
| Loss | 6 | 1.30 | 1.35 | 3.12 | No |
| Mixture | 3 | 0.65 | **0.73** | 0.66 | **No** |
| Mixture | 6 | 0.42 | 0.43 | 0.32 | Yes |

An error of 1 is as large as the sound itself.

## Result

Error of the predicted strikes relative to the control.

| Key | Loss, 3 tones | Mixture, 3 tones | Loss, 6 tones | Mixture, 6 tones |
|---|---:|---:|---:|---:|
| 88 | 0.96 | 0.65 | 2.23 | 1.47 |
| **93** | 1.10 | 0.73 | 1.35 | 0.43 |
| 98 | 0.91 | 0.73 | 0.81 | 0.41 |
| 101 | 0.98 | 0.89 | 1.06 | 1.53 |

- **Loss never helps much.** On no key does it take away more than a fifth of the error.
- **93 is not alone.** On 98 the mixture changes in the same way, although its fundamental does not fade faster when loud. On 93 the
  change happens to favour the tones that fade fast.
- **Three tones are too few for 93.** Even the strikes that were heard keep an error of 0.44 with three and of 0.07 with six. This is probably
  why the test with three tones just fails.
- **Six tones are too many for 88 and 101.** There the shares cannot be told apart, and the prediction gets worse than the control.

## What this means

The model has three wires that a loud and a soft hammer excite in nearly the same proportion. It therefore cannot change the mixture. What does so in the
piano is still unknown. [Uneven wire heights](uneven.md) from the existing fits do not predict it, and a [hammer of its own at ff](three-dynamics.md) hardly
helps from 60 to 84. A second direction of vibration that depends on loudness has not been tested.

## Method and limits

- The limits of 0.7 and 0.8 are a choice. With 0.75 mixture would have held. We keep the rule.
- All answers may shift the pitch of a strike by up to 3 cents, because the tuning can drift between recordings.
- Loss knows one factor and one rate per strike. A loss that falls while a note fades would act within the strike as well and was not tested.
- A first run was stopped on key 88, before 93. Loss fitted the heard strikes worse there than the control, which it contains, so the search had missed the
  best fit. It now also starts from the fits of the control. Rule and keys did not change.
- Artificial notes with either change, and with neither, lead to the right answer.
- Each number of tones uses 240 starts, and loss uses 480. The tones begin after 85 ms, so the attack plays no part.
- Each key has one recording per dynamic. All come from one piano, room and pair of microphones. These keys have been studied
  repeatedly. The [eight reserved keys](campaign.md#reserved-keys) remain untouched.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction faster-fade-report faster-fade-study
go test -count=1 -run '^(TestFasterFade|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, use the FIELD_RUN directory of the [count of tones](treble-tones.md#reproduction). It holds `tones.gob`. The run takes about
22 minutes on six threads.

```sh
set -e
export FIELD_RUN
FADE_RUN=1 go test -count=1 -timeout=0 -run '^TestFasterFadeMeasure$' .
go run ../../../cmd/studies prediction faster-fade-report "${FIELD_RUN:?}/report" --export-from "$FIELD_RUN"
diff -qr faster-fade-study "$FIELD_RUN/report"
```
