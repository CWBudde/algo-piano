# Steinway B · Separating D7 transfer from struck-note attenuation

**Using a fixed reference recovered the loud C7 regression. Loud D7
still rings about 12 dB too quietly.** Across both solvers the new
objective reduced held whole-note error by 1.07% against the previous
joint calibration. The new fit still scores 0.81% worse than the
uniform pair. Keep that pair as the coupled reference and leave playback
unchanged.

## Held predictions

The [uniform pair](d7-pair.md) uses the same spatial projection for
both resonances. The [spatial fit](d7-spatial.md) changes their shapes.
The last two columns fit frequencies, effective masses and shapes
from that same starting point. Only the D7 level objective changes.
Lower whole-note spectral distance is better.

| Strikes | Uniform pair | Spatial | Previous joint | Fixed reference |
|---|---:|---:|---:|---:|
| Soft | 1.06139 | 1.09185 | 1.08749 | 1.08402 |
| Medium | 0.71788 | 0.71714 | 0.72106 | 0.71509 |
| Loud | 0.64504 | 0.64257 | 0.66182 | 0.64482 |
| Modal | 0.84454 | 0.85682 | 0.86342 | 0.85421 |
| DWG | 0.77166 | 0.77756 | 0.78349 | 0.77508 |
| All 42 predictions | 0.80810 | 0.81719 | 0.82346 | 0.81465 |

The fixed reference improved 27 of 42 predictions against the
previous joint fit. Loud C7 accounts for 63% of the net reduction.
Across medium and loud strikes alone, the new fit scores 0.67996,
very close to the spatial starting point at 0.67986.

## Why loud C7 got worse

