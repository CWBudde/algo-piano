# Architecture

This document describes the current `algo-piano` architecture as implemented in this repository, including both string-core modes:

- `dwg` (digital waveguide)
- `modal` (modal resonator bank)

## 1. System Overview

`algo-piano` is a physically informed piano synthesizer with a hybrid architecture:

1. Event/control layer (note on/off, pedal state, model selection)
2. Excitation layer (nonlinear hammer model + optional attack noise)
3. String-bank layer (`dwg` or `modal`, selectable at runtime), with the
   sympathetic resonance loop closed **inside** its per-sample render loop
4. Linear body/room rendering layer (partitioned convolution IRs)
5. Stereo output mix layer

Core render path per audio block:

```text
MIDI/UI Events
  -> HammerExciter + RingingState(StringBank[dwg|modal])
       per sample: hammer force -> optional ResonanceEngine injection of the
       PREVIOUS sample's bridge mix into undamped notes -> advance strings
  -> mono bridge/string mix
  -> BodyConvolver (mono->mono)
  -> Room/SoundboardConvolver (mono->stereo)
  -> output mix/gain
```

## 2. Main Runtime Components

### 2.1 `piano.Piano` (top-level engine)

Main struct owns:

- `keyStateTracker` (key-down + last velocity per MIDI note)
- `HammerExciter`
- `RingingState` (contains `StringBank`)
- `BodyConvolver` (mono IR)
- `SoundboardConvolver` (stereo IR)
- optional `ResonanceEngine`
- pedal states (`sustainAmount` in `[0,1]`, `softPedal`)

Important behavior:

- `maxPolyphony` in `NewPiano` is currently retained for API compatibility but ignored internally.
- `SetStringModel("dwg"|"modal")` rebuilds key/runtime state and preserves:
  - held keys
  - last velocities
  - sustain/soft pedal state
- Model switch does **not** preserve existing string internal energy; it reinitializes the ringing engine.

Sustain pedal semantics:

- `SetSustainPedalAmount(a)` takes a continuous pedal depth in `[0,1]` and is the
  primitive; `SetSustainPedal(down)` is the `1.0` / `0.0` case of it.
- The depth is applied instrument-wide to **every** group in the persistent
  bank, including notes that have never been struck, so sympathetic resonance
  and coupling see the same damper state as the struck notes.
- Per group, damper contact is `0` while the key is held and `1 - amount`
  otherwise. There is no timer anywhere in the release path: `NoteOff` only
  clears the key, and the string keeps ringing exactly as long as its current
  damping allows.
- A group counts as undamped (and is therefore a valid resonance/coupling
  target) whenever the key is down or the pedal depth is greater than zero, so a
  half-pedal still rings sympathetically.

### 2.2 `RingingState` and `StringBank`

`RingingState` is a thin wrapper around `StringBank`.

`StringBank` contains one persistent group per MIDI note in the configured inclusive range (`min_note..max_note`, default `21..108`) and can host:

- `RingingStringGroup` for `dwg`
- `ModalStringGroup` for `modal`

Each group implements a shared interface with:

- key/sustain damping control (continuous damper amount, not a boolean)
- hammer force injection
- coupling force injection
- per-sample processing
- block-end activity gating

Active-note optimization:

- Bank tracks `activeNotes` and only processes active groups.
- Inactive notes stay allocated but are skipped.

## 3. String-Core Modes

## 3.1 DWG Mode (`string_model = "dwg"`)

Implementation type: `StringWaveguide`.

Per string state:

- fractional delay line (pitch via `delayLength = fs/f0`)
- loop reflection gain (`baseReflection`)
- damper reflection override (`damperReflection`), blended in by `damperAmount`
- one-pole loop lowpass (`lowpassCoeff`, `loopState`)
- simple dispersion allpass chain (`dispersionCoeff`, 2-stage state)
- DC blocker inside the loop (`dcBlockPole`, 2 Hz corner)

Per-sample update:

1. Read delayed sample with linear interpolation.
2. Apply dispersion allpass stages.
3. Apply loop-loss one-pole lowpass.
4. Multiply by reflection gain (damper-aware).
5. Remove DC.
6. Write back to delay line.
7. Output delayed sample.

Three properties of this loop are easy to break:

- **The loop has to block DC.** The one-pole has unity DC gain, so without `processDCBlock` the
  loop is a leaky integrator: per-sample unison coupling outruns the per-round-trip loss and the
  offset diverges in the top octaves. The blocker's phase lead would sharpen every string by a flat
  0.31 Hz (19.6 cents at A0), so `dcBlockPhaseDelay` lengthens the delay line by the same amount.
