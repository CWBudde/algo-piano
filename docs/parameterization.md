# How much freedom do the fitted pianos need?

**Share structure across the keyboard, preserve differences between strikes,
and spend extra parameters selectively.** DWG has redundant search variables
and a real bass excitation bottleneck. Modal has some poorly distinguishable
combinations of modes, but its extra modes still improve the match to single
notes. Both fitters discard a particularly useful signal for chords, the
relative level of the keys at a given touch.

This audit covers the ten full-range banks at `7075db1`, with 440 piano/key
pairs per engine. It separates the playable instruments from the experimental
Kawai extension and the [six-key chord studies](chords.md). No refitting or
bank changes were part of the audit.

## Three different diagnoses

1. **Redundancy.** Different parameter values give exactly the same output
   or exactly the same score. For example, in [ProcessInto](../piano/engine.go)
   the dry branch has coefficient `OutputGain × BodyDryMix × BodyIRGain`.
   Given a fixed branch signal, only that product can be inferred from dry
   audio. The room has its own product. Keep the controls for mixing, but
   solve for one gain per branch when estimating from audio.
2. **Weak identifiability.** Two close frequencies with similar decay can
   trade amplitude over a short observation. The distinction may become
   measurable over a longer sustain. Small singular values are evidence
   of this problem, not a count of dispensable oscillators.
3. **Missing capacity.** Some changes in the target cannot be expressed
   even with perfect optimization. For example, a fixed sum of damped
   sinusoids cannot exactly produce an independent continuous pitch glide
   of arbitrary shape. A dense set of modes can approximate one over a
   short interval. A large residual alone cannot distinguish missing
   capacity from alignment error, noise, weighting or a poor local optimum.

## What is actually fitted together?

The [DWG solver](../scripts/steinway-physical/dwg/main.go.in) and
[Modal solver](../scripts/steinway-physical/modal/main.go.in) each work on
one key at a time. The [selection pass](../scripts/steinway-physical/full_pack.py)
keeps all three layers of a key together. No cost connects adjacent keys
or tests the voicing of a chord during selection.

| | Shared across a key's velocities | Specific to a strike | Shared across keys |
|---|---|---|---|
| DWG | Three sets of pitch, loss, treble damping and stiffness, plus a spatial frequency grid | Complex spatial force per string and order | Contact duration law, 21 ms rise, velocity anchors and level targets |
| Modal | 144 frequency and decay pairs | Real and imaginary excitation per pole | Contact duration law, 16 ms rise, velocity anchors and level targets |

The [runtime](../piano/fitted.go) interpolates complex excitations with phase
alignment. At 32, 80 and 127 the first 200 ms target RMS is respectively
0.26, 0.55 and 1 times 3000/32768 on **every key**. Below 32 there is only
the soft excitation layer, scaled down with velocity. Hammer behavior can
still vary. In Modal, compensation for the nominal hammer response largely
removes that source of variation after contact. There is no independent
recorded pianissimo layer. Different mixtures of the same resonances can
already yield different apparent decay rates and beating at different
velocities. Adding velocity-specific poles needs separate evidence.

## DWG

* **Three wasted gain directions in the joint search.** The
  [18-variable pass](../scripts/steinway-physical/full_refine.py) uses nine
  log gains, three strings per layer. Its spectral frames divide by attack
  RMS and its tail cost uses a ratio. In the linear regime, adding the same
  log gain to all three strings in any one layer cannot improve that
  anchor score. Only two gain contrasts per layer are observable, leaving
  at most 15 effective coordinates. Relative scale between layers can still
  affect blends. Fix the scale by convention before interpolation or learn
  it against intermediate velocities.
* The [28-variable attack pass](../scripts/steinway-physical/full_attack.py)
  adds nine phases and a common pitch shift on top of three individual
  shifts. Four shifts reach only three loop frequencies. Locally this
  leaves at most 24 effective coordinates including the gain issue.
  Bounds affect the reachable region. A center and two offsets would
  retain independent pitch control.
