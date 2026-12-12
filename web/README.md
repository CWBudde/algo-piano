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
cp "$(go env GOROOT)/misc/wasm/wasm_exec.js" web/
cp -r assets/ir/* web/dist/assets/ir/ 2>/dev/null || true
```

### Serve Locally

```bash
python3 -m http.server -d web 8080
```

Then open: http://localhost:8080

## Usage

- **Mouse:** Click piano keys to play notes
- **Keyboard:** Use ASDF row for white keys, QWERTY row for black keys
- **Sustain Pedal:** Click button or press Spacebar
- **Pedal Depth:** Select how far sustain lifts the dampers. At 0% the
  strings damp normally, at 100% released notes keep ringing. Turning
  Damper off lifts all dampers regardless of the pedal setting.
- **Output:** Adjust master volume and optionally enable the algo-dsp peak limiter
- **Reverb:** Enable the algo-dsp room effect and set its wet amount

## Note and pedal verification

The host test checks the export names. The second command uses Node and
the Go WASM runner to call the JS globals for both string models, including
silent key presses, fractional sustain, boolean endpoints and pedal release.

```bash
go test ./cmd/piano-wasm
env -i HOME="$HOME" PATH="$PATH" GOOS=js GOARCH=wasm go test \
  -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run TestWebNoteAndPedal -v ./cmd/piano-wasm
```

In the browser, press A to start audio and release it. Set Pedal Depth to
100%, press Space, then play and release A again. Its highlight must clear
immediately while the sound continues. Press Space again to damp the note.
Repeat with the other string model. Right-clicking a key should latch its
highlight until the next click releases it.

## Architecture

- `index.html` - Main page
- `styles.css` - Keyboard styling
- `main.js` - Main thread: WASM loader, UI, and audio rendering
- `wasm_exec.js` - Go WASM runtime (from Go SDK)
- `dist/piano.wasm` - Compiled Go synthesizer
- `dist/assets/ir/` - Impulse response files

The output chain runs after the piano engine's body/room convolution:
algo-dsp reverb (optional), master gain, then the algo-dsp limiter (optional).

## Browser Requirements

- Chrome 66+
- Firefox 61+
- Safari 14.1+
- Edge 79+

## Live Demo

https://cwbudde.github.io/algo-piano/
