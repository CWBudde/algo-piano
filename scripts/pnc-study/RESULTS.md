# What changes when three notes sound together?

[Open the listening comparison](../../out/pnc-study/listen.html) in a browser.
Use 1–4 to compare the recording, the aligned sum of isolated notes, Modal and DWG.
Start with Disklavier velocity 60, then switch to 50, which neither model saw in fitting.
Try both registers. All 160 clips are embedded, dry and level-matched.

**The strongest lead is the loudness balance between keys.** On the MIDI-controlled
Disklavier, restoring the relative levels measured in isolated notes halved
Modal’s median chord error. Switching inter-note coupling and resonance off
changed the same score by less than 0.00007 on any acoustic take. The
recordings support testing key balance before increasing resonance.

## Single-note calibration

We fitted 54 isolated strikes from the [PianoNotesCollection](https://doi.org/10.5281/zenodo.7620389)
to both physical models. Each piano has six measured pitches, three velocity
anchors and two [coefficient banks](../../out/pnc-study/). The 36 key/model
calibrations all passed level sweeps at 44.1 and 48 kHz. Minimum adjacent
increase was 0.0806 dB or greater. Maximum absolute level error at the
anchors was 0.0015 dB. This checks dynamics rather than timbral fidelity.

| Acoustic upright | Modal error | DWG error |
|---|---:|---:|
| Disklavier MX100A | 0.0928 | 0.2634 |
| Schimmel | 0.0681 | 0.2130 |
| Yamaha U3AS | 0.1120 | 0.2673 |

These are mean [solver spectral errors](../../out/pnc-study/selected.csv)
on the training strikes, using frame-relative errors. The next tables use
a separate recording-level spectral distance over the first 1.5 s, normalized
by attack RMS. Smaller values indicate closer spectral magnitudes. Neither
measure is a listening score.

On Disklavier singles, median Modal error rose from 0.035 at the three
training velocities to 0.084 on the four held-out velocities. DWG was
0.305 on both. The DWG error is already substantial at the anchors.
The Modal result points to sensitivity to velocity interpolation.
[Single-strike scores](../../out/pnc-study/singles.csv)

## Chords excluded from fitting

| Piano | Takes | Median Modal error | Median DWG error | Modal lower |
|---|---:|---:|---:|---:|
| Disklavier MX100A | 14 | 0.318 | 0.456 | 14/14 |
| Schimmel | 16 | 0.339 | 0.380 | 16/16 |
| Yamaha U3AS | 10 | 0.431 | 0.476 | 10/10 |

The comparison holds on every take, including the attack alone. These
are just two voicings per instrument and repeated measurements of the same
keys, so the counts cannot be extrapolated to arbitrary music. Only the
Disklavier has exactly matched input velocities for all keys. For the human
pianos a single common velocity cannot reproduce all three hammer speeds.

**Level experiment.** Our fitter calibrates different keys to the same
target attack level at each anchor. Using just the three training measurements
per key, we interpolated each key’s attack RMS and rescaled the independently
synthesized notes before summing. The chord recording was excluded from
that estimate. This tests relative loudness because both sums receive the
same overall level-matching procedure.

| Median spectral error of summed model notes | Modal equalized → restored | DWG equalized → restored |
|---|---:|---:|
| Disklavier, all 14 | 0.318 → 0.158 | 0.456 → 0.327 |
| Disklavier, 8 unseen-velocity chords | 0.311 → 0.158 | 0.444 → 0.323 |
| Schimmel | 0.339 → 0.388 | 0.380 → 0.416 |
| Yamaha U3AS | 0.431 → 0.327 | 0.476 → 0.374 |

Both models improved on all 14 Disklavier chords. On the Schimmel each
improved on only 6 of 16. The Schimmel’s three lower keys have very
different sampled velocity ranges, and only two chords have all singles
within five units. The measured level differences can also reflect the
microphone position. The result supports testing a smooth, instrument-specific
level curve on better-controlled recordings. It does not justify applying a
blanket gain correction to the released pianos.
[Per-chord predictions](../../out/pnc-study/predictions.csv)

## Which differences survive alignment?

We predicted the recorded chord from the closest available isolated
recordings, estimating three delays and gains on the opening 300 ms.
The table reports median residual level relative to the reference.
More negative is better. A positive residual means the error has more
energy than the reference in that window.

| Dataset | Chords | Opening 0–300 ms | Unseen tail 400–1500 ms |
|---|---:|---:|---:|
| Disklavier | 14 | −17.4 dB | −1.8 dB |
| Schimmel | 16 | −8.0 dB | +0.2 dB |
| Yamaha U3AS | 10 | −8.2 dB | +1.7 dB |
| Sample-based controls | 42 | −22.9 dB | −17.5 dB |
| Physical-model controls | 42 | −13.0 dB | −6.7 dB |

Three checks help interpret these numbers.

1. **Timing matters.** Disklavier tail error was +4.1 dB after coarse onset
   alignment, −1.2 dB after fine timing adjustment and −1.8 dB with gains.
   Summing spectral power instead of phase-sensitive waveforms only reduced
   its median late spectral error from 0.485 to 0.450.
2. **The difference develops early.** Using only 80 ms to fit timing and
   gain, the Disklavier lower chord predicted 150–300 ms at −13.9 dB versus
   −3.7 dB for the upper chord. The lower chord was easier at all seven
   velocities. By 400–800 ms the two registers were already 38 and 44 dB
   below their opening levels. The upper chord crossed −20 dB at 150 ms
   versus 250 ms for the lower. The same test reaches different parts of
   their decays.
3. **Single strikes also vary.** On the 139 same-key comparisons, even
   pairs with identical human velocity labels had median tail residuals of
   +0.3 dB on Schimmel and +1.0 dB on Yamaha, with only seven pairs each.
   The 36 adjacent-velocity Disklavier pairs gave −2.0 dB. There are no
   exact-velocity Disklavier repeats for this test.

[Alignment](../../out/pnc-study/triads.csv) · [Earlier prediction windows](../../out/pnc-study/windows.csv) · [Same-key comparisons](../../out/pnc-study/repeats.csv)

## What the engine contributes

Across 320 model, chord and switch combinations we compared simultaneous
strikes to summed model singles, then repeated the sum with the other two
dampers silently lifted. With both interactions disabled the ordinary sum
agreed to about −136 dB. Median late residuals relative to each engine’s
own chord were as follows.

| Switches | Modal | DWG |
|---|---:|---:|
| Both disabled | −136.2 dB | −136.2 dB |
| Coupling only | −73.8 dB | −79.7 dB |
| Resonance only | −70.8 dB | −72.2 dB |
| Both enabled | −68.1 dB | −72.3 dB |

With both enabled, lifting the other dampers during the solos changed the
sum by −56.7 dB for Modal and −64.8 dB for DWG. These are small effects at
the tested settings. The held-key comparison also changes active-note
scaling and radiation. The much larger acoustic residual includes independent
performances, phase drift, unobserved releases, room and noise. Increasing
coupling until it matches that residual would attribute all of those effects
to the strings. Direct validation still needs matched strikes with the other
keys silently held and released. No shipped parameters were changed.

[Interaction controls](../../out/pnc-study/interaction.csv) · [Methods, attribution and reproduction](README.md)
