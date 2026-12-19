# Steinway B · Soft D7 and the hammer–string geometry

**Keep the joint mechanical fit as the research reference.** Soft D7
has two distinct mismatches. The recording opens with a strong low
sound that the simulated wires barely produce. Then the simulated
fundamental swells as the recorded one fades. Changing hammer and
string parameters can improve the aggregate score while leaving the
fundamental's envelope almost unchanged. No listening comparison was made here.

## The recording

D7's strongest peak in the first two analysis frames of the soft
recording is around **422 Hz**. The D7 fundamental is near **2,370 Hz**.
The lower sound is present in both microphones. It is also much
stronger relative to the string tone at pp than at mf or ff.

| D7 recording | pp | mf | ff |
|---|---:|---:|---:|
| Start of the analysis crop in the original file | 90 ms | 202 ms | 246 ms |
| Attack power below 1,880 Hz, left | 93.4% | 35.2% | 6.6% |
| Attack power below 1,880 Hz, right | 89.5% | 50.2% | 16.2% |
| Attack power below 1,880 Hz, pooled | 91.7% | 42.9% | 11.0% |
| Strongest attack bin, pooled | 422 Hz | 2,367 Hz | 2,367 Hz |
| First frame above late recording level | 40.2 dB | 51.5 dB | 67.4 dB |
| Last frame above late recording level | 0.4 dB | 4.7 dB | 19.5 dB |

The first two overlapping 4,096-sample frames span 128 ms. The
calculation uses the study's high-pass filters, onset rule and 48 kHz
rate. Power is summed over both channels before taking the ratio.
The comparison level is the mean frame power of a second window
starting 2.5 seconds into the same file. It estimates the background
and can include residual instrument sound.

The opening sound is well above that background. Summing the channels
cannot account for it. In contrast, the last eight pp frames are all
within 3 dB of the late recording level. An equal-frame score gives
those eight frames 36% of the weight. The recordings alone cannot
separate action noise, body or sympathetic vibration and other sounds
in the room. No absolute calibration across takes is assumed.

## Where the D7 prediction goes wrong

The joint fit puts 98.6% of its soft attack power within 60 Hz of
the fitted fundamental. The recording puts just 8.1% there. Below
0.8 times the fitted fundamental, the simulation has 1.4% of its
attack power. That frequency range accounts for 72.3% of the squared
attack residual against microphone power. The corresponding recorded
low fractions on soft A5 and E6 are only 3.2% and 4.5%.

| D7 at pp | Recorded microphone power | Modal | DWG |
|---|---:|---:|---:|
| Attack power near the fundamental | 8.1% | 99.9% | 97.2% |
| Fundamental change from 213 to 341 ms | −8.29 dB | +10.50 dB | +10.27 dB |
| Whole-second error against both views | — | 1.25003 | 1.09617 |

The pp prediction uses two effective wires at ±0.85 cents around
2,376.62 Hz with zero fitted bridge coupling. Their 2.334 Hz separation
predicts a first cancellation at about **214 ms** for equal in-phase
starts. The observed dip at the 213 ms frame and subsequent recovery
in both solvers fit that explanation. This describes the fitted
unison. It does not establish how many real strings were struck.

The standard error is 1.17310. Pooling squared residuals and reference
power over the whole second before taking their ratio and square root
still gives 1.06664. The largest errors occur in frames 6–10
(mean 1.81120), well before the final eight frames (0.98794).
The background affects the score, but ignoring it would leave a large
discrepancy.

**A lower error can mask the wrong mechanism.** Reducing hammer mass
by 25% lowers soft D7 error by 18%. It also cuts predicted fundamental
share to 52.9%, yet the fundamental still rises by 8.62 dB. After
normalizing the fundamental band independently to its first two
frames, the pooled error over ten frames is 0.57263 for the reference
and 0.57327 for the lighter hammer. All twelve changes lie between
0.572 and 0.576 on this measure. Halving and doubling felt stiffness
both improve the overall score. This experiment cannot identify a
correct hammer mass or felt stiffness from D7.

## Across the keyboard

The table gives percentage changes in mean held-out error against
joint refinement. Negative values are improvements. Each of the 12
keys has equal weight after averaging Modal and DWG.

| Change | pp | mf | ff | pp excluding D7 |
|---|---:|---:|---:|---:|
| Hammer mass −25% | +1.01% | +3.37% | +2.17% | +5.55% |
| Hammer mass +25% | −2.00% | +3.74% | +2.76% | −2.48% |
| Wire group mass −25% | −1.32% | +4.66% | +3.56% | −2.38% |
| Wire group mass +25% | +2.05% | +1.36% | +0.85% | +3.62% |
| Felt stiffness ×0.5 | −2.17% | +3.00% | +0.97% | +1.15% |
| Felt stiffness ×2 | −1.40% | +1.25% | +0.78% | +1.22% |
| Strike position −0.025 | +2.82% | +10.28% | +8.03% | +5.06% |
| Strike position +0.025 | +13.41% | +11.62% | +6.86% | +16.00% |
| Zero width | +0.10% | +0.61% | +0.03% | +0.12% |
| Width 0.024 | −0.18% | −0.07% | −0.26% | −0.22% |
| Inharmonicity ×0.5 | +0.24% | +2.09% | +3.27% | +0.22% |
| Inharmonicity ×2 | +0.59% | +6.13% | +5.07% | +0.85% |

