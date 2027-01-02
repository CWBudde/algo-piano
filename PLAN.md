# Predictive keyboard instrument modelling

## Goal

Build a playable physical piano whose behaviour we can predict from its construction,
the player's actions and the current vibration of the instrument. Use recordings to
estimate those properties and test the predictions. A useful model should explain
what happens when the player strikes at an unseen speed, repeats a ringing note,
changes the pedal or voices the hammer differently.

Give each electric piano and harpsichord its own physical model. Keep all existing
synthesis engines available as instruments, fitting tools and reference points.
Offer live synthesis and prerendered playback independently of the choice of engine.

This is a roadmap. The milestones below are proposed work. They do not change
shipping defaults, authorize asset replacement or grant permission to publish banks.

## Milestones and current research

Start with the [research status](docs/experiments/campaign.md),
[second campaign](docs/experiments/identification.md),
[training versus withheld errors](docs/experiments/fit-gap.md),
[multi-start calibration](docs/experiments/multistart.md),
[fixed-tuning search](docs/experiments/fixed-tuning.md),
[mechanical regularization](docs/experiments/regularization.md),
[soft treble analysis](docs/experiments/soft-treble.md),
[hammer and radiation loop](docs/experiments/action-loop.md),
[bridge force and shared soundboard](docs/experiments/bridge-loop.md),
[factory scale and coupled body](docs/experiments/steinway-field.md) and
[moving bridge calibration](docs/experiments/bridge-mobility.md).
Use the broad benchmark to decide which changes enter the isolated research
reference. Keep individual mechanism studies as diagnostics. A checked study
below records an investigation, even when its hypothesis failed.

### A. Convincing isolated acoustic notes

- [x] Define a joint physical baseline and separate development from validation.
      Use both solvers on 24 development keys. Exclude eight keys from this
      campaign, including the keyboard stiffness estimate.
- [x] Implement a resumable comparison loop with energy, outlier and
      cross-dynamic checks. Retain the incumbent when a change fails.
