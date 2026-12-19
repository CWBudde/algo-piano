# Two physical pilot arms

Each call to FitPanel estimates six scalars for one key using only the supplied
three training strikes. Both solvers receive the same six values.

1. Estimate fundamental frequency and inharmonicity B by maximizing the
   sum of spectral peak magnitudes at up to 18 stretched partials below
   14 kHz. Use the first second, a Hann window and equal normalized power
   per take. Search 221 pitches at half-cent intervals within ±55 cents
   of equal temperament and 61 logarithmic B values from 0.00001 to 0.01.
2. Fit two decay coefficients by weighted linear regression of amplitude
   decay rate against squared frequency in kHz. Compare Hann projections
   over 0–250 ms and 500–750 ms for up to 48 prominent partials below
   12 kHz. This treats unison beating and body coloration as nuisance variation.
3. Choose a felt stiffness and strike position jointly across all training
   velocities and both solvers. Test 1, 4, 16 and 64 billion N/m^2.5 at
   9%, 11.5%, 14% and 16.5% of string length. These 96 short simulations
   minimize squared log errors in normalized octave-band power over the
   first 128 ms up to 12 kHz. No per-velocity correction is fitted here.

At 48 kHz, the hammer applies stiffness times positive indentation to the
power 2.5. Indentation uses the hammer position and the string displacement
returned by the solver at the previous sample. The same force slows the
hammer and excites the string. The initial speed is 4 × MIDI velocity / 127
m/s. The effective masses at 260 Hz are 8 g for the hammer and 12 g for
the string, scaled with pitch by exponents −0.15 and −0.65 respectively.
These are fixed modelling assumptions.

Modal uses sinusoidal shapes, exact free rotations and velocity impulses
with modal mass equal to half the string mass. It retains up to 128 modes
below 18 kHz. The bridge proxy sums alternating signed frequency-weighted
displacements. DWG scatters travelling velocity waves at a force junction
between two fixed-end delay paths. A four-section allpass approximates
the stiff-string phase curve at low frequencies. A three-tap loss filter
approximates the fitted quadratic damping with a bounded coefficient.
Output is the outgoing wave toward the bridge before propagation.

These are isolated, undamped-key, single-string prototypes. They have no
unison strings, soundboard, radiation, room, felt hysteresis or recording
chain. They do not model microphone delay or polarity. The caller handles
level calibration. The dry output units and bridge proxies differ between
solvers. Neither arm estimates a velocity-specific excitation envelope.
