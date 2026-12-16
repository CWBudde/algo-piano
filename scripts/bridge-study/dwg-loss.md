# DWG local resistance experiment

The DWG calibration assumes coherent loss 0.004 and relative loss
0.0001 at each unison. Replacing the whole termination by eight shared
poles takes away much of the original broadband dissipation. A multiplier
on intrinsic attenuation cannot model that loss well because the original
force depends on the mixture of strings.

Test a local resistance for the unresolved loss **after** scattering the
shared modal waves. Recalculate the common velocity on those returned
waves. This keeps the local damping matrix positive semidefinite even
when the board returns more energy to a receiving string than the string
supplied. Preserve the relative loss and keep the original fitted loop
loss without any additional note-dependent scaling.

## How much broadband loss remains?

For a board pole p, define a = p exp(−iω), b = conjugate(p) exp(−iω).
Its midpoint mobility is half the sum of (1+a)/(1−a) and (1+b)/(1−b).
Add over poles and take the real part. Twice the squared transformer
ratio times this conductance approximates the reflected self-loading
in the limit of weak coupling. Average over orders 1–3 with weights
0.7/0.2/0.1, favoring the stronger sustained partials. Subtract that
estimate and any shared broadband resistance from 0.004, clamping
at zero. This is a static estimate of loss, evaluated once per note.
The actual exchange uses the complete time-domain waveforms.

## Measurements

These are **ablation** results against the physical mode at 96ff263,
before adding any shared broadband channel. Use the original DWG
transformer ratios including the frequency taper, zero shared resistance
and the strength and T60 multipliers below. The uncorrected row applies
the full 0.004 after the common board. The other rows use the residual
estimate. No extra acoustic gain is applied.

Each row covers the same 60 recording comparisons as the original
[bridge study](README.md), so these figures describe exploration on
known examples. Worst shift compares first-200-ms RMS to Parallel.
The octave column measures the Steinway C3 response to C4 from 0.5
to 1.5 seconds after release, using TestPassiveTransfer.

| T60 factor | Strength factor | Spectral error | Late error dB | Worst shift dB | Octave dBFS |
|---:|---:|---:|---:|---:|---:|
| 1 uncorrected | 1 | 0.40389 | 0.936 | 0.335 | −61.21 |
| 1 | 1 | 0.40349 | 0.881 | 0.215 | −60.35 |
| 0.5 | 1.24 | 0.40252 | 0.771 | 0.138 | −61.59 |
| 0.3 | 1.2 | 0.40098 | 0.571 | 0.086 | −65.30 |
| 0.2 | 1.8 | 0.40157 | 0.635 | 0.115 | −62.16 |
| 0.2 | 1.3 | 0.40062 | 0.508 | 0.065 | −66.89 |

Shortening T60 alone with uncorrected resistance reduced the octave to
−71.59 dBFS. The main tradeoff was the audibility of cross-note energy.
A shared broadband channel can supply some of this transfer while
leaving the discrete poles less dominant.
