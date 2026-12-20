# Private keyboard demo

The standard demo includes the five VCSL harpsichords in Modal, Resonator Hybrid and Compact, CP80 and Pianet T in Modal, DWG and Compact, and Wurlitzer EP203W in Modal and Compact. The local study adds DWG for Wurlitzer. The VCSL recordings are CC0. Electric sounds are adaptations of Greg Sullivan’s E-Pianos, SFZ by kinwie, CC BY 3.0. See the player footer for links.

Compact uses the live CPB1 engine with editable partials, including the refined French and English Lute banks. CP80 uses its 12-partial, 1024-point bank. The separate offline CP80 attack correction depends on an exact noise realization and is excluded from Compact. The other instruments use 24 partials and 2048 points. The Compact wrapper adds key-off or pedal sounds. Run the packer with `--compact-only` to prepare just the seven added Compact banks. The verifier plays all 36 keys of each bank.

Run from the checkout with the existing public web build and the private keys-study results available. Private outputs stay outside the checkout. Pages serves the 21 fitted keyboard banks in web/study. Only the local study server uses the additional Wurlitzer DWG bank.

```sh
export KEYS_STUDY="$HOME/.cache/keys-study"
source "$KEYS_STUDY/cp80/env"
go run ./cmd/studies keyboard pack
GOOS=js GOARCH=wasm go build -tags 'pianoweb pianostudy' -ldflags '-s -w' -o "$KEYS_STUDY/keyboard-web/piano.wasm" ./cmd/piano-wasm
node scripts/keyboard-web/verify.mjs
go run ./cmd/studies keyboard serve
```

Open http://127.0.0.1:42787/ or run just the last command to restart an existing build. With Playwright and its Firefox executable available, run `node scripts/keyboard-web/test.cjs` to check live audio, demo playback, selection cancellation and returning to acoustic sounds. EXE can point to an existing Playwright Firefox.

The packer includes all roots needed for MIDI 48 through 83, using the same neighboring layers as the private study. The input directories are research/modal/banks, research/harp26/decay26, research/harp26/treble/selected, dwg, banks, cpattack, fit, keyoff and rel. The packer uses `actions.py` to call the private keys-study Python and NumPy helpers for root selection, key-off and pedal synthesis. Serving the banks requires only Go. The first 128 ms of the fitted CP80 Modal and all DWG strikes are stored as synthesized excitation kernels. Key-up and mechanical pedal kernels are also prepared offline. No original strike recordings are served.

Use `--combined-only` to pack the five Combined harpsichord banks alone. Set `KEYS_BANK_OUTPUT` to override the private output directory. The strike includes the synthesized first 128 ms. Where available, a second set of poles begins at 350 ms with a 150 ms raised cosine crossfade. The second fit uses its own phase origin and the opening strike RMS for gain.

A worker synthesizes the 48 kHz mono roots at selection time. Harpsichord Modal decodes the dual decay and sparse MDCT coefficients. Resonator Hybrid advances the occupied frequency bins of the feedback loop and sums 32 residual modes. Electric DWG runs the original three-string WASM engine. The checker compares each output with the study waveform after gain alignment and the same final fade. The player remembers the last three prepared choices in JavaScript. The active bank feeds a 48-voice WASM mixer with live resampling, velocity blending, damping and releases. Reverb, brightness, gain and limiting use the normal demo path. Harpsichords use a fixed pluck level and release on key-up. Pianet has no sustain pedal.

## Streaming Steinway B and Meta Upright

The private server prefers Refined Hybrid (listening option 6). Under
`$KEYS_STUDY/research/steinway/` and `$KEYS_STUDY/research/meta-upright/`,
it pairs each instrument's strike in `hybrid.gz` with
the sustain in `experiments/longfit/refit.gz` in one download. Without
the sustain file it serves the original Hybrid. Rebuild the private WASM
and restart the server when upgrading from the Steinway-only player.
When both Steinway files are available, the private keyboard starts on Steinway B
with Resonator Hybrid selected. Otherwise it starts on Modal. The existing public
Modal, DWG and Compact banks remain separate. Selecting Meta Upright
with Resonator Hybrid active downloads its fit on demand. The player caches each
bank separately and applies the selected piano's dynamics. The Go engine
streams keys C3–B5 with live gain, brightness, dynamics and sustain.
Choose Parallel to adjust sympathetic resonance or Uncoupled to disable
it. Other instruments keep their existing playback paths.
