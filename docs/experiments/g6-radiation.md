# Steinway G6 · Polarization and frequency-dependent bridge radiation

**Adding the second vibration direction and a resonant radiation path
improved the fit to known strikes by 5.9% but increased spectral error
on unseen strikes by 9.0%.** Both solvers lost accuracy at every
withheld velocity. Keep the existing physical reference.

## What changed in the sound

The [clearance fit](g6-joint.md) is the control. Each row averages
Modal and DWG for one withheld strike. Levels are changes in the
fundamental band from 299 to 427 ms, in dB.

| Held strike | Recording | Clearances | Polarization alone | Rocking alone | Both, constant mix | Both, resonant mix |
|---|---:|---:|---:|---:|---:|---:|
| 32 (pp) | +16.26 | +2.47 | +2.68 | +2.47 | +2.68 | +2.73 |
| 80 (mf) | +5.17 | +2.60 | +2.60 | +0.77 | +1.90 | +1.93 |
| 127 (ff) | −4.75 | +3.64 | +4.49 | +1.15 | +4.49 | +4.76 |

The soft recovery gained only 0.26 dB. The loud prediction moved
further in the wrong direction. The biggest improvement was elsewhere
in the loud decay. Over the whole 128–939 ms interval the loud envelope
error fell from 6.70 to 4.91 dB. This accounts for the improvement in
average envelope error despite the poorer prediction of that one beat.

| Fit | Training spectral error | Held spectral error | Held envelope RMSE | Held mean absolute swell error |
|---|---:|---:|---:|---:|
| Clearances | 0.5727 | 0.6270 | 6.25 dB | 8.25 dB |
| Polarization alone | 0.5541 | 0.6456 | 5.83 dB | 8.46 dB |
| Rocking alone | 0.5679 | 0.6262 | 6.78 dB | 8.03 dB |
| Both, constant mix | 0.5511 | 0.6676 | 6.07 dB | 8.70 dB |
| Both, resonant mix | 0.5388 | 0.6831 | 5.87 dB | 8.76 dB |

All entries are errors, averaged equally over velocities and solvers.
The spectral error averages the first second's relative frame errors
against mono and combined microphone power. Gain normalization uses
each strike's first 200 ms. Envelope RMSE removes a constant dB offset
and keeps the slope. Absolute recording levels have no bearing on the
swell.

### Did the low component come back?

No combined fit chose a pitch split between polarizations, even with
±4 cents available. On pp the recording has a local peak at 1575.70 Hz.
Neither solver produced a local peak within 0.75 Hz of 1575.5 Hz. The
first-second Hann amplitude at 1575.5 Hz relative to the strongest
frequency from 1570 to 1585 Hz was −1.95 dB recorded, −12.21 dB for the
control and −13.77 dB for the resonant mix. This measures a frequency
region that can include leakage from nearby tones. The reference here
is the usual high-pass processed mono training signal. The earlier
[component study](g6-component.md) used the raw stereo channels.

## Separating the effects

Withhold one velocity across the keyboard. Calibrate the treble board,
unison and bridge using the two remaining velocities, then search the
37 hammer geometries. Freeze the winning clearances and all primary
mechanics across comparisons. The earlier [polarization study](g6-axis.md)
refitted the gaps for each setting. Here the strike order cannot change
to compensate for the new radiation law.

The hammer excites only the primary direction of each wire. The
[exchange junction](../../internal/study/prediction/physical/g6_axis.go)
transfers motion between perpendicular directions. The original common
bridge load acts on the primary motion after this exchange. This keeps
the fitted bridge feedback for the mf holdout (strength 4). The other
two folds have zero common feedback. The second direction has no
separate common load.

Let U be the primary mean at the bridge, V the mean in the perpendicular
direction, and M the difference of the outer primary wires divided by
√6. M approximates [bridge rocking](mic-radiation.md). Ordering wires
by pitch is a geometric assumption. B is the trained soundboard response.
R is just its existing 1589 Hz damped velocity mode with the same gain,
decay and broadband filters, excluding the direct path and other modes.

