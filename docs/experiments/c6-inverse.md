# Can a passive hammer improve the C6 decay?

**20 December 2026 · Steinway B, MIDI 84.** Yes, particularly at
the softest velocity. Fitting the other two strikes reduced soft
fundamental error by 28% and recovered 5.20 dB of the missing level
at 427 ms. Most of the gain came from less destructive interference
between the three wire contributions. The soft attack actually fell
0.57 dB and the hammer delivered slightly less work to the wires.

**Decision.** Keep the [contact checkpoint](combined-calibration.md)
for comparison. The prediction improved substantially on one strike,
with small whole-note regressions on the other two. This single-key
study leaves playback unchanged. The effect on other keys is unknown.
The [joint follow-up](c6-joint.md) allows the contact and string
mechanics to change together.

[Selected results](../../internal/study/prediction/c6-inverse-study/summary.csv) ·
[All velocities](../../internal/study/prediction/c6-inverse-study/measure.csv) ·
[Mechanical audit](../../internal/study/prediction/c6-inverse-study/mechanics.csv) ·
[Wire cancellation](../../internal/study/prediction/c6-inverse-study/time.csv)

## Prediction versus fitting the answer

For each omitted velocity, start from the calibrated piano fitted
on the other two strikes. Keep that split's mass, launch, spacing,
wire losses, coupling, soundboard and radiation fixed. Compare the
original hammer (case 0), a single hammer fitted to both available
strikes (case 1), and a diagnostic hammer fitted directly to the
omitted recording (case 2). The diagnostic uses hindsight. It has
no role in selecting the predictive hammer.

| Velocity | Original RMS | Predicted RMS | Direct fit RMS | Original whole note | Predicted whole note |
|---|---:|---:|---:|---:|---:|
| 32 soft | 6.25 dB | 4.52 dB | 3.55 dB | 0.47183 | 0.44795 |
| 80 medium | 1.46 dB | 1.41 dB | 1.07 dB | 0.21111 | 0.21170 |
| 127 loud | 1.21 dB | 1.24 dB | 0.81 dB | 0.26016 | 0.26093 |

RMS here measures the level error of the fundamental against recorded
stereo power in 17 overlapping windows centred from 256 to 939 ms.
Whole-note distance averages the mono and stereo-power spectral
errors across all 22 windows. Smaller is better for both metrics.
Mean omitted distance fell 2.39% from 0.31437 to 0.30686. The mean
on the six training strikes rose slightly from 0.24967 to 0.25034.
The separate broadband decay measure still missed soft by 6.99 dB,
down from 7.13 dB. The [full scores](../../internal/study/prediction/c6-inverse-study/scores.csv)
include pitch and this broader decay check.

The [independent force study](c6-response.md) got within 0.11 dB
on soft with a 25.42 dB attack increase at the original impulse.
Here the best direct fit changed the attack by just +0.16 dB.
Its 3.55 dB residual is the best found within this search. It does
not establish a lower bound for all physical hammers.

## Where the soft improvement comes from

At 427 ms, replay each wire's solved force separately through the
same connected instrument. Their waveform sum reproduces the full
strike. Compare the power of that sum with the sum of their individual
powers. The difference in dB measures interference.

| Soft C6 | Original | Prediction | Direct fit |
|---|---:|---:|---:|
| First loaded samples, left / middle / right | 5 / 4 / 0 | 6 / 4 / 0 | 7 / 3 / 0 |
| Share of impulse, left / middle / right | 28.3 / 31.4 / 40.3% | 28.9 / 32.8 / 38.3% | 32.5 / 26.5 / 41.0% |
| Contact through last load | 2.71 ms | 2.73 ms | 2.73 ms |
| Peak total force | 12.24 N | 12.20 N | 12.21 N |
| Work on wires | 3.97 µJ | 3.86 µJ | 4.29 µJ |
| Speed at separation | −0.868 m/s | −0.869 m/s | −0.892 m/s |
| Interference at 427 ms | −13.39 dB | −8.75 dB | −5.94 dB |
| Error at 427 ms | −13.04 dB | −7.84 dB | −4.59 dB |
| Worst later deficit | −13.04 dB | −7.84 dB | −5.57 dB |

For the prediction, the sum of individual powers changed by just
−0.004 dB. Reduced cancellation contributed +4.631 dB and dividing
by the slightly quieter attack added +0.573 dB. These account for
the +5.200 dB change. Several felt and contact properties changed
together, so the one-sample timing shift alone cannot explain it.
The [full curve](../../internal/study/prediction/c6-inverse-study/curve.csv)
also shows excess level at 896 ms growing from +3.76 to +4.49 dB.
The direct fit moves its worst dip to 512 ms.

There is a substantial cost to choosing that direct soft fit.
On the same soft-omitted piano, medium error rises from 1.07 to
4.01 dB and loud from 1.43 to 6.45 dB. Conversely, in the two
splits where soft was a training recording, the original soft errors
were already 1.41 and 1.28 dB. Those splits have different underlying
calibrations. This comparison cannot isolate the cause of the gap.