The five bass keys E1, A1, E♭2, E2 and G2 all improved at pp with
either a heavier hammer (−8.77% mean error) or a lighter wire group
(−9.35%). Both raise the hammer-to-string mass ratio. Both made mf
and ff worse on average in the same register. This subgroup was
examined after seeing the individual changes. A shared, physically
constrained bass scale and the mapping from dynamics to strike
speed deserve investigation before changing that ratio.

Soft A3 had high mono attack error (0.82713). C4 showed the opposite
pattern, with attack error 0.23786 and sustain error 0.44011.
Soft E6 also had substantially higher sustain error (0.61905) than
attack error (0.28236). A single adjustment to the hammer would have
to address quite different problems.

### Can training select a better geometry?

For each fold and key, take the lowest training cost among the
unchanged reference and all twelve probes, with ties going to the
reference. Use both solvers together. The original training objective
and the held-out evaluation metric differ, so compare the changes
within each column.

| Withheld | Training cost change | Held-out error change |
|---|---:|---:|
| pp | −2.12% | +0.32% |
| mf | −3.28% | +1.78% |
| ff | −2.24% | +2.40% |

Giving the fit more independent choices per key hurt prediction
at every dynamic. The most useful D7 follow-up is to distinguish
the low attack from the pitched string response and constrain unison
beating from the two training recordings. The held recording must
remain outside both decisions.

## Controlled measurements

The [joint mechanical refinement](contact-validation.md) is the
research reference. The combined stereo-aware fit remains available
through `-contact-both`. The two six-key panels retain their own boards.
Each fold withholds one dynamic everywhere, including the 81-key
stiffness calculation. The other two recordings calibrate each key.
The study uses all 36 held recordings and both solvers.

After fitting, change one quantity at a time in the same model for
the two training strikes and the held strike. Hold the board, bridge
load, wire count, detuning, loss coefficients and launch speeds fixed.
All offsets are sensitivity tests. They do not establish measured
construction tolerances.

| Quantity | Lower probe | Upper probe |
|---|---:|---:|
| Effective hammer mass | ×0.75 | ×1.25 |
| Total effective vibrating mass of the wire group | ×0.75 | ×1.25 |
| Felt stiffness coefficient | ×0.5 | ×2 |
| Strike position as fraction of speaking length | −0.025 | +0.025 |
| Contact width as fraction of speaking length | 0 | 0.024 |
| String inharmonicity coefficient | ×0.5 | ×2 |

The mass tests keep the fitted pitch. They measure sensitivity to
effective inertia and impedance. String length, tension and linear
density are not independently identified. A width endpoint can equal
the fitted value. Changing position or stiffness may go outside the
original fitting grid.

The numerical traces contain 936 observations across 12 keys,
three held dynamics, two solvers and 13 settings. The reduction
checks the input hash, board reports, training costs and all 72
reference predictions against the archived joint fits at logged
precision. It also checks hammer impulse against the change in
momentum. The combined metric averages the mono and microphone-power
views. A separate treble diagnostic uses microphone power in a
±60 Hz band around each fitted fundamental. The 213 and 341 ms
frames were inspected after seeing D7's envelope.

## Reproduce

The first command reads the archived table using the Python standard
library. The full run requires the Iowa recordings, FFmpeg and NumPy.
For a split cache, append the central cache directory after the AIFF
directory on both prediction commands. Use a fresh scratch directory
for the frame spectra and reduced table.

```sh
study=internal/study/prediction
python3 -B "$study/contact_geometry.py"
work=$(mktemp -d)
go build -o "$work/prediction" "./$study"
"$work/prediction" -contact-geometry -steinway "$IOWA_DIR" > "$work/original.jsonl" 2> "$work/original.log"
"$work/prediction" -contact-geometry -contact-validation -steinway "$IOWA_DIR" > "$work/fresh.jsonl" 2> "$work/fresh.log"
python3 -B "$study/contact_geometry.py" --work "$work" --iowa "$IOWA_DIR"
go test -count=1 "./$study/..."
```

[Physical probes](../../internal/study/prediction/physical/geometry.go) ·
[Calibration](../../internal/study/prediction/geometry.go) ·
[Analysis](../../internal/study/prediction/contact_geometry.py) ·
[Measurements](../../internal/study/prediction/contact-geometry.csv)
