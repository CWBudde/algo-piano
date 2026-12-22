# One hammer law for four treble keys

**22 December 2026 · Steinway B, MIDI 81, 84, 88 and 93.** We fitted
one felt force law and launch curve that vary smoothly with key, and
compared them with the same search using a separate hammer for each key.
The shared law failed the preset rule in all three random streams. It
met the training limits in none of its nine fits.

**Decision.** Keep the [joint fit](c6-joint.md) on C6 and the contact fits
elsewhere. Playback is unchanged. Separate hammers with much
wider bounds did not predict an omitted loud strike better either. They do
reproduce it when it is in the training set. Two softer recordings
of a key do not determine its loud strike, so the next experiment
should omit keys instead of dynamics.

[Verdict](../../internal/study/prediction/c6-law-study/verdict.csv) ·
[Means](../../internal/study/prediction/c6-law-study/mean.csv) ·
[Every fit](../../internal/study/prediction/c6-law-study/result.csv) ·
[Exponents](../../internal/study/prediction/c6-law-study/exponents.csv) ·
[Fit](../../internal/study/prediction/c6_law_test.go)

## The preset rule

Judge the split with loud (127) omitted first. In every stream the
shared law must meet all training limits, lower the mean omitted distance by
more than the range between streams, keep the pooled omitted late H1 RMS
within +0.2 dB and lower the pooled late H2/H1 error.

| Loud omitted | Distance | Change | Late H1 change | Late H2/H1 error change | Keys outside a limit |
|---|---:|---:|---:|---:|---:|
| Existing fits | 0.3823 | | | | 0 |
| Shared, stream 0 | 0.4230 | +0.0408 | +0.69 dB | +0.02 dB | 4 of 4 |
| Shared, stream 1 | 0.3707 | −0.0116 | +0.30 dB | +0.83 dB | 4 of 4 |
| Shared, stream 2 | 0.3866 | +0.0043 | +0.07 dB | −2.48 dB | 4 of 4 |

The shared streams differ by 0.052 in distance. The one gain is far
smaller than that. The rule therefore stops here. The other
splits do not change the picture: over all three, distance rose
by 0.044–0.051.

## What limits the shared law

The search minimizes the training error plus a large penalty for each
limit exceeded. The sums below are over four keys and all strikes.
Spectral distances count 100 times.

| Omitted | Level (dB) | Spectrum, attack and upper partials | Late H1 (dB) |
|---|---:|---:|---:|
| 127 | 33–37 | 5.6–8.7 | 0.3–1.1 |
| 80 | 14–19 | 3.7–8.4 | 0.5–1.1 |
| 32 | 2.6–3.8 | 2.0–3.5 | 0.3–0.6 |

Most of it is **level**. The three streams end within 1 of each other
in every split, so this is unlikely to be a poor start.
Level is compared after removing the change in impact speed. It must stay within
1 dB of the contact fit of the same key. With loud omitted, C6 is
14.7–17.6 dB too weak at pp, 6.7–10.0 at mf and 3.8–6.1 at ff.

This limit deserves caution. The reference level comes from each key's
earlier hammer, not from a measurement, and the acoustic field was
calibrated with that hammer. A constant offset per key could hide in it.
Subtracting the best offset afterwards removes about 64% of the
excess with loud omitted, 63% with medium omitted and 30% with soft
omitted. The rest depends on the dynamic. A search that may choose
the offset could settle elsewhere, so this run does not show that no smooth
law exists. It shows that none was found under these limits.

## Separate hammers show the actual problem

The control has the same starts, bounds and number of evaluations
on each key. It fits the training strikes much better but
does not improve the omitted loud strike.

| Loud omitted | Distance | Late H1 RMS | Late H2/H1 RMS error | First-window ratio error |
|---|---:|---:|---:|---:|
| Existing fits | 0.3823 | 3.15 | 15.7 | 14.7 |
| Separate, streams 0–2 | 0.3859, 0.3840, 0.3894 | 3.09, 3.11, 3.14 | 14.7, 15.4, 15.0 | 12.5, 12.6, 9.9 |

The brightness error falls slightly. Distance rises in every stream.
Compare the late H2/H1 error of the *loud* strike, in dB, when it
is omitted and when it is trained on:

| Key | Loud omitted | Loud trained, 80 omitted | Loud trained, 32 omitted |
|---|---:|---:|---:|
| 81 | −24.1, −23.4, −22.5 | −0.1, −0.0, −0.8 | −3.4, −3.2, −3.1 |
| 84 | −14.0, −17.2, −16.5 | −1.2, −1.6, −1.4 | −3.4, −2.6, −1.2 |
| 88 | −6.1, −3.7, −5.0 | −0.2, −0.2, +0.5 | −2.8, −2.5, −1.9 |
| 93 | +7.1, +10.1, +9.8 | +8.5, +3.1, −3.2 | +3.8, +5.6, +5.6 |

On 81, 84 and 88 the model can produce the loud brightness. It does not
infer it from pp and mf. Key 93 stays too bright in most fits even
when trained on loud. Its mechanics or acoustic field may
limit it.

### Change from soft to medium

With loud omitted, both recordings of this step are in the training
set. Values are changes in first-window H2/H1 in dB.

