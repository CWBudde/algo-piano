# Yamaha C3 DWG · F4 and E5 follow-up

**The [approved joint fit](README.md) remains the native and web default.** A second direction of string motion gives a longer tail on these two keys. It misses important changes in the sound as it decays. All alternate settings below ran in temporary overlays.

## Equal-budget comparison

[The experiment](../focus.py) starts each run from the approved coefficients. Each gets ten further iterations with the same three velocities, harmonic targets, early quality limits and training frames. The control spends those iterations on the existing three strings. The other runs add a second, initially silent polarization to each string with one tenth of the scalar loss, exchanging energy with the radiating direction. Only this exchange rate changes between those runs. See the [mixing rule](../coupling.md).

| Configuration | F4 test level | E5 test level | F4 test partials | E5 test partials | F4 after 5 s | E5 after 5 s |
|---|---:|---:|---:|---:|---:|---:|
| Approved | 8.87 | 6.10 | 13.69 | 5.62 | 38.65 | 11.02 |
| More fitting, no new axis | 6.85 | 3.91 | 11.61 | 3.87 | 32.00 | 5.76 |
| Exchange 0.20/s | 4.60 | 3.86 | 6.89 | 3.80 | 10.41 | 4.05 |
| Exchange 0.45/s | 3.85 | 2.65 | 5.38 | 2.84 | 7.72 | 4.98 |
| Exchange 0.90/s | 3.61 | 3.09 | 4.68 | 3.09 | 9.14 | 6.30 |

Values are absolute errors in dB at 48 kHz. Lower is better. The first four columns average the three strikes at 2.4, 3, 4 and 4.9 seconds. These frames were excluded from optimization, but we have inspected them repeatedly. The training score favored 0.90/s on both keys. The 0.45/s setting is a useful compromise based on these results, with no independent validation of that choice.

[The longer check](long.csv) uses the original Headroom CLOSE FLACs at layers 1, 3 and 5, high-pass filtered twice at 155 Hz. The source keys were F♯4 shifted down and E♭5 shifted up one semitone. Neither is an independent recording of the requested key. Correlation with the existing prepared WAVs exceeded 0.9999 for the first five seconds. The uncropped FLACs extend well beyond the analysis window. The final two columns average reliable 200 ms frames every 100 ms from 5.2 through 10 s. We required harmonic energy above local background, above −60 dB relative to the first 100 ms and above 15% of frame power. F4 retained 147 of 147 frames and E5 retained 87. Overlapping windows are correlated. The last columns measure extrapolation on known recordings. They should not be read as an estimate of perceived loudness differences.

## Why the notes need different treatment

[Band measurements](bands.csv) use Hann-windowed 200 ms spectra and five bins around each stretched partial. These examples use velocity 80.

* **F4** changes tone while it rings. At 3 s the third partial carries 66% of the recorded energy. At 4 s the second carries 90%. The approved model already puts 81% into the second at 3 s. The 0.45/s trial puts 82% there. At 5.3 s the approved model is 25.5 dB too quiet and the trial is 7.5 dB too quiet. The trial recovers energy but still gets the transition wrong. The current fitter adjusts only the first two orders of the strike directly. The next test should include the third and score the second-to-third power ratio over time.
* **E5** has a dip and revival largely in the fundamental. The reference falls from −35.6 dB at 4 s to −56.4 dB at 5.3 s and rises to −44.8 dB at 7.2 s. The 0.45/s trial is 11.2 dB too loud at the dip, then 3.8 dB too quiet at 7.2 s. The approved model is 18.8 dB too quiet by 7.2 s. The timing is consistent with beating. It does not identify a unique cause. The next test should fit relative unison phase and detuning against the timing and depth of the fundamental's minima and maxima.

## Release, velocity and cost

[Rate and velocity checks](focus.csv) include a dense 2.1–4.9 s comparison plus the shorter remaining portions of the prepared WAV files. The CSV's extra_db column covers those cropped tails only. For the 0.45/s trial, all adjacent velocity steps increased at both rates and peak magnitude remained below 0.28 in the 200 ms sweep. The experimental strike gains were left uncalibrated. They differ from the target curve by up to 0.104 dB and would need recalibration before use.

[The full-keyboard test](../focus_test.go.in) loads all 88 keys, changing only F4 and E5. The initial prototype left the secondary motion undamped at note-off. At 48 kHz, 300–500 ms after pedal release, F4 and E5 were still at −58.4 and −63.5 dB relative to initial RMS. Linking the damper to both directions brought them to −88.0 and −124.1 dB, close to the approved −87.1 and −130.1. The linked test passed pedal, repeated strike and release checks at 44.1 and 48 kHz. The overlay clears auxiliary state on reset and separates it from the saved retrigger tail. It allocates for that copy and is for measurement only.

With both notes held at 48 kHz, median processing time on the local Ryzen 5 4600H was 400 µs per 128 frames for the approved setup and 416 µs with both secondary axes linked. Five runs of 600 blocks each are a rough local estimate. This test excludes note-on cost and provides no bound for dense passages or WebAssembly.

## Replay

From the repository root, use the [joint fit prerequisites](README.md) and set YAMAHA to the absolute path of the prepared Headroom src directory. Its sibling raw directory should contain the original URL-encoded FLAC filenames for keys 66 and 75. Start with a new scratch directory.

```sh
export OPENBLAS_NUM_THREADS=1 PYTHONDONTWRITEBYTECODE=1 GOMAXPROCS=3
S=scripts/steinway-physical/decay-study
D=$(mktemp -d "$HOME/.cache/dwg-f4e5.XXXXXXXX")
export GOTMPDIR="$D" FOCUS_DIR="$D"
ln -s "$YAMAHA" "$D/yamaha-c3"
bash scripts/steinway-physical/globalfit/build.sh "$D"
python3 "$S/focus.py" "$D"
for r in 0 0.2 0.45 0.9; do
  for k in 65 76; do python3 "$S/focus.py" "$D" "$k" "$r"; done
done
python3 "$S/focus_score.py" "$D" > "$D/focus.csv"
python3 "$S/focus_long.py" "$D" > "$D/long.csv"
python3 "$S/focus_bands.py" "$D" > "$D/bands.csv"
python3 "$S/focus_pedal.py" "$D"
go test -tags asm -overlay="$D/pedal.json" ./piano -run '^$' -bench '^BenchmarkFocus$' -benchtime 600x -count 5
```

All overlay builds and trial parameters stay in the temporary directory. Remove it after reviewing the measurements.
