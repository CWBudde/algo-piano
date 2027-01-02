# Does the method work on keys that did not shape it?

**2 January 2027 · Steinway B, 13 keys: MIDI 45, 48, 51, 55, 58, 61, 65, 68, 72, 75, 79, 82 and 87.** Every setting so far belongs to a key
that the studies have used again and again. We gave 13 other plain keys [one setting for pp, mf and ff](outer-keys.md) in the same way and asked how close
they come.

**Decision.** *Not well enough. The mean distance is 0.301, and at most 0.25 was allowed.*
The development keys in the same range have 0.235. The five keys 58, 61, 68, 72 and 75 come as close as they do. 45 to 55, 65 and 79 to 87 do not.
Playback is unchanged.

[Verdict](../../internal/study/prediction/fresh-keys-study/verdict.csv) ·
[Result per key](../../internal/study/prediction/fresh-keys-study/result.csv) ·
[Parts of the distance](../../internal/study/prediction/fresh-keys-study/parts.csv) ·
[Best and worst fit](../../internal/study/prediction/fresh-keys-study/spread.csv) ·
[Independent fits](../../internal/study/prediction/fresh-keys-study/streams.csv) ·
[Control](../../internal/study/prediction/fresh-keys-study/control.csv) ·
[Test](../../internal/study/prediction/fresh_keys_test.go)

## The test

Each key is fitted three times with the same effort: to pp and mf, to pp and ff, and to all three. The soundboard is the present one. It has not heard
these keys. A fresh key has no calibration, so the search starts from a mixture of those of its neighbours.

The rule was fixed before the first recording was opened. The mean of the fits to all three dynamics had to be at most 0.25. These fits have heard
all three strikes. Passing would have been necessary for the goal of the campaign, but not enough.

**The keys are not entirely unknown.** The first calibration of the campaign used them in one early estimate of how stiff the hammer felt is, and older studies
used them too. No later fit and no soundboard has heard them.

## Result

Mean distance over pp, mf and ff. Lower is better.

| Key | Fits to two strikes | One setting | Cost |
|---|---:|---:|---:|
| 45 | 0.338 | 0.340 | 0.002 |
| 48 | 0.312 | 0.316 | 0.003 |
| 51 | 0.406 | 0.412 | 0.005 |
| 55 | 0.545 | 0.541 | -0.004 |
| 58 | 0.245 | 0.244 | -0.002 |
| 61 | 0.228 | 0.235 | 0.007 |
| 65 | 0.278 | 0.283 | 0.006 |
| 68 | 0.160 | 0.164 | 0.003 |
| 72 | 0.204 | 0.210 | 0.006 |
| 75 | 0.138 | 0.147 | 0.009 |
| 79 | 0.377 | 0.389 | 0.013 |
| 82 | 0.331 | 0.359 | 0.028 |
| 87 | 0.251 | 0.275 | 0.023 |
| **All 13** | 0.293 | **0.301** | 0.008 |
| 15 development keys, 43 to 88 | 0.230 | 0.235 | 0.004 |

- **One setting is not the problem.** Even fits to two strikes only reach 0.293 on the strikes that they heard.
- **More search is not the answer.** Three independent searches have means within 0.0001 of each other. With a given soundboard, they also agree within 0.008 on
  each key.
- **The result does not hang on 55, the worst key.** The other twelve have a mean of 0.281.
- **The soundboard matters on 55.** There are two, one fitted without mf and one without ff. With the first its distance is 0.492, with the second 0.591.
- **The starting point is not the cause.** Six development keys went through the same steps, as if they were fresh. They lost only 0.001
  against their own earlier fits.

Strikes that neither fit nor soundboard have heard have a mean distance of 0.318 at mf and 0.386 at ff. On the development keys it is 0.251 and 0.284.
They decide nothing here.

## Where the error comes from

We looked into this while the last fits were still running. **These are first indications. They decide nothing and are not archived.**

- **From 45 to 55 the present soundboard is no better than none.** It was fitted on other keys and does not carry over to these. A
  soundboard fitted to each key alone lowers the error clearly.
- **A new soundboard for all keys did not help at first** on low keys that it had not heard. More keys alone are not enough. It may have to change more
  smoothly along the bridge.
- **On 55 the computed plate has a resonance at 195 Hz,** next to the fundamental of 196 Hz. The fundamental fades too fast there.
- **79, 82 and 87 stay unexplained.** Their own soundboard gains little.

## Next

Find [a soundboard that suits keys it has not heard](c6-handoff.md#proposed-next-experiment). Until then, do not expect these distances on the other keys of
the piano.

## Method and limits

- The search, ranges, effort and distance are those of the [outer keys](outer-keys.md). Pitch may move by 8 cents, because a fresh key has no earlier
  fit.
- The limits for the level of each dynamic come from the four nearest development keys.
- No key has the [second direction of vibration](string-search.md) or the [added knock](wide-knock.md).
- All settings keep the limits of level and velocity. A fast and a complete solver agree on every best fit.
- The 234 fits took about 30 hours on up to 64 threads of a shared computer. One fit of the outer keys was repeated there and gave the same file, byte for byte.
- Each key has one recording per dynamic. All come from one piano, room and pair of microphones. These keys are no longer fresh.
  13 others between 43 and 88 stay closed for a later check, and the [eight reserved keys](campaign.md#reserved-keys) remain untouched.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction fresh-keys-report fresh-keys-study
go test -count=1 -run '^(TestFreshKeys|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, use the FIELD_RUN directory of the [outer keys](outer-keys.md#reproduction) with its results in it. IOWA_DIR and
IOWA_CENTRAL hold the recordings. `REFIT_SHARD=i/n` gives one process every nth of 246 fits.

```sh
set -e
export FIELD_RUN IOWA_DIR IOWA_CENTRAL
go test -c -o "${FIELD_RUN:?}/fresh.test" .
for set in control keys; do
  FRESH_SET=$set "$FIELD_RUN/fresh.test" -test.v -test.timeout=0 -test.run='^TestFreshKeysPrepare$'
done
"$FIELD_RUN/fresh.test" -test.v -test.timeout=0 -test.run='^TestFreshKeysFit$'
for set in control keys; do
  FRESH_SET=$set "$FIELD_RUN/fresh.test" -test.v -test.timeout=0 -test.run='^TestFreshKeysVerify$'
done
go run ../../../cmd/studies prediction fresh-keys-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr fresh-keys-study "$FIELD_RUN/report"
```
