# What can we constrain before fitting recordings?

Use **three separate checks** for a grand piano bridge. Check the density and
frequency trend against the Model B geometry, the order of magnitude of motion
against a directly excited grand, and the damping against measured modes with
comparable boundary conditions. I found no open, calibrated, multi-position
complex mobility matrix for the recorded Steinway B. The [paired treble
measurements](plath-treble.md) address the separate question of what reaches
a listener.

## Steinway B geometry and predicted impedance

[Boutillon, Ege and Paulello, Table 1, §7 and Figs. 9–10](https://arxiv.org/pdf/1210.3948#page=5)
predict these trends from dimensions and typical spruce. They give a mean
rib spacing of 12.2 cm, panel thickness varying from 9 mm centrally to
6 mm at the rim, and an estimated transition at 1,477 Hz.

| Hz | Modes per Hz | Characteristic impedance, kg/s | Reciprocal, mm/s per N |
|---:|---:|---:|---:|
| 100 | 0.0557 | 863 | 1.16 |
| 200 | 0.0567 | 932 | 1.07 |
| 400 | 0.0574 | 1,080 | 0.93 |
| 800 | 0.0579 | 1,322 | 0.76 |
| 1,000 | 0.0580 | 1,423 | 0.70 |
| 1,200 | 0.0581 | 1,516 | 0.66 |
| 1,600 | — | 1,684 | 0.59 |
| 2,000 | — | 1,833 | 0.55 |
| 3,000 | — | 2,154 | 0.46 |
| 4,000 | — | 2,428 | 0.41 |

Approximate readings from the solid red curves. To reproduce, export page 5
of arXiv v1 with `pdftocairo -svg -f 5 -l 5`. In the plot's local coordinates,
sample along the path at `x = x0 + (x1 − x0) log10(f/100)`. Interpolate the
surrounding segment and use the ordinate calibration below. Precision in
the table is for replay only.

| Figure | x0, x1 | Ordinate |
|---|---|---|
| 9 | 681.797, 2583.71 | 0.1 × (y − 5933.79) / (7098.67 − 5933.79) |
| 10 | 698.789, 1957.62 | 3000 × (y − 3512.38) / (4927.73 − 3512.38) |

This suggests a mean spacing of 17–18 Hz below 1.2 kHz. The model omits
local variations, and the modal-density curve ends near the transition.
For a frequency band spanning several modes compare the geometric mean
`exp(mean(log(abs(Y))))` with the reciprocal characteristic impedance.
Retain individual resonances and spatial variation in the simulation.

## Absolute scale on an assembled concert grand

[Plath, §6.3, Figs. 6.7–6.10](https://ediss.sub.uni-hamburg.de/bitstream/ediss/6308/1/Dissertation.pdf#page=120)
reports direct impacts at 15 positions on D1. A 0.2 g accelerometer sat
2–3 mm from the impact. Approximate readings from the plotted lines follow.

| Stage | First three tracked resonances, Hz | Average mobility, 50–1,000 Hz, mm/s per N |
|---|---|---:|
| 5, in rim | 56, 80, 114 | 0.81 |
| 6, plate and strings | 74, 98, 136 | 0.66 |
| 7, concert tuned | 76, 106, 149 | 0.66 |

Read the three line styles against the linear frequency ticks in Fig. 6.8
and the solid line against the linear s/kg ticks in Fig. 6.9, multiplying
the latter by 1,000. The text describes six stages while both plots show
seven. Fig. 6.9 gives a single value per stage without a specific port
or explicit spatial and frequency weighting. Use this as a scale check.
For example, report the arithmetic average of absolute mobility across
equally weighted ports and equally spaced frequencies and state that
convention. Enforcing 0.66 at every key, or treating it as the conductance
of the Steinway, would overstate the evidence.

[Table 4.2](https://ediss.sub.uni-hamburg.de/bitstream/ediss/6308/1/Dissertation.pdf#page=91)
gives the following positions in cm, in source order. The first four
are on the bass bridge. MIDI equals the paper's key number plus 20.

```text
MIDI     21    30    35   40    41    43    46     50     54    59    65   73    83     94    108
x        43  56.5  62.5   68  30.5  35.5  43.5     52   62.6  71.5  81.5   93   109  125.5  144.5
y       220   204 184.5  160   203   187   167  143.5  120.5   103  84.5 69.5  56.5   48.5   41.5
```

This geometry puts the adjacent keys at the bridge break about 57 cm
apart. Preserve the [Model B's own break](steinway-scale.md). On D1 in
the rim, clamping weakens low resonances near the highest keys. Above
3 kHz the fitted spatial energy envelope falls roughly as
`exp(−κr)` with κ around 1–2 per metre
([§6.8](https://ediss.sub.uni-hamburg.de/bitstream/ediss/6308/1/Dissertation.pdf#page=143)).
That average over localized patterns cannot specify modal signs or phase.

## Damping and normalization

[Corradi et al., Table 1](https://re.public.polimi.it/retrieve/e0c31c0a-c6ac-4599-e053-1705fe0aef77/20160514-postprint.pdf)
report damping ratios of 0.8–2.8% with a median of 1.2% over the first
20 measured modes, 43.1–191.2 Hz, of a Fazioli F278 at the in-rim stage.
Their 1% at high frequencies is an assumption. For a lightly damped
oscillator of frequency f and damping ratio ζ, use loss factor η ≈ 2ζ,
amplitude decay rate σ = 2πfζ per second and T60 = ln(1000)/σ seconds.
At 1%, T60 ≈ 110/f seconds for a free board mode. Coupled strings can
sustain motion much longer.

Boundary conditions matter. In [Conklin's grand piano measurement,
reproduced in Ege and Boutillon, Figs. 6–7](https://arxiv.org/pdf/1210.5688#page=3),
installing the plate and strings reduced the early E2 resonance peaks by
about 15 dB. At 2–3 kHz longitudinal and normal mobility could be comparable.
Avoid using an already loaded response as a bare board if the model adds
the same string load explicitly.

For normal velocity v at port a per unit applied force F at b, use
Y = v/F in s/kg. With the positive exponential time convention,
the reciprocal extension of [Ege and Boutillon, Eqs. 1–5](https://arxiv.org/pdf/1210.5688#page=4)
is

```text
Yab(ω) = Σ φj(a) φj(b) iω / [mj (ωj² − ω² + 2iσjω)]
```

Use the same real mode shape at excitation and readout. Positive masses
and damping give nonnegative driving-point conductance and permit signed
cross responses. The area under a single mode's real diagonal response
from zero to infinity in **Hz** is φj(a)²/(4mj). Thus in a well-populated
band, its mean conductance scales as `density × mean(φ²/m) / 4`, subject
to boundary and truncation effects. For example, at 0.057 modes/Hz and
a hypothetical mean conductance of 0.001 s/kg, the corresponding common
mass is 14.25 kg with unit RMS shapes or 7.125 kg at RMS 1/√2. Changing
the number of modes while keeping everything else fixed changes the load.

This calculation concerns the real part. Magnitude averages and geometric
means answer different questions. [Plath, Table 6.2](https://ediss.sub.uni-hamburg.de/bitstream/ediss/6308/1/Dissertation.pdf#page=113)
lists 13.70 and 14.09 kg for the two finished soundboards. Those are
physical board masses. An effective modal mass also depends on the
chosen shape normalization.
