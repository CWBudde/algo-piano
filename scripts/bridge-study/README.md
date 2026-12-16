# A shared passive bridge for fitted pianos

> See [the revised bridge](revision.md) for the current implementation,
> results and listening comparison. The study below describes commit
> `96ff263`. Use that revision to reproduce the original calibration.

Select DWG or Modal and choose **Physical · experimental** under Bridge.
The existing **Parallel** default at c58585f combines the older feedback
path, interval network and separate sympathetic receivers. **Uncoupled**
disables all three and the old unison loading. **Physical** starts from
Uncoupled, changes intrinsic losses and connects the live strings to a
common board. Compact, shipped banks, gates and plugin defaults are unchanged.

## Mechanics

This extends the [three-note prototype](../../docs/bridge-reference.md).
For the physical background see [Chabassier et al.](https://www.numdam.org/articles/10.1051/m2an/2013136/)
and the [DAGA waveguide termination model](https://pub.dega-akustik.de/DAGA_2016/data/articles/000537.pdf).
This is a reduced model in normalized energy coordinates. The board has
one shared attachment coordinate and eight complex modes. Their provisional
frequencies (91, 149, 263, 387, 529, 796, 1054, 1589 Hz) and amplitude T60s
(0.75, 0.64, 0.55, 0.42, 0.39, 0.32, 0.24, 0.18 seconds) come from that
prototype. Only the coupling scale and loss curve are fitted here.

At each sample the board rotates and decays. Let q be its real velocities
and x the string coordinates. The vector w projects x onto the bridge.
For u = wᵀx, N = wᵀw and eight modes the midpoint solution is

    motion = 2 (sum(q) + 8 u) / (1 + 8 N)
    x' = x − w motion
    q'ᵢ = qᵢ + 2 u − N motion

Motion equals sum(q + q') and the board increment is wᵀ(x + x').
Taking the dot product of each increment with the corresponding state
sum cancels the two energy changes. This identity covers the junction.
Propagation filters, damper contact, voice retirement and finite precision
are separate from the identity. The board advances through idle blocks.

DWG reads every active incident wave before reflection, then applies this
correction before dispersion and loss. Modal uses the real coordinates of
the fitted oscillators. Each string's output coefficients also distribute
the return, including unison weights. SIMD applies the same correction
at the input of the next rotation, with no extra propagation step.
All held, pedal-lifted and still ringing groups participate. Quiet damped
groups retire. The attachment weight varies as (220/f)^(1/4) times
sqrt(48000/sampleRate), with a further sqrt(2f/sampleRate) for Modal's
per-sample coordinates. These are modeling assumptions. Opening another
key changes the mechanical load and leaves existing weights intact.
The audible output uses the fitted string radiation including the
returned motion. There is no independent board microphone signal.
Room processing and the retrigger envelope remain outside the junction.

## Calibration and holdout

At 48 kHz, fit E3, E4 and E5 at velocity 80 against the prepared mono
recordings from the [full-range study](../steinway-physical/full-range/).
Use four strengths and six loss multipliers, interpolating their measured
scores to evaluate 36 pairs of endpoint multipliers at MIDI 36 and 84.
The engine linearly interpolates losses between those keys and clamps
outside them. Score the first two seconds after matching first-200-ms RMS.
Sum 20 times relative L2 distance of square-root STFT magnitudes, absolute
1–2 s RMS error in dB and half the first-20-ms level error in dB.
Add the absolute difference of endpoint factors and half the absolute
dB difference from the Parallel octave response at 1–1.25 s.
The latter is an audible target. Matched recordings with C3 held and
damped are still missing. No interval-specific terms run in synthesis.

The table reports actual withheld replays of MIDI 48, 55, 60, 67, 72 and
81 at velocities 32 and 127. C4 was used separately for transfer at 96.
Each pair gives Parallel then Physical. The measurements cover
generalization of this bridge fit. The original banks used these recordings.

| Model | Sound | Strength | Loss low/high | Spectral error | Late error dB | Attack error dB |
|---|---|---:|---:|---:|---:|---:|
| dwg | steinway | .0012|1.2/1.2 | 0.382 → 0.394 | 0.432 → 1.522 | 1.315 → 1.485 |
| modal | steinway | .0006|1/1 | 0.308 → 0.315 | 0.025 → 0.246 | 0.027 → 0.215 |
| dwg | salamander | .0012|1.2/1.2 | 0.316 → 0.325 | 0.683 → 2.079 | 1.743 → 1.917 |
| modal | salamander | .0006|1/1 | 0.244 → 0.248 | 0.740 → 1.068 | 0.019 → 0.102 |
| dwg | kawai-grand | .0012|1.5/.6 | 0.446 → 0.459 | 0.658 → 1.669 | 1.496 → 1.711 |
| modal | kawai-grand | .0006|1/1 | 0.378 → 0.383 | 0.002 → 0.334 | 0.046 → 0.174 |
| dwg | meta-upright | .0006|1.2/1.5 | 0.519 → 0.528 | 0.110 → 1.209 | 1.073 → 1.404 |
| modal | meta-upright | .0012|1/1 | 0.436 → 0.451 | 0.142 → 0.743 | 0.095 → 0.442 |
| dwg | yamaha-c3 | .0012|.8/1.5 | 0.335 → 0.346 | 0.159 → 1.574 | 2.731 → 2.668 |
| modal | yamaha-c3 | .0012|1/1 | 0.244 → 0.270 | 0.004 → 1.033 | 0.134 → 0.406 |

**Keep the experimental status.** Spectral and late errors rose for all
ten fits. Before matching, first-200-ms RMS moved by more than 0.25 dB
relative to Parallel for 24/60 DWG and 25/60 Modal strikes (maximum shifts
2.49 and 1.50 dB). The simple board puts a resonance unusually close to
C4. The present fit cannot identify a unique acoustic admittance.

## Checks

On Steinway at 48 kHz, strike C4 for 100 ms at 96. Subtract the solo
renders and measure 0.5–1.5 seconds after release. For the pre-struck
receiver, subtract a C3 control with the same silent C4 key motion.
DWG measured −60.9 dBFS and Modal −68.7 dBFS, within 0.01 dB between
silent and struck holds. Reverse transfer measured −61.5 and −68.3.
C♯4 gave −86.1 and −86.4. The fifth outranked the tritone for both.
Half pedal landed between the two release extremes.

With all 88 dampers lifted on Steinway at 44.1/48 kHz, first-to-last
one-second RMS fell by 68 dB (DWG) and about 120 dB (Modal) over 60 s.
On a Ryzen 5 4600H, 256-frame sustained callbacks at 48 kHz took 3.09 ms
DWG and 3.07 ms Modal, zero steady allocations. A separate scalar
return pass took about 9 ms for vector Modal, exceeding the 5.33 ms
deadline. The fused implementation passed the same transfer tests as
pure Go. Measurements are hardware and load dependent.

## Reproduce from the repository root

Use fresh temporary directories and NumPy. Pass prepared recording
directories in Steinway, Salamander, Kawai, Meta, Yamaha C3 order. Each
uses I followed by MIDI key, dash, layer 0–2 and .wav.

```sh
d=$(mktemp -d)
mkdir "$d/fit" "$d/validation" "$d/audio"
go test ./piano -run TestPassive -v
go test -tags purego ./piano -run TestPassive
go test ./piano -run '^$' -bench BenchmarkPassiveSustain -benchmem
PIANO_BOARD_DIR="$d/fit" PIANO_BOARD_VALIDATE="$d/validation" \
PIANO_BOARD_STRESS=1 PIANO_BOARD_LISTEN="$d/audio" \
  go test ./piano -run '^TestBoard(Study|Validation|Pedal|Examples)$' -parallel 4 -v
for set in fit validation; do
  python3 scripts/bridge-study/score.py "$d/$set" "$steinway" "$c5" "$kawai" "$meta" "$c3"
done
python3 scripts/bridge-study/listen.py "$d/audio" out/bridge-study
```

Open out/bridge-study/index.html for dry mono comparisons. Matching
uses RMS over the entire clip except for the octave test, where only
the initial tap determines gain. The prelude uses the existing full
keyboard event list in scripts/kawai-dwg/listen.
