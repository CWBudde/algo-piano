# Steinway B · calibrating a moving bridge

**20 December 2026.** A string moves the bridge it rests on. That movement
changes the pitch and decay of the string in return. Here we ask whether
we can predict the recorded strikes with a credible amount of movement.
Fitting the radiated sound alone cannot tell us this.

[Measurements](../../internal/study/prediction/mobility-study/summary.csv) ·
[Key and velocity scores](../../internal/study/prediction/mobility-study/scores.csv) ·
[Matched comparisons](../../internal/study/prediction/mobility-study/comparisons.csv) ·
[Bridge evidence](bridge-evidence.md) · [Solver and string masses](board-efficiency.md) ·
[Independent microphone test](plath-treble.md) · [Position transfer](bridge-spatial.md)

The most useful combination was the gauge-based moving plate with a
constraint on changes between adjacent strikes. It scored **0.37023**
and kept all 7,992 tested steps from velocity 16 through 127 below
3 dB in both the output band and broadband attack. Much softer strikes
remain a problem. The [velocity study](bridge-touch.md) explains the
constraint and the [conclusion](#what-to-retain) compares controls.

## Reading the numbers

All moving and rigid conditions use the **same single coupled solver**.
The [two-solver reference](steinway-field.md) stays at 0.38074. A result
here cannot replace it. Each test withholds one dynamic across 24 keys,
trains on the other two, and rotates the omission. The 72 predictions
compare one second of simulated motion with two views of the same
recording, mono and stereo power. The score is their mean normalized
spectral distance. Smaller is better. A score of 0.38 does not mean
38% of the sound is missing. This experiment does not score playback
loudness, repeated strikes, speed of live rendering or listening quality.

All arms start at step 7 of the earlier development study unless specified.
It already used the 24 keys for model selection. All follow-ups here also
use those development results to choose hypotheses. The eight reserved
keys remain closed. No individual dynamic recording, spectrum or correction
is played back by the mechanical model. In particular, three fits per key
are solely for cross-validation. They are never blended in a strike.

## How much does the bridge move?

A sinusoidal force applied at a bridge pin produces a velocity at that
pin. Their complex ratio is mobility. Its real part, conductance, governs
average energy loss into the support. Its imaginary part changes tuning.
A force can create a large velocity with little net work. The
[physical sources](bridge-evidence.md) give several useful constraints,
but no measured complex response of the Iowa Model B.

We built a [plate approximation](../../internal/study/prediction/mobility_plate_test.go).
It uses the following assumptions.

* Interpolate the 15 measured landing locations of a different concert
  grand separately within the bass and long bridge. Divide x by 165 cm
  and y by 250 cm. These dimensions define a proxy rectangle.
* Use signed shapes `2 sin(mπx) sin(nπy)` for positive integer indices
  up to 24. Sort by `a(m+½)² + (n+½)²/a`, with effective aspect 1.43.
  This is an ordering approximation. The sine shapes are simply supported
  and the added half order in the ranking is a boundary assumption.
* Place 80 low modes starting at 76 Hz, at mean spacing 1/0.057 Hz.
  Blend 60% uniform spacing with 40% of the ordered plate values scaled
  to span the same interval. The first three are about 76, 99 and 122 Hz.
  The last is near 1.46 kHz. Set each amplitude decay rate to 2πf × 0.012.
* Above that grid, 24 broad sections each span one seventh of an octave
  with damping ratio 0.085. They approximate the high-frequency load.
  This continuation does not resolve waves between individual ribs.
* At frequency f in Hz use the approximate impedance trend
  `380 + 1020 √(f/1000)` in kg/s. Divide by four times each section's
  width in Hz to obtain its starting effective mass. For the main
  comparison multiply **all** masses by the same factor to match a mean
  absolute mobility of 0.66 mm/s per N. Average the unloaded magnitude at
  the 77 integer positions from MIDI 25 to 101 and 950 equally spaced
  frequencies from 50.5 to 999.5 Hz. No string recording enters this
  normalization. It includes geometrical positions between measured notes.

The chosen mean comes from a strung concert grand with unspecified averaging.
We apply it to a bare numerical support. That is a scale assumption.
In this approximation normalization increases the modal masses by a factor
of 2.35. It leaves the geometric mean magnitude around **5–6 dB below**
the Model B geometry prediction in several bands. On the 24 development
positions the values at 400, 1,000 and 3,000 Hz are 0.468, 0.398 and
0.228 mm/s per N in one-third-octave bands. The predicted values are
0.926, 0.703 and 0.464. We kept both scales as controls.

### How much loading comes from the strings themselves?

The [frequency-domain check](../../internal/study/prediction/mobility_impedance_test.go)
uses the same prewarped frequencies, kinetic cross masses and endpoint
stiffness as the time solver. Eliminate the sine coordinates at each
frequency to get the input impedance Z of each string group. Add each
load to the bare reciprocal matrix Y by subtracting
`Y[:,i] Zᵢ Y[i,:] / (1 + Zᵢ Y[i,i])`. A separate test checks the
matrix residual. All unisons here use gauge-based masses, the original
step 7 string calibration and no extra common loss. No hammer touches
the strings. In the muted case add 120 s⁻¹ of amplitude damping to
every partial. The [measurements](../../internal/study/prediction/mobility-diagnostics/admittance.csv)
use band 0 for 50–1,000 Hz. Other bands give the centre frequency in Hz.

| Support, medium withheld | Bare magnitude | 24 free unisons | 24 muted unisons | Bare conductance |
|---|---:|---:|---:|---:|
| Eight original modes, 40.96 kg | 0.0582 | 0.0577 | 0.0577 | 0.0214 |
| Plate | 0.6620 | 0.6516 | 0.6434 | 0.4636 |
| Plate without magnitude normalization | 1.5565 | 1.5085 | 1.4650 | 1.0901 |
| Fitted geometry below | 0.6618 | 0.6500 | 0.6388 | 0.4296 |

All entries are mm/s per N. The earlier eight-mode control moved about
one-eleventh as much as the main plate. The effect of 24 muted unisons
on its dense counterpart's mean was only 2.8%. Loading can still matter
a great deal near individual resonances. The model omits 64 keys, duplex
segments, downbearing and changes in board stress during stringing.

## Initial tests without changing the strings

Hold the inherited radiation field, power-law masses and mechanics fixed.
Only the struck unison is present. The additional common loss uses the
earlier passive one-pole load. The two columns turn it on and off without
retuning any loss parameter.

| Support | Common loss on | Off |
|---|---:|---:|
| Rigid | 0.37952 | 0.53607 |
| Eight original modes | 0.39329 | 0.53324 |
| Main plate | 0.49384 | 0.51054 |
| Stop at 80 low modes | 0.47537 | 0.51374 |
| Low modes damped at 0.6% | 0.46738 | 0.51639 |
| Low modes damped at 2.4% | 0.52154 | 0.51441 |
| Aspect 1.09 | 0.52232 | 0.51819 |
| Aspect 1.82 | 0.50103 | 0.49065 |
| Half mobility | 0.43767 | 0.48431 |
| Quarter mobility | 0.40184 | 0.48104 |
| Unnormalized plate | 0.58592 | 0.58008 |

The inherited calibration relies on its effective loss. Adding an
appreciable conductor without allowing the strings to adapt is costly.
Turning off that loss helped treble on the main plate, 0.7410 to 0.7052,
but hurt the middle, 0.4111 to 0.4521. Thus the frozen comparison alone
cannot tell us which mechanism should dissipate energy.

## Retune the physical instrument

The [mechanical optimizer](../../internal/study/prediction/mobility_fit_test.go)
runs 64, 128 and 256 further proposals per key and training split.
The first eight change the unloaded tuning by ±2, ±5, ±10 and ±0.75
cents. Continue with fine tension changes every fifth proposal, with
other moves covering contact, losses, wire heights and detuning. Tension
moves stay within ±12 cents of step 7 and preserve the centre bending
term. Each stage shrinks move widths by about 16×. The wire count,
launch law and acoustic field stay fixed. Search uses the struck group
alone with full hammer and moving support. FFT convolution reuses the
simulated acoustic response. Direct time-domain rescoring must match
training to 10⁻⁹. No-op proposals contribute no render to the ledger.

The [string gauge reconstruction](board-efficiency.md) changes the total
speaking mass of F7 from about 2.56 to 0.90 g. At a given mobility the
first-order common decay contribution scales with this mass. The estimate
depends strongly on a short length read from a graph. Below MIDI 41 we
retain the power law at nominal frequency because the windings are unknown.

| Support | Mass | Start | 64 | 192 | 448 | 448 training |
|---|---|---:|---:|---:|---:|---:|
| Rigid | Power law | 0.37952 | 0.37558 | 0.37576 | 0.37291 | 0.29539 |
| Eight original modes | Power law | 0.39329 | 0.37955 | 0.37662 | 0.37531 | 0.29571 |
| Plate | Power law | 0.49384 | 0.43931 | 0.40166 | 0.40017 | 0.32804 |
| Rigid | Gauge | 0.38137 | 0.38267 | 0.38448 | 0.38968 | 0.29626 |
| Plate | Gauge | 0.47223 | 0.42546 | 0.41127 | 0.39354 | 0.32216 |
| Fitted geometry | Gauge | 0.44679 | 0.40436 | 0.39338 | 0.38826 | 0.30930 |

The gauge change improved the plate’s treble mean from 0.539 to 0.500.
In the rigid case it rose from 0.502 to 0.567. On rigid soft E6 alone
the increase was 0.374. Training and withheld errors moved in opposite
directions in that rigid gauge series. The [velocity sweeps](bridge-touch.md)
investigate this failure.

## Can the recordings identify a common plate?

We used the earlier *training fit* as an indirect estimate of the
dissipation the bridge should supply. This [inverse search](../../internal/study/prediction/mobility_inverse_test.go)
has eight global coordinates per fold. First resonance varies by ±8 Hz,
density by ±3.5%, aspect by ±0.4, damping by a factor between 1/√2
and √2. The two bridge coordinate axes can each translate by 3.5% and
stretch by 8% about the centre. All positions share one transformation.
The mean mobility stays fixed.

For each of the first twelve partials with harmonic frequency below
6.8 kHz, estimate a complex rate by multiplying mobility at the stiff
partial frequency f by `4 M (f/n)² sinc²(π f/48000)`, where M is group
mass and n is partial number. Compare it with the original common
load's small-signal rate, ignoring differential weighting. Penalize the
log of one plus squared mismatch with weights 1 for excess conductance,
0.15 for a deficit and 0.18 for reactive mismatch. Average with 1/n
weights within each key, then equally across keys. The asymmetry allows
the passive residual to supply some missing damping.

Start with 192 candidates including the default geometry. Retain the
best 16 and vary the rest by differences of high-ranking candidates
and shrinking Gaussian steps. Run 25 generations per fold. A coarse
10-position, 190-frequency estimate normalizes candidates during search.
Recompute the winning normalization on the full grid. This amounts to
13,248 candidate evaluations across the three splits before rechecks.
The [surrogate](../../internal/study/prediction/mobility-study/inverse.csv)
fell from 0.930 to 0.465, 0.819 to 0.475 and 0.908 to 0.508 for soft,
medium and loud omissions respectively. It is not the recording score.

Every fold selected the minimum allowed damping. With strings and
radiation frozen at their 448-step values, perturb the body and
renormalize it to the same mean mobility. Only the first 80 modes change
in the damping test. The frequency test shifts all 104.

| Support with gauge masses | Unchanged | Frequencies −1% | +1% | Damping ÷√2 | Damping ×√2 |
|---|---:|---:|---:|---:|---:|
| Main plate | 0.39354 | 0.42157 | 0.40269 | 0.40468 | 0.39731 |
| Fitted geometry | 0.38826 | 0.42078 | 0.42719 | 0.39616 | 0.39471 |

The fitted board is sensitive to small changes in where the peaks fall.
The frequency perturbations hurt sustain more than attack. The low loss
limit alone does not explain the result. Narrowing the resonances further
also worsened prediction. Geometry and damping cannot be recovered
uniquely from this criterion.

## Reconnect the 24 unisons

After 448 proposals, strike one unison with 23 others attached to the
same support. All start at rest. The unstruck wires have an added
amplitude decay rate of 120 s⁻¹ to approximate the dampers. Evaluate
the existing acoustic response and then take 64 projected Adam steps
on the same two training motions per position. The response has
12 spatial nodes with 112 real coefficients each. It takes both
bridge reaction and hammer force as inputs. This is still a flexible
fitted radiation model. The same 1,344 gains cover all positions and
strike speeds within a fold. The mechanical state is identical before
and after the acoustic update.

| Support | Mass | Before | After | Median cents | Median decay error, dB |
|---|---|---:|---:|---:|---:|
| Rigid | Power law | 0.37291 | 0.37220 | 2.14 | 0.97 |
| Eight original modes | Power law | 0.37520 | 0.37393 | 2.54 | 0.91 |
| Plate | Power law | 0.40217 | 0.38906 | 2.21 | 1.13 |
| Rigid | Gauge | 0.38968 | 0.38778 | 2.04 | 0.97 |
| Plate | Gauge | 0.39139 | 0.38235 | 2.25 | 1.10 |
| Fitted geometry | Gauge | 0.39278 | 0.38406 | 3.00 | 1.20 |
| Rigid without common loss | Gauge | 0.38681 | 0.38433 | 2.15 | 0.98 |
| Plate without common loss | Gauge | 0.39355 | 0.38454 | 2.10 | 0.98 |

The last two fits disabled the one-pole loss **before** the 448-step
search. The explicit body came within 0.00022 of the matching rigid
control without that loss. This is much closer than simply removing the
load from an instrument calibrated with it. With the loss, the moving
plate led the rigid gauge control by 0.00543 but won only seven keys.
We therefore tested whether more joint fitting changes the conclusion.

## Is the model observing the right quantity?

We changed the output in two ways. The first uses the discrete force
doing work at the moving bridge in place of the usual string slope proxy.
After the same acoustic update, the rigid control changed from 0.37220
to 0.37208, the plate from 0.38906 to 0.38903 and the plate with gauge
masses from 0.38235 to 0.38216. These tiny effects rule out a large gain
from this observation change alone in the tested configuration.

The second [reads the plate motion directly](../../internal/study/prediction/mobility_velocity_test.go).
Each fold has just one real weight per body mode, shared at every
location. The hammer and string forces no longer drive an additional
acoustic field in the first two rows. The last two add the velocity
signal to another output. The reference motion is the power-law plate
at 448 steps. Each variant keeps the inherited broad filters. Velocity
and first difference are scaled to equal gain at each mode's own
frequency before those filters. The new 104 weights use 128 projected
Adam steps, bounds ±3 and penalty 0.00002.

| Observation | Training | Prediction |
|---|---:|---:|
| Velocity | 0.40666 | 0.46647 |
| Acceleration | 0.40704 | 0.46958 |
| Velocity plus filtered string reaction | 0.38243 | 0.44680 |
| Existing acoustic field | 0.31525 | 0.38906 |
| Existing field plus velocity | 0.31329 | 0.38682 |

The simpler readout misses training sound as well as predictions.
It also starts from mechanics adapted to the old output, and a set
of high-frequency sections designed to approximate impedance. This
test cannot determine how well a board with resolved high modes,
a separate action path and joint calibration could radiate.
[Independent paired measurements](plath-treble.md) show how strongly
the pressure envelope can differ from local bridge velocity.

## Longer alternating fits

Start each arm with the connected fit above. Repeat four times. Each
round spends 128 more proposals on each struck group with radiation
fixed, then reconnects the panel and fits radiation again. The sequence
of mechanical moves covers all parameters except wire count, then
ringing and loss parameters, then contact and coupling, then all again.
Every round includes small tension changes. Thus each key and split
gets up to 960 mechanical proposals and five 64-step acoustic updates.
After each round accept the proposed state separately for each omitted
dynamic, only if total connected **training** distance decreases across
its 24 keys. The [selection table](../../internal/study/prediction/mobility-study/selection.csv)
records the chosen state. The last proposal need not win.

| Support and mass | 576 | 704 | 832 | 960 | Training-selected prediction | Cents | Decay, dB |
|---|---:|---:|---:|---:|---:|---:|---:|
| Rigid, power law | 0.37169 | 0.37135 | 0.37102 | 0.37140 | 0.37140 | 2.18 | 0.99 |
| Plate, power law | 0.38172 | 0.38129 | 0.38063 | 0.38039 | 0.38039 | 2.29 | 1.09 |
| Rigid, gauge | 0.39130 | 0.39036 | 0.39098 | 0.39065 | 0.39065 | 2.14 | 0.99 |
| Plate, gauge | 0.37623 | 0.37461 | 0.37368 | 0.37199 | 0.37199 | 2.17 | 1.08 |
| Fitted geometry, gauge | 0.38382 | 0.38387 | 0.38339 | 0.38406 | 0.38340 | 3.03 | 1.27 |

For the fitted geometry the three folds selected rounds 2, 4 and 3.
All other arms selected round 4 for each omission. This explains why
the rigid power-law prediction is slightly worse than its round 3
measurement. The acoustic observations used in selection come from
the two training strikes per position, so an improvement there can
still hurt prediction of the third.

### Which gains are widespread?

Use one observation per key by averaging across its three predictions.
The [paired sensitivity check](../../internal/study/prediction/calreport/pairs.go)
draws 50,000 samples of 24 keys with replacement, seed 20261220. Each
draw uses the same keys for both fits. The ranges below are the central
95% of resampled differences, conditional on the fitted states. Shared
parameters, one instrument, exploratory model selection and the lack
of actual refitting make these descriptive ranges.

* **Longer fitting helped the gauge plate.** From 448 to 960 proposals,
  18 keys improved. Mean change was −0.01035 with resampled range
  [−0.01729, −0.00465]. All four consecutive groups of six keys
  improved. Even excluding the highest four, the gain was 0.00831.
* **Moving the bridge helped mainly in the high treble.** Comparing
  960-step gauge fits, plate minus rigid was −0.01865 on average,
  [−0.04771, +0.00444]. Only ten keys improved and the median change
  was +0.00333. Omitting E6 and A6 left −0.00075. Omitting the top
  four gave +0.00715. These exclusions are post hoc sensitivity checks.
  All keys remain in the main estimate.
* **The mass assumption matters.** With power-law masses the plate lost
  0.00899 on average and won just six keys. Comparing the gauge plate
  against the power-law rigid control gave +0.00060 [−0.01435, +0.01423]
  and eleven wins. That comparison changes both mass and mobility.
  The two descriptions are about equally predictive on this test.

The [continuity experiments](bridge-touch.md) exposed another problem.
While the gauge plate improved its prediction of the three recordings,
the number of output-band jumps over 3 dB increased from 13 to 19
between velocities 16 and 127. Constraining the mechanical response at
960 proposals without further radiation updates produced 0.37000,
2.25 cents and 1.08 dB. Including the raw reaction in the constraint
gave 0.37023, 2.25 cents and 1.08 dB. Both passed the numerical checks
against the two-solver average, with 14 keys improved. These comparisons
use a different integrator. The small change relative to the 960-step
gauge plate alone is below the campaign's 1% improvement criterion.

### What did four more rounds buy?

Continue the gauge plate and the competitive power-law rigid control
from their training-selected states. Repeat the same four rounds for a
total of **1,472** proposals per key and fold and nine 64-step acoustic
updates. This extension deliberately follows the unconstrained paths
to isolate the effect of compute. The continuity experiments above
remain separate branches. All three splits chose round 8 for both
extended arms.

| Support | 960 | 1,088 | 1,216 | 1,344 | 1,472 | Training at 1,472 |
|---|---:|---:|---:|---:|---:|---:|
| Plate, gauge | 0.37199 | 0.37404 | 0.37426 | 0.37234 | 0.37196 | 0.29643 |
| Rigid, power law | 0.37140 | 0.37135 | 0.37136 | 0.37174 | 0.37151 | 0.28949 |

The plate's mean training cost fell by 0.00207 across the extension.
Its prediction improved by just 0.000032, with a paired key range of
[−0.00340, +0.00351]. Its median decay error improved from 1.08 to
0.98 dB. The rigid prediction deteriorated by 0.00011. More rounds of
this search are unlikely to close the gap to 0.25.

## What to retain

Use **Level at 960 proposals** as the candidate for subsequent coupled
tests. The 0.37023 prediction is slightly worse than Balance at 0.37000,
but Level removed its last two output-band steps over 3 dB in the
tested 16–127 range. The numerical advantage over the 960-step rigid
power-law control was 0.00117, with ten key wins and a resampling range
of [−0.01550, +0.01181]. The reason to retain a moving support is the
capacity for reciprocal interaction at comparable error. The data do
not establish which support better represents the real instrument.

| Level by MIDI range | Prediction | Mono attack | Mono sustain | Median cents | Median decay error, dB |
|---|---:|---:|---:|---:|---:|
| 25–46 | 0.369 | 0.411 | 0.361 | 5.38 | 0.44 |
| 50–76 | 0.307 | 0.321 | 0.339 | 1.48 | 1.08 |
| 81–101 | 0.477 | 0.471 | 0.529 | 2.85 | 2.53 |

D7, F7 and A6 remain the three largest key errors, at 0.728, 0.685
and 0.559. The soft prediction across all keys is 0.424, worse than
the two-solver reference at 0.415. The medium and loud predictions
improve from 0.325 and 0.402 to 0.310 and 0.377. The spatial and
[paired microphone tests](plath-treble.md) caution against attributing
the entire remaining error to string mechanics.

The priority is an independently measured relationship between the
hammer, local bridge motion and radiated sound at several known hammer
speeds. The extreme soft range especially lacks data. The current
study used 1,223,246 one-second training simulations and 10,728 held
simulations in the new comparison ledger, plus 50,292 individual strikes in
isolated velocity sweeps and 45,720 connected attacks.
The largest recorded energy residual in the new comparison runs was
1.24 × 10⁻¹² J. The [faster endpoint solve](board-efficiency.md)
made this feasible. This remains an offline research model with no
change to the playable instruments.

## Reproduction

The checkers run in Go. The
first reconstructs the selection decisions, all paired summaries,
training caps and connected energy ledgers. The second reconstructs
velocity steps. The third estimates sensitivity to the choice of keys.

```sh
study=internal/study/prediction
go run ./cmd/studies prediction mobility-report verify "$study/mobility-study"
go run ./cmd/studies prediction mobility-diagnostics "$study/mobility-diagnostics"
go run ./cmd/studies prediction mobility-pairs "$study/mobility-study"
go test ./internal/study/prediction/calreport
go test -count=1 "./$study" "./$study/coupling" "./$study/radiation"
```

A fresh private fit needs the prepared development input and checkpoints
from the [previous study](steinway-field.md#reproduction). Copy only
`input.gob`, `round-43.json` and `field-loop-07-strike.json` into
a fresh private directory outside the repository. The separate spatial
study also uses `field-factory-144.json`. Set `work` to the absolute
directory. The example runs the same experiments sequentially. Tune
the parallelism and RAM limit to the host. Include the subtest filters
to restrict the plate and gauge sweeps to the calibrated arms here.

```sh
set -e
export FIELD_RUN="$work" GOMAXPROCS=64 GOMEMLIMIT=35GiB GOGC=120
CGO_ENABLED=0 go test -c -o "$work/mob.test" "./$study"
run_mobility_stage() {
    "$work/mob.test" -test.v -test.timeout=5h -test.run="^TestMobility${1}\$${2-}"
}
run_mobility_stage Reference
run_mobility_stage Survey
run_mobility_stage Plate '/^plate$'
run_mobility_stage Gauge '/^(fixed|plate)$'
for stage in Inverse Connected Residual Port Velocity Refine Extend \
             Impedance Sensitivity Touch Continuity Repair Retry Finish \
             Valley Simplex Keyboard Balance Level
do
    run_mobility_stage "$stage"
done
go run ./cmd/studies prediction mobility-report export "$work" "$work/scores"
go run ./cmd/studies prediction mobility-diagnostics "$work/sweeps" --export-from "$work"
```

Use the original architecture for exact replay. Parent and result digests
guard the fitted checkpoints. Repeating a calibration reuses its fitted
mechanics and recomputes the solo observations. For example, run
`MOBILITY_REPLAY=1 run_mobility_stage Refine` to also recalculate panel
motion, scores and energy with the stored acoustic coefficients, without
optimizing. The repair sequence reproduces the order of the investigations.
The plate passed on retry. Only the rigid and inferred fits received
the next two searches. Only the inferred fit needed the simplex search.

[Render counts](../../internal/study/prediction/mobility-study/runs.csv)
cover training simulations and held predictions for each archived
comparison. They exclude verification and restarts from checkpoints,
100 ms optimization probes and the additional velocity sweeps. The
earlier field row is historical. Each connected set of motions supplies
both before and after scores. The four direct readouts reuse a single
set of plate simulations. All files in the measurement archives are
scores or simulation diagnostics. No audio, calibrated response, hammer
settings or bank is included.
