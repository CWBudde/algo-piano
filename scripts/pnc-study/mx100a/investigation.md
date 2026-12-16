# Why the MX100A sounds uneven

The most conspicuous mismatch starts in the first chord. The opening
A1, A2 and A3 all have over a second to ring. By 300–400 ms, the two
lower notes have lost about 2 and 4 dB relative to their first 100 ms.
**A3 has lost 25 dB.** The top note starts prominently, then drops out
of the balance. All six pitches fitted directly to the Disklavier show
this behavior across the performance.

The earlier fit used the decay of short recorded notes to model held
strings. We do not know when the recording artist or MIDI controller
released each key. The recordings support a close match to the attack.
They provide little evidence for how long those strings ring under sustain.

## Where the difference enters

1. **Recordings.** All 42 Disklavier solos, including 24 outside the fit,
   lose at least 15 dB by the 300–350 ms window relative to 50–100 ms.
   The drop precedes filtering, fitting and export. See [source envelopes
   and harmonic decay](resonance.md).
2. **Coefficients.** The six measured pitches keep their short fitted
   decays. All 82 other pitches keep Meta Upright's modal frequencies.
   The previous adaptation scales all damping rates on each inferred key
   by one factor between 0.75 and 1.30. It can neither align the tuning
   nor reconcile the two types of note envelope.
3. **Playback.** Holding each note separately reproduces the mismatch.
   The [listening test audit](playback.md) also finds that 40 of 59 groups
   of attacks combine both sources. Different room and loudness processing
   complicates comparison with the Meta demo, but the mismatch is present
   before either effect.
4. **Earlier evaluation.** The 380-key prediction test excluded the observed
   keys. It therefore missed the boundary between the two kinds of note.
   The velocity sweep checked rising levels during the first 200 ms. It
   could pass even if the subsequent sound vanished.

### Isolated strikes at the Prelude velocities

We replayed all 302 events as individual held notes at 48 kHz, keeping
their exact pitches and velocities. The score allows at least 400 ms
before release with pedal up, release by pedal lift or restrike of each
key. The table gives median RMS loss from 0–100 to 300–400 ms. The same
events were used for each instrument. This checks envelopes without
interference from the rest of the chord. It does not separate voices in
the mixed MP3.

| Modal bank | 72 strikes on the six MX pitches | 149 other strikes in G♯3–F5 |
|---|---:|---:|
| MX100A | **31.45 dB** | **4.71 dB** |
| Steinway B | 7.59 | 7.99 |
| Yamaha C5 | 5.76 | 5.40 |
| Yamaha C3 | 7.12 | 7.60 |
| Kawai Grand | 11.62 | 10.24 |
| Meta Upright | 2.93 | 3.38 |

All 72 measured-pitch strikes lost at least 20 dB versus 9 of 149 nearby
strikes. Repetitions weight this result toward the music in the demo.
The [fixed-velocity comparisons](playback.md) show that the same issue
persists when each key is weighted equally.

## Which features transfer?

**Tuning and inharmonicity.** The six Disklavier pitches sit 7–16 cents
above the corresponding Meta pitches. A [smooth scale aligned to the
six measurements](scale.md) reduced held-out tuning error from 5.53 cents
for an aligned donor to 4.61 cents. The inharmonicity coefficient also
became more predictable through E5. The upper register remains uncertain.

**Attack and touch.** We tested whether six observations change what a
pitch curve predicts. The comparisons use 380 withheld pitches at three
strike layers, excluding derivatives of the six source recordings in
each of five folds. The previous bank method and its donor were rendered
with the engine. The last three rows are estimates of acoustic features
from recordings. They measure the target we could aim for. They do not
demonstrate a corresponding improvement in synthesized audio.

| Mean absolute errors or distances | Shape | High band, dB | Hard–soft contrast, dB | Rise, dB |
|---|---:|---:|---:|---:|
| Donor playback | 0.328 | 9.79 | 9.88 | 2.91 |
| Previous adaptation playback | 0.311 | 9.12 | 9.38 | 2.92 |
| Smooth population mean | **0.280** | 6.37 | 7.00 | 2.17 |
| Mean plus constant offsets | 0.296 | 6.06 | 6.59 | 2.03 |
| Mean plus pitch-dependent offsets | 0.285 | **5.72** | **6.33** | **1.88** |

The six pitches help predict how brightness responds to touch. For
example, hiding each MX pitch in turn and using the other five reduced
hard–soft contrast error from 10.74 to 4.44 dB relative to the population
mean. Shape error increased from 0.250 to 0.266. The reference tests also
show weaker high-band prediction in C6–C8 than the previous adaptation
(6.08 versus 5.03 dB). A model should keep the population estimate for
weakly supported features.

On the six actual keys, the current bank already predicts high-band
level within 0.14 dB on average at the fitted velocities and 0.51 dB
on the 24 withheld strikes. The main opportunity is extending the attack
behavior consistently to other keys.

The attack study uses 100 ms Hann spectra below 12 kHz. Shape is Euclidean
distance between normalized square roots of energy in ten harmonic groups.
High band is the 2.2–12 kHz fraction in dB, contrast its change from
soft to hard, and rise compares RMS at 0–30 and 30–100 ms. These features
combine hammer, strings, radiation and recording technique. The population
mean uses a Gaussian smoother with a 2.5-semitone scale. The constant
correction is the median residual per layer. Pitch-dependent corrections
use kernel regression on residuals with equal constant and one-octave
Gaussian terms and unit diagonal regularization. These exploratory choices
were not optimized against independent instruments.

**Decay and soundboard.** Predicting harmonic losses at 600–800 ms from
the median of four instruments beat a single donor (4.38 versus 5.48 dB
error). A frequency-dependent correction raised error to 4.52 dB.
Its gain on early harmonic levels was only 0.067 dB. We cannot identify
a separate Disklavier soundboard response from these six notes.

## Recommendation for a subsequent fit

Use one continuous scale and one sustained-decay model for **all 88 keys**.
Keep measured early excitation and velocity response where supported.
Estimate sustained partial losses from multiple reference pianos, subject
to pitch and register, and let actual key and pedal events control release.
Do not force a held note to follow the late Disklavier recording. Avoid
a separate fitted board filter until observations support one.

Check the twelve semitone steps touching the recorded keys alongside
held-out accuracy. Compare the opening octaves and mixed chords at matched
gain with identical room processing. A coherent reconstruction is a
realistic goal. Authentic MX100A sustain remains unverified without
known-duration held recordings.

## Reproduce the additional measurements

Use the prepared source layout and packages in the [original study](README.md#playback-checks-and-reproduction).
The scripts read the existing banks and calculate diagnostics in memory.
Run from the repository root. DISK2 holds the extracted NPZ files. Omit
that argument to skip only the intermediate-velocity check.

```bash
s=scripts/pnc-study/mx100a
export PYTHONDONTWRITEBYTECODE=1 OPENBLAS_NUM_THREADS=1
bash scripts/steinway-physical/globalfit/build.sh "$D"
python3 "$s/score_study.py" "$D"
python3 "$s/attack_study.py" "$D" "$DISK2"
```

[Scale](scale.md), [resonance](resonance.md) and [playback](playback.md)
include their respective commands and limitations. The existing coefficients,
MP3s and instrument defaults are unchanged.
