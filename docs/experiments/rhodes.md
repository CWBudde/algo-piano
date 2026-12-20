# Rhodes Mark II experiments

**The clearest improvement is the bass attack. The hardest remaining
problem is how pitch and brightness change after a hard strike.** A hammer
model in physical units improved 46 of 48 reserved lowest-octave attacks.
The same model still holds the high harmonics much too long. Keep it as
a research model. The [playable Mark II](../../web/README.md#playing-the-piano)
uses a separate source and fit.

## What the recordings can tell us

* **Tim Kahn** supplied one dynamic at 52 pitches. The web banks infer
  the 21 missing pitches. [Hiding recorded notes](../../scripts/struck-study/README.md#test-modal-decay-between-measured-keys)
  tests interpolation elsewhere. The actual gap has no reference strikes,
  and these recordings cannot test changes in timbre with touch.
* **ETI Roads** supplies 42 sustain strikes on each of 73 keys. Recording
  gain changed. Rank orders strikes within a key by peak level. Hammer
  speed was never measured. Matching the first 200 ms RMS removes a
  constant gain difference, leaving filtering and editing in the signal.
  See the [source and measurement protocol](../../scripts/struck-study/README.md#eti-roads-mkii-private-sustain-study).
* **Evidence varies by experiment.** Reconstructing a known strike tests
  how much detail a model can capture. Withholding ranks tests other
  strikes on calibrated keys. Withholding whole keys tests transfer
  across the keyboard. Several studies reuse the same recordings. None
  establishes transfer to a second Rhodes.

## What we can reconstruct and predict

| Question | Finding |
|---|---|
| Can nine recorded levels predict the other 33? | Across [2,409 withheld strikes](../../scripts/struck-study/README.md#full-nine-layer-validation), median spectral error was 4.91% and attack error 9.34%. The spectral median on E1 alone was 38.85%. |
| Did phase interpolation fix the bass? | On the same 660 predictions across MIDI 28–47, interpolating magnitude and phase gave 26.53% median spectral error. Choosing the nearest anchor gave 9.58%. [Tracking group energy over time](../../scripts/struck-study/README.md#eti-bass-time-dependent-energy-interpolation) reached 5.65%, but attack error was still 37.24%. A [separate attack](../../scripts/struck-study/README.md#eti-bass-separate-attack-and-sustain) sounded preferable on some notes. |
| Why keep the large reconstruction? | On F1 rank 41, [model D](../../scripts/struck-study/README.md#model-d-reduction-and-validation) went from 7.33% spectral error at 144 modes to 1.21% at 1,152. Smaller versions had audible artifacts. The [adaptive test](../../scripts/struck-study/README.md#model-d-adaptive-selection) kept all 1,152 for rank 41 by design. |
| Did the harmonic clock make it physical? | [Model H](../../scripts/struck-study/README.md#alternative-eti-rhodes-models) tracked moving harmonics closely. [Editable stems](../../scripts/struck-study/README.md#shared-harmonic-clock-and-editable-stems) separated attack and harmonic groups. Each strike still supplied its own pitch and envelopes. D and H serve as listening references. |

## What transferred across the keyboard

The [first shared fit](../../scripts/struck-study/README.md#first-shared-cma-es-pilot)
used 49 keys and reserved 24 whole keys. On 216 reserved strikes the
mean early spectral score fell from 61.69 to 42.66, then to 27.46 with
[register-dependent parameters](../../scripts/struck-study/README.md#register-dependent-rhodes-fit).
This score uses short, pitch-normalized windows and has a different scale
from the six-second percentages above. [Moving the tuning spring](../../scripts/struck-study/README.md#tune-by-moving-the-spring)
reduced mean absolute pitch error from 20.45 to 0.35 cents at 48 beam
elements. Timbre barely changed.

[Elastic and viscoelastic contact](../../scripts/struck-study/README.md#energy-consistent-patch-and-relaxing-hammer)
improved hard bass attacks, with some losses on soft and higher notes.
The [hammer in physical units](../../scripts/struck-study/README.md#can-a-hammer-specified-in-si-units-drive-the-coupled-tine)
later reduced median lowest-octave attack error from 40.33 to 21.22
against the previous coupled solver. The next octave went from 12.94 to
13.45. No single change won across the keyboard.

## Why the loud bass still sounds different

**Some of the residual is beating.** In the [first-second comparison](../../scripts/struck-study/README.md#first-second-of-the-elastic-and-viscoelastic-comparisons),
G♯5 differed by 3.08 Hz, enough to hear about three fades per second in
the difference signal. Tracking recorded phase helped above E3. It left
most of the loud low-end discrepancy. [Pickup polarity](../../scripts/struck-study/README.md#harp-wiring-pitch-movement-and-upper-harmonics)
also affects subtraction without changing the magnitude spectrum.

**The pitch and decay errors survive alignment.** These medians cover
rank 41 on all 12 keys from E1 to D♯2 in the
[coupled hammer test](../../scripts/struck-study/README.md#can-a-hammer-specified-in-si-units-drive-the-coupled-tine).
H2 is the second harmonic. H13–24 covers harmonics 13 through 24.

| Change during the note | Recording | Simulation |
|---|---:|---:|
| Early pitch from H2, 120–220 ms to 750–900 ms | −7.13 cents | +0.06 cents |
| Pitch from 0.55 to 3.95 s | +5.64 cents | +0.95 cents |
| H13–24 level from 0.55 to 3.95 s | −19.35 dB | −8.42 dB |

The [pickup study](../../scripts/struck-study/README.md#does-one-pickup-position-per-key-recover-the-mechanical-decay)
used the lowest five recorded harmonics to infer tine motion. With
that motion, median error in the high-band change was 0.77 dB on these
12 strikes. Substituting simulated decay raised it to 10.42 dB.
This implicates the motion driving the pickup, conditional on the
assumed field. The model sustained too long on all 48 lowest-octave
pairs and died away too quickly on all 19 usable third-octave pairs.
Increasing damping everywhere would worsen the latter.

The [suspension](../../scripts/struck-study/README.md#can-the-suspension-account-for-the-missing-bass-loss)
and [tine-to-block joint](../../scripts/struck-study/README.md#can-rotation-or-microscopic-slip-at-the-tine-root-explain-the-decay)
tests found no shared adjustment that explains both registers.
[Magnetic feedback](../../scripts/struck-study/README.md#can-the-magnetic-field-predict-a-complete-strike)
helped the later pitch rise, especially in the second octave. The source
of the missing bass loss remains open.

**Can the same magnetic response explain both?** The
[magnetic relaxation test](../../scripts/struck-study/README.md#can-magnetic-relaxation-explain-both-pitch-and-decay)
compared ranks 32 and 41 on 36 keys. From 0.55 to 2.15 s the stronger
strike lost more inferred motion on all 29 keys with clear observations.
Linear magnetic lag in the assumed field predicts the opposite on every
one. After allowing for existing mechanical and circuit losses, that lag
still falls short on all eight usable lowest-octave keys. Keep the pitch
and damping questions separate until independent motion measurements
can test the pickup assumptions.

**Air drag and suspension loss affect different parts of the decay.**
[Quadratic drag](../../scripts/struck-study/README.md#can-nonlinear-air-drag-account-for-the-faster-decay-of-hard-strikes)
gave the right direction on all 29 clear rank-32/41 pairs. At unit
drag coefficient it accounted for 0.39 dB of the 0.59 dB median extra
attenuation in the lowest octave, but only 0.39 of 1.56 dB in the
third. The tine dominated the tonebar's aerodynamic contribution.

In the [independent suspension check](../../scripts/struck-study/README.md#is-the-rotational-suspension-loss-too-large),
omitting rotational loss while retaining stiffness reduced median
linear-decay error around E3–D♯4 from 4.39 to 0.62 dB under a
quadratic drag law. The improvement persisted with the original
energy law. Every lowest-octave key got worse.

The [tonebar and mount investigation](../../scripts/struck-study/README.md#do-the-tonebars-and-two-mounts-explain-the-e3-to-f3-change)
found that sideways bending worsened the error on all ten eligible
E3–D♯4 keys. Redistributing fixed damping between the screws left
too much loss on nine. The Mark II replacement spring groups change
at E3/F3, where the model also changes the slot and twist. Using
the longer F3 arm suggested by the patent drawing reduced predicted
support loss from 4.63 to 1.28 dB. Two [photographic comparisons](../../scripts/struck-study/rhodes-bar-measurements.md)
show F3 projecting about 8% and 12% longer than E3. Neither establishes
the 22% step used in that calculation. The mounting coils alone also
appear much softer than the fitted support. The ETI lengths and
installed spring rates remain unknown.

With [lengths based on those photographs](../../scripts/struck-study/README.md#does-a-photograph-based-length-progression-improve-decay)
and unchanged damping coefficients, all nine eligible notes above E3
through D♯4 improved. In the two-plane model the median linear-decay
error across ten keys including E3 fell from 4.75 to 2.37 dB under
quadratic drag and from 3.38 to 1.14 dB under the energy law.
The predicted pitch fell by about six cents. D♯3 got worse, and
the extrapolation above G♯3 still needs independent verification.

[Moving the existing tuning weights](../../scripts/struck-study/README.md#can-the-existing-tuning-weights-recover-pitch-after-lengthening-the-bars)
recovered pitch on all 13 changed keys within the assumed travel.
Replaying the positions on a finer mesh gave a median pitch error
of 0.38 cents and a maximum of 1.89 cents. The two-plane decay
errors stayed at 2.38 and 1.14 dB after retuning. All nine eligible
notes above E3 retained their improvement, though their fundamentals
still faded too quickly.

The [full strike comparison](../../scripts/struck-study/README.md#how-does-the-retuned-geometry-affect-attack-and-higher-harmonics)
uses the retuned geometry as the research reference for sustain.
Across F3–D♯4 the error in H6–12 attenuation from 0.10 to 1.15 s
fell from 6.77 to 1.50 dB on 43 comparable strikes. Attack worsened
on 10 of 11 rank-41 strikes. The early 2–6 kHz band was already
too loud in median and grew louder. Keep the player unchanged.

The [first 100 ms of the strike](../../scripts/struck-study/README.md#where-does-the-extra-attack-brightness-enter-the-model)
show a rise in 2–6 kHz tine-tip velocity on all 44 reserved F3–D♯4
strikes. At rank 41 the median change was −0.05 dB in simulated
hammer force, +4.19 dB in tip velocity and +1.46 dB in normalized
output. The pickup and circuit reduced the increase. Only the output
can be compared with ETI, where median absolute error rose from 2.55
to 3.75 dB. The mechanical cause remains open.

[Replaying identical hammer forces](../../scripts/struck-study/README.md#what-changes-when-both-assemblies-receive-the-same-hammer-force)
through both assemblies increased retuned 2–6 kHz tip velocity on
all 44 F3–D♯4 strikes with either force history. At rank 41, the
original force history gave a median increase of 3.89 dB. The upper
resonances received nearly the same total excitation (−0.03 dB),
but the motion concentrated in a mode with a much larger vertical
tip response. Changes in early decay varied by key. The next question
is whether the recordings support the predicted concentration or
show several neighboring peaks.

The [ETI peak measurements](../../scripts/struck-study/README.md#does-eti-resolve-the-predicted-neighboring-resonances)
found no simultaneous pair at the original predicted frequencies
in 462 sustains. Among 33 matched strikes clear of ordinary harmonics,
the retuned resonance or its first sidebands appeared above the
−65 dB threshold in all 33 simulations and just one recording.
Weaker lines recur on eight keys. On B♭3 a line near 4495 Hz and
a companion one fundamental away occur in 12 of the top 13 ranks.
Pickup mixing could account for that spacing. The number of
mechanical modes remains uncertain.

The [phase check](../../scripts/struck-study/README.md#do-the-eti-companions-track-fundamental-phase)
found both companions on 11 strikes each of B♭3 and C♯4. Their
phase differences relative to the fundamental repeated across
strikes. On B♭3 the median change into the next 120 ms was under
2° on each side. No C♯4 pair met the same detection criteria in
that window. The two sides had nearly opposite phase relationships
on those keys and similar ones on G♯3. Treat each group as linked
until we can separate pickup mixing from mechanical coupling.

The [three-stage simulation](../../scripts/struck-study/README.md#where-do-the-companion-phases-appear-in-the-simulation)
traced 244 original voltage pairs back to flux linkage. None met
the same detection criteria in tip displacement. On B♭3, choosing
the recurring voltage peak moved the center by one fundamental
and changed the measured separation from 0.4° to 179.5° on the
same motion. The existing pickup can produce both patterns.
Frequency agreement remains poor. Only 7 of 88 ETI pairs matched
the original output and 3 matched the retuned output. Identify
which line represents the mechanical motion before changing
the pickup or adding modes.

The [five-line analysis](../../scripts/struck-study/README.md#which-line-is-the-mechanical-carrier)
recovered the unique visible tip frequency in all 252 eligible
simulated opening frames. On 26 reserved ETI strikes the original
assembly scored 0.037 with the recurring peak as carrier and 0.518
with the carrier chosen on other ranks. A uniform polarity reversal
raised the latter score to 0.824 and reduced median adjacent phase
error from 174° to 6°. The retuned assembly gave similar results.
The reversal was an exploratory control. Verify the sign on
independent low harmonics before changing any wiring or tuning.

The [independent polarity check](../../scripts/struck-study/README.md#do-the-low-harmonics-predict-upper-sideband-polarity)
resolved the apparent conflict with the bass measurements. The
earlier readout takes a positive flux difference and the coupled
solver uses the negative derivative. H2–H5 favored the earlier
output sign and the inverse of both coupled outputs on all 143
strikes. That sign improved the upper-line score on 25/26 reserved
strikes with carrier positions fixed. Preserve the internal coupling
and alternating pickup groups. Apply one global sign convention
when comparing the coupled voltage to ETI.

The [register cross-check](../../scripts/struck-study/README.md#do-inferred-carriers-follow-one-mode-across-the-register)
uses that sign at the comparison output and estimates a carrier from
two sidebands. It found pairs on 24 of 44 reserved strikes. Eight keys
placed the carrier 5.5–6.9% above the retuned model frequency. C♯4
placed it 4.1% below. There the five-line score fell from 0.951 to
0.024 when the carrier was assigned according to neighboring keys.
A3 and D♯4 remain unresolved. Keep the mechanics fixed until we can
tell whether the same mode is visible across this break.

The [two-carrier test](../../scripts/struck-study/README.md#do-two-carrier-families-coexist-from-c4-to-d4)
found both candidate sideband pairs in five of 126 openings on
C4–D4. They share a line. Adding a second carrier two fundamentals
away increased the error when predicting omitted spectral lines on
all 39 high-rank strikes with a fixed frequency grid. Keep the
single assignment per key. A separate set of peaks near half-integer
multiples of the fundamental appeared on C♯4 ranks 37–41. Its
physical origin remains open.

The [C♯4 phase investigation](../../scripts/struck-study/README.md#are-the-c-sharp-4-lines-locked-to-half-the-fundamental)
found the strongest peak staying near 4850 Hz while 17.5 times the
fundamental moved by almost 9 Hz. The next peak drifted with it.
Both pickup templates favor an underlying oscillation near 4574 Hz
mixed with the fundamental. Prediction of omitted lines was uneven,
and shared attack timing could explain some of the phase agreement.
There is little support for adding period doubling to the model.

The [mechanical mode check](../../scripts/struck-study/README.md#does-the-assembly-predict-the-4574-hz-carrier)
found no mode near 4574 Hz in either assembly. A higher bar mode
can put sideband energy close to the observed C♯4 peaks, but neither
simulation resolved both peaks on any of the six strikes. Across
the other ten keys, transferring the models' frequency ratios from
C♯4 gave no matching upper pairs. C4 and D4 did have weak direct
matches with a stronger companion two fundamentals below. Determine
which line is the source before assigning a mechanical resonance.

The [lower companion check](../../scripts/struck-study/README.md#which-line-drives-the-lower-companions)
found repeatable phase differences on C4 and D4 even before the
fundamental phase correction. Taking the stronger lower peak as
the source missed the expected sideband balance by 15–19 dB.
Neither pickup template predicted the omitted lines reliably.
Stronger peaks near 1995 Hz on C4 and 1880 Hz on D4 also failed
as single sources for the pair. Keep the physical model unchanged.

The [pickup mixing comparison](../../scripts/struck-study/README.md#does-first-order-pickup-mixing-miss-the-observed-pairs)
held motion and feedback fixed on 143 strikes. The solver already
uses the full nonlinear field. Compared with the first-order
diagnostic, the median reduction in opening 2–6 kHz spectral error
was 0.053 dB on the original assembly and 0.026 dB after retuning.
Some weak peaks changed considerably, yet all pair detections
stayed the same. Both assemblies missed the recorded pairs. Their
median excess level between harmonics was about 17 dB.
Retain the full readout and treat first-order estimates of individual
weak lines with caution.

## What to constrain

Keep **one effective hammer mass** for now. In the [expanded inertia test](../../scripts/struck-study/README.md#does-effective-hammer-mass-vary-with-the-tip),
grading mass by tip height slightly improved the fit on 206 training
strikes. Excursion error on 144 reserved strikes rose from 1.687 to
1.725 dB. With speed, force and base mass fixed, the height term improved
attack on only 25 of the 52 affected strikes.

The shared fit selected 5.5 g and reached the force limit. That is a
model estimate. The manual describes tip hardness and height, and the
11 g literature value lacks a verified measurement uncertainty. A tight
mass constraint would require pivot inertia and the effective strike
lever arm. Contact duration or measured hammer speed could help separate
mass from stiffness and speed. See the [units audit](../../scripts/struck-study/low-scaling.md).

## Reproduce the work

Run the public checks from the repository root with the private study
environment variables unset.

```sh
go test ./internal/lab/fit/modal ./internal/study/struck ./cmd/studies
go vet ./internal/lab/fit/modal ./internal/study/struck ./cmd/studies
```

The [full log](../../scripts/struck-study/README.md) retains the commands,
assumptions and negative results. The [bass panel](../../scripts/struck-study/README.md#bass-mechanisms-across-hard-strikes)
requires earlier register and loss fits. Private studies need authorized
recordings and separate output directories outside the checkout.
