# Meta Upright damping, radiation and unisons

Run `go run ./internal/study/prediction -identify "$work/raw.npy"` with the
[pinned pilot input](README.md). The command prints [192 scores](identification.csv)
to stdout and the four board settings to stderr. It writes no audio.
Each velocity is excluded across the six keys. The four independent folds
run concurrently and emit rows in fixed order. Reserved keys stay out of
training and scoring. These exploratory results reuse the pilot strikes.

## Procedure

1. Reproduce the final [shared board and hammer](shared.md) control.
   Keep the hammer law and strike geometry fixed thereafter.
2. Estimate amplitude decay at up to 32 stretched partials below 12 kHz in
   each training recording. Regress log amplitude against time using seven
   overlapping 200 ms windows centered at 300–900 ms. Use the median slope
   across velocities and weight by early relative amplitude. A constant
   radiation gain cancels in a slope. Board transients, noise, beating and
   changes in the dominant component can still bias these estimates.
3. Retain the prior quadratic loss term. Fit the base loss and a bounded
   frequency-dependent term using [a symmetric three-tap filter](physical/loss4.go).
   Its center coefficient is 1 − |w|/f₀, with w/(2f₀) at either side.
   The absolute coefficients sum to one. Search w from −4 to 4 in steps
   of 0.25 and lags up to 20% of a period. Penalize squared weight by 0.02.
   DWG compensates for the FIR delay. Modal uses the corresponding amplitude
   decay rate −f₀ log(gain) per mode. All wires on a key share the law.
4. Freeze the strings and fit one shared radiation response per fold.
   Starting from the previous board, make one coordinate pass through the
   cutoff, decay and mode gain grids using actual causal training renders
   and the frame metric. This includes the new damping and selected contact.
   All folds retained the 1200 Hz low-pass boundary.
5. Freeze radiation and jointly search one wire or pairs/trios with outer
   offsets ±0.35, 0.85, 1.65 or 3 cents, each with feedback strength 0,
   0.25, 1 or 2. Minimize mean training spectral error across three strikes
   and both solvers. [The search](physical/identify.go) retains the previous
   configuration on ties. Strength also changes loading on a single wire.

## Held-out results

Lower is better. The envelope measure includes modulation from other causes
besides beating.

| Stage | Overall | Attack | Sustain | Envelope dB | Modal | DWG |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Control | 0.42852 | 0.57465 | 0.42084 | 0.81677 | 0.42632 | 0.43073 |
| Damping | 0.54644 | 0.56686 | 0.56729 | 0.79190 | 0.54575 | 0.54714 |
| Radiation | 0.53345 | 0.57368 | 0.55088 | 0.79846 | 0.53274 | 0.53417 |
| Unison and load | 0.43395 | 0.57810 | 0.42428 | 0.80637 | 0.43189 | 0.43602 |

| Key | Control | Damping | Radiation | Unison and load |
| --- | ---: | ---: | ---: | ---: |
| A1 | 0.52939 | 0.54421 | 0.52704 | 0.51699 |
| E♭2 | 0.36278 | 0.43057 | 0.42559 | 0.42043 |
| E2 | 0.60350 | 0.63517 | 0.60653 | 0.58149 |
| C4 | 0.29996 | 0.29787 | 0.28419 | 0.28419 |
| B♭4 | 0.23011 | 0.34431 | 0.33973 | 0.31539 |
| E6 | 0.54541 | 1.02654 | 1.01765 | 0.48522 |

The damping fit improved 8 of 48 predictions. Refitting radiation improved
38 relative to damping alone. The final stage improved 28 more relative to
radiation, with 14 unchanged. Relative to the control, 27 improved and 21
worsened. The two solvers share the same 24 strikes.

C4 at velocity 80 improved from 0.35289 to 0.21420 in Modal and from
0.35968 to 0.22200 in DWG. Damping and radiation provided all of this gain.
Soft C4 regressed in Modal from 0.27154 to 0.38248. No change is ready
for adoption on the strength of the velocity 80 result.

The unison stage selected 11 single wires, 10 pairs and 3 trios. All 13
multi-wire fits chose zero bridge feedback. E6 selected one wire and the
strongest load at every velocity. The large recovery there therefore comes
from additional loading. The experiment cannot establish realistic inter-wire
coupling or unique string loss from these isolated strikes.

## Partial decay cross-check

The last four CSV columns are predicted minus recorded amplitude loss
in dB/s around nominal H1–H4. Measure the same seven window centers on each
held-out strike without clipping the slopes. The [earlier diagnosis](../strikecheck/README.md)
used a different window grid. Weak partials, stretch and beating can distort
these effective rates, especially at high pitches.

Median absolute error across 192 partial comparisons fell from 5.76 dB/s
to 4.63 after damping, 4.63 after radiation and 3.08 after the joint search.
At C4 velocity 80 the DWG fundamental went from −2.98 to +0.23 dB/s error,
while H4 went from +17.44 to +7.17. Improved decay slopes can coexist with
worse spectral scores when the initial levels or subsequent amplitudes are wrong.

All 48 controls reproduce the previous hammer scores to recorded precision.
A second run reproduced all 192 sets of parameters and scores for spectrum,
attack, sustain and envelope. Synthetic tests cover filter passivity, Modal
and DWG gain agreement, known partial slopes, rejection of target leakage
and recovery of a noise-free coupled pair.