The [previous regression](d7-spatial-joint.md#where-did-whole-note-accuracy-change)
is concentrated around C7's own main peak, particularly later in
the note. Both solvers show the same pattern. The source main peak
is 2109.9 Hz and the measured energy change between the two 400 ms
windows is −14.61 dB.

| Loud C7 | Spatial | Previous joint | Fixed reference |
|---|---:|---:|---:|
| Whole-note distance | 0.53712 | 0.64670 | 0.52953 |
| Main peak absolute pitch error, Hz | 6.70 | 6.85 | 6.00 |
| Main-band energy change, dB | −12.28 | −10.42 | −12.01 |
| C7 energy stored at 100 ms, % of hammer work | 45.00 | 50.90 | 46.52 |
| C7 energy stored at 400 ms, % | 6.07 | 8.82 | 7.04 |
| C7 energy stored at 800 ms, % | 0.75 | 1.12 | 1.00 |
| Bridge dissipation through 400 ms, % | 64.40 | 57.23 | 62.44 |

The previous joint fit dissipated less energy at the bridge and
left more in the struck strings. The main tone persisted too strongly.
The first five frames, centered at 43–213 ms, contributed −0.00103
to the change in distance. Frames centered at 469–939 ms contributed
+0.08816, about 80% of the net regression.

| Contribution to change in distance | Spatial → previous joint | Previous joint → fixed |
|---|---:|---:|
| Main band (2050–2170 Hz), level mismatch | +0.07604 | −0.07036 |
| Main band, remaining spectral mismatch | +0.03624 | −0.04943 |
| D7 region (2351–2400 Hz) | <0.000001 | <0.000001 |
| All bins combined | +0.10958 | −0.11717 |

Bins outside the main band partially offset the changes. The main
peak moved only 0.15 Hz further from the recording in the original
regression. The level term alone accounts for 69% of the net increase.
The remaining main-band term includes the interaction of level with
spectral shape. A single bridge parameter cannot be identified as the
cause from these comparisons.

## What happened to sympathetic transfer?

The new fit restores much of the main peak on loud neighboring
strikes. That increases the apparent shortfall in D7 relative to
the struck peak. The absolute change in simulated D7-band peak
against the same isolated reference is much smaller.

| Held loud neighbors | Uniform pair | Previous joint | Fixed reference |
|---|---:|---:|---:|
| D7 relative peak deficit, dB | 12.26 | 10.20 | 11.95 |
| Main peak change from isolation, dB | +0.28 | −0.99 | +0.57 |
| D7 peak relative to isolated main, dB | −46.54 | −45.74 | −45.94 |
| D7 band net work relative to hammer work, dB | −40.77 | −39.91 | −40.19 |
| D7 decay error, dB | 3.48 | 3.85 | 3.33 |

Against the previous joint fit, 1.56 dB of the 1.75 dB increase
in the deficit comes from a stronger main peak. The D7 peak fell
0.19 dB. In-band mechanical work fell 0.28 dB. The fixed reference
removes the direct reward for suppressing the struck peak while
leaving the problem of weak transfer open.

* Loud D♭7 illustrates the correction. Its main peak went from 5.85 dB
  below isolation to 0.18 dB below. D7's relative deficit grew from
  6.61 to 12.89 dB. Its peak against the fixed reference fell 0.61 dB.
* Medium E7 remains problematic. Its main peak is 14.86 dB below
  isolation and the relative D7 peak overshoots by 10.98 dB.
  The new objective still permits substantial changes to the main
  peak. Across medium neighbors, relative D7 level error rose
  from 4.10 to 4.23 dB.

## Selected parameters

Each mode lists frequency in Hz, effective mass in kg, slope and
curvature. Q remains at the [earlier settings](d7-spatial-joint.md#selected-parameters).
The costs below score all three stages with the fixed reference.

| Held | Mode 1 | Mode 2 | Spatial start | Previous joint | Fixed fit |
|---|---|---|---:|---:|---:|
| pp | 2425, 2.153, 0.125, 0 | 2987.5, 2.348, −0.3125, −0.25 | 0.99864 | 0.99503 | 0.99464 |
| mf | 2612.5, 0.640, 0, 0.0625 | 2925, 1.810, 0.125, 0.125 | 1.12798 | 1.11651 | 1.11034 |
| ff | 2200, 2.560, 0, 0.125 | 1850, 1.522, 0.25, 0.25 | 1.16627 | 1.16619 | 1.15300 |

## Verification

All 756 control rows matched the earlier measurements exactly.
Across 882 strikes, the maximum absolute total energy residual was
below 3.32 × 10⁻¹⁵ J and the common bridge residual below 1.52 × 10⁻¹⁵ J.
NumPy SVDs reproduced the Go complexity calculation within
1.55 × 10⁻¹⁴ over 32 training groups. The independent C7 frame analysis
reconstructed both Go spectral scores within 4.56 × 10⁻¹⁵.
No listening test was conducted.

## Calibration

The [previous joint calibration](d7-spatial-joint.md#did-d7-get-louder)
could move the D7-to-main ratio toward the recording by attenuating
the struck key. This test changes only the denominator in the
sympathetic level term.

Let B denote the predicted peak power near D7 (2351–2399 Hz) in the
first 400 ms and M the predicted main peak power. M₀ is the main peak
from the isolated string model for the same key, velocity, solver
and split, through the same board filter. R is the measured D7-to-main
ratio in dB from the stereo recording, with microphone powers summed
before finding each peak.

```text
previous error = 10 log₁₀(B/M) − R
peak change    = 10 log₁₀(M/M₀)
fixed error    = 10 log₁₀(B/M₀) − R
               = previous error + peak change
```

Holding B fixed while reducing M no longer helps the transfer term.
The recording supplies only a ratio within one take, so a common
recording gain cancels. Using M₀ assumes the isolated model gives a
useful reference. It can penalize a real change in the main peak
caused by coupling. B measures the total acoustic output near D7,
including any other sources in that band. Check the separate
[mechanical work measurements](d7-energy.md#method-and-verification)
before attributing any change to sympathetic string motion.

The objective retains the absolute level error weight of 0.012
times the ratio of all to eligible training strikes and the
independent 0.005 penalty per dB of absolute main peak change.
All other terms and the [joint search](d7-spatial-joint.md#calibration)
stay fixed. Both searches start at the earlier spatial fit. Only
training rows of the matching holdout supply mechanical parameters.
The previous joint fit serves as a replay control.

Withhold pp, mf and ff separately across the Iowa Steinway B keys
B6 through F7. The 42 held predictions cover 21 recordings in two
solvers. Each search scores the other two dynamics in both solvers.
The transfer term excludes direct D7 and soft neighboring strikes
near the recording floor. Only medium neighbors supply transfer
targets when loud strikes are withheld.

## Locating the C7 regression

Recompute the original score on loud C7 from the recording and
the simulation waveforms. Normalize the first 200 ms to unit RMS,
sharing a gain across the two microphones for the stereo comparison.
Use 22 overlapping Hann windows of 4096 samples, spaced 2048
samples apart at 48 kHz. Compare the first 1024 magnitude bins
against both the mono recording and the square root of the mean
microphone power. The whole-note score averages the two distances
over all frames.

For one reference frame r and magnitude error vectors a and b before
and after a change, the signed contribution of a set of bins S is

```text
Σᵢ∈S (bᵢ² − aᵢ²) / [max(1, ‖r‖) (‖a‖ + ‖b‖)]
```

Use zero if both errors vanish. Summing the disjoint regions gives
the exact distance change for that frame. Positive contributions
increase error. This localizes an error in the output, without
identifying a unique mechanical cause. The energy snapshots separately
measure storage in the struck C7 strings and local loads, plus
cumulative dissipation in the shared bridge modes.

To separate level from spectral shape within the main band, write
squared error as the squared difference of the two vector norms
plus twice their product times one minus their cosine similarity.
Apply the same distance denominator to the change in each term.
This split requires the original C7 recording to recover the
full reference norm.

## Reproduce

The first two commands summarize the tables using NumPy.
Add `--iowa "$IOWA_DIR"` to the second for the level and shape split. Repeating
the calibration requires the Iowa recordings, FFmpeg and about 1 GiB
of temporary space. Append the central directory to the prediction
command if the recordings are split across caches.

```sh
study=internal/study/prediction
python3 -B "$study/d7_level.py"
python3 -B "$study/d7_c7.py"
work=$(mktemp -d)
go build -o "$work/prediction" "./$study"
GOMAXPROCS=9 "$work/prediction" -d7-level "$study/d7-spatial-joint.csv" -steinway "$IOWA_DIR" > "$work/runs.jsonl" 2> "$work/log"
OPENBLAS_NUM_THREADS=1 python3 -B "$study/d7_level.py" --work "$work" --iowa "$IOWA_DIR"
OPENBLAS_NUM_THREADS=1 python3 -B "$study/d7_c7.py" --work "$work" --iowa "$IOWA_DIR"
go test -count=1 "./$study/..."
(cd "$study" && python3 -B -m unittest discover -p 'test_d7_*.py')
```

Stages 0–5 reproduce the previous study. Stage 6 uses the isolated
reference. All rows retain the historical RemoteLevel and JointCost
columns. Replace RemoteLevel with FixedLevelCost in the training
sum to recover the new objective. TrainingPeakDB and
TrainingRatioErrorDB use the search FFT grid. Held evaluation uses
the original finer grid. The C7 frame table compares stage 5 with 4
and stage 6 with 5.

[Objective](../../internal/study/prediction/physical/bridge_level.go) ·
[Tests](../../internal/study/prediction/physical/bridge_level_test.go) ·
[Analysis](../../internal/study/prediction/d7_level.py) ·
[C7 analysis](../../internal/study/prediction/d7_c7.py) ·
[Analysis tests](../../internal/study/prediction/test_d7_level.py) ·
[Measurements](../../internal/study/prediction/d7-level.csv) ·
[Receiver modes](../../internal/study/prediction/d7-level-modes.csv) ·
[C7 frames](../../internal/study/prediction/d7-level-c7.csv)
