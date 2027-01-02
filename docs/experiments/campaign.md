# Physical acoustic piano · research status

**20 December 2026 · Milestone A remains open.** Step 7 of the
[shared soundboard study](steinway-field.md) is the isolated-note
research reference. Withheld distance fell 5.28% from
[bridge round 43](bridge-loop.md) across the 24 development keys.
Twenty improved. The loop ended after six more attempts without
a qualifying gain. Playback is unchanged.

[Milestones](../../PLAN.md#milestones-and-current-research) ·
[Original protocol](../../internal/study/prediction/campaign.md) ·
[Current ledger](../../internal/study/prediction/field-study/field-ledger.csv) ·
[Current scores](../../internal/study/prediction/field-study/field-scores.csv)

## How close are we?

Both Modal and DWG compute each strike from a hammer colliding with
moving wires. They share contact, detuning, damping, local bridge
feedback and spatially varying soundboard radiation. All velocities
use the same [factory string counts](steinway-scale.md). A separate
[reciprocal mechanism](board-coupling.md) now connects the strings
of all 24 development keys. A coherent 88-key scale, body, action,
pedals and live integration remain open.

| Development measure | Current reference | Provisional target | Interpretation |
|---|---:|---:|---|
| One-second normalized spectral distance | 0.38074 | ≤ 0.25 | Needs a further 34.3% reduction |
| Median absolute fundamental peak error | 2.01 cents | ≤ 3 cents | 91 of 144 predictions within 3 cents |
| Median absolute decay error | 0.95 dB | ≤ 3 dB | 122 of 144 within 3 dB |
| Maximum measured artificial energy | 2.30 × 10⁻¹⁷ J | ≤ 10⁻¹⁰ J | Passed the 432-case reference screen |
| Actual level prediction | Unscored | ≤ 2 dB median | Requires trustworthy relative recording gain |
| Validation keys | Eight reserved | Eight evaluated | Untouched in this campaign |

The first three rows score the same 72 recorded strikes in two solvers.
The error ratio cannot be interpreted as perceived similarity. Development
predictions exclude the target dynamic from calibration, then contribute
to model selection. No listening judgement, unrecorded-key test or
continuous velocity sweep is implied. The measured Iowa dynamics are
nominal categories without physical hammer-speed labels.

### Reserved keys

| MIDI | Note | Reservation |
|---:|---|---|
| 30 | F♯1 | Additional |
| 36 | C2 | Original |
| 52 | E3 | Additional |
| 59 | B3 | Original |
| 69 | A4 | Original |
| 78 | F♯5 | Additional |
| 86 | D6 | Original |
| 94 | B♭6 | Additional |

The four additional keys contributed to earlier historical stiffness
estimates. The [current campaign](../../internal/study/prediction/campaign.md)
excluded them from the start, including from its stiffness calibration.
They are therefore less independent of the older studies than the
original four. The list is enforced by `campaignExclude` in
[campaign_test.go](../../internal/study/prediction/campaign_test.go).
The function `reserved` in the older studies covers the original four only.

## Where the reference struggles

| Development keys by MIDI range | Keys | Whole note | Mono attack | Mono sustain | Median pitch error, cents | Median decay error, dB |
|---|---:|---:|---:|---:|---:|---:|
| 25–46 | 8 | 0.377 | 0.423 | 0.366 | 7.39 | 0.44 |
| 50–76 | 10 | 0.303 | 0.315 | 0.330 | 1.16 | 1.22 |
| 81–101 | 6 | 0.515 | 0.491 | 0.570 | 1.67 | 2.48 |

F7 averages 0.760 and D7 averages 0.688. A slower response reduced
the [low-frequency deficit](treble-body.md) in the middle of both soft
notes. The onset is still too concentrated. Bass has the largest
fundamental peak errors. The [earlier pitch check](identification.md)
explains the limitations of this peak measure. Three key means are
below 0.25, at G4, C♯5 and E5.

Withholding medium strikes gives 0.325, against 0.415 for soft and
0.402 for loud. Modal averages 0.378 and DWG 0.383. They share the
same fitted mechanics, data and objective. This comparison cannot
predict the result of independent calibrations.

### How physical is the current fit?

The four original panel responses have been replaced by one field
per training split. The [position test](steinway-field.md#what-happens-between-calibrated-positions)
found high error between calibrated positions. Predicting an omitted
velocity at a known key is much easier than predicting a new position.

The [separate coupled solver](steinway-field.md#does-actual-two-way-motion-help)
reached 0.37897 after refitting, versus 0.37618 in a matched rigid
control. It transfers real mechanical energy to unstruck wires.
These 72 predictions use one integrator. Only the paired two-solver
experiments qualify for the reference above.

### What changed with a moving bridge?

The [longer calibration](bridge-mobility.md) uses 104 passive body
modes, a string mass estimate from gauge and length, and one acoustic
field shared across positions. Four more mechanical and acoustic
rounds improved prediction on 18 of 24 keys. The [velocity check](bridge-touch.md)
then found narrow cancellations between recorded dynamic levels.
Constraining those steps led to **0.37000** and **0.37023** on two
related single-solver tests. The rigid power-law control was close at
0.37140 after the same four rounds. Neither experiment establishes
a general advantage of the moving board for isolated strikes.

A moving bridge allows reciprocal exchange with neighbouring strings.
This makes physically credible loading valuable even at a similar
score. The fitted geometry is still uncertain. [Measured mobility](bridge-evidence.md)
and [simultaneous velocity and pressure recordings](plath-treble.md)
come from a different instrument. [Position omissions](bridge-spatial.md)
also show how strongly the acoustic field relies on local calibration.
The remaining barriers include bass pitch, high treble decay, dynamics
at very low speeds and predicting the radiation between calibrated keys.

The [hammer launch study](hammer-launch.md) brought the largest
pitch-band step below 2.62 dB across nine let-off settings from
MIDI 1 to 32. It also reduced the median broadband rise over that
range to 10.36 dB at nominal regulation. [Independent measurements](launch-evidence.md)
give no reason to fix a universal minimum impact speed.
The [spatial tests](bridge-position.md) found a 2.85% improvement
at calibrated keys from one width contrast. The small gain at omitted
positions disappeared without F3. Both references remain unchanged.

The [felt and wire-height tests](hammer-felt.md) increased that
quiet range to **21.39 dB**. With the same release commands, changing
the mechanics removed 604 pitch-band steps above 3 dB across nine
gaps. The conservative fit scored 0.37141 against 0.37088 with the
earlier mechanics and gravity. [Measured hammer motion](felt-evidence.md)
leaves the very soft force law uncertain.

Separately, [projecting soundboard motion to two microphones](bridge-geometry.md)
below 200 Hz reduced error at omitted positions from 0.50764 to
0.50157 across three resonance grids. E2 regressed on every grid.
[Independent soundboard measurements](measured-board.md) constrain
the radiation calculation but do not give us the recorded piano's
mode shapes. This comparison uses the two earlier string solvers.

The [combined calibration](combined-calibration.md) subsequently
reached **0.36648** on the coupled solver, a 1.01% reduction from
Level. Recalibrating hammer contact gave the largest improvement,
especially for omitted soft strikes. Another acoustic fit reduced
training error but raised the omitted score to 0.36702. The best
checkpoint retained 21.63 dB of median broadband rise with no
steps above 3 dB in the tested intervals. Its main weaknesses are
soft C6 and the narrow margin on F7. The projection helped on
average at omitted positions, with most of that gain concentrated
on three keys.

The [matched hammer search](matched-calibration.md) reached
0.36671 without the projection versus 0.36648 with it on the
first paired run. Across three paired searches, the ordinary field
averaged 0.36602 and the projected field 0.36635.
Testing the final acoustic adjustment across training dynamics
rejected it in all six comparisons. At soft C6, the guard hammer
altered the timing of the three contacts and deepened cancellation
of the fundamental during sustain. Changing only the two wire
heights within the tested range could not recover both the earlier
soft score and smooth control.

The [C6 unison study](unison-contact.md) held those heights fixed
and tested the shared load, individual wire damping and varying
hammer stiffness across the three contacts. Mean error on C6 fell
1.24%, mostly at medium velocity. With the soft recording omitted,
the fundamental at 427 ms fell another 0.30 dB relative to the
recording. All nine let-off gaps passed the quiet step check.

The [C6 spacing study](c6-spacing.md) measured the fundamental
frequencies in the two training recordings before fitting the
intervals between the three strings. Copying the measured intervals
moved the largest soft deficit 128 ms earlier. Fitting the intervals
reduced mean error by 1.35% relative to the contact checkpoint,
mostly at medium and loud velocities. The soft deficit remained
12.70 dB at 427 ms.

The [C6 forecast](c6-forecast.md) separated the initial amplitudes
and phases from the frequencies and decay rates. Fitting the first
200 ms gave poor predictions of the remaining signal. Using the full
second to estimate amplitudes and phases reduced the soft stereo
level error to 1.14 dB RMS with components measured from the other
two recordings. The three components measured from the corresponding
simulations left 5.53 dB RMS. This diagnostic leaves playback unchanged.

The [full C6 response](c6-response.md) allowed independent force
samples at each wire during the original hammer contact. The best
normalized soft level fit reached 0.11 dB RMS, but its attack rose
25.42 dB. Restoring the attack would leave too little impulse to
reverse the hammer. The full response left 16.54% of the soft
fundamental's later energy unexplained in the phase-sensitive test,
close to 16.41% with the three simulated components.

The [constrained C6 hammer fit](c6-inverse.md) reduced the soft
fundamental error from 6.25 to 4.52 dB RMS using only the other two
recordings. The three wire contributions cancelled less at 427 ms.
Mean held spectral distance improved by 2.39%, driven by the soft
strike. A hammer fitted directly to the soft recording reached
3.55 dB RMS but substantially worsened the other velocities.

The [joint C6 calibration](c6-joint.md) then varied the three strings'
spacing, decay rates and common load alongside the hammer. Mean held
spectral distance fell another 6.48% to 0.28698. The soft fundamental
improved to 3.11 dB RMS and medium to 0.46 dB. Loud whole-note
distance rose 2.48%, mostly from the second partial during decay.
This result covers one development key.

The [C6 second-partial diagnosis](c6-partial.md) traced the added
loud error mainly to stronger string damping. The larger discrepancy
was already present in the hammer-only fit. With loud omitted, the
joint model's late second partial rose by just 1.78 dB relative to
the fundamental between medium and loud. Both recording channels
showed a rise of at least 12 dB.

The [two-partial C6 calibration](c6-dual.md) let the frequency-dependent
loss coefficient vary. Later second-partial RMS improved at every
omitted velocity, but the fundamentals worsened. Mean held distance
rose 7.59%. When loud was omitted, the fitted late brightness change
was just 0.99 dB. When medium was omitted it reached 12.21 dB.

The [full C6 velocity sweep](c6-excitation.md) found a deep dip in
H2 near velocity 65 in that last fit. The early and late parts
of each contact pulse almost cancel at H2. The difference between
fits persists at matched impact speeds. Hammer stiffness and
rate-dependent felt loss have the largest average effects.

The [constrained C6 calibration](c6-contrast.md) limited the loss in
the fundamental to 0.2 dB and fitted H2/H1 in the first window. One of
two random streams improved on the joint fit, by 0.1%, so the joint fit
stays. The recordings of all five development keys from 84 up have
their lowest first-window H2/H1 at medium. When loud is omitted, the
model is too dull at loud on keys 81, 84 and 88.

The [shared hammer law](c6-law.md) for keys 81, 84, 88 and 93 met the
training limits in none of nine fits and failed the preset rule in all
three streams. Separate hammers with much wider bounds did not predict an
omitted loud strike better, but reproduce its brightness on 81, 84
and 88 when it is in the training set. The two softer strikes do not
determine it.

The [omitted-key study](c6-omit.md) trained a smooth law on all dynamics
of the neighbours and predicted 88 and 84. It did not beat
interpolation on 88 and did so in two of three streams on 84.
More than half of the loss comes from unknown wire heights and hammer
face, not from the law. Key 93 has an error outside its hammer.

The [refit](c6-refit.md) let the strings of 76, 81, 84 and 88 adapt to equal wire
heights and an even face. Free heights and face still fit better on
81, 84 and 88, mostly at pp, but do not predict omitted strikes better.
They remain unproven and must not be used in a prediction.

The [test of the wire heights](wire-heights.md) repeated that comparison on 64, 67,
70 and 73 with pp always in the training set. Free heights and face were
behind on omitted strikes in two of three streams and level in the third.
By the preset rule, predictions use equal heights and an even face.

The [refit of the acoustic field](field-refit.md) with those settings predicted 60 to 88
slightly better and the top three keys worse, so the present field stays. The
[search for what limits those keys](treble-limits.md) ruled out the soundboard and the
string search as the main cause. The decay of the fundamental stays wrong.

[Free decaying tones](treble-tones.md) then showed that D7 and F7 need more than the three
tones that three wires can give. On 93 the recording fades faster the louder it is struck,
so one set of levels cannot fit it. A [field fitted without the top keys](middle-field.md) was better on seven
of the ten keys from 60 to 88. The rule asked for eight, so the present field stays.

With that field, [one smooth hammer law](middle-law.md) predicted eight omitted keys no better than
interpolation between their neighbours, 0.266 against 0.268. Hammers fitted to the key itself reach
0.237. On strikes that nothing has heard their lead is only about 0.014.

A [weak pull towards such a law](hammer-pull.md) did not help the separate hammers either. On omitted
strikes they reach 0.262 with it and 0.260 without. Hammers that follow the law almost exactly lose
little once the strings are refitted, so the hammer of a single key is poorly determined.

Back in the treble, the earlier searches turned out to have hardly searched the strings. A
[search that changes them far more often](string-search.md) lowers the omitted distance of 93, 98 and
101 from 0.647 to 0.601 with the same kind of model. A second direction of vibration lowers it to
0.558 and also helps on 88. Uneven hammer contact does not predict why the fundamental of 93 fades
faster the louder it is struck.

From 60 to 84 the [second direction](middle-direction.md) passes its rule as well, but omitted strikes improve
only from 0.267 to 0.263. It is worth its five extra numbers from 88 up, not below.

The better strings of the top keys leave [nothing for a new acoustic field](top-field.md) to gain. Even gains
that serve a single key lower the heard distance by only 0.009. On 98 and 101 much of the remaining
error lies far below the note and shrinks with the strike.

That is [not mainly background noise](background.md). The noise explains 37% and 21% of the low sound at pp. The rest
grows by about 20 dB from pp to ff, and at ff D7 and F7 share nearly the same pattern. The model has a
knock, but it is too weak and has the wrong pattern.

The top keys [share one low knock](shared-knock.md). Learned from three keys, it removes 59 to 86% of the late low
error of the fourth on D7 and F7 at mf and ff. The model is nearly silent between 800 Hz and these notes, because its
knock ends at 720 Hz.

An [added knock up to 2 kHz](wide-knock.md), equally strong on every key and driven by the hammer, predicts keys and dynamics it
has not heard. Omitted strikes improve from 0.514 to 0.481 on D7 and from 0.528 to 0.483 on F7. Nothing gets
worse from 60 up. As many frequencies below 720 Hz do not help.

[Refitting strings and hammers](knock-refit.md) of the top keys with this knock does not help further. Heard strikes improve from
0.412 to 0.404, but omitted ones rise from 0.442 to 0.449.

From 60 to 84 the model sounds too dull at ff if a fit has heard only pp and mf. That is [no limit of the model](three-dynamics.md). One setting per
key that hears all three dynamics closes the whole gap, at a cost of 0.005. Two strikes are not enough to find it.

Strings [seem to act differently with loudness](own-strings.md), but the rule holds only narrowly. A second set of strings helps more at pp and ff than
at mf, and most at pp. A tighter string at ff cannot be the whole reason.
[Loud notes do not start sharp together](loud-pitch.md) as higher tension predicts. Some start flat, and the partials of a note
disagree. The mixture of the three wires seems to change with loudness.
The wire heights of the existing fits [do not predict this](uneven.md).

[One setting for pp, mf and ff](outer-keys.md) is also enough on eight of the nine other plain keys, but not on 93. All 18 have a mean distance of
0.273 on strikes that they heard, so the goal of 0.25 is out of reach until the model changes on 93, 98 and 101. The other 15 have 0.232.

A key [cannot take its strings and hammer from its neighbours](neighbour-keys.md). The mean distance doubles to 0.482. Each key has to be fitted to its
own recordings, which exist for every key from 24 to 107.

The fundamental of 93 fades faster the louder it is struck. [Faster decay is not the reason](faster-fade.md). A different mixture of the same tones explains
it better, but narrowly missed the preset rule. What changes the mixture is unknown.

On [13 keys that did not shape the method](fresh-keys.md) the mean distance is 0.301, against 0.235 on the development keys in the same range. At most 0.25 was
allowed. The soundboard does not seem to carry over to low keys that it has not heard.

[No shared soundboard carried over to other keys](shared-board.md). On 13 keys that the present one has not heard, the distance is 0.301 with it, 0.290 with the best
new one and 0.288 with none. The 0.235 of the development keys depends on a soundboard that has heard them. Without one they have 0.298.

[A plate without sharp resonances](smooth-plate.md) is not enough better than the present one, 0.290 against 0.293 without a soundboard. It helps key 55, where a
resonance at 195 Hz drains the fundamental, but not the others in the mean.

[A soundboard of its own helps a key](own-board.md), even at a loudness that it has not heard. There the mean distance falls from 0.336 to 0.281. Nearly all of the gain is
below key 79.

[A real recording of the same key at another loudness](recorded-limits.md) reaches 0.252 there. So the model is close to what the recordings themselves allow.

[Soundboards fitted to all three strikes](every-board.md) bring the heard ones to 0.241, within the goal of 0.25. But no fit was told how much louder ff is than pp, and on 10 of 28 keys
the model is wrong there by more than 6 dB.

## First campaign

[Original ledger](../../internal/study/prediction/campaign-ledger.csv) ·
[Original per-strike scores](../../internal/study/prediction/campaign-scores.csv)

Two independent investigations and five Steinway challengers used
seven of the twenty investigation slots. Only the five comparable
Steinway refinements counted towards the stagnation rule. Each started
from the same reference because none passed promotion. The experiment
compares local training searches within the existing model, leaving
scope for larger structural changes.

| Round | Training search | Distance | Reduction | Keys improved | Outcome |
|---|---|---:|---:|---:|---|
| 0 | Joint reference | 0.50256 | — | — | Retained |
| 1 | Shared hammer speed law | 0.50150 | 0.21% | 11 | Small, concentrated at D7 |
| 2 | Hammer mass and felt stiffness | 0.50162 | 0.19% | 10 | Small, sensitive to F7 |
| 3 | Shared radiation cutoffs | 0.50547 | −0.58% | 5 | Soft strikes deteriorated |
| 4 | Felt exponent and rate loss | 0.50006 | 0.50% | 13 | Broad enough, below the gain threshold |
| 5 | Base string damping | 0.49879 | 0.75% | 11 | B♭4 accounted for 69% of the gain |

* **Launch.** Only the soft holdout changed the speed exponent, from
  1 to 0.75. D7 alone improved by 7.65% across its three dynamics.
  Omitting D7 from scoring turns the average gain into a 0.37% loss.
* **Mass and stiffness.** Local changes improved D4 by 10.28% and F7 by
  5.80%, but worsened B♭2 by 6.64%. Without F7 the average error rises
  0.31%. The additional search relaxed the smoothed stiffness constraint.
* **Radiation.** Moving the high- and low-pass cutoffs together raised
  soft error by 2.53%. This only tests two parameters of the existing
  radiation path. It leaves board modes and microphone geometry open.
* **Felt.** Varying curvature between exponents 2, 2.5 and 3 together
  with dissipative strength improved microphone-power distance, with
  slightly worse mono and attack scores.
* **Damping.** Varying base loss by up to 0.25 per second helped the
  microphone-power score, with almost unchanged mono distance. B♭4
  improved by 13.44%. Removing it leaves just 0.24% overall improvement.

### Independent investigations

[Hammer excitation and the first bridge return](d7-excitation.md)
tracked the missing medium-to-loud change in sympathetic D7. With
loud notes withheld, a −0.23 dB change in hammer force energy relative
to the struck fundamental closely predicted the −0.24 dB acoustic change.
The recordings gain 2.68 dB. Reflected motion can already influence
contact. More bridge-frequency searches are a low priority.

[Dense Disklavier dynamics](dense-calibration.md) compares three and
six calibration levels on the same twelve unseen strikes. This is a
different piano, recording setup and metric. Its scores stay separate
from the Steinway ledger. Six training levels reduced the mean absolute
brightness error from 7.30 to 5.45 dB. All six key means improved on
that measure. Overall spectral error rose 0.79% in aggregate, with only
five of twelve recordings improving. All 20,736 repeated-strike checks
passed. The notes decay rapidly and release times are unknown. This
dataset gives useful evidence about attack brightness, with limited
evidence for the loss rate of a freely ringing string.

## Decision after stagnation

The previous [fresh-key experiment](contact-validation.md#fresh-keys)
already showed how much a small panel can overstate progress. Here,
three local changes draw a large share of their apparent benefit from a
single key. Further independent tweaks to this calibration have low
priority. These measurements do not rule out improvements from new
mechanisms or interacting parameters.

**[Second campaign completed](identification.md).** The new excitation,
sustain and joint fits left the reference unchanged. Across the eight
bass keys the upper-partial pitch diagnostic gives a median absolute
offset of 0.53 cents, much smaller than the 7.47 cents measured from
the fundamental alone. Keep the eight reserved keys closed.

**[Training versus withheld comparison](fit-gap.md).** Replaying
all eleven saved fits shows a mean training error of 0.46972 for the
reference. The soft and loud extremes are harder to predict, but much
of the error persists even on known strikes.

**[Multi-start calibration](multistart.md).** Longer training
lowered withheld spectral error by 5.71% across the development panel.
The median peak error increased by 0.92 cents, above the allowed
regression of 0.25 cents. The subsequent [fixed-tuning search](fixed-tuning.md)
passed the checks and superseded the original reference.

### What changed with a moving bridge?

The [longer calibration](bridge-mobility.md) uses 104 passive body
modes, a string mass estimate from gauge and length, and one acoustic
field shared across positions. Four more mechanical and acoustic
rounds improved prediction on 18 of 24 keys. The [velocity check](bridge-touch.md)
then found narrow cancellations between recorded dynamic levels.
Constraining those steps led to **0.37000** and **0.37023** on two
related single-solver tests. The rigid power-law control was close at
0.37140 after the same four rounds. Neither experiment establishes
a general advantage of the moving board for isolated strikes.

A moving bridge allows reciprocal exchange with neighbouring strings.
This makes physically credible loading valuable even at a similar
score. The fitted geometry is still uncertain. [Measured mobility](bridge-evidence.md)
and [simultaneous velocity and pressure recordings](plath-treble.md)
come from a different instrument. [Position omissions](bridge-spatial.md)
also show how strongly the acoustic field relies on local calibration.
The remaining barriers include bass pitch, high treble decay, dynamics
at very low speeds and predicting the radiation between calibrated keys.

## First campaign verification and cost

The twelve joint calibrations took about 648 seconds on this machine
under concurrent load. The loop then took about 73 seconds, including
10,876 training renders, 864 scored predictions and 2,592 repeated-strike
energy checks. The largest positive excess across all six configurations
was below 1.46 × 10⁻¹⁶ J. The repeat screen checks three sample rates with
a 125 ms interval and a loud first strike. This is a narrower test than
the [earlier phase sweep](contact-validation.md#verification).

Restoring the checkpoints took about three seconds inside the Go test
and produced byte-identical score and ledger files. The [archive test](../../internal/study/prediction/campaign_archive_test.go)
replays all decisions from numerical observations without the recordings.
The original checkout was based on `914fb145` with pre-existing local
changes. Reproduction requires the campaign code and the prepared input
hash in the protocol, not the base commit alone.
