# Can one key setting play soft, medium and loud?

**27 December 2026 · Steinway B, nine keys from MIDI 60 to 84.** Fits that hear pp and mf play ff much worse than fits that
have heard ff. The sound stays too dull. We asked whether two strikes leave strings and hammer open, or whether no setting of
the model plays all three dynamics.

**Decision.** *Two strikes are not enough. The model can play all three dynamics.* A fit to all three closes the whole gap at ff and is only
0.005 worse than fits to two of them. A hammer of its own at ff hardly helps. Strings of their own at ff help more and pass
their rule, but this may only be extra freedom. A [control](c6-handoff.md#proposed-next-experiment) is running. Playback is unchanged.

[Verdict](../../internal/study/prediction/three-dynamics-study/verdict.csv) ·
[Result per key](../../internal/study/prediction/three-dynamics-study/result.csv) ·
[Gaps](../../internal/study/prediction/three-dynamics-study/gaps.csv) ·
[Parts of the distance](../../internal/study/prediction/three-dynamics-study/parts.csv) ·
[Omitted strikes](../../internal/study/prediction/three-dynamics-study/prediction.csv) ·
[Independent fits](../../internal/study/prediction/three-dynamics-study/streams.csv) ·
[Test](../../internal/study/prediction/three_dynamics_test.go)

## The test

Each key is fitted five times with the same number of trials.

| Fit | Hears | Setting |
|---|---|---|
| Two strikes | pp and mf, or pp and ff | one |
| All | pp, mf and ff | one |
| Own hammer | pp, mf and ff | a second hammer at ff |
| Own strings | pp, mf and ff | second strings at ff |

The strike point, hammer mass, stretch of the partials and pitch came from a first calibration, which set them for each pair
of dynamics on its own. No later search had changed them. Here all fits search them and keep one value for all dynamics.

The rules were fixed before the first fit.

| Question | Point | Value | Needed | Holds |
|---|---|---:|---:|---|
| Do two strikes leave the model open? | Gap at ff closed by the fit to all | 99.6% | at least 70% | Yes |
| | Its cost against strikes that two-strike fits heard | 0.005 | at most 0.015 | Yes |
| Is the hammer law wrong? | Gain of an own hammer at ff | 0.002 | at least 0.0067 | No |
| Do the strings act differently at ff? | Gain of own strings at ff | 0.011 | at least 0.0067 | Yes |
| | The same in the worst of three independent fits | 0.011 | at least 0.0067 | Yes |
| | Keys that gain as much | 6 | at least 6 of 9 | Yes, narrowly |
| Did the early numbers hold the prediction back? | Gain on omitted strikes | −0.001 | at least 0.010 | No |

The gains are means over the three dynamics. Only the last question tests a prediction. All others use strikes that were heard.

## Result

Distance at ff. Lower is better. "Not heard" hears pp and mf, "heard" hears pp and ff.

| Key | Not heard | Heard | All | Own hammer | Own strings |
|---|---:|---:|---:|---:|---:|
| 60 | 0.369 | 0.270 | 0.276 | 0.273 | 0.256 |
| 62 | 0.227 | 0.171 | 0.183 | 0.179 | 0.174 |
| 64 | 0.403 | 0.265 | 0.286 | 0.276 | 0.270 |
| 67 | 0.198 | 0.179 | 0.182 | 0.178 | 0.174 |
| 70 | 0.275 | 0.270 | 0.266 | 0.266 | 0.264 |
| 73 | 0.249 | 0.201 | 0.218 | 0.216 | 0.177 |
| 76 | 0.202 | 0.131 | 0.139 | 0.137 | 0.122 |
| 81 | 0.395 | 0.220 | 0.242 | 0.243 | 0.202 |
| 84 | 0.264 | 0.267 | 0.184 | 0.181 | 0.170 |
| Mean | 0.287 | 0.219 | 0.220 | 0.216 | 0.201 |

- **The dull ff is no limit of the model.** Late sound above the note falls from 0.179 to 0.132 once a fit
  hears ff, and the fit still plays pp and mf. Settings that play all three exist. Two strikes do not find them.
- **The hammer law holds.** A hammer of its own at ff gains less than 0.007 on every key.
- **Own strings help elsewhere.** They hardly change the sound above the note at ff. Most of their gain lies in the swelling and fading of
  the note itself, which falls from 0.065 to 0.050 at ff and from 0.154 to 0.143 at pp.
- **Own strings also bring more freedom.** They add nine numbers per key. With them the fit is closer than the
  two-strike fits are to strikes that they heard. So this result alone does not show that strings act differently at ff.
- **The strike point and the other early numbers are not to blame.** Searching them changes the distance of omitted strikes from 0.267
  to 0.268. Single keys go either way.

C6 (84) stands out. There the two-strike fits did worse than the fit to all three even on strikes that they heard, so their search did not finish. Without this
key the gap closes by 86% at a cost of 0.006. Both limits still hold.

## Next

Give mf its own strings instead of ff, and pp in a second run. If loudness changes the strings, own strings at mf should help much less, because
pp and ff then still have to share one set. If only the freedom helps, they should help about as much. The
[handoff](c6-handoff.md#proposed-next-experiment) has the rule.

For playback, a setting should be fitted to all three dynamics of a key. The keys between them are still open.

## Method and limits

- Each fit starts from the stored fits of the [comparison from 60 to 84](middle-direction.md) that heard no more than itself, and
  from 1,000 random settings. Three stages follow, with 64, 16 and 8 parallel searches.
- The soundboard is unchanged. There are two, one fitted without ff and one without mf, and each fit runs with both. The gap therefore measures only
  what strings and hammer gain from hearing a strike.
- Both hammers of a key share the exponent of the felt.
- **One check was corrected after the fits.** The search uses a fast solver that stops once the hammer has left the string. The final
  scores come from the complete solver. In one of 810 strikes the string brushes the retreating hammer once more, with
  0.02 N after a peak of 49 N. The first scoring stopped there, because the two solutions differed by 0.007%. The check now
  accepts such a late touch if both solvers agree up to it. The distance changes by 0.0000001.
- 270 fits took sixteen and a half hours on a shared computer with 80 threads.
- Each key has one recording per dynamic. All come from one piano, room and pair of microphones. These keys have been studied
  repeatedly, so this is a development check. The [eight reserved keys](campaign.md#reserved-keys) remain untouched.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction three-dynamics-report three-dynamics-study
go test -count=1 -run '^(TestThreeDynamics|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, use the FIELD_RUN directory of the [string search](string-search.md#reproduction) with the results of the
[second direction below 88](middle-direction.md) in it. `REFIT_SHARD=i/n` gives one process every nth of 270 fits.

```sh
set -e
export FIELD_RUN
go test -c -o "${FIELD_RUN:?}/three.test" .
for name in Fit Verify; do
  "$FIELD_RUN/three.test" -test.v -test.timeout=0 -test.run="^TestThreeDynamics$name\$"
done
go run ../../../cmd/studies prediction three-dynamics-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr three-dynamics-study "$FIELD_RUN/report"
```
