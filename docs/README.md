# Algo Piano today

See the [experiment index](experiments/README.md) for fitted banks,
physical prediction studies, failed hypotheses and reproduction commands.
The [latest damping and bridge comparison](experiments/joint-loss.md)
asks whether the same recordings can identify both loss mechanisms.

## Compare the instruments

Open the [web demo](https://cwbudde.github.io/algo-piano/), choose a **Sound**
and press **Demo**. Change **Model** and press **Demo** again to hear the
same Rachmaninoff passage. Keep the window width fixed during the comparison.
The wider keyboard adds a bass part. To compare pianos, keep the model fixed
and switch the sound.

| Model | How it makes a note | What to listen for |
|---|---|---|
| Spectral (Compact) | Oscillators follow fitted envelopes, with noise bands for the remaining sound. | Compare the attack and the fading treble on a held note. |
| Modal | Up to 144 damped resonances per key reproduce measured frequencies and decay rates. | Hold a chord and listen for changes in the balance of its partials as they fade. |
| DWG | Three digital waveguide loops per key model vibrating strings with frequency-dependent loss and dispersion. | Listen to the initial strike and the beating between slightly detuned strings. |
| Resonator Hybrid | Feedback bins, residual modes and a fitted strike with optional separate sustain. | Compare the attack and changes in late overtones across velocities. |

The acoustic studies cover **Steinway B, Yamaha C5, Yamaha C3, Kawai Grand and Meta
Upright**. The recordings supplied the fitting targets. The acoustic engines
synthesize the notes during playback. The banks cover three strike levels
at MIDI velocities 32, 80 and 127. Some source libraries have gaps, so
neighboring recordings supply some pitches.

The native instruments cover **A0–C8** (88 keys). The web keyboard shows
**C4–B5**, adding **C3–B3** when space permits. See the [web controls and
MIDI demo](../web/README.md) for playing instructions.

## How the fits evolved

The early experiments tried to reproduce a single C4 by adjusting a shared
preset, hammer, strings and impulse responses. The [C4 targets](overnight-fit.md)
remain open for that waveguide experiment. They measure agreement with one
take under a specific scoring method. They do not grade the current
instruments.

The playable banks store coefficients for individual keys and
strike levels. The physical fits already capture body coloration, so the
web demo starts those models dry. Adding room sound is a separate choice.
The [physical bank report](../scripts/steinway-physical/full-range/README.md)
and [Compact report](../compact/README.md) document recording sources,
pitch substitutions, fitting methods and results. Their scores use different
measurements and cannot be ranked against one another.

[Current calibration](../scripts/steinway-physical/full-range/README.md#current-calibration)
uses measured key balance for Meta Upright in Modal and DWG. On A0–B2,
the [extended Kawai Grand DWG fit](../scripts/kawai-dwg/README.md) uses
24 or 48 excitation orders per key. The other four pianos use 24.

The [chord experiments](chords.md) tested whether fits made from single
notes also work together. Restoring the recorded loudness balance helped
on two of three study pianos. These six-key experiments remain separate
from all five playable instruments.

## Technical reading

- [Parameterization audit](parameterization.md) examines redundant gains, missing dimensions,
  and how much tuning, touch and decay can be shared across keys.
- [Engine architecture](../ARCHITECTURE.md) and [convolution](convolution.md)
  describe the physical engine. [Benchmarks](../BENCHMARKS.md) cover runtime costs.
- [Preset optimization](optimization-workflow.md) and [multi-note validation](multinote-validation.md)
  cover the earlier preset workflow and its isolated-note tests.
- [Hammer listening test](hammer-ab.md), [contact convergence](contact-reference.md),
  [bridge study](bridge-reference.md) and [double decay](double-decay-fit.md)
  examine individual physical mechanisms.
- [C4 error attribution](c4-attribution.md) and [recording bandwidth](c4-bandwidth.md)
  investigate the distance to the original reference.
- [Optimizer audit](optimizer-audit.md), [screening](optimizer-screening.md)
  and benchmarks at [600](optimizer-benchmark.md) and [2,400](optimizer-benchmark-2400.md)
  evaluations compare search methods.
