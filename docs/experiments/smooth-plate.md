# Does the computed plate drain the wrong notes?

**2 January 2027 · Steinway B, 28 plain keys from MIDI 43 to 88.** The model couples the strings to a computed plate. Nobody measured where its resonances lie. One at 195 Hz sits
next to the fundamental of key 55 and drains it about four times as fast as the recording fades. We replaced the plate by one whose resonances do not stand out.

**Decision.** *Keep the present plate. The smooth one is not enough better.* Without a soundboard it gains 0.004, where at least 0.010 was needed. With the present soundboard it loses 0.004.
Key 55 improves a lot, by 0.11 to 0.15, but most other keys do not. Playback is unchanged.

Without a soundboard:
[Verdict](../../internal/study/prediction/bare-plate-study/verdict.csv) ·
[Result per key](../../internal/study/prediction/bare-plate-study/result.csv) ·
[Parts of the distance](../../internal/study/prediction/bare-plate-study/parts.csv) ·
[Test](../../internal/study/prediction/bare_plate_test.go)

With the present soundboard:
[Verdict](../../internal/study/prediction/smooth-plate-study/verdict.csv) ·
[Result per key](../../internal/study/prediction/smooth-plate-study/result.csv) ·
[Parts of the distance](../../internal/study/prediction/smooth-plate-study/parts.csv) ·
[Fades](../../internal/study/prediction/smooth-plate-study/plate-fades.csv) ·
[Test](../../internal/study/prediction/smooth_plate_test.go)

## The test

The plate takes energy from the strings. It has 80 sharp resonances. Their density and mean strength suit a grand, but their frequencies are a guess. We compared three plates:

- **Present:** sharp resonances where the earlier studies put them.
- **Smooth:** the same ones, but so wide that none stands out. The mean loss stays the same.
- **Moved:** sharp ones, all higher by half their spacing. This shows what another guess does.

None of them was fitted. Strings and hammer then followed with the same effort and random numbers for each plate.

The comparison ran twice. The first one kept the present soundboard, which was fitted together with the present plate and so favours it. The second one had
[no soundboard](shared-board.md), so that no group of keys had heard anything in advance. It decides about the plate. The first one only decides about a change that
keeps the present soundboard.

Both had the same rule, fixed before any fit with another plate. The smooth plate had to be at least 0.010 better than the present one in the mean. It also had to be better on the fresh
keys, on the development keys, in both sets of fits and against the moved plate, and keep all limits. The rule for the second comparison was written when eight fits of the first one,
on 43, 45 and 46, were known.

## Result

Mean distance over pp, mf and ff. Lower is better. In brackets, the present soundboard has heard the keys.

| Soundboard | Keys | Present plate | Smooth | Moved |
|---|---|---:|---:|---:|
| None | 13 fresh keys | 0.288 | **0.282** | 0.312 |
| None | 15 development keys | 0.298 | **0.296** | 0.321 |
| None | **All 28** | 0.293 | **0.290** | 0.317 |
| Present | 13 fresh keys | 0.301 | **0.297** | 0.325 |
| Present | 15 development keys | **(0.235)** | (0.246) | (0.274) |
| Present | **All 28** | **0.265** | 0.270 | 0.298 |

- **Key 55 gains from any other plate.** Its distance falls from 0.527 to 0.379 without a soundboard, and from 0.542 to 0.428 with the present one. The moved plate is almost as good.
  The gain is where we expected it, in how the fundamental fades.
- **The rest does not gain.** Without 55, the smooth plate is slightly worse in both comparisons. Without a soundboard it is better on 13 of 28 keys. 43 gains 0.10, but 53 and 58
  lose 0.06 each.
- **Another guess can be much worse.** Moving the resonances costs 0.02 to 0.03 in the mean. Most of that comes from 48, 50 and 65, where a resonance then sits on the fundamental.

## What this means

**A sharp resonance in the wrong place can spoil a key, but that explains only single keys.** It does for 55 here, and for 48 and 50 with the moved plate. The large distances of 43, 53,
57, 79 and 82 must have other reasons too. Without a soundboard they stay above 0.35 with all three plates.

**The present plate does not predict which notes fade fast.** Over the 28 keys, its drain of the fundamental and the recorded fade do not rise together (rank correlation −0.20).
On the 11 keys from 43 to 60 they even run against each other (−0.74). The smooth plate does no better (0.01 and −0.24).

**Corrected on 2 January 2027.** This page first said that all three plates may drain the notes from 79 upwards too much, 20 to 71 dB per second against 8 to 28 in the recordings. That
comparison was misleading. The recorded fade is one line through the first second, but these notes [fall fast at first and then level off](recorded-limits.md#what-this-means).

## Next

Keep the present plate. [Each key got its own soundboard](own-board.md) next. Measured resonances of this piano could settle the plate. Another guess will not.

## Method and limits

- Smooth resonances are two spacings wide, about 35 Hz in all at half their power. Other widths were not tried.
- Strings and hammer started from fits with the present plate. Those favour it, and 400 rounds in each of 8 chains may not have removed all of that.
- The fits with the present plate repeat those of the [shared soundboards](shared-board.md). All 896 chains are identical.
- The recorded fade is a straight line through the first second. Notes that swell do not fit it well.
- All settings keep the limits of level and velocity. A fast and a complete solver agree on every best fit.
- The 168 fits without a soundboard and their scores took 84 minutes on up to 64 threads of a shared computer.
- No recording was opened that was closed before. One piano, one room and one pair of microphones.

## Reproduction

Verify both numerical archives from the repository root without audio.

```sh
cd internal/study/prediction
for study in smooth-plate bare-plate; do
  go run ../../../cmd/studies prediction "$study-report" "$study-study"
done
go test -count=1 -run '^(TestSmoothPlate|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, use the FIELD_RUN directory of the [shared soundboards](shared-board.md#reproduction) with its results in it. IOWA_DIR and
IOWA_CENTRAL hold the recordings. `REFIT_SHARD=i/n` gives one process every nth of 168 fits.

```sh
set -e
export FIELD_RUN IOWA_DIR IOWA_CENTRAL
go test -c -o "${FIELD_RUN:?}/plate.test" .
for test in SmoothPlate BarePlate; do
  REFIT_SHARD=0/1 "$FIELD_RUN/plate.test" -test.v -test.timeout=0 -test.run="^Test${test}Fit\$"
done
PLATE_VERIFY=1 "$FIELD_RUN/plate.test" -test.v -test.timeout=0 -test.run='^TestSmoothPlateVerify$'
BARE_VERIFY=1 "$FIELD_RUN/plate.test" -test.v -test.timeout=0 -test.run='^TestBarePlateVerify$'
for study in smooth-plate bare-plate; do
  go run ../../../cmd/studies prediction "$study-report" "$FIELD_RUN/$study" --export-from "$FIELD_RUN"
  diff -qr "$study-study" "$FIELD_RUN/$study"
done
```