| Key | Recorded | Separate, streams 0–2 | Shared, streams 0–2 |
|---|---:|---:|---:|
| 81 | +10.4 | +5.4, +5.6, +8.3 | +1.6, −5.5, −2.2 |
| 84 | −14.8 | −6.8, −7.2, −8.4 | +8.0, −3.8, −9.2 |
| 88 | −5.5 | −4.4, −2.6, −4.3 | +9.9, −10.3, −0.9 |
| 93 | −8.2 | −8.1, +3.4, +2.5 | +2.4, +5.9, −8.4 |

One of three separate streams has the right sign on all four keys. No
shared stream does. C6 now reaches 46–57% of the recorded fall, up from 40% in
the [previous fit](c6-contrast.md#which-split-can-reproduce-the-dip).

## The earlier search was too narrow

- **Exponent.** The solver and all earlier searches allowed felt force
  exponents of 2–3. They now cover 1.5–4.5. Of the 36 separate
  winners, 21 use 2.0, six 2.5, three 3.0 and one 3.5. Three
  sit on the new lower bound and two on the upper. So 2.0 was
  a real preference, not only a bound.
- **Launch.** The old ±1 dB level check also fixed the launch
  curve, although the recording gain is unknown. It is now free. Fitted
  impact speeds at 127 range from 2.1 to 8 m/s, so these data
  do not determine it. Three separate winners reach the 8 m/s bound.
- **Other bounds.** Five separate winners reach a limit of
  the speed scale of felt loss. One shared fit reaches zero or
  maximum surface depth. Every case is in the `Bounds` column.

## A gap in the velocity check

The search was meant to reject any fit that jumps by more than 2.85 dB
between neighbouring velocities. The check is slow, so it ran only when
all other limits were met exactly. Many separate fits stopped about
0.00001 outside a limit and skipped it. Only 10 of 36 pass everything.
Some jump by 5–18 dB.

- **The verdict is unaffected.** The final shared fits exceed the
  limits by at least 6.1 in total. The check was not what stopped them.
- **The arms remain comparable.** Both were searched under the same,
  slightly looser rule.
- **No separate fit is a candidate for playback.** The report counts
  every such fit as outside the limits. A new search must run the check
  within a tolerance and prefer any fit that passes it.

We found this in the training columns, before looking at any omitted
score, and did not change the fits or the rule. The report was changed
to record the check instead of assuming it.

## What to do next

This has been run. See the [omitted-key study](c6-omit.md).

1. Fit all three dynamics of each training key together and **omit
   whole keys**. That tests what a full instrument needs: a
   hammer interpolated from its neighbours. Start with 88 omitted,
   then 84. Fit the strings of the omitted key without its brightness.
2. Give each key one free level offset, equal for all dynamics.
   Report it. An implausible jump between neighbours would then show
   up as an offset instead of blocking the search.
3. Apply the velocity check to every fit within 0.01 of the limits
   and rank fits that pass it first.
4. Look at 93 separately before including it. It stays too bright at
   loud even when trained on it.

## Method and verification

- The shared law has one exponent, one rounding switch and seven
  quantities given at keys 81 and 93: stiffness, rate loss, its speed
  scale and growth with indentation, surface depth, and impact speed at
  32 and 127. Values between are linear, or linear in the logarithm. The
  change between the ends is limited. Wire heights, force across the
  face and strings stay individual. Hammer mass, strike point and
  acoustic field are fixed.
- Each fit starts from seven exponents with four hammers each: the
  existing fits and three drawn over the whole range. The best start per
  exponent continues, then the best three exponents also refit the
  strings for 16 rounds. The objective is that of the
  [previous study](c6-contrast.md#method-and-verification).
- Three random streams, three splits and five sets of keys give 45 fits
  with 2,090,988 trials. The search took 100 minutes on 12 threads.
- The rule was fixed in the code before scoring. The condition
  on training limits was written down while the fit ran, also before
  scoring. These keys have been studied repeatedly, so this is a
  development check. There is one recording per key and dynamic.
- The [verification](../../internal/study/prediction/c6_law_verify_test.go)
  solves 261 strikes directly. The largest energy residual is
  1.5 × 10⁻¹⁴ J and the largest relative waveform difference
  1.1 × 10⁻¹³. All objectives repeat.
- The [report](../../internal/study/prediction/calreport/law.go)
  recomputes objectives, limits and winners from the direct strikes.
- The solver change leaves earlier results intact. A replay of the
  [previous study](c6-contrast.md) matches its archive byte for byte.
- The [eight reserved keys](campaign.md#reserved-keys) remain untouched.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction c6-law-report c6-law-study
go test -count=1 -run '^(TestLawBlocks|TestHammerLaw|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, extract the [45 handoff inputs](c6-handoff.md) into
a fresh absolute FIELD_RUN directory.

```sh
set -e
export FIELD_RUN GOMAXPROCS=12 GOMEMLIMIT=3000MiB
go test -c -o "${FIELD_RUN:?}/law.test" .
for step in Fit Verify; do
  "$FIELD_RUN/law.test" -test.v -test.timeout=6h -test.run="^TestC6Law${step}$"
done
go run ../../../cmd/studies prediction c6-law-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr c6-law-study "$FIELD_RUN/report"
```
