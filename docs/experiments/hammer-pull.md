# Does a weak pull towards a smooth law improve the hammers?

**24 December 2026 · Steinway B, the ten development keys from MIDI 60 to 88.**
Hammers fitted to their own key do much better on strikes they heard than on others. They may
have learned peculiarities of single strikes. The [last test](middle-law.md) therefore
proposed a penalty on the distance of each hammer from a smooth law over the key.

**Decision.** The preset rule failed. *The pull does not help on strikes the fit never heard. It
makes them slightly worse, at every strength tried.* Keep the separate hammers. Playback is
unchanged.

[Verdict](../../internal/study/prediction/hammer-pull-study/verdict.csv) ·
[Result per key](../../internal/study/prediction/hammer-pull-study/result.csv) ·
[Every strength](../../internal/study/prediction/hammer-pull-study/curve.csv) ·
[Choice of the strength](../../internal/study/prediction/hammer-pull-study/choice.csv) ·
[Every strike](../../internal/study/prediction/hammer-pull-study/scores.csv) ·
[Search](../../internal/study/prediction/hammer_pull_test.go)

## The test

- Each fit hears pp and one of mf and ff. The third strike is omitted and scored at the end.
- The law has seven quantities that are straight lines over the key, one mean force exponent and
  one mean rounding. The penalty is the mean squared distance of a hammer from it,
  measured in search steps, times a strength of 0, 0.01, 0.03, 0.1 or 0.3.
- Law and hammers are fitted in turn for four rounds. The strings are fitted again with each hammer.
  Strength 0 is the control and gets the same search.
- The strength of each split is chosen without the omitted strike. One of the two heard strikes is
  hidden in turn, and the strength that predicts it best wins.

The rule was fixed before the first fit. Against strength 0 the omitted strikes must be closer in
every stream and on at least eight of ten keys, and no more fits may fail the level and
velocity checks.

## Result

The hidden strikes chose 0.01 for the split that omits mf and 0.3 for the one that omits ff.

| Point | Result | Needed | Holds |
|---|---|---:|---|
| Change in streams 0–2 | +0.0019, +0.0012, +0.0042 | all below 0 | **No** |
| Keys that are closer | 2 of 10 | 8 | **No** |
| Fits that fail the checks | 0 | at most 0 | Yes |

Mean distance over both splits and three streams. Lower is better.

| Key | Heard, no pull | Heard, pull | Omitted, no pull | Omitted, pull | Change |
|---|---:|---:|---:|---:|---:|
| **All** | 0.231 | 0.233 | 0.260 | 0.262 | +0.002 |
| 60 | 0.283 | 0.285 | 0.296 | 0.296 | −0.000 |
| 62 | 0.204 | 0.205 | 0.247 | 0.236 | −0.011 |
| 64 | 0.215 | 0.218 | 0.321 | 0.329 | +0.008 |
| 67 | 0.149 | 0.150 | 0.211 | 0.213 | +0.002 |
| 70 | 0.301 | 0.303 | 0.289 | 0.291 | +0.002 |
| 73 | 0.220 | 0.221 | 0.248 | 0.251 | +0.003 |
| 76 | 0.118 | 0.120 | 0.164 | 0.164 | +0.000 |
| 81 | 0.271 | 0.276 | 0.358 | 0.377 | +0.019 |
| 84 | 0.318 | 0.318 | 0.255 | 0.256 | +0.001 |
| 88 | 0.230 | 0.233 | 0.209 | 0.209 | +0.000 |

The other strengths were scored too. They decide nothing.

| Strength | Mean squared distance from the law | Heard | Omitted |
|---|---:|---:|---:|
| 0 | 0.738 | 0.2306 | 0.2596 |
| 0.01 | 0.162 | 0.2309 | 0.2612 |
| 0.03 | 0.092 | 0.2314 | 0.2606 |
| 0.1 | 0.054 | 0.2326 | 0.2616 |
| 0.3 | 0.022 | 0.2354 | 0.2632 |

- **No strength beats the control.** Picking the best one afterwards would not have helped either.
- **The hidden strikes pointed the wrong way.** With only one strike heard, every strength predicted
  the other one slightly better, by 0.001 to 0.006. With two strikes heard this gain is gone.
- **The gap stays the same.** At mf and ff the distance is 0.212 on heard and 0.260 on omitted
  strikes without a pull, and 0.214 and 0.262 with it.
- **The differences are small.** The change averages 0.002. The three streams of one key and
  split differ by about 0.012.

## What this means

**Free hammers are not the main cause of the gap.** Even hammers held almost exactly to
the law leave it at 0.047.

**The hammer of a single key is poorly determined.** At a strength of 0.01 the hammers give up most
of their distance from the law and lose only 0.0003 on heard strikes. At 0.3 they follow the law
almost exactly and lose 0.005. The strings, refitted each time, make up for most of the change. So
the scatter of the separate hammers from key to key should not be read as a property of the
real ones.

This is no contradiction to the [test of the law](middle-law.md), where it lost 0.028 to the
separate hammers. There the law had not heard the key and the strings stayed as they were.

Together the two tests close this route. Neither replacing the hammers by a law nor
pulling them towards one predicts better.

## Next

Give the wires of 98 and 101 a [second direction of vibration](treble-tones.md#next). There a
missing mechanism is measured: their fundamental needs more tones than the model can produce. The
[handoff](c6-handoff.md#proposed-next-experiment) has the plan.

## Method and limits

- **The omitted strikes are not entirely new.** The field, the level limits and the ranges from which
  the strings start come from fits that heard them. This is the same for every strength.
- **Some scores were seen early.** A rehearsal of the scoring used older fits for part of its data
  and showed scores on omitted strikes before the real fits had finished. The rule, the search
  and the report were already fixed and were not changed afterwards.
- The law hears the same strikes of all ten keys as the hammers.
- The first round searches 11 starts with 25 changes of the strings each, the next three rounds 3
  starts with 50. That makes 652,500 changes in 90 fits, after 120 fits without a pull that
  provide the starting points. All of it took just under six hours on a shared computer with 80 threads.
- There is one recording per key and dynamic. These keys have been studied
  repeatedly, so this is a development check.
- The [verification](../../internal/study/prediction/hammer_pull_verify_test.go) is the only step
  that reads an omitted strike. It solves 900 strikes directly. The largest energy residual is
  5.1 × 10⁻¹³ J and the largest relative waveform difference 1.3 × 10⁻¹³.
- The distance from the law and the split into heard and omitted mf and ff were computed after the
  verdict and decide nothing.
- The [eight reserved keys](campaign.md#reserved-keys) remain untouched.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction hammer-pull-report hammer-pull-study
go test -count=1 -run '^(TestHammerPull|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, copy the checkpoints of the [field refit](field-refit.md#reproduction)
to a new FIELD_RUN directory. It needs several hundred hours of processor time. `REFIT_SHARD=i/n` gives
one process every nth fit, so that several can run side by side.

```sh
set -e
export FIELD_RUN
go test -c -o "${FIELD_RUN:?}/pull.test" .
for name in Base Fit Choose Verify; do
  "$FIELD_RUN/pull.test" -test.v -test.timeout=0 -test.run="^TestHammerPull$name\$"
done
go run ../../../cmd/studies prediction hammer-pull-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr hammer-pull-study "$FIELD_RUN/report"
```
