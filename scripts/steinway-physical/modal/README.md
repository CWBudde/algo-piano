# Steinway B modal fitting experiment

This study uses the piano engine at df545a7 and a private Go overlay.
The comparison covers 36 keys from C3 through B5, with pp, mf and ff
Iowa Steinway B recordings mapped to MIDI velocities 32, 80 and 127.
All results below use the 96-pole run with 24 refinement sweeps.

## Audit

The original modal-prior preset carries C4 values that also occur in
waveguide fitting. The same numerical values have very different meanings
in the two engines. A loss factor of 0.99337244 is applied once per sample
in Modal. At 48 kHz, before modifiers, that gives about 22 ms to lose
60 dB. The same factor applied once per C4 period would take about four
seconds. In the native Modal frequency law, inharmonicity 0.6 gives
B = 0.072, raising the fundamental by about 60 cents. This explains the
extreme weakness and tuning error of the C4 string in that preset.
The documented initial fit tool already distinguishes these two loss
conventions. The scalar, vector and arena kernel parity tests passed.
The native presets and their semantics remain unchanged.

## Solver

1. Read 3.5 seconds of each trimmed mono 48 kHz PCM16 take. Normalize
   first-200-ms RMS separately. Increase the time-domain residual weight
   linearly from 1 to 4 over the first three seconds, then hold at 4.
2. Fit all three velocities jointly. Each damped mode shares frequency
   and loss across layers. Each layer has its own complex excitation.
   A multiscale matching pursuit searches the weighted residual at four
   exponential decay rates and FFT lengths. Score spectral peaks across
   the three layers with a high-frequency preference. Limit the first
   seed to within 2% of the nominal note and keep the measured tuning.
3. For each trial, solve the two real gain coordinates per layer by
   regularized linear least squares. Refine frequency and decay using
   time-centered derivative projections with bounded steps. Keep only
   moves that increase projected energy. Alternate forward and reverse
   coordinate sweeps over the residual. Constrain loss rates to
   0.19 through 145 per second and frequencies to 70 through 15000 Hz.
4. Render through the engine to set 200 ms attack levels. For each outer
   layer, find the lag within half a fundamental period that maximizes
   correlation with mf. Rotate complex excitation by the relative lag
   while interpolating. Undo the common interpolated lag to recover the
   exact endpoint phases. Scale using measured correlation to avoid
   destructive interference at intermediate velocities.
5. The real-time state is the existing modal oscillator bank, with the
   fitted poles allocated across the note's unison groups. Injection
   compensates the nominal felt pulse response at each pole so the
   integrated contact recovers its complex residue. The actual hammer
   still drives the state. A 16 ms radiation rise affects new impacts.
   On retrigger, a copy of the preexisting state continues at its prior
   level during the new rise. The release adds 33 per second to the loss
   rate. Both bridge and crossfeed coefficients are 0.000002. Sympathetic
   resonance is enabled at 0.00003.

This is a measured modal model. Its poles can capture unison beating,
fast attack components and body resonances. Their individual physical
origins are unconstrained. There are no PCM samples, stored time-varying
envelopes or noise residuals in the preset. The nominal contact
compensation and weak coupling let the measured coefficients determine
most of the timbre. No claim is made for extrapolation to other
instruments, una corda, new recordings or untested pedal responses.

## Results

The mean 3.5-second weighted residual across 36 keys went from −23.92 dB
after pursuit to −24.82 dB after refinement. Mean correlation across the
72 adjacent velocity pairs increased from 0.162 to 0.937 after alignment.
The lowest aligned correlation was 0.615. First fitted pole tuning ranged
from +1.52 to +12.26 cents relative to equal temperament.

For 108 in-sample, full-bank 48 kHz renders, the mean direct waveform
residual relative to rendered RMS was −26.40 dB over two seconds after
matching the first 200 ms of each recording. The mean absolute error in
the 1–2 s level relative to the first 200 ms was 0.036 dB. The worst was
0.283 dB. All 9,144 single-key velocity renders at 44.1 and 48 kHz gave
strictly increasing first-200-ms RMS. The smallest rise was 0.083 dB.
The 474-event wide demo peaked at 0.446636 before normalization.
The WAV is normalized to peak 1/1.05 before the separate listening mix.
See verify.log for the distributions.

See the [study instructions](../README.md) for reproduction.
