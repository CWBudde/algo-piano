# Electric pianos, bells and harpsichords

[Experiment index](README.md) · [Keyboard playback](../../web/README.md#playing-the-piano)

These studies cover fitted sound and playing behavior. A measured pole
or feedback coefficient does not by itself identify a tine, reed or
pluck mechanism. See the [physical instrument goals](../../PLAN.md)
for those separate models.

## Rhodes Mark I and struck bars

The [42-strike comparison](../../scripts/struck-study/README.md#results)
varied capacity from 16 to 144 modes. Mean relative magnitude errors
are percentages. [Strike data](../../scripts/struck-study/measurements.csv)

| Test | 16 modes | 64 | 144 |
|---|---:|---:|---:|
| jRhodes3d fitted | 7.93 | 2.74 | 1.41 |
| Rhodes, six omitted strikes | 18.52 | 17.82 | 18.11 |
| Same six with bark | 17.77 | 16.62 | 16.78 |
| Hard vibraphone | 4.19 | 2.08 | 1.45 |
| Soft vibraphone | 2.48 | 1.35 | 0.98 |
| Tubular Bells 2 | 13.05 | 7.13 | 4.70 |
| Glockenspiel | 12.93 | 8.25 | 6.00 |

More modes improved reconstruction much more than velocity prediction.
[Modal bark](../../scripts/struck-study/README.md#rhodes-controls)
changes the growth of upper partials with velocity. Keep it adjustable.
The [Rhodes DWG fit](../../scripts/struck-study/README.md#rhodes-dwg)
used eight recorded roots and three layers to cover 36 keys. Its own
two-second training measure was 4.84%. The harmonic envelopes in
Spectral carry the hard strike's brightness.

**Listening check.** The 302-attack Prelude worked for Rhodes but sounded
poor on glockenspiel and vibraphone. All glockenspiel notes used the
lowest recorded root, shifted down by as much as 54 semitones. Nearest
root mapping, implausible register and late decay all limit that test.
The [renderer and source credits](../../scripts/struck-study/README.md#render-the-full-keyboard-prelude)
describe the common score and output normalization.

## Spectral size, fitting effort and CPU

The [34-configuration study](../../scripts/struck-study/compact-rhodes.md)
compares [oscillators, envelope points, diffuse bands and formulas](../../scripts/struck-study/compact-rhodes.csv).

| Change | Evidence | Conclusion |
|---|---|---|
| 12 → 24 oscillators | Six-note render cost rose from 40.8 to 59.7 ms per second of audio. | Keep 12 for Mark I. |
| 1,024 → 2,048 envelope points | Spectrum error fell from 2.234% to 2.066% with 128 bands. Render cost reached 41.4 ms. | More points mainly cost storage. |
| Replace envelopes with one or two exponential terms | 10.918% or 6.803%. Two terms plus 256 correction points reached 2.318%. | Retain measured envelopes. |
| Condition diffuse power on harmonics | 32 bands and 1,024 points reached 1.867% at 118 KiB in binary. | Use the smaller residual representation. |
| Three CMA-ES starts | Legacy score changed from 0.154239 to 0.154207. Only nine diffuse gains were optimized. | This small restart gain cannot predict the benefit of every longer run. |
| More recorded dynamics | Withhold the middle take on five roots. Four layers reached 16.34% versus 18.48% or 23.49% with three. | Extra measurements can matter more than extra oscillators. |

## Rhodes Mark II and missing pitches

Tim Kahn's recordings supplied 52 distinct pitches. The source previews
have one dynamic per pitch and a duplicate at MIDI 39. There are no
measured notes at MIDI 65–85. The [playback guide](../../web/README.md#playing-the-piano)
describes the 21 inferred notes and the refined Hybrid's 100 ms preserved
attack and 28 ms transition. Velocity-dependent level is possible here.
The source cannot validate a velocity-dependent timbre model.

* The private pitch study grouped endpoint poles by harmonic and aligned
  their phases. Across three overlapping 21-note test gaps the median
  spectral error fell from 39.15% to 30.00% versus nearest-root transfer.
  On isolated missing keys attack error rose from 21.66% to 34.60%.
  These are simulated gaps with recorded targets.
* [Damping trials](../../scripts/struck-study/README.md#test-modal-decay-between-measured-keys)
  addressed the long-lived lower endpoint. Adaptive damping improved
  the 13-key treble test but hurt the wider windows. The real gap has
  no internal reference recordings.
* On the 52 measured pitches the initial native Hybrid reduced median
  attack error from 2.81% Modal to 0.77%. Whole-strike error rose from
  1.06% to 1.63%. The 21 synthetic pitches are excluded because they
  used Modal itself as a proxy target. The refined sustain followed
  this comparison.
* The private storage audit compared 256–2,048 points and quantized
  envelopes. On 52 measured pitches the original Spectral bank had
  1.79% median spectrum error. The 1,024-point 10-bit trial reached
  1.85%, the 256-point version 2.75%. Retain the original roughly
  686 KiB bank by listener choice. File size and render CPU answer
  different questions.

The separate [nine-layer ETI study](../../scripts/struck-study/README.md#full-nine-layer-validation)
covers measured velocity variation. Its research log also documents
[bass phase](../../scripts/struck-study/README.md#eti-bass-phase-alignment),
[velocity-dependent poles](../../scripts/struck-study/README.md#eti-velocity-dependent-poles),
[alternative models](../../scripts/struck-study/README.md#alternative-eti-rhodes-models),
[hammer and magnetic pickup](../../scripts/struck-study/README.md#hammer-tine-and-magnetic-pickup),
[spring tuning](../../scripts/struck-study/README.md#tune-by-moving-the-spring)
and [loss versus pickup](../../scripts/struck-study/README.md#separate-mechanical-loss-and-magnetic-pickup-identification).
Keep those results separate from the Kahn preview study.

## CP80, Wurlitzer and Pianet

The private electric study used Greg Sullivan's E-Pianos and the kinwie
SFZ mapping. Attack normalization isolated timbre. The raw hard-minus-soft
median attack levels were −3.59 dB for five Wurlitzer pairs and −0.93 dB
for fifteen Pianet pairs. Playback applied one velocity gain curve.
See the [bank and verification notes](../../scripts/keyboard-web/README.md).

| Experiment | Observation |
|---|---|
| Wurlitzer EP203W intermediate dynamics | With four complete roots and three training layers, linear amplitude interpolation reached 38.08% versus 41.24% for the Rhodes bark curve and 38.06% with selected saturation. Little evidence for added distortion. |
| Pianet T transfer | Substituting the soft strike for the hard one cost 19.47% median spectral error. Retain both timbres. A one-period sustain loop reached 7.41% median error but omitted the attack and retained an observed cycle. |
| CP80 onset | On 81 strikes, a 128 ms transient correction and upper-band matching reduced first-100-ms error from 8.81% to 2.72% Modal and 17.16% to 4.17% Compact. The offline Compact correction depended on a particular noise realization. |
| DWG and action | Three loops, fitted excitation, transient and slow gain correction were tested on the electric instruments. CP80 and Wurlitzer used synthetic linkage, return and cabinet sounds on 56 Prelude pedal changes. No pedal-only recordings established those settings. Pianet releases at note-off. |

## Harpsichord registrations

The VCSL study covered French, Italian Stop 1, English Normal, English
Lute and the 61-key registration in the later comparisons. Flemish was
excluded from further fits. In the initial Flemish High diagnostic,
omitting bins below 59 Hz changed Modal error from 30.50% to 12.37%.
That diagnostic also removes legitimate bass content on other instruments.

| Problem | Test and result |
|---|---|
| Italian ending hiss | Short shared-onset releases missed delayed impacts and tonal tails. Preserve the opening, crossfade at 256–341 ms to persistent tones and eight residual bands, and remove tonal energy before fitting noise. Italian late error fell from 81.84% to 31.50% Compact and 67.93% to 24.63% Modal. Across seven registrations 150/228 Compact and 101/228 Modal releases passed selection. |
| English Lute overtones | A Chebyshev correction reduced 6–12 kHz Modal sustain level error from 4.68 to 4.07 dB. A 192-mode fit with a residual reached 1.04 dB. Energy-ranked Compact peaks reduced overall error from 19.77% to 12.55%. |
| French bass brightness | More poles still favored the strong low partials on MIDI 26 and 32. Sparse upper components recovered missing energy. Modal spectral error across 28 strikes fell from 7.23% to 5.79%. |
| Modal versus waveguide approaches | On 176 fitted strikes the revised Modal reduced mean spectrum error from 6.82% to 3.82%. Replacing the earlier DWG fit with the early Resonator Hybrid reduced 27.00% to 9.81%. These are in-sample comparisons. |
| Treble versus bass sustain | Across 55 French and Lute strikes, treble optimization reduced absolute upper-level error from 4.32 to 1.89 dB. Listening still exposed loss of bass overtones. The preferred Combined bank retains the bright strike and crossfades the lowest root to a separate sustain from 350–500 ms. |

The private comparisons scheduled the decoded tracks together in Web
Audio and switched with 18 ms gain ramps. The original source remained
unchanged. Numeric summaries above derive from local keyboard study
reports for key-off, English Lute, French, CP80, electric, Mark II and
the two harpsichord fitting rounds. The [web study](../../scripts/keyboard-web/README.md)
documents the distinction between cached strikes, real-time voices and
the offline experiments. Original audio and restricted models stay private.
