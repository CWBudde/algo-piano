# Can independent excitation of the C6 wires recover the decay?

**20 December 2026 · Steinway B, MIDI 84.** The coupled system can
trace the recorded fundamental's level curve extremely closely when
we prescribe separate forces on the three wires. None of the three
fitted force histories passes both a passive hammer check and the
original attack-level check. Matching the phase of the recorded
vibration remains difficult even with very generous force limits.

**Decision.** Keep the existing comparison checkpoint. The soft
level curve is within reach of the linear system. Whether attainable
hammer forces can produce it remains open. This test used the target
recordings directly to measure what the system can represent. It
provides no new prediction score or instrument for playback.
The [passive hammer follow-up](c6-inverse.md) tests contact
feasibility and prediction separately.

[Level comparison](../../internal/study/prediction/c6-response-study/envelope.csv) ·
[Mechanical work](../../internal/study/prediction/c6-response-study/work.csv) ·
[Minimum complex errors](../../internal/study/prediction/c6-response-study/bounds.csv) ·
[Direct replay](../../internal/study/prediction/c6-response-study/checks.csv)

## How close can the level curve get?

Keep the [contact checkpoint](combined-calibration.md) calibrated on
the other two strikes for each split. Allow independent pushes on the
three hammer contacts, from first contact through the last nonzero
force of the original strike. Leave all strings, coupling, soundboard,
losses and radiation fixed. Use one simulated output per strike to
match the stereo power of the recording.

| Take | Contact window | Original RMS error | Best level fit | Error at 427 ms, original → fit | Change in attack level |
|---|---:|---:|---:|---:|---:|
| Soft | 2.71 ms | 6.25 dB | 0.11 dB | −13.04 → −0.16 dB | +25.42 dB |
| Medium | 2.00 ms | 1.46 dB | 0.28 dB | +0.94 → +0.33 dB | +10.66 dB |
| Loud | 1.10 ms | 1.21 dB | 0.35 dB | +0.77 → −0.43 dB | +2.33 dB |

RMS error covers 17 overlapping Hann windows centred from 256 to
939 ms. The [soft curve](../../internal/study/prediction/c6-response-study/curve.csv)
stays within 0.22 dB throughout. This rules out a dip simply moving
to another measured window. The [spacing study](c6-spacing.md) also
reported a 5.49 dB control error over all 22 windows including the
attack. Here the control uses only the same 17 later windows as the
[forecast study](c6-forecast.md).

The level comparison divides each waveform by its own broadband
RMS over the first 200 ms. The last column compares the simulated
attacks **before** normalization at equal total force impulse. No
assumption about the original gain of the Iowa takes is required.
The simulation's medium whole-note spectral error rises from 0.21111
to 1.99481 even though the fundamental's level fits closely. Soft
changes from 0.47183 to 0.29810 and loud from 0.26016 to 0.32823.
These are in-sample reconstructions of the target takes.

## Could a passive hammer produce these pushes?

The work delivered to the wires is the sum of force times midpoint
velocity times the sample period. Evaluate velocities from the
[complete coupled response](../../internal/study/prediction/coupling/kernel.go)
so each force also acts on motion induced by the other wires.

| Take | Original work | Fitted work | Maximum available at this impulse | Fit / maximum |
|---|---:|---:|---:|---:|
| Soft | 0.0040 mJ | 1.012 mJ | 1.248 mJ | 0.81 |
| Medium | 0.139 mJ | 35.75 mJ | 5.01 mJ | 7.14 |
| Loud | 22.63 mJ | 480.88 mJ | 28.15 mJ | 17.09 |

For hammer mass m, initial speed v and total wire impulse J, the
hammer can deliver at most `v J − J²/(2m)` to the contacts. Integrate
hammer speed against successive increments of impulse. The study's
gravity term opposes travel toward the wires and can only reduce
this upper bound for nonnegative forces. Felt dissipation and stored
energy also consume some of the available work. Passing this check
is necessary but insufficient for a passive strike.

### Would rescaling the forces fix the problem?

A multiplier s changes impulse to sJ and work to s²W in this linear
system. A hammer that retreats by the end of the contact window T
requires at least `s ≥ m(v − gT)/J`, even allowing gravity to slow
the hammer throughout. The work bound gives
`s ≤ vJ / (W + J²/(2m))`. The attack match uses
`s = 10^(−ΔdB/20)`, with radiation and launch unchanged.

| Take | Scale to restore attack | Minimum for reversal | Maximum from work |
|---|---:|---:|---:|
| Soft | 0.054 | 0.531 | 1.016 |
| Medium | 0.293 | 0.523 | 0.761 |
| Loud | 0.765 | 0.552 | 0.393 |

Soft and medium would have too little impulse to stop the hammer
if scaled to the original attack. For loud there is no overlap even
before imposing the attack match. These limits apply to these fitted
force shapes. They do not exclude other shapes, a different duration
of contact or a changed launch law.

## What if we also require the recorded phase?

Measure the complex fundamental over the later part of the recording
and minimize its squared error directly. Use the same windows as
the forecast study. The entries are the percentage of recorded
fundamental energy left in the residual, summed microphones first.
Lower is better.

