# Can the three C6 strings sustain the soft fundamental?

**20 December 2026 · Steinway B, MIDI 84.** The previous
[hammer experiment](matched-calibration.md#why-did-soft-c6-regress)
found a deep cancellation around 427 ms. Restoring the original wire
heights weakened the cancellation but produced abrupt changes with
velocity. Here we kept the heights fixed and tested three other ways
to redistribute vibration among the wires.

**Decision.** Keep the existing comparison checkpoint. The joint
search improved mean C6 prediction by 1.24% and preserved smooth
control. Most of the gain came from medium velocity. With the soft
recording omitted, the fit deepened the dip by 0.30 dB. This is a
one-key diagnostic. Playback and the eight reserved keys were untouched.

[Summary](../../internal/study/prediction/unison-study/summary.csv) ·
[Direct scores](../../internal/study/prediction/unison-study/scores.csv) ·
[Soft fundamental](../../internal/study/prediction/unison-study/time.csv) ·
[Velocity steps](../../internal/study/prediction/unison-study/steps.csv)

## Which mechanisms helped?

Each column for a recording uses an independent fit to the other two
recordings. One physical setting covers every speed in a given split.
The numbers are one-second normalized spectral distances, averaged
over mono and stereo-power targets. Lower is better. The labels 32,
80 and 127 identify recordings. They do not establish absolute levels.

| Case | Allowed changes | Training | Held mean | Soft | Medium | Loud | Soft H1 at 427 ms vs stereo power |
|---:|---|---:|---:|---:|---:|---:|---:|
| 0 | Existing contact | 0.24967 | 0.31437 | 0.47183 | 0.21111 | 0.26016 | −13.04 dB |
| 1 | Common load | 0.24835 | 0.31439 | 0.47239 | 0.21111 | 0.25966 | −13.48 dB |
| 2 | Wire damping | 0.24897 | 0.31529 | 0.47569 | 0.21096 | 0.25922 | −12.87 dB |
| 3 | Load and damping | 0.24604 | 0.31185 | 0.47239 | 0.20072 | 0.26244 | −13.48 dB |
| 4 | Hammer face | 0.24861 | 0.31372 | 0.47046 | 0.21098 | 0.25972 | −12.72 dB |
| 5 | Load and face | 0.24799 | 0.31374 | 0.47098 | 0.21098 | 0.25927 | −13.34 dB |
| 6 | Damping and face | 0.24768 | 0.31357 | 0.47255 | 0.21017 | 0.25798 | −12.52 dB |
| 7 | All three | 0.24554 | 0.31047 | 0.47098 | 0.20247 | 0.25798 | −13.34 dB |

The search allowed simpler settings to win. With soft omitted, case 7
kept the original wire damping and adjusted load and hammer face.
With medium omitted it changed all three. With loud omitted it kept
the original load. The largest gain, at medium, accounts for 74% of
the summed reduction in held error. The soft decay error remained
large at 7.05 dB, down from 7.13 dB.

### What changes when we undo one part of the fit?

These interventions start at case 7 and use no further optimization.

| Case | Change | Held mean | Soft | Medium | Loud |
|---:|---|---:|---:|---:|---:|
| 8 | Replace three damping multipliers by their arithmetic mean | 0.31511 | 0.47098 | 0.21324 | 0.26113 |
| 9 | Restore original load | 0.31199 | 0.47064 | 0.20734 | 0.25798 |
| 10 | Restore uniform felt | 0.31007 | 0.47239 | 0.20072 | 0.25710 |
| 11 | Restore original damping | 0.31476 | 0.47098 | 0.21166 | 0.26166 |

Individual damping matters at medium velocity. Giving all wires the
average multiplier removes the gain there. Restoring uniform felt
slightly improves the mean but worsens the soft result. Case 10 was
observed after selection and cannot serve as an independent win.
The common load changes both coupling and energy loss, so case 9
cannot separate those effects.

## Why does the dip persist?

For each of 22 overlapping Hann windows, sum the responses to the
three contact forces through the connected system. Compare power in
the fundamental band of that sum with the sum of the three separate
powers. This measures interference between contributions from the
three forces. All other wires and the board remain connected.

| Soft fundamental | 43 ms | 427 ms | 811 ms |
|---|---:|---:|---:|
| Existing vs recording | +0.72 dB | −13.04 dB | +3.08 dB |
| Joint search vs recording | +0.68 dB | −13.34 dB | +3.24 dB |
| Existing interference | +3.19 dB | −13.39 dB | +0.77 dB |
| Joint search interference | +3.23 dB | −13.75 dB | +0.86 dB |

At 427 ms the separate powers together rose by 0.16 dB, while
interference cost another 0.37 dB and attack normalization accounts
for the remaining −0.10 dB. The fundamental recovers later. Increasing
the overall sustain level would also raise this already loud tail.

After freezing selection, we [replayed](../../internal/study/prediction/unison-study/sensitivity.csv)
all 207 retained settings for the soft split. The following
[bounds](../../internal/study/prediction/unison-study/bounds.csv)
describe the search sample. They are neither physical limits nor
estimates of success probability. Each row counts settings that
improved both soft error and the 427 ms deficit relative to case 0.

| Filter on training error | Retained | Improved both | Shallowest deficit | Lowest soft error |
|---|---:|---:|---:|---:|
| All retained | 207 | 86 | 7.95 dB | 0.43696 |
| At most the control | 109 | 45 | 11.45 dB | 0.46083 |
| Within 1% of the minimum | 64 | 23 | 11.66 dB | 0.46336 |
| Within 0.1% of the minimum | 8 | 0 | 12.52 dB | 0.47031 |

The last two columns can come from different settings. Only the
selected fits and fixed interventions received the full nine-gap
check. The timing of the cancellation remains a reason to measure
the frequency spacing of the three wires independently from the two
training recordings before changing their tuning.

## What was fitted and checked?

Start from the projected [contact checkpoint](combined-calibration.md).
Keep tuning, wire heights, mass, launch law, radiation, 23 neighbouring
unisons and 104 passive body modes fixed. Each bit in the case number
enables one change to the struck unison.

- **1. Common load.** Vary the existing passive velocity load's strength
  from 0 to 1.6, corner from 180 to 3,000 Hz and tilt from −0.6 to 0.6.
  The original load remains available unchanged.
- **2. Wire damping.** Independently scale each wire's intrinsic modal
  loss rates by 0.5 to 2. The original variation by partial remains.
- **4. Hammer face.** Multiply contact stiffness by
  `(1+a+b, 1−2b, 1−a+b)` for the left, centre and right contacts.
  Use |a| ≤ 0.20 and |b| ≤ 0.12. This preserves total stiffness for
  equal indentation. Scale force, stored energy and dissipation together.

The [search](../../internal/study/prediction/unison_fit_test.go)
evaluated 867 linear systems across three splits. Each used the
control plus three families of 48 initial and two rounds of 24
adaptive draws. Each system received a 5 by 5 grid of hammer profiles
including uniform felt, plus an inherited profile where applicable.
Five finer passes refined up to six distinct systems per family.
The [selection log](../../internal/study/prediction/unison-study/selection.csv)
contains feasible uniform trials and retained improvements. The checker
reconstructs the lowest training error over all allowed subsets.

Screen the first 100 ms of fundamental-band and broadband level at
integer commands 1–127 for the nominal 1.2 mm let-off gap and 1–32 at
both extremes. Limit any step to 2.85 dB and keep broadband rise from
1 to 32 within 1.5 dB of the control. Verify all nine gaps over 1–32,
including quarter steps at nominal regulation. For case 7 the worst
quiet span was 2.8494 dB from 24 to 25 at the largest gap, with medium
omitted. The full nominal range peaked at 2.8265 dB. Neither channel
exceeded 3 dB in any of the 837 quiet or 378 full intervals per case.

The [direct verification](../../internal/study/prediction/unison_verify_test.go)
includes 108 one-second integrations and 216 additional attack replays.
The largest one-second mechanical balance residual was 4.32 × 10⁻¹⁵ J
or less. Relative waveform error against the accelerated calculation
stayed below 9.35 × 10⁻¹⁴. Case 0 reproduces the earlier scores, time
trace and attack sweep.

## Reproduction

From the repository root, audit the numbers without any private inputs.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction unison-report unison-study
go test ./calreport
go test -count=1 -run '^Test(FeltKernel|WireLoss|SurfaceMatching)$' . ./coupling
```

For a private rerun, use a fresh absolute FIELD_RUN directory with
the three [launch inputs](hammer-launch.md#reproduction), `contacts.json`
and the three `combined-combined-{32,80,127}--1.json` checkpoints from
the [combined study](combined-calibration.md#reproduction). Keep private
targets and fitted parameters outside the numerical archive. From the
same source directory run the following.

```sh
set -e
export FIELD_RUN GOMAXPROCS=60 GOMEMLIMIT=60GiB
CGO_ENABLED=0 go test -c -o "${FIELD_RUN:?}/c6.test" .
for step in Fit Polish Verify Sensitivity; do
  "$FIELD_RUN/c6.test" -test.v -test.timeout=2h -test.run="^TestUnison${step}$"
done
go run ../../../cmd/studies prediction unison-report "$FIELD_RUN/archive" --export-from "$FIELD_RUN"
```
