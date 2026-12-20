# Steinway G6 · Bridge coupling and the missing 1575.5 Hz region

**The bridge transfers vibration, but forcing stronger coupling made the
soft recovery worse.** The original unison search never tried a low
wire as far down as 1575.5 Hz. Putting one there helped explain the
individual microphone signals when we allowed independent wire weights.
The physical model's own output deteriorated with that tuning.

## What stayed fixed

Use the [same pp holdout](g6-wires.md) as the two previous studies.
The calibration sees only mf and ff. Each sweep starts from both
simultaneous contact and the [fitted hammer gaps](g6-gap-wires.md).
The latter put the two lower wires 160 µm behind the highest.
Both solvers use the same parameters. Only one parameter changes at a
time. The two sweeps share the same controls. There is no joint refit.

Each score is a mean over Modal and DWG. Training also averages mf
and ff. The usual spectral score averages the relative frame errors
against mono and combined microphone power over the first second.
Envelope error is the RMS difference in the fundamental band across
20 frames from 128 to 939 ms after removing a constant dB offset.
It includes the decay slope. Swell is the change in that band between
299 and 427 ms. The pp recording rises 16.26 dB. All comparisons
tolerate a constant recording gain per take.

## 1. Does zero fitted bridge strength hide useful coupling?

Keep the existing 1200 Hz bridge corner, outer participation factors
of 0.5 and middle factor of 1. Force the [previously explored strengths](../../internal/study/prediction/physical/unison.go)
including the extended range, irrespective of the spectral score.
The response of the board after the bridge stays unchanged.

First apply a one-sample force only to the middle wire, with the hammer
absent and all wires initially at rest. Measure the square root of the
two receivers' summed squared endpoint signals divided by the middle
wire's summed squares over one second. This is a relative signal
amplitude. It does not measure mechanical energy in joules.

| Strength | Transfer, Modal | Transfer, DWG | Training score, gaps | pp score, gaps | pp envelope, gaps | pp swell, gaps |
|---:|---:|---:|---:|---:|---:|---:|
| 0 | 0% | 0% | 0.4938 | 0.8191 | 6.84 dB | +2.47 dB |
| 0.25 | 0.29% | 0.26% | 0.4977 | 0.8160 | 6.88 dB | +1.82 dB |
| 1 | 1.15% | 1.02% | 0.5122 | 0.8092 | 7.02 dB | +0.04 dB |
| 2 | 2.27% | 2.01% | 0.5325 | 0.8022 | 7.21 dB | −2.02 dB |
| 4 | 4.44% | 3.93% | 0.5669 | 0.7919 | 7.55 dB | −5.04 dB |
| 6 | 6.52% | 5.76% | 0.5983 | 0.7874 | 8.12 dB | −6.16 dB |
| 8 | 8.53% | 7.52% | 0.6310 | 0.7785 | 8.55 dB | −5.76 dB |
| 12 | 12.34% | 10.86% | 0.6892 | 0.7534 | 8.53 dB | −3.83 dB |

After this impulse check, normal hammer strikes gave nonzero bridge
corrections at every positive strength. The optimization has a clear
reason to choose zero. Every positive setting increased training
spectral error and training envelope error in both contact geometries.

There is a real tradeoff. With gaps, strength 12 reduced the held
pp spectral error by 8.0% while increasing pp envelope error by
24.7%. With simultaneous contact even the uncoupled model faded
by 9.72 dB. Every positive setting produced a deeper fade. A lower
overall spectral score can conceal a larger error in this particular
beat. The test only addresses the current bridge law with its other
parameters fixed. It cannot establish the transfer strength of the
real instrument.

## 2. Why did the fitter omit 1575.5 Hz?

### The unison search never reached it

The [initial estimate](../../internal/study/prediction/physical/fit.go)
combines normalized mono spectra from mf and ff and scores a whole set
of partials. It places the common fundamental at 1579.344 Hz.
A wire at 1575.5 Hz would require an offset of −4.219 cents.
The coarse unison search goes down to −2.6 cents. It then refines
around the winning pitches. Logging all candidate low-wire frequencies
in the tuning, bridge and bounded refinement stages gave a minimum
of 1576.974 Hz and a selected frequency of 1577.202 Hz. This is the
observed search path for this calibration.

### The spectral score also disfavors a direct retune

