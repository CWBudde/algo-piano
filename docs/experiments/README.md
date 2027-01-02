# Keyboard modelling experiments

The central question is whether recordings can calibrate one playable
mechanical model that predicts strikes it has never heard. The strongest
evidence comes from withholding entire dynamics. Listening tests, fitted
recording scores and runtime measurements answer different questions.

**Acoustic research** · [Current status and autonomous campaign](campaign.md)
· [Second campaign and bass pitch check](identification.md)
· [Training versus withheld strikes](fit-gap.md)
· [Multi-start calibration](multistart.md)
· [Fixed tuning and longer runs](fixed-tuning.md)
· [Mechanical regularization](regularization.md)
· [Soft D7 and F7 over time](soft-treble.md)
· [Hammer and radiation loop](action-loop.md)
· [Bridge force, wire geometry and shared radiation](bridge-loop.md)
· [Model B scale and geometry](steinway-scale.md)
· [Low-frequency treble motion](treble-body.md)
· [Moving support and energy exchange](board-coupling.md)
· [Shared field and coupled fitting](steinway-field.md)
· [Bridge measurements and constraints](bridge-evidence.md)
· [Independent bridge and microphone pairs](plath-treble.md)
· [Efficient coupled simulation and wire masses](board-efficiency.md)
· [Bridge calibration and extended fits](bridge-mobility.md)
· [Velocity continuity](bridge-touch.md)
· [Measured hammer speeds](launch-evidence.md)
· [Flight after let-off](launch-flight.md)
· [Quiet strikes and regulation](hammer-launch.md)
· [Measured felt behaviour at low speed](felt-evidence.md)
· [Felt loss, wire heights and quiet control](hammer-felt.md)
· [Soundboard geometry and radiation](bridge-position.md)
· [Omitted positions and frequency alignment](bridge-spatial.md)
· [Measured soundboard motion and radiation](measured-board.md)
· [Pressure from a tapered panel](bridge-geometry.md)
· [Combined hammer and soundboard calibration](combined-calibration.md)
· [Matched hammer fits, acoustic overfitting and soft C6](matched-calibration.md)
· [C6 unison coupling, wire damping and hammer compliance](unison-contact.md)
· [C6 string spacing and the timing of the soft dip](c6-spacing.md)
· [C6 attack, phase and prediction of the later decay](c6-forecast.md)
· [C6 independent wire excitation and hammer work limits](c6-response.md)
· [C6 decay fitted through passive hammer contact](c6-inverse.md)
· [C6 hammer and string mechanics calibrated together](c6-joint.md)
· [C6 second partial from contact to radiated sound](c6-partial.md)
· [C6 calibration against H1 and H2 with adjustable damping](c6-dual.md)
· [C6 hammer excitation across velocities and the dip near MIDI 65](c6-excitation.md)
· [C6 calibration against the brightness of the strike](c6-contrast.md)
· [One hammer law for keys 81, 84, 88 and 93](c6-law.md)
· [Predicting the hammer of an omitted key](c6-omit.md)
· [Are wire heights and the hammer face real?](c6-refit.md)
· [Do fitted wire heights predict a strike they never heard?](wire-heights.md)
· [Does the acoustic field improve with equal wire heights?](field-refit.md)
· [What limits the keys from 93 up?](treble-limits.md)
· [How many tones does the treble fundamental need?](treble-tones.md)
· [Does the acoustic field improve without the top keys?](middle-field.md)
· [Can one smooth hammer law predict keys it never saw?](middle-law.md)
· [Does a weak pull towards a smooth law improve the hammers?](hammer-pull.md)
· [Does a second direction of vibration explain the treble?](string-search.md)
· [Does the second direction of vibration also help below 88?](middle-direction.md)
· [Can a new acoustic field still help the top keys?](top-field.md)
· [Is the low sound of the top keys background noise?](background.md)
· [Do the top keys share one low knock?](shared-knock.md)
· [Does a knock up to 2 kHz predict unheard keys?](wide-knock.md)
· [Do refitted strings and hammers improve with the new knock?](knock-refit.md)
· [Can one key setting play soft, medium and loud?](three-dynamics.md)
· [Does loudness change the strings?](own-strings.md)
· [Do loud notes start sharp?](loud-pitch.md)
· [Does uneven hammer contact change the mixture of the wires?](uneven.md)
· [Does one setting per key also work outside 60 to 84?](outer-keys.md)
· [Can a key take its strings and hammer from its neighbours?](neighbour-keys.md)
· [Why does A6 fade faster the louder it is struck?](faster-fade.md)
· [Does the method work on keys that did not shape it?](fresh-keys.md)
· [Can keys share a soundboard?](shared-board.md)
· [Does the computed plate drain the wrong notes?](smooth-plate.md)
· [Does a soundboard of its own help a key at an unheard loudness?](own-board.md)
· [How close can any prediction come?](recorded-limits.md)
· [Own soundboards fitted to all loudnesses](every-board.md)
· [C6 handoff, replay and next calibration](c6-handoff.md)
· [Two-solver iteration ledger](../../internal/study/prediction/field-study/field-ledger.csv)

