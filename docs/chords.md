# What makes a piano chord sound right?

**Start by checking the balance between keys.** In the controlled Disklavier
recordings, restoring each key’s measured loudness nearly halved the median
spectral error of Modal chords. Turning off both simulated coupling and
sympathetic resonance changed the score by less than 0.00007 on any of
the 40 acoustic chords at the settings tested.

A fitter can make every isolated strike equally loud at a given velocity.
That makes it easy to compare tone across keys, but it also erases real
differences. If the upper note of a triad was quieter on the recorded piano,
equalizing it brings out its harmonics in the chord. Turning down the whole
chord leaves that imbalance intact.

## How we tested it

We fitted Modal and DWG to 54 isolated strikes from Riccardo Simionato’s
[PianoNotesCollection](https://doi.org/10.5281/zenodo.7620389)
([CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)). Each of three
acoustic uprights supplied six keys at three strike levels. We tested two
voicings per piano, an upper A4–C5–E5 and a lower A3–C4–E4, with F3–A3–C4
as the lower Yamaha U3AS chord. Compact was outside this study.

We compared simultaneous model strikes with recorded triads after matching
the overall level of the first 200 ms. The score measures relative differences
in spectral magnitude over 1.5 seconds. Lower means a closer spectral match.
The numbers are medians, not percentages of realism.

| Instrument | Chords | Modal original → calibrated | DWG original → calibrated |
|---|---:|---:|---:|
| Yamaha Disklavier MX100A | 14 | 0.3175 → 0.1576 | 0.4565 → 0.3261 |
| Yamaha U3AS | 10 | 0.4313 → 0.2853 | 0.4761 → 0.3536 |
| Schimmel | 16 | 0.3390 → 0.3535 | 0.3797 → 0.3848 |

The calibration adjusted each key’s attack level and the strength of twelve
harmonic bands as a function of velocity. It used only isolated strikes.
We had already examined these chords when choosing the method, so this is
an exploratory result. The strongest evidence comes from the MIDI-controlled
Disklavier. Both models improved on every chord, including all eight at
velocities 40, 50, 70 and 80, between the recorded anchors of 30, 60 and 90.

## What changed the sound?

- **Balance accounted for most of the gain.** Simply scaling and summing
  the original Disklavier solo renders gave 0.1583 for Modal and 0.3277
  for DWG, close to the full calibration.
- **Brightness mattered more on individual DWG notes.** Across 24 Disklavier
  strikes at withheld velocities, median absolute error in attack energy
  from 2.2 to 12 kHz fell from 5.46 to 1.93 dB. Modal was already within
  0.45 dB on the same measure.
- **The Schimmel result argues for caution.** Only two of its 16 chords had
  isolated recordings within five velocity units for all three keys. Human
  hammer speeds were estimated, and microphone placement can affect the
  balance. We retained the original Schimmel fit for comparison. No changes
  were applied to the five playable pianos.

## Why the fading chord is harder to interpret

We also tried reconstructing recorded chords by aligning and adding
recorded single notes. On the Disklavier the median waveform residual was
17.4 dB below the chord during the opening 300 ms, but only 1.8 dB below
it from 400 to 1,500 ms. The chord itself had grown very quiet by then.
Timing, phase drift, different strikes, releases and room noise all affect
that comparison. Even repeated single notes differed substantially late
in their decay.

In the engine, disabling both interactions made separately rendered notes
sum to the simultaneous chord within about −136 dB. Enabling them produced
a measurable difference, small relative to the recording discrepancies.
This tells us how much the current simulation contributed. Measuring real
sympathetic transfer still requires matched strikes with the neighboring
keys alternately held silently and released.

## Hear and reproduce the comparison

After running the [original study](../scripts/pnc-study/README.md) and
[dynamics experiment](../scripts/pnc-study/DYNAMICS.md), open
`out/pnc-dynamics/listen.html` locally. Choose the upper Disklavier triad
at velocity 50. Compare the recording (1) with Modal (2 and 3) and DWG
(4 and 5). Listen for which note stands out as the attack settles.
The [original results](../scripts/pnc-study/RESULTS.md) also cover 84
digital control chords, timing alignment and the engine switch tests.