- [x] Run the [first campaign](docs/experiments/campaign.md#first-campaign).
      Five consecutive proposals missed the promotion criteria. The
      original joint calibration scored 0.50256 whole-note distance, 1.63 cents
      median peak error and 1.56 dB median decay error. The D7 diagnostic
      and dense-data comparison completed separately.
- [x] [Separate excitation and loss before joint calibration](docs/experiments/identification.md).
      The best joint procedure lowered mean error by 0.69%.
      Only 9 of 24 keys improved.
      Without F7, error rose 0.36%. The bass
      upper-partial median offset was 0.53 cents. On the Disklavier,
      brightness error fell by 0.99 dB but whole-note error rose.
- [x] [Compare training and withheld strikes](docs/experiments/fit-gap.md)
      across all eleven saved procedures. The reference scored 0.46972
      in training and 0.50256 withheld. Most error persisted in the same
      bins. The largest contributions came from upper bass partials and
      the treble fundamental. The model's attainable accuracy remains open.
- [x] [Test longer joint searches from multiple starting points](docs/experiments/multistart.md).
      After 314,904 renders training error reached 0.41144 and withheld
      error 0.47386. Nineteen keys improved. Median pitch error rose
      from 1.63 to 2.55 cents, so the unrestricted fit failed.
- [x] [Fix tuning and stretch and extend the search](docs/experiments/fixed-tuning.md).
      The 248-step fit became the starting point for the bridge study.
      Withheld distance fell 7.89% to 0.46292, with 1.78 cents median
      pitch error and 1.24 dB decay error. The 504 and 1,016 step
      extensions improved training error but failed promotion.
- [x] [Prefer smaller mechanical changes in near-ties](docs/experiments/regularization.md).
      After 1,211,040 training renders the best withheld mean was
      0.46957 at 504 steps. Soft E6 stabilized, but soft D7 and F7
      worsened at that budget. The fixed 248-step fit won that comparison.
- [x] [Compare soft D7 and F7 over time](docs/experiments/soft-treble.md).
      Both solvers concentrate the attack too tightly. Frequencies
      below 1.2 kHz account for roughly half the error. Relative to
      the initial fundamental level, the middle of D7 is too strong
      and the middle of F7 too weak in both microphone views.
- [x] [Test hammer and bridge excitation, radiation and recording weights](docs/experiments/action-loop.md).
      The loop stopped after five rejected rounds. The force-driven mode
      improved 17 keys but reduced the mean only 0.124%. The short DWG
      attack was already present before the board. No challenger passed.
- [x] [Fit bridge force, wire geometry and shared radiation](docs/experiments/bridge-loop.md).
      The 71-round run established round 43 as the isolated-note research
      reference. Mean withheld distance fell 13.17% from 0.46292 to
      0.40196. Twenty-one keys improved. Pitch and decay medians were
      1.99 cents and 1.12 dB. The best subsequent gain was only 0.64%.
- [x] [Check fixed wire counts and one spatial soundboard](docs/experiments/bridge-loop.md#can-we-keep-a-consistent-physical-instrument).
      After refitting, the fixed layout cost 0.00012 with separate boards
      and 0.00123 with one position-dependent response. The spatial fit
      with fixed counts reached 0.42358. Actual construction, a common
      vibrating body and soft treble radiation remain unresolved.
- [x] [Fit a fixed Model B scale and one spatial response](docs/experiments/steinway-field.md).
      On 20 December 2026, step 7 became the two-solver research
      reference at 0.38074. Twenty keys improved over bridge round 43.
      Median pitch and decay errors were 2.01 cents and 0.95 dB.
      Six further attempts missed promotion. Omitting positions from
      the field fit exposed weak prediction between calibrated keys.
- [x] [Investigate low-frequency treble decay](docs/experiments/treble-body.md).
      A second decay family improved the middle of soft D7 and F7.
      Their 10 ms energy concentrations remain about twice the recorded values.
- [x] [Test a passive moving support with 24 unisons](docs/experiments/board-coupling.md).
      The separate coupled solver reached 0.37897 after recalibration
      against 0.37618 for its rigid control. Damping of unstruck strings
      strongly affected stored energy. Actual bridge mobility remains unknown.
- [x] [Constrain a dense bridge and retune the instrument](docs/experiments/bridge-mobility.md).
      Compare [independent measurements](docs/experiments/bridge-evidence.md),
      gauge-based string masses, passive losses, acoustic readouts and longer
      fitting. At 960 proposals the gauge plate scored 0.37199 and the
      rigid power-law arm 0.37140. At 1,472 they reached 0.37196 and
      0.37151. Both use a separate coupled solver.
- [x] [Test velocity continuity on the connected instrument](docs/experiments/bridge-touch.md).
      Swept 24 keys and all 127 velocities per split. Retuning mechanical
      cancellations reached 0.37000 and 0.37023 under two continuity
      criteria. Retain Level at 0.37023 for coupled research. All 7,992
      adjacent steps starting at velocity 16 or above stayed below 3 dB
      in both output measures. Very soft velocities remain open.
- [x] [Test prediction at omitted positions](docs/experiments/bridge-spatial.md).
      Across 18 controls, broadening the acoustic resonances reduced
      alignment sensitivity. The spatial gain depended on one key.
- [x] [Test hammer launch, gravity and let-off](docs/experiments/hammer-launch.md).
      Across nine gaps, a shared curve kept steps below 2.62 dB at
      MIDI 1–32. It retained only 10.36 dB median broadband rise at
      nominal regulation. Actual low-speed control remains uncalibrated.
- [x] [Test low-speed felt loss and wire heights](docs/experiments/hammer-felt.md).
      The conservative fit retained 21.39 dB of median broadband rise
      with no steps above 3 dB in 20,088 quiet intervals. Prediction
      error rose from 0.37088 to 0.37141. Keep Level as the reference.
      [Measured felt behaviour](docs/experiments/felt-evidence.md)
      does not establish a minimum speed for this piano.
- [x] [Check spatial radiation against omitted keys](docs/experiments/bridge-position.md).
      A width contrast improved error by 2.85% at calibrated keys.
      The average gain at omitted positions depended on F3. Keep the
      uniform broad response as the spatial transfer control.
- [x] [Estimate soundboard pressure from geometry](docs/experiments/bridge-geometry.md).
      Restricting the projection to resonances below 200 Hz reduced
      omitted-position error by 1.20% across three resonance grids.
      E2 worsened on all three. [Measured boards](docs/experiments/measured-board.md)
      support spatial cancellation but leave the Model B shapes uncertain.
- [x] [Combine quiet hammer mechanics and low-band radiation on the coupled model](docs/experiments/combined-calibration.md).
      After hammer recalibration, omitted error fell to 0.36648,
      1.01% below Level with 18 of 24 key means improved. The worst
      quiet step was 2.97 dB at F7. The final acoustic refit scored
      0.36702. Soft C6 remains worse than Level.
- [x] [Repeat the hammer search without low-band projection](docs/experiments/matched-calibration.md).
      Three paired searches averaged 0.36602 without projection
      versus 0.36635 with it. The ranking changed with the random seed.
- [x] [Limit the final acoustic adjustment using the training dynamics](docs/experiments/matched-calibration.md#can-we-decide-when-to-stop-without-seeing-the-omitted-velocity).
      All six comparisons retained the existing field. This avoided
      the regression from the unrestricted acoustic update.
- [x] [Trace the soft C6 regression](docs/experiments/matched-calibration.md#why-did-soft-c6-regress).
      Wire heights accounted for 96.8% of the guard hammer's soft
      regression. Only 58 of 1,089 positions passed the step screen.
      The three wire contributions cancel strongly around 427 ms.
- [x] [Test unison loading, independent wire damping and hammer compliance together on C6](docs/experiments/unison-contact.md).
      Mean omitted-velocity error fell from 0.31437 to 0.31047.
      The largest step stayed below 2.85 dB, but the soft fundamental
      fell 13.34 dB below the recording at 427 ms. Keep the existing
      checkpoint for comparison. The cancellation remains unresolved.
- [x] [Measure and fit the frequency spacing of the three C6 strings](docs/experiments/c6-spacing.md).
      Copying the recorded intervals moved the worst soft deficit
      from 427 to 299 ms. The training fit reduced mean held error
      from 0.31437 to 0.31013 but left a 12.70 dB deficit at 427 ms.
      Keep the comparison checkpoint. All nine gaps passed.
- [x] [Separate initial amplitude and phase from later C6 decay](docs/experiments/c6-forecast.md).
      The first 200 ms failed to predict the later fundamental.
      With full-strike amplitudes and phases, the soft stereo level
      error was 1.14 dB RMS using the recordings' frequencies and rates
      versus 5.53 dB with the simulation's three components.
- [x] [Test optimal excitation of the full coupled C6 response](docs/experiments/c6-response.md).
      Independent pushes matched the normalized soft fundamental
      within 0.11 dB RMS but raised the attack by 25.42 dB.
      None of the three force shapes could keep the original attack
      and satisfy the hammer work and reversal bounds together.
      The minimum phase-sensitive soft tail residual was 16.54%
      of recorded fundamental energy. Retain the checkpoint.
- [x] [Fit the C6 decay through a passive hammer](docs/experiments/c6-inverse.md).
      Fitting the other two velocities reduced the soft fundamental
      error from 6.25 to 4.52 dB RMS. At 427 ms, 4.63 dB of the
      5.20 dB gain came from less cancellation. Mean held spectral
      distance fell 2.39% to 0.30686, with small regressions at medium
      and loud. The soft-only fit failed to transfer. Keep the checkpoint.
- [x] [Calibrate C6 hammer contact and string mechanics together](docs/experiments/c6-joint.md).
      Mean omitted spectral distance fell from 0.30686 to 0.28698.
      Soft and medium fundamental error fell to 3.11 and 0.46 dB RMS.
      The soft deficit at 427 ms fell to 4.03 dB, but the model was
      4.81 dB high at 853 ms. The second partial accounted for 65%
      of the loud regression. Keep this as a research result on C6.
- [x] [Trace the loud C6 second partial through contact, string loss, interference and radiation](docs/experiments/c6-partial.md).
      Stronger intrinsic damping explains the extra 1.03 dB mean
      deficit after joint fitting. With loud omitted, the simulated
      H2/H1 energy ratio barely changed at hammer release. The late
      acoustic ratio rose 1.78 dB from medium to loud against 12.86 dB
      recorded. Phase alignment alone fell short in all 17 windows.
- [x] [Fit C6 against H1 and H2 with adjustable frequency-dependent loss](docs/experiments/c6-dual.md).
      Pooled held two-partial RMS fell from 5.49 to 5.20 dB. All
      three omitted H2 decays improved, but all three fundamentals
      worsened. Mean spectral distance rose 7.59% to 0.30876.
      Keep the previous joint fit as the research baseline.
- [x] [Trace C6 hammer excitation across velocities 1–127](docs/experiments/c6-excitation.md).
      Matched-speed tests isolate a large difference in contact response.
      Stiffness and rate loss have the largest average effects. The fit
      with a 12.21 dB brightness increase predicts strong cancellation
      near velocity 65, where there is no reference recording. Protecting
      training H1 accuracy would have rejected all three prior regressions.
- [x] [Fit C6 with a limit on H1 loss and the first-window H2/H1](docs/experiments/c6-contrast.md).
      Mean omitted distance was 0.28665 and 0.29274 in two random streams
      against 0.28698 for the joint fit. Keep the joint fit. All five
      development keys from 84 up are least bright at medium in the first window.
- [x] [Fit one smooth hammer law across keys 81, 84, 88 and 93](docs/experiments/c6-law.md).
      It failed the preset rule in all three streams and met the training
      limits in none of nine fits. Separate hammers reproduce the loud
      brightness on 81, 84 and 88 only when loud is in the training set.
- [x] [Predict the hammer of omitted keys 88 and 84 from their neighbours](docs/experiments/c6-omit.md).
      The law failed the preset rule. It beat interpolation in none of three
      streams on 88 and two of three on 84. Unknown wire heights and hammer
      face cause 53–87% of the loss. The error at 93 is outside its hammer.
- [x] [Refit strings and hammer with equal wire heights and an even face](docs/experiments/c6-refit.md).
      Free heights and face fit 81 and 84 better by 0.027–0.067, mostly at
      pp, but failed the preset test on omitted strikes in all three
      streams. They are unproven and must not be used in a prediction.
- [x] [Repeat that test on 64, 67, 70 and 73 with pp always in the training set](docs/experiments/wire-heights.md).
      Free heights and face fit the training strikes better in all 24 cases
      but were behind on omitted strikes in two of three streams and level
      in the third. Use equal heights and an even face in every prediction.
- [x] [Refit the acoustic field with equal wire heights and an even face](docs/experiments/field-refit.md).
      It failed the preset rule. The new field predicted keys 60 to 88
      0.005–0.007 better in every stream and 93, 98 and 101 worse. Keep the
      present field.
- [x] [Find out what limits the keys from 93 up](docs/experiments/treble-limits.md).
      Neither a far richer soundboard nor a wider string search passed the
      preset rule. The later fundamental stays wrong, which points to the
      string model. D7 needs its wires about 17 cents apart, but the search
      allowed 8.
- [x] [Test whether the treble fundamental needs six decaying tones](docs/experiments/treble-tones.md).
      It failed the preset rule because of 93, where the decay depends on
      loudness. On 98 and 101 six tones clearly beat three, and on 98 the string
      model already does as well as three free tones.
- [x] [Refit the acoustic field on 60 to 88 without the top keys](docs/experiments/middle-field.md).
      It failed the preset rule with seven of ten keys closer instead of
      eight. Leaving out the top keys does not help. Keep the present field.
- [x] [Predict omitted keys from 62 to 84 with one smooth hammer law](docs/experiments/middle-law.md).
      It failed the preset rule. The law was no better than interpolating
      between the neighbours, 0.266 against 0.268. Own hammers reach 0.237,
      but lead by only 0.014 on strikes that nothing has heard.
- [x] [Fit the hammers from 60 to 88 with a weak pull towards the smooth law](docs/experiments/hammer-pull.md).
      It failed the preset rule. Omitted strikes were slightly worse at every
      strength, 0.262 against 0.260. Keep the separate hammers.
- [x] [Search the treble strings properly and add a second direction of vibration](docs/experiments/string-search.md).
      Both passed their preset rules. Omitted strikes of 93, 98 and 101 improve
      from 0.647 to 0.601 with the new search and to 0.558 with the second
      direction, which also helps on 88.
- [x] [Test the second direction on the nine keys from 60 to 84](docs/experiments/middle-direction.md).
      It passed the preset rule, but omitted strikes improve only from 0.267
      to 0.263 and C6 gets worse. Use it from 88 up only.
- [x] [Bound what a new acoustic field could gain with the new strings of the top keys](docs/experiments/top-field.md).
      Own gains per key lower the heard distance by only 0.009, and the
      preset limit asked for 0.03. Do not refit the field.
- [x] [Measure the background of the original recordings](docs/experiments/background.md).
      It failed the preset rule. Most of the low sound at pp on 98 and 101
      belongs to the strike. Neighbouring keys share it, and the model
      misses its level and pattern.
- [x] [Test whether one low knock shared by the top keys predicts a key it has not heard](docs/experiments/shared-knock.md).
      It passed the preset rules and removes 59 to 86% of the late low error
      on 98 and 101 at mf and ff. The knock of the model ends at 720 Hz and
      lacks most of it.
- [x] [Extend the knock of the model up to the top notes](docs/experiments/wide-knock.md).
      It passed the preset rule. Omitted strikes of 98 and 101 fall from 0.514
      and 0.528 to 0.481 and 0.483, and no other key gets worse. 98 passes only
      narrowly.
- [x] [Refit strings and hammers of the top keys with the new knock](docs/experiments/knock-refit.md).
      It failed the preset rule. Heard strikes improve from 0.412 to 0.404, but
      omitted ones rise from 0.442 to 0.449. Keep the old strings and hammers.
- [x] [Find out why omitted ff strikes from 60 to 84 are much further away than heard ones](docs/experiments/three-dynamics.md).
      Two strikes leave strings and hammer open. A fit to pp, mf and ff closes
      the whole gap at ff at a cost of 0.005. The hammer law holds.
- [x] [Find out whether loudness changes the strings or a second set only adds freedom](docs/experiments/own-strings.md).
      Own strings at mf gain 46% of what they gain at ff. The limit was 50%, so
      the rule for a change with loudness holds narrowly. But pp stands out
      more than ff, which a tighter string at ff cannot explain.
- [x] [Measure whether loud notes start sharp and settle, as the tension of their strings predicts](docs/experiments/loud-pitch.md).
      They do so on only 10 of 18 keys, and the partials of a note disagree.
      The mixture of the wires seems to change with loudness, not their tension.
- [x] [Test whether uneven hammer contact predicts this change](docs/experiments/uneven.md).
      The wire heights of the existing fits do not. They beat 83% of random
      assignments at mf and 8% at ff, and 95% were needed.
- [x] [Fit the plain keys outside 60 to 84 to all three dynamics](docs/experiments/outer-keys.md).
      One setting is enough on eight of nine keys, not on 93. The mean over
      all 18 is 0.273, so even heard strikes miss the goal of 0.25. Without
      93, 98 and 101 it is 0.232.
- [x] [Test whether a key from 46 to 84 can take strings and hammer from its neighbours](docs/experiments/neighbour-keys.md).
      It cannot. The mean distance doubles from 0.237 to 0.482. Playback does
      not need it either, because recordings exist for every key from 24 to 107.
- [x] [Test whether the method works on plain keys that did not shape it](docs/experiments/fresh-keys.md).
      Not well enough. 13 such keys have a mean distance of 0.301, where 0.25
      was allowed. The development keys in the same range have 0.235.
- [x] [Look for a soundboard that suits keys it has not heard](docs/experiments/shared-board.md).
      None found. The best of 48 designs is no better than no soundboard at all,
      0.290 against 0.288. The present one only helps the keys that shaped it.
- [x] [Test whether the computed plate drains the wrong notes](docs/experiments/smooth-plate.md).
      Only key 55 clearly suffers from it. Without sharp resonances the mean
      falls by 0.004, where at least 0.010 was needed. The plate stays.
- [x] [Test whether a soundboard of its own helps a key at a loudness it has not heard](docs/experiments/own-board.md).
      It does. The mean distance there falls from 0.336 to 0.281. Keys from 43
      to 57 gain most, keys from 79 upwards almost nothing.
- [x] [Find out how close any prediction can come](docs/experiments/recorded-limits.md).
      A recording of the same key at another loudness has a distance of 0.252.
      The model has 0.281. A plate that drains the high notes less was planned
      but dropped, because it has little left to gain.
- [ ] [Fit soundboards to all three strikes of the 28 open plain keys and listen to them](docs/experiments/every-board.md).
      (2027-01-02) — partial: fitted. The mean distance at heard strikes is
      0.241, where 0.25 was allowed. The listening page is ready but not rated.
- [ ] [Make each key get louder as the recordings do](docs/experiments/c6-handoff.md#proposed-next-experiment).
      The fits never saw the loudness. From pp to ff the model is off by 5 dB
      in the mean and by up to 15 dB.
- [ ] Fit a soundboard for every other plain key and use them for playback.
- [ ] Find what the model lacks on 93, 98 and 101. Much of their distance is
      the swelling and fading of the note, and on 98 and 101 sound below it.
- [ ] Find out why the fundamental of 93 fades faster the louder it is struck.
      Uneven hammer contact can describe it but does not predict it.
      (2026-12-31) — partial: [faster decay is ruled out](docs/experiments/faster-fade.md). A different
      mixture of the same tones predicts it with six tones and just misses the
      preset limit with three. What changes the mixture remains open.
- [ ] Reach mean one-second spectral distance ≤ 0.25, median fundamental
      error ≤ 3 cents and median decay error ≤ 3 dB on development data.
- [ ] Verify on the [eight reserved keys](docs/experiments/campaign.md#reserved-keys), without using them for model
      selection. Test monotonic launch and smooth timbre across MIDI 1–127,
      median level error ≤ 2 dB where gain is reliable, repeat stability,
      and listening quality. Keep a purely physical path with no stored
      recording-specific excitation or correction.

### B. Convincing whole instrument

- [ ] Calibrate the 88-key scale and coherent body, preserve unison behaviour,
      and validate bridge transfer, restrikes, chords, dampers and pedals
      against independent observations. See [mechanical scope](#hammer-and-strings)
      and [instrument fitting](#fit-the-whole-instrument).

### C. Production playback

- [ ] Verify native and WASM cost, latency, polyphony and live versus cached
      playback, then evaluate web and plugin integration against existing
      engines. Follow [verification and release](#6-verification-and-release).

The numerical thresholds are provisional. Establish their relationship to
repeatability and listening before promoting a model to playback. The detailed
research history and other instrument tracks remain below.

## Starting point

The current fitted acoustic paths all synthesize audio live. They use three timbre
anchors at MIDI 32, 80 and 127. Those positions can be assignments to recordings
labelled soft, medium and hard. They need not be measured hammer velocities.
Below 32 the softest fitted profile is reused with level scaling. The DWG hammer
pulse can still vary. Balanced Dynamics calibrates loudness separately from timbre.

| Existing engine | What it computes | What to keep and improve |
| --- | --- | --- |
| [DWG](piano/fitted.go) | Dispersive, lossy string loops with fitted spatial excitation and a simplified hammer pulse | Preserve the fitted voice. Reuse the string solver for two-way contact and physically constrained excitation. |
| [Modal](piano/modal_group.go) | Damped resonators with shared frequencies and losses, layer-specific complex excitation and nominal hammer compensation | Preserve the measured voice. Add a solver whose modes, forces and pickup positions follow the instrument geometry. |
| [Resonator Hybrid](internal/hybrid/README.md) | Spectral feedback, reconstructed attack, corrective resonators and a separately fitted sustain where available | Preserve attack quality, phase-aware velocity blending and sustain behaviour. Measure which corrections earn their cost. |
| [Spectral](internal/compact/engine.go) (Compact) | Oscillators with time-varying envelopes and shaped noise | Keep the expressive measured envelopes. Tune oscillator, envelope and noise budgets independently against quality and CPU. |

Some instruments use different playback paths under the same labels. CP80, Pianet T
and harpsichord Modal and DWG-family banks prepare complete strikes in the
[web worker](web/study-worker.js) or [native decoder](keyboard/bank.go).
The [strike player](internal/studyvoice/live.go) then transposes and blends them.
Rhodes Mark II has only one source dynamic. Its velocity curve cannot establish how
the real instrument changes timbre with playing force.

- [x] Rename DWG Hybrid to **Resonator Hybrid** in web and VST3 source,
      diagrams, docs and comparison tools. Keep conventional DWG, the Combined
      harpsichord selection, bank identifiers and host parameter IDs. Verified
      with web tests, local Firefox playback and plugin tests.
- [ ] Verify a rebuilt release against old host sessions and automation before
      deployment. The source rename does not update installed binaries.

## Architecture

Keep four decisions separate.

| Decision | Example |
| --- | --- |
| Instrument and configuration | Acoustic grand, upright, Rhodes Mark II, French harpsichord with a selected stop |
| Source of parameters | Physical construction, measured fit or physical fit with a documented residual |
| Solver or synthesis engine | Waveguide, modal, Resonator Hybrid or Spectral |
| Playback | Live or prerendered |

Expose supported combinations explicitly. A physical instrument may use a dedicated
solver. Share DSP primitives, event handling, fitting infrastructure and diagnostics
where the mechanisms agree. Each instrument owns its excitation, vibrating elements,
coupling, damping, radiation or pickup and meaningful controls.

Keep production DSP in Go, shared by native, WASM and the VST3 adapter. Separate
immutable instrument descriptions and prepared data from mutable voice and shared
instrument state. Apply key, pedal and control events at their sample offsets within
a block. Keep fitting, decoding, allocation of large buffers and cache generation
off the audio thread. Provide repeatable offline renders through the same DSP.

## 1. Establish a prediction benchmark first

Start with the **Meta Upright**. It has four independently recorded dynamic layers
per key. The [previous study](scripts/steinway-physical/globalfit/README.md)
held out layer 2 on 75 keys and assumed MIDI 56. The [full-range results](scripts/steinway-physical/full-range/README.md)
report mean one-second spectral errors of 0.22105 for DWG and about 0.10276 for
Modal, with median absolute level error of 1.48 dB after calibration. These are
historical comparisons under that protocol. Recompute baselines for new splits.

- [x] Freeze the [pilot protocol](internal/study/prediction/README.md), prepared
      input hash, six keys, four velocity assignments, preprocessing and metrics.
- [x] Rotate all four held-out strikes on each key. Separate interior from soft
      and hard predictions. Reserve keys 36, 59, 69 and 86 for later validation.
- [x] Refit five pilot arms per fold using only the other three recordings.
      Record [all 120 predictions](internal/study/prediction/results.csv), parameter
      counts, deterministic search budgets and fitting times. Fitted Modal had
      the lowest spectral error on 23 of 24 strikes. Neither single-string
      prototype is ready to replace a shipping voice.
- [ ] Evaluate noisy C7 and higher soft takes separately. Obtain independent
      repeats where possible. This source has only one take per cell.
- [ ] Match radiation and signal paths, check the reduced DWG fit against the
      full search, measure playback cost and establish repeatability and listening
      margins before choosing a solver. Keep final validation keys out of tuning.

| Experiment | Question |
| --- | --- |
| Current fitted DWG | How well does spatial excitation interpolation predict a new strike? |
| Current fitted Modal | How well do shared poles and measured excitation generalize? |
| Physical hammer and DWG | Can contact and string motion explain the velocity dependence? |
| Physical hammer and Modal | Can a constrained modal solver predict the same behaviour? |
| Physical model with limited correction | How much residual correction closes a repeatable gap on unseen data? |

**Decision** — Publish a reproducible internal comparison by register and dynamic,
including failures. Set acceptance margins from baseline repeatability and listening
before selecting a solver. Retain both solvers if they have complementary strengths.
A better fit to the training strikes alone does not qualify a model for promotion.

## 2. Learn from all available dynamics

- [x] [Test three versus six training velocities on the MX100A](docs/experiments/dense-calibration.md).
      Brightness error fell from 7.30 to 5.45 dB. Whole-note error rose
      0.79%. Missing key-release timing limits sustain identification.
- [ ] Extend the [dataset pipeline](internal/lab/dataset/README.md) to describe
      arbitrary, uneven velocity grids per key, repeat takes, pedal state, microphone,
      tuning, recording gain, root pitch, substitutions, source rights and confidence.
      Keep original recordings immutable and retain the gain needed to undo normalization.
- [ ] Distinguish measured hammer speed, MIDI velocity, playback zones and ordinal
      dynamics. Estimate a monotone mapping when speeds are unknown. Report uncertainty.
      Group transpositions and derivatives with their source when splitting data.
- [ ] Inventory dense datasets, including the full Salamander Yamaha C5 source.
      Verify how many distinct strikes and pitches each contains. Use all valid training
      layers, including repeats. Add a dense velocity holdout alongside the Meta pilot.
- [ ] Fit physical properties jointly across velocities. Estimate one continuous
      hammer launch law and shared contact parameters per region with bounded local
      deviations. Increasing the number of recordings should improve the estimate
      without requiring an equally large runtime bank.
- [ ] For measured engines, replace fixed triples in fitters, file formats, decoders,
      dynamics and playback with versioned per-key grids. Preserve phase alignment,
      correlation compensation and engine-specific sustain blending. Select adjacent
      entries at note-on. Allow explicit reduction only after measuring the error.
- [ ] Test one, two, three and many irregular layers, including missing keys and
      unequal layer counts. Check anchor recovery, smoothness at boundaries, very
      soft notes, extrapolation and legacy bank compatibility. Label inferred dynamics
      for single-layer instruments. Preserve independent loudness and timbre controls
      and apply the [level correction](dynamics/dynamics.go) once.

**Exit** — Demonstrate a fit using every valid training velocity from a dense source,
compare with a three-anchor baseline on identical unseen takes and sweep MIDI 1–127.
Report timbre and level separately. Verify legacy presets still reproduce their sound.

## 3. Build the physical acoustic piano

### [Meta Upright follow-up](internal/study/prediction/followup.md)

- [x] Test one, two and three detuned strings under a shared hammer. Spectral
      error fell slightly. The envelope diagnostic worsened on 23 of 24 changed
      predictions. Accurate beating remains open.
- [x] Test one-way bridge and soundboard radiation on both solvers. This gave
      the largest incremental improvement, concentrated in the bass.
- [x] Compare five elastic and dissipative contact settings. Attack error improved
      in 38 of 48 predictions. Across all three experiments mean spectral error
      fell from 0.49287 to 0.44713. The [results](internal/study/prediction/stages.csv)
      cover isolated strikes only. The production models are unchanged.

### [Shared soundboard experiment](internal/study/prediction/shared.md)

- [x] Test bidirectional, frequency-dependent bridge feedback between wires of
      a single note. Verify transfer and decay with synthetic impulses.
- [x] Fit one radiation response across six keys and both solvers per withheld
      velocity. This produced the largest average gain but regressed on C4.
- [x] Compare four hammer substeps, finite strike width and felt relaxation.
      Mean attack error barely changed. The string remains at audio rate.
- [x] Render and verify a synchronized private comparison of source and four
      stages in both solvers. [All scores](internal/study/prediction/shared.csv)
      cover 24 strikes. Overall mean error fell from 0.44713 to 0.42852.
- [x] [Diagnose the C4 regression](internal/study/strikecheck/README.md).
      At velocity 80 the shared board overemphasized the fundamental. The last
      ten frames accounted for 87% of the added DWG error.
- [x] Screen the first four partials of 24 strikes for stable frequency pairs.
      Synthetic pairs were recoverable, but no source pair passed the stability
      checks. The C4 model missed the distinct decay rates across partials.
- [ ] Assess listening preference and validate realistic beating before adopting
      changes. Individual wire tuning and losses remain unresolved.

### [Damping, radiation and unison identification](internal/study/prediction/identification.md)

- [x] Fit a passive frequency-dependent loss curve to training partials in
      both solvers. Median absolute partial decay error fell from 5.76 to
      4.63 dB/s, while overall spectral error increased.
- [x] Refit shared radiation against causal short-time spectra with string
      parameters frozen. C4 at velocity 80 improved in both solvers.
- [x] Jointly search wire count, detuning and bridge load across velocities.
      [All 192 scores](internal/study/prediction/identification.csv) reproduced.
      Final spectral error was 0.43395 versus 0.42852 for the control.
      Multi-wire fits chose zero feedback. Keep the existing voices and leave
      physical coupling validation open.

### [Joint fitting and adjacent-key regularization](internal/study/prediction/joint.md)

- [x] Alternate string damping and hammer excitation updates with shared
      soundboard fitting. Held-out spectral error fell from 0.43395 to 0.40023.
- [x] Compare against an equally budgeted search with adjacent-key priors.
      Mean error fell to 0.39530, almost entirely due to soft E6. Median
      partial decay error increased from 3.08 to 4.74 dB/s. Keep experimental.
      [All 144 predictions](internal/study/prediction/joint.csv) reproduced.

### [Independent decay and soundboard experiments](internal/study/prediction/comparison.md)

- [x] Include partial decay in both joint optimization blocks. Median slope
      error fell from 4.55 to 3.46 dB/s. Spectral error rose by 1.1%.
- [x] Probe the radiation limits and test separate viscous and structural
      damping with fixed mechanics. A 900 Hz cutoff beat 1200 Hz in every
      training fold. The alternative's mean held-out gain depended on soft E♭2.
      [All 144 predictions](internal/study/prediction/comparison.csv) reproduced.
      Keep the unregularized joint baseline for further comparisons.

### [Hammer excitation pilot](internal/study/prediction/excitation.md)

- [x] Couple hammer, strings and bridge at 192 kHz with the joint board
      fixed. Held-out attack error fell from 0.57256 to 0.57186.
- [x] Fit a common strength for two fixed relaxation timescales. Attack error
      reached 0.56590 and overall spectral error remained close to baseline.
- [x] Estimate mass and width on six pilot keys. Attack error reached 0.56167
      but overall error rose from 0.40023 to 0.40851. Keep experimental.
      [All 192 predictions](internal/study/prediction/excitation.csv) reproduced.

### [E♭2 and E2 diagnosis](internal/study/prediction/bass.md)

- [x] Audit the original stereo WAVs, preparation, upright construction
      hypotheses and the fitted signal path. Verify 84 source recordings
      and 16 baseline predictions. Stereo cancellation affects the target.
      The largest tested model sensitivity was hammer stiffness. The
      recordings alone cannot establish a mechanical fault.

### [Independent bass follow-ups](internal/study/prediction/independent.md)

All three tests started from the same joint-fit initialization. Each fold
withheld one velocity across all training keys and excluded MIDI 36, 59,
69 and 86. [All 192 predictions](internal/study/prediction/independent.csv)
cover six pilot keys and both physical solvers.

- [x] Fit against stereo channel powers. Stereo-power error fell from
      0.42140 to 0.37875, but mono error rose from 0.40023 to 0.42716.
- [x] Give weak overtones more weight with compressed third-octave bands.
      Mean mono error fell to 0.39161. The gain came from the extreme
      velocities. Interpolation was slightly worse.
- [x] Constrain hammer stiffness around a smooth 84-key trend. The E♭2–E2
      attack brightness error gap fell from 14.93 to 7.45 dB. Mean mono
      error fell to 0.39295, with the overall gain concentrated on E6.
- [x] [Combine balanced weighting and bounded stiffness](internal/study/prediction/combined.md).
      The recordings calibrate one set of mechanics per key across training
      velocities. Each prediction drives the physical solver with a new hammer
      speed. Mean spectral error fell to 0.38841 and the bass error gap to
      7.23 dB. Almost all the improvement over the joint control came at
      the extremes. Use this as a research reference for isolated strikes.
- [x] [Test a separate moderator felt strip](internal/study/prediction/moderator.md)
      in series with hammer felt. Medium-velocity E♭2 brightness error fell
      from +14.32 to +8.56 dB, but the strip darkened E2 too much. Overall
      spectral error rose to 0.40207. Keep the combined control as reference.
      The recording does not identify the actual felt arrangement.
- [x] [Test spatially varying soundboard radiation and bridge response](internal/study/prediction/spatial.md).
      Compare uniform and position-dependent local modes, then add passive
      feedback. Spectral error fell 0.28% to 0.38732, mostly on E2 and E6.
      The mean absolute E♭2–E2 brightness error gap stayed near 7.3 dB.
      The recording cannot identify rib geometry or microphone response.
      Keep the combined reference.
- [x] [Repeat the bass and board diagnosis on Steinway B](internal/study/prediction/steinway.md).
      Match three dynamics and 81 calibration keys on both instruments.
      At nominal 80 the recorded E♭2 minus E2 brightness contrast reversed
      (+5.76 dB grand, −7.73 dB upright). The combined fit predicted a
      positive contrast on both. Local feedback barely changed the result.
      The recordings cannot isolate construction from playing and capture.
- [x] [Diagnose Steinway treble decay](internal/study/prediction/treble.md).
      The first E6 fundamental dip occurs around 256–299 ms in the recordings
      and 469 ms in the soft and medium predictions. Mono cancellation
      deepens the dip. The background floor did not explain the error.
      Removing detuning, bridge feedback or frequency-dependent loss hurt
      sustain. Wider symmetric spacing brought the second dip too early.

### [Steinway unison experiments](internal/study/prediction/unison.md)

Each experiment starts independently from the combined fit. The E6 control
sustain errors were 0.8354 in mono and 0.4813 against stereo channel power.

- [x] Fit individual wire offsets across training velocities. E6 errors fell
      to 0.4302 and 0.2710. The mean first and second dip timing errors
      fell from 128 and 199 ms to 43 and 100 ms.
- [x] Test unequal hammer contact through per-wire clearances. E6 errors
      fell to 0.6053 and 0.4558. Soft and medium fits hit the gap limit.
- [x] Test reciprocal weighted bridge feedback. E6 errors fell to 0.5025
      and 0.3927. The first dip depth improved most in this test.
- [x] [Compare fine symmetric and independent tuning](internal/study/prediction/symmetric.md).
      Equal spacing recovered 76% of the E6 mono improvement and 63% of
      the stereo improvement. Independent tuning won both metrics for
      all six E6 predictions. C4 showed no material advantage.
- [x] [Fit contact and bridge coupling after tuning](internal/study/prediction/interaction.md).
      E6 mean sustain errors rose to 0.6696 mono and 0.3426 stereo.
      Maximum hammer gaps more than doubled soft-strike error before
      bridge fitting.
- [x] [Refit the bridge after tuning with zero hammer clearances](internal/study/prediction/tuned-bridge.md).
      E6 sustain errors fell to 0.3083 mono and 0.2370 stereo. Second
      dip timing error rose from 100 to 156 ms. C4 and B♭4 were unchanged.
- [x] [Extend bridge strength and participation](internal/study/prediction/bridge-range.md).
      E6 chose strengths 8 and 6 on two folds. Both lost the second dip.
- [x] Jointly refine tuning and bridge parameters. E6 mono sustain error
      fell to 0.2985, channel-power error rose to 0.2634.
- [x] Validate on six additional three-wire keys. Joint fitting reduced
      mean errors by 6.7% and 8.0% versus the bounded bridge reference,
      with fewer detectable beating minima.
- [x] [Refine jointly within the original limits](internal/study/prediction/beats.md).
      Retained both dips on all six E6 predictions and reduced six-key
      sustain errors by 6.2% and 7.1%. Use as the study reference.
- [x] [Test an explicit timing and depth penalty](internal/study/prediction/beats.md).
      E6 dip depth improved, but soft sustain worsened and the six-key
      dip penalty fell only slightly. Keep it as a diagnostic.
- [x] [Test shared passive bridge impedance across seven treble keys](internal/study/prediction/impedance.md).
      Three gain anchors and one shared pole raised held-out sustain
      errors by 2.4% mono and 3.8% against channel power. Dip counts
      were unchanged. Retain the independent bounded fit.
- [x] [Fit a shared bridge resonance with spatial participation](internal/study/prediction/resonance.md).
      A single mode increased F6 versus G♭6 contrast in all three folds.
      Seven-key sustain errors fell to 0.5454 / 0.4810 versus the smooth
      profile, still above independent fitting. Mode parameters varied
      across folds. Keep the bounded independent reference.
- [x] [Fit intrinsic damping and shared bridge load together](docs/experiments/joint-loss.md).
      Training loss fell 5.0% versus the shared resonance. Held sustain
      errors rose 1.9% mono and 2.6% against channel power. G6 accounted
      for most of the regression. Keep independent bounded fitting.
- [x] [Diagnose the soft G6 regression](docs/experiments/soft-g6.md).
      Both channels recover by 427 ms while the prediction fades. Three
      quiet frames contribute 51% of the error increase. Retain the take.
- [x] [Test velocity-dependent hammer contact on G6](docs/experiments/g6-contact.md).
      Both solvers recover some swell. Pooled error fell 26.7% but
      channel-power error rose 1.8%. Keep the bounded reference.
- [x] [Test nine G6 hammer speed curves](docs/experiments/g6-speed.md).
      All hit the clearance limit. The lowest training loss predicted a
      fade and all missed the first dip. Keep the bounded reference.
- [x] [Test G6 compression and hysteresis](docs/experiments/g6-felt.md).
      All 18 laws selected the largest clearance. A lower exponent improved
      swell but worsened sustain. Keep the bounded reference.
- [x] [Fit G6 hammer mass and stiffness jointly](docs/experiments/g6-mass.md).
      All 15 pairs reached the gap limit. The training winner improved
      attack but predicted a fade. Keep the bounded reference.
- [x] [Test two string polarizations on G6](docs/experiments/g6-axis.md).
      Bridge exchange with different losses and radiation cut training error
      5.1% but raised pp sustain error 29.3%. Keep the single-axis reference.
- [x] [Cross-validate beat rate, depth and timing](docs/experiments/beat-profile.md).
      Scoring beats during mechanical refinement reduced held-out rate error
      17%. Fitting gaps too improved sustain but worsened beat depth.
- [x] [Fit the full fundamental envelope with a fixed hammer](docs/experiments/beat-envelope.md).
      Held-out envelope error fell 3.25% across seven keys. Dip timing
      did not improve and both solvers still missed the soft G6 swell.
- [x] [Estimate three shared modes and predict later beating](docs/experiments/shared-poles.md).
      The first 200 ms predicted 15 of 33 dips. On soft G6 the fitted
      modes left at least 40.5% of the later fundamental energy unexplained.
- [x] [Trace the 1575.5 Hz component in both G6 microphones](docs/experiments/g6-component.md).
      All six first-second channel fits selected the region. At ff, phase
      cancellation cost 8.4 dB at 1575.5 Hz and the mono fit omitted it.
- [x] [Fit shared stereo FIRs after frozen Steinway mechanics](docs/experiments/mic-fir.md).
      At 10 ms, filter error on withheld keys and velocities fell 20.0%
      in stereo while mono error rose 0.94%. Soft G6 still faded.
      Keep the filters experimental and defer joint optimization.
- [x] [Compare two bridge radiation outputs through 10 ms stereo FIRs](docs/experiments/mic-radiation.md).
      Adding differential motion cut stereo error 4.25% on familiar keys.
      On withheld keys and velocities stereo error rose 0.43% and mono
      error rose 6.85%. Keep the single-output reference.
- [x] [Trace G6 wire motion before radiation](docs/experiments/g6-wires.md).
      The pp holdout selected zero bridge feedback. A fixed complex gain
      per wire across the fundamental band allows at most 0.67 dB of
      pp versus ff swell contrast. The recordings differ by 21.01 dB.
- [x] [Repeat the G6 wire test with fitted hammer clearances](docs/experiments/g6-gap-wires.md).
      Staggered contact permits a fixed mix that matches the pp and ff
      changes together. No fixed gain and phase per wire across the band
      matches all three recorded changes within 2 dB in either solver.
- [x] [Measure G6 bridge transfer independently of fitting](docs/experiments/g6-mechanics.md).
      Positive coupling transferred vibration to untouched wires. Every
      positive strength tested worsened the soft fundamental envelope.
- [x] [Trace the missing G6 frequency through the tuning search](docs/experiments/g6-mechanics.md).
      The unison search stopped at 1576.97 Hz. Forcing 1575.5 Hz improved
      the best possible fit to five of six individual microphone signals
      but raised spectral error with the physical readout.
- [x] [Fit G6 unison tuning and hammer clearances together](docs/experiments/g6-joint.md).
      With microphone guidance all three folds placed a wire near
      1575.5 Hz. Held-out spectral error rose 5.0% versus clearances
      alone. The spectral-only joint fit gave the best envelope RMSE,
      but both joint fits missed the soft swell and loud fade.
- [x] [Test polarization with frequency-dependent bridge radiation](docs/experiments/g6-radiation.md).
      Held spectral error rose 9.0% versus clearances alone. Across all
      three calibrations the best resonant setting shared by both solvers
      still missed at least one recorded change by 8.12 dB. Keep the
      existing physical reference.

### Hammer and strings

- [x] [Measure displacement and velocity feedback on isolated Steinway strikes](docs/experiments/hammer-feedback.md).
      Restoring wire displacement reduced spectral error 26.2% on the
      six-key panel. Direct velocity gave little advantage over the
      research model's indentation history. Keep that reference.
- [x] [Compare repeated strikes on ringing strings with independent overlays](docs/experiments/restrike.md).
      Median absolute impulse change reached 12.1% for loud then soft,
      versus 0.7% in reverse. Comparison with recorded repeats remains open.
- [x] [Audit repeated-strike energy at 48, 96 and 192 kHz](docs/experiments/restrike-energy.md).
      Wire return covered 98.3% of summed rebound gains at 48 kHz.
      Contact added energy in some simulations, especially DWG bass
      repeats. Overall damping masked the excess at all three rates.
- [x] [Correct DWG hammer width, felt damping and Modal contact work](docs/experiments/contact-balance.md).
      The research solver passed all 15,552 repeat energy checks at
      three rates. With frozen calibrations, held spectral error fell
      0.27% for DWG and rose 0.64% for Modal. Playback remains open.
- [x] [Recalibrate both corrected solvers on the six Steinway keys](docs/experiments/contact-refit.md).
      Held spectral error fell 0.31% from frozen settings and 0.12% from
      the original solver and fit. Soft notes improved 3.90% against the
      frozen fit. Loud B♭4 drove the loud regression. All 15,552 repeat
      energy checks passed. Playback adoption remains open.
- [x] [Isolate the loud B♭4 regression](docs/experiments/bb4-contact.md).
      Detuning and weaker damping caused a late fundamental swell in
      both solvers. Stronger bridge coupling reduced error. The final
      refinement retained an earlier unison choice despite changes to
      the board and damping. Playback is unchanged.
- [x] [Recheck unison, bridge and damping after soundboard fitting](docs/experiments/contact-experiments.md).
      Mean held error fell 12.19%. B♭4 and E6 accounted for the gain.
      All six mf predictions improved. All 15,552 energy checks passed.
- [x] [Test stereo-aware fitting independently](docs/experiments/contact-experiments.md).
      Mean held error fell 7.46%, almost entirely from B♭4. Mono attack
      error rose 4.10%. All 15,552 energy checks passed. Both experiments
      remain research-only.
- [x] [Combine stereo-aware fitting with joint refinement](docs/experiments/contact-validation.md).
      Original-panel error fell 15.24% against the control and 3.48%
      against joint refinement. B♭4 and E6 supplied 95% of the gain
      against the control. Mono attack error rose 3.45%.
- [x] [Validate all three fits on six fresh keys from E1 to D7](docs/experiments/contact-validation.md#fresh-keys).
      Joint refinement reduced error by 3.40%, stereo fitting by 1.04%
      and both together by 3.99%. Joint alone gave the best mono match.
      The longer bass observation captured late E1 contact. All 62,208
      energy checks across both follow-ups passed. Playback is unchanged.
- [x] [Use joint refinement as the physical research reference and investigate soft strikes](docs/experiments/contact-geometry.md).
      Keep the stereo-aware combination for comparison. On pp D7 the
      recording has a strong low attack and the predicted unison swells
      as the recorded fundamental fades. Across 12 keys, selecting
      geometry changes independently worsened every held dynamic on
      average. A higher hammer-to-string mass ratio helped all five
      bass keys at pp but hurt louder strikes as a group.
- [x] [Drive board modes from hammer force](docs/experiments/contact-mechanisms.md#hammer-force-and-the-low-attack).
      Soft D7 improved 7.91% but the strongest low peak stayed at
      152 Hz against 422 Hz recorded. Mean treble attack error increased.
- [x] [Fit unison spacing from fundamental amplitude](docs/experiments/contact-mechanisms.md#detuning-and-beating).
      Held envelope error fell 30.81% and the soft D7 swell reversed.
      Whole-note error rose 8.88% across the treble strikes.
- [x] [Fit one bass hammer-to-string mass law](docs/experiments/contact-mechanisms.md#bass-inertia).
      Fourteen of fifteen held strikes worsened. Higher ratios still
      favour soft strikes at the expense of louder ones. Retain the joint
      mechanical research reference and leave playback unchanged.
- [x] [Investigate the two D7 peaks](docs/experiments/d7-modes.md).
      Six components in three pairs recur when other keys are struck.
      Polarization and sympathetic coupling are plausible. The recordings
      cannot separate string motion from board and room response. The
      later ff forecast still fails. Keep the physical reference.
- [x] [Couple D7 and six neighbors through a passive bridge](docs/experiments/d7-bridge.md).
      Both solvers excite the unstruck key. At the selected mf and ff
      setting the bridge dissipates about 85% of wire work and the six
      observed components do not emerge. All 900 energy checks passed.
      Keep the shared resistive load out of playback.
- [x] [Test a bridge with mass, stiffness and damping](docs/experiments/d7-reactive.md).
      All 5,490 strikes passed energy checks. The joint fit dissipates
      21.5% of wire work in the bridge on mf and ff neighbors, but
      shifts tuning and increases whole-note error by 17.5% against
      the disconnected control. Retain the isolated calibration.
- [x] [Recalibrate tuning and damping with the reactive bridge connected](docs/experiments/d7-refit.md).
      Whole-note error improves in 36 of 42 held predictions against
      the frozen bridge but remains 9.99% above isolation on average.
      The pitch correction helps. The shared damper still shortens
      sustain, especially on loud D♭7. Leave playback unchanged.
- [x] [Fit the reactive bridge and strings together](docs/experiments/d7-joint.md).
      Main-band decay error falls from 7.54 to 6.32 dB against the
      fixed-bridge refit. Whole-note error rises 0.27% and remains
      10.29% above the isolated model. The shared damper still absorbs
      80.8% of string work on loud D♭7. Keep the isolated reference.
- [x] [Test two string polarizations on the moving bridge](docs/experiments/d7-polar.md).
      Whole-note error falls 3.37% against the one-axis joint fit.
      Sustain improves, but the simulated components are too close
      and weak. Error stays 6.57% above isolation. Retain the isolated
      reference and keep playback unchanged.
- [x] [Calibrate D7 wire tensions independently with both polarizations](docs/experiments/d7-tension.md).
      The predicted group spans 25.4 Hz with mf held out and 13.3 Hz
      with ff held out. The recorded group spans 26.7 Hz across both.
      Whole-note error rises 0.50% against the two-axis control.
      Keep the isolated reference and leave playback unchanged.
- [x] [Separate directional bridge coupling and radiation](docs/experiments/d7-direction.md).
      Coupling alone improves held whole-note error by 1.50% against
      the tension fit and strengthens the weaker D7 components at mf.
      At ff the fit retains the previous coupling. Error across the
      panel remains 5.50% above isolation. Keep playback unchanged.
- [x] [Include D7 spectral complexity in the directional fit](docs/experiments/d7-complexity.md).
      The combined fit recovers more structure and narrows the coupling
      angle range from 28.1° to 11.7°. The ff holdout still reaches only
      7.85% residual structure against 43.41% recorded. Whole-note error
      rises 0.21% against the previous combined fit. Keep playback unchanged.
- [x] [Fit D7 wire tensions, coupling and radiation jointly](docs/experiments/d7-unison.md).
      Whole-note error falls 0.12% against sequential fitting and 4.42%
      on direct ff D7. The projections stay unchanged. Sympathetic ff D7
      remains 15.71 dB too quiet. Keep the isolated reference and leave
      playback unchanged.
- [x] [Trace energy transfer and cancellation at D7](docs/experiments/d7-energy.md).
      On the same loud strikes the ff holdout delivers 9.38 dB less
      in-band drive than the mf holdout. About 96% of the net in-band
      work passes into the wires. Phase alignment offers at most 4 dB
      on average at the fitted gains. Keep playback unchanged.
- [x] [Implement and fit two passive resonances on the shared bridge](docs/experiments/d7-pair.md).
      The pair reduces whole-note error by 1.90% against the refitted
      single mode, mainly at pp. The ff D7 level deficit falls from
      13.81 to 12.26 dB, but mf error rises. Keep playback unchanged.
- [x] [Fit spatial coupling on the two-resonance bridge](docs/experiments/d7-spatial.md).
      Loud B6 improves, but the mean loud D7 deficit grows from 12.26
      to 12.35 dB. Whole-note error rises 1.12%, mostly on soft F7.
      Keep the uniform pair as a research reference and playback unchanged.
- [x] [Fit bridge frequencies, masses and spatial shapes jointly](docs/experiments/d7-spatial-joint.md).
      Against the previous spatial fit the loud D7 deficit falls from
      12.35 to 10.20 dB. The D7 peak rises 1.36 dB and the struck peak
      falls 0.79 dB. Whole-note error rises 0.77%. Keep the uniform
      pair as the coupled reference and leave playback unchanged.
- [x] [Separate D7 transfer from main peak loss and trace loud C7](docs/experiments/d7-level.md).
      A fixed isolated reference reduces whole-note error by 1.07%
      against the previous joint fit. Loud C7 retained too much energy
      in its main band. Its error falls from 0.64670 to 0.52953.
      Loud D7 remains 11.95 dB too quiet. Keep playback unchanged.
- [x] [Measure frequency-dependent bridge mobility and damping](docs/experiments/d7-mobility.md).
      On the same loud strikes the fixed ff holdout has 5.91 dB less
      direct transfer near D7 than the mf holdout. Two-mode cancellation
      costs under 0.003 dB. The ff fit also misses the recorded rise in
      relative D7 level with velocity. Keep playback unchanged.
- [x] [Profile both bridge frequencies with the rest of the model frozen](docs/experiments/d7-placement.md).
      Of 1,180 placements, 77 improve training transfer while preserving
      average main decay. All 77 worsen training spectral error. Held
      whole-note error rises 3.03% and the predicted velocity response
      changes by less than 0.02 dB. Keep playback unchanged.
- [x] [Trace the excitation through the first bridge return](docs/experiments/d7-excitation.md).
      With loud strikes withheld the medium-to-loud D7/main change
      was −0.23 dB in the simulated hammer force and −0.24 dB at the
      output, against +2.68 dB recorded. Reflections already affect
      contact. Defer further bridge placement searches.
- [ ] Start from the [contact study](docs/contact-reference.md). The fitted path
      in playback currently evaluates the hammer against zero string motion. Feed actual string
      displacement and velocity back into contact at the strike position, including
      residual vibration on a repeated strike. Apply equal and opposite forces.
- [ ] Model hammer mass, launch speed, felt stiffness, nonlinear compression,
      dissipation, strike position and contact width. Start with a compressive force
      proportional to positive indentation raised to a fitted exponent. Check
      separation, rebound, repeated contacts and energy balance against an oversampled
      offline reference. Recheck the previously observed hard-strike treble loss
      and shortened soft attack before adopting a scheme.
- [ ] Derive pitch, inharmonicity and losses from a consistent string scale.
      Constrain length, tension, linear density and stiffness with construction data
      or priors. Fit identifiable combinations when recordings cannot distinguish them.
      Include one-, two- and three-string groups, detuning and individual losses.
- [ ] Drive both solvers from the same geometry and contact law. DWG propagates
      travelling waves with dispersion and loss. Modal projects force onto physical
      mode shapes and reconstructs motion at contact and bridge. Compare both for
      pitch, force impulse, decay, stability, latency and polyphony.

### Bridge, body and action

- [ ] Couple unisons, bridge and sympathetic strings through a stable impedance model.
      Reuse the [passive bridge study](docs/bridge-reference.md). Check energy with
      all dampers raised. Validate direct transfer with paired recordings of silently
      held and damped receiving strings when available. Isolated strikes alone cannot
      establish that transfer.
- [ ] Separate string loss, soundboard loading, radiation and room response. Compare
      a measured body impulse response with coupled soundboard modes. Avoid applying
      the same coloration twice. Revisit a second transverse polarization only with
      new evidence since it previously worsened held-out late decay.
- [ ] Model damper contact, key lift, half pedal, sustain, sostenuto, soft pedal and
      mechanical sounds. Distinguish grand hammer shift from upright action changes.
      Test restrikes, silently held keys, chords and pedal transitions during decay.

### Fit the whole instrument

- [ ] Estimate shared body and bridge parameters, smooth hammer and string scaling
      curves, register boundaries and regularized per-key deviations. Compare with
      independent fits on unseen keys. Preserve measured tuning where reliable.
- [ ] Fit pitch and decay first, then contact across dynamics, then coupling and
      radiation. Refine jointly. Compare optimizers at equal render budgets using the
      [optimizer audit](docs/optimizer-audit.md). Report parameter uncertainty.
- [ ] Add a bounded correction only for a documented residual. Report its energy,
      parameter count and held-out benefit with the correction enabled and disabled.
      Keep a selectable purely physical path.
- [ ] Extend the pilot to all 88 keys, then repeat on a grand. Test the predicted
      effects of changing felt hardness, strike position, tension, detuning and
      damping without refitting. Distinguish plausible trends from measured validation.

**Exit** — Play the full keyboard live with stable long sustains and convincing
restrikes. Document which controls predict measured changes and which remain estimates.
Compare against all four existing engines before considering any change of default.

## 4. Give each instrument a dedicated physical model

Implement each instrument as a named model in code with its own parameters, tests
and reference recordings. Share lower-level solvers where appropriate. Preserve
distinct Mark I and Mark II configurations and individual harpsichord constructions.

| Instrument | Mechanisms to model | Listening and measurement focus |
| --- | --- | --- |
| Rhodes Mark I and Mark II | Hammer tip, tine and tone bar coupling, damper, pickup position and nonlinear magnetic response | Velocity-dependent bark, beating, pickup distance, ringing and release |
| Wurlitzer | Hammer, cantilever reed, electrostatic pickup and damper | Reed attack, asymmetric pickup response, growl and decay |
| Hohner Pianet T | Adhesive pad engagement, pull and release, reed and magnetic pickup | Release threshold, articulation, repeated notes and damping |
| Yamaha CP80 | Hammer, short piano strings, bridge and piezoelectric pickup | Attack, bass inharmonicity, unisons and pickup coloration |
| French, Italian, English and 61-key harpsichords | Jack, plectrum deflection and slip, pluck position, choirs, stops, soundboard, damper and jack return | Stop-specific spectra, lute damping, bass overtones, key-up sound and action noise |

- [ ] Start with a Rhodes model using multi-dynamic material. Use Mark II to check
      the measured strike and explicitly identify predictions requiring richer data.
- [ ] For each subsequent instrument, isolate excitation, resonator and transducer
      before joint fitting. Separate optional amplifier effects from the instrument.
      Measure the effect of controls at fixed playing conditions.
- [ ] For harpsichords, model pluck and release separately. Test touch, stop
      combinations and key-up timing without imposing a piano hammer velocity curve.

**Exit per instrument** — Demonstrate live physical synthesis, a prepared playback
option, repeatable fitting, instrument-specific controls and comparison with the
existing measured voice on isolated notes and music. Record gaps in source coverage.

## 5. Make playback selectable for every engine

| Mode | Work done before playing | Work done while playing |
| --- | --- | --- |
| Live | Decode parameters and prepare small reusable tables | Advance the actual excitation, resonator and interaction states for active voices |
| Prerendered | Render strikes and releases from the selected engine and settings into a cache | Select and blend cached audio, handle events, damping and any supported shared processing |

- [ ] Implement missing live paths for prepared CP80, Pianet and harpsichord voices,
      including Combined sustain and key-up actions. Verify that long notes advance
      model state without relying on a complete strike buffer.
- [ ] Add an offline cache builder for every engine, including new physical models.
      Key the cache by engine version, instrument and bank hash, relevant controls,
      sample rate, pitch, velocity grid and articulation. Bound memory, cancel stale
      jobs and invalidate changed entries. Expose readiness and cache misses.
- [ ] Keep key and pedal events responsive. Document which parameters apply live,
      require a rebuild or require switching to Live. Independent cached notes cannot
      reproduce two-way contact with a ringing string or arbitrary coupled histories.
      Quantify those differences and expose limitations in both hosts.
- [ ] Offer the mode separately in the Go API, web demo and VST3. Preserve existing
      session behaviour on migration. Keep web banks lazy and private caches local.
      Test changes during playback, state recall, cancellation and reset.

**Exit** — Maintain a tested instrument × engine × playback matrix. Compare isolated
live and cached strikes under identical conditions with fixed noise seeds. Measure
intermediate velocities, retriggers and pedal passages separately. Report cache size,
preparation time, first-note latency and steady-state CPU for both playback modes.

## 6. Verification and release

- [ ] Report attack rise and spectrum, partial amplitudes, brightness, pitch,
      inharmonicity, beating, decay by band, release and absolute level. Include
      per-key outliers and register summaries. Keep level-matched timbre comparisons
      separate from unnormalized dynamics tests.
- [ ] Use synchronized Web Audio gain switching for private listening comparisons.
      Include source, current engines and proposed physical models. Cover velocity
      sweeps, repeated notes, chords, long pedal tails and the full-range Rachmaninoff
      excerpt. Label the source of any interpolated or missing notes.
- [ ] Benchmark native and WASM at 44.1 and 48 kHz with 64- and 128-frame blocks,
      isolated attacks, 8 and 24 simultaneous notes and dense pedal passages. Report
      actual sounding voices, stealing, callback deadlines, allocations and memory.
      Verify numerical stability, long silence and reset. Test VST3 state compatibility.
- [ ] Keep existing regression tests and `just gate-c4`. The previous C4 optimization
      target remains open. The best feasible replay scored 0.4332 and 23.65 dB
      against targets below 0.25 and 10 dB. The [bandwidth trial](docs/c4-bandwidth.md)
      regressed on all eight held-out takes. Require broader evidence for a new default.
- [ ] Record source attribution, code revision, settings, reproduction commands,
      listening results and failed hypotheses. Check redistribution rights separately
      for recordings, fitted banks and rendered caches. Keep restricted material private.

## Project records

The [experiment index](docs/experiments/README.md) organizes methods, measurements, listening findings and decisions by instrument and question.

The previous implementation checklist and verification history are available with
`git show e57a206:PLAN.md`. See the [original goal](goal.md), [architecture](ARCHITECTURE.md),
[benchmarks](BENCHMARKS.md), [fitting workflow](docs/optimization-workflow.md),
[parameter audit](docs/parameterization.md) and [research notes](research.md).