* **Stored fields are not independent knobs.** Multiplying every force on
  a key by a positive constant and dividing both velocity adjustment tables
  by it preserves the injected signal in exact arithmetic. The 254 nonzero
  velocity entries are calculated corrections. Swapping whole loops with
  their force blocks also just relabels equal-weight strings.
* **Spatial resolution.** Of 5,280 possible spatial orders, the frequency
  and delay-length limits skip 491 across 102 keys. Their 8,838 real force
  slots are zero. C8 has four usable orders on every piano. These are
  independently addressable excitation components, not a limit on the
  number of frequencies the waveguide can emit.
* **Dispersion.** The six-section solver falls back on 278 of 1,320 loops
  at 44.1 kHz and 259 at 48 kHz, with 257 in common. Within that fallback
  the fundamental delay does not depend on the loop stiffness. Changing
  that coefficient alone has no local effect while the fallback persists.
  The separate spatial frequency grid can still encode stretch.
* **Interpolation consistency.** On 29 keys, stored rotations differ from
  the phase of the complex inner product of adjacent final force layers
  by more than 0.00001 radians on at least one active order. Of 9,578
  comparisons, 122 differ by over 0.1 radians. The joint pass changes
  relative gains without refreshing those angles. All six affected C5
  keys selected that pass. Anchors are unaffected. Check the blends and
  recompute both gain tables together if correcting this. Audibility
  remains untested.

The strongest evidence of insufficient DWG capacity is the separate
[Kawai experiment](../scripts/kawai-dwg/README.md). Mean bass spectral
error on the recordings used for fitting went from 0.2541 at 12 orders to
0.1761 at 24 and 0.1725 at 48. Most of the gain came from the first doubling.
At A0, even the twelfth harmonic is only around 330 Hz. The same 12 orders
cover a much wider band on higher keys. The short delay in the treble calls
for a different remedy. Increasing the order ceiling there cannot recover
independent low-frequency body resonances.

## Modal

There are 144 × (2 + 3 × 2) = **1,152 raw scalars per key**. Each mode
has frequency and decay plus a complex amplitude for each of three strikes.
The two correlations and relative time shifts are derived for interpolation.
A common time offset cancels, so the middle shift is fixed at zero. Neither
shift nor correlation is identifiable from anchor playback alone. The
group and mode gains divided out in `exciteFit` and multiplied back on direct
readout are fixed normalizations. They are not independent fitted gains.

Across 63,360 poles, no key contains an exact duplicate frequency/decay
pair and no pole is silent across all three layers. The solver puts 3,358
rates at its lower bound of 0.19/s and 4,366 at its upper bound of 145/s.
A bound can attract residual noise or short transients. Those counts alone
do not establish that the allowed decay range should increase.

I tested how well the **free decay** distinguishes the amplitudes of the
fitted poles. For each key, take both signs of frequency, form the 288
columns `exp((-rate ± i 2π frequency) t)` and normalize each to unit energy.
Evaluate their Gram matrix by a geometric sum over 16 ms to 2 s at 48 kHz.
A change of time origin only rotates the normalized columns. The square
roots of the Gram eigenvalues give the singular values.

| Relative to the strongest direction per key | Directions below threshold, out of 126,720 |
|---|---:|
| 1% | 3,306 |
| 0.1% | 1,088 |
| 0.01% | 430 |

At 0.1%, 222 of 440 keys have at least one such direction. These are
combinations of changes to amplitudes with frequencies and decay held
fixed. This test excludes hammer contact, coupling, damper changes, the
actual amplitude scale and perceptual weighting. It cannot say which
poles could safely be dropped.

The counterargument to reducing the mode count is the
[Steinway middle-register comparison](../scripts/steinway-physical/README.md).
48, 96 and 144 modes scored 0.070, 0.042 and 0.034 on training spectra.
The last increase left the 3.5–5 s level error at 2.48 dB. Sweep budgets
also differed. A defensible reduction would refit each smaller basis
and compare withheld strikes. Truncating a jointly optimized list tests
a different question.

## Can a key be predicted from its neighbors?

For each interior key I compared the average of its two neighbors with
the median of all other keys on the same piano. Each cell gives median
absolute prediction error **flat → neighboring keys**. Smaller is better.
Loop values are medians across the three strings. Pitch is relative to
equal temperament. B is the loop inharmonicity coefficient. A log₂ error
of 1 means a factor of two. Treat these as predictions of fitted values,
not validation against an unheard performance.

