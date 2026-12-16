# Shared velocity curves on measured triads

**Preserve reliable key-to-key differences in level.** In this study,
a pitch trend alone lost most of the benefit of the per-key correction.
Restoring 80% of the local variation recovered much of it. The comparison
covers dynamics and harmonic balance on six keys per piano. It leaves
pitch, stiffness and mode placement unchanged.

## Chords excluded from fitting

Median relative spectral error on 40 acoustic chords. The last column
counts cases where the local correction beat the original fixed levels.

| Piano | Model | Base | Shared | Local | Per-key | Local wins vs base |
|---|---|---:|---:|---:|---:|---:|
| Disklavier | Modal | 0.3175 | 0.2948 | 0.1647 | 0.1576 | 14/14 |
| Disklavier | DWG | 0.4565 | 0.4379 | 0.3366 | 0.3261 | 14/14 |
| Yamaha U3AS | Modal | 0.4313 | 0.4492 | 0.2886 | 0.2853 | 10/10 |
| Yamaha U3AS | DWG | 0.4761 | 0.4834 | 0.3519 | 0.3536 | 10/10 |
| Schimmel | Modal | 0.3390 | 0.3564 | 0.3469 | 0.3535 | 7/16 |
| Schimmel | DWG | 0.3797 | 0.3910 | 0.3777 | 0.3848 | 9/16 |

On the Yamaha U3AS, the shared trend alone increased median error in
both models. The two methods retaining local differences were close.
On the Schimmel, small and conflicting changes give little reason
to replace the original calibration.

Across 18,288 new strikes at 44.1 and 48 kHz, first-200-ms RMS rose
strictly with velocity for all keys, with minimum step 0.1143 dB.
Maximum absolute deviation from target stayed under 0.00019 dB and
peak sample magnitude under 0.471. The four synthetic checks cover
pitch and velocity interaction, local shrinkage, monotone levels and
independence from overall gain when measuring balance.

## Held-out velocities

On the eight Disklavier triads played at velocities 40, 50, 70 and 80,
both models ranked the per-key correction first, ahead of the local
correction on every chord. Local beat shared on every chord. Each row
reports the median across the eight chords or their 24 constituent
single notes. Lower is closer.

| Measure | Model | Base | Shared | Local | Per-key |
|---|---|---:|---:|---:|---:|
| Chord spectral error | Modal | 0.3108 | 0.2909 | 0.1617 | 0.1576 |
| Chord spectral error | DWG | 0.4438 | 0.4274 | 0.3216 | 0.3115 |
| Solo spectral error | Modal | 0.0839 | 0.0837 | 0.0837 | 0.0838 |
| Solo spectral error | DWG | 0.3050 | 0.3002 | 0.2987 | 0.2988 |
| Solo brightness error, dB | Modal | 0.452 | 0.314 | 0.332 | 0.346 |
| Solo brightness error, dB | DWG | 5.460 | 4.224 | 2.405 | 1.934 |
| Solo balance error, dB | Modal | 2.087 | 1.643 | 0.380 | 0.103 |
| Solo balance error, dB | DWG | 2.088 | 1.642 | 0.379 | 0.103 |

Balance is the absolute error of each solo's first 200 ms RMS in dB
after removing the mean dB of the three solos for that voicing and
velocity. Brightness is absolute error in 2.2–12 kHz energy over the
first 300 ms after attack-level matching. The spectral score compares
magnitudes over 1.5 s with one level adjustment for the whole signal.
The tiny differences between local and per-key solo spectral scores
would obscure the much larger differences in how those notes balance
in a chord. For the controlled recordings, preserving the measured
levels is the better choice.

## What the comparison tests

The [six-key acoustic fits](RESULTS.md) use the same three level targets
on every key. The [first dynamics study](DYNAMICS.md) restored level and
timbre from each key's calibration strikes. Here we test whether these
corrections transfer across keys. Four settings share the same underlying
poles and waveguides, three calibration strikes per key, velocity mapping,
coupling, resonance and dry renderer.

- **Base** keeps the original fixed levels.
- **Per-key** uses the first dynamics study. Its Disklavier levels are
  independent. Human recordings already use a common slope and uncertain
  offsets because their velocity labels do not match across keys.
- **Shared** fits each log RMS anchor and each log band correction as an
  affine function of MIDI pitch per instrument. This lets the pitch trend
  vary with velocity. Every key keeps its own underlying timbre. We pool
  the required correction to that timbre.
- **Local** adds 80% of each key's departure from the shared prediction.
  This is the least-squares solution for a local offset with a quadratic
  penalty of 0.25 times the squared offset. The penalty was fixed before
  evaluation.

[The fit](../../internal/study/pnc/hierarchy.go) uses six iteratively reweighted least-squares
steps with a Huber threshold of 0.35 natural log amplitude (about 3 dB).
A single line per anchor makes sense for the two sparse triads. Six keys
cannot identify full keyboard scale breaks. For human takes we start from
the same confidence-adjusted level anchors as the per-key method.
Log levels have a minimum anchor gap of 0.02 and use monotone cubic
interpolation. Below MIDI velocity 32 the amplitude decreases linearly
toward zero. All keys share one overall gain normalization per instrument.

Timbre uses the first 200 ms, with 12 pitch-relative bands and a −35 dB
power floor. Each model gets its own log amplitude corrections. We add
them to its rendered anchors and interpolate the corrected log amplitudes
across velocity. The existing note-on overlay applies 80% of the log
difference from the original render at each velocity, bounded to
0.5–2 times amplitude. That saturation and the final two-rate level
normalization are identical to the per-key experiment. Local shrinkage
acts separately on the fitted anchor residuals.

The [evaluation](../../internal/study/pnc/hierarchy.go) uses the same held-out recordings
as the earlier study. None of their audio enters the fit. This is an
exploratory comparison on a previously examined set. It tests unseen
chords and velocities on measured keys. It cannot establish performance
on new keys or new pianos. Velocity-controlled singles are available
only for the Disklavier. For the other two pianos the human velocity
labels are estimates and the anchor timbres are assigned by relative
layer.

## Reproduction

From this directory, after [the dynamics run](DYNAMICS.md#reproduction),
keep the same cache directory in `D`. The script
creates a fresh directory under `~/.cache` and prints its path. It reads
the earlier unmodified renders, calibrated comparison, first attack
sweeps and compiled Go overlay. It writes the two new sets of sparse
banks, their rendered measurements, sweeps and per-example CSV scores
only in the fresh directory.

```bash
go test ../../internal/study/pnc
bash hierarchy.sh
```

Recordings adapted from Riccardo Simionato's
[PianoNotesCollection](https://doi.org/10.5281/zenodo.7620389) under
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). The original
study filtered, trimmed and level-matched the excerpts for analysis
and synthesis.
