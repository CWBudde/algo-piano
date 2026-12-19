# Why do E♭2 and E2 differ?

The 14.93 dB difference concerns **prediction errors** in a weak frequency
band. It is neither the level difference between the recorded notes nor a
general timbre distance. The model overpredicts high frequencies on E♭2
while the relative level of those frequencies in the recording is unusually
low at the two middle layers. The discrepancy almost disappears on the
hardest strike.

## Separate the signal paths

The measure is 10 log10 of energy from 2–12 kHz divided by energy below
12 kHz in the first two overlapping Hann frames (128 ms). Values are
arithmetic means in dB across nominal velocities 32, 56, 80 and 127.
Model rows also average Modal and DWG. Negative values in the difference
column indicate a darker E♭2.

| Signal | E♭2 | E2 | E♭2 minus E2 |
| --- | ---: | ---: | ---: |
| Original left | −47.26 | −40.32 | −6.95 |
| Original right | −45.41 | −45.79 | +0.37 |
| Both channels, powers added | −46.41 | −43.33 | −3.09 |
| Unfiltered mono sum | −46.11 | −41.11 | −5.00 |
| Prepared reference | −46.07 | −41.02 | −5.05 |
| Model before radiation | −23.72 | −32.93 | +9.21 |
| Model after radiation | −29.81 | −39.70 | +9.89 |
| Model minus reference | +16.25 | +1.32 | +14.93 |

The contributions to the error gap are approximately 3.09 dB from the
recorded stereo power contrast, 1.91 from summing to mono, 0.05 from
high-pass filtering, 9.21 from the opposite contrast in the simulated
bridge signals and 0.68 from differential radiation. Rounded values may
not add exactly. This is a signal-path identity, not a causal partition of
the instrument. The fitted mechanics already depend on the mono reference.

| Nominal velocity | Recorded E♭2 | Recorded E2 | E♭2 error | E2 error |
| ---: | ---: | ---: | ---: | ---: |
| 32 | −53.12 | −47.08 | +21.65 | −3.26 |
| 56 | −53.26 | −46.88 | +21.24 | +4.44 |
| 80 | −47.18 | −39.45 | +19.75 | +6.78 |
| 127 | −30.71 | −30.68 | +2.38 | −2.66 |

Moving the window 32 ms later leaves a 4.98 dB reference gap. At 250 ms
it is 4.88 dB. Changing the lower cutoff to 1.5, 2.5 or 3 kHz leaves the
E♭2 error at +14.83, +14.95 and +15.98 dB. The small mean E2 error hides
both signs across dynamics and a −6.76 dB error above 3 kHz. At the softest
layer, E2 has *less* absolute high-band energy than E♭2, yet a greater
high-band fraction because its overall level is much lower.

## Recording and preparation