## Attack and upper partials

Each recording and simulation is divided by its own first 200 ms
broadband RMS for spectral scoring. The level guard separately compares
the simulated RMS **before** normalization to that split's original
hammer. No original recording gain is assumed. The limit was 1 dB
at all three commands for prediction, including the model's own
output at the unlabelled command. The direct fit protects only its
target command. There is no independent fitted gain.

| Omitted velocity | Predicted attack change | Attack distance, original → prediction | Upper partial distance, original → prediction |
|---|---:|---:|---:|
| 32 | −0.57 dB | 0.46269 → 0.45658 | 0.07854 → 0.07974 |
| 80 | −0.03 dB | 0.19017 → 0.19000 | 0.03449 → 0.03279 |
| 127 | +0.23 dB | 0.17956 → 0.17888 | 0.16226 → 0.16122 |

For each fitted strike, cap increases in attack, upper-partial and
whole-note distance separately at 0.005 absolute. These are engineering
tolerances, with no claim of perceptual equivalence. Attack uses the
first two frames. Upper partials use bins within 60 Hz of inharmonic
partials 2–10 over all frames, normalized by each reference frame's
full spectral norm. Both measures average mono and stereo-power
distances. The archived `AttackBoth` is this average, while `Attack`
in the standard score file is mono only. No omitted recording enters
the predictive guards.

## Fitting and verification

- The [search](../../internal/study/prediction/c6_inverse_test.go)
  varies left and right offsets within ±150 µm, calibrated stiffness
  from 10⁹ to 64 × 10⁹, force exponent 2, 2.5 or 3, rate loss 0–0.75,
  rate scale 0.01–1 m/s, gradient 0–12,000 s⁻¹, shallow depth 0–250 µm,
  shallow profile and the two [face contrasts](unison-contact.md).
  The [contact solver](../../internal/study/prediction/coupling/kernel.go)
  computes all three compressive loads together with hammer and wire
  motion at 48 kHz. All 24 development keys and 104 board modes stay
  connected. No force sample is an optimization variable.
- Require reversal by the final load, positive impulse below twice
  the incident momentum and retreat within the kernel horizon.
  The passive spring and rate law account for stored energy and
  dissipation at each step. The [direct replay](../../internal/study/prediction/c6_inverse_verify_test.go)
  independently integrates total force and opposing gravity until
  return through let-off. Check signed velocity, net work, rebound,
  potential, felt loss, complete unloading and absence of later contact.
- Minimize pooled RMS of fundamental dB errors over fitted strikes.
  Use ten deterministic random streams from each control per split
  and objective. Each has 4,096 draws with coarse and fine changes
  from the incumbent or control. Skip repeats of either. The
  [60 runs](../../internal/study/prediction/c6-inverse-study/search.csv)
  evaluated 120,189 predictive and 119,361 diagnostic proposals.
  Select the lowest feasible objective, breaking ties by stream order.
  Save predictive results before starting diagnostic fits. Direct soft
  fits ranged from 3.55 to 3.99 dB RMS across streams.
- Screen the first 100 ms at nominal MIDI 1–127 and at both extreme
  let-off distances for 1–32. Limit successive fundamental and
  broadband changes to 2.85 dB and nominal broadband rise from 1 to
  32 to within 1.5 dB of control. After selection, verify nine gaps
  and include quarter steps in the nominal quiet range. The
  [largest predictive span](../../internal/study/prediction/c6-inverse-study/steps.csv)
  was 2.8499 dB. No case exceeded 3 dB.
- Across 27 case, split and command combinations, the maximum balance
  residual was below 6.42 × 10⁻¹⁵ J and momentum discrepancy below
  4.52 × 10⁻¹⁷ N s. Direct and accelerated waveform relative errors
  were below 1.11 × 10⁻¹³. The archive contains numerical observations
  only. Audio, fitted hammers and force histories stay private.

## Reproduction

From the repository root, verify without recordings.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction c6-inverse-report c6-inverse-study
go test ./calreport
go test -count=1 -run '^Test(C6InverseMetrics|FeltKernel)$' .
```

For a private rerun, use the [same seven inputs](unison-contact.md#reproduction)
in a fresh absolute FIELD_RUN directory. The stored training spectra
suffice. From the same source directory run the following.

```sh
set -e
export FIELD_RUN GOMAXPROCS=60 GOMEMLIMIT=60GiB
CGO_ENABLED=0 go test -c -o "${FIELD_RUN:?}/c6.test" .
for step in Fit Verify; do
  "$FIELD_RUN/c6.test" -test.v -test.timeout=1h -test.run="^TestC6Inverse${step}$"
done
go run ../../../cmd/studies prediction c6-inverse-report "$FIELD_RUN/archive" --export-from "$FIELD_RUN"
```