- **Injected force must land where a tap can still read it.** The buffer is `delayHeadroom` (4)
  slots longer than the loop delay, and anything written closer than that to the write pointer is
  partly or wholly overwritten before it is read. `injectionOffset` maps `[0,1]` onto the readable
  window only. The delay lines of MIDI 106-108 are 15 to 16 slots long, so an unmapped strike
  position silences them completely.
- **The top five notes are up to 3.5 cents off.** Their loop is only 11 to 14 samples long and a
  two-tap linear interpolator's phase error is a fixed fraction of a sample. Everything below
  MIDI 104 is within 0.64 cents. Better needs a higher-order fractional delay.

Per-note behavior:

- Notes use unison allocation by register:
  - `< 40`: 1 string
  - `40..69`: 2 strings
  - `>= 70`: 3 strings
- Detune/gain defaults are applied per unison string.
- Each note group can apply per-note overrides (`loss`, `inharmonicity`, `strike_position`).
- The strings of a group are coupled to each other through the bridge once per sample. The
  force on string `i` is `unison_crossfeed * g_i * (mix - y_i)`: proportional to the
  **difference** between the common bridge motion and that string's own contribution to it,
  and written via `StringWaveguide.InjectForceNext`, into the slot the interpolating taps
  read on the next `Process` call. Both details are load-bearing. The subtraction makes the
  term dissipative — the energy it adds per sample is `c*(mix^2 - sum(g_i*y_i^2)) <= 0` by
  Jensen's inequality — and that argument is instantaneous, so it survives at the partials
  only if the force acts immediately: delayed by a fraction `p` of a round trip it lags
  `2*pi*n*p` at partial `n` and turns anti-damping once that passes a half cycle. A strike
  position cannot express "next sample" — `injectionOffset` maps `[0,1]` affinely onto the
  round trip, so even its smallest input is ~1% of it (1 sample at MIDI 60, 17 at MIDI 21),
  which is why this has its own entry point. `NewStringBank` clamps the strength to
  `maxUnisonCrossfeed`. This is what produces unison **beating**.
- A second, orthogonal term damps the group's **common** motion: the force on string `i` is
  `-bridge_coupling * g_i * mix`, injected through the same entry point. The two are not
  re-voicings of each other. Written as matrices on `y`, the crossfeed is
  `c*(g g^T - diag(g))`, which **annihilates the in-phase vector** — when the strings move
  together `mix == y_i` and it is identically zero at any `c`, so it damps relative motion
  only. The bridge term is `-b * g g^T`, which damps the in-phase motion alone. That
  ordering is the double decay: the hammer drives the strings in phase, so the note opens in
  the mode the bridge drains fastest (the **prompt**), and detune then rotates the energy
  into out-of-phase motion that cancels at the bridge and rings on (the **aftersound**).
  The `g_i` weight is load-bearing — without it the energy pairing `sum(y_i*F_i)` becomes
  sign-indefinite for unequal gains and the term can add energy. `NewStringBank` clamps to
  `maxBridgeCoupling`. See `piano/bridge_coupling.go` for the derivation and the measured
  stability sweep.

## 3.2 Modal Mode (`string_model = "modal"`)

Implementation type: `ModalStringGroup`.

Each unison string contains multiple damped modes (`modalMode`), each with:

- oscillator rotation terms (`cosW`, `sinW`)
- gain by order (`1 / order^ModalGainExponent`)
- undamped and damped decay coefficients
- complex state (`re`, `im`)

Per-sample update for each mode:

```text
nx = decay * (re*cosW - im*sinW)
ny = decay * (re*sinW + im*cosW)
re, im = nx, ny
sample += nx * modeGain
```

Mode generation:

- Partial frequency from base `f0`, order, and inharmonicity.
- Truncated at Nyquist safety margin (`< 0.95 * Nyquist`).
- Fallback mode is created if no partial survives.

Key knobs:

- `modal_partials`
- `modal_gain_exponent`
- `modal_excitation`
- `modal_undamped_loss`
- `modal_damped_loss`

Unison coupling:

- The strings of a modal group carry both terms the waveguide core does, scaled by
  `modalCrossfeedScale` (0.08): `unison_crossfeed * 0.08 * g_i * (sample - stringOut[si])`
  for the relative motion, and `-bridge_coupling * 0.08 * g_i * sample` for the common
  motion. The modal core needs no equivalent of `StringWaveguide.InjectForceNext` — the very
  next rotate-decay step reads the state the force is written into, which is already the
  shortest path a modal bank has.
- The force is **distributed over each string's modes in proportion to `g.gain`**, the same
  shape the string is read through (`y_si = sum(gain[i]*re[i])`). That collocation is what
  lets the bridge term claim the same strict energy bound in this core that the waveguide
  core gets: the change in `sum(re²+im²)` is `2·alpha·y_si`, summing to `-2·b·sample² ≤ 0`.
- The crossfeed's own bound is weaker and stays weaker: it is fenced at 1.02x by measurement
  (`modal_unison_coupling_test.go`) rather than by construction. That tolerance was long
  attributed to the force landing on mode 0; distributing it left the measured range
  unchanged (0.99951–1.00729), so the residual belongs to the difference form on modal state,
  where Jensen's inequality does not close, and not to the injection site.
- Before 2026-08-23 the force was `sample * c * 0.08` added into every string with no
  subtraction, which added 9–14% of a note's energy at the default crossfeed and diverged at
  `maxUnisonCrossfeed`.
- **Double decay is not observable in this core**, and the envelope tests are DWG-only. Its
  notes fall 40 dB in 0.099–0.124 s against unison beat periods of 0.88–1.84 s — 9–15 decays
  per beat cycle — so the detune never gets time to rotate energy into the out-of-phase mode
  the aftersound lives in. `TestModalDecayOutrunsItsUnisonBeat` fails if that stops holding.

Damper semantics:

- Key up + no sustain -> use damped decay
- Key down or sustain fully down -> use undamped decay
- Partial pedal -> per-mode lerp between the damped and undamped decay tables
  (the `0` and `1` cases stay exact table copies, so full-pedal output is
  bit-identical to the boolean behavior)

## 4. Shared Subsystems (Both Modes)

### 4.1 Hammer / excitation

`HammerExciter` manages short-lived note strike events:

- nonlinear felt hammer contact (`Hammer.Step`)
- per-note strike position
- soft pedal influence:
  - strike position offset
  - reduced hammer hardness
- optional attack-noise burst:
  - short decaying noise injection
  - optional spectral color tilt

Injected force enters the currently active string model through common injection methods.

### 4.2 Coupling (inter-note energy transfer)

`StringBank` supports sparse coupling modes:

- `off`
- `static`: fixed octave/fifth edges
- `physical`: graph from partial alignment + detune penalty + keyboard distance penalty

Coupling is applied blockwise:

- source drive computed from block-level note output stats
- edges inject bounded force into target notes
- scaled by active polyphony to avoid overload

### 4.3 Sympathetic resonance

`ResonanceEngine` processes the bridge mono signal, one sample at a time:

- DC removal + lowpass band-limiting
- optional per-note resonance filter before injection
- scaled injection into undamped note targets

Targets are the currently selected string groups (DWG or modal), so resonance works with both modes.

**The loop is closed inside `StringBank`, not around it.** `Piano` owns the
engine and attaches it to the ringing state (`attachResonance`, re-run after
every rebuild, including `SetStringModel`); `StringBank.processWithBridge` then
calls `injectSample` once per sample from within its render loop, driven by the
previous sample's own bank output. The loop delay is therefore one SAMPLE.

Until 2026-08-22 it was closed once per block in `Piano.Process`: a finished
block was handed to `InjectFromBridge`, which deposited every sample of it into
string state that never advanced in between. That summed the block coherently —
for a mode at angular frequency `w` the string received `|sum x[i]|`, the block's
DC content, instead of `|sum x[i]*exp(-jwi)|`, the drive at `w` — which is a
128-tap boxcar at block rate. `InjectFromBridge` has been **removed** along with
the `RingingState.ResonanceTargets` and `RingingState.NotifyResonanceInjected`
forwarders that were the only way to reach it: closing the loop from outside the
bank was the defect itself, so there is deliberately no second injection path
left. Probes that need to drive the bank with a known signal pass a `drive`
slice to `processWithBridge`.