| Take | Three components from recordings | Three from simulation | Full system, pushes | Full system, signed forces |
|---|---:|---:|---:|---:|
| Soft | 4.19% | 16.41% | 16.54% | 16.48% |
| Medium | 0.87% | 20.73% | 20.10% | 20.07% |
| Loud | 1.23% | 8.84% | 8.66% | 8.66% |

The first two columns are the earlier three-component projections
with free complex amplitudes. The last two use actual simulated
responses to forces on the three wires. The two descriptions have
different degrees of freedom. The similar residuals show that replacing
the simulated sound with three components accounted for little of the
gap on these takes. Doubling the signed force allowance still leaves
a lower bound of 16.41% on the soft residual. These percentages refer
to phase-sensitive signal energy in the fundamental band. They cannot
establish perceived quality or mechanical energy in joules.

The two microphones tell different stories. With independent pushes
the minimum residual energy for soft is 33.67% left and 7.75% right.
For medium it is 0.67% left and 44.77% right. A separate optimum for
each microphone is a generous diagnostic. A physical hammer must drive
both channels with the same forces. The asymmetry makes it difficult
to attribute the residual to string motion alone. Radiation, microphone
position, recording alignment and the room may all contribute.

The [whole-second phase-sensitive fits](../../internal/study/prediction/c6-response-study/levels.csv)
use the recording from the opening as well as the decay. On soft,
pushes improve the stereo error at 427 ms from −13.04 to −5.24 dB,
but leave a 7.43 dB deficit at 299 ms. The 17-window RMS is 4.90 dB.
These fits minimize complex error and use fixed gain. Their level
errors answer a different question from the direct level optimization.

## Implementation and verification

- The [study runner](../../internal/study/prediction/c6_response_test.go)
  uses all 24 connected development keys, all 104 body modes and the
  calibrated radiation and action paths. Only MIDI 84 receives an
  external force. Each response column applies one impulse at a
  single sample on one wire. The three windows give 390, 288 and
  159 force variables at 48 kHz. No force acts after those windows.
- Replay the hammer histories from the contact solver by convolution.
  Relative waveform differences from the direct integrations stay
  below 7.74 × 10⁻¹⁴. Direct energy residuals are below 3.31 × 10⁻¹⁵ J.
  Recomputed input work agrees with the direct sum within
  2.36 × 10⁻¹³ relative error. These energy checks apply to the
  original hammer. The prescribed forces bypass contact feedback.
- The [level search](../../internal/study/prediction/c6_response_level_test.go)
  minimizes RMS error in dB using squared real parameters for
  nonnegative forces. Rescale their sum to preserve the control's
  impulse. Precompute attack power and the complex Fourier bins of
  the fundamental for each delayed response. Use damped Gauss–Newton
  for up to 160 steps from the control and eleven deterministic random
  starts per split. Retain the best result including the unmodified
  control and verify every reported level by rendering the waveform.
  The level search has no global optimality guarantee.
- The [phase-sensitive solver](../../internal/study/prediction/c6_response_solve_test.go)
  uses 40 ms windows every 5 ms, with 189 centres from 40 to 980 ms
  for the whole fit and 153 from 220 to 980 ms for the tail fit.
  Fit the summed microphones and each channel independently. Scale
  each strike once by the original broadband attack RMS, sharing one
  reference gain for the two recorded channels. Keep the simulation's
  gain fixed to its original hammer attack for all force trials.
- Normalize each force sample by the sum of the control's force
  samples. Allow nonnegative weights summing to at most one. Solve
  for the nearest point in the convex hull of all columns and zero.
  The signed relaxation permits pushes and pulls with Euclidean norm
  at most one, a superset of every allowed push train. Solve it in
  singular coordinates by bisection on the norm constraint.
- Verify each minimum independently. For normalized residual direction
  u, response matrix A and target b, the error norm is at least
  `uᵀb − support(Aᵀu)`. The support for pushes is the largest positive
  entry or zero. For signed forces it is the Euclidean norm. Divide
  by the target norm for relative errors. Doubling the budget doubles
  only the support term. The [ledger](../../internal/study/prediction/c6-response-study/errors.csv)
  records the achieved errors and bounds. Each optimum agrees within
  10⁻⁸. The force fits use hindsight and never enter playback.

## Reproduction

From the repository root, verify the numerical archive without audio.

```sh
cd internal/study/prediction
python3 -B c6_response_report.py c6-response-study
python3 -B -m unittest test_c6_response_report test_c6_forecast_report
go test -count=1 -run '^Test(C6PortFit|C6EnvelopeGradient|FeltKernel)$' .
```

For a private rerun, use the same seven inputs and three original
Iowa recordings as the [forecast](c6-forecast.md#reproduction).
Export FIELD_RUN pointing to a fresh input directory and IOWA_DIR
pointing to the recordings. From the same source directory run

```sh
go test -count=1 -run '^TestC6Response$' -v .
python3 -B c6_response_report.py "${FIELD_RUN:?}/archive" --export-from "$FIELD_RUN"
```

The archive contains numerical observations only. No recording,
force history, impulse response or fitted bank is included.
