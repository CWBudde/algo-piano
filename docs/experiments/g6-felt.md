# Steinway G6 · Hammer felt and wire clearance

Does modelling how felt loads and unloads remove the preference for large
gaps found in the [speed sweep](g6-speed.md)?

## Controlled test

Keep the [contact study](g6-contact.md) split. Fit mf and ff jointly
across both solvers and predict pp. Hold nominal speeds, hammer mass,
contact width, integration steps, tuning, damping, bridge and board fixed.
Use the same per-strike RMS normalization. The objective uses spectral
shape and its evolution within each strike, without relying on relative
recording levels between strikes.

Cross three existing terms independently, including combinations missing
from the original staged search.

| Term | Values | Effect |
|---|---|---|
| Elastic exponent | 2, 2.5, 3 | Changes curvature while matching elastic force at 0.5 mm compression |
| Rate loss | 0, 0.25, 0.5 | Increases force on compression and reduces it on release as a function of indentation speed |
| Memory mix | 0, 0.35 | Tracks indentation separately per wire with a 0.3 ms relaxation time |

The [force law](../../internal/study/prediction/physical/felt.go) and
[hammer integrator](../../internal/study/prediction/physical/hammer3.go)
are unchanged. A [cycle test](../../internal/study/prediction/physical/g6_test.go)
checks zero work over a prescribed elastic cycle and positive net work
into the felt with either loss mechanism active.

Each law sees the same 37 relative wire geometries, for 666 distinct
combinations. Compare simultaneous contact, the best geometry up to
80 µm and the best up to 160 µm. Select by training loss only.

## Results

All 18 laws selected two gaps of 160 µm on the full grid. Sixteen
selected the highest wire to touch first. The two exceptions used
exponent 2 with zero rate loss and struck the middle wire first.
The original calibration used exponent 3, rate loss 0.25, no memory,
a point contact and one integration step per sample.

| Allowed gap | Best exponent / rate loss / memory | Gaps in µm | Training loss | pp modal swell | pp DWG swell |
|---|---|---|---:|---:|---:|
| Zero | 3 / 0 / 0 | 0, 0, 0 | 0.495071 | −9.64 dB | −9.72 dB |
| Up to 80 µm | 2.5 / 0.25 / 0.35 | 80, 0, 0 | 0.493377 | −9.41 dB | −9.67 dB |
| Up to 160 µm | 2.5 / 0.5 / 0 | 160, 160, 0 | 0.491205 | −2.34 dB | −1.19 dB |

The recording rises **16.26 dB** between 299 and 427 ms. Allowing
160 µm improves the best training loss by 0.44% relative to 80 µm.
Compared with the original contact fit at 160 µm, the best training
loss improves by 0.52%, while held-out mean sustain error rises 14.7%.

## What changes the soft prediction?

Hold the gaps at 160, 160, 0 µm. The following comparisons use the same
soft take. Errors are averages across solvers, with lower values better.
Sustain weights frames equally. Channel power compares with the combined
spectral power of the two microphones.

| Exponent / rate loss / memory | Modal swell | DWG swell | Attack | Sustain | Channel power sustain |
|---|---:|---:|---:|---:|---:|
| 3 / 0.25 / 0 (previous fit) | +0.81 | +4.12 | 0.692 | 0.871 | 0.818 |
| 2.5 / 0.25 / 0 | +7.85 | +9.07 | 0.632 | 0.958 | 0.936 |
| 2.5 / 0.25 / 0.35 | +5.79 | +7.34 | 0.639 | 0.967 | 0.942 |
| 2.5 / 0.5 / 0 (training winner) | −2.34 | −1.19 | 0.665 | 0.999 | 0.964 |
| 2.5 / 0 / 0 | +5.10 | +6.57 | 0.694 | 0.760 | 0.722 |

Changing only the exponent to 2.5 shifts the first dip from 213 to
171 ms in both solvers, one analysis hop after the recorded 128 ms.
The second dip lands at 299 ms in modal and 341 ms in DWG against
299 ms recorded. Adding memory weakens the recovery in this comparison.
Doubling rate loss alone from 0.25 to 0.5 at exponent 2.5 reverses it.
Removing both losses improves the average errors but moves the second
dip to 725 and 683 ms. That timing error would be easy to overlook
when comparing only the aggregate scores.

## Decision and reproduction

Keep the bounded reference. The existing felt terms strongly influence
the predicted beating, yet none remove the preference for large gaps.
This test holds stiffness calibration fixed and covers one memory time
constant on one repeatedly examined strike. The results cannot identify
the real hammer geometry or rule out other forms of hysteresis.

The original settings reproduced all 315 recording and control frames
at saved precision. Run from the repository root, appending the central
cache directory after the AIFF directory if needed.

```sh
work=$(mktemp -d)
go run ./internal/study/prediction -g6-felt -steinway "$IOWA_DIR" > "$work/frames.csv" 2> "$work/settings"
python3 -B internal/study/prediction/treble_summary.py "$work/frames.csv" "$work/settings" > "$work/results.csv"
```

[Training scores and clearances](../../internal/study/prediction/g6-felt.log.txt) ·
[Held-out scores](../../internal/study/prediction/g6-felt.csv).
