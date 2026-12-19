# Algo Piano Web Demo

Browser-based piano demo using WebAssembly and a main-thread audio callback.

## Local Development

### Build WASM

```bash
./scripts/build-wasm.sh
```

The script builds the player with the `pianoweb` tag and stages 21 gzip-compressed banks
and five paired Resonator Hybrid banks as `web/dist/banks/*.bank`. Serve these files
as binary data. The player decodes gzip itself. Deploy the entire `web`
directory together, as the Pages workflow does.

The additional 21 banks in `web/study/` ship with the checkout. The browser
fetches only the selected sound and model from this directory. A worker
prepares it off the audio thread and the page caches the last three choices.

The browser requests Modal Steinway B alongside the WASM module. Once the
keyboard is ready it fetches the remaining Modal, DWG and Spectral banks one at a time at low
priority. A selection starts its own request immediately or joins one in
progress. Before audio starts, the player also decodes the background banks.
During audio rendering it keeps newly downloaded banks compressed until
selected to avoid interrupting playback. Each decoded bank stays available
for the page session. Native instruments still embed their banks.

On any of the five acoustic pianos, including **Steinway B**, choose
**Resonator Hybrid** to load the refined strike and sustain fit on demand. The HYB1 file contains a four-byte magic, a little-endian uint32
strike length, then the gzip strike and sustain banks. See the [recording credits and licenses](../compact/README.md#recording-credits) for all five sources.

### Serve Locally

```bash
python3 -m http.server -d web 8080
```

Then open: http://localhost:8080

## Playing the piano

The demo starts with **Model** set to **Modal** and **Sound** set to
**Steinway B**. Choose Modal, DWG or Spectral for any of the five acoustic pianos.

The selector groups acoustic pianos, electric pianos and harpsichords.
**Rhodes Mark II** offers Modal and Resonator Hybrid with one strike per pitch and
velocity-dependent level. Select Resonator Hybrid to load the refined fit on demand.
It preserves the first 100 ms of the Hybrid strike and blends into the refitted
sustain over 28 ms where the fit was retained. Both banks use 52 measured pitches and 21
interpolated pitches (F4–C♯6). It adapts high-quality audio previews from Tim
Kahn’s [C_S Fender Rhodes Mark II](https://freesound.org/people/tim.kahn/packs/3957/)
([CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)). The compressed
bank includes the individual recording titles and source links.

**Yamaha CP80** and **Hohner Pianet T** support Modal, DWG and Spectral.
Both use fitted adaptations of Greg Sullivan’s E-Pianos credited below.
Pianet T has no sustain pedal. The five **Harpsichords** use Modal, DWG
Hybrid and Spectral fits of the [Versilian Community Sample Library](https://github.com/sgossner/VCSL)
([CC0](https://creativecommons.org/publicdomain/zero/1.0/)). They use a
fixed pluck level and release when the key is lifted. Entering the harpsichord
group selects **Resonator Hybrid · Combined**. Switching within the group preserves
a manual model choice. The lowest root in each bank combines the treble-optimized
strike with a separately fitted sustain, crossfading from 350 to 500 ms.
The keyboard still covers C3–B5 at its widest.

Choose **Sound → Wurlitzer EP203W** for Modal or Spectral. If DWG is
selected, the demo switches to Modal. Modal blends four velocity layers
with up to 144 modes each. Spectral uses the study’s three-anchor bank
with 24 partials. Both fits use Greg Sullivan’s
[E-Pianos](https://github.com/sfzinstruments/GregSullivan.E-Pianos),
SFZ by kinwie ([CC BY 3.0](https://creativecommons.org/licenses/by/3.0/)).

Choose **Sound → Rhodes Mark I** to play the Rhodes or press **Demo**
with that sound selected. All three Rhodes models are fitted from Jeff Learman’s [jRhodes3d](https://github.com/sfzinstruments/jlearman.jRhodes3d)
([CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)). Choose **Modal**, **DWG** or **Spectral** under Model.
Selecting an acoustic piano restores
the previous acoustic model.

[DWG](../scripts/struck-study/README.md#rhodes-dwg) uses three waveguides
per key and three measured excitation layers. In Modal, each strike interpolates three recorded dynamics with bark enabled and
renders up to 144 damped modes. The Modal voice supports 24 simultaneous
strikes, continuous sustain, voice gain, brightness and shared output effects.
The Demo button plays the usual web arrangement.

Spectral uses the standard Spectral controls and **Partial levels** panel.
For DWG and Modal, open **Rhodes settings** below the main controls.
DWG and Modal remember separate edits until reload and share voice gain
and brightness. Committing a
detailed edit releases notes and stops the demo while the voice rebuilds.

* Attack time, tine decay and release time scale the fitted durations.
  Start at 1×. Higher treble damping shortens the upper partials.
* Hard-strike bark adjusts the upper partials of the hardest velocity
  layer by up to ±12 dB. At 0 dB the original fitted bark remains.
* In Modal, Bark curve controls interpolation between strike layers.
  Zero uses linear magnitude interpolation. One keeps the fitted curve
  for rising upper partials. Modes limits playback to the first 24–144
  fitted modes in steps of 24.
* In DWG, hammer hardness, exponent, damping, velocity and contact time
  shape the strike pulse. The acoustic bridge controls stay hidden.

For acoustic pianos, switching models preserves the sound. Settings belong
to the model, so switching pianos keeps the current controls. Press A or touch a piano key to start.
The keyboard covers C4 through B5, MIDI 60–83. When the page has
1575 CSS pixels available inside its margins, it adds C3–B3 on the left
without resizing the keys. Use 3 for C3 when visible, Z for C4 and X for C5. The active octave shows the computer
keys. See [Display views](#display-views) to choose the range yourself. A W S E D F T G Y H U J play the twelve semitones. K also plays
the next C when visible. Hold several keys for chords. Right-click a
note to latch it, then click again to release it.

- Play lower on a key for a harder strike. The touch curve, exponent
  and silent zone affect pointer and touch velocity. Computer keys use
  the separate velocity in the settings view.
- Space toggles sustain. Pedal depth defaults to 100% for full sustain.
  Lower it for partial damping while engaged.
  Switching the damper off gives full sustain. Full sustain still follows
  each voice's natural decay.
- Master volume, reverb and the −1 dB output limiter are shared.
  Reverb starts off. Turn it on to adjust Amount (default 20%) and
  Room size (0–98%, default 72%) independently. Amount sets the level
  of the reverb while larger rooms give a longer decay.
  The limiter starts enabled because hard chords can exceed full scale.

### Display views

Three icons to the right of the display above the keys switch its content.
The demo opens on the spectrum.

- **Spectrum** shows the live output.
- **Model** shows a simplified signal flow of the selected model and sound.
  It follows the bridge and coupling selectors, partial and mode counts,
  reverb and limiter. Two boxes in one column run in parallel, and ⇄ marks
  an exchange in both directions. The text lives in `model-diagram.js`.
  Update it when the engine's signal path changes.
- **Settings** holds the visible keys (automatic, C4–B5 or C3–B5), the octave
  played by the computer keys, their velocity (default 96) and the key labels
  (computer keys, note names or off). Choosing C3–B5 in a narrow window makes
  the keys smaller or lets the keyboard scroll. The browser remembers these
  four settings in `localStorage`.

The spectrum shows the combined output of the selected
voice and effects. A Web Audio analyser reads the stereo mix downmixed
to mono using a 4096-point FFT. The gold trace shows the current level
from 100 Hz to 20 kHz on a logarithmic axis. Teal traces show recent frames
receding upward. Read the dB scale against the gold trace. Reduced motion
disables the trails. The graph sleeps after the
signal falls below −96 dB and wakes on the next strike.

## Dynamics

Open **Dynamics** and play a note to see its dry attack level across MIDI
velocities 1–127. The graph shows the target RMS over the first 200 ms
relative to 3000/32768 (about −20.8 dBFS). Tone edits, effects and master
gain can change the audible result. The preview sliders only move the
graph. The response applies to new strikes from all inputs, including Demo,
and stays selected when switching instruments.

| Response | Behaviour |
|---|---|
| Balanced (acoustic default) | Uses stereo energy, selective smoothing, 75% dynamic range and 60% key individuality. |
| Normalized | Gives every key 26%, 55% and 100% amplitude at MIDI velocities 32, 80 and 127. |
| Measured | Preserves acoustic key and layer differences. Rhodes retains each model’s original curve because raw sample levels fall with velocity. |
| Custom | Starts from Measured and enables the five controls below. |

**Balanced** uses 200 ms attack measurements from 813 recorded strikes
across [Steinway B](../dynamics/steinway-stereo.csv),
[Yamaha C5](../dynamics/salamander-stereo.csv),
[Yamaha C3](../dynamics/yamaha-c3-stereo.csv),
[Kawai Grand](../dynamics/kawai-grand-stereo.csv) and
[Meta Upright](../dynamics/meta-upright-stereo.csv).
The stereo measurements compare the power
of the mono mix with the average power of the two channels. The difference
corrects for cancellation. Missing pitches use the same interpolation
as the measured anchors. Meta retains its existing shared and local
calibration as the starting point. At each layer the generator takes the median
level within six semitones of the key. It keeps offsets common to the
three layers and limits each layer’s deviation from their median offset
to ±3 dB. The result is blended with the keyboard mean at 60% individuality.
Playback applies 75% dynamic range to that curve. Custom at 75/60 skips
the stereo correction and smoothing. The Rhodes source bank is mono. Switching to
Rhodes while Balanced is selected uses Measured until you return to an
acoustic piano or choose a different response.

**Dynamic range** scales the dB difference from the hardest strike on each
key. **Key individuality** blends the keyboard mean in dB with the per-key
anchors. **Velocity sensitivity** and **Timbre sensitivity** independently
raise input velocity divided by 127 to the selected power. Higher exponents
give a softer response at intermediate velocities. **Keyboard balance**
tilts the level around middle C in dB per octave.

The [calibration data](../dynamics/attacks.csv) describe library recordings.
The three velocity assignments are approximate. Sparse keys use linear
interpolation in dB between recorded pitches. Velocity interpolation uses
a monotone cubic curve in dB and linear amplitude below velocity 32.
Each instrument’s strongest measured attack sets its reference, so changing
response can change overall loudness. See the [generator](../dynamics/generate.go)
for layer choices and source gain assumptions.

## MIDI demo

Press **Demo** to play *Dorian Strut*, a 37-second original funk groove
in E minor at about 109 BPM, using the selected voice. The
[MIDI file](groove.mid) has syncopated E minor 9 and A13 chord stabs, a
two-bar hook, a pedaled pop bridge over a C–D–D♯–E climb and a reprise that
ends on a held E minor 9 chord. Chord roots stay within C4–B4, so the
two-octave keyboard plays the full arrangement on its own.
When C3–B3 is visible, a synchronized [bass part](groove-bass.mid)
adds a funk bass line with ghost notes and chromatic pickups.
Resizing keeps the current tempo and position. Narrowing releases held
bass keys, and widening brings the bass back on its next strike.
Both files are generated by [`scripts/web-demo/groove.mjs`](../scripts/web-demo/groove.mjs);
run `node scripts/web-demo/groove.mjs` after editing the score.
The earlier Rachmaninoff [Prelude](prelude.mid) excerpt stays in this
folder for PianoLab and the listening studies.
No third-party MIDI performance or backing audio is used.

Teal keys show held notes. The sustain pedal
below them follows both manual sustain and MIDI controller 64. MIDI pedal
presses use full depth and leave the manual depth setting intact. You can
play along. **Stop** releases only demo inputs. Playback stops when you change
either selector or leave the window. Run `node web/demo.test.mjs` to check the score
and transport, and `node web/model-diagram.test.mjs` to check the model view. The reader supports the two bundled single-track files only.

## Models and sounds

### Spectral

The editor calls this model Spectral. Saved settings and bank filenames still use `compact`.

Spectral synthesizes all five acoustic pianos and Rhodes from multi-note fits. **Yamaha C3**,
**Kawai Grand** and **Meta Upright** use the C3–B5 rows of the
[full-range Spectral fits](../compact/README.md), with only the required
recorded pitches included in the web build. The earlier
[single-C4 fit](../docs/overnight-fit.md) is no longer a menu option.

**Rhodes Mark I** uses a [Spectral bank](../internal/compact/rhodes.bin.gz)
fitted from the same jRhodes3d mono strikes as the other Rhodes models.
The recorded roots are MIDI 50, 55, 59, 62, 65, 71, 76 and 81. Each has
three six-second fits with 12 oscillators, 1024 complex envelope points
and 32 diffuse bands. After the Steinway refinement below, the fitter
estimates diffuse power accounting for the fitted harmonics. The
[Spectral Rhodes study](../scripts/struck-study/compact-rhodes.md)
describes the selected joint32_half fit. The 118 KiB binary bank stores
scaled half-precision envelopes and 8-bit logarithmic noise levels.
The engine expands them once on first selection. The recordings use
the prepared Rhodes onsets and no high-pass filter. The 36 keys follow
the Modal pitch zones. Each key has separate gain, polarity and correlation
calibration over the first 200 ms. The hard layer captures the recorded
bark through its harmonic envelopes. Spectral has no separate bark curve.

**Steinway B** uses three individually fitted strikes per key, from the
[University of Iowa Steinway Model B](https://theremin.music.uiowa.edu/MISpiano.html)
recordings by Lawrence Fritts, [MIS](https://theremin.music.uiowa.edu/mis.html).
Set **Computer-key velocity** in the settings view to 32, 80 or 127 to hear the soft, medium or strong
fit alone. Intermediate velocities blend two strikes. Each strike has 12
oscillators, 1024 complex control points and 32, 64 or 128 diffuse bands streamed
in overlapping frames. The original recordings are not bundled.

The [bank](../internal/compact/steinway.bin.gz) contains the 36 rows
from MIDI 48 through 83 in pp, mf, ff order. The fitting input was
high-pass filtered twice at 155 Hz (78 Hz for C3–B3) to remove rumble, downmixed to mono
at 48 kHz, trimmed to six seconds beginning 8 ms before onset, then
peak-normalized. Onset was the first three consecutive 2 ms frames
above 23% of maximum frame RMS in the first two seconds. Each initial fit used
`pianolab fit compact -note N -modes 12 -hop 128 -bands 128 -points 1024 -tail-weight .55 -onset-low .05 -noise .85`.
The signed Scale matches the first 200 ms to RMS 3000/32768 and aligns
each layer's polarity with its softer neighbor. Correlation is their
normalized dot product after alignment. This keeps the crossfade level
consistent. The three relative levels are 26%, 55% and 100% as auditioned.
For all six Spectral voices, seed changes take effect on the next strike.

**Yamaha C5** uses a [separate bank](../internal/compact/salamander.bin.gz)
fitted from Alexander Holm’s [Salamander Grand Piano](https://sfzinstruments.github.io/pianos/salamander/)
([CC BY 3.0](https://creativecommons.org/licenses/by/3.0/),
[source revision](https://github.com/sfzinstruments/SalamanderGrandPiano/tree/3382bf9496bba2486f5ab0de55a264d1dfc38404)).
Select it under **Sound** and press **Demo**. Switch to **Steinway B**
and press **Demo** again to compare the same MIDI performance.

The 39 fits cover C3 through C6 in minor thirds at v4, v10 and v15.
The preparation and fitting follow the Steinway procedure above with
no high-pass filter, a four-second window for C6 and `-noise .78`.
Intervening keys shift the nearest fit’s
oscillators by one semitone while preserving the original timing and
noise bands. B5 uses C6. The bank stores each fit once and a separate
scale and correlation for every playable key and layer. The same 200 ms
RMS targets and velocity curve apply to both pianos.

The [acoustic Spectral study](../scripts/compact/README.md) compares residual
band counts and explains the shared binary format used for all six sounds.

**Original refinement and listening comparison**. Steinway B and Yamaha C5 started from version B from
the level-matched three-octave Prelude comparison. After the initial fit,
three least-squares sweeps adjusted the complex harmonic amplitudes against
the waveform residual. Separable CMA-ES then ran for 150 generations per
strike to adjust diffuse gains across three frequency ranges and three
times. These offline changes keep the same 12 oscillators and 1024 control
points per strike. The earlier banks are available at commit `97e4791`.

| Piano | Fit | Mean distance | Spectral RMSE (dB) | Rise error (ms) | Demo render (s) |
| --- | --- | ---: | ---: | ---: | ---: |
| Steinway B | A · Original | 0.10740 | 8.86 | 6.08 | 3.81 |
| Steinway B | B · Refined | 0.10038 | 8.63 | 1.27 | 3.74 |
| Steinway B | C · Higher detail | 0.09613 | 8.40 | 0.99 | 7.95 |
| Yamaha C5 | A · Original | 0.12483 | 8.94 | 4.27 | 3.73 |
| Yamaha C5 | B · Refined | 0.11900 | 8.77 | 1.49 | 3.76 |
| Yamaha C5 | C · Higher detail | 0.11242 | 8.55 | 1.38 | 7.83 |

The averages cover 108 Steinway and 39 Yamaha training recordings.
B reduced distance on 143 of 147 strikes. Times are single native renders
of the 38-second Prelude demo including release. Browser performance may differ.

Keep C as a reference for future optimization. It uses up to 48 harmonics
and 4096 control points with the same refinement. It improved distance on
every strike, but the small audible difference in the listening comparison
did not justify roughly twice the render time. Only B ships in the demo.

Tuning, partial count, brightness, diffuse gain and low attack noise are
live controls. Open **Partial levels** to edit each harmonic. Noise seed
1 reproduces the fitted noise. Decay scales time after the first 80 ms.
Release sets the time to −60 dB after key-up at zero sustain.

### DWG and Modal

Both physical models use the [Steinway B study](../scripts/steinway-physical/README.md)
settings with separate banks for Iowa Steinway B, Salamander Yamaha C5,
Headroom Piano (Yamaha C3), Kawai Grand and Meta Upright. Each offers 36 keys, C3–B5, with three strike
layers per key. Yamaha C3, Kawai and Meta use the middle keys from the
[88-key fits](../scripts/steinway-physical/full-range/README.md).
The Yamaha C3 DWG uses the [approved joint fit](../scripts/steinway-physical/decay-study/results/README.md)
for C4–B5. C3–B3 retains its earlier calibration.
For Yamaha, the physical solvers fit each intervening key to a recording
resampled by one semitone. That shifts the timing and noise spectrum too.
Both integrate hammer contact and advance
the vibrating strings in real time. There is no sample or demo audio
playback. The embedded banks in internal/physicalfit contain the selected
waveguide loop and spatial force parameters and aligned modal coefficients.

To reproduce the former Original setting, use Measured for Meta Upright
Modal and DWG or for Rhodes Modal. Use Normalized for the other models.
The native DWG bass extension covers A0–B2, below the browser range.

DWG models three dispersive strings per note. Modal uses 144 measured
damped modes per key. The Modes slider selects the first 24–144 modes
in steps of 24. Reducing the count can help on slower computers. This
truncates the same fit, so the reduced settings differ from the separately
optimized lower mode counts in the study.

For [sympathetic resonance](../docs/chords.md#sympathetic-resonance-after-key-release),
latch C3 with a right-click, wait for it to fade and briefly play C4.
C3's second partial should ring until it decays or you release C3.
Use Resonance gain to adjust this response. The Coupling selector
controls the separate interval network.

DWG and Modal already capture the instrument body in their fits. Their
separate stereo room impulse response stays muted in the demo. Spectral
has no room convolution stage. Use Reverb in Output for all three models.

The main controls work during playback. **Voice gain** (0.01–5×) adjusts
the instrument level before reverb. **Hammer hardness** (60–180%) scales
felt stiffness on the next strike and leaves ringing notes alone.
**Brightness** (−12 to +12 dB) adjusts a 2 kHz high shelf, including on
notes already ringing. The defaults of 1×, 100% and 0 dB preserve the fit.

DWG and Modal remember these settings separately across sound changes
until reload. Editing **String and hammer settings** releases the keys
and rebuilds the voice.

The pianoweb build uses web/modal.wasm to process four modes at once in
the Go module's memory. Browsers without SIMD use the scalar path, which
may be too slow for sustained chords. The small helper is checked in.
To rebuild it, use Clang with a wasm32 target and wasm-ld on PATH, then
run `bash scripts/web-modal/build.sh` and
`node scripts/web-modal/modal.test.mjs` from the repository root.
The helper has no private data or stack and depends on the array order in
piano/modal_group.go.

## Note and pedal verification

The host test checks the export names. The second command uses Node and
the Go WASM runner to call the JS globals for all fifteen model and sound combinations, including
silent key presses, fractional sustain, boolean endpoints and pedal release.

```bash
go test ./cmd/piano-wasm ./internal/compact ./internal/webvoice ./internal/lab/fit/compact
env -i HOME="$HOME" PATH="$PATH" GOOS=js GOARCH=wasm go test \
  -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run TestWeb -v ./cmd/piano-wasm
```

In a fresh browser tab, click Sustain before playing. Check that the depth
starts at 100%. Play and release A. Its highlight must clear
immediately while the sound continues. Press Space again to damp the note.
Repeat with the other voices. Right-clicking a key should latch its
highlight until the next click releases it.

## Architecture

- `index.html` - Main page
- `styles.css` - Keyboard styling
- `main.js` - Main thread: WASM loader, UI, and audio rendering
- `spectrum.js` - Live output spectrum
- `model-diagram.js` - Signal flow shown in the model view
- `demo.js` - MIDI demo reader and transport
- `wasm_exec.js` - Go WASM runtime (from Go SDK)
- `dist/piano.wasm` - Compiled Go synthesizer
- `dist/assets/ir/` - Impulse response files

For DWG and Modal, `wasmSetPhysicalParameter(name, value)` accepts
`voice_gain` (linear multiplier), `hammer_stiffness_scale` (1 for 100%)
and `brightness` (dB). The client restores these after selecting a voice.
After synthesis and any voice processing, the shared output chain applies
optional algo-dsp reverb, master gain and then the optional algo-dsp limiter.
The WASM API still supports loading and mixing a separate room impulse
response for DWG and Modal through `wasmLoadIR` and `wasmSetIRMix`.

## Browser Requirements

- Chrome 66+
- Firefox 61+
- Safari 14.1+
- Edge 79+

## Live Demo

https://cwbudde.github.io/algo-piano/

### Experimental bridge comparison

Select DWG or Modal. Bridge defaults to Parallel. Choose Physical to
connect the vibrating strings through the shared passive soundboard,
or Uncoupled to isolate them. Switching releases notes and retains
the selected instrument and controls. Interval coupling, unison
crossfeed, legacy bridge coupling and resonance gain apply only in
Parallel. For measured results and listening files see the
[bridge study](../scripts/bridge-study/).
