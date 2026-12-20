# Does the spacing of the C6 strings explain the soft dip?

**20 December 2026 · Steinway B, MIDI 84.** Spacing controls when
the deep cancellation occurs. Widening the spacing to match the
recording moved the worst deficit 128 ms earlier. Fitting the
spacing instead reduced the worst deficit by only 0.34 dB.
Keep the existing comparison checkpoint. No playback settings
changed and all eight reserved keys remained excluded.

[Summary](../../internal/study/prediction/spacing-study/summary.csv) ·
[Direct scores](../../internal/study/prediction/spacing-study/scores.csv) ·
[Soft time course](../../internal/study/prediction/spacing-study/time.csv) ·
[Wire and output frequencies](../../internal/study/prediction/spacing-study/spans.csv)

## What happened on the omitted recordings?

Each held score comes from a fit to the other two velocities. Lower
spectral distances are better. The fitted spacing improved the mean
by 1.35%. Medium and loud together account for 97.5% of the gain.

| Spacing | Training | Held mean | Soft | Medium | Loud |
|---|---:|---:|---:|---:|---:|
| Control | 0.24967 | 0.31437 | 0.47183 | 0.21111 | 0.26016 |
| Measured intervals | 0.68567 | 0.62732 | 0.45037 | 0.59589 | 0.83570 |
| Fitted intervals | 0.24891 | 0.31013 | 0.47152 | 0.20392 | 0.25496 |

Here is the soft fundamental relative to the recording's stereo
power after attack normalization. Negative values mean the simulation
is quieter in that band. RMS uses all 22 overlapping windows.

| Spacing | 299 ms | 427 ms | 811 ms | RMS difference | Worst deficit |
|---|---:|---:|---:|---:|---:|
| Control | −2.17 dB | −13.04 dB | +3.08 dB | 5.49 dB | 13.04 dB at 427 ms |
| Measured | −13.27 dB | −3.36 dB | +3.24 dB | 4.28 dB | 13.27 dB at 299 ms |
| Fitted | −2.33 dB | −12.70 dB | +3.16 dB | 5.42 dB | 12.70 dB at 427 ms |

Looking only at 427 ms would suggest a 9.68 dB recovery from the
measured intervals. At 299 ms, however, interference among the three
contact responses costs 18.05 dB relative to their separate powers.
The soft decay error rises from 7.13 to 10.20 dB. With fitted spacing
it rises to 7.31 dB. Neither change solves the soft decay.

### Can we recover the spacing from the simulated sound?

Apply the same three-frequency analysis to each pair of simulated
training strikes. With soft omitted, the control's isolated strings
span 1.50 Hz. The sound they produce spans 1.45 Hz. Copying the
intervals from the recording gives 2.74 Hz on the strings and 2.70 Hz
at the output. The fitted solution gives 1.51 Hz and 1.46 Hz.
The measured setting therefore reproduces the outer separation
quite closely, even though its training error rises from 0.22712 to
0.88295 on that split.

The individual intervals tell a different story. The control's
strings are separated by 1.08 and 0.42 Hz, while the output analysis
gives 0.70 and 0.75 Hz. Even with known tuning, the fitted middle
component can move. Three components explain the simulated signal
much more closely than the recording. The relative residual for the
soft split is about 1.5% on all three simulations versus 10.1% on
the summed microphones. This comparison cannot determine whether
the remaining difference comes from string motion, radiation or
the recording environment.

## Does the touch screen hide a better result?

Across all three splits the [search log](../../internal/study/prediction/spacing-study/selection.csv)
records 2,478 evaluations. For the soft split, 618 of 826 passed the
training screen. Ignoring the screen would lower training error to
0.22380 with a 2.865 dB step, yet still leave a 12.72 dB deficit.
This makes the continuity constraint an unlikely explanation for the
persistent dip in this search.

After selection, we [replayed all 826 settings](../../internal/study/prediction/spacing-study/scan.csv)
against the omitted soft take. For each, find its largest shortfall
across the 22 windows. Then take the smallest such shortfall in each
group. These are exploratory bounds on the sampled settings only.

| Training distance among settings passing the screen | Count | Smallest worst deficit |
|---|---:|---:|
| At most the control | 12 | 12.55 dB |
| Within 1% of the minimum | 39 | 12.55 dB |
| Within 5% of the minimum | 60 | 12.55 dB |
| Within 20% of the minimum | 83 | 12.04 dB |
| Any | 618 | 3.26 dB |

The lowest training error with a deficit under 6 dB was 0.39562,
74% higher than the control. A single fixed spacing has difficulty
serving the three dynamics with the rest of the mechanics held fixed.
Selecting on soft performance would lose the independent prediction.

The [follow-up measurement](c6-forecast.md) separates the initial
amplitudes and phases from the subsequent decay. It compares prediction
from the first 200 ms with reconstruction using the full strike.

## Verification

