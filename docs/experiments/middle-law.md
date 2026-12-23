# Can one smooth hammer law predict keys it never saw?

**23 December 2026 · Steinway B, the ten development keys from MIDI 60 to 88.**
We fitted one smooth hammer law to eight keys and used it for the two left out. An
[earlier test](c6-omit.md) did this on 84 and 88 and failed, but its keys included the
problematic 93, and wire heights blurred the result. This one leaves both out and
covers eight keys.

**Decision.** The preset rule failed. *A smooth law predicts a new key no better than
interpolating between the hammers of its two neighbours.* Do not use it to replace the hammers
fitted to each key. Playback is unchanged.

[Verdict](../../internal/study/prediction/middle-law-study/verdict.csv) ·
[Result per key](../../internal/study/prediction/middle-law-study/result.csv) ·
[Training](../../internal/study/prediction/middle-law-study/train.csv) ·
[Every strike](../../internal/study/prediction/middle-law-study/scores.csv) ·
[Search](../../internal/study/prediction/middle_law_test.go)

## The test

The law has one force exponent, one rounding switch and seven quantities that are straight lines
over the key. Four folds leave out two keys each: 62 and 73, 64 and 76, 67 and 81, 70 and 84.

| Hammer of the omitted key | Where it comes from |
|---|---|
| Law | The law fitted to the other eight keys |
| Neighbours | Interpolated between the separate hammers of the next key on each side |
| Own | Fitted to the key itself, the bound |

Everything else is the same for the three: strings, strike point, hammer mass and the
[present acoustic field](middle-field.md). The rule was fixed before any prediction was scored. The
law must be closer than the neighbours in every stream, and on at least six of the eight keys. It
is also useful if it loses at most 0.02 to the own hammers.

## Result

| Point | Result | Needed | Holds |
|---|---|---:|---|
| Law against neighbours in streams 0–2 | +0.005, −0.002, −0.009 | all below 0 | **No** |
| Keys where the law is closer | 4 of 8 | 6 | **No** |
| Loss against own hammers | 0.028 | at most 0.02 | **No** |

Mean distance over pp, mf and ff of the omitted key, both splits and three streams. Lower is
better.

| Key | Law | Neighbours | Own |
|---|---:|---:|---:|
| **All** | 0.266 | 0.268 | 0.237 |
| 62 | 0.241 | 0.241 | 0.220 |
| 64 | 0.277 | 0.283 | 0.249 |
| 67 | 0.212 | 0.245 | 0.170 |
| 70 | 0.340 | 0.334 | 0.297 |
| 73 | 0.235 | 0.238 | 0.229 |
| 76 | 0.180 | 0.153 | 0.132 |
| 81 | 0.313 | 0.311 | 0.303 |
| 84 | 0.329 | 0.339 | 0.299 |

- **Law and neighbours are level.** The law wins clearly on 67 and loses clearly on 76. The other
  six differ by about 0.01 or less.
- **Half of the lead of the own hammers is familiarity.** They have heard two of the three
  strikes. On the third, which nothing has heard, own hammers reach 0.263, the law 0.277 and the
  neighbours 0.278. The real cost of not knowing the hammer is about 0.014.
- **The law does not describe its training keys either.** There it is 0.019 behind the
  separate hammers, most on 70 (0.038), 84 (0.037) and 64 (0.030).
- **The dynamics drift apart.** Predicted hammers break the limit on level steps between pp, mf and
  ff in 20 of 48 cases with the law and 24 with the neighbours, by up to 16 and 13 dB. The own
  hammers never do. The limit allows 2 dB against an earlier fit, not against a recording.
- **The exponent of the felt stays unknown.** The best law has anything from 1.5 to 4.5, with
  almost the same training error. Do not read it as a property of the felt.

## What this means

Two different things could be wrong, and this test cannot separate them. Real hammers may differ
from key to key, because each is voiced by hand. Or the separate hammers may make up
for errors in the strings and the field of their key.

But the instrument does not need this prediction. The recordings cover all 88 keys, so every
hammer can hear its own key. The open question is a smaller one: whether a *weak pull*
towards a smooth law keeps the separate hammers from learning the peculiarities of single strikes.
The gap to close is that of the own hammers. At mf and ff they reach 0.212 when they
have heard the strike and 0.263 when they have not.

## Next

1. Fit the hammer of every key with a penalty on its distance from the smooth law. Choose the
   strength on heard strikes only, fix a rule, then score the omitted strike. Compare with
   no penalty.
2. Test the [second direction of vibration](treble-tones.md#next) on 98 and 101.

## Method and limits

- As in all recent studies each fit hears pp and one of mf and ff. The law trains on 16
  strikes at a time.
- The strings, strike point and field of an omitted key come from its own fit. They **have heard two
  strikes of it**, and they were fitted together with its own hammer. That favours the own hammers.
- The search minimizes the mean distance plus 0.02 for each dB of excess level step. 24 fits took
  741,600 trials of the law and 103 minutes on 11 threads. Seven exponents with four starts
  each narrow down to three.
- The best three searches of a fit end within 0.010 of each other. The advantage over the
  neighbours changes by 0.014 between streams, more than its size.
- There is one recording per key and dynamic. These keys have been studied
  repeatedly, so this is a development check.
- The [verification](../../internal/study/prediction/middle_law_verify_test.go) is the only step
  that compares a predicted hammer with a recording. It solves 432 strikes directly. The largest
  energy residual is 4.8 × 10⁻¹³ J and the largest relative waveform difference 1.6 × 10⁻¹³.
- The breakdown by heard and omitted strikes was computed after the verdict and decides nothing.
- The [eight reserved keys](campaign.md#reserved-keys) remain untouched.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction middle-law-report middle-law-study
go test -count=1 -run '^(TestMiddleLaw|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, copy the checkpoints of the [field refit](field-refit.md#reproduction)
to a new FIELD_RUN directory. It takes about two hours on twelve threads.

```sh
set -e
export FIELD_RUN
go test -c -o "${FIELD_RUN:?}/law.test" .
for name in Fit Verify; do
  "$FIELD_RUN/law.test" -test.v -test.timeout=24h -test.run="^TestMiddleLaw$name\$"
done
go run ../../../cmd/studies prediction middle-law-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr middle-law-study "$FIELD_RUN/report"
```