**Level and stability are one decision.** The loop is exactly linear in
`resonance_gain`, so every increase buys proportional sympathetic level and there
is no saturation to stop it: the useful range runs right up to the critical gain.
With the keyboard loss and dispersion curves the conservative DWG bounds
are 0.0007991 at 44.1 kHz and 0.0008155 at 48 kHz. The default 0.00025 and
maximum 0.00037 leave factors of 3.20 and 2.16 respectively.
`sympatheticRadiationGain` compensates for register-dependent resonator
normalisation at the output of unstruck notes. The bridge still sees the
original signal. The strike envelope and upper partials also sit outside
both feedback paths.

**The open-loop probes are necessary, never sufficient.** `measureResonanceLoopGain`
drives the bank with a synthetic signal and the pedal held, so it assumes the plant
is stable and cannot see which notes were struck, at what velocity, how far the
pedal is down, or inter-note coupling. It once read 0.174 against a bound of 0.5 for a
renderer that was diverging. Those axes can only be checked by the long closed-loop
renders in `piano/resonance_growth_test.go`. The method and the full tables are in
the `maxResonanceGain` comment in `piano/resonance.go`.

One thing deliberately stayed at block rate: `syncResonatingNotes` enrolls
newly energized groups once per block, because `activeNotes` and the modal arena
layout are fixed for a block's duration. That costs one block per group at first
energization and nothing thereafter.

### 4.4 Body and room convolution

Two-stage linear rendering:

1. `BodyConvolver`: mono input -> mono output
2. `SoundboardConvolver` (room stage): mono input -> stereo output

Both stages use 128-frame overlap-add partitions for the first 1024 taps.
Long responses use 1024-frame partitions for the remaining taps. Their
offset allows the previous block's output to play while the next block
fills. Partial callbacks use a direct head and a synchronized overlap-add
tail in the early stage. See `internal/convolution/convolver_stream.go` and
`internal/convolution/convolver_late.go`.

IR loading behavior:

- Body IR can load from `BodyIRWavPath`
- Room IR uses `RoomIRWavPath`, fallback to legacy `IRWavPath`
- WAV IRs are resampled to runtime sample rate if needed

Offline structural body modelling is separated from realtime convolution.
The released `github.com/cwbudde/algo-pde/cmd/plate-modes@v0.3.0` command solves
an orthotropic ribbed plate once and exports a strict
`body-modal-transfer-v1` JSON transfer from distributed bridge force to
area-averaged normal velocity. The producer is pinned by `just
generate-body-transfer` through the repository's `algo-pde v0.3.0` module
requirement, which also supplies the boundary-condition integration tests.
`irsynth.GenerateModalBody` converts that cached transfer into a mono IR with
explicit gain and loss scaling; it adds no random phase, random modal amplitude,
or implicit normalization. `pianolab fit preset
--body-transfer` loads the artifact once before optimization and varies only
the cheap IR-rendering controls.

### 4.5 Final output mix

Final stereo sample uses:

- body-dry contribution
- room-wet contribution
- per-stage gains
- final output gain

Legacy single-IR fields are mapped for backward compatibility when dual-IR paths are not set. The
mapping is resolved once — at `NewPiano` and again in `SetIRMix` (`resolveRadiationMix`) — so the
per-block render path only ever reads dual-IR semantics and the legacy fields cannot override
`BodyIRGain` at render time.

The stage order `string-bank bridge mix -> body IR -> room IR` is serial and fenced by
`piano/radiation_test.go`, which drives pure-delay IRs through `Piano.Process` and asserts that the
room contribution lands at the sum of both delays.

Offline tools (`pianolab render preset`, `pianolab fit preset`, `piano-distance`) fall back to the shipped IR via
`piano.ApplyDefaultRoomIR`, which installs it as the _room_ stage. The legacy `IRWavPath` is honoured
only when a caller or preset sets it explicitly.

## 5. Runtime Mode Selection (`dwg` vs `modal`)

Mode can be chosen by:

1. Preset field: `"string_model": "dwg" | "modal"`
2. Runtime API: `Piano.SetStringModel(...)`
3. Web UI selector (`DWG` / `Modal`) -> WASM `wasmSetStringModel`

Defaults:

- Engine default (`NewDefaultParams`) is `dwg`.
- Web demo initializes with `dwg`, but sets tuned modal knob defaults so switching to `modal` is immediately usable.

The v1 high-accuracy profile uses DWG. `Params.SetProfile("low-cpu")`
selects modal at eight partials. The same choice is available through
`pianolab render preset --profile`. With the current radiation path, single-note
distances on MIDI 48, 60 and 72 are 0.715, 0.622 and 0.396. The two
major chords in `piano/core_distance_test.go` measure 0.720 and 0.540
against a regression limit of 0.89. Pedal and coupling behaviour is therefore
compared relatively across cores (`piano/core_parity_test.go`): both rank the coupling modes
`static` > `physical` > `off` by injected energy, but their absolute levels are not expected to match.

