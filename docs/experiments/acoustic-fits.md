# Acoustic fits · from preset search to playable banks

[Experiment index](README.md) · [Physical prediction](meta-upright.md)

## 1. Which parameters should we fit?

| Investigation | Evidence and consequence |
|---|---|
| [Overnight C4 fit](../overnight-fit.md), [error attribution](../c4-attribution.md) and [bandwidth](../c4-bandwidth.md) | The single-note preset target remains open. The best feasible replay scored 0.4332 and 23.65 dB against targets below 0.25 and 10 dB. The bandwidth change regressed on all eight held-out takes. |
| [Optimizer audit](../optimizer-audit.md), [screening](../optimizer-screening.md), [600 evaluations](../optimizer-benchmark.md) and [2,400 evaluations](../optimizer-benchmark-2400.md) | Compare matched objectives, evaluation counts, seeds and time. A search that repeatedly renders a complete preset has a different cost from projecting measured partials and optimizing a few residual gains. [Workflow](../optimization-workflow.md) |
| [Parameter audit](../parameterization.md) and [DWG contrasts](../../scripts/steinway-physical/contrasts/README.md) | Some gain directions disappear under normalization. Removing redundant coordinates and fitting shared trends reduces the search without adding new sound sources. |
| [Hammer A/B](../hammer-ab.md), [contact](../contact-reference.md), [bridge](../bridge-reference.md) and [double decay](../double-decay-fit.md) | Test contact convergence, coupling and late decay separately. [Multi-note validation](../multinote-validation.md) checks transfer beyond C4. |

## 2. How much does a fitted engine need?

The [Steinway fit](../../scripts/steinway-physical/README.md) and its
[audit](../../scripts/steinway-physical/AUDIT.md) precede the
[96-pole comparison](../../scripts/steinway-physical/modal/README.md).
The [full-range study](../../scripts/steinway-physical/full-range/README.md)
documents the five acoustic instruments, measured roots, missing keys,
transposition, calibration and sources. Three timbre anchors do not
establish intermediate-velocity accuracy.

* **Modal and DWG capacity.** In the [capacity tests](../../scripts/steinway-physical/capacity/README.md),
  96 modes used 29% less thread CPU than 144 in a 12-note test. Keep 144
  for fidelity. Higher DWG excitation orders helped selectively. The
  [Kawai bass extension](../../scripts/kawai-dwg/README.md) uses 24 or 48.
