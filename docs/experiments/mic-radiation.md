# Steinway B · Two soundboard outputs for stereo microphones

**The second soundboard signal helped stereo prediction on familiar
keys. The benefit disappeared on keys withheld from the filters.**
Mono sustain worsened and soft G6 still faded. Keep the single-output
reference for now.

## What the two microphones can hear

In the [single-output study](mic-fir.md), both microphones received
filtered versions of the same signal. At a given frequency their ratio
was fixed by the filters. If the three strings moved against each other,
the average could lose motion before either microphone received it.

This experiment reads two signals from the same three string endpoints
at the bridge. Let `a`, `b` and `c` be the outgoing signals, before
the reflection update. The original drive is their mean. The second
drive measures how differently the outer strings move.

```text
mean drive         (a + b + c) / 3
differential drive (c − a) / √6
```

The two projections are orthogonal with equal squared weight. For
equally spaced wires, the second is proportional to the first spatial
moment of the endpoint signals. Its sign assumes that ascending fitted
pitch corresponds to position across the unison. The recordings do
not establish this order. A global reversal can be absorbed in the
filters. A different order on each key could impair transfer.

Both drives pass separately through the same calibrated soundboard
response. Each then has its own 10 ms path to each microphone. The
additional drive is a proxy for rocking at the bridge. There is no
measured torque, separate rotational impedance or change to the string
feedback. The observer adds no resonances. The extra path can still
change interference by weighting existing wire contributions differently.

## Matched comparison

- Repeat the [original protocol](mic-fir.md#two-tests-of-the-recording-filters)
  on the same seven Iowa treble keys, with one recording per dynamic.
  Reproduce the bounded calibration for each withheld velocity. Freeze
  the hammer, unison, bridge and board before estimating recording paths.
- Fit one filter matrix per fold across both physical solvers and all
  training strikes. The two-output arm uses four 480-tap filters in
  place of two. Initialize the mean paths to the same delayed impulse
  and the differential paths to zero. Apply the original lag-weighted
  penalty to deviations from those priors.
- Normalize the predicted mean to unit spectral norm and apply its
  gain to the differential drive. Both microphone channels retain one
  common recording gain. The regression keeps the relative phases of
  both board outputs and both microphones. It alternates ten common
  phase updates and regularized least-squares solves, including the
  cross-correlations between drives.
- Score the sum of the actual convolutions at each microphone with the
  [previous metrics](mic-fir.md#fitting-and-scoring). The training
  proxy uses a frequency-domain approximation. Compare methods within
  each metric. The extra paths double the coefficient count, so held
  predictions matter more than training error.
- Withhold pp, mf and ff in turn. In the stricter test the filter
  fit also excludes the target key at all velocities. Its mechanical
  calibration still uses that key at the two training dynamics. These
  are tests of filter transfer on an already calibrated piano.

## Results

Each row averages 42 predictions for 21 recordings. A win means lower
error than the single-output filter after averaging the two solvers
for that recording. The envelope column measures detrended fundamental
amplitude over time. All columns except wins are errors.

| Withheld from filters | Board outputs | Stereo | Stereo wins | Mono | Channel power | Envelope (dB) |
|---|---|---:|---:|---:|---:|---:|
| Velocity | Mean | 0.5056 | — | 0.5521 | 0.4713 | 4.306 |
| Velocity | Both | 0.4841 | 18/21 | 0.5761 | 0.4746 | 4.574 |
| Key and velocity | Mean | 0.6659 | — | 0.5523 | 0.4738 | 4.295 |
| Key and velocity | Both | 0.6687 | 11/21 | 0.5901 | 0.4791 | 4.419 |

With other dynamics of the key available, the extra drive reduced
stereo error by 4.25%. All three held velocities improved on average.
The stereo metric rewards relative microphone phase and balance, so
a gain there can coexist with worse cancellation in mono. Mono error
rose 4.35% and envelope error rose 6.24%.

When the target key was excluded, the training proxy still fell
5.30%. Held stereo error rose 0.43% overall, 0.41% for Modal and
0.45% for DWG. This small difference is sensitive to A♭6. Excluding
that one key from the average would give a 0.23% improvement.
The larger regressions were in mono (+6.85%), especially during
sustain (+9.33%). At ff alone mono error rose 14.35%. These results
give little evidence of a transferable benefit from this second drive.

### Does G6 recover?

Fundamental change from 299 to 427 ms, averaged in dB over both solvers.
The recording columns are measured directly. The remaining columns use
the stricter key and velocity split. Power combines the channels without
phase cancellation.

| G6 | Recorded mono | Mean mono | Both mono | Recorded power | Mean power | Both power |
|---|---:|---:|---:|---:|---:|---:|
| pp | +16.26 | −9.86 | −8.39 | +15.63 | −9.61 | −8.26 |
| mf | +5.17 | +2.95 | +3.95 | +3.30 | +3.04 | +2.65 |
| ff | −4.75 | +3.66 | +2.46 | −3.31 | +3.88 | +1.25 |

The second drive moved the pp mono prediction by +1.47 dB, leaving a
24.65 dB discrepancy. The dip still led into a fade in channel power.
When the filters could learn from the other G6 dynamics, pp power
changed from −9.45 to −4.30 dB. The same setup turned the mf mono
recovery from +2.94 into a −1.65 dB fade. One promising time interval
gives an incomplete picture of the decay.

## Decision and checks

Keep the single-output 10 ms filter as the experimental stereo
reference. The extra drive can help when the filter has heard the key,
but does not reliably transfer and leaves the soft swell unexplained.
This tests one possible bridge readout on a narrow panel. It cannot
rule out different spatial responses of a real soundboard. No joint
mechanical optimization, listening assets or production changes were
part of the experiment.

- [Bridge checks](../../internal/study/prediction/physical/bridge3_test.go)
  verify identical hammer force and mean output with the observer on
  or off in both solvers. Identical wires give zero differential drive.
- [Filter checks](../../internal/study/prediction/mic_radiation_test.go)
  compare the regression matrix with direct complex calculations, test
  recovery of a delayed differential source on independent excitation
  and verify that a silent second input leaves the fit unchanged.
- The generalized estimator reproduced all 420 previous single-input
  score rows byte for byte. The summary checks the full paired panel,
  the 84 single-input controls and the reference swells.

The [individual wire study](g6-wires.md) examines G6 before soundboard
processing and bounds the velocity dependence of any fixed narrowband
mix of its three wire signals.

## Reproduction

Use the Iowa directory and optional central cache from the
[previous study](mic-fir.md#reproduction).

```sh
work=$(mktemp -d)
study=internal/study/prediction
go run ./$study -mic-radiation -steinway "$IOWA_DIR" > "$work/rows.csv"
python3 -B "$study/mic_radiation_summary.py" "$work/rows.csv"
go test ./$study/... -run 'TestMic|TestBridgeMoment'
```

[Bridge observer](../../internal/study/prediction/physical/bridge3.go) ·
[Filter estimator](../../internal/study/prediction/mic_filter.go) ·
[Evaluation](../../internal/study/prediction/mic_fir.go) ·
[All 168 scores](../../internal/study/prediction/mic-radiation.csv) ·
[Summary](../../internal/study/prediction/mic_radiation_summary.py).
