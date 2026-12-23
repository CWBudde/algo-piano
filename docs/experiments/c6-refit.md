# Are wire heights and the hammer face real?

**22 December 2026 · Steinway B, MIDI 76, 81, 84 and 88.** Earlier fits gave
each key its own wire heights and its own force distribution across the
hammer face. We refitted strings and hammer together, once with equal
heights and an even face and once with both free. Free is
closer on the strikes it was trained on. It does not reliably predict
the strikes it never heard.

**Decision.** *Unproven*, by the preset rule. The parameters cannot be
dropped without losing accuracy, and must not be used in a prediction. Keep the
existing fits. Playback is unchanged.

[Verdict](../../internal/study/prediction/c6-refit-study/verdict.csv) ·
[Fit](../../internal/study/prediction/c6-refit-study/fit.csv) ·
[Prediction](../../internal/study/prediction/c6-refit-study/predict.csv) ·
[Every fit](../../internal/study/prediction/c6-refit-study/result.csv) ·
[Search](../../internal/study/prediction/c6_refit_test.go)

## The rule

Both parts were fixed in the code before any omitted strike was scored.

1. **Dispensable** if, trained on all three dynamics, the even fit is within
   0.01 of the free one on every key, in every stream and for both goals.
2. **Descriptive** if, in every stream, the free fit has a lower mean
   distance on all omitted strikes by more than the range between streams,
   with late H1 at most 0.2 dB worse and a lower late H2/H1 error.

If 1 holds, drop the parameters. If only 2 holds, keep them as data of each key.
If neither holds, they improve the fit without evidence that they
describe the piano. The second part was not in the original proposal. We added
it because more parameters should always fit the training strikes at least as well.

There are two goals. *Limits* is the objective of the earlier studies.
A fit that meets its limits gains nothing there from a lower
distance, so *distance* minimizes the distance itself. Only *limits*
decides the second part.

## Trained on all three dynamics

Mean distance over pp, mf and ff in streams 0–2. Lower is better.

| Key | Existing | Even, limits | Free, limits | Even, distance | Free, distance |
|---|---:|---:|---:|---:|---:|
| 76 | 0.124 | 0.130, 0.128, 0.128 | 0.128, 0.127, 0.128 | 0.125, 0.125, 0.127 | 0.109, 0.110, 0.110 |
| 81 | 0.268 | 0.291, 0.289, 0.290 | 0.261, 0.260, 0.262 | 0.283, 0.283, 0.282 | 0.253, 0.253, 0.247 |
| 84 | 0.241 | 0.290, 0.291, 0.289 | 0.245, 0.240, 0.241 | 0.287, 0.295, 0.285 | 0.231, 0.227, 0.233 |
| 88 | 0.206 | 0.219, 0.217, 0.219 | 0.208, 0.209, 0.208 | 0.214, 0.212, 0.212 | 0.180, 0.179, 0.180 |

The even fit is within 0.01 in 4 of 24 comparisons, so the first part fails.

**Most of the gain is in the soft strike.** On 84 the pp distance falls from
0.461 to 0.327 for the limits goal, while mf and ff change by at most 0.006. On 81
it falls from 0.304 to 0.245 and on 88 from 0.306 to 0.262. Key 76 does
not change.

## Strikes the fit never heard

Mean distance over all four keys. "All" decides.

| Omitted | Existing | Even, limits | Free, limits | Even, distance | Free, distance |
|---|---:|---:|---:|---:|---:|
| **All** | 0.258 | 0.277, 0.276, 0.276 | 0.273, 0.285, 0.345 | 0.280, 0.284, 0.281 | 0.310, 0.279, 0.309 |
| pp | 0.301 | 0.348, 0.337, 0.347 | 0.330, 0.361, 0.556 | 0.350, 0.333, 0.357 | 0.454, 0.385, 0.472 |
| mf | 0.205 | 0.219, 0.216, 0.215 | 0.227, 0.219, 0.219 | 0.213, 0.232, 0.208 | 0.213, 0.195, 0.197 |
| ff | 0.268 | 0.263, 0.275, 0.266 | 0.261, 0.274, 0.260 | 0.279, 0.288, 0.276 | 0.264, 0.256, 0.259 |

- **No stream passes the second part.** For the limits goal, free is ahead by
  0.004 in stream 0 and behind by 0.009 and 0.069 in the others. The range
  between streams is 0.072. Late H1 is 0.3–1.5 dB worse and the late
  H2/H1 error 0.1–3.4 dB worse.
- **The soft strike causes the failure.** Free fits that did not hear
  pp reach 0.50–0.85 on it in eight of 24 cases. The even arm stays below 0.50. The same parameters gain most when pp
  is in the training set. Two louder strikes do not determine them.
- **Neither arm beats the existing fits overall.** Those came from
  other objectives and searches, so this is not a fair comparison
  of models. It does show that a better training score did not
  carry over here.

With pp in the training set the picture is less clear. For the distance
goal, free is then better on mf and ff in five of six pooled comparisons and
level in the sixth. For the limits goal it is slightly worse on mf and
slightly better on ff. We noticed this after scoring, so it is a
question for a new test and not a result.

## How much was compensation?

