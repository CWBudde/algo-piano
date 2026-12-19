# C4 hammer contact A/B

Run from the repository root with the fitted and default presets present.

```sh
go run -tags asm ./cmd/studies c4 hammer-ab --out out/hammer-ab
```

Compare `dry-fit-listen.wav` and `dry-unit-listen.wav` first, then the
`body` and `full` pairs. Each file is five seconds of interleaved stereo
IEEE float32 audio. Files without `-listen` preserve the production float
samples for measurement. `onset.json` reports raw window RMS, relative
levels, treble power fraction and the gain applied to each listening copy.

Each render starts from a fresh production engine with
`assets/presets/fitted-c4-mayfly.json`, MIDI 60, velocity 118 at 48 kHz.
The gate schedules note-off at the first 128-frame boundary at or after
3.5 s, sample 168064. The same schedule applies here. Only the contact
scale changes within each pair, from 1.5834619 to 1.0. Noise level
0.24765398, duration 5.35107 ms, color −6.2241144 and deterministic seed
are identical across all six renders.

The C4 gate preset specifies a legacy room and **no body IR**. For the
body experiment, the dry path uses unity identity with no room, the body
path adds `assets/ir/body_48k.wav` and its default preset mix (0.582608,
gain 1), and the full path adds the gate's `default_96k.wav` room with
wet mix 0.2328125 and gain 1.0912. Thus the full experiment includes a
body absent from the shipped C4 gate. The gate itself remains unchanged.

## Measurements

Time starts at NoteOn. The first two columns of measurements use stereo
RMS relative to the 100–500 ms sustain. The last two give the fraction
of power above 3 kHz in dB. Each interval is Hann-windowed before
padding to 1,024 samples, summing power across channels. The listening
copies match all six sustain RMS values to 0.08966416 with one gain per
render, retaining peak headroom (largest sample magnitude 0.90).

| Path and contact | 0–5 ms dB | 5–20 ms dB | Treble 0–5 ms dB | Treble 5–20 ms dB |
| --- | ---: | ---: | ---: | ---: |
| Dry fitted | −46.66 | −7.28 | −15.10 | −18.48 |
| Dry unit | −50.96 | −7.47 | −10.94 | −15.64 |
| Body fitted | −49.05 | −8.70 | −13.88 | −18.39 |
| Body unit | −52.64 | −8.70 | −10.22 | −15.59 |
| Full fitted | −52.24 | −10.63 | −16.43 | −22.98 |
| Full unit | −56.16 | −11.32 | −11.83 | −18.86 |

The shorter contact raises the dry treble fraction by 4.16 dB in the
first 5 ms, while that interval loses 4.30 dB relative to sustain. From
5 to 20 ms, dry level changes by only −0.19 dB and the treble fraction
rises 2.84 dB. Radiation preserves the direction of these effects.
Contact affects attack color before radiation. The measurements alone
cannot settle the listener's judgment of softness.

## Separate check with the original gate routing

This checks the existing 0–20 ms view using the unmodified preset and
a temporary copy with contact set to 1.0. It requires the local reference.
Use an absolute IR path in the temporary copy so the same room loads.

```sh
gate=assets/presets/fitted-c4-mayfly.json
unit=$(mktemp /tmp/hammer-unit.XXXXXX)
jq --arg root "$PWD/assets/presets/" '.ir_wav_path = ($root + .ir_wav_path) | .hammer_contact_time_scale = 1' "$gate" > "$unit"
for f in "$gate" "$unit"; do
  go run -tags asm ./cmd/pianolab diagnose spectral-compare --preset "$f" --note 60 --velocity 118 --sample-rate 48000 --release-after 3.5 | sed -n '1,19p'
done
```

The raw RMS gap to the recording was −16.7 dB fitted and −26.5 dB at
unit scale. Band RMSE fell from 11.0 to 8.7 dB at 3–6 kHz and from 7.9
to 6.6 dB at 6–12 kHz. At 12–20 kHz it rose from 6.8 to 11.3 dB.
This view uses two 512-point STFT frames after its own alignment (−9
and +14 samples respectively) and includes absolute level differences.
Use the separate gate attribution for additive error contributions.

## Listening check

The listener preferred the fitted contact scale (1.58) over 1.0 in the
sustain-matched comparison. Retain the fitted setting.

A mono preview of the sustain-matched dry, body and full pairs gave no
clear preference for the shorter contact. In separate 0–5 ms and 5–20 ms
excerpts the first interval was a brief click, too short to judge tone
confidently. The second had a clearer pitched onset. The comparison used
the same gain for both members of each interval. The 24 kHz preview
cannot establish differences above 12 kHz. Use the raw 48 kHz files for
spectral measurements. Keep the existing contact setting.
