# Yamaha C3 DWG • F4 and E5 listening study

Open [the local player](../../../../../out/dwg-beats/listen.html) and switch during a held note, then try the Prelude. A uses the approved joint fit. B changes only MIDI 65 and 76. The two JSON files here require the experimental second polarization and damper overlay. Keep them separate from the shared bank.

## What improved

Mean absolute level error in dB across velocities 32, 80 and 127 at 2.4, 3.0, 4.0 and 4.9 seconds. Lower is closer to the recording.

| Key | A | Earlier second polarization | B |
|---|---:|---:|---:|
| F4 | 8.87 | 3.85 | 2.78 |
| E5 | 6.10 | 2.65 | 2.80 |

These centers were omitted from the late fit. The windows overlap and all measurements share the same recordings, so this is a diagnostic comparison. F4 also improves from 7.14 to 3.14 dB versus the earlier experiment after 8.5 seconds through 10 seconds. Only one E5 frame passed the reliability check there. F4's mean early spectral distance increased slightly from 0.119 in A to 0.131 in B.

The additional fit helps F4 most. On E5 the earlier second polarization already explains the overall level improvement. The mean error in 300 ms changes of the dominant partial falls only slightly from the earlier experiment to B, from 2.66 to 2.55 dB on F4 and 3.52 to 3.48 dB on E5.

## What remains audible to check

At medium velocity, F4's recorded second partial rises 10.47 dB from 3.0 to 3.9 seconds. In B it falls 3.34 dB. At 3.0 seconds the third partial should lead the second by 6.21 dB and instead trails by 13.44 dB. E5's recorded fundamental rises about 25 dB between 2.9 and 3.5 seconds. B rises just 0.47 dB. Deep minima approach the noise floor. These comparisons use the same times in each render and cannot separate displaced dips from shallower dips.

See [reference analysis](../../beat_source.md), [levels at reference events](events.csv) and [per-strike scores](metrics.csv). In the scores, attack and spectrum are normalized distances. Level, partial, mid, beat change and ratio errors are in dB. Missing or inapplicable measurements are marked nan.

## Method and playback

Starting from the [earlier study](../focus.md) with exchange 0.45/s and secondary loss scale 0.1, the solver adjusted three strings' tuning and losses plus complex excitation for partials 1–3 at each velocity. It targeted partial levels, their changes and F4's second-to-third ratio through 8.4 seconds. A second search also targeted phase curvature with a different starting spacing. Scoring both searches and the starting fit with the phase term and early sound constraints selected the first search on both keys.

Both sample rates (44.1 and 48 kHz) passed calibration and monotonicity at velocities 1–127, eleven-second holds at eight velocities and damper, pedal and retrigger tests. The 48 kHz mono pairs measure −22 LUFS each, with true peaks at or below −2 dBTP. In the Prelude the unscaled difference signal was 24.7 dB below A in RMS.

On a Ryzen 5 4600H, median times for a 128-frame stereo block with 16 sustained notes including both changed keys were 1.789 ms for A and 1.889 ms for B. Five runs of 600 blocks each reported zero allocations in the processing loop. The 48 kHz budget is 2.667 ms. This measures steady local native playback with two modified keys only.

## Replay

From the repository root with the focus study dependencies, FFmpeg and a fresh output directory, use the saved parameters as follows.

```sh
S=scripts/steinway-physical/decay-study
D=$(mktemp -d "$HOME/.cache/dwg-beats.XXXXXXXX")
export GOTMPDIR="$D" PYTHONDONTWRITEBYTECODE=1 OPENBLAS_NUM_THREADS=1 GOMAXPROCS=3
bash scripts/steinway-physical/globalfit/build.sh "$D"
PYTHONPATH="$S:${PYTHONPATH:-}" python3 -c 'from pathlib import Path; import sys, axis; axis.build(Path(sys.argv[1]),folder="0.45")' "$D"
cp "$S/results/beats"/yamaha-c3-*.json "$D/0.45/"
python3 "$S/beat_listen.py" notes "$D" "$D/listen"
python3 "$S/beat_play.py" "$D"
python3 "$S/beat_listen.py" passage "$D" "$D/listen"
```

To repeat the fitting, replace the copy step above with the following commands. YAMAHA points to the prepared src directory with its sibling raw recordings as in the focus study.

```sh
ln -s "$YAMAHA" "$D/yamaha-c3"
mkdir "$D/seed"
for k in 65 76; do
  python3 "$S/focus.py" "$D" "$k" 0.45
  mv "$D/0.45/yamaha-c3-$k.json" "$D/seed/"
  python3 "$S/beat_fit.py" "$D" "$k" 14
  python3 "$S/beat_fit.py" "$D" "$k" 11 phase
done
python3 "$S/beat_verify.py" "$D"
python3 "$S/beat_events.py" "$D" > "$D/events.csv"
```
