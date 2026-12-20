# Steinway B · one scale, spatial radiation and a moving bridge

**20 December 2026.** The factory string layout and a single spatial
response per training split outperform the earlier four-panel
[research reference](bridge-loop.md). The best accepted two-solver fit
reached **0.38074** from **0.40196**. The stricter test of removing
entire positions from the radiation fit exposed weak spatial prediction.
The fully coupled mechanism is a separate, single-solver experiment.
Playback and the public instrument banks are unchanged.

[Run ledger](../../internal/study/prediction/field-study/field-ledger.csv) ·
[Individual predictions](../../internal/study/prediction/field-study/field-scores.csv) ·
[Position transfer](../../internal/study/prediction/field-study/transfer.csv) ·
[Treble](../../internal/study/prediction/field-study/treble.csv) ·
[Coupled motion](../../internal/study/prediction/field-study/body.csv)

## What is being predicted?

Each of 24 development keys has a soft, medium and loud strike. Withhold
one dynamic across the keyboard, fit the other two, then change which
dynamic is withheld. Both Modal and DWG render from the same mechanisms
and launch law. Each one-second distance averages the normalized mono
and stereo-power distances. Attack and sustain columns use the mono
view. The register summaries cover 8 bass keys, 10 middle keys and
6 treble keys. The [original protocol](../../internal/study/prediction/campaign.md)
describes the masks and measurements.

A single piano should have the same number of strings when played at
every velocity. We now also enforce that count across the three fits.
There are still three calibrations for cross-validation. They are never
mixed at playback. Development data influence the hypotheses and the
choice of branch. The eight reserved keys remain closed. No result here
establishes listening quality, absolute level or performance on an
unseen instrument.

## Is a fixed scale too restrictive?

The [factory evidence](steinway-scale.md) supports 8 singles, 12 doubles
and 68 triples on the Model B. The [test](../../internal/study/prediction/field_scale_test.go)
starts from round 43. All arms retain its panel responses, nominal
frequency and stretch. Where a count changes, clear the gap offsets and
asymmetry, reset a new unison to 0.85 cents if starting with a single
wire, and clear unison-only parameters on singles. Then use the same
two search paths of 48 steps followed by 96 additional steps per path.
The inherited arm freezes each count as found, even when it differs
across folds.

| Layout | Start | 48 steps | 144 steps | Median pitch, cents | Median decay, dB |
|---|---:|---:|---:|---:|---:|
| Inherited | 0.40196 | 0.40203 | 0.40144 | 1.99 | 1.09 |
| Generic breaks at MIDI 40 and 70 | 0.45580 | 0.41130 | 0.40530 | 1.94 | 1.07 |
| Factory breaks at MIDI 29 and 41 | 0.46334 | 0.41117 | 0.40335 | 1.96 | 1.04 |

The factory prior cost 0.00191 against the equally refitted inherited
layout. It also removes a source of ambiguity when wire parameters
compensate for other errors. The experiment cannot confirm the exact
construction of the Iowa instrument.

## How should strings excite one body?

