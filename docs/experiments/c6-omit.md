# Predicting the hammer of a key the fit never heard

**22 December 2026 · Steinway B, MIDI 88 and 84 omitted in turn.** We
fitted one smooth hammer law to all three dynamics of the neighbouring keys
and used it for a key left out completely. The law had to beat a simple
interpolation between the two nearest separately fitted hammers. It
failed on 88 and won in two of three random streams on 84. The
rule required every stream on both keys.

**Decision.** Keep the existing fits. Playback is unchanged. The
largest part of the loss does not come from the hammer law. It comes from
the wire heights and the force distribution across the hammer face,
which no neighbour can supply. Resolve those before trying another law.

[Verdict](../../internal/study/prediction/c6-omit-study/verdict.csv) ·
[Every hammer](../../internal/study/prediction/c6-omit-study/result.csv) ·
[Search](../../internal/study/prediction/c6-omit-study/search.csv) ·
[Fit](../../internal/study/prediction/c6_omit_test.go)

## Result

Mean distance over pp, mf and ff of the omitted key. Lower is better.

| Hammer of the omitted key | Heard it | 88 | 84 |
|---|---|---:|---:|
| Existing fit | pp, ff | 0.206 | 0.241 |
| Fitted to this key | all | 0.210, 0.211, 0.210 | 0.242, 0.243, 0.243 |
| The same without wire gaps or face | all | 0.265, 0.265, 0.265 | 0.336, 0.337, 0.335 |
| **Smooth law** | no | 0.273, 0.287, 0.313 | 0.371, 0.415, 0.357 |
| Interpolated neighbours | no | 0.278, 0.279, 0.280 | 0.461, 0.461, 0.459 |

Three values are streams 0–2. The changes below compare the law with
the interpolated neighbours. Distance must fall by more than the
range between streams.

| Key, stream | Distance | Range | Late H1 | Late H2/H1 error | Beats neighbours |
|---|---:|---:|---:|---:|---|
| 88, 0 | −0.005 | 0.040 | +0.04 dB | −1.24 dB | No |
| 88, 1 | +0.008 | 0.040 | +0.17 dB | −2.99 dB | No |
| 88, 2 | +0.033 | 0.040 | +0.37 dB | −2.49 dB | No |
| 84, 0 | −0.091 | 0.058 | −0.47 dB | −3.66 dB | Yes |
| 84, 1 | −0.046 | 0.058 | −0.35 dB | −1.05 dB | No |
| 84, 2 | −0.102 | 0.058 | −0.13 dB | −6.00 dB | Yes |

The law predicts late brightness better in all six cases. On 84 it is
also closer in distance every time. Interpolation does badly there because
its two neighbours have different force exponents, 3 on 81 and 2.5–3 on
88, while C6 itself settles on 2.

The mf strike of the omitted key is the cleanest test. Neither the
hammer nor its strings or acoustic field have heard it.

| mf distance | Existing | Law | Neighbours |
|---|---:|---:|---:|
| 88 | 0.206 | 0.245, 0.266, 0.300 | 0.253, 0.254, 0.254 |
| 84 | 0.185 | 0.344, 0.405, 0.299 | 0.507, 0.504, 0.527 |

## Where the loss comes from

An omitted key gets equal wire heights and an even face. A real piano
is not that regular, and we cannot know its regulation from
the neighbours. The third row of the first table measures this cost with a
hammer fitted directly to the key.

| Increase in distance over a hammer fitted to the key | 88 | 84 |
|---|---:|---:|
| Wire heights and face unknown | 0.054 | 0.091–0.094 |
| Added by the law | 0.008–0.048 | 0.022–0.079 |
| Share of the first part | 53–87% | 54–80% |

There are two explanations, and this study cannot separate them.

- **Real regulation.** Wire heights differ by up to 0.15 mm per key. Then
  each key needs a little information of its own.
- **A crutch.** The strings were fitted together with these heights in
  earlier studies. They may compensate each other's errors.
  Removing one alone then overstates its importance.

This also exposes a mistake in the preset rule. A prediction counted as
*useful* within 0.02 of the existing fit, or 0.226 and 0.261. Even
a perfect law could not reach that without wire heights. The
main rule compares two arms with the same handicap and is unaffected.

## Does a smooth law exist?

**Below 93, almost.** The law for 76, 81 and 88 ends 0.010–0.034 above the
training limits in total. In the [previous study](c6-law.md) every shared
law was 6–43 above them. That study had other keys and trained
on two dynamics, so the numbers are not a direct comparison. The free level
offset removed most of what failed there. With key 88 omitted
the level excess is 2.4–4.3 dB, against 33–37 dB before.

