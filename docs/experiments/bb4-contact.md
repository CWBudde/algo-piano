# Steinway B · Why loud B♭4 regressed

**The refit predicts a late swell that the recording lacks.** Detuning
two simulated wires creates a deep dip followed by a recovery. Weaker
string damping makes the recovery larger. Stronger bridge coupling
reduces the error. Both Modal and DWG show the same pattern.

This follows the [six-key recalibration](contact-refit.md). It uses the
same corrected solvers, Iowa B♭4 recording and final soundboard. The
held-out ff strike has nominal velocity 127. All comparisons below
average the two solvers unless indicated. Lower spectral error is better.

## When does the prediction fail?

Fundamental magnitude in dB relative to the first frame of each signal,
using bins within 45 Hz of 467.24 Hz. Times are frame centers. Model
magnitudes are averaged across the solvers before conversion to dB.

| Time | Recorded mono | Recorded microphone power | Frozen | Refit |
|---|---:|---:|---:|---:|
| 43 ms | 0 | 0 | 0 | 0 |
| 256 ms | −9.19 | −9.12 | −4.62 | −9.24 |
| 427 ms | −13.76 | −14.65 | −8.31 | −25.46 |
| 768 ms | −19.34 | −24.76 | −15.70 | −13.64 |
| 939 ms | −21.22 | −28.75 | −19.39 | −14.50 |

From 427 to 768 ms the simulated fundamental rises 11.82 dB. The
recording falls 5.58 dB in mono and 10.11 dB in microphone power.
The model sums the wires at the bridge, so changes in relative phase
can restore a previously cancelled component while energy dissipates.

| Frame centers | Frames | Frozen error | Refit error | Change from fundamental band |
|---|---:|---:|---:|---:|
| 43–640 ms | 15 | 0.63038 | 0.50588 | −0.13296 |
| 683–939 ms | 7 | 0.72822 | 1.41302 | +0.64699 |
| All | 22 | 0.66151 | 0.79451 | +0.11520 |

The fundamental band accounts for 86.6% of the net +0.13300 and
94.5% of the late increase. For each frame, solver and reference view,
subtract the two squared residual norms in that band and divide by
the sum of the two full residual norms. All residuals use the same
reference normalization as the [spectral score](hammer-feedback.md#reading-velocity).
This decomposition adds up exactly across disjoint bands. Relative
error can exceed one when the reference has faded.

## What changed mechanically?

Replaying the ff fold reproduced all twelve archived solver predictions
at the logged precision. The following four changes fully reproduced
the B♭4 difference. The final board, pitch, inharmonicity, loss slope,
strike position, hammer width, exponent, rate loss and memory stayed
fixed. The stiffness value is the coefficient of the model's nonlinear
contact law.

| Mask bit | Parameter | Frozen | Refit | Error with only this change reversed | Mean effect of applying the change |
|---|---|---:|---:|---:|---:|
| 1 | Unison | 1 effective wire | 2 at ±1.65 cents | 0.36554 | +0.20984 |
| 2 | Bridge strength | 1 | 2 | 1.09730 | −0.35027 |
| 4 | Base string loss (s⁻¹) | 1.10551 | 0.60551 | 0.54629 | +0.27333 |
| 8 | Hammer stiffness (×10⁹) | 1.67621 | 1.73336 | 0.79412 | +0.00010 |

The [diagnostic](../../internal/study/prediction/physical/bb4.go)
crosses all 16 combinations. Reversals start from the complete refit.
The last column averages each incremental effect across all 24 orders
of applying the changes. Interactions make the two columns differ.
Each solver gave the same direction in all eight matched comparisons
for detuning, bridge load and damping. Stiffness changed mean error
by less than 0.0005 in every pairing.

With the two wires tuned identically, splitting the effective string
mass and hammer force produced the same samples as one wire in all
16 [solver and parameter checks](../../internal/study/prediction/physical/bb4_test.go).
The fitted wire count is an effective description. This experiment
cannot establish the real instrument's wire count or tuning.

## Why did training choose this?

The [unison search](../../internal/study/prediction/physical/identify.go)
compares 36 combinations of count, detuning and bridge strength using
the two training strikes. The two-wire setting won narrowly on mono
error, 0.42555 versus 0.43086. At this stage the board low-pass was
3.2 kHz and stiffness was 4 × 10⁹. Later refinement moved the low-pass
to 16 kHz, bounded stiffness, adjusted damping and changed the objective.
It never revisited the discrete unison and bridge choice.

The final training objective averages mono and compressed third-octave
error. The evaluation metric averages mono and microphone-power error.
Both discrepancies are already visible on the two training recordings.

| Final board, settings from the two fits | Training mono | Training objective | Training evaluation metric | Held ff |
|---|---:|---:|---:|---:|
| Frozen | 0.43182 | 0.35964 | 0.59578 | 0.66151 |
| Refit | 0.43151 | 0.38261 | 0.69214 | 0.79451 |
| Refit with frozen unison | 0.44246 | 0.37229 | 0.38897 | 0.36554 |
| Frozen with stronger bridge | 0.49575 | 0.42260 | 0.37529 | 0.33697 |

The last row shows why a mono-only fit can reject a setting that
predicts microphone power well. These are diagnostic substitutions
after seeing the regression. Choosing a winner from the held column
would bias the test. The [six-key follow-up](contact-experiments.md) tests
joint refinement and stereo-aware fitting independently. No tuning or playback change was made here.

## Reproduce

The replay needs only the three B♭4 recordings. For a split cache,
append the central directory after the AIFF directory. It uses stored
parameters and verifies the four loud endpoint scores against the
[original frozen](../../internal/study/prediction/contact-frozen.log.txt)
and [refit](../../internal/study/prediction/contact-refit.log.txt) logs.

```sh
study=internal/study/prediction
work=$(mktemp -d)
go run ./$study -bb4-contact -steinway "$IOWA_DIR" > "$work/frames.csv"
go run ./cmd/studies prediction bb4-summary "$work/frames.csv"
go test ./$study/physical -run TestBB4MatchedWires -count=1
```

[Frame measurements](../../internal/study/prediction/bb4.go) ·
[Analysis](../../internal/study/prediction/summary/bb4.go) ·
[Recorded results](../../internal/study/prediction/bb4-contact.log.txt)
