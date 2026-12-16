# Yamaha Disklavier MX100A · experimental Modal reconstruction

**[Long decay results](long-decay.md)** · [Compare the two latest fits](../../../out/mx100a-decay/index.html)

**[Revised fit and results](continuous.md)** · [Listen to the matched A/B comparison](../../../out/mx100a-comparison/index.html)

## Original reconstruction

[Listen to the dry Prelude](../../../out/mx100a-modal.mp3) · [88-key coefficients](modal.json.gz) · [Validation strikes](validation.csv)

**[Follow-up investigation](investigation.md)** · The six measured notes fade much faster than their neighbors during held playback.

Six pitches constrain the sound in the middle register. The other 82
use adapted Meta Upright resonances. On five pianos where we could check
the missing pitches, adaptation reduced mean spectral error by 3.0% and
decay error by 7.9% relative to playing the donor unchanged. The remaining
spectral error was about 14 times that of fitting each key directly.
There are no MX100A recordings to score the missing keys against.

## What comes from the Disklavier

A3, C4, E4, A4, C5 and E5 keep their measured pole frequencies, damping
and phase relationships. The three recorded strikes at velocities 30, 60
and 90 map to the engine anchors 32, 80 and 127. We fold the [dynamics
study](../DYNAMICS.md) band gains into these anchor weights. Intermediate
velocities use the regular Modal interpolation. The measured level curves
are preserved up to one common gain.

For each missing key, we take each reference piano's attack energy in six
pitch-relative bands and its level loss from 0–200 to 600–800 ms. We offset
each feature by the median difference from the Disklavier on the six known
keys, separately per strike layer. The median of the five predictions gives
a target for that key. The only other upright, Meta, supplies the 144 poles
including tuning, beating and inharmonicity. We change their excitation
by up to 5 dB per band and scale decay rates by 0.75–1.30. The correction
weakens with distance from a measured key. Those bounds are design choices.

Missing keys use the median Disklavier velocity curve with half of Meta's
smoothed register variation in dB. We cannot infer individual key balance,
bass string transitions or the treble tuning of this Disklavier from two
triads. Listen for changes where the six measured keys meet their neighbors.

## How well did six keys predict the other five instruments?

Each row hides the target piano except for the same six pitches. The other
four pianos supply predictions. With no second upright for a held-out Meta,
we use the closest donor by mean absolute six-key feature distance for all
five tests. This measures transfer across instruments, without directly
testing the choice of another upright for the MX100A. The full fit column
uses the withheld recordings for fitting and shows the attainable error.

| Target | Donor | Scored keys | Unchanged | Adapted | Full fit |
|---|---|---:|---:|---:|---:|
| Steinway B | Meta | 82 | 0.570 | 0.590 | 0.037 |
| Yamaha C5 | Yamaha C3 | 70 | 0.537 | 0.533 | 0.049 |
| Yamaha C3 | Yamaha C5 | 70 | 0.643 | 0.626 | 0.040 |
| Kawai Grand | Meta | 76 | 0.671 | 0.626 | 0.041 |
| Meta Upright | Steinway B | 82 | 0.526 | 0.482 | 0.043 |

We excluded any key sharing a source recording with an observed key in
any layer. The remaining 380 keys include transposed siblings, so the
1,140 strikes are correlated. Each strike has equal weight. Spectral error
is the relative L2 distance of third-octave magnitudes from 20 Hz to 12 kHz
in five 200 ms windows, after matching initial RMS. Decay error is the
absolute difference in level loss in dB. Lower is better. These tests
exclude loudness balance, later tails and unseen velocities.

| Subset | Strikes | Spectrum, donor → adapted | Decay in dB, donor → adapted |
|---|---:|---:|---:|
| A0–B2 | 405 | 0.629 → 0.612 | 2.46 → 2.24 |
| C3–B5 | 360 | 0.525 → 0.496 | 4.69 → 4.15 |
| C6–C8 | 375 | 0.605 → 0.596 | 7.40 → 7.01 |
| Velocity 32 | 380 | 0.628 → 0.616 | 5.44 → 5.14 |
| Velocity 80 | 380 | 0.555 → 0.538 | 4.45 → 4.06 |
| Velocity 127 | 380 | 0.580 → 0.556 | 4.48 → 4.05 |

## Playback checks and reproduction

Isolated 200 ms RMS rose at every velocity step across 22,352 strikes
at 44.1 and 48 kHz. Minimum rise was 0.115 dB, maximum deviation from
the designed curve was below 0.00022 dB and peak was below 0.326.
The full keyboard test loads all keys together, checks each at velocity
127 and plays the existing 40-second Prelude with sustain. Run from the
repository root with Go and FFmpeg. Supply a fresh MP3 destination.

```bash
s=scripts/pnc-study/mx100a
bash "$s/listen.sh" "$s/modal.json.gz" out/mx100a-modal.mp3
```

For offline fitting, use the earlier
[Disk2 inputs](../README.md) under out/pnc-study and out/pnc-dynamics,
and the [five prepared libraries](../../steinway-physical/full-range/README.md).
In an empty system scratch directory D, copy sources.json and link each
listed middle (48–83) and outer directory to the appropriate prepared
mono 48 kHz PCM16 files named I60-0.wav etc. The roots arrays identify
the original MIDI recording for each layer. Only six middle keys are
needed for mx100a. Outputs stay in D.

```bash
. scripts/studies.sh "$D"
bash scripts/steinway-physical/globalfit/build.sh "$D"
"$STUDIES" mx100a fit "$D" validate
"$STUDIES" mx100a fit "$D" build
```

Adapted from Riccardo Simionato's [PianoNotesCollection v1](https://doi.org/10.5281/zenodo.7620389),
University of Oslo, 2023, [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/),
and Meta Piano v1.0.0 (CC0). See the linked five-library report for
the other recordings, credits and preprocessing.