| Piano | Keys tested | Pitch (cents) | log₂ B | log₂ loss | Modal soft shift (cycles) |
|---|---:|---:|---:|---:|---:|
| Steinway B | 86 | 4.93 → 1.94 | 1.238 → 0.090 | 1.12 → 0.75 | 0.167 → 0.214 |
| Yamaha C5 | 28 | 6.33 → 2.56 | 1.664 → 0.139 | 0.96 → 1.18 | 0.133 → 0.200 |
| Kawai Grand | 86 | 3.65 → 1.12 | 0.960 → 0.108 | 0.79 → 0.31 | 0.250 → 0.083 |
| Meta Upright | 86 | 5.35 → 1.73 | 1.619 → 0.105 | 1.07 → 0.62 | 0.193 → 0.257 |
| Yamaha C3 | 28 | 5.10 → 1.52 | 1.253 → 0.180 | 1.40 → 0.64 | 0.272 → 0.281 |

For C3 and C5 the prediction uses only recorded roots three semitones
apart. Kawai and a few Steinway notes share source recordings with other
keys, making their estimates optimistic. Meta has all pitches recorded.
Its neighbors win on 78/86 stiffness predictions but only 28/86 alignment
shifts. Some of the stiffness smoothness is built in. The loop search
starts within ±29% of a common measured stretch estimate. Global tuning
and inharmonicity have independent precedent in
[Rigaud, David and Daudet's whole-keyboard study](https://www.institut-langevin.espci.fr/biblio/2020/3/5/916/files/2013_a_parametric_model_and_estimation_techniques_for_the_inharmonicity_and_tuning_of_the_piano.pdf).

The gradient also appears **in the output**. On Meta at velocity 80,
neighbor prediction cuts the median error in pitch-relative brightness
from 0.477 to 0.062 octaves for DWG and 0.719 to 0.129 for Modal.
For the level change from the first to second 200 ms, errors fall from
2.46 to 0.93 dB and 2.46 to 1.00 dB respectively. Output features give
us something meaningful to share even when individual modes change order.

### What changes with velocity?

I rendered 4,400 isolated 400 ms strikes at 48 kHz, resetting between
notes. Brightness here means the log₂ ratio of the power-weighted spectral
centroid to equal-tempered pitch over the first 200 ms with a Hann window.
It is a proxy for timbre. See [measurements of hammer dynamics](https://www.acs.psu.edu/drussell/Piano/Dynamics.html)
for why increasing velocity often emphasizes upper partials.

| Strictly increasing on a key | DWG out of 440 | Modal out of 440 |
|---|---:|---:|
| RMS at 32, 56, 80, 104, 127 | 440 | 440 |
| Brightness from 32 to 127 | 402 | 439 |
| Brightness at 32, 80, 127 | 336 | 416 |
| Brightness at all five velocities | 261 | 341 |

All anchor RMS errors were under 0.016 dB. The same consistency does
not extend to tone. On Steinway, median brightness steps from soft to
medium and medium to hard were 0.191 and 0.068 octaves for DWG, 0.451
and 0.234 for Modal. A single linear slope misses that curvature. The
five-point check counts even tiny reversals and includes transposed
keys. Comparing against matched recordings at intermediate velocities
is necessary before labeling any reversal a defect.

### Where should discontinuities be allowed?

[Generic unison defaults](../piano/utils.go) change at MIDI 40 and 70.
[Fitted DWG](../piano/ringing.go) overrides them with three equal-weight
loops throughout. [Modal](../piano/modal_group.go) splits the 144 poles
in solver order into 1 × 144, 2 × 72 or 3 × 48 for grouping and controls.
The groups do not identify the strings on the recorded instrument. In
particular, assigning the 30th pole on consecutive keys to one physical
partial would mix unrelated resonances.

Allow real changes in string count, winding, bridge and damper coverage
where measured. Look for persistent changes in several partial tracks,
beating and decay across velocities. Separate these from recording
changes and estimator failures. Meta's median loop B at MIDI 95, 96, 97
is 0.00649, 0.0000356, 0.00618. The soft recording layer changes at
96 and the [seed search](../scripts/steinway-physical/full_dwg.py) hits
opposite limits at 96 and 97. That isolated dip is poor evidence of a
physical break. Keep one-key exceptions possible.

## Experimental results

The subsequent [whole-keyboard experiment](../scripts/steinway-physical/globalfit/README.md)
tested this proposal. On 75 withheld Meta Upright strikes the median
absolute level error fell from 6.15 to 1.48 dB in both engines. Replacing
well-measured tuning with a shared curve hurt spectral accuracy. The
curves were most useful for predicting missing measurements.

- [Velocity and chord study](../scripts/pnc-study/hierarchy.md) compares
  shared, partially shared and per-key corrections on 40 acoustic chords.
- [DWG optimizer experiment](../scripts/steinway-physical/contrasts/README.md)
  removes redundant directions while retaining the historical solver
  by default. Short paired searches showed no convergence advantage.
- [Capacity experiment](../scripts/steinway-physical/capacity/README.md)
  compares refitted 48, 96 and 144 mode bases and the Kawai bass results.
  144 modes had the most accurate attacks. 96 saved 29% thread CPU in
  the measured 12-note case.

## Fitting proposal tested

1. **Remove ambiguity first.** Fit relative string gains and a center
   frequency plus offsets. Keep a separate measured attack level.
   Check dispersion fallback and interpolation consistency before
   interpreting extreme coefficients as properties of the piano.
2. **Fit one surface per instrument with local corrections.** For a
   measurable feature use `y(n,v) = f_register(n) + g_register(n,v) + e(n,v)`.
   Set the velocity term to zero at 80, center the local corrections,
   and penalize second differences along the keyboard within each
   register. Use robust errors and reduce the penalty at supported
   breaks. Start with stretch in cents and log B, then level, harmonic
   band energy and decay in frequency bands. Match partials by frequency
   and decay before sharing them. Keep recording phase and trim local.
   Share the method across pianos and learn each piano's own curves.
3. **Restore balance where source levels are reliable.** Keep original
   gains before peak normalization. A normalized library cannot recover
   those levels on its own. Use a monotone level curve and a flexible
   brightness curve. The [controlled chord study](../scripts/pnc-study/DYNAMICS.md)
   gives the priority. Disklavier Modal error went from 0.3175 to 0.1583
   in a level-only solo-sum approximation and to 0.1576 in the full
   calibration. DWG went from 0.4565 to 0.3277 and 0.3261. Schimmel
   regressed. Confidence in velocity labels and relative levels matters.
4. **Test capacity separately.** Compare current independent fits,
   shared curves alone, and curves plus local corrections. Hold solver
   budgets and preprocessing fixed. Then vary bass order count in DWG
   and refit smaller Modal bases by register. Use repeated starts to
   distinguish search variance from a plateau. Compare residual spectra,
   attacks, late levels and CPU at equal polyphony. Only add an attack,
   decay or body component if it resolves a repeatable residual.
5. **Withhold entire source families.** Exclude a recording and every
   pitch-shifted derivative together. Test missing keys, unseen velocities,
   repeated strikes, release, pedal and chords separately. For chords,
   match the whole chord once so the relative levels survive. Keep both
   sample-rate checks, examine the worst keys around every break and
   compare level-matched passages by ear. A gain in training accuracy
   alone does not establish a better playable instrument.

The shared fit can run offline and export the same per-key tables. Sharing
information during fitting need not increase playback cost. Reducing the
number of active oscillators is a separate CPU decision.

## Reproduce

From the repository root with Go, Python 3 and NumPy installed, run
`bash scripts/steinway-physical/dimensions/run.sh`. Set `PYTHON` to choose
the interpreter. The [audit](../scripts/steinway-physical/dimensions/audit.py)
uses a temporary archive of the pinned commit, widens the web profile to
A0–C8 for native playback and streams the left channel in memory.
The dispersion test checks live loop state at both sample rates.
No recordings, candidate banks or installed plugins are needed.
