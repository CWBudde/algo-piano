# Steinway B · Mechanical attack, unison spacing and bass mass

**Keep the joint mechanical fit as the research reference.** Both
treble experiments improve soft D7 in isolation, for different reasons.
A force-driven soundboard response adds low energy in the wrong place.
Fitting the unison to the fundamental's envelope fixes the direction
of the soft D7 swell but makes eight other treble predictions worse.
A smoother mass law still cannot explain the bass at all three dynamics.

| Independent experiment | Held strikes | Mean whole-note error, reference → trial | Change | Improved / tied / worse |
|---|---:|---:|---:|---:|
| Hammer force driving board modes | 9 | 0.57555 → 0.56627 | −1.61% | 1 / 6 / 2 |
| Unison spacing from fundamental amplitude | 9 | 0.57555 → 0.62666 | +8.88% | 1 / 0 / 8 |
| Shared bass hammer-to-string mass law | 15 | 0.50749 → 0.51745 | +1.96% | 1 / 0 / 14 |

Each comparison averages Modal and DWG before counting strikes.
The treble experiments use the same recordings. No listening test
was performed. Playback and fitted assets are unchanged.

## Hammer force and the low attack

With pp withheld, the two louder training strikes on each of three
treble keys select a shared gain of 1/64. With either louder strike
withheld the training set selects zero gain. These are three separate
fits. A single fitted instrument uses the same gain at every velocity.

| Soft attack | Recorded low power share | Joint | Force path | Whole-note error, joint → force path |
|---|---:|---:|---:|---:|
| A5 | 3.20% | 0.08% | 0.65% | 0.43332 → 0.43443 |
| E6 | 4.52% | 1.57% | 13.79% | 0.49059 → 0.49876 |
| D7 | 91.72% | 1.42% | 24.84% | 1.17310 → 1.08037 |

Low power here means the fraction below 0.8 times the fitted
fundamental in the first two overlapping frames. On soft D7 the
force path raises that fraction to 11.52% in Modal and 38.17% in
DWG. The same coefficient has a different effect relative to each
solver's bridge output. Both still peak at **152 Hz** in the low band.
The recording peaks at **422 Hz**. The relative spectral error in that
band rises from 0.991 to 1.008 even as whole-note error falls 7.91%.

Adding a transient also reduces the normalized level of the string.
Soft D7's fundamental share falls from 98.55% to 75.14%. Its
independently normalized envelope error stays at 0.325 and the
simulated swell remains. Across the nine strikes, microphone-power
attack error rises 0.97% and mono attack error rises 1.70%. Pooling
energy over the second before computing relative error also gives
a 1.72% regression. The mean score alone overstates the evidence for
this path. The source of the low sound remains unidentified.

## Detuning and beating

Fitting symmetric wire spacing to fundamental amplitude reduces the
held envelope error on all nine strikes. The average falls from 0.18488
to 0.12791 (−30.81%). The error in the individually normalized
fundamental **spectrum** also drops 8.82% over the same ten frames.

| Held dynamic | Selected outer offsets in cents, A5 / E6 / D7 | Envelope error change | Whole-note error change |
|---|---|---:|---:|
| pp | ±1.30 / ±1.70 / ±0.35 | −29.03% | −0.94% |
| mf | ±1.15 / ±1.70 / ±0.45 | −29.35% | +14.83% |
| ff | ±0.55 / ±1.85 / ±0.30 | −34.39% | +16.27% |

Soft D7 is the only whole-note improvement (−7.60%). Moving the
two wires from ±0.85 to ±0.35 cents delays the first idealized
cancellation from 214 to about 520 ms. Between the 213 and 341 ms
frames, the fundamental now falls **11.95 dB**. It previously rose
10.38 dB. The recording falls **8.29 dB**. This brings down the middle
five frames' error by 34.44% while the first five get 35.73% worse.
Low attack energy is still missing.

Across the treble keys the first five frames get 14.96% worse,
frames 6–10 get 1.49% worse and the last twelve get 10.65% worse.
The whole-note regression occurs in both Modal (+8.28%) and DWG
(+9.51%). Pooling energy before computing error reduces the overall
regression to 1.34%. Quiet frames amplify the penalty. The result
illustrates why fitting a short fundamental envelope alone cannot
establish the actual wire pitches.

## Bass inertia

| Held dynamic | Training choice of δ | Training cost change | Held whole-note error change |
|---|---:|---:|---:|
| pp | −0.04 | −0.08% | +2.42% |
| mf | +0.12 | −1.06% | +1.07% |
| ff | +0.10 | −0.53% | +2.35% |

Only mf E1 improves. Holding out pp removes the very strikes that
favour a higher ratio. As a sensitivity check, the largest positive
change in the grid, δ = +0.12, helps all five pp strikes (−6.83%
mean error) but increases mf error by 1.07% and ff error by 2.82%.
Every positive step in the grid shows this same trade-off on average.
There is no support here for increasing mass to fix soft strikes across
the register. The relation between nominal dynamic and launch speed
remains a possible confound.

## What is actually in D7?

The recorded fundamental looks different in each microphone. The two
strongest peaks in the sum of channel powers stay separated in three
overlapping analysis windows. The fitted centre frequency is 2,376.62 Hz.

