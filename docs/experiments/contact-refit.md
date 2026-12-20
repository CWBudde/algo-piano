# Steinway B · Recalibrating the corrected hammer contact

**Recalibration lowered mean held-out spectral error by 0.31%** across
the two solvers. Eleven of 18 recordings improved after averaging the
solvers. The largest gain was soft E2. The largest regression was loud
B♭4. All 15,552 repeat simulations passed the energy checks.

Keep the corrected mechanics as the research reference. The small mean
change and the regressions on individual notes give little evidence for
adopting the new calibration in playback.

## Held-out predictions

Lower is better. “Previous” uses the old solver and its own calibration.
“Frozen” uses the corrected solver with exactly those parameters.
“Refit” repeats the same fitting procedure with the corrected solver.

| Solver | Previous | Frozen | Refit | Change from frozen | Change from previous |
|---|---:|---:|---:|---:|---:|
| Modal | 0.51324 | 0.51654 | 0.51528 | −0.24% | +0.40% |
| DWG | 0.52329 | 0.52190 | 0.51999 | −0.37% | −0.63% |
| Both | 0.51826 | 0.51922 | 0.51763 | −0.31% | −0.12% |

Modal improved on 11 of 18 predictions and DWG on 10 of 18 against
the frozen calibration. The two solvers share the same recordings.
Pooling them does not double the number of independent observations.

| Dynamic | Frozen | Refit | Change | Mono attack change | Mono sustain change |
|---|---:|---:|---:|---:|---:|
| pp · 32 | 0.52807 | 0.50746 | −3.90% | +0.14% | −6.15% |
| mf · 80 | 0.51349 | 0.51119 | −0.45% | −1.66% | −1.56% |
| ff · 127 | 0.51610 | 0.53425 | +3.52% | +0.70% | +3.28% |
| All | 0.51922 | 0.51763 | −0.31% | −0.24% | −1.78% |

Across all dynamics, mono spectral error fell from 0.53448 to 0.52498
while combined microphone-power error rose from 0.50396 to 0.51029.
Attack moved from 0.43354 to 0.43249 and sustain from 0.54073 to 0.53108.
Only mf tests interpolation between recorded dynamics. Both extremes
require extrapolation.

## Which notes changed?

The table gives refit minus frozen spectral error averaged over solvers.
Negative values are improvements.

| Key | pp | mf | ff |
|---|---:|---:|---:|
| A1 | −0.02733 | −0.02427 | −0.00864 |
| E♭2 | +0.03724 | +0.01061 | −0.01981 |
| E2 | −0.09429 | −0.00994 | −0.00121 |
| C4 | +0.01757 | +0.01155 | +0.00515 |
| B♭4 | −0.03962 | −0.00048 | +0.13300 |
| E6 | −0.01722 | −0.00127 | +0.00043 |

Both solvers improved A1 at every dynamic and regressed on C4 at
every dynamic. Soft E2 moved from 0.42673 to 0.33245. Soft E6 remained
the largest absolute error at 0.88568.

**Loud B♭4 accounts for the net loud regression.** Its error rose
from 0.66151 to 0.79451. The other five loud notes averaged 0.48701
before and 0.48220 after. All six remain in the reported score.
On B♭4 the microphone-power error rose from 0.74879 to 0.95188 and
mono from 0.57423 to 0.63714. The loud fold kept identical soundboard
settings. B♭4 also retained its contact width, rate loss, relaxation
mix and launch energy. This points to changed mechanical parameters
elsewhere in that fit. The [B♭4 follow-up](bb4-contact.md) isolates the effect of each change.

## Contact selection and energy

The selected width changed in 14 of 18 fits. Counts at 0%, 0.8% and
2.4% of speaking length changed from 6 / 9 / 3 to 3 / 6 / 9. E2
selected point contact in all three folds. The number of fits using
felt relaxation rose from 5 to 12. Width and relaxation are linked
in the [available choices](../../internal/study/prediction/physical/hammer3.go).
A preference for a wider setting alone cannot establish the hammer's
physical width.

At 48, 96 and 192 kHz respectively, 287, 287 and 288 of 5,184 repeats
rebounded faster than launch. Wire return accounted for every gain.
No contact or whole-system gain exceeded 10⁻¹⁰ J. The largest absolute
balance residual was below 4.7 × 10⁻¹³ J after CSV rounding.

## Calibration and checks

Use the [Iowa Steinway B preparation](../../internal/study/prediction/steinway.md)
and the same six notes as the [frozen comparison](contact-balance.md).
Each of three fits withholds one dynamic across **all** keys. The other
two dynamics supply the 81-key stiffness trend and the six-key fit of
hammer, wires, bridge loading and shared soundboard. Both solvers use
the same physical parameters per key and a common radiation response
per fit. No held audio enters the parameter search.

The [existing refinement](../../internal/study/prediction/physical/independent.go)
bounds stiffness around the smoothed trend and alternates mechanical
adjustments with soundboard fitting. Its final training objective gives
equal weight to mono spectral error and compressed third-octave error.
The evaluation keeps the [original metric](hammer-feedback.md#reading-velocity)
for direct comparison. It averages mono and combined microphone-power
spectral errors over the first second, normalizing each signal to its
first 200 ms. Attack and sustain use mono. Absolute level is outside
this test. The nominal MIDI velocities label pp, mf and ff recordings.

The [rendering check](../../internal/study/prediction/physical/contact_reference_test.go)
compares all 36 ordinary predictions with instrumented strikes at the
same frozen parameters. All samples matched, including radiation.
The [scorer](../../internal/study/prediction/summary/energy.go) checks
the prepared mono input hash, the complete set of held predictions,
repeat timing and energy balances. The recordings contain isolated
notes only. Repeats test the simulated mechanics.

## Reproduce

Append the central cache directory after the AIFF directory for split
caches. The two output files must come from the same run.

```sh
study=internal/study/prediction
work=$(mktemp -d)
go run ./$study -restrike-energy -steinway "$IOWA_DIR" > "$work/energy.csv" 2> "$work/refit.log"
go run ./cmd/studies prediction energy-summary "$work/energy.csv" --refit "$work/refit.log"
go test ./$study/... -run 'TestContactAuditPrediction|TestGrandSplit|TestStiffnessBounds'
```

The [previous measurements](../../internal/study/prediction/hammer-feedback.csv),
[frozen scores](../../internal/study/prediction/contact-frozen.log.txt)
and [refit scores and boards](../../internal/study/prediction/contact-refit.log.txt)
preserve the three comparisons. The strike rows give MIDI key, nominal
velocity, solver, mono error, attack, sustain and combined microphone-power
error. Frozen rows also give impulse in N·s.