## Find a result

| Question | Experiments and evidence |
|---|---|
| Can a physical hammer and strings predict new velocities? | [Meta Upright](meta-upright.md) compares five baselines, contact, radiation, damping, regularization and the bass transition. |
| Why does a treble note swell and fade repeatedly? | [Steinway B](steinway.md) traces microphone cancellation, wire tuning, contact gaps, bridge feedback and beating. |
| How much does string motion change the strike? | [Hammer feedback](hammer-feedback.md) isolates displacement and velocity in both solvers at two integration rates. |
| Does the hammer respond differently to a ringing string? | [Repeated strikes](restrike.md) compares continuous contact with overlapping isolated notes across timing and dynamics. |
| Can a hammer rebound faster than it arrived? | [Repeat energy balance](restrike-energy.md) tracks string return, contact errors and damping at three sample rates. |
| Did the contact corrections remove artificial energy? | [Reciprocal hammer contact](contact-balance.md) replays the same 15,552 simulations and compares held recording scores. |
| Does recalibration improve the corrected solvers? | [Steinway contact refit](contact-refit.md) compares held-out dynamics, individual keys and repeat energy with frozen settings. |
| Why did loud B♭4 get worse? | [B♭4 contact diagnosis](bb4-contact.md) separates detuning, damping, bridge coupling and stiffness on both solvers. |
| Does revisiting string mechanics or fitting both microphones improve prediction? | [Joint mechanics and stereo-aware fitting](contact-experiments.md) compares two independent experiments across six keys and three dynamics. |
| Do the improvements combine and carry over to fresh keys? | [Steinway validation](contact-validation.md) compares four fitting methods on the original six keys and six more from E1 to D7. |
| Why is soft D7 difficult, and does changing the hammer or string geometry help? | [Soft D7 and geometry](contact-geometry.md) measures the low attack, unison beating and sensitivity to twelve changes across twelve keys. |
| Can force radiation, detuning or bass inertia explain the soft-strike errors? | [Three physical follow-ups](contact-mechanisms.md) compare independent changes against the joint reference and check D7 in both microphones. |
| What produces the two D7 peaks? | [D7 resonance analysis](d7-modes.md) checks other keys, stereo radiation, the second partial and decay forecasts. |
| Can neighboring keys excite D7 through the bridge? | [Passive sympathetic coupling](d7-bridge.md) measures the unstruck group, losses and the effect on the struck strings in both solvers. |
| Can the bridge give energy back and preserve sustain? | [Reactive bridge](d7-reactive.md) compares stored energy, damping, tuning and sympathetic transfer on the same seven keys. |
| Can retuning compensate for a moving bridge? | [Coupled string recalibration](d7-refit.md) checks pitch, sustain and D7 transfer after fitting tuning and damping with the bridge connected. |
| Does fitting the bridge and strings together improve prediction? | [Joint bridge calibration](d7-joint.md) measures the tradeoff between tuning, sympathetic decay and whole-note accuracy. |
| Can two string polarizations explain D7? | [Two directions on the shared bridge](d7-polar.md) compares sustain and the strength and spacing of the predicted D7 components. |
| Can independent wire tensions recover the three D7 pairs? | [D7 unison tuning](d7-tension.md) compares component spacing, strength and decay across held dynamics. |
| Can the weaker D7 components reach the output? | [Directional coupling and radiation](d7-direction.md) separates mechanical transfer from the acoustic contribution of each polarization. |
| Does the scoring rule suppress weaker D7 components? | [Fitting D7 complexity](d7-complexity.md) compares their strength, level, decay and parameter consistency across training splits. |
| Does the order of fitting constrain D7? | [Joint wire and directional calibration](d7-unison.md) compares simultaneous and sequential fitting on the same held strikes. |
| Where does the sympathetic D7 energy go? | [Bridge energy and cancellation](d7-energy.md) traces work into the strings and bounds the level lost when summing the output. |
| Does another bridge resonance improve sympathetic ringing? | [Two passive bridge resonances](d7-pair.md) compares the pair with archived and refitted single-mode bridges. |
| Can different bridge mode shapes improve D7 without detuning the struck key? | [Spatial coupling](d7-spatial.md) tests two smooth, signed shapes with fixed resonances and total coupling. |
| What changes when bridge resonances and spatial shapes are fitted together? | [Joint spatial calibration](d7-spatial-joint.md) separates increased D7 transfer from attenuation of the struck key. |
| Can a quieter struck key disguise weak D7 transfer? | [Fixed level reference and loud C7](d7-level.md) tests an isolated reference and traces C7 error by time, frequency and mechanical energy. |
| Can the bridge damp the struck strings and still excite D7? | [Frequency-dependent bridge mobility](d7-mobility.md) measures the response between keys, losses near each pitch and the change with velocity. |
| Can moving the two resonances improve D7 while preserving decay? | [Bridge frequency sweep](d7-placement.md) tests 1,180 placements with the other mechanical parameters frozen and checks withheld strikes. |
| Where does the missing loud D7 response begin? | [Hammer spectrum and first return](d7-excitation.md) follows the hammer force, outgoing signal and reflected motion on the six neighboring keys. |
| Do more measured strikes improve physical calibration? | [Dense Disklavier dynamics](dense-calibration.md) compares three and six training velocities on the same withheld notes. |
| Why did soft G6 get worse? | [Soft G6](soft-g6.md) separates quiet-frame sensitivity from mistimed beating. |
| Can hammer geometry explain the swell? | [G6 contact](g6-contact.md) compares wire forces and held-out predictions with shared tuning and damping. |
| Does hammer speed explain the gap limit? | [G6 speed sweep](g6-speed.md) tests nine curves on the same held-out strike. |
| Does felt hysteresis explain the gap limit? | [G6 felt](g6-felt.md) separates elastic curvature, rate loss and felt memory. |
| Can hammer mass and stiffness explain the gap limit? | [G6 mass and stiffness](g6-mass.md) compares contact duration, impulse and soft predictions. |
| Can two string polarizations explain the soft swell? | [G6 polarization](g6-axis.md) tests bridge exchange, damping and radiation in both solvers. |
| Does scoring beats predict another velocity? | [Beat fitting](beat-profile.md) separates string mechanics from hammer clearance across seven keys and all three dynamics. |
| Does matching every rise and fall help? | [Full envelope](beat-envelope.md) compares three fits with a fixed hammer and checks dip timing on held-out strikes. |
| Can three shared modes predict later beating? | [Shared frequencies and decay rates](shared-poles.md) tests how much the first 200 ms reveal about the rest of the strike. |
| Why does a G6 component disappear in the mono fit? | [G6 microphone comparison](g6-component.md) tracks 1575.5 Hz across channels, dynamics and time windows. |
| Can short microphone filters explain the recording? | [Shared stereo convolution](mic-fir.md) tests four lengths on withheld keys and dynamics and measures the G6 swell. |
| Can two soundboard signals recover missing motion? | [Two radiation outputs](mic-radiation.md) compares mean and differential bridge motion through 10 ms stereo filters. |
| Can the three strings explain the velocity dependence of G6? | [Individual wire motion](g6-wires.md) measures phase, decay and bridge exchange, then bounds the possible change in swell. |
| Does staggered hammer contact restore the G6 swell? | [Hammer gaps and wire motion](g6-gap-wires.md) tests the three velocity changes with one fixed mix. |
| Would more coupling or a 1575.5 Hz wire help? | [G6 bridge and tuning profiles](g6-mechanics.md) compare physical transfer, spectral error and how well the wires can explain each microphone. |
| Can joint tuning and hammer alignment predict a new strike? | [G6 joint fit](g6-joint.md) tests all three velocities with and without microphone guidance. |
| Can the two string directions radiate differently at the bridge? | [G6 polarization and radiation](g6-radiation.md) compares a constant mix with an existing board resonance and checks the best achievable swell across the grid. |
| How much decay belongs to the string and how much to the bridge? | [Joint identification](joint-loss.md) compares a fixed bridge with alternating loss and bridge updates. |
| How did the playable acoustic models evolve? | [Acoustic fits and dynamics](acoustic-fits.md) covers optimization, chords, measured velocities, decay, runtime and storage. |
| What transferred to other instruments? | [Electric pianos, bells and harpsichords](instruments.md) covers bark, missing pitches, attack, overtones, releases, pedal and playback. |

