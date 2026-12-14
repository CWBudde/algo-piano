# Algo Piano Web Demo

Browser-based piano demo using WebAssembly and a main-thread audio callback.

## Local Development

### Build WASM

```bash
./scripts/build-wasm.sh
```

Or manually:

```bash
mkdir -p web/dist/assets/ir
GOOS=js GOARCH=wasm go build -o web/dist/piano.wasm ./cmd/piano-wasm
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" web/
cp -r assets/ir/* web/dist/assets/ir/ 2>/dev/null || true
```

### Serve Locally

```bash
python3 -m http.server -d web 8080
```

Then open: http://localhost:8080

## Playing the piano

**Compact** is selected on load. Press A or touch a piano key to start.
The keyboard covers C4 through B5, MIDI 60–83. Use Z for the lower
octave and X for the upper octave. The active octave shows the computer
keys. A W S E D F T G Y H U J play the twelve semitones. K also plays
C5 from the lower octave. Hold several keys for chords. Right-click a
note to latch it, then click again to release it.

- Play lower on a key for a harder strike. The touch curve, exponent
  and silent zone affect pointer and touch velocity. Computer keys use
  the separate keyboard velocity control.
- Space toggles sustain. Pedal depth sets the amount while engaged.
  Switching the damper off gives full sustain. Full sustain still follows
  each voice's natural decay.
- Master volume, reverb and the −1 dB output limiter are shared.
  The limiter starts enabled because hard chords can exceed full scale.

The spectrum above the keys shows the combined output of the selected
voice and effects. A Web Audio analyser reads the stereo mix downmixed
to mono using a 4096-point FFT. The gold trace shows the current level
from 100 Hz to 20 kHz on a logarithmic axis. Teal traces show recent frames
receding upward. Read the dB scale against the gold trace. Reduced motion
disables the trails. The graph sleeps after the
signal falls below −96 dB and wakes on the next strike.

## Voices and settings

**Compact** uses the [fitted C4 voice](../internal/compact/c4.json)
from the [listening study](../docs/overnight-fit.md). It synthesizes 12
oscillators from 512 complex control points and a seeded diffuse layer.
No recorded WAV is played. Higher notes transpose the oscillators and
keep the same timing and diffuse bands. Velocity scales the strike level.
Each pitch can ring independently. Playing it again restarts the strike.

Tuning, partial count, brightness, diffuse gain and low attack noise are
live controls. Open **Partial levels** to edit each harmonic. Noise seed
1 reproduces the fitted noise. Changing the seed rebuilds the noise buffer
when the edit ends. Decay scales time after the first 80 ms. Release sets
the time to −60 dB after key-up at zero sustain. At the original decay
setting the voice ends after about 6.08 seconds, including the recorded
decay following the original 3.5-second hold. The last 10 ms fade to zero.
Use the default controls and hold A to compare the tone with the listening
WAV. The WAV was peak-normalized separately.

**DWG** uses [fitted-c4-mayfly](../assets/presets/fitted-c4-mayfly.json).
**Modal** uses the 18-partial [register fit](../assets/presets/modal-prior.json).
Both presets and their required impulse responses are embedded in WASM.
The web player restricts the active string bank to the two displayed
octaves. Each physical voice retains its own coupling, body and room mix
and synthesis settings while the page is open. Changing a synthesis
parameter rebuilds that voice and releases the current notes. Reloading
restores the defaults. The separate offline radiation experiments are
not part of either preset.

## Note and pedal verification

The host test checks the export names. The second command uses Node and
the Go WASM runner to call the JS globals for all three voices, including
silent key presses, fractional sustain, boolean endpoints and pedal release.

```bash
go test ./cmd/piano-wasm ./internal/compact ./internal/webvoice ./cmd/piano-study
env -i HOME="$HOME" PATH="$PATH" GOOS=js GOARCH=wasm go test \
  -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run TestWeb -v ./cmd/piano-wasm
```

In the browser, press A to start audio and release it. Set Pedal Depth to
100%, press Space, then play and release A again. Its highlight must clear
immediately while the sound continues. Press Space again to damp the note.
Repeat with the other voices. Right-clicking a key should latch its
highlight until the next click releases it.

## Architecture

- `index.html` - Main page
- `styles.css` - Keyboard styling
- `main.js` - Main thread: WASM loader, UI, and audio rendering
- `wasm_exec.js` - Go WASM runtime (from Go SDK)
- `dist/piano.wasm` - Compiled Go synthesizer
- `dist/assets/ir/` - Impulse response files

The shared output chain follows synthesis and any body and room convolution.
algo-dsp reverb (optional), master gain, then the algo-dsp limiter (optional).

## Browser Requirements

- Chrome 66+
- Firefox 61+
- Safari 14.1+
- Edge 79+

## Live Demo

https://cwbudde.github.io/algo-piano/
