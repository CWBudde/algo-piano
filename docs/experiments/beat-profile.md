# Steinway B · Does fitting the beat predict another velocity?

The [G6 experiments](g6-axis.md) often reduced training error while
worsening the soft prediction. This study asks which part transfers
across strikes, the string and bridge settings or the hammer clearances.

## Split and controls

Use the [seven-key panel](joint-loss.md) of MIDI 85 and 87–92. Rotate
pp, mf and ff as the held-out dynamic across the entire keyboard, including
the stiffness prior and board calibration. This gives 21 held-out recordings.
The two solvers predict each recording from the same parameters. Their
scores are paired, and the folds reuse training data. The test addresses
an unseen strike of a known key. These recordings have informed previous
experiments.

[Cheng, Dixon and Mauch](https://webspace.eecs.qmul.ac.uk/s.e.dixon/pub/2015/ChengDixonMauch-ICASSP2015-Decay.pdf)
studied individual piano partials in the RWC collection. They found
similar decay rates across dynamics with greater uncertainty in the
treble. This motivates testing shared mechanics while leaving excitation
free to respond to strike speed. Their results do not establish that
beat depth or timing should stay fixed.

## Objective

The [earlier penalty](steinway.md) matched the first two dips. The
[new penalty](../../internal/study/prediction/beat_profile.go) measures
the dominant oscillation in fundamental amplitude. Use 20 overlapping
4096-sample frames centred from 128 to 939 ms. Within ±45 Hz of the
fitted fundamental, convert band amplitude to dB and subtract the
least-squares line. This removes constant gain and steady exponential
decay. Project onto sinusoids from 1.25 through 9 Hz in 0.25 Hz steps.
Take the strongest projection's frequency, amplitude in dB and phase at
the window centre. The grid spacing is finer than the resolving power
of this short window. Multiple beat components can change which peak wins.

Add up to 0.05 each for a 2 Hz rate error, 6 dB modulation amplitude
error and 180° wrapped phase error, with linear interpolation and a cap
per term. Scale rate and phase penalties by the weaker amplitude divided
by 3 dB, capped at one. Phase measures timing within a cycle. Independently
check the actual dip times and the 299–427 ms change on G6. Keep the
first-second mono and channel-power spectral objective, with each strike
normalized to its own first 200 ms RMS.

## Separating the fitting steps

1. Start both searches from the same spectrally calibrated three-wire
   model. Freeze the hammer, board and damping. Refine wire pitches,
   bridge strength and participation with equal search budgets. Use
   spectra alone (`bounded`) or add the beat penalty (`beats`).
2. Freeze each set of mechanical parameters. Either keep simultaneous
   contact (no suffix), or search the same 37 relative gap geometries
   using spectra alone (`_spectral`) or the combined objective
   (`_profile`). Every fit uses one hammer geometry across dynamics.
   The nominal strike speed drives the nonlinear contact simulation.
3. [Evaluate](../../internal/study/prediction/physical/beat_profile.go)
   all six combinations on the withheld strike. The separation applies
   to these refinement steps. The shared starting calibration already
   estimates both string and hammer properties.

## Held-out results

Lower is better. Sustain covers frames 5–21 with equal frame weights.
The last column counts geometries with at least one 160 µm gap among
21 key and velocity combinations. Rate, amplitude and phase errors are
absolute differences. The beat penalty caps and weights those differences.

| Mechanics | Gap selection | Mono sustain | Channel power sustain | Rate (Hz) | Depth (dB) | Phase (°) | Beat penalty | At limit |
|---|---|---:|---:|---:|---:|---:|---:|---:|
| Spectra | None | 0.5440 | 0.4714 | 0.702 | 1.132 | 70.4 | 0.03935 | 0 |
| Spectra + beat | None | 0.5350 | 0.4701 | 0.583 | 1.198 | 69.6 | 0.03638 | 0 |
| Spectra | Spectra | 0.5376 | 0.4555 | 0.667 | 1.269 | 77.4 | 0.04223 | 10 |
| Spectra | Spectra + beat | 0.5345 | 0.4476 | 0.774 | 1.555 | 81.2 | 0.04707 | 10 |
| Spectra + beat | Spectra | 0.5367 | 0.4661 | 0.685 | 1.245 | 80.1 | 0.04314 | 13 |
| Spectra + beat | Spectra + beat | 0.5198 | 0.4501 | 0.631 | 1.426 | 72.6 | 0.04111 | 11 |

**Mechanics only.** Adding the beat term reduced mean beat-rate error
17.0% and mean beat penalty 7.6%. The latter improved on six of seven
keys averaged over velocities and solvers. Depth error rose 5.8%.
Omitting G6 from the averages leaves a smaller penalty improvement
(0.03631 to 0.03505). Mono sustain improved 1.7% across all keys while
channel-power sustain changed by only 0.3%.

**With contact fitting.** Using the beat term in both steps reduced
training beat penalty from 0.03668 to 0.02835 relative to the original
reference, yet raised held-out beat penalty from 0.03935 to 0.04111.
Mono and channel-power sustain errors fell 4.5% each. Omitting MIDI 92
from the averages reduces those improvements to 2.4% and 1.5%.
The best channel-power result used the beat term only for clearances,
which also produced the worst beat penalty.

| Held out | Reference mono sustain | Beat on mechanics | Beat on both | Reference beat penalty | Beat on mechanics | Beat on both |
|---|---:|---:|---:|---:|---:|---:|
| pp | 0.6358 | 0.6260 | 0.5767 | 0.04118 | 0.03549 | 0.04031 |
| mf | 0.4670 | 0.4629 | 0.4669 | 0.03172 | 0.02943 | 0.03858 |
| ff | 0.5293 | 0.5161 | 0.5158 | 0.04516 | 0.04423 | 0.04443 |

## Why the G6 recovery still fails

The recorded dominant rate was 1.75 Hz at all three velocities. The
depth estimates were 6.39, 6.24 and 3.22 dB. A single dominant component
cannot describe every local dip. Scoring both steps reduced the soft
beat penalty from about 0.103 to 0.025, but the dips occurred at 171
and 384 ms in both solvers against 128 and 299 ms recorded. From 299
to 427 ms, modal fell 3.58 dB and DWG fell 1.88 dB while the recording
rose 16.26 dB. The [spectral contact fit](g6-contact.md) still comes
closer on this particular interval.

## Decision and reproduction

Keep the bounded spectral reference. Of the alternatives, the beat term
during mechanical refinement alone merits further validation. It improves
the dominant rate across all three folds without fitting any gaps.
The [full envelope experiment](beat-envelope.md) tests whether matching
the entire time course improves dip timing with the hammer fixed.

All 4,725 recorded and bounded prediction frames matched the prior
seven-key run at saved precision. The summary checks that the gap search
preserved the selected offsets, bridge strength and participation.
From the repository root, append the central cache directory after the
AIFF directory if needed.

```sh
work=$(mktemp -d)
study=internal/study/prediction
go run ./$study -beat-profile -steinway "$IOWA_DIR" > "$work/frames.csv" 2> "$work/settings"
go run ./cmd/studies prediction treble-summary "$work/frames.csv" "$work/settings" > "$work/results.csv"
go run ./cmd/studies prediction beat-profile-summary "$work/results.csv" "$work/settings" > "$work/summary.csv"
```

[Per-velocity scores](../../internal/study/prediction/beat-profile-summary.csv) ·
[Individual predictions](../../internal/study/prediction/beat-profile.csv) ·
[Settings and beat measurements](../../internal/study/prediction/beat-profile.log.txt).
