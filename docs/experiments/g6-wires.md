# Steinway G6 · What is already in the three strings?

**The frozen strings can produce a large swell at one velocity. They
cannot reproduce the change from a soft swell to a loud fade with a
fixed gain and phase per wire in the fundamental band.** The recording
changes by 21.01 dB between those two behaviours. The simulated signals
allow at most 0.67 dB of that contrast in either solver under this
assumption.

The [two-output study](mic-radiation.md) found little transferable
improvement from observing the outer strings separately. Here we give
the observer access to all three outgoing signals before reflection
and radiation. This is a diagnostic of the existing strings. No
recorded signal or fitted output weight enters the physical simulation.

## One set of mechanics for all three strikes

Withhold pp across the Iowa keyboard. Use the existing seven-key
[bounded calibration](g6-contact.md#controlled-comparison) from mf and
ff, including the board. Play nominal velocities 32, 80 and 127 through
that same configuration. The mf and ff measurements below are on
training strikes. They differ from predictions made when withholding
mf or ff and recalibrating. The pp controls reproduce the previous
recording and both previous solver swells.

The three nominal fundamentals are 1577.20, 1579.25 and 1580.44 Hz.
None is in the [1575.5 Hz region](g6-component.md) identified in
the microphones. The peaks in those recordings cannot be assigned
unambiguously to wires.

- At pp the last nonzero hammer force occurs at sample 66 in Modal and
  67 in DWG, within 1.4 ms at 48 kHz. Contact ends earlier at mf and ff.
- Fitted bridge strength is zero. The [observer](../../internal/study/prediction/physical/endpoints.go)
  also measured exactly zero peak bridge correction on every strike.
  Once the hammer leaves, there is no route for energy exchange among
  these simulated wires. The downstream board cannot feed energy back.
- The power measurements below sum squared fundamental-band magnitudes
  of the endpoints before combining their phases. They track output
  energy in this band, without claiming an absolute mechanical energy
  in joules.

## What happens between 299 and 427 ms?

Each entry is a within-strike change in dB. The pp recording rises
**16.26 dB** in mono and **15.63 dB** in combined microphone power.

| Solver | Low wire | Middle | High | Power sum | Wire mean | After board |
|---|---:|---:|---:|---:|---:|---:|
| Modal | −4.69 | −4.69 | −4.68 | −4.69 | −7.98 | −9.68 |
| DWG | −4.71 | −4.70 | −4.70 | −4.70 | −8.06 | −9.77 |

All three wires decay at almost the same rate. Increasing cancellation
costs the mean another 3.3 dB over this interval, and the board adds
about 1.7 dB of further decline. Both solvers put the first two dips
at 213 and 469 ms before and after the board. The recording dips at
128 and 299 ms.

At 299 ms the low and high Modal wires are at +140.52° and +126.94°
relative to the middle wire. At 427 ms they are at +46.00° and
−178.39°. The phases are moving substantially **within** the strike.
At the same frame **across** velocities, the largest difference of
either relative phase over 128–939 ms was 0.070° for Modal and 0.035°
for DWG. We measure phase by Hann projection at the common fitted
1579.34 Hz, taking the shortest angular difference.

## Could a different mix produce the recovery?

Use 4096-sample Hann frames every 2048 samples. In each frame keep
the positive-frequency FFT bins within 45 Hz of the fitted fundamental.
Allow one constant weight per wire, shared across those bins and time.
Signed real weights allow inversion. Complex weights also allow an
arbitrary phase shift per wire. This generous diagnostic permits deep
cancellation. It makes no claim that the real soundboard implements
those weights.

| Diagnostic | Recorded | Modal | DWG |
|---|---:|---:|---:|
| Largest pp rise with signed real gains | +16.26 | +14.04 | +13.96 |
| Largest pp rise with complex gains | +16.26 | +33.11 | +33.08 |
| Upper bound on pp rise minus mf rise | +11.09 | +0.523 | +0.541 |
| Upper bound on pp rise minus ff rise | +21.01 | +0.658 | +0.670 |

The first two rows compare the observed rise with the maximum achievable
for that interval alone. With complex gains the target is reachable by
continuity between the mean and the maximizing mix. The last two rows
compare observed contrasts with bounds for one mix shared across
velocities. A deep cancellation tailored to pp also affects mf and ff.

### How the bound works

Let A and B be the matrices of three complex wire spectra at 299 and
427 ms. Define R(A,B) as the maximum of
`20 log10(‖Bw‖ / ‖Aw‖)` over all nonzero weight vectors w.
Represent complex numbers by stacked real and imaginary parts. For a
thin singular value decomposition A = U S Vᵀ, substitute w = V S⁻¹ u.
The denominator becomes ‖u‖. R is 20 times the base-10 logarithm of
the largest singular value of B V S⁻¹. The calculation rejects rank
loss and checks that the maximizing weights attain the computed ratio.

For a fixed mix the difference between the pp and ff rises is

```text
20 log10(‖Bpp w‖ / ‖Bff w‖) + 20 log10(‖Aff w‖ / ‖App w‖)
≤ R(Bff, Bpp) + R(App, Aff).
```

Maximizing the two terms independently can make this upper bound
loose. The true maximum cannot be higher. A constant gain on either
take cancels. The same calculation applies to mf. These bounds cover
the stated narrowband weights and these particular simulated signals.
They do not cover general filters with memory, frequency-dependent
weights within the band, altered mechanics or different source signals.

## Full envelope check

Independently for each solver, search for constant complex weights
that minimize mean squared dB error over 20 frames from 128 to 939 ms.
Remove a single level offset per strike, retaining the decay slope.
Use coordinate descent from the equal mix and 15 seeded random starts.
The search is numerical and has no guarantee of a global optimum.
The bounds above do not depend on it.

| Mix | Solver | pp rise | mf rise | ff rise | pp envelope RMSE |
|---|---|---:|---:|---:|---:|
| Recording | — | +16.26 | +5.17 | −4.75 | — |
| Equal mean | Modal | −7.98 | −8.03 | −8.05 | 7.16 dB |
| Equal mean | DWG | −8.06 | −8.11 | −8.13 | 7.18 dB |
| Fit mf and ff | Modal | −5.71 | −5.75 | −5.76 | 6.81 dB |
| Fit mf and ff | DWG | −4.94 | −4.95 | −4.96 | 6.02 dB |
| Fit pp directly | Modal | +8.46 | +8.38 | +8.35 | 4.93 dB |
| Fit pp directly | DWG | +8.50 | +8.43 | +8.40 | 4.94 dB |

Fitting pp directly is an in-sample capacity check. It places a dip
at 299 ms but misses the earlier one at 128 ms and predicts a swell
at ff. The mf/ff mix never sees pp. It improves pp envelope RMSE
somewhat but still predicts a fade.

## Decision and reproduction

Keep the physical reference. The current G6 simulation lacks the
observed velocity dependence in the relative motion of the wires.
A static remix cannot repair that. This is one key with one take
per dynamic. The result cannot identify which mechanism or recording
difference caused the real contrast. Differences in absolute recording
gain cannot explain these within-strike measurements.

The [staggered contact study](g6-gap-wires.md) repeats this analysis
with the fitted hammer clearances and checks whether one mix can
reproduce the rises at all three velocities.

Use the [Iowa preparation](../../internal/study/prediction/steinway.md)
and append the central cache directory after the AIFF directory if needed.

```sh
study=internal/study/prediction
work=$(mktemp -d)
go run ./$study -g6-wires -steinway "$IOWA_DIR" > "$work/frames.csv"
go run ./cmd/studies prediction g6-wires-summary "$work/frames.csv"
go test ./$study/... -run 'TestWire'
```

[Analysis](../../internal/study/prediction/g6_wires.go) ·
[All 132 frames](../../internal/study/prediction/g6-wires.csv) ·
[Summary and control checks](../../internal/study/prediction/summary/wires.go) ·
[Bound tests](../../internal/study/prediction/g6_wires_test.go) ·
[Endpoint tests](../../internal/study/prediction/physical/endpoints_test.go).

CSV frame i is centered at `(i + 1) × 2048 / 48000` seconds. Wire levels
and their power sum are in uncalibrated FFT units. Board and recording
columns use the existing attack RMS normalization. Compare changes
within a column. The signed and complex maxima and the pp contrast
bound are strike-level results repeated on each frame.
