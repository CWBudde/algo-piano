# Meta Upright · predicting an unheard strike

[Experiment index](README.md) · [Steinway comparison](steinway.md)

## Design

The [frozen pilot](../../internal/study/prediction/README.md) assigns
four recorded dynamics to MIDI 32, 56, 80 and 127. There is one recording
per cell. Each fold removes one velocity. MIDI 33, 39, 40, 60, 70 and 88
cover the bass transition, midrange and treble. MIDI 36, 59, 69 and 86
remain reserved. Later scale estimates use 84 non-reserved keys.

The source is 48 kHz mono with two seconds per strike. Match RMS once
over the first 200 ms. Compare first-second magnitudes below 12 kHz in
4096-sample Hann frames at a 2048-sample hop. The first two frames
measure attack. Sustain starts at the first frame beginning at or after
200 ms. A separate regression predicts level from the training velocities.
The [input hash and commands](../../internal/study/prediction/README.md#reproduce)
fix the preparation pipeline.

## Pilot · five approaches

| Method | Interior error | All strikes | Attack |
|---|---:|---:|---:|
| Fitted Modal | 0.0879 | 0.1195 | 0.1376 |
| Reduced fitted DWG | 0.6632 | 0.6702 | 0.4465 |
| Physical Modal | 0.4889 | 0.4931 | 0.6230 |
| Physical DWG | 0.4873 | 0.4927 | 0.6225 |
| Physical Modal plus six-band correction | 0.4556 | 0.4649 | 0.6106 |

Fitted Modal led on 23 of 24 strikes. The two mechanical solvers had
nearly identical mean errors. Both struggled at onset. Reducing the
fitted DWG search budget confounds any comparison with its playable bank.
Median level error was 1.64 dB inside the grid and 4.42 dB at the soft
edge. [All 120 predictions](../../internal/study/prediction/results.csv)

## Mechanical experiments

Unless marked otherwise, these numbers are mean first-second spectral
errors across both physical solvers. Rows can have different starting
points. The links give exact training budgets and settings.

| Question and method | Held-out evidence | Interpretation |
|---|---|---|
| [One to three wires, radiation and five contact settings](../../internal/study/prediction/followup.md) | [0.49287 → 0.44713](../../internal/study/prediction/stages.csv). Attack improved in 38/48 predictions. | Radiation helped most. Detuning alone worsened the envelope diagnostic on 23/24 changed predictions. |
| [Two-way feedback, shared board, substeps, hammer width and relaxation](../../internal/study/prediction/shared.md) | [0.44713 → 0.42852](../../internal/study/prediction/shared.csv). | Shared radiation helped overall. Faster hammer updates barely changed mean attack. |
| [Why did C4 regress?](../../internal/study/strikecheck/README.md) | At velocity 80 the final ten frames contributed 87% of the added DWG error. No stable frequency pair passed the screening across 24 strikes. | The pooled response emphasized the fundamental. Individual wire properties remained ambiguous. |
| [Frequency-dependent losses, causal radiation and unison search](../../internal/study/prediction/identification.md) | [0.42852 → 0.43395](../../internal/study/prediction/identification.csv). Median partial slope error fell from 5.76 to 4.63 dB/s. | Better decay estimates alone did not improve the spectrum. Multi-wire fits chose zero feedback. |
| [Alternate mechanics and radiation, then test adjacent-key priors](../../internal/study/prediction/joint.md) | [0.43395 → 0.40023 → 0.39530](../../internal/study/prediction/joint.csv). | Soft E6 dominated the last gain. Median partial decay error increased from 3.08 to 4.74 dB/s with priors. |
| [Decay objective and alternative board loss](../../internal/study/prediction/comparison.md) | [Slope error 4.55 → 3.46 dB/s](../../internal/study/prediction/comparison.csv) at 1.1% higher spectral error. | The alternate board's gain depended on soft E♭2. Retain the unregularized control. |
| [192 kHz contact, two relaxation times, fitted hammer mass and width](../../internal/study/prediction/excitation.md) | [Attack 0.57256 → 0.57186, 0.56590 or 0.56167](../../internal/study/prediction/excitation.csv). | The best attack setting raised overall error to 0.40851. |

## The E♭2–E2 transition

The [source and mechanism audit](../../internal/study/prediction/bass.md)
examined [84 stereo recordings](../../internal/study/prediction/bass_source.csv)
and [model traces](../../internal/study/prediction/bass_trace.csv). Channel
cancellation changes the mono target. Hammer stiffness had the strongest
tested model effect. The available recordings cannot distinguish an
action defect, scale break, capture geometry or a different playing touch.

| Experiment | Observation and decision |
|---|---|
| [Three independent fits](../../internal/study/prediction/independent.md) | [Channel-power fitting](../../internal/study/prediction/independent.csv) reduced that error from 0.42140 to 0.37875, while mono worsened to 0.42716. Compressed third-octave weighting reached 0.39161 mono. Bounded stiffness reached 0.39295 and halved the bass brightness error gap. |
| [Combine spectral weighting and stiffness bounds](../../internal/study/prediction/combined.md) | [0.38841 and 7.23 dB gap](../../internal/study/prediction/combined.csv). Most of the gain came at extreme velocities. Retain as the isolated-strike reference. |
| [Moderator felt in series with hammer felt](../../internal/study/prediction/moderator.md) | [0.40207](../../internal/study/prediction/moderator.csv). Medium E♭2 brightness error fell from +14.32 to +8.56 dB but E2 became too dark. |
| [Uniform and localized rib modes with feedback](../../internal/study/prediction/spatial.md) | [0.38732](../../internal/study/prediction/spatial.csv), a 0.28% gain. The bass gap stayed near 7.3 dB. The data do not establish rib geometry. |

The [matched grand and upright test](steinway.md) then asked whether
the same transition occurs on a different instrument.
