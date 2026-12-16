# How far can existing string loss controls go?

We rendered isolated, held notes at 48 kHz through the Go DWG engine.
Only the three strings' loss controls varied. Tuning, strike, coupling,
dispersion and all other settings stayed fixed.

## Why a slower common decay is risky

Yamaha C3, A4, velocity 80. The errors in the first two columns are mean
absolute differences in dB over 250 ms blocks. Each signal is referenced
to its first 200 ms RMS. Spectral distance is the mean framewise relative
L2 error of the magnitude spectrum below 12 kHz over the first two seconds
(4096-sample Hann windows, 50% overlap). Lower is better throughout.

| Selection | 1–2 s | 3.5–5 s | Spectral distance |
|---|---:|---:|---:|
| Current bank | 0.23 | 17.18 | 0.102 |
| Guarded search through all controls | 0.67 | 15.26 | 0.128 |
| Common offset −0.25/s, selected on velocities 32 and 127 at 2–3.5 s | 2.94 | 8.14 | 0.283 |
| Common offset −0.50/s, selected on velocity 80 at 3.5–5 s | 6.00 | 0.91 | 0.631 |

The last row deliberately uses the answer to select the offset. It shows
that matching the late level alone can cause a large error in the middle.
The first two spectral frames barely change (0.137 to 0.131), so a guard
covering only the attack would miss this failure. The common-offset sweep
uses steps of 0.05/s from −0.60 to +0.60/s and floors loss at 0.005/s.

## Guarded search

We fitted velocities 32 and 127 to minimize mean absolute level error in
2–3.5 s. Each training velocity had to stay within 0.30 dB of its initial
200 ms gain. Relative to the stock bank, spectral error could increase by
at most 0.010 over the first two frames and 0.025 over the first two seconds.
Level MAE in 1–2 s could increase by at most 0.50 dB. The search did not
use velocity 80 or times after 3.5 s. These are holdouts for this incremental
experiment only. The original banks were fitted to these recordings.

Each stage starts at the preceding result and takes six greedy steps.
Common varies overall loss by a shared offset or multiplier. Rates varies
each string's loss independently. Pole adds individual one-pole damping
controls. Shelf also enables each string's high-frequency damping shelf.
These tests measure local adjustability with a fixed strike. More search
steps accompany each new control, and failure to improve cannot establish
a hard limit on the engine.

MIDI 48, 58, 60, 65, 69, 70, 76, 80 and 81. Each key gets equal
weight, including transpositions. These correspond to seven C3 and eight
Kawai root keys. The columns give MAE in dB. Fit uses both training
velocities in 2–3.5 s. The remaining columns use velocity 80 only.

| Piano | Stage | Fit | 1–2 s | 2–3.5 s | 3.5–5 s | Guards exceeded at velocity 80 |
|---|---|---:|---:|---:|---:|---:|
| C3 | stock | 5.97 | 1.67 | 6.48 | 14.36 | 0 / 9 |
| C3 | common | 5.14 | 1.71 | 5.53 | 12.78 | 0 / 9 |
| C3 | rates | 5.04 | 1.78 | 5.40 | 12.71 | 3 / 9 |
| C3 | pole | 5.01 | 1.83 | 5.39 | 12.70 | 5 / 9 |
| C3 | shelf | 5.01 | 1.82 | 5.39 | 12.70 | 5 / 9 |
| Kawai | stock | 5.10 | 1.04 | 2.98 | 5.45 | 0 / 9 |
| Kawai | common | 4.01 | 1.25 | 3.24 | 5.39 | 1 / 9 |
| Kawai | rates | 3.93 | 1.29 | 3.22 | 5.34 | 1 / 9 |
| Kawai | pole | 3.88 | 1.31 | 3.16 | 5.29 | 1 / 9 |
| Kawai | shelf | 3.87 | 1.34 | 3.17 | 5.31 | 1 / 9 |

The common change captures most of the C3 improvement. On Kawai, the
training error falls substantially but the middle velocity worsens on
four keys at 3.5–5 s. On C4, A4 and E5 together the mean rises from
1.67 to 3.08 dB. Enforcing the guards only on training velocities misses
regressions on both instruments.

All measured velocity 80 strikes passed the survey's tonal gate at every
checkpoint from 2 through 4.9 s. The optimization used broadband RMS
with no tonal gate. As a sensitivity check, requiring every velocity to
pass all those checkpoints retains all nine C3 keys and four Kawai keys
(48, 58, 69, 70). On those four the Kawai velocity 80 mean at 3.5–5 s
falls from 3.26 to 2.73 dB. The small, uneven set limits generalization.

A useful outlier is Kawai F4 (65). The velocity 80 reference rises from
−29.52 dB at 2.75–3 s to −22.08 dB at 4–4.25 s, then falls to −30.59 dB
at 4.75–5 s. The recorded E4 root also rebounds from −30.10 dB at
2.75–3 s to −22.19 dB at 4.25–4.5 s. These are blocks 11, 16, 19 and
11, 17 respectively in `features(reference(folder, note))[2][1]`.
The rebound survives transposition. It is consistent with beating, though
these RMS readings do not establish its cause. Stock F4 misses by 25.98 dB
on average at 3.5–5 s. Even the final stage misses by 24.76 dB.
A fitting objective should distinguish the dip, recovery and subsequent
fall, and check each velocity separately.

## Reproduction

Run from the repository root with NumPy and the same extracted reference
folders used by the survey. Use an empty scratch directory outside the
repository for `$D`. The two Python commands write measurements to stdout.

```sh
S=scripts/steinway-physical/decay-study
bash scripts/steinway-physical/globalfit/build.sh "$D"
export OPENBLAS_NUM_THREADS=1 PYTHONDONTWRITEBYTECODE=1
python3 "$S/loss.py" "$D/render" "$YAMAHA" "$KAWAI" 60 69 76 48 58 65 70 80 81
python3 "$S/loss_grid.py" "$D/render" "$YAMAHA" "$KAWAI"
```