* **Spectral, formerly Compact.** The [native study](../../compact/README.md)
  and [web comparison](../../web/README.md#spectral) cover harmonic
  oscillators, complex envelopes and diffuse residuals. Across 817 strikes,
  [variable noise budgets](../../scripts/compact/README.md) reduced five
  compressed web banks from 7.71 MB to 2.01 MB including binary encoding.
  Forcing 32 bands raised Yamaha C5 decay error to 3.83 dB. Select per
  strike. [Scores](../../scripts/compact/results.csv)
* **Runtime.** [Native benchmarks](../../BENCHMARKS.md) cover modal
  kernels, partial count, convolution, polyphony and coupling. Cached
  playback excludes strike synthesis. File size, decoded memory and
  audio-thread CPU are separate measurements.

## 3. What determines chord balance?

The [global keyboard fit](../../scripts/steinway-physical/globalfit/README.md)
keeps reliable local tuning and uses cross-key trends for gaps and levels.
The [chord study](../chords.md) and [PNC measurements](../../scripts/pnc-study/RESULTS.md)
test whether single notes still work together. In the [dynamics comparison](../../scripts/pnc-study/DYNAMICS.md),
calibration improved all 14 Disklavier and 10 U3AS chords in both solvers.
Schimmel worsened in aggregate. The level-only sum explained much of the
gain. See the [velocity hierarchy](../../scripts/pnc-study/hierarchy.md).

The [MX100A study](../../scripts/pnc-study/mx100a/README.md) had only six
measured pitches. [Splicing measured tuning](../../scripts/pnc-study/mx100a/scale.md)
raised the median local interval deviation from 1.02 to 12.35 cents.
[Continuous reconstruction](../../scripts/pnc-study/mx100a/continuous.md),
[longer decay](../../scripts/pnc-study/mx100a/long-decay.md) and
[resonance](../../scripts/pnc-study/mx100a/resonance.md) address the
audible transitions. Unknown note-off times confound damping estimates.
See the [investigation](../../scripts/pnc-study/mx100a/investigation.md)
and [playback checks](../../scripts/pnc-study/mx100a/playback.md).

**Balanced dynamics.** Matching each attack to a common RMS for timbre
fitting removes key balance. The [web calibration](../../web/README.md#dynamics)
uses stereo energy from 813 strikes, a local median, limited layer
deviations, 60% key individuality and 75% dynamic range. Inspect attack
levels before room, output gain and limiting. Quiet notes in a passage
also reflect its performed velocities. The normalized curve and a custom
75/60 setting do not reproduce the stereo correction and smoothing.

## 4. Why do sustained notes fade or beat incorrectly?

The [Yamaha C3 decay survey](../../scripts/steinway-physical/decay-study/README.md)
separated [loss](../../scripts/steinway-physical/decay-study/loss.md),
[excitation](../../scripts/steinway-physical/decay-study/excitation.md),
[coupling](../../scripts/steinway-physical/decay-study/coupling.md)
and [source beating](../../scripts/steinway-physical/decay-study/beat_source.md).
The [joint fit](../../scripts/steinway-physical/decay-study/results/README.md)
reduced test level error from 13.24 to 7.42 dB over 72 strikes. It
withheld time points on the same recordings. The [F4 and E5 follow-up](../../scripts/steinway-physical/decay-study/results/focus.md)
examined a second vibration direction. The Kawai control responded differently.

| Follow-up | Reports |
|---|---|
| Decay and second polarization | [Further fits](../../scripts/steinway-physical/decay-study/results/followup/README.md), [beats](../../scripts/steinway-physical/decay-study/results/beats/README.md), [adaptive](../../scripts/steinway-physical/decay-study/results/adaptive/README.md), [exact](../../scripts/steinway-physical/decay-study/results/exact/README.md) |
| Scale and playback | [Keyboard](../../scripts/steinway-physical/decay-study/results/keyboard/README.md), [batch](../../scripts/steinway-physical/decay-study/results/batch/README.md), [live](../../scripts/steinway-physical/decay-study/results/live/README.md) |
| Cost and implementation | [CPU](../../scripts/steinway-physical/decay-study/results/cpu/README.md), [profile](../../scripts/steinway-physical/decay-study/results/profile/README.md), [combined](../../scripts/steinway-physical/decay-study/results/combined-profile/README.md), [secondary SIMD](../../scripts/steinway-physical/decay-study/results/secondary/README.md), [injection](../../scripts/steinway-physical/decay-study/results/injection/README.md) |

The [live passive bridge](../../scripts/bridge-study/README.md) tested
energy exchange between open strings. Its [revision](../../scripts/bridge-study/revision.md)
added mobility between resonances. See the [DWG loss analysis](../../scripts/bridge-study/dwg-loss.md).
The later [Steinway prediction series](steinway.md) isolates strikes from rest.

## 5. Resonator Hybrid · attack, interpolation and late overtones

The private Steinway study compared 264 fitted layers under the same
five-second normalization. Mean spectrum errors were 40.54% DWG, 7.80%
Modal and 10.36% early Hybrid. First-100-ms errors were 43.38%, 6.55%
and 6.68%. These are historical reconstruction figures. The comparison
also exposed specific C4 differences that the averages hid.

1. Test a low-order DWG refit with layer-shared tuning and loss. For
   Hybrid, refit the first three harmonic neighborhoods with existing
   correction slots. Score late spectra, beating and envelope errors.
2. Preserve the first 200 ms and crossfade over 100 ms. Align groups
   of nearby frequencies before blending their amplitudes and phase
   increments. A single whole-note polarity flip can leave upper partials
   nearly inverted. See [interpolation and streaming CPU tests](../../internal/hybrid/README.md).
3. Inspect late harmonics at velocity 96. This is between measured layers.
   An interpolated target is only a proxy. The longer fit retained 181/264
   layer updates under the selection rules. On the measured layers,
   mean whole-note error fell from 9.94% to 9.03% and late-window error
   from 52.73% to 37.64% versus the preceding comparison. The listener
   accepted option 6 without a clear preference over 5.
4. Repeat the attack-preserving sustain design on Meta Upright and extend
   bank selection to the other acoustic fits. The [streaming integration](../../scripts/keyboard-web/README.md#streaming-steinway-b-and-meta-upright)
   describes the pairing. Check [actual playback behavior](../../internal/hybrid/README.md#optional-phase-coherent-sustain)
   separately from offline reconstruction.

**CPU comparison.** The private 48 kHz Ryzen 5 4600H test took the
median per recorded strike, then averaged across the 264 strikes.
The offline native Hybrid core used 2.55 ms per second of audio versus
5.65 ms for Modal. Including Hybrid transient generation and unpacking
raised that path to 8.62 ms. The Node worker measured 5.12 versus
8.36 ms with Hybrid excitation cached. In a separate live 16-note test
the cached mixer used about 6 ms per second while full native DWG and
Modal used 514 and 560 ms. The cached figure excludes synthesis and
shared effects. None of these numbers measures browser callback latency.

The private figures above come from the Steinway comparison and the
long-fit selection tables in the local keyboard study. The source audio,
private bank files and listening renders are excluded here.
