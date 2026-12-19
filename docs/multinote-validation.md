# Multi-note validation

This study covers isolated Yamaha C5 notes. The later [triad study](chords.md) tests simultaneous strikes on three acoustic uprights.

We used [Salamander Grand Piano](https://sfzinstruments.github.io/pianos/salamander/)
by Alexander Holm (Yamaha C5, SFZ mapping by kinwie), licensed under
[CC BY 3.0](https://creativecommons.org/licenses/by/3.0/).
The [source snapshot](https://github.com/sfzinstruments/SalamanderGrandPiano/tree/3382bf9496bba2486f5ab0de55a264d1dfc38404)
pins the samples and velocity mappings. All 18 downloaded FLACs matched
the Git blob hashes. The local excerpts retain both channels at 48 kHz,
trimmed to the first 3.5 seconds and decoded as 24-bit PCM.
The repository contains no copies of these recordings.

Run the following in Bash from the repository root.

```bash
samples=$(mktemp -d)
rev=3382bf9496bba2486f5ab0de55a264d1dfc38404
base=https://raw.githubusercontent.com/sfzinstruments/SalamanderGrandPiano/$rev/Samples
for name in {C2,A2,C3,C4,C5,A5}v{13,14,15}; do
    curl -fsSL "$base/$name.flac" -o "$samples/$name.flac"
    ffmpeg -loglevel error -nostdin -i "$samples/$name.flac" -t 3.5 -c:a pcm_s24le "$samples/$name.wav"
done
```

The six MIDI notes are 36, 45, 48, 60, 72 and 81. Layers 13, 14 and 15
span MIDI velocities 97–104, 105–112 and 113–120. We used 100, 108 and
118 respectively. These are isolated held notes from a single instrument.
Velocity holdouts test dynamics on known pitches. They give no evidence
about releases, chords or transfer to a different piano. The original C4
gate continues to use `reference/c4.wav`.

See the [modal prior fit](../internal/study/c4/prior/README.md) and
[physical coupling calibration](optimization-workflow.md#calibrate-physical-coupling-across-notes)
for the training and validation splits.

## Room selection

We compared both fitted candidates and both existing room responses
using the same default body, dry/wet mix and string parameters. Each
number in a velocity column is the mean legacy-v1 distance across the
six pitches. The next two columns cover all 18 renders per room.
The last column is a separate check using the gate preset with only
`ir_wav_path` changed and the render controls from `assets/thresholds/c4.json`.

| Room under assets/ir | 100 | 108 | 118 | Worst distance | Mean spectral RMSE (dB) | Gate spectral RMSE (dB) |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| default_96k.wav | 0.55052 | 0.55108 | 0.55556 | 0.76758 | 20.10 | 28.25 |
| synth_96k.wav | 0.60703 | 0.60631 | 0.60528 | 0.78553 | 34.61 | 45.58 |
| fitted/c4-best.wav | 0.59525 | 0.59665 | 0.59560 | 0.73303 | 32.93 | 46.29 |
| fitted/c4-best-ir-coarse.wav | 0.54807 | 0.54466 | 0.54149 | 0.67232 | 31.62 | 40.45 |

Retain the synthetic body `body_48k.wav` with `default_96k.wav`.
The coarse room wins on aggregate distance at all three velocities,
but raises mean spectral error by 11.52 dB and breaches the 30.5152 dB
C4 fence. The legacy spectral term saturates at 30 dB, so comparing
only aggregate scores misses the size of that regression.

```bash
go build -tags asm -o "$samples/pianolab" ./cmd/pianolab
keys=(C2 A2 C3 C4 C5 A5)
notes=(36 45 48 60 72 81)
velocities=(100 108 118)
for ir in default_96k synth_96k fitted/c4-best fitted/c4-best-ir-coarse; do
    jq --arg room "$PWD/assets/ir/$ir.wav" --arg body "$PWD/assets/ir/body_48k.wav" \
        '.body_ir_wav_path=$body | .room_ir_wav_path=$room' assets/presets/default.json > "$samples/test.json"
    for layer in 13 14 15; do
        for i in "${!keys[@]}"; do
            "$samples/pianolab" diagnose piano-distance --reference "$samples/${keys[i]}v$layer.wav" \
                --preset "$samples/test.json" --note "${notes[i]}" --velocity "${velocities[layer-13]}" \
                --min-duration 3.5 --max-duration 3.5 --release-after 3.5 --json |
                jq -c --arg ir "$ir" '[$ir, .score, .spectral_rmse_db]'
        done
    done
done
```
