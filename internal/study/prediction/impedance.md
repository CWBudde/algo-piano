# Steinway B – a shared bridge load across neighboring treble keys

## Question and setup

Can a passive response shared along the bridge predict held-out velocities
as well as individual bridge fits? Use MIDI 85 and 87–92 (D♭6 through
A♭6 with reserved D6 excluded). Require three modeled strings per key,
with zero hammer clearances. Refit the common radiation path on this
seven-key panel. Compare E6 within this run since the shared board was
previously calibrated on a different group of keys.

* **Bounded** repeats [bounded joint refinement](beats.md) with one
  independent bridge strength per key and a fixed 1200 Hz pole setting.
* **Shared** freezes the same pitches, wire participation, hammer,
  damping and board. Replace seven strengths with three anchor values
  at MIDI 85, 88 and 92, linearly interpolated in key position. Fit one
  common pole setting. All keys use the same normalized port law.

Withhold one recorded dynamic across the keyboard per fold. Search all
648 profiles with anchor gains 0, 0.5, 1, 2, 3 or 4 and pole settings
600, 1200 or 2400 Hz. Sum the first-second spectral loss over keys,
weighting both training dynamics, solvers and microphone views equally.
Cache repeated local gains. No dip scores or withheld strikes select
parameters. This tests velocity prediction, not prediction of an unseen
key. The shared fit inherits the independently calibrated wire settings.

## Physical interpretation

The [bridge port](physical/bridge3.go) feeds back the common component
of the wire motion. For pole coefficient a = exp(−2πf/fs), the correction
before scaling has transfer function

    −(1−a)(1+z⁻¹)/(1−az⁻¹) = −2 / (1 + s (1+a)/(1−a))
    s = (1−z⁻¹)/(1+z⁻¹)

This gives a normalized mass and damper mobility, the reciprocal of
impedance. Nonnegative gain and a positive time constant keep the load
passive. The existing dimension cap bounds the reflection mix, and
the same normalized weights drive and receive it. Zero gain means no
bridge correction. Strength uses the existing solver normalization.
The [profile](physical/impedance.go) describes a driving-point response.
It neither estimates absolute mechanical impedance in SI units nor
transfers energy between notes. Each simulated strike starts from rest.

## Reproduction

Run from the root with FFmpeg and [Iowa recordings](steinway.md).
Append the optional central cache path after the input directory if needed.

```sh
work=$(mktemp -d)
go run ./internal/study/prediction -impedance -steinway "$IOWA_DIR" > "$work/frames.csv" 2> "$work/settings"
python3 internal/study/prediction/treble_summary.py "$work/frames.csv" "$work/settings" > "$work/impedance.csv"
```

[Held-out measurements](impedance.csv) · [Calibration settings](impedance.log.txt)

## Results

Held-out sustain errors averaged over three dynamics and both solvers.
Each pair gives mono / channel-power error. Lower is better.

| Key | Bounded | Shared |
|---|---:|---:|
| D♭6 | 0.4104 / 0.4164 | 0.4030 / 0.4190 |
| E♭6 | 0.3926 / 0.3842 | 0.4468 / 0.4366 |
| E6 | 0.3143 / 0.2609 | 0.3056 / 0.2683 |
| F6 | 0.7255 / 0.5188 | 0.7899 / 0.5603 |
| G♭6 | 0.6572 / 0.4648 | 0.6865 / 0.4980 |
| G6 | 0.6790 / 0.6188 | 0.6384 / 0.6095 |
| A♭6 | 0.6294 / 0.6360 | 0.6287 / 0.6350 |
| Mean | 0.5440 / 0.4714 | 0.5570 / 0.4895 |

The shared fit increased mean errors by 2.4% and 3.8%. Both solvers
regressed on both measures. Mean mono attack error rose from 0.4232 to
0.4250. For each of the first and second fundamental minima both searches
matched 38 of 42 eligible predictions. All misses were on E♭6. Among
matches the mean first and second timing errors rose from 44 and 143 ms
to 47 and 148 ms. E6 retained both dips across every prediction.

| Withheld | Pole setting | D♭6 | E6 | A♭6 |
|---|---:|---:|---:|---:|
| pp | 1200 Hz | 2 | 4 | 0 |
| mf | 1200 Hz | 1 | 4 | 2 |
| ff | 600 Hz | 1 | 4 | 0 |

All shared fits reached the E6 gain ceiling. In the independent fits,
F6 chose 4 on every fold and neighboring G♭6 chose 0–0.625. The smooth
profile cannot reproduce that step. This could reflect local resonances
or compensation for other model errors. Fitted strengths alone cannot
distinguish them. The comparison also changes the available pole settings
and freezes tuning optimized for individual strengths. It tests this
particular replacement, not the general idea of a shared physical bridge.

Keep bounded fitting as the reference. A useful next test would share
a passive resonant mode with position-dependent participation, checking
whether it can explain the F6 to G♭6 contrast across dynamics.
