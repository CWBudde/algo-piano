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

## Sympathetic resonance after key release

The triad scores above predate this change. A short strike against a
held key makes transfer easier to isolate than a chord with all the
hammers sounding at once.

In the wide web demo, select Steinway B and either DWG or Modal. Leave
Sustain off and Damper on. Right-click C3 and wait for it to fade. Tap
C4 for about 100 ms. After C4 stops, listen for a quiet C4 pitch coming
from C3's second partial. Right-click C3 again to damp it. For a control,
repeat with C♯4. To remove the initial C3 sound, increase Silent zone
and right-click near the top of the C3 key.

### How the fitted models respond

Previously, only unstruck receivers got extra radiation gain. On C3 this
made the transferred signal about 19 dB quieter after an earlier hammer
strike. The fitted models now separate the sympathetic sound from the
direct strike. The existing physical feedback and sparse coupling remain.
The additional response uses a parallel filter bank, following the
approach of [Zambon et al., DAFx 2008](https://dafx.de/paper-archive/2008/papers/dafx08_37.pdf).

Each lifted damper admits the sum of the **other** strings' bridge signals
to up to eight damped oscillators below 8 kHz. DWG uses the fitted partial
frequencies and estimates loss from the three loops. Modal selects a strong
sustained fitted pole near each harmonic. The amplitude decay rates are
bounded to 0.9–6 per second. Damper contact reduces the drive and adds up
to 33 per second of loss. These oscillators radiate into the body mix
without driving the bridge again. The Resonance gain slider scales the
return with a square root and still controls the original feedback linearly.
Its maximum now matches the engine clamp. The Coupling selector controls
the separate sparse network. Compact has no such receiver bank.

### Measured transfer

Steinway B, 48 kHz web WASM, dry, velocity 96, C3 held 18 seconds before
a 100 ms C4 tap. Subtract the two separately rendered solo signals from
the combined waveform before measuring RMS over 1.00–1.25 seconds after
C4 release. The C4 attack was about −23 dBFS.

| Model | Before | Current | Current with silent C3 |
| --- | ---: | ---: | ---: |
| DWG | −115.6 dBFS | −63.5 dBFS | −63.5 dBFS |
| Modal | −116.0 dBFS | −68.8 dBFS | −68.8 dBFS |

With a silent C3, the same tap also produced a measurable return on
the other four pianos. DWG and Modal respectively measured −78.6 and
−68.6 dBFS on Yamaha C5, −81.0 and −74.3 on Meta Upright, −69.9 and
−64.8 on Yamaha C3, and −65.4 and −76.3 on Kawai Grand. The response
depends on the strike spectrum, tuning and decay of each fit.

The regression test shortens the initial hold to one second and measures
0.5–1.5 seconds after release. C4 excited about 25 dB more response than
C♯4 for DWG and 20 dB more for Modal. It checks energy near 262 Hz and
that damping C3 reduces the response by at least 40 dB. The absolute
level is an engineering choice. Validation against matched recordings
with C3 held and damped remains open.

The full-range stress test plays three dense chords with all dampers up.
It covers both models, five sounds and 44.1/48 kHz. Steinway uses the
maximum feedback gain and an 18-second free tail. The other banks use
the fitted default and five seconds. All 20 tails decayed, with RMS below
−100 dBFS from one to two seconds after pedal release. Raw peaks reached
1.214 before output protection. Keep the limiter enabled for dense chords.
On a Ryzen 5 4600H, the 88-key Modal sustain benchmark took 3.87–4.26 ms
per 256 frames in three runs, up from a 3.53 ms baseline run. All used
zero render allocations. The 48 kHz deadline is 5.33 ms. These timings
depend on CPU load and vector support.

```sh
go test ./internal/webvoice -run TestHeldOctaveTransfer -v
PIANO_RESONANCE_STRESS=1 go test ./piano -run TestReceiverStress -parallel 4 -v
go test ./piano -run '^$' -bench BenchmarkFittedModalSustain -benchmem
```
