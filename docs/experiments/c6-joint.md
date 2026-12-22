# Fitting the C6 hammer and strings together

**21 December 2026 · Steinway B, MIDI 84.** Allowing the three
strings to change while fitting one passive hammer improved predictions
of soft and medium C6. Mean held whole-note distance fell **6.48%**
from the [hammer-only fit](c6-inverse.md), or 8.71% from the original
[contact checkpoint](combined-calibration.md). Loud distance increased
2.48% versus hammer-only. Most of that regression came from too little
energy in the second partial during decay.

**Decision.** Retain this as a research result for C6. Keep playback
unchanged. Three strikes of one development key cannot establish
transfer across the keyboard. The eight reserved keys remain unused.

[Selected results](../../internal/study/prediction/c6-joint-study/summary.csv) ·
[Round history](../../internal/study/prediction/c6-joint-study/progress.csv) ·
[All strikes](../../internal/study/prediction/c6-joint-study/scores.csv) ·
[Mechanical checks](../../internal/study/prediction/c6-joint-study/mechanics.csv)

## What did the model predict?

Each row below omits the named recording and fits the other two.
One physical setting covers every speed within a split. The base piano
also differs between splits because its calibration excludes the same
recording. There is no layer selection or interpolation in the strike.

| Omitted strike | Original | Hammer only | Joint | Whole-note distance, hammer → joint |
|---|---:|---:|---:|---:|
| Soft, 32 | 6.25 dB | 4.52 dB | **3.11 dB** | 0.44795 → 0.40815 |
| Medium, 80 | 1.46 dB | 1.41 dB | **0.46 dB** | 0.21170 → 0.18538 |
| Loud, 127 | 1.21 dB | 1.24 dB | **1.23 dB** | 0.26093 → 0.26741 |

The three dB columns measure RMS fundamental level error relative to
recorded stereo power. The 17 Hann windows span centres from 256 to
939 ms. Whole-note distance averages mono and stereo-power spectral
errors across all 22 frames. Lower is better for both measures.
Mean held distance was 0.31437 originally, 0.30686 after hammer
fitting and 0.28698 with joint fitting. Training distance changed
from 0.25034 to 0.24654 in the last step.

### Why did soft improve?

At 427 ms the [fundamental](../../internal/study/prediction/c6-joint-study/curve.csv)
was 13.04 dB too quiet originally, 7.84 dB too quiet with the previous
hammer and 4.03 dB too quiet after joint calibration. The last gain
of 3.81 dB can be separated into three measured contributions.

| Change from hammer only at 427 ms | Contribution |
|---|---:|
| Less destructive interference | +3.029 dB |
| Higher sum of the three individual response powers | +0.618 dB |
| Division by a slightly quieter attack | +0.167 dB |

For the [interference measurement](../../internal/study/prediction/c6-joint-study/time.csv),
replay each solved contact force separately with all strings and the
board connected. Compare the power of their waveform sum to the sum
of their powers. Interference changed from −8.75 to −5.73 dB.
Hammer work changed only from 3.86 to 3.98 µJ. Peak force fell
from 12.20 to 12.17 N. The first loaded samples changed from 6, 4, 0
to 7, 4, 0 across the three contacts at 48 kHz.

The worst remaining soft error is now excess fundamental level,
+4.81 dB at 853 ms. The separate broadband decay error was 7.08 dB,
slightly worse than 6.99 dB with hammer only. Improving one band
does not ensure that the whole decay follows the recording.

### Can we separate the string and hammer changes?

After selection, put the earlier hammer on the final strings and
the final hammer on the earlier strings. Recompute the collision
each time, including string feedback. No optimization follows the
swap. These measurements isolate dependencies at the selected
settings. They cannot establish the best attainable fit with one
part fixed.

| Hammer | Strings | Soft RMS | Medium RMS | Loud RMS |
|---|---|---:|---:|---:|
| Earlier | Earlier | 4.52 dB | 1.41 dB | 1.24 dB |
| Final | Earlier | 4.12 dB | 1.67 dB | 1.28 dB |
| Earlier | Final | 3.33 dB | 0.66 dB | 1.20 dB |
| Final | Final | 3.11 dB | 0.46 dB | 1.23 dB |

The string changes account for most of the soft and medium gains in
these replays. The matched hammer matters too. With soft omitted,
the pooled training error was 0.95 dB originally for the earlier
pair, 1.60 and 1.23 dB for the two swaps, and 0.51 dB for the final
pair. The swapped components can violate the training guards.
The [replay ledger](../../internal/study/prediction/c6-joint-study/path.csv)
labels these swaps −3 and −2 respectively, and the previous pair −1.

## Why did the loud score regress?

The [frequency breakdown](../../internal/study/prediction/c6_joint_verify_test.go)
replays both frozen fits through the direct solver. For each frame
and reference, subtract squared spectral errors bin by bin and
divide by the sum of residual norms and the reference normalization.
The contributions sum to the observed change in whole-note distance
within 10⁻¹⁰. Positive values mean worse predictions.

| Omitted strike | Fundamental | Second partial | Total change |
|---|---:|---:|---:|
| Soft | −0.037266 | −0.002418 | −0.039796 |
| Medium | −0.025769 | −0.000505 | −0.026321 |
| Loud | +0.002278 | +0.004215 | +0.006481 |

The second partial accounts for **65%** of the loud regression.
Frames 5–21 alone contribute +0.004149 from this band. All bands
combined contribute −0.000004 in the first two attack frames.
The whole-note metric mixes two references and weights linear
spectral errors. It can worsen even when stereo fundamental RMS in
dB improves slightly.

