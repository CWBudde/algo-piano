# Steinway B · predicting decay and beating

[Experiment index](README.md) · [Upright control](meta-upright.md) · [Joint loss study](joint-loss.md)

## Grand versus upright

The [matched protocol](../../internal/study/prediction/steinway.md) uses
81 keys with three distinct recordings per key. Leave out pp, mf or ff
across the entire keyboard in turn, mapped to 32, 80 and 127. Only 80
tests interpolation. Meta contributes layers 1, 3 and 4. Neither dataset
measures hammer speed. The [Steinway](../../internal/study/prediction/steinway.csv)
and [Meta](../../internal/study/prediction/matched-meta.csv) fits use the
same exclusions, stiffness procedure and six-key board panel.

At nominal 80 the recorded E♭2 minus E2 brightness contrast was +5.76 dB
on the grand and −7.73 dB on the upright. The model predicted a positive
contrast on both. Local board feedback made little difference. Construction,
touch and recording geometry remain confounded.

## Why E6 swells again

The [treble diagnosis](../../internal/study/prediction/treble.md) compared
the recording channels, background floor and ten interventions on fitted
mechanics. For a soft strike, the first fundamental dip was 36 dB down in
mono and about 20 dB down in channel power. A dip and recovery remain
in both views. The simulated first dip arrived at 469 ms instead of 256 ms.
Removing detuning, bridge feedback or frequency-dependent loss hurt
sustain. [Trace summaries](../../internal/study/prediction/treble.csv)

Below, each pair gives mean **mono / channel-power sustain error**.
The second measure compares the mono prediction with RMS spectral magnitude
across the two recorded channels. Dip times are local minima within 45 Hz
of the fundamental through about 1.4 s, at 42.7 ms resolution. A minimum
can have causes other than beating. Count missing minima separately.

## E6 · original calibration panel

The six predictions per method use three recorded strikes and two solvers.
The same board fit also supports C4 and B♭4. Only E6 chose three wires
in every fold. Each row links to the method and numerical evidence.

| Experiment | E6 sustain | What changed |
|---|---:|---|
| [Combined reference](../../internal/study/prediction/combined.md) | 0.8354 / 0.4813 | First and second timing errors averaged 128 and 199 ms. |
| [Independent wire searches](../../internal/study/prediction/unison.md) | [0.4302 / 0.2710](../../internal/study/prediction/unison.csv) | Tuning won. Unequal hammer contact alone reached 0.6053 / 0.4558, reciprocal coupling alone 0.5025 / 0.3927. |
| [Equal spacing at matched pitch resolution](../../internal/study/prediction/symmetric.md) | [0.5262 / 0.3490](../../internal/study/prediction/symmetric.csv) | Equal spacing recovered 76% of the mono gain. Independent spacing won both measures on every E6 prediction. |
| [Tuning, contact, then coupling](../../internal/study/prediction/interaction.md) | [0.6696 / 0.3426](../../internal/study/prediction/interaction.csv) | Two gaps reached 160 µm when pp was withheld. Soft error more than doubled before the bridge adjustment. |
| [Tuning, then bridge with zero gaps](../../internal/study/prediction/tuned-bridge.md) | [0.3083 / 0.2370](../../internal/study/prediction/tuned-bridge.csv) | Soft mono error nearly halved. Second dip timing worsened from 100 to 156 ms. |
| [Wider bridge grid and alternating pitch updates](../../internal/study/prediction/bridge-range.md) | [0.2985 / 0.2634](../../internal/study/prediction/bridge-range.csv) | The grid alone reached 0.3354 / 0.2844. Both wider searches lost the second dip on pp and mf in both solvers. |
| [Joint refinement within the original limits](../../internal/study/prediction/beats.md) | [0.2910 / 0.2289](../../internal/study/prediction/beats.csv) | All six second dips survived. Timing errors fell to 14 and 100 ms. Soft spectra still worsened. |
| [Explicit timing and depth penalty](../../internal/study/prediction/beats.go) | 0.2918 / 0.2413 | First dip depth error improved from 3.90 to 2.67 dB relative to bounded refinement. Soft error rose further. |

## Six additional keys · transfer across registers

A separate board calibration used C5, E5, A♭5, C6, A♭6 and C7 with
three modeled strings each. These folds test a new dynamic on keys that
also supplied training strikes. The soft C6 pre-roll was too short for
noise-floor scoring. Its spectra and dip measurements are included.

| Search | Mono / channel power | Second dips found out of 26 |
|---|---:|---:|
| Original bridge refit | 0.4770 / 0.4474 | 22 |
| [Wide joint](../../internal/study/prediction/bridge-validation.csv) | 0.4450 / 0.4117 | 20 |
| [Bounded joint](../../internal/study/prediction/beats-validation.csv) | 0.4472 / 0.4154 | 22 |
| With explicit dip penalty | 0.4523 / 0.4220 | 22 |

**Keep bounded joint fitting as the reference.** Both solvers improved
on the original bridge refit at every dynamic on average. C5 and A♭5
supplied most of the gain. The slight spectral advantage of the wider
search came with more missing minima.

## Seven neighboring keys · sharing a bridge

The panel changes again to D♭6 through A♭6 excluding reserved D6.
All seven keys use three modeled wires. Compare E6 only within each
panel because recalibration changes its board response.

| Method | Mono / channel power | Finding |
|---|---:|---|
| [Independent bounded](../../internal/study/prediction/impedance.csv) | 0.5440 / 0.4714 | F6 chose strength 4 every time. Neighboring G♭6 chose 0–0.625. |
| [Smooth mass and damper response](../../internal/study/prediction/impedance.md) | 0.5570 / 0.4895 | Three gain anchors and one pole smoothed away the sharp difference. |
| [One spatial resonance](../../internal/study/prediction/resonance.md) | [0.5454 / 0.4810](../../internal/study/prediction/resonance.csv) | F6 improved beyond independent fitting, G♭6 did not. The best fit alternated between a node at G♭6 and a narrow resonance near F6. |

All three methods found each of the first two dips in 38/42 predictions.
The [next experiment](joint-loss.md) reopens string damping while fitting
the shared load to determine how much of the result depends on fitting order.

The [soft G6 diagnostic](soft-g6.md) traces the largest regression to a mistimed swell and quiet-frame weighting.
