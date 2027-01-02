# Can keys share a soundboard?

**2 January 2027 · Steinway B, 28 plain keys from MIDI 43 to 88.** The present soundboard was fitted to 24 development keys. It seemed to be
[no help on low keys that it had not heard](fresh-keys.md#where-the-error-comes-from). We looked for one that keys can share and judged it only on keys that it had not heard.

**Decision.** *No. The best new soundboard is no better than none at all: 0.290 against 0.288.*
It beats the present one by 0.011, where at least 0.015 was needed. The present one only helps the keys that shaped it. Playback is unchanged.

[Verdict](../../internal/study/prediction/shared-board-study/verdict.csv) ·
[Result per key](../../internal/study/prediction/shared-board-study/result.csv) ·
[Both sets of fits](../../internal/study/prediction/shared-board-study/fits.csv) ·
[All designs](../../internal/study/prediction/shared-board-study/designs.csv) ·
[Parts of the distance](../../internal/study/prediction/shared-board-study/parts.csv) ·
[Test](../../internal/study/prediction/shared_board_test.go)

## The test

Here, a soundboard is a set of 112 resonances that turn the force at the bridge into sound. How loud each one is depends on the place along the bridge. We compared 48 designs:
4, 8, 12 or 24 points along the bridge, four costs for differences between neighbouring points and three costs for loud resonances.

Each key was left out once and scored with the soundboard of the other 27. These 27 also chose the design. Strings and hammer then followed with the same effort and
random numbers for three soundboards:

- **Present:** the one of the earlier studies. It has heard the 15 development keys, but not the 13 fresh ones.
- **None:** only the direct path of the bridge.
- **New:** the one that the other 27 keys share.

The rule was fixed before any of these designs was tried. On the 13 fresh keys, the new soundboard had to be at least 0.015 better than both others. It also had to beat the present one
in both sets of fits and keep all limits.

## Result

Mean distance over pp, mf and ff. Lower is better. In brackets, the present soundboard has heard the keys.

| Keys | Present | None | New |
|---|---:|---:|---:|
| 45, 48, 51 and 55 | 0.402 | 0.370 | 0.375 |
| 58, 61, 65, 68, 72, 75, 79, 82 and 87 | 0.256 | 0.251 | 0.252 |
| **13 fresh keys** | 0.301 | **0.288** | 0.290 |
| 15 development keys | (0.235) | 0.298 | 0.297 |

- **A shared soundboard brings nothing to a key that it has not heard.** The new one beats none on 7 of the 13 fresh keys and loses on 6. On the development keys,
  left out in the same way, the two are equal as well.
- **The data ask for as little soundboard as possible.** Of the 48 designs, 51 of 56 choices went to the strongest cost for loud resonances together with the
  strongest cost for differences.
- **The present one is worse than none on the fresh keys.** More than half of that comes from 51. Without it, the lead of the new one over the present one shrinks from 0.011 to 0.005.
- **The fresh keys are not harder than the development keys.** Without a soundboard the two groups are close, 0.288 and 0.298. The gap between 0.301 and 0.235 comes from a
  soundboard that had heard one group and not the other.

## What this means

**Earlier distances of development keys are no forecast for other keys.** Expect about 0.29 there, not 0.235. We did not test whether earlier
comparisons on these keys would also turn out differently.

A soundboard fitted to one key alone does help that key. Before strings and hammer follow, it lowers the distance on the fresh keys from 0.301 to 0.253. It has heard all three
strikes, so this may be learned by heart.

Why nothing carries over is open. What the two microphones pick up may change too much from key to key for a shared set of resonances to follow. The
resonances themselves may also be wrong, because their frequencies were not measured.

## Next

Give [each key its own soundboard](c6-handoff.md#proposed-next-experiment) and judge it on a loudness that it has not heard.

## Method and limits

- The strings started from fits with the present soundboard. Those fits favour it, and the search that followed may not have removed all of that. It had 400 rounds
  in each of 8 chains.
- With the present soundboard the search found almost nothing new. The mean on the fresh keys fell by 0.0001.
- The chosen designs lie at the edge of the grid. A still stronger cost for loud resonances would come closer to none.
- The soundboards left the key out, but the designs were chosen with soundboards that had heard it. This could only favour the new one.
- All designs use the same 112 resonances. Other resonances were not tried.
- All settings keep the limits of level and velocity. A fast and a complete solver agree on every best fit.
- The soundboards took about 4 hours and the 168 fits about 50 minutes on up to 64 threads of a shared computer.
- No recording was opened that was closed before. One piano, one room and one pair of microphones.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction shared-board-report shared-board-study
go test -count=1 -run '^(TestSharedBoard|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, use the FIELD_RUN directory of the [fresh keys](fresh-keys.md#reproduction) with its results in it. IOWA_DIR and
IOWA_CENTRAL hold the recordings. `REFIT_SHARD=i/n` gives one process every nth of 168 fits.

```sh
set -e
export FIELD_RUN IOWA_DIR IOWA_CENTRAL
go test -c -o "${FIELD_RUN:?}/share.test" .
for held in 80 127; do
  BENCH_OUT=$FIELD_RUN BENCH_HELD=$held "$FIELD_RUN/share.test" -test.v -test.timeout=0 -test.run='^TestBoardBenchStrikes$'
  BENCH_HELD=$held "$FIELD_RUN/share.test" -test.v -test.timeout=0 -test.run='^TestSharedBoardDesigns$'
done
REFIT_SHARD=0/1 "$FIELD_RUN/share.test" -test.v -test.timeout=0 -test.run='^TestSharedBoardFit$'
SHARE_VERIFY=1 "$FIELD_RUN/share.test" -test.v -test.timeout=0 -test.run='^TestSharedBoardVerify$'
go run ../../../cmd/studies prediction shared-board-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr shared-board-study "$FIELD_RUN/report"
```
