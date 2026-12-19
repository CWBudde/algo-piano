# Steinway G6 · Why the soft prediction deteriorated

The [joint damping study](joint-loss.md) found its largest regression on G6.
Two effects overlap. Both solvers miss the timing of a swell in the
fundamental. Lowering the fitted string loss makes the signal stronger
during recorded dips. The score magnifies this problem as the recorded
signal approaches the background level.

## The swell is present in both microphones

The first two minima in the soft fundamental occur around 128 and 299 ms
in both channels individually. Both solvers place them around 213 and
469 ms before and after refitting. Times use a 42.7 ms hop and 85.3 ms
windows. The second recorded dip leads into a strong recovery.

| Fundamental change from 299 to 427 ms | Mono | Combined channel power |
|---|---:|---:|
| Recorded pp | +16.26 dB | +15.63 dB |
| Recorded mf | +5.17 dB | +3.30 dB |
| Recorded ff | −4.75 dB | −3.31 dB |
| Shared resonance predicting pp | −12.88 dB | — |
| Joint fit predicting pp | −12.37 dB | — |

Model changes use the ratio of the two solvers' mean fundamental band
magnitudes. The model emits mono. Summing recorded channel powers removes
cancellation between microphones and preserves the soft swell. The 299 ms
frame is 17.1 dB above the pre-strike floor, rising to 31.2 dB at 427 ms.

The original pp file peaks at −39.6 dBFS over the first three seconds.
A Hann-windowed scan of the first second gives strong peaks near 1575.6
and 1578.7 Hz on the left and 1575.8 and 1580.0 Hz on the right. From
0.2 to 2 s both channels also show energy near 1577–1578 Hz. These are
consistent with beating near G6. Window and channel dependence make
assigning a peak to an individual wire unreliable. There is one take
per dynamic, too little to establish a defect or a repeatable dependence
on hammer speed.

## How much is scoring sensitivity?

The minimum soft sustain margin over the pre-strike spectral floor was
6.1 dB for G6, 8.5 dB for A♭6 and 16.6–22.3 dB for the other five keys.
For G6 it rose to 23.5 dB at mf and 40.7 dB at ff. The raw pp RMS at
750–950 ms was within 0.4 dB of the pre-strike RMS in each channel.
This broadband comparison includes rumble. The study's filtered spectral
floor is the relevant reference for the scores.

| Soft G6 sustain error | Shared resonance | Damping only | Joint |
|---|---:|---:|---:|
| Mean relative mono | 0.8854 | 1.1135 | 1.1098 |
| Channel power | 0.8060 | 1.0288 | 1.0248 |
| Mono with denominator floor 20 dB above background | 0.5354 | 0.6275 | 0.6269 |
| Pooled mono | 0.7594 | 0.7733 | 0.7761 |
| Unit-normalized spectral shape | 0.5557 | 0.5591 | 0.5592 |

The three frames centered at 768, 811 and 853 ms fall below a 10 dB
margin and account for 51.1% of the net mono regression. Removing them
still leaves +0.1332 mean error on 14 frames. At a 20 dB cutoff only
six frames survive and the change is −0.0044. That cutoff also discards
the 299 ms dip. Pooled error weights louder frames more heavily and
rises only 2.2% versus 25.3% for mean relative error. These are sensitivity
checks on the same predictions. No frames were removed from the original study.

## Physical interpretation and decision

Both refits lowered base loss from 1.139 to 0.275 per second while raising
the frequency-dependent slope. Mean level bias changed from −2.26 to
+0.71 dB with joint fitting. The average level improved while the timing
stayed wrong. The fixed-bridge control reproduces nearly the entire
regression. Changing the bridge again has little support here.

Keep the bounded reference and retain G6 in evaluation. The next question
is whether a shared set of wire frequencies and losses can explain the
different swells through hammer contact and relative wire excitation.
Test that hypothesis on training dynamics with the soft take withheld.
Report both pooled and frame-relative errors alongside dip timing.

The [hammer contact experiment](g6-contact.md) tested this hypothesis.

## Reproduce

Use the [joint-loss run](joint-loss.md#reproduction) and its original frame
and settings files. From the repository root run

```sh
python3 -B internal/study/prediction/g6.py "$IOWA_DIR" "$work/frames.csv" "$work/settings"
```

The [diagnostic](../../internal/study/prediction/g6.py) uses FFmpeg and
Python's standard library. It scans 1565–1595 Hz at 0.1 Hz spacing
(the windows limit frequency resolution), and verifies the frame deltas against the study summary.
[Scores](../../internal/study/prediction/joint-loss.csv) ·
[Parameters](../../internal/study/prediction/joint-loss.log.txt)
