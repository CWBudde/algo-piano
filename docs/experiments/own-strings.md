# Does loudness change the strings?

**28 December 2026 · Steinway B, nine keys from MIDI 60 to 84.** Strings of their own at ff brought the model
[closer to the recordings](three-dynamics.md). Either strings act differently when struck hard, or a second set of strings
simply describes more of any three recordings. As a control we gave mf its own strings instead.

**Decision.** *The rule for "loudness changes the strings" holds, but narrowly.* Own strings at mf gain 46% of what they gain at ff. The
limit was 50%. But pp stands out more than ff, so a tighter string at ff cannot be the whole
reason. We do not add second strings to the model. The next step looks for the
[change in pitch](c6-handoff.md#proposed-next-experiment) that a tighter string must show. Playback is unchanged.

[Verdict](../../internal/study/prediction/own-strings-study/verdict.csv) ·
[Result per key](../../internal/study/prediction/own-strings-study/result.csv) ·
[Independent fits](../../internal/study/prediction/own-strings-study/streams.csv) ·
[Parts of the distance](../../internal/study/prediction/own-strings-study/parts.csv) ·
[Own strings at pp](../../internal/study/prediction/own-strings-study/soft.csv) ·
[Change of the strings](../../internal/study/prediction/own-strings-study/agree.csv) ·
[Test](../../internal/study/prediction/own_strings_test.go)

## The test

All fits hear pp, mf and ff. One dynamic gets nine numbers of its own for its strings, the other two share theirs.

| Own strings at | Shared by | Role |
|---|---|---|
| ff | pp and mf | From the [previous study](three-dynamics.md) |
| mf | pp and ff | Control, decides |
| pp | mf and ff | Decides nothing |

If loudness changes the strings, pp and ff should differ the most. Then own strings at mf help little, because one set still has to
serve both. The gain is the drop of the mean distance over the three dynamics. The rule was fixed after
the result at ff was known and before the first fit of the control.

| Point | Value | Needed | Holds |
|---|---:|---:|---|
| Gain at mf, relative to ff | 46% | at most 50% | Yes, narrowly |
| Independent fits that gain less at mf | 3 of 3 | 3 | Yes |
| Keys that gain less at mf | 8 of 9 | at least 6 | Yes |

At 80% or more, only the freedom would have helped.

## Result

Gain over one set of strings. Higher is better.

| Key | Own at ff | Own at mf |
|---|---:|---:|
| 60 | 0.010 | 0.001 |
| 62 | 0.006 | 0.002 |
| 64 | 0.015 | 0.003 |
| 67 | 0.002 | 0.001 |
| 70 | 0.002 | 0.004 |
| 73 | 0.017 | 0.009 |
| 76 | 0.010 | 0.009 |
| 81 | 0.030 | 0.013 |
| 84 | 0.008 | 0.003 |
| Mean | 0.011 | 0.005 |

- **The three independent fits agree**. Their shares are 46%, 46% and 45%.
- **One key can tip the rule.** Without 64 the share would be 50.5%. Without any other key it stays below 50%.
- **Freedom explains part of the gain.** Even mf gets closer with its own strings, from 0.203 to 0.194.

Own strings at pp were fitted once per key and field. Compared with the other arms of the same run they gain the most:

| Own strings at | Mean gain | At pp | At mf | At ff |
|---|---:|---:|---:|---:|
| pp | 0.017 | 0.045 | −0.002 | 0.009 |
| mf | 0.005 | 0.003 | 0.007 | 0.006 |
| ff | 0.011 | 0.016 | −0.001 | 0.018 |

- **At pp the strings differ the most.** Nearly all of this lies in how the note itself swells and fades, which falls from 0.154
  to 0.114. The largest gains are on 81 and 84.
- **That does not fit tension alone.** A string gets tighter with the energy of its vibration. Then ff would stand out, and pp and
  mf would be close.
- **One possible reason at pp is an uneven touch.** A soft hammer may reach the three wires at slightly different times or not all of
  them equally. Differences between the recordings are possible as well. This study cannot tell them apart.
- **There is no common rule across the keys.** With own strings at ff the six fits of a key agree on 7 of 9 keys whether its wires move
  apart or together, but some keys go one way and others the other way.

## Method and limits

- Starts, random numbers and number of trials equal those of the fits with own strings at ff.
- The computer was free for a limited time. All 54 deciding fits finished. Of the 54 fits with own strings at pp, 37 did. They count only where
  all nine keys are complete in both fields, which holds for one of three runs. This was decided while the fits ran and before any was scored.
- All scores use strikes that were heard, so nothing here is a prediction.
- Each key has one recording per dynamic. All come from one piano, room and pair of microphones. The
  [eight reserved keys](campaign.md#reserved-keys) remain untouched.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction own-strings-report own-strings-study
go test -count=1 -run '^(TestOwnStrings|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, use the FIELD_RUN directory of the [fits to three dynamics](three-dynamics.md#reproduction) with their
results in it. `REFIT_SHARD=i/n` gives one process every nth fit. A complete rerun also finishes the fits at pp that are missing here, so
their tables will differ.

```sh
set -e
export FIELD_RUN
go test -c -o "${FIELD_RUN:?}/own.test" .
for name in Fit Verify Settings; do
  "$FIELD_RUN/own.test" -test.v -test.timeout=0 -test.run="^TestOwnStrings$name\$"
done
go run ../../../cmd/studies prediction own-strings-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
```
