# Do loud notes start sharp?

**28 December 2026 · Steinway B, 18 keys from MIDI 43 to 101.** Strings [seem to act differently with loudness](own-strings.md). One known reason is
tension. A string that vibrates widely is longer and so tighter. Its pitch rises and falls back as the note
fades. The model leaves this out. We looked for it in the recordings, without fitting anything.

**Decision.** *The rule failed. Do not add this tension to the model.* Only 10 of 18 keys start sharp at ff, others start flat, and the
partials of a note do not move together. But the fundamental does act differently with loudness, far more than
in the model. This points to a different mixture of the three wires, not to tighter ones. Next we test whether
[uneven hammer contact](c6-handoff.md#proposed-next-experiment) explains it. Playback is unchanged.

[Verdict](../../internal/study/prediction/loud-pitch-study/verdict.csv) ·
[Result per key](../../internal/study/prediction/loud-pitch-study/result.csv) ·
[Partials](../../internal/study/prediction/loud-pitch-study/partials.csv) ·
[Every partial and microphone](../../internal/study/prediction/loud-pitch-study/pitch-partials.csv) ·
[Test](../../internal/study/prediction/loud_pitch_test.go)

## The test

We compare the fundamental of a loud strike with that of pp on the same key. The *glide* is how much sharper the loud one is during the first
0.2 seconds, less the same between half a second and one second. A constant difference in tuning cancels. Wires of fixed tension that
are struck in the same proportion beat alike at any loudness, so they show no glide.

The predicted glide uses the vibration energy of the [fits to three dynamics](three-dynamics.md), the measures of the
strings and the stiffness of steel. Nothing is fitted. The rule was fixed before the first measurement.

| Point | Value | Needed | Holds |
|---|---:|---:|---|
| Keys that start sharp at ff | 10 of 18 | at least 13 | **No** |
| Median glide at mf, in cents | 0.05 | between 0 and that at ff, 0.13 | Yes |
| Median glide at ff over the predicted one, 60 to 84 | 0.43 | 0.25 to 2 | Yes |

The last two points hold only because a few large values of both signs leave a small positive middle.

## Result

Glide at ff in cents. "Linear strings" is the glide of the model, which has wires of fixed tension.

| Key | Recording | Linear strings | Predicted from tension |
|---|---:|---:|---:|
| 60 | 1.6 | 0.0 | 5.9 |
| 62 | −1.5 | −0.1 | 4.0 |
| 64 | 1.8 | 0.0 | 5.2 |
| 67 | 0.7 | 0.0 | 2.8 |
| 70 | 1.8 | 0.0 | 1.3 |
| 73 | −1.2 | 0.0 | 0.4 |
| 76 | 1.2 | 0.0 | 0.3 |
| 81 | −0.1 | 0.0 | 1.5 |
| 84 | −0.4 | 0.0 | 0.0 |

- **Tension can only raise the pitch.** It cannot make D4 (62) and C♯5 (73) start flat.
- **The partials disagree.** On C4 (60) the fundamental starts 1.6 cents sharp and the second partial 2.2 cents flat. Tension would raise
  both alike. On all 18 keys the second partial goes the same way as the fundamental only 8 times. We measured this after the
  result was known.
- **Mf and ff mostly agree.** They share the direction on 14 of 18 keys. Part of this comes from the pp strike, which both are compared with.
- **The model has almost nothing of it.** Its three wires are struck in nearly the same proportion at every speed, so its glide stays
  below 0.1 cents. On most keys the recordings show well over ten times as much.
- **A small rise through tension remains possible.** Partials 2 to 4 start sharp at ff on 12 or 13 of 18 keys, with a median of 0.3 to 0.4 cents.
  The predicted 3 to 6 cents from 60 to 67 are not there.

## Method and limits

- The prediction is rather high. It ignores that the wire goes on behind the bridge, and the energy comes from the model, because the
  recordings have no absolute scale.
- Where wires nearly cancel each other, a small change of their levels turns the phase a lot. The glide then says that their mixture
  changed, not by how much.
- The two microphones agree on the direction of the fundamental on only 12 of 18 keys. Single values, above all on 53, are uncertain.
- The search for the glide finds a known one in artificial notes with two beating wires within 5%.
- Each key has one recording per dynamic. All come from one piano, room and pair of microphones. The
  [eight reserved keys](campaign.md#reserved-keys) remain untouched.

## Reproduction

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction loud-pitch-report loud-pitch-study
go test -count=1 -run '^(TestLoudPitch|TestDamagedMeasurements)$' . ./calreport
```

For a private rerun, use the FIELD_RUN directory of the [fits to three dynamics](three-dynamics.md#reproduction) with their
results in it, and the original recordings as for the [background](background.md#reproduction).

```sh
set -e
export FIELD_RUN IOWA_DIR IOWA_CENTRAL
go test -count=1 -timeout=0 -run '^TestLoudPitch(Measure|Partials)$' .
go run ../../../cmd/studies prediction loud-pitch-report "$FIELD_RUN/report" --export-from "$FIELD_RUN"
diff -qr loud-pitch-study "$FIELD_RUN/report"
```