The [omitted-key study](c6-omit.md#where-the-loss-comes-from) removed
heights and face while keeping the old strings. Here the strings may
adapt. Both columns use the same acoustic field and all three dynamics.

| Distance without heights and face | Old strings | Refitted strings, limits | Own fit with both |
|---|---:|---:|---:|
| 88 | 0.265 | 0.217–0.219 | 0.210 |
| 84 | 0.335–0.337 | 0.289–0.291 | 0.242 |

On 88 refitting the strings recovers about 85% of the loss and on 84 about
half. So that study overstated the importance of these parameters.
A large part compensated for strings that had been fitted together with
them.

**The fitted values are not stable.** If they were properties of the piano,
omitting another strike should return the same ones. Their mean moves
between splits by 0.11–0.95 of its search range, 0.45 in the median.
Between streams of one split it moves by 0.04–0.52, 0.2 in the
median. On 84 the height of the right wire moves by 0.79–0.95 between splits.
Part of this may come from the starting point, which differs per split.
The fit also hardly tells the two outer wires apart. In a later check on the
private fits, allowing them to swap
removes about a quarter of the movement on 84 for the limits goal and less elsewhere. On 76 and 84 the
values then differ between splits about as much as between keys.

## The limits favour the free fit

With the limits goal, all 48 free fits meet the limits and the velocity
check. Only 16 of 48 even fits do. Trained on all dynamics, none does on
81, 84 or 88. Most of the excess is spectral distance. The limits are those of the
existing fits, which had free heights, so even starts at a disadvantage.
The distance goal has no such limits. All 96 of its fits pass and
the even arm still ends 0.015–0.067 behind.

The acoustic field and the starting strings were also fitted along with
free heights. Two of the four starts per exponent therefore draw random
strings. They won only 4 of 192 runs, so the winners stay close to
the old strings. A better even fit further away remains possible.

## The new velocity check

The level rise from 1 to 32 no longer refers to an earlier hammer. The check
now asks for steps of at most 2.85 dB and a level that never falls by more than
0.05 dB as the command rises.

**All four existing C6 fits fail it.** Their level falls by 0.41–1.98 dB somewhere
in the sweep. The existing fits of 76, 81 and 88 pass. The new free fits pass on
all keys.

## What came next

The remaining question was whether free heights predict mf or ff when pp is in the
training set. It has been [tested on keys 64, 67, 70 and 73](wire-heights.md)
with the distance goal. The advantage did not repeat. Predictions now use equal
heights and an even face and accept the loss at pp.

## Method and limits

- Each fit refits the nine string parameters, the hammer law and one exponent.
  The free arm adds two wire heights and two face shapes. Hammer mass,
  strike point and acoustic field stay fixed. They come from the existing fit
  that omitted the same strike, or mf if nothing is omitted.
- String bounds are wider than before. Several existing fits lay outside the old
  bounds, and six of 16 rested on the limit for the tilt of the bridge load.
- Each fit starts from seven exponents with four hammers each. The best start per
  exponent and then the best three exponents alternate between new strings
  and 96 hammer draws. Both arms get the same number of draws.
- Two arms, two goals, four keys, four splits and three streams give 192 fits
  with 26,922,240 trials. The search took 84 minutes on 62 threads.
- For a fixed key everything but its own strings reduces to one impulse
  response. A change of strings now costs 0.23 s instead of 5 s. Scores
  agree with the full kernel to about 10⁻¹⁴.
- The exponent is not determined. Winners cover 1.5–4.5, and 19 of 96
  winners in each arm rest on one of its bounds.
- The search was stopped twice and restarted with fewer rounds because it was too slow.
  No omitted strike had been scored.
- These keys have been studied repeatedly, with one recording per key and
  dynamic. This is a development check.
- The [verification](../../internal/study/prediction/c6_refit_verify_test.go)
  is the only step that reads an omitted strike. It solves 624 strikes directly.
  The largest energy residual is 2.3 × 10⁻¹³ J and the largest relative
  waveform difference 1.4 × 10⁻¹³. All objectives repeat. The
  [report](../../internal/study/prediction/calreport/refit.go) recomputes
  winners, limits and the verdict.
- The archive contains the spread of the fitted heights, not their values.
- The [eight reserved keys](campaign.md#reserved-keys) remain untouched.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction c6-refit-report c6-refit-study
go test -count=1 -run '^(TestSupportKernel|TestRefitMoves|TestDamagedMeasurements)$' ./coupling . ./calreport
```

For a private rerun, extract the [45 handoff inputs](c6-handoff.md) into
a fresh absolute FIELD_RUN directory. The search takes about 77 hours of
processor time. On a large machine split it into processes of two threads.
A single process with many threads spends most of its time waiting for
memory. Set `SHARDS` to about half the number of threads.

```sh
set -e
export FIELD_RUN GOMEMLIMIT=1500MiB GOGC=400
SHARDS=${SHARDS:-6}
go test -c -o "${FIELD_RUN:?}/refit.test" .
jobs=()
for ((i = 0; i < SHARDS; i++)); do
  REFIT_SHARD=$i/$SHARDS GOMAXPROCS=2 "$FIELD_RUN/refit.test" \
    -test.v -test.timeout=48h -test.run='^TestC6RefitFit$' > "$FIELD_RUN/fit-$i.log" 2>&1 &
  jobs+=($!)
done
for job in "${jobs[@]}"; do wait "$job"; done
GOMAXPROCS=$((2 * SHARDS)) GOMEMLIMIT=6GiB "$FIELD_RUN/refit.test" \
  -test.v -test.timeout=3h -test.run='^TestC6RefitVerify$'
go run ../../../cmd/studies prediction c6-refit-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr c6-refit-study "$FIELD_RUN/report"
```

Finished stages are kept, so an interrupted search can be repeated. The search
only repeats exactly on the same type of processor. Different rounding sends the random
search down another path, so expect other winners elsewhere. A second
verification of the same winners on another processor differed in one value of
`settings.csv` by 6 × 10⁻¹⁵ and in nothing else.