Keep the factory mechanics at 144 steps. Average the broadband filter
and original eight-mode parameters per withheld dynamic, as in the
[earlier spatial comparison](bridge-loop.md#one-soundboard-across-the-keyboard).
Keep the same 80 additional resonances. The signed gain of each mode
interpolates linearly between adjacent control points. Fit all points
together from zero with 92 projected Adam iterations and a penalty of
0.00002 times the mean squared vector norm. Every position uses the
same resonance frequencies and decay times. This models how motion
reaches the microphones. The later moving-support test also changes
string motion itself.

The [geometry comparison](../../internal/study/prediction/field_geometry_test.go)
uses three coordinates. **Line** runs from MIDI 25 to 101.
**Split** runs separately over MIDI 25–40 and 41–101. **Arc** retains
the break and replaces key number with an approximate cumulative
distance derived from a [speaking-length chart](steinway-scale.md#estimating-a-coordinate-from-speaking-length).
The two-region variants allocate 2, 3 or 4 points to bass for totals
of 4, 8 or 12 respectively. The chart provides an approximate prior.
The positions of the actual bridge pins are unknown.

| Points | Line | Split | Arc | Line + impact | Split + impact | Arc + impact |
|---:|---:|---:|---:|---:|---:|---:|
| 4 | 0.42359 | 0.41504 | 0.41358 | — | — | — |
| 8 | 0.40345 | 0.40017 | 0.39952 | 0.39959 | 0.39511 | 0.39425 |
| 12 | 0.39728 | 0.39496 | 0.39464 | 0.39401 | 0.39154 | 0.38980 |

Separating the landing regions helped at every tested size. At four
points, bass fell from 0.46016 to 0.43327 with the split and 0.43225
with the chart. The smaller gain from the chart should be interpreted
cautiously. With twelve points and the impact path there are 1,344
adjustable signed gains per training fold, plus the common base. The
number of spatial observations is small for that flexibility.

### What happens between calibrated positions?

The [position test](../../internal/study/prediction/field_transfer_test.go)
omits every third development key in ascending order, rotating the
omission three times. For each velocity split fit only the 80-mode
field on 16 keys and predict the withheld dynamic at the eight omitted
positions. Do this before adding impact modes. The mechanics and common
broadband parameters already used training strikes from all keys.
This isolates the sensitivity of the spatial fit. It is an easier test
than predicting a completely unknown instrument position from scratch.

| Response | All positions in fit | Position omitted |
|---|---:|---:|
| Arc, 4 points | 0.41358 | 0.54229 |
| Arc, 8 points | 0.39952 | 0.54724 |
| Arc, 12 points | 0.39464 | 0.56070 |
| Line, 12 points | 0.39728 | 0.54371 |
| Arc, 12 points, smoothing 0.0002 | 0.39724 | 0.54205 |
| Arc, 12 points, smoothing 0.002 | 0.40706 | 0.53411 |

[Smoothing](../../internal/study/prediction/radiation/field.go) adds
the given weight times the average squared difference of adjacent gain
vectors within a bridge region. No penalty acts across the break.
A flexible field can follow the known positions closely while behaving
poorly at their neighbours. MIDI 53 rose from 0.330 to 1.228 in the
unsmoothed twelve-point arc test. Fewer control points helped this
transfer test in aggregate. The fitted spatial gains should not be
treated as a measured mode map of the full keyboard.

## Which part of the treble was missing?

The [recording analysis](treble-body.md) found a strong transient below
700 Hz even on D7 and F7. A weaker and slower component improved
prediction of the low band's decay on all six omitted treble keys.
To test this in synthesis, use the actual simulated hammer force to
drive causal velocity modes. This proxy for impact-related radiation
does not identify the originating mechanical part. There is no stored
excitation, fitted audio residual or velocity-layer interpolation.

The first [controls](../../internal/study/prediction/field_impact_test.go)
freeze the factory-144 **panel** responses. The additional path uses
eight spatial points on the split coordinate. It inherits the local
broadband filter. Fit its gains from zero in 64 steps, using the same
penalty and ±3 bounds as for the bridge bank. The force multiplier of
15 sets the scale before this projection. The short family contains
16 logarithmically spaced resonances between 160 and 800 Hz, excluding
the upper endpoint, each with a 0.37 s decay to −60 dB. The second
family repeats the frequencies with a longer decay unless stated
otherwise.

| Added response | Whole panel | Soft D7 and F7 |
|---|---:|---:|
| None | 0.40335 | 0.89959 |
| Short only | 0.40113 | 0.87810 |
| Twice the frequency density, short only | 0.40049 | 0.87110 |
| Short + 0.85 s | 0.39926 | 0.84000 |
| Short + 1.1 s | 0.39876 | 0.82481 |
| Short + 1.4 s | 0.39828 | 0.81227 |
| Short + 1.8 s | 0.39987 | 0.80857 |
| Longer toward low frequencies | 0.39923 | 0.80858 |
| Longer toward high frequencies | 0.39915 | 0.82461 |

The two slopes multiply 1.4 s by `(360 / frequency)^±0.85`, bounded
to 0.5–2 s. The last seven rows use the same number of fitted gains.
A 1.4 s second decay performed best on the full panel. On this path
only, scaling the computed force by the launch-speed ratio relative to
MIDI 80 raised to −0.5 or −0.9 gave 0.39863 and 0.40313. The simulated
force already responds nonlinearly to launch speed. The shallow growth
of recorded low-band power relative to the fundamental gave no clear
benefit from extra compression.

The combined comparisons above repeat the two-rate fit on top of each
**shared** response, with both paths using the same positions and the
same common filter. The later loop refines them jointly.

### Interventions on step 7

The [interventions](../../internal/study/prediction/field_detail_test.go)
hold every other setting fixed. Different changes can recover the same
part of the score, so their effects cannot be summed.

| Removed | Distance | Mono attack | Mono sustain |
|---|---:|---:|---:|
| Nothing | 0.38074 | 0.39491 | 0.40174 |
| Short impact modes | 0.38468 | 0.41968 | 0.40476 |
| Long impact modes | 0.38698 | 0.40940 | 0.40865 |
| Both impact families | 0.39024 | 0.42916 | 0.41172 |
| Unequal hammer gaps | 0.38892 | 0.40266 | 0.40840 |
| Differential wire loss | 0.39516 | 0.39496 | 0.42000 |
| Asymmetric detuning | 0.41057 | 0.39493 | 0.43575 |
| Common dissipative bridge load | 0.53774 | 0.39441 | 0.59843 |

On soft D7 and F7 the stereo-power error attributable to frequencies
below 1.2 kHz fell from 0.592 and 0.535 at round 43 to 0.452 and 0.406.
The fundamental contributions rose from 0.073 and 0.125 to 0.112 and
0.140. These values use the additive decomposition from the
[earlier analysis](bridge-loop.md#where-does-the-soft-treble-still-differ).

After matching attack RMS, low-band levels in frames 5–11 moved from
24.0 and 26.6 dB below the target to 3.5 and 2.3 dB below. The largest
10 ms energy shares remained 81% and 76% against 40% and 37% recorded.
Removing the entire impact response raised the shares to 95% and 93%.
This is progress in the middle of the note, with a large remaining
onset error. Very late frames approach the recording background.

### Is a separate hammer drive necessary?

After observing the concentration of energy at onset, delay only the
additional path. Refit it from zero on the fixed twelve-point arc.
Holding the 32 frequencies and decay times constant, also try the
computed bridge reaction as input. The scale changes the feasible gain
range and the size of the regularization penalty for the same output.
It also changes the optimizer's effective step size.

| Drive | Multiplier | Delay | Whole note | Mono attack |
|---|---:|---:|---:|---:|
| Hammer | 15 | 0 ms | 0.38980 | 0.41024 |
| Hammer | 15 | 4 ms | 0.38928 | 0.40924 |
| Hammer | 15 | 12 ms | 0.38971 | 0.41453 |
| Hammer | 15 | 24 ms | 0.39024 | 0.41722 |
| Hammer | 15 | 40 ms | 0.39049 | 0.41604 |
| Bridge | 1.5 | 0 ms | 0.38857 | 0.41058 |
| Bridge | 15 | 0 ms | 0.39078 | 0.42109 |
| Bridge | 150 | 0 ms | 0.39464 | 0.42894 |

The best delay gained 0.13% and the soft D7 onset remained too concentrated.
The largest bridge multiplier retained the zero-gain starting point.
The dependence on scale makes a mechanical interpretation unsafe.

Repeat after step 7, removing its impact gains and refitting only those
32 modes per point with the same 64 steps. At multipliers 1.5 and 15,
the hammer gave 0.38227 and 0.38059, the bridge 0.38163 and 0.40036.
The best versions are separated by only 0.27%. The evidence supports a
second decay family much more clearly than a separate physical origin
for its drive. A bridge-only path remains plausible.

## How did the search choose the reference?

The [controller](../../internal/study/prediction/field_loop_test.go)
compares all three geometries at eight and twelve positions with and
without the two-rate impact path. It selects a single complete result
passing the safety and regression checks. At each step the search
can continue from smaller gains, while a new reference must also
satisfy the [promotion rules](../../internal/study/prediction/campaign_metrics_test.go)
against both round 43 and the last accepted field. This requires at
least 1% improvement and wins on at least 13 of 24 keys. The archived
ledger always lists wins and guards relative to round 43.

| Stage | Training | Withheld | Key wins vs 43 | Key wins vs previous reference |
|---|---:|---:|---:|---:|
| Round 43 | 0.33113 | 0.40196 | — | — |
| Twelve-point arc + impact | 0.31584 | 0.38980 | 19 | 19 |
| Step 2, mechanics followed by joint radiation | 0.31171 | 0.38554 | 21 | 17 |
| Step 7, strike search | 0.30635 | 0.38074 | 20 | 17 |
| Step 12, best raw score | 0.30435 | 0.37952 | 20 | 16 |

Each cycle uses two 48-step mechanical paths, 64 radiation iterations,
two 56-step paths targeting attack or decay, then two 80-step paths and
48 more radiation iterations. The third step follows the weaker window
and reverses that choice every other cycle. String count, nominal pitch,
stretch and launch curve stay fixed. Gains, contact, losses, wire
offsets and bridge parameters move. The selected positions and all
response coefficients must reproduce a common field in every fold.
The goal, six consecutive unsuccessful promotions or 24 steps stop the
loop. It stopped at step 13 after six misses. Step 12 gained 0.32%
over step 7. Across the 70 two-solver comparisons, controls included,
there were 639,072 training renders and 10,080 withheld predictions.
The 13 adaptive steps account for 356,832 of those training renders.

Relative to round 43, step 7 reduced overall distance by 5.28%, mono
attack distance by 10.82% and mono sustain distance by 5.43%. Four
key means regressed, at MIDI 28, 62, 84 and 93. The largest increase
was 0.01001 at C6. The mean is still 34.3% away from 0.25 measured as
the reduction required from the accepted result.

## Does actual two-way motion help?

The [new coupled solver](board-coupling.md) integrates a nonlinear
hammer, unequal contact gaps, multiple wires and a moving support
in one passive mechanical system. Twenty-four active key positions
give 64 wires on the development grid. Each simulation starts at rest
and strikes one key. The other 23 can be connected. Eight shared
modes use the study's original frequencies. Mode number `j` starting
at one has spatial weight `sin(π j x)` with
`x = 0.1 + 0.8 (key − 25) / 76`. This intentionally simple mechanical
shape differs from the fitted spatial radiation. The effective modal
masses are sensitivity parameters, not measurements of the instrument.

All coupled scores use 72 predictions from this one new solver. They
are ineligible for promotion in the paired Modal and DWG loop. The
[mechanical diagnostics](../../internal/study/prediction/field_loading_test.go)
report two readouts. **Support** uses the struck group’s transverse
force estimate including the moving slope, with the inherited acoustic
path. **Plus velocity** adds a single set of eight signed coefficients
per fold for the board velocities, fitted over both training dynamics
in 80 steps. Velocities are multiplied by 1,000 times the assumed
modal mass to condition the fit. There is no velocity path for a rigid
support. A muted receiver adds 120 per second to its modal amplitude
loss. Free receivers retain their normal decay.

### Control the loss before drawing conclusions

Use the eight-point split calibration without impact, whose original
two-solver score was 0.40017. The optional broadband load retains
the fitted one-pole loss on common wire motion. These figures are for
the support readout before retuning.

| Mechanical setup | No common loss | With common loss |
|---|---:|---:|
| Rigid support | 0.55087 | 0.39843 |
| Only the struck unison, 2.56 kg | 0.66271 | 0.47929 |
| Other unisons free, 2.56 kg | 0.64650 | 0.47676 |
| Other unisons muted, 2.56 kg | 0.65590 | 0.48556 |
| Other unisons muted, 10.24 kg | 0.57198 | 0.42592 |
| Other unisons muted, 40.96 kg | — | 0.41025 |

The eight moving modes alone do not account for the original
dissipation. Disabling the old common loss caused much of the initial
error. Retaining it can also count some loss twice. It remains an
effective broadband approximation. With the load active, lighter
modes move further, detune the strings and increase error. The
damping state matters greatly to energy stored in distant wires,
but very little of that energy necessarily reaches the microphones.

### Recalibrate with a moving support

Start from step 2 of the field loop. Keep the two-rate response and
common loss. For a first estimate of the tuning shift, evaluate the
in-phase compliance of the unloaded board at the string fundamental.
The [calculation](../../internal/study/prediction/field_retune_test.go)
uses the group mass divided by π² times the sum over body modes of
the squared shape divided by modal mass, weighted by
`d / (d² + l²)`, where `d = (f_body/f_string)² − 1` and
`l = loss / (π f_string)`. This estimates the compensating fractional
frequency change of an in-phase unison to first order. Convert to cents
and cap at ±12. The correction preserves the bending term
`B f₁² / (1 + B)`. Group mass still uses the study's nominal
frequency-dependent estimate, so a change in frequency also slightly
changes that estimate.

At 10.24 kg, this lowered median pitch error from 2.52 to 2.19 cents,
while distance rose from 0.41442 to 0.41697. At 2.56 kg pitch improved
from 3.82 to 2.19 cents and distance worsened from 0.46813 to 0.47724.
The strongest fundamental peak and the complete spectrum gave different
answers.

Instead, search both training strikes using the new contact integrator
with the struck unison alone on the board. First compare the starting
point with shifts of ±0.75, ±2, ±5 and ±10 cents. Continue with 40
more mechanical and finer tuning proposals. The rigid control uses
the same search stream and contact integrator. Hammer mass bounds are
anchored to the original nominal frequency. An initial run inadvertently
moved these bounds during tuning. The post-fit check rejected that run
and the corrected study was repeated.

| Modal mass | Initial | Eight pitch trials | 48 trials | Connect 23 muted keys | Connect 23 free keys |
|---|---:|---:|---:|---:|---:|
| Rigid control | 0.38374 | — | 0.37771 | — | — |
| 2.56 kg | 0.46813 | 0.46020 | 0.42551 | 0.43213 | 0.43211 |
| 10.24 kg | 0.41442 | 0.40636 | 0.39625 | 0.39413 | 0.39464 |
| 40.96 kg | 0.39682 | — | 0.38257 | 0.38230 | 0.38231 |

These are support scores. Adding fitted body velocities to the 10.24 kg
fit gave 0.39284 muted and 0.39305 free. These similar numbers hide
[large differences in stored energy](board-coupling.md). The piano
was recorded one note at a time. These tests cannot establish the
right amount of sympathetic resonance under pedal.

### Fit the sound radiation with the moving body connected

Use the same 48-trial mechanisms. Now train the 112 radiation gains
at each of the 12 positions for 64 more iterations, starting with
the step 2 coefficients. Connect the other 23 muted unisons during
both training and evaluation. Give the rigid solver the same refit.
Every prediction still uses the two training dynamics only. The table
gives pitch and decay for the support readout.

| Modal mass | Support | Plus velocity | Pitch, cents | Decay, dB |
|---|---:|---:|---:|---:|
| Rigid control | 0.37618 | — | 2.00 | 1.02 |
| 2.56 kg | 0.42221 | 0.42256 | 3.23 | 1.09 |
| 10.24 kg | 0.38778 | 0.38768 | 2.59 | 1.06 |
| 40.96 kg | 0.37897 | 0.37900 | 2.47 | 1.02 |

The weakest tested moving coupling cost **0.74%** in mean distance
against the rigid control. It improved 14 of 24 key means, with
slightly lower bass error and higher middle and treble errors.
The additional velocity coefficients contributed little. The trend
toward heavier effective masses does not identify a physical mass.
Increasing mass at fixed shape also reduces feedback. The fit may
prefer to keep the effective dissipation and suppress most of the
new moving path.

The [body table](../../internal/study/prediction/field-study/body.csv)
contains 34 groups. The largest observed work residual across its
hammer, mechanical and combined checks was 1.61 × 10⁻¹² J. The
contact check runs every sample, the other checks every 10 ms. For
rigid rows with no radiation fit, a zero training residual means the
training run was skipped. Support and velocity rows share one physical
trajectory. This is a separate energy test from the three-rate repeated
strikes used to assess the two-solver reference.

## What to keep

Use step 7 for future comparisons of both isolated solvers. Keep the
coupled mechanism as a research path. It can transfer real mechanical
energy without a recording-specific excitation. The data so far
favour weak feedback for isolated notes. The priority for the physical
model is an independent constraint on bridge mobility and damping.
A measured bridge response or recordings with controlled damper states
would distinguish weak transfer from excessive microphone compensation.
The position-omission results argue against extending unconstrained
radiation gains across all 88 keys.

## Reproduction

The [report checker](../../internal/study/prediction/calreport/field.go)
uses only the standard library, the numerical archive and the earlier
round 43 scores. It reconstructs the adaptive choices and checks
the paired observations, energy balances and spatial splits.

```sh
study=internal/study/prediction
go run ./cmd/studies prediction field-report verify "$study/field-study"
go test -count=1 "./$study" "./$study/radiation" "./$study/coupling"
```

For a new calibration start with a fresh private directory containing
only `input.gob` and `round-43.json` from the [previous loop](bridge-loop.md#reproduction).
Put the binary and every checkpoint outside the repository. Run these
steps in order on the original architecture. A computer with ample RAM
is useful for the 96-strike spatial gradients.

```sh
export FIELD_RUN="$work" GOMAXPROCS=78 GOMEMLIMIT=60GiB GOGC=120
CGO_ENABLED=0 go test -c -o "$work/field.test" "./$study"
for stage in Scale Compare Impact Rates Combined Loop Transfer Smooth \
             Loading Damping Retune Matched Radiation Arrival Drive Ablate Detail
do
  "$work/field.test" -test.v -test.timeout=4h -test.run="^TestField${stage}$" || exit 1
done
go run ./cmd/studies prediction field-report export "$work" "$work/measures"
```

The moving-body and intervention controls refer to the specific
promotions at steps 2 and 7 in this run. Verify that branch before
reusing the controls on another platform. To replay from stored field
checkpoints, run the relevant stage with `FIELD_REPLAY=1`. The
`TestFieldReplay` diagnostic with `FIELD_CHECK='smooth-*'` checks the
smoothed full fits without repeating spatial omissions. Timings are
excluded from the numerical comparison. The first six impact trials
originally recomputed the force during fitting. Their archived render
counts include this second pass. The current implementation shares
the trace and the dual-rate control reproduces the same scores.

The [scale sources](steinway-scale.md), [recording analysis](treble-body.md)
and [energy controls](board-coupling.md) document their own assumptions
and checks. No recordings, impulse responses, model coefficients or
private checkpoints are included in the numerical archive.