## Comparing evidence

1. **Reconstruction** compares a fitted strike with the recording used to
   fit it. It measures representation capacity.
2. **Velocity prediction** removes a dynamic from training. An interior
   dynamic tests interpolation. A missing extreme tests extrapolation.
   The physical predictor computes a new strike at the requested hammer speed.
3. **Pitch prediction** removes notes. Several keys can share endpoints,
   so counts of predictions can exceed independent recordings.
4. **Listening** includes key balance, articulation and transposition.
   Changing gain, room, keyboard range or the selected passage can alter
   the judgement. CPU and storage numbers apply only to their stated paths.

For the physical studies, spectral error is a ratio. Zero is exact and
values can exceed one. The fitted instrument reports often use percentages.
Compare methods within the same panel, window, level normalization and
solver budget. A low spectral error can coexist with missing beating or
incorrect loudness. A fitted parameter is a hypothesis about the instrument.
The same take appears in multiple exploratory studies.

## Reproduce the studies

Each chapter links the original protocols and score tables. Commands use
the repository root. Keep source recordings, generated comparisons and
temporary data outside the checkout. The private listening studies are
summarized where their original tools or source data are local only.
This collection includes no recordings or fitted banks.

```sh
go test ./internal/study/prediction/...
go vet ./internal/study/prediction/...
go test -race ./internal/study/prediction/...
```

See the [research roadmap](../../PLAN.md), [solver implementation notes](../../internal/study/prediction/physical/README.md)
and [playback guide](../../web/README.md). Experimental selections concern
the next comparison. They do not change shipping presets.