The loud second partial was already weak. Its later stereo error
rose from 11.12 to 12.09 dB RMS. With the joint fit it was 4.73 dB
low in the first frame and 7.83 to 14.70 dB low in every later
scoring window. When loud was a training strike, its later error
was 6.31 dB with soft omitted and 5.76 dB with medium omitted.
Both show individual deep dips. The different underlying pianos
prevent attributing this difference solely to the missing velocity.

The aggregate upper-partial guard measures linear residuals relative
to the entire reference frame. A weak individual partial can lose
several dB without a large change in this aggregate. The follow-up
[second-partial diagnosis](c6-partial.md) separates excitation,
loss during vibration, interference and radiation.

## Did longer fitting help?

The [search](../../internal/study/prediction/c6_joint_test.go) ran
all 20 rounds before replaying the omitted recordings. The training
column averages the three splits' pooled two-strike RMS objectives.
The last column averages the three omitted whole-note distances.

| Completed rounds | Training fundamental RMS | Soft held RMS | Medium held RMS | Loud held RMS | Held distance |
|---:|---:|---:|---:|---:|---:|
| 0 | 0.927 | 4.52 | 1.41 | 1.24 | 0.30686 |
| 5 | 0.815 | 3.41 | 0.56 | 1.35 | 0.29017 |
| 10 | 0.676 | 3.12 | 0.48 | 1.33 | 0.28688 |
| 15 | 0.663 | 3.17 | 0.47 | 1.24 | 0.28686 |
| 20 | 0.643 | 3.11 | 0.46 | 1.23 | 0.28698 |

The first ten rounds supplied almost all the mean gain. The second
ten helped loud fundamental RMS while mean held distance stayed
essentially flat. Keep the final training winners. Choosing a shorter
run by looking at these held scores would reuse the test recordings.
The ledger numbers rounds from zero.

## Design and verification

- Start from the ten training-only hammer fits per split. Exclude the
  previous single-take diagnostic fits. Vary unison half-span from
  0.1 to 4 cents and skew within 32% of that span. Keep the mean
  log frequency and wire order fixed. Scale each struck wire's
  intrinsic loss rates by 0.5–2. Vary common load strength from
  0 to 1.6, corner from 180 to 3,200 Hz and tilt within ±0.6.
  The range includes the existing 3,006.8 Hz loud-split corner.
- Keep inharmonicity, hammer and string masses, launch, strike position,
  body and radiation fixed. Rebuild the response of the 24 connected
  keys and 104 board modes for each proposed string system. Solve
  nonlinear contact separately for every hammer draw using the
  [previous bounds](c6-inverse.md#fitting-and-verification).
- In round zero start twice from each previous hammer. Later rounds
  use eight draws from the best feasible parent plus two from each
  of the top six per split. Shrink the string perturbation scale by
  half every four rounds. At each system try the inherited hammer
  and up to 127 mutations. Penalize violations to guide the search
  back into bounds. Rank only fully feasible points. Check touch on
  up to four acoustic ranks, starting with the best. This is a local
  search with no global guarantee.
- The [search ledger](../../internal/study/prediction/c6-joint-study/search.csv)
  records 1,200 outer trials, 150,270 contact evaluations, 40,794
  acoustic passes and 2,807 touch screens. 621 outer trials returned
  a feasible point. Counts include inherited settings and may include
  repeated physical settings. Selection minimizes the training RMS
  including the previous hammer fits as fallbacks.
- Require the simulated first 200 ms RMS within 1 dB of the original
  on all commands 32, 80 and 127. Only simulated levels are needed for
  the omitted command. Limit increases in whole-note, attack and
  upper-partial distance separately to 0.005 on each training strike.
  Normalize spectral comparisons by each waveform's own attack RMS.
  Original recording gain need not be known.
- The [final sweep](../../internal/study/prediction/c6-joint-study/steps.csv)
  covered nine let-off gaps and nominal quiet quarter steps. The
  largest joint span was 2.84998 dB or less. All 27 direct one-second
  replays passed rebound, unloading, momentum and energy checks.
  Maximum energy residual was below 4.97 × 10⁻¹⁵ J and relative
  waveform discrepancy below 1.05 × 10⁻¹³.
- The [Go report](../../internal/study/prediction/calreport/joint.go)
  reconstructs the parent population, selection and training objective
  at every round. The prior hammer study also reproduced its numerical
  archive byte for byte. Audio, fitted parameters and force histories
  stay outside the archive.

## Reproduction

From the repository root, verify the numerical archive without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction c6-joint-report c6-joint-study
go test -count=1 ./calreport
go test -count=1 -run '^Test(C6JointConstraints|C6InverseMetrics|C6Split|FeltKernel)$' .
```

For a private rerun, prepare the seven [hammer study inputs](unison-contact.md#reproduction)
and its [training-only checkpoint](c6-inverse.md#reproduction)
`inverse-1.json` in a fresh absolute FIELD_RUN directory. The final
step prints signed partial levels and frequency contributions.
Use the same source directory as above.

```sh
set -e
export FIELD_RUN GOMAXPROCS=60 GOMEMLIMIT=60GiB
CGO_ENABLED=0 go test -c -o "${FIELD_RUN:?}/c6.test" .
for step in Fit Verify Breakdown; do
  "$FIELD_RUN/c6.test" -test.v -test.timeout=90m -test.run="^TestC6Joint${step}$"
done
go run ../../../cmd/studies prediction c6-joint-report "$FIELD_RUN/archive" --export-from "$FIELD_RUN"
```