**With 84 and 93, no.** That law is 16–22 above the limits. Most of it is
spectral distance at 81 and 84.

The price is the level offset per key. Relative to the existing fits
the law makes 88 weaker by 5–7 dB when trained on it and by 9–15 dB when
predicting it. A hammer fitted to 88 alone needs 0.1–0.5 dB. Such steps
between neighbours are not plausible for one recording session. They
show that existing fits hide level differences in the
hammer or the acoustic field.

## Key 93

Key 93 stays too bright at loud even when trained on it. The cause is
not its hammer. The attack error is 0.37–0.57 in every earlier split and at every
dynamic, against about 0.2 on 81 and 88. Refitting its hammer to all
three strikes leaves the distance at 0.458, against 0.454 before. Keys 98 and
101 are worse, with distances of 0.52–0.91. From 93 up the strings or
acoustic field are the problem, mostly in the fundamental.

So 93 trained the law only for 88, which needs a key above it. For 84 it was
left out. Key 76 fits well and was added to both.

## The velocity check

The check now runs for every fit within 0.01 of the limits, and a fit
that passes always ranks above one that does not.

- **Separate hammers pass.** All 12 meet every limit and the check. Before,
  10 of 36 did.
- **No law passes.** Two of the three laws for 84 rest just above
  0.01, where the check does not run. The search found no
  neighbouring point that passes. The new ranking stops such a fit
  from winning over one that passes but cannot create one.
- **Mostly one part fails.** The level rise from 1 to 32 must stay within
  1.5 dB of the existing fit. The laws miss that by up to 15 dB on 76 and 81.
  This limit again refers to an earlier hammer and not to a recording.
  Three of the nine key fits also jump by more than 2.85 dB.

## What to do next

The first and fourth point have been run. See the [refit](c6-refit.md).
Adapting the strings recovers about 85% of the cost on 88 and half on 84.

1. Refit strings and hammer together on 76, 81, 84 and 88 with
   equal wire heights and an even face, all three dynamics. If distances
   return to within 0.01 of the fits with free heights, drop those
   parameters. If not, treat them as real data of each key.
2. In that case, repeat this test and let the omitted key fit only its
   wire heights and face to a single strike. Score the other two.
3. Define the usefulness bar relative to the best fit under the same
   handicap.
4. Replace the limit on the rise from 1 to 32 by smoothness and
   monotonic level. The old hammer is not a reference.
5. Leave 93 and above until their strings and acoustic field are refitted.

## Method and limits

- All arms use the same strings, hammer mass, strike point and acoustic
  field per key, from the existing fit that omitted mf. They **have
  heard pp and ff of the omitted key**. Only its hammer is new.
  The test is therefore easier than a completely unknown key.
- The law has one exponent, one rounding switch and seven quantities
  that are linear in key, as in the [previous study](c6-law.md#method-and-verification).
  It extends to 76 but never beyond a bound. Wire heights and face of
  training keys are individual.
- Every fit starts from seven exponents with four hammers each, including
  one from the existing fits of its training keys. The best three
  exponents continue. Strings are not refitted. 24 fits took
  1,386,900 trials and 36 minutes on 12 threads. Each key gets about the
  same number of evaluations in every arm.
- The three streams of separate hammers agree within 0.001. The laws
  differ by 0.040 and 0.058, so they have not converged or are
  poorly determined.
- Each key has one free level offset. After removing the change in impact
  speed, its three dynamics may differ by 2 dB in total from the existing fit.
- The rule, arms and keys were fixed in the code before scoring. These
  keys have been studied repeatedly, with one recording per key and
  dynamic. This is a development check.
- The [verification](../../internal/study/prediction/c6_omit_verify_test.go)
  solves 168 strikes directly. The largest energy residual is
  2.0 × 10⁻¹⁴ J and the largest relative waveform difference
  1.3 × 10⁻¹³. All objectives repeat. The
  [report](../../internal/study/prediction/calreport/omit.go) recomputes
  winners, limits and the verdict from them.
- The [eight reserved keys](campaign.md#reserved-keys) remain untouched.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction c6-omit-report c6-omit-study
go test -count=1 -run '^(TestOmitOrder|TestOmitLaw|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, extract the [45 handoff inputs](c6-handoff.md) into
a fresh absolute FIELD_RUN directory.

```sh
set -e
export FIELD_RUN GOMAXPROCS=12 GOMEMLIMIT=3000MiB
go test -c -o "${FIELD_RUN:?}/omit.test" .
for step in Fit Verify; do
  "$FIELD_RUN/omit.test" -test.v -test.timeout=3h -test.run="^TestC6Omit${step}$"
done
go run ../../../cmd/studies prediction c6-omit-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr c6-omit-study "$FIELD_RUN/report"
```
