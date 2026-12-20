# Does the treble fade at the bridge or at the microphones?

**The sound can fade substantially faster at the ears.** In an independent
concert grand, the late fundamental relative to the attack was lower in
binaural pressure than in local bridge velocity on **50 of 60 paired
strikes**. The other ten gave small increases. The sign was consistent
across the five repeats of every key and session. The data give no support
for a universal microphone correction that extends a short treble decay.

These are forte strikes on another instrument. They cannot establish why
the [soft D7 and F7](soft-treble.md) of the Steinway B differ from our
predictions. They do show that the mechanical and acoustic envelopes can
diverge substantially even without a reverberant room.

[Aggregate measurements](../../internal/study/prediction/plath-treble.csv) ·
[Analysis script](../../internal/study/prediction/plath_treble.py) ·
[Independent bridge constraints](bridge-evidence.md)

## Fundamental decay

Compare mean power from 500 to 1,000 ms with mean power during the first
200 ms. Each cell below is the median of five **within-strike** differences
in dB, ears minus bridge velocity. Negative values mean the ears retained
less of the fundamental relative to their own attack. The final two columns
change only the reference window to 100–200 ms, excluding the initial pulse.

| Note | MIDI | Stage 7 | Stage 8 | 7 after onset | 8 after onset |
|---|---:|---:|---:|---:|---:|
| A5 | 81 | −5.62 | −5.87 | −7.71 | −5.96 |
| C6 | 84 | −14.96 | +0.92 | −17.66 | +1.59 |
| E6 | 88 | −0.51 | −6.45 | +3.33 | −5.97 |
| A6 | 93 | −6.00 | −7.55 | −4.41 | −11.52 |
| D7 | 98 | +0.84 | −10.72 | +0.04 | −13.27 |
| F7 | 101 | −6.84 | −5.24 | −6.36 | −1.53 |

At D7 in stage 8 the late fundamental fell **22.8 dB at the bridge and
33.3 dB at the ears** relative to the attack. All five paired differences
were between −11.2 and −10.5 dB. Stage 7 gave −29.7 and −28.9 dB, with
paired differences between +0.6 and +1.4 dB. Reporting only one session
would give a misleadingly precise answer.

For every D7 and F7 take, late fundamental power in both velocity and
binaural pressure was at least 26 dB above the pre-strike reference and
29 dB above the 2.5–3.5 s reference. Substituting acceleration for
velocity changed the median paired mechanical decay by less than 0.02 dB
in each of these four cells. Individual ears can differ appreciably.
For stage 7 F7 the left and right ear declines were 31.2 and 39.4 dB.
These comparisons measure envelope changes, which can include beating
and cancellations. They do not identify a single damping constant.

## Attack and sub-fundamental sound

The peak columns give the percentage of wide-band attack energy in its
loudest 10 ms. The low columns give low-band power relative to wide-band
power within the attack, in dB. Bridge columns use velocity. The ears
combine left and right power without phase cancellation.

| Note | Stage | Peak bridge | Peak ears | Low bridge | Low ears |
|---|---:|---:|---:|---:|---:|
| D7 | 7 | 11.5% | 45.4% | −28.8 | −8.9 |
| D7 | 8 | 27.6% | 35.0% | −23.8 | −9.7 |
| F7 | 7 | 38.2% | 45.5% | −27.7 | −10.6 |
| F7 | 8 | 30.7% | 39.8% | −26.9 | −9.7 |

For D7 in stage 7 even the fundamental alone concentrated 11.6% of
its energy into 10 ms at the bridge and 44.4% at the ears. A larger
low-frequency pulse alone cannot explain this change. The direction
also varies across notes. For C6 in stage 7 the wide-band shares were
19.7% at the bridge and 15.3% at the ears.

The low band is detectable at attack in both channels. On D7 and F7
the four median attack levels exceed the pre-strike level by 18–22 dB
in velocity and 49–55 dB at the ears. By 500–1,000 ms the bridge is
within 1 dB of its later reference, while binaural pressure remains
6.7–11.4 dB above its own. Noise limits the inference about late motion.
The microphones receive radiation from the whole instrument and potentially
the action. The sensor measures one direction at one termination. A
low-frequency signal at the ears alone cannot specify a local bridge
resonance, and a difference between the two channels cannot isolate the
microphone electronics.

## Controls and reproduction

[Niko Plath's 2019 data](https://doi.org/10.5281/zenodo.3271370), licensed
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), supply the
simultaneous sensor channels. This analysis derives aggregate statistics.
The [experimental description, §§9.1–9.2](https://ediss.sub.uni-hamburg.de/bitstream/ediss/6308/1/Dissertation.pdf#page=165)
describes the same lidless concert grand before and after a year of
concert use, tuned to A442, in an anechoic room. For each of these six keys
a normal accelerometer sat at the string termination. Dummy-head microphones
occupied the player's position. A force sensor pressed the key. Its peak
marks key bottom and supplies a shared clock. It cannot provide bridge
force for an absolute mobility estimate. All five takes per key and stage
are retained. The stages have different strikes and potentially different
tuning, voicing and sensor placements. Between-stage differences cannot
be attributed to aging.

- Use the common 50 kHz clock and set time zero to maximum absolute
  key force. Use −10 to 190 ms for attack, 200–500 ms for middle,
  500–1,000 ms for late, −80 to −30 ms for pre-strike and 2.5–3.5 s
  for tail. The tail may contain residual vibration.
- Remove DC over −100 to 3,900 ms and taper the outer 20 ms at both
  ends. Integrate bridge acceleration by dividing by i2πf away from DC.
  Apply the same zero-phase FFT bands to each signal. Wide uses raised
  cosine transitions at 60–100 Hz and 11.5–12.5 kHz. Low keeps the same
  lower transition with an 80 Hz upper transition centered at the smaller
  of 1,200 Hz and 85% of nominal pitch. The fundamental band passes ±6%
  around A442 equal temperament, tapering to zero at ±8%. These filters
  can smear sharp events. Use peak timing as an envelope diagnostic.
- Average squared values in each window and compute 10 log10 of ratios.
  The CSV reports medians over takes. Columns ending in `_vs_velocity`
  subtract velocity within each take, in percentage points or dB.
  Minima and maxima show repeat spread. No cross-sensor gain is fitted.

From the project root with Python 3 and NumPy, use a fresh private cache
directory on a filesystem that supports sparse files.

```sh
work=$(mktemp -d "$HOME/.cache/algo-piano-tmp/plath.XXXXXXXX")
python3 -B internal/study/prediction/plath_treble.py --fetch "$work/partial.zip" "$work/measured.csv"
cmp "$work/measured.csv" internal/study/prediction/plath-treble.csv
```

The download uses one ZIP directory range plus twelve ranges covering
only the requested key/session groups, 302,983,176 bytes total. The sparse
archive has the original logical length. ZIP CRCs are checked on reading
the 60 selected CSV files. Omit `--fetch` and give a fresh output path to
repeat from a local archive. No raw channels enter the repository.
