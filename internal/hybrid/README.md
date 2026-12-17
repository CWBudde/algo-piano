# Streaming Steinway B hybrid

The Go engine reads the private study's gzip JSON directly. Keep the fit
outside the checkout. The public entry points are in `piano/hybrid.go`.
Load once off the audio thread, then share the bank across engines.

```go
// src is an io.Reader for the compressed bank.
cfg := piano.NewDefaultParams()
cfg.MinNote, cfg.MaxNote = 21, 108
cfg.ResonanceGain = .00003
bank, err := piano.LoadHybridBank(src, cfg.MinNote, cfg.MaxNote)
if err != nil {
    return err
}
inst, err := piano.NewHybridPiano(48000, 16, cfg, bank)
if err != nil {
    return err
}
var block [256]float32
inst.ProcessInto(block[:]) // prime the largest audio buffer before playback
inst.NoteOn(60, 96)
inst.ProcessInto(block[:])
```

The loader reads three layers per key (32, 80 and 127). It prepares
one hop of complex basis functions for each occupied feedback bin,
reconstructs the 128 ms attack residual from windowed atoms and band
powers, and measures 200 ms levels and correlations. The half-second analysis
probes are discarded. For all 264 layers, basis tables and attack
residuals including phase interpolation occupy about 34 MiB together. The study bank contains coefficients only.

For each bin the complex state advances by the measured attenuation and
phase once per round trip. The two overlapping Hann windows are folded
into a single basis using that same gain. Another 32 damped oscillators
per layer reproduce the residual partials. The engine advances in groups
of 64 samples, retaining unused samples across host callbacks. It runs at
48 kHz internally with cubic interpolation at other host rates from 44.1
kHz up. Adjacent layers use consistent polarity and RMS compensation.
Each key can continue one prior strike through a retrigger.

Balanced dynamics, key lift, half pedal, mechanical sounds, parallel
sympathetic receivers and output processing use the piano engine.
Soft pedal scales strike velocity. Measured strikes replace the contact
model. Direct sparse coupling and the passive bridge are unavailable.
The separate private web demo's cached player is unchanged.

## Interpolation between recorded velocities

A single polarity flip can align the fundamental while leaving the second
harmonic almost inverted. For each adjacent pair, estimate the cross-spectrum
of the first 200 ms and sum it in bands centered on the nominal harmonics.
Each band rotates along the shortest phase arc. Nearby unison components
share a rotation to preserve their relative beating.

The loader prepares two interior points per pair, including a matching
attack residual. Note-on interpolates oscillator initial states and attack
weights using a cubic through the endpoints and interior points. The blend
fraction includes the calibrated endpoint levels. A small matrix of signal
inner products corrects the resulting RMS. Recorded velocities bypass the
interpolator.

At load time, compare the midpoint spectrum with the mean of the endpoint
magnitudes in the attack, the transition around 128 ms, and the sustain.
Use the original polarity-corrected linear blend when the new blend does
not improve the aggregate error or regresses by over two percentage points
in any window. This checks spectral smoothness between layers. There are
no reference recordings at intermediate velocities.

## Reproducing the comparison

Set `PIANO_HYBRID_BANK` to an absolute path to the study's `hybrid.gz`.
From the repository root run

```sh
GOMAXPROCS=1 go test ./piano -run '^$' -bench '^BenchmarkSteinway(Streaming|Uncoupled)$' -benchtime=5x
env -i HOME="$HOME" PATH="$PATH" PIANO_HYBRID_BANK="$PIANO_HYBRID_BANK" GOOS=js GOARCH=wasm \
    go test -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./piano -run '^$' \
    -bench '^BenchmarkSteinway(Streaming|Uncoupled)$' -benchtime=3x
```

One iteration includes reset, simultaneous strikes at velocity 96 and
one second of stereo audio in 128-frame blocks at 48 kHz. All engines
use C3–B5, the common web range. Divide ns/op by 10 million for percent
of the real-time budget. These are elapsed times, including scheduling
delays. The WASM test uses Node. The Streaming test includes each
engine's resonance implementation. The Uncoupled test removes resonance
and cross-string coupling for a closer comparison of synthesis cost.

## Optional phase-coherent sustain

Pass the original and refitted gzip readers to
`piano.LoadHybridSustainBank(original, refit, first, last)` off the audio
thread. Both banks must cover the selected range. A nil second reader
keeps the original path. Feed the resulting bank to NewHybridPiano as above.
The private fit stores original layers where the unison study found no
reliable improvement. The sustain renderer applies to all layers.

At 48 kHz, the first 9,600 samples use the existing strike. A raised
cosine fades to the second fit over the following 4,800 samples. The
loader groups nearby poles across each pair of velocities and projects
the original strike onto each group at the start of the fade. During
sustain, complex pole states advance relative to a shared carrier every
128 samples. The player interpolates the two magnitudes and phase
increments, then interpolates the resulting complex envelope over the
hop. This approximates the feedback bins as damped sinusoids. It avoids
summing two gradually diverging waveform phases at intermediate velocities.
The two original streams stop after the fade.

To benchmark the combined engine set PIANO_HYBRID_REFIT to the absolute
path of the second gzip in addition to PIANO_HYBRID_BANK. Include both
variables in the environment when using env -i for WASM. Use
`-bench '^BenchmarkSteinwayStreaming/dwg-hybrid/16$'` for 16 voices.
