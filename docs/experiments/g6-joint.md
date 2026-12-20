# Steinway G6 · Joint wire tuning and hammer clearance

**The microphones consistently point to energy near 1575.5 Hz. The
physical model still misses the velocity dependence of the beat.**
When the microphones guided the search, every fit put a wire between
1575.47 and 1575.70 Hz. The synthesized output had higher spectral error
at all three withheld velocities than the simpler clearance fit, averaging
the two solvers. Keep the existing reference.

## What the piano predicted

Each fit uses two Iowa G6 strikes and predicts the third. The same
mechanical settings drive Modal and DWG at every velocity within a fit.
The physical output always passes the mean wire signal through the
shared soundboard. No microphone weights enter playback.

| Fit | Training spectral error | Held spectral error | Envelope RMSE | Mean absolute swell error | Mic residual after refitting weights |
|---|---:|---:|---:|---:|---:|
| Bounded tuning, simultaneous contact | 0.5823 | 0.6348 | 6.54 dB | 12.25 dB | 0.6570 |
| Fit clearances at bounded tuning | 0.5727 | **0.6270** | 6.25 dB | **8.25 dB** | 0.6570 |
| Joint fit, spectral score | **0.5603** | 0.6311 | **6.03 dB** | 9.19 dB | 0.5299 |
| Joint fit, spectral and microphone scores | 0.5868 | 0.6581 | 6.19 dB | 10.74 dB | **0.3166** |

Lower is better. Each velocity and solver gets equal weight. The last
column measures how closely a separate mix can reconstruct each
recording **after seeing it**. It is an optimistic diagnostic. The
microphone criterion cut this residual by 52% relative to clearances
alone while increasing physical spectral error by 5.0%. The loss came
from mono (0.6463 to 0.7114). Error against combined channel power
fell slightly (0.6076 to 0.6048).

| Withheld velocity | Recorded change | Clearances only | Joint, spectral | Joint, with mics | Low wire, spectral | Low wire, with mics |
|---|---:|---:|---:|---:|---:|---:|
| 32 (pp) | +16.26 dB | +2.47 dB | +0.52 dB | +2.14 dB | 1575.24 Hz | 1575.47 Hz |
| 80 (mf) | +5.17 dB | +2.60 dB | +2.18 dB | +11.02 dB | 1578.33 Hz | 1575.59 Hz |
| 127 (ff) | −4.75 dB | +3.64 dB | +4.07 dB | +7.50 dB | 1577.84 Hz | 1575.70 Hz |

The change is the fundamental level at 427 ms minus its level at
299 ms. The two solvers agree on the missed loud fade. With microphone
guidance, Modal rose 7.36 dB and DWG rose 7.63 dB. They differ more on
the soft strike. Relative to fitting clearances alone, Modal's pp
spectral error improved from 0.8186 to 0.7958 while DWG's rose from
0.8196 to 0.8979. Neither recovered the recorded swell.

The [single-wire sweep](g6-mechanics.md) found that simply lowering
one wire hurt the spectral fit. Moving all three and changing contact
together let the spectral search select a low wire near the suspected
component when trained on mf and ff. That choice disappeared when pp
was included in training. The microphone criterion made the frequency
estimate more consistent across folds. Each channel can assign its
own gain and phase to each wire for every strike, so it can also
compensate for errors in excitation and radiation. The measurements
cannot identify the physical origin of the component or prove that
the real piano has a string at that frequency.

## How the comparison works

1. Withhold one velocity across the keyboard before calibration. Use
   the existing stiffness estimate and seven-key treble board fit.
   Start G6 at the bounded unison fit. Freeze damping, hammer law,
   board and bridge within the fold. Bridge strength was 0, 4 and 0
   when withholding 32, 80 and 127 respectively.
2. Try all 37 hammer geometries at the bounded pitches. Each wire
   has 0, 30, 80 or 160 µm of clearance, with at least one zero.
   Repeat for valid low-wire offsets from −6 to −1 cents in unit
   steps, keeping the other pitches fixed. Also try coarse ordered
   triples with the best original clearances.
3. Allow all three offsets within ±6 cents of the training estimate,
   with at least 0.25 cents between neighbors. For each scoring rule,
   refine both the best start and the best with low offset ≤ −3.5
   cents. Alternate pitch steps down to 1/16 cent with exhaustive
   clearance searches. Both scoring rules choose from the same
   accumulated trials (560, 580 and 610 respectively). The pitch
   search is local and gives no guarantee of a global minimum.
4. The spectral score averages normalized frame errors against mono
   and combined channel power during the first second. The guided
   score gives this and the mean left/right projection residual equal
   weight. As in the [microphone comparison](g6-mechanics.md), fit
   constant complex gains on the wires' fundamental tracks in 40 ms
   windows every 5 ms. Only training recordings contribute to selection.
5. Freeze the mechanics and synthesize the withheld strike. Measure the
   envelope within ±45 Hz of the fundamental over 128–939 ms, removing
   a constant level offset and retaining the decay slope. The comparison
   tolerates gain differences between takes. Absolute loudness remains
   untested.

There are only three recordings of this key. The folds share training
data, and the frequency region and time interval came from earlier
inspection of those recordings. The two solvers are two calculations
of each strike. These numbers do not estimate performance across keys.

The [polarization and radiation study](g6-radiation.md) checks whether
the second direction of wire motion and a resonant bridge response can
explain the remaining difference.

## Reproduce

Follow the [Iowa preparation](../../internal/study/prediction/steinway.md).
Append the central cache directory after the AIFF directory if needed.

```sh
study=internal/study/prediction
work=$(mktemp -d)
go run ./$study -g6-joint -steinway "$IOWA_DIR" > "$work/joint.csv" 2> "$work/joint.log"
go run ./cmd/studies prediction g6-joint-summary "$work/joint.csv" "$work/joint.log"
go test ./$study/... -run 'TestJointG6|TestWireProjection'
```

The summary checks 72 rows, shared parameters, bounds, training scores
and agreement with the earlier bounded and pp clearance controls.
The tests also remove the withheld microphone tracks from each training
fold and check the two selection rules against a known synthetic case.

[Joint search](../../internal/study/prediction/physical/g6_joint.go) ·
[Microphone and envelope scores](../../internal/study/prediction/g6_profile.go) ·
[All measurements](../../internal/study/prediction/g6-joint.csv) ·
[Selected tunings and clearances](../../internal/study/prediction/g6-joint.log.txt) ·
[Verification and summary](../../internal/study/prediction/summary/fold.go)