The 27 one-second direct solves stayed below 4.93 × 10⁻¹⁵ J mechanical
balance residual and 9.85 × 10⁻¹⁴ relative waveform difference from
the accelerated calculation. Another 54 direct attacks checked the
velocity sweeps. For each case, neither channel exceeded 3 dB over
837 quiet and 378 nominal full-range intervals. The
[worst quiet span](../../internal/study/prediction/spacing-study/steps.csv)
with fitted spacing was 2.8498 dB at 9→10 at the widest gap when
soft was omitted. The measured case reached 2.9602 dB with medium
omitted, above the stricter 2.85 dB training threshold.

## What can the recordings tell us?

The [source measurement](../../internal/study/prediction/spacing_poles_test.go)
starts with the three original Iowa C6 stereo recordings. Each reproduces
both sets of saved spectral targets exactly. Use the existing alignment,
rumble filter and first second at 48 kHz. Each split excludes one recording
from both the frequency estimate and calibration. The velocity labels
identify takes and carry no assumption about absolute recording levels.

Use the [shared-pole estimator](shared-poles.md) on the fundamental.
It fits three decaying complex sinusoids with common frequencies and
decay rates and separate complex amplitudes for each input. A 40 ms
Hann window advances every 5 ms. The main measurement uses the summed
microphones at window centres from 40 to 980 ms. Each training strike
contributes equally regardless of its gain. The sinusoids only measure
the sound. They never enter synthesis.

| Omitted | Lower frequency | Middle | Upper | Span | Relative residual |
|---|---:|---:|---:|---:|---:|
| Soft | 1050.00 Hz | 1051.40 Hz | 1052.74 Hz | 2.74 Hz | 10.1% |
| Medium | 1050.25 Hz | 1051.56 Hz | 1052.78 Hz | 2.54 Hz | 11.0% |
| Loud | 1050.22 Hz | 1051.35 Hz | 1052.79 Hz | 2.56 Hz | 9.6% |

For the soft split, fitting medium and loud individually gave spans
of 2.74 and 2.86 Hz. Starting at 100 ms gave 2.48 Hz. Ending at
800 ms gave 3.15 Hz. The left microphone gave 2.60 Hz and the right
3.13 Hz, with different sets of frequencies. Fitting both microphones
together gave a 22.97% relative residual on the fundamental, 35.59%
on the second partial and 28.78% on the third. The
[measurements](../../internal/study/prediction/spacing-study/source.csv)
do not uniquely identify three uncoupled wire frequencies.

## How was spacing varied?

The [search](../../internal/study/prediction/spacing_fit_test.go) uses
the existing three-wire model. The tuning offsets in cents are
`(−w+s, −2s, w+s)`. Their sum is zero, preserving the geometric
mean pitch. Keep the existing inharmonicity coefficient and all loss
parameters. The frequency-dependent losses follow the new frequencies.
Keep the hammer, wire heights, launch law, common load, neighbouring
strings, soundboard and radiation fixed. One setting covers all speeds
within each split.

1. **Control (0)** replays the projected contact checkpoint from the
   [prior study](unison-contact.md).
2. **Measured (1)** copies the two intervals in the table after removing
   their common pitch. For adjacent intervals L and R in cents, set
   `w = (L+R)/2` and `s = (R−L)/6`. This is a fixed diagnostic even
   if its touch response fails the training screen.
3. **Fitted (2)** minimizes mean one-second spectral distance to the two
   allowed recordings, averaging normalized mono and stereo-power
   distances. Include both previous settings. Search 40 half-widths
   from 0.1 to 4 cents and 17 skew ratios s/w from −0.32 to +0.32.
   Refine around the best feasible point three times, dividing each
   step by four and testing offsets of up to three steps on each axis.
   Skip the centre and settings outside the original bounds.

Screen the first 100 ms of fundamental-band and broadband level at
integer commands 1–127 for the nominal 1.2 mm let-off distance and
1–32 at both extremes. Require steps ≤2.85 dB and a nominal broadband
rise from 1 to 32 within 1.5 dB of control. Freeze selection before
opening the omitted scores. The [direct replay](../../internal/study/prediction/unison_verify_test.go)
checks each case independently with the full mechanical solver, repeats
the pole measurement on the two training renders and checks nine
let-off distances with quarter steps in the nominal quiet range.

## Reproduction

From the repository root, audit the numerical archive without private inputs.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction spacing-report spacing-study
go test ./calreport
go test -count=1 -run '^Test(SpacingIntervals|SharedPoles|FeltKernel)$' .
```

For a private rerun, prepare the same seven inputs as for the
[unison study](unison-contact.md#reproduction) in a fresh absolute
FIELD_RUN directory. Set IOWA_DIR to the directory containing the
three original Piano.*.C6.aiff files. Only the first step needs the
original audio and FFmpeg. Use the same source directory as above.

```sh
set -e
export FIELD_RUN IOWA_DIR GOMAXPROCS=60 GOMEMLIMIT=60GiB
CGO_ENABLED=0 go test -c -o "${FIELD_RUN:?}/c6.test" .
for step in Source Fit Verify Sensitivity; do
  "$FIELD_RUN/c6.test" -test.v -test.timeout=2h -test.run="^TestSpacing${step}$"
done
go run ../../../cmd/studies prediction spacing-report "$FIELD_RUN/archive" --export-from "$FIELD_RUN"
```