## 6. Configuration Surface

Preset loader (`preset/json.go`) validates and applies:

- global gains/mix
- IR paths and named body/room pairs (`ir_set`, `ir_sets`)
- release and pedal noise levels and optional final limiter
- hammer scales
- string model and modal knobs
- unison coupling (`unison_detune_scale`, `unison_crossfeed`, `bridge_coupling`)
- sympathetic resonance (`resonance_enabled`, `resonance_gain`,
  `resonance_per_note_filter`). `resonance_gain` is validated non-negative by the
  loader and clamped above at `piano.maxResonanceGain` when the engine is built
- coupling mode and parameters
- per-note overrides:
  - `f0`
  - `inharmonicity`
  - `loss`
  - `strike_position`
  - `detune_cents` and `string_gains`

Invalid `string_model` values are rejected (`must be one of dwg|modal`).

## 7. WebAssembly + Web Frontend Architecture

`cmd/piano-wasm` exports JS-callable functions:

- init and render: `wasmInit`, `wasmProcessBlock`
- note and pedal control: `wasmNoteOn`, `wasmKeyDown`, `wasmNoteOff`, `wasmSetSustain`, `wasmSetSustainAmount`
- model/coupling control: `wasmSetStringModel`, `wasmSetCouplingMode`
- output control: `wasmSetMasterGain`, `wasmSetLimiterEnabled`, `wasmSetReverbEnabled`, `wasmSetReverbAmount`

Frontend (`web/main.js`) responsibilities:

- load WASM and initialize engine with browser sample rate
- UI control wiring (keyboard, mouse, pedals, mode selectors)
- display views above the keys: spectrum, model signal flow (`web/model-diagram.js`) and saved keyboard settings
- audio callback rendering in chunks (128-frame synth chunks)
- runtime calls for coupling/mode and post-output effect changes

The optional post-output chain uses `algo-dsp`: independent left/right
Freeverb-style room processors feed the master gain and independent left/right
peak limiters. Reverb and limiting default to bypass, preserving the piano's
existing output until the user enables them.

Runtime IR loading:

- `wasmLoadIR(kind, buffer)` decodes a WAV from the supplied `ArrayBuffer`/`Uint8Array` and applies it
  to the body (`"body"`) or room (`"room"`) convolver, resampling to the AudioContext rate. The legacy
  single-argument form `wasmLoadIR(buffer)` still targets the room slot. Returns `true` on success.
- `wasmSetIRMix(bodyDry, bodyGain, roomWet, roomGain)` sets the dual-IR mix at runtime; the room IR is
  inaudible without it because `RoomWetMix` defaults to `0`.
- The web demo loads `assets/ir/default_96k.wav` into the room slot and falls back to no convolution
  when the fetch fails.

## 8. Offline Tooling Around the Core Architecture

Key commands:

- `pianolab render preset`: offline note rendering
- `pianolab diagnose piano-distance`: objective reference/candidate comparison (`analysis.Compare`)
- `pianolab fit preset-modal`: calibrates modal knobs against DWG reference renders and writes modal preset/report (`--no-resonance` silences sympathetic resonance for the calibration renders only; the written preset keeps the input preset's `resonance_enabled`)
- `pianolab fit preset`: broader optimization workflow
- `pianolab ir`: synthetic IR generation (body/room style IR assets)
- `pianolab diagnose spectral-compare`: per-band spectral error of one preset against a recording, by time window
- `pianolab diagnose body-ir-audit`: separates a body IR's level effect from its coloration (`just audit-body-ir`)
- `pianolab bench`: benchmarks the `pianolab fit preset` search against random and Halton controls (`just opt-bench`)

This supports a practical workflow:

1. Build a high-quality DWG reference preset.
2. Fit/calibrate modal parameters to match DWG behavior for low-CPU profile.
3. Compare with objective metrics.

## 9. Design Intent

The architecture keeps excitation, resonance, coupling, and linear body/room rendering shared between both cores, while isolating the string-core choice (`dwg` vs `modal`) behind a common group interface. This enables:

- runtime model switching
- shared control surface/preset format
- consistent pedal and resonance behavior across modes
- a DWG-quality reference path and a modal low-CPU path in the same engine