| Strike | Strongest left, first 400 ms | Strongest right, first 400 ms | Pooled peak spacing, 400 / 600 / 800 ms |
|---|---:|---:|---:|
| pp | 2,367.6 Hz | 2,376.5 Hz | 8.7 / 8.9 / 8.6 Hz |
| mf | 2,367.7 Hz | 2,377.1 Hz | 10.3 / 10.9 / 10.5 Hz |
| ff | 2,366.2 Hz | 2,376.5 Hz | 10.8 / 11.0 / 10.7 Hz |

Each window starts at the same analysis crop as the [geometry
study](contact-geometry.md). Take the strongest local maxima within
35 Hz of 2,370 Hz after Hann windowing. Zero padding gives 0.1 Hz
grid spacing. The actual resolution is coarser and decay further
limits it. The windows overlap and the end of soft D7 approaches
background level. These peaks do not identify individual wires.

The two-wire pp reference has a 2.33 Hz separation and both peaks
of a symmetric ±3 cent pair would lie between 2,372.5 and 2,380.7 Hz.
Even the widest trial therefore misses the lower recorded peak as a
nominal string frequency. Changing symmetric spacing also cannot
give each microphone a different mix of components. The peak analysis
is independent of the fitting objective.

## Protocol

Rerun the [joint calibration](contact-validation.md) separately on
each six-key panel with pp, mf and ff held out in turn. The held
dynamic stays out of the 81-key stiffness calculation, board fit,
mechanical recheck and all three parameter choices. Each trial starts
from that calibrated state. A trial changes one quantity for both
training strikes and the held strike in both solvers. Ties retain the
reference when it shares the minimum. The three experiments run
independently. The four middle keys serve as unchanged controls.

- **Force radiation.** Tap the sum of the forces on all wires during
  hammer contact. Feed it through the fitted board's eight damped modes
  and broadband filtering, with zero direct term. Add this output to
  the normal radiated signal before normalization. Test zero and powers
  of two from 2⁻¹² through 1 for the force-to-velocity gain. Choose one
  gain across A5, E6 and D7 per fold by mean microphone-power spectral
  error in the first two frames. The path models an observation of force.
  It adds no feedback to contact, separate key action dynamics or sampled
  transient. Its gain is an effective transfer coefficient and the
  radiation output has no absolute energy calibration.
- **Unison spacing.** For the same three keys, fit each unison's
  symmetric outer offsets from 0 to ±3 cents in 0.05-cent increments.
  Keep the fitted number of wires, centre pitch, bridge, damping and
  hammer fixed. For each of ten frames take the norm of the magnitudes
  within 60 Hz of the fundamental. Divide this trajectory by the norm
  of its first two entries. Minimize relative Euclidean distance to the
  recorded trajectory from channel power. This separates fundamental
  amplitude from the low attack. Steady decay still contributes.
- **Bass inertia.** Use hammer mass in grams equal to
  `8 × (260 / f)^(0.15 + δ)` and fixed total wire mass in grams
  `12 × (260 / f)^0.65`, with frequency `f` in Hz. Fit one δ from
  −0.12 to +0.12 in 0.02 steps across E1, A1, E♭2, E2 and G2.
  All slopes keep both masses increasing toward the bass and preserve
  the ratio at 260 Hz. Choose by mean balanced mono training cost.
  The fixed launch curve means changing hammer mass also changes
  initial energy. The recordings provide no absolute velocity calibration.

The primary held error averages the 22 frame errors in the first
second, then both microphone views, both solvers and the relevant
recordings equally. All spectra use the study's first-200-ms level
normalization. A lower error is better. The two solvers share a fit.
Each key has just one recording per dynamic and these keys motivated
the hypotheses. Treat the results as exploratory.

The reduction checks all 1,746 predictions for a complete trial grid,
finite measurements and consistent hammer impulse. All 72 unchanged
predictions reproduce the previous geometry study. Both panels match
the original input fingerprint and board settings.

## Reproduce

The first command reads the archived table with the standard library.
The full study requires the Iowa recordings, FFmpeg. For a
split cache append the central directory to both prediction commands.
Use a fresh scratch directory for the numerical spectra.

```sh
study=internal/study/prediction
go run ./cmd/studies prediction contact-mechanisms
work=$(mktemp -d)
go build -o "$work/prediction" "./$study"
"$work/prediction" -contact-mechanisms -steinway "$IOWA_DIR" > "$work/original.jsonl" 2> "$work/original.log"
"$work/prediction" -contact-mechanisms -contact-validation -steinway "$IOWA_DIR" > "$work/fresh.jsonl" 2> "$work/fresh.log"
go run ./cmd/studies prediction contact-mechanisms --work "$work" --iowa "$IOWA_DIR"
go test -count=1 "./$study/..."
```

[Physical trials](../../internal/study/prediction/physical/mechanisms.go) ·
[Calibration and losses](../../internal/study/prediction/geometry.go) ·
[Analysis](../../internal/study/prediction/summary/geometry.go) ·
[Measurements](../../internal/study/prediction/contact-mechanisms.csv)