[Meta's release](https://github.com/facebookincubator/Meta-open-sound/releases/tag/meta-piano-v1.0.0)
describes a felt-damped upright. [The sample inventory](https://github.com/facebookincubator/Meta-open-sound/blob/main/systems/instruments/meta-piano/README.md)
specifies four dynamics. The nominal MIDI values are pilot assumptions.
There is one take per cell and no measured hammer speed. The release does
not establish the action condition, felt placement, exact scale, microphone
positions or upstream processing.

- The original archive hash matched the release metadata and the 84 audited
  WAVs matched their archive entries byte for byte. The decoded stereo WAVs
  reproduce the prepared floats within 0.000001. Both notes use the same
  38.75 Hz double high-pass. No evidence of swapped note labels or truncated
  attacks emerged. The preparation trims only 0–4 ms on these eight takes.
- Both keys increase in first-200-ms RMS at every layer. The soft E2 is
  7.42 dB quieter than soft E♭2, whereas at layer two they differ by only
  0.32 dB. Comparable nominal velocity need not imply comparable impact.
  Twelve of 21 hard strikes peak within 0.01 dB of −2.02 dBFS during the
  first four seconds, including this pair. That suggests a common ceiling
  or gain treatment. Scalar gain cancels in the ratio. Nonlinear processing,
  earlier clipping, editing and denoising remain possible.
- A strong stereo effect occurs at E2's second partial near 164 Hz.
  Summing to mono loses 9.38 dB relative to mean channel power there, versus
  0.30 dB on E♭2 near 155 Hz. The effect persists across all four layers.
  It is frequency selective. Mean high-band losses are 3.24 and 2.77 dB,
  respectively. A microphone position, room reflection or radiating mode
  can change the relative phase. The WAVs alone cannot separate them.
- No sustained digital zero runs appeared in either channel from 20 ms to
  two seconds on these notes. A weak line near 10,413 Hz is around −99 dBFS
  in both. The files start too near the strike for a reliable pre-strike
  noise estimate. Noise, damper lift, key and action transients could affect
  weak bands. Earlier and later windows argue against a single isolated click
  explaining the gap.

## What is happening inside the model?

The [mechanical trace](bass_trace.csv) reproduces the 16 original attack and
overall errors at stored precision. Every simulated strike had one continuous
interval of positive total hammer force. Mean contact duration was 3.73 ms
on E♭2 and 4.39 ms on E2. The fitted stiffness coefficients for E♭2 versus
E2 were 8 vs 1, 4 vs 1, 8 vs 2 and 2 vs 1 (in billions, in ascending held
velocity order). The contact law normalizes exponents at 0.5 mm compression.
These are surrogate coefficients. The four values for a key come from
four separate training folds, not a velocity-dependent hammer material.

For a diagnostic sensitivity check, substitute one parameter block at a
time from the other key's fit in the same fold. Keep the struck pitch,
velocity, board, mass rule and other parameters fixed. No refit or selection
uses the held-out strike. The columns show the mean signed change in the
predicted high-band fraction in dB. Equal parameter values give zero.

| Substituted block | E♭2 | E2 |
| --- | ---: | ---: |
| Hammer stiffness coefficient | −8.74 | +9.39 |
| Strike position | +0.40 | −0.28 |
| Contact width | +0.50 | −0.19 |
| Other felt law and contact integration | +0.19 | −0.81 |
| Wire count and detuning | −0.14 | +0.14 |
| Inharmonicity coefficient | −0.03 | −0.05 |
| Bridge feedback strength | +0.03 | −0.03 |

The coefficients are coupled. The changes cannot be added or interpreted as
power contributions. Even with the E2 coefficient, E♭2 still has about
7.52 dB mean excess. At velocity 56 the keys have identical fitted strike
position, width, felt law, string count, detuning and feedback. Exchanging
stiffness alone moves E♭2 by −8.98 dB and E2 by +9.13 dB. This isolates a
strong lever inside the model without demonstrating physical damage.

The [joint search](physical/joint.go) optimizes relative spectral magnitude
over a second. At −53 dB only about five millionths of the scored energy
lie above 2 kHz. Matching strong low partials can therefore outweigh very
large relative errors in that band. The [initial fit](physical/fit.go) uses
coarse hammer grids and the subsequent search can trade stiffness against
radiation, strike geometry and losses. The model has no separate moderator
felt layer, spatial microphone transfer or measured launch speeds. Earlier
[oversampling and felt tests](excitation.md) barely changed the E♭2 excess.
The agreement between solvers points toward a shared assumption.

## Instrument and recording hypotheses

| Possible cause | Evidence and limits |
| --- | --- |
| Felt damping or uneven hammer voicing | E♭2 is darkest among the 21 notes at layers 2 and 3, but ninth darkest at layer 4. Its high-band fraction increases by 16.47 dB from layer 3 to 4. Nonlinear felt compression, grooves, alignment or differing strike speed could contribute. An upright [muffler can insert felt](https://hub.yamaha.com/pianos/p-acoustic/how-does-a-piano-work/) but the release does not identify a pedal or moderator arrangement. |
| Broken or poorly regulated action, worn hammer, string or damper fault | [Voicing and regulation affect tone](https://www.ptg.org/ptgmain/piano/care/care-faqs). Both notes have consistent pitches, increasing level, sustained partials and similar decay within each key across dynamics. E♭2 loses 8.27 dB on average from the first 200 ms to 750–950 ms versus 6.25 on E2. A dead note or catastrophic fault is unlikely. Partial damper contact, a muted unison, a loose winding, buzz, asymmetric hammer contact or double strike cannot be diagnosed from one mixed take per dynamic. |
| Compact upright scale, cross-stringing or bridge break | Available space constrains string length, winding and stiffness. [Bass winding and tension](https://acoustics.org.nz/wp-content/uploads/Keane_M_NZA2004_b.pdf) can change partial spacing. Pooled estimates of the inharmonicity coefficient are 0.000126 and 0.000112, within the local range. Larger jumps appear at 33–34 and 49–50. No distinct scale break is evident at 39–40. Without the string map, dimensions, bridge location or physical wire counts a transition cannot be ruled out. Small grands can also have short bass strings. |
| Bridge, ribs, cabinet, lid, wall and room | [Measured bridge impedance](https://www.speech.kth.se/music/5_lectures/wogram/impedance.html) depends on where a string drives the board. [Upright board modes can localize between ribs](https://arxiv.org/abs/1305.3057). The channel contrast makes spatial transfer plausible. Our shared filter has only eight nominal resonances up to 1589 Hz, identical for all keys per fold. Its small differential effect cannot exclude a local resonance or cancellation on the real piano. |
| Strike nodes, beating and sympathetic motion | E♭2 always selected the minimum strike fraction 0.09, but position alone had modest influence in the fitted range. The earlier [beating screen](../strikecheck/README.md) could not reliably separate source strings. Actual wire count, phase, afterlengths, polarization and pedal state remain uncertain. |
| Performance and sample preparation | Hammer speeds, timing, recording gain, compression and microphone layout are undocumented. A single take conflates touch and key differences. Stereo cancellation is measured, while its precise origin is unknown. A larger adjacent change exists at F♯2–G2 (16.96 dB in the recordings alone). A single exceptional interval does not establish a mechanical break. |

The most informative next check is to fit against channel **powers** before
summing waveforms, then compare fitted stiffness and low-partial levels on
these same keys. Preserve the mono playback comparison separately. A physical
diagnosis would need repeated strikes at measured hammer speeds with the felt
engaged and disengaged, a string and bridge map, individual unison muting and
simultaneous close and room recordings. No production model was changed.

## Reproduce

Use the original release WAV archive, its extracted directory and the
[pinned array](README.md). Python 3.11+, NumPy and FFmpeg are required for
the source audit. The [84 recording rows](bass_source.csv) cover MIDI 31–52
excluding reserved MIDI 36. The independent pitch grid pools the first
12 partials across all dynamics for diagnosis only. No pooled estimate
enters the predictive fit. Mono partial losses compare power of the channel
average with average channel power within ±4 bins around each stretched
partial in a one-second Hann window. The Go command uses training-only
fits, prints numbers and saves no sound.

```sh
python3 internal/study/prediction/bass_audit.py "$META" "$work/raw.npy" "$archive"
go run ./internal/study/prediction -bass "$work/raw.npy"
```
