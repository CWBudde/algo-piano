# Yamaha C3 DWG decay across the keyboard

The approved bank remains in use. The [study parameters](parameters.json.gz) hold 42 isolated key fits with calibration and experimental exchange settings. Loading just the key without its coupling settings would produce a different sound. No listening test was run.

## Results

Out of 88 keys, 67 had sufficient tonal evidence in the 2–8 second window at all three velocities. Of those, 43 decayed too quickly, nine sustained too long, and 15 were close or mixed. The 21 highest keys (E6–C8) lacked enough reliable late frames for the same decision. Their early measurements are included.

The joint search selected a second polarization on 41 keys. D♯5 benefited from lowering ordinary string loss alone. F♯3 stayed unchanged because its best reduction in training error was only 0.45 dB. The nine longer-than-recorded notes were D1–F♯1, F2–G2 and G3. Adding sustain there would be counterproductive.

| Mean absolute error in dB | Approved | Study | Coverage |
|---|---:|---:|---|
| Level, 2–8 s | 11.66 | 4.17 | 42 changed keys |
| Level, 8–12 s | 30.55 | 6.86 | 35 with at least one usable frame |
| Difference between adjacent keys | 7.65 | 4.02 | 51 affected boundaries |
| Difference between neighboring velocity layers | 1.86 | 1.75 | 42 changed keys |
| Level, 0.2–1 s | 0.62 | 0.67 | 42 changed keys |

These averages give each eligible key or boundary equal weight. Late dB errors can be very large when the simulated note is nearly silent. They do not measure perceived loudness. A control allowing only the tested ordinary loss adjustments scored 10.48 dB at 2–8 s. The grid for that control is limited. The study does not establish that a second polarization is the only possible explanation.

All 42 changed notes and 125 of 126 recorded velocity layers improved on the interleaved evaluation frames. Loud A♯0 worsened by 0.06 dB. Of 51 affected key boundaries, 42 improved and nine worsened. The largest increases were F♯5–G5 (+3.15 dB), C♯4–D4 (+2.40) and D♯6–E6 (+1.92, only six frames). Velocity contrasts improved on 26 of 42 keys. C♯6 needs particular care because the early level error rose from 0.77 to 2.17 dB. C♯4, B4 and G5 retain substantial late error.

### The two original problem areas

Medium strike, 4–5 second RMS in dB relative to each strike's initial 100 ms.

| Key | Recording | Approved | Study |
|---|---:|---:|---:|
| E4 | −44.1 | −65.8 | −43.0 |
| F4 | −35.4 | −51.2 | −35.9 |
| F♯4 | −35.9 | −40.3 | −38.5 |
| D♯5 | −36.0 | −47.0 | −43.6 |
| E5 | −37.1 | −49.1 | −44.1 |
| F5 | −36.5 | −42.4 | −40.3 |

F4 retains the [prior experimental fit](../beats/README.md). Around E5, changing the exchange rate to 0.35/s with a primary loss adjustment of −0.35/s yields evaluation errors of 4.42 and 5.70 dB for the lower and upper boundaries. Using the earlier experimental E5 between the same new neighbors gives 5.36 and 6.14 dB. The isolated E5 error increases from 4.12 to 4.33 dB in that trade. Against the approved keyboard, the D♯5–E5 transition still worsens from 3.21 to 4.42 dB. Only six E5 frames qualify after eight seconds. Matching levels does not establish that the beating or timbre is correct.

## Evidence and limits

* [Keys](keys.csv) covers every MIDI key and its source root. The study uses Bengt Nilsson's [Headroom Piano](../../../full-range/README.md#headroom-piano-yamaha-c3) CLOSE layers 1, 3 and 5. Thirty recorded roots supply 88 keys via transposition. The uncropped inputs reproduce the original filtering, trim and mapping. Correlation with the first five prepared seconds exceeded 0.9999 in all 264 cases.
* [Velocity layers](velocities.csv) reports separate results at MIDI 32, 80 and 127. Blank measurements indicate insufficient evidence. The 4–5 s columns require complete tonal coverage. The early 0.2–1 s measure in keys.csv uses broadband RMS without the late gate.
* [Neighbor contrasts](neighbors.csv) use the error in the signed difference between two notes on mutually valid frames. Genuine recorded jumps, including changes in sample root, are preserved in the target.
* [Replay checks](checks.csv) cover 44.1 and 48 kHz. All 127 attack levels per changed key were monotonic with calibration error below 0.001 dB. Twelve-second holds at eight velocities per key and rate passed peak and late-energy checks. At velocities 79 and 81 the largest normalized level step from 80 was 0.56 dB in frames above −55 dB at 80. The interpolation column measures deviation from linear interpolation in dB at 56 and 103, with no independent reference for those velocities. A♯4 reaches 3.92 dB. The 42-key mean evaluation error at 44.1 kHz was 4.15 dB.
* These are dry single-note renders. Full-instrument interactions, pedal behavior and CPU cost with this many auxiliary axes remain unverified. Keep these study parameters separate from native and web playback.

## Method and reproduction

Normalize each render and recording to its first 100 ms. Evaluate nonoverlapping 200 ms frames up to 12 seconds or source end. Require harmonic power above local background by a factor of five per retained band, summed excess above −60 dB and above 15% of frame power. Screen on alternating frames from 2.1 to 7.7 s with at least three per velocity. A mean deficit exceeding 3 dB on at least two layers qualifies. The opposite sign identifies long notes.

The search tests ordinary scalar loss changes, exchange rates of 0.025–0.65/s with two secondary loss scales and two primary loss adjustments, plus the prior F4/E5 fits. It preserves the joint fit's per-layer quality constraints and caps worsening of training level error at 0.4 dB per layer. Dynamic programming minimizes layer-averaged error plus 0.15 times velocity contrast error and 0.25 times key contrast error. Changes must improve training error by 0.5 dB, with the same minimum advantage over simpler fits for a second polarization.

Evaluation uses alternating centers 2.3–7.9 s. These share recordings with training and the original quality checks use parts of the first five seconds. Prior F4/E5 work also used longer tails. Treat both windows as diagnostics on known recordings.

From the repository root with the [joint fit prerequisites](../README.md), set YAMAHA to the prepared src directory alongside raw containing all 90 CLOSE FLACs. Keep scratch builds off the project drive.

```sh
export S=scripts/steinway-physical/decay-study
export D=$(mktemp -d "$HOME/.cache/dwg-all.XXXXXXXX")
export GOTMPDIR="$D" PYTHONDONTWRITEBYTECODE=1 OPENBLAS_NUM_THREADS=1 GOMAXPROCS=3
ln -s "$YAMAHA" "$D/yamaha-c3"
bash scripts/steinway-physical/globalfit/build.sh "$D"
PYTHONPATH="$S:${PYTHONPATH:-}" python3 -c 'from pathlib import Path; import os,axis; axis.build(Path(os.environ["D"]),variable=True)'
for stage in survey sweep select verify report; do
  python3 "$S/${stage}88.py" || break
done
```

Results appear in the scratch report directory. The fitted data file is a gzip-compressed JSON object indexed by MIDI key, with the rate, secondary loss scale, primary shift and calibrated key. The shift label beats denotes the previous F4 fit.