With zero bridge strength, move only the lowest wire from 1574.5 to
1578.5 Hz in 0.125 Hz steps. Keep the other two at 1579.253 and
1580.439 Hz. The exact original tuning is a separate control. Verify
the output frequency by the mean phase advance of the complex low-wire
track. On the 1575.5 Hz trial the pp signal reached 1575.50 Hz in
Modal and 1575.46 Hz in DWG. The solver can generate the requested tone.

| Contact | Low wire | Training spectral error | pp spectral error | pp envelope | pp swell |
|---|---:|---:|---:|---:|---:|
| Simultaneous | 1577.202 Hz | 0.4959 | 0.8284 | 7.55 dB | −9.72 dB |
| Simultaneous | 1575.500 Hz | 0.6513 | 1.0197 | 9.75 dB | −5.97 dB |
| Staggered | 1577.202 Hz | 0.4938 | 0.8191 | 6.84 dB | +2.47 dB |
| Staggered | 1575.500 Hz | 0.6471 | 1.1792 | 9.56 dB | −17.58 dB |

The lowest training score on the grid occurred at 1577.125 Hz for
simultaneous contact and 1577.250 Hz with gaps. Neither beat its exact
control. At 1575.5 Hz with gaps, training error rose from 0.4964 to
0.7347 in mono and from 0.4912 to 0.5595 against channel power.
Cancellation in the mono recording alone cannot explain this result.

### What changes when the microphones can weight the wires separately?

Use the [40 ms complex fundamental tracks](shared-poles.md) at 5 ms
hops from 40 to 980 ms. For each strike, solver and microphone, project
the recording onto the three simulated pre-board wire tracks by complex
least squares. The residual norm divided by the recording norm is the
smallest relative RMS error possible with arbitrary constant complex
weights for that take. These weights see the entire recording. This is
a capacity check, with no transfer claim. It is separate from the
spectral score and the shared playback filters.

| Recording | Left, original → 1575.5 Hz | Right, original → 1575.5 Hz | Mono, original → 1575.5 Hz |
|---|---:|---:|---:|
| pp | 0.734 → 0.398 | 0.662 → 0.320 | 0.643 → 0.435 |
| mf | 0.667 → 0.442 | 0.496 → 0.424 | 0.416 → 0.521 |
| ff | 0.723 → 0.404 | 0.617 → 0.636 | 0.508 → 0.634 |

The table uses simultaneous contact. The two hammer settings give
the same residuals to the displayed precision. With uncoupled wires,
the fitted weights can absorb most differences in excitation after
the attack. Five of six individual microphone residuals improved.
On mf and ff, the average of left and right fell from 0.6255 to 0.4764
while mono rose from 0.4618 to 0.5773. Their respective grid minima
were at 1575.0 and 1578.25 Hz. The left microphone accounts for most
of the gain. This agrees with the [independent component inspection](g6-component.md)
that located short-lived energy in this region and substantial cancellation
between microphones.

The three simulated wires can describe more of each channel's fundamental
with a lower frequency available. The hammer, equal wire sum and common
board do not supply the amplitude and phase relationships needed to
turn that flexibility into a better prediction. These measurements do
not establish that a physical wire was tuned to precisely 1575.5 Hz.

## Decision and reproduction

Keep the existing physical reference. Do not force stronger coupling
or move a single wire to 1575.5 Hz on this evidence. The two diagnostics
concern one key with one recording per dynamic. The target region and
time interval were selected after inspecting these recordings.
No listening assets, production voices or public presets changed.

The [joint fitting experiment](g6-joint.md) lets all three pitches and
clearances change together and withholds each velocity in turn.

Use the [Iowa preparation](../../internal/study/prediction/steinway.md)
and append the central cache directory after the AIFF directory if needed.

```sh
study=internal/study/prediction
work=$(mktemp -d)
go run ./$study -g6-mechanics -steinway "$IOWA_DIR" > "$work/profile.csv" 2> "$work/transfer.log"
go run ./cmd/studies prediction g6-profile-summary "$work/profile.csv"
go test ./$study/... -run 'TestWire'
```

[Mechanical sweeps](../../internal/study/prediction/physical/g6_profile.go) ·
[Measurements](../../internal/study/prediction/g6_profile.go) ·
[All 492 rows](../../internal/study/prediction/g6-mechanics.csv) ·
[Transfer and search log](../../internal/study/prediction/g6-mechanics.log.txt) ·
[Verification and summary](../../internal/study/prediction/summary/wires.go).

The summary checks both training scores and each control's pre-board,
after-board and recorded changes against the previous studies. Synthetic
checks cover a disconnected receiver, an active bridge and complex
projections with known residuals.
