# Compact for native instruments

The plugin plays A0–C8 from three fitted strikes at velocities 32, 80 and 127.
Each strike uses up to 12 sinusoidal oscillators, 1024 complex envelope
points and a diffuse residual with 32, 64 or 128 bands. At high pitches only harmonics
below Nyquist are played. The engine synthesizes the sound without sample playback.

All five pianos share C3–B5 with the [web player](../web/README.md#compact).
The native banks supply the outer 52 keys. The [binary bank study](../scripts/compact/README.md)
covers the subsequent residual refit, storage and rendering measurements.

Meta Upright applies a 16–19 kHz cosine roll-off to the diffuse noise bands
when loading the bank. This suppresses the recorded hiss near 20 kHz on soft
strikes. For MIDI 88–108 the native bank also uses [54 refitted strikes](../scripts/compact/README.md#installed-selection)
with a 16 kHz oscillator ceiling. Nine strikes kept their earlier fits.

## Original harmonic fits

The original native study reused the web rows for Steinway B and Yamaha C5
and fitted the other three pianos across the full keyboard. The table covers only
newly fitted strikes. Lower distance indicates a closer match on the training
recordings. The registers and sources differ between rows.

| Piano | New strikes | Initial mean distance | Refined mean distance |
| --- | ---: | ---: | ---: |
| Steinway B | 156 | 0.21518 | 0.19885 |
| Yamaha C5 | 51 | 0.22921 | 0.20563 |
| Headroom Piano (Yamaha C3) | 90 | 0.14800 | 0.13371 |
| Kawai Grand | 109 | 0.26463 | 0.25304 |
| Meta Upright | 264 | 0.22764 | 0.21818 |

We used the [physical study's prepared recordings](../scripts/steinway-physical/full-range/README.md)
at 48 kHz mono, truncated or zero-padded to six seconds. The initial
`pianolab fit compact` run used a 128-sample hop, tail weight 0.55, low onset gain
0.05 and diffuse gain 0.85 (0.78 for Yamaha C5). Three least-squares
sweeps and 150 generations of separable CMA-ES followed the refined web
procedure. This reduced distance for 560 of 670 strikes. All use the
refined settings. Some short, quiet high notes, particularly on Kawai,
retain more energy than the reference during decay. The six-second
comparison also penalizes residual sound after the recording ends.

The two Yamahas and Kawai share nearest recorded strikes between neighboring
keys. The player shifts the oscillators and retains the original envelope
timing. Steinway uses the physical study's substitutions for missing takes.
For every key the first 200 ms determine layer gain, polarity and adjacent
layer correlation. This preserves the web velocity curve during crossfades.
The native banks decode on first use and share immutable data across instances.

## Recording credits

- Steinway B comes from Lawrence Fritts' [University of Iowa Musical Instrument Samples](https://theremin.music.uiowa.edu/MISpiano.html).
- Yamaha C5 adapts Alexander Holm's [Salamander Grand Piano](https://github.com/sfzinstruments/SalamanderGrandPiano/tree/3382bf9496bba2486f5ab0de55a264d1dfc38404), SFZ mapping by kinwie, under [CC BY 3.0](https://creativecommons.org/licenses/by/3.0/).
- Yamaha C3 adapts Bengt Nilsson's [Headroom Piano](https://github.com/sfzinstruments/BengtNilsson.HeadroomPiano/tree/2a7df3f7252227a3484202c1d61bc1bfe352a971), SFZ mapping by kinwie, under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
- Kawai Grand uses [Versilian Community Sample Library](https://github.com/sgossner/VCSL/tree/c1ea7bcc3c7309650ab0da9d15c9cd1fbc4a4c7e) player sustains and Meta Upright uses [Meta Piano 1.0.0](https://github.com/facebookincubator/Meta-open-sound/releases/tag/meta-piano-v1.0.0), both CC0.
