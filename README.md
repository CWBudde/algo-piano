# algo-piano

A Go piano synthesizer with three models (Compact, Modal and digital waveguide)
and five fitted pianos. Each model synthesizes notes from fitted parameters.

[Compare the models](docs/README.md) · [What we learned from chords](docs/chords.md)

## PianoLab

Build the [offline instrument CLI](cmd/pianolab/README.md) with `just pianolab`.
Run `out/pianolab --help` for dataset preparation, Modal, Compact and DWG fitting,
listening comparisons, MIDI rendering and diagnostics. For a quick listen,
use `just prelude rhodes`.

## Quick Start

**Try the live web demo:** https://cwbudde.github.io/algo-piano/

Or render offline WAV files:

```bash
# Render a test tone (A4 = 440 Hz) with default 96 kHz IR asset
go run ./cmd/pianolab render preset --note 69 --duration 2.0 --output output.wav

# Try a different runtime sample-rate (IR is resampled automatically)
go run ./cmd/pianolab render preset --note 69 --sample-rate 44100 --output a4_44k.wav

# Render with preset JSON (default: assets/presets/default.json)
go run ./cmd/pianolab render preset --preset assets/presets/default.json --note 60 --output middle-c.wav

# Explicit low-CPU profile (eight modal partials). The v1 default is high-accuracy DWG.
go run ./cmd/pianolab render preset --profile low-cpu --note 60 --output modal.wav

# Override IR from CLI (takes precedence over preset)
go run ./cmd/pianolab render preset --preset assets/presets/default.json --ir assets/ir/default_96k.wav --output middle-c-ir.wav

# Render one octave (12 WAV files) with auto-stop at -90 dBFS decay
just render-octave root=60 out_dir=out/octave

# Measure objective distance to a recorded C4 reference
just distance-c4 reference=reference/c4.wav

# Attribute body coloration separately from absolute-level compensation
just audit-body-ir reference=reference/c4.wav

# Generate a structural body transfer with pinned algo-pde v0.3.0
just generate-body-transfer model=path/to/soundboard.json output=out/body-modal-transfer.json

# Synthesize a new stereo IR (modal+diffuse synthetic body IR)
just ir-synth output=assets/ir/synth_96k.wav sample_rate=96000 duration=2.0 modes=128 seed=1

# Fit C4 with pianolab fit preset (writes fitted preset + report)
just fit-c4 reference=reference/c4.wav preset=assets/presets/default.json output_preset=assets/presets/fitted-c4.json time_budget=120

# Or run the full 5-stage pipeline (see docs/optimization-workflow.md)
just fit-c4-stages time_budget=600
```

Or build the web demo locally:

```bash
./scripts/build-wasm.sh
python3 -m http.server -d web 8080
# Open http://localhost:8080
```

See [web/README.md](web/README.md) for web demo details.

### Project Structure

```
algo-piano/
├── cmd/                 # Renderers, fitting tools and WebAssembly entry point
├── piano/               # Physical engine and public API
├── compact/             # Compact synthesis and native banks
├── internal/physicalfit/ # Fitted physical bank loader
├── preset/              # Preset schema and JSON loader
├── assets/              # Impulse responses and presets
├── scripts/             # Fitting studies and build scripts
├── web/                 # Browser demo
└── docs/                # Model guide and experiment reports
```

### Preset controls

Use `ir_set` to select a named entry in `ir_sets`. Each entry supplies
`body_ir_wav_path` and `room_ir_wav_path` relative to the preset. The selected
pair takes precedence over individual paths. Within `per_note`, optional
`detune_cents` and `string_gains` arrays follow string order. MIDI notes below
40 use one string, 40–69 use two and higher notes use three. Gains must be
nonnegative and sum to one. The global detune scale still applies.

`key_off_noise_level` and `pedal_noise_level` enable mechanical sounds at
positive linear levels. Set `"limiter": {"enabled": true, "ceiling": 0.95}`
for a final per-channel hard clip. All three default off.

## Implementation Plan

See [PLAN.md](PLAN.md) for the open work and the order to do it in.

## Dependencies

- [github.com/cwbudde/algo-approx](https://github.com/cwbudde/algo-approx) - Fast math approximations
- [github.com/cwbudde/algo-dsp](https://github.com/cwbudde/algo-dsp) - Overlap-add convolution and resampling
- [github.com/cwbudde/wav](https://github.com/cwbudde/wav) - WAV encode/decode for IR assets

## Design Goals

From [goal.md](goal.md):

- Digital waveguide strings with nonlinear hammer model
- Commuted synthesis (IR convolution for soundboard/body)
- Pure Go implementation
- Realtime capable with good polyphony
- WebAssembly target for browser demo

## References

- [goal.md](goal.md) - High-level design and algorithm choices
- [research.md](research.md) - Literature review and implementation notes
- [PLAN.md](PLAN.md) - Open work
- [ARCHITECTURE.md](ARCHITECTURE.md) - Engine design, stability limits and tooling
- [BENCHMARKS.md](BENCHMARKS.md) - CPU and memory measurements
- [docs/optimization-workflow.md](docs/optimization-workflow.md) - Fitting pipeline, metrics and the C4 gate