| Fit | Physical output |
|---|---|
| Clearances | B(U), exchange off |
| Polarization alone | B(U + aV) |
| Rocking alone | B(U) + R(bM), exchange off |
| Both, constant mix | B(U + aV + bM) |
| Both, resonant mix | B(U) + R(aV + bM) |

For each holdout both full searches try the same 755 settings. There
are 30 polarization settings plus a bypass. Exchange rates are 0.45,
2 and 6 per second, pitch splits are 0, ±2 and ±4 cents, and secondary
loss scales are 0.35 and 1. Each real coefficient takes 0, ±0.5 or ±1.
The bypass fixes a to zero. One set of parameters serves both solvers
and all velocities. Only the two training strikes enter selection.
No microphone coefficients or per-strike phase adjustments are fitted.

| Held | Exchange per second | Split | Loss scale | a | b |
|---|---:|---:|---:|---:|---:|
| 32 | 0.45 | 0 | 0.35 | +1 | 0 |
| 80 | 6 | 0 | 0.35 | −1 | +1 |
| 127 | 6 | 0 | 0.35 | +1 | 0 |

The resonant fit used rocking only when mf was held out. The secondary
coefficient reached the grid boundary and changed sign across folds.
Replacing R with B after fitting, keeping these coefficients and the
mechanics fixed, raised held error to 0.9570. This verifies that the
frequency response matters for these specific settings. When each path
got its own fit, the constant mix had 2.3% lower error relative to the
resonant mix. The changing coefficients provide little evidence for one
stable calibration of this instrument.

## Could a different scoring rule have recovered the beat?

After freezing all predictions, replay every setting against all three
recordings. For each setting, take the largest absolute swell error
across strikes. Then take the smallest such error over the grid. The
shared columns require a single setting to work in both solvers and
take the maximum over all six outputs. This test uses the answers,
so it bounds what the grid can achieve and gives no prediction score.

| Calibration withheld | Constant, shared | Resonant, Modal | Resonant, DWG | Resonant, shared |
|---|---:|---:|---:|---:|
| 32 | 9.64 dB | 8.99 dB | 8.26 dB | 8.99 dB |
| 80 | 7.50 dB | 8.12 dB | 8.05 dB | 8.12 dB |
| 127 | 9.58 dB | 5.12 dB | 11.65 dB | 11.65 dB |

Even with all three answers available, every resonant setting misses
at least one strike by 8.12 dB or more when shared between solvers.
Changing the score alone cannot reach the [earlier 2 dB diagnostic
tolerance](g6-gap-wires.md) on this grid. This conclusion covers one
board mode, fixed primary tuning and clearances within each fold, the
specified discrete ranges and one take per dynamic on G6. Continuous
parameters, other bridge geometries and repeatability remain open.

## Reproduction and checks

Follow the [Iowa preparation](../../internal/study/prediction/steinway.md).
Append the central cache directory after the AIFF directory if needed.

```sh
study=internal/study/prediction
work=$(mktemp -d)
go run ./$study -g6-radiation -steinway "$IOWA_DIR" > "$work/rows.csv" 2> "$work/run.log"
go run ./cmd/studies prediction g6-radiation-summary "$work/rows.csv" "$work/run.log"
go test ./$study/... -run 'TestAxis|TestG6Radiation|TestBridgeMoment|TestBoard3'
```

The two runs before and after adding the grid check gave byte-identical
prediction tables. The summary checks the 108 rows, training scores,
parameter constraints, grid bounds and agreement with the previous
clearance fit. Synthetic checks cover the zero-exchange bridge load,
unchanged hammer force, equivalence to the original constant mix,
isolation of the damped mode and the two-frame swell calculation.

[Model and search](../../internal/study/prediction/physical/g6_radiation.go) ·
[Tests](../../internal/study/prediction/physical/g6_radiation_test.go) ·
[Measurements](../../internal/study/prediction/g6-radiation.csv) ·
[Parameters and grid bounds](../../internal/study/prediction/g6-radiation.log.txt) ·
[Verification and summary](../../internal/study/prediction/summary/fold.go)
