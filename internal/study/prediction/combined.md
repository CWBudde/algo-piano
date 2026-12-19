# Tuning a physical key with balanced spectra and constrained stiffness

## What the recording controls

Each calibration estimates a single set of mechanical parameters per key
from three training strikes and a common radiation response for six keys.
It predicts a fourth strike at an unseen velocity. The four folds represent
separate calibrations for validation. A player would use one calibration
at all velocities.

The [combined refinement](physical/independent.go) starts from the same
sequential fit as the [individual tests](independent.md). It uses the same
50/50 blend of magnitude and compressed band distances when updating the
key parameters and the shared board. It also bounds contact stiffness to
within a factor of √2 of the smoothed 84-key trend during both passes.
The same velocity is withheld from every key, including those used for
the trend. MIDI 36, 59, 69 and 86 remain reserved. Stereo power is scored
only. No weights or bounds were selected on the combined results.

## What produces the sound

The [per-key model](physical/identify.go) contains strings, detuning, loss,
felt and hammer parameters and bridge coupling strength. It has no training
audio, layer table or spectral objective. Both solvers receive the same
parameters. For each strike, [initial hammer speed](physical/bridge3.go)
is 4 × MIDI velocity / 127 in m/s. At each step the contact force depends
on hammer and string motion. Either a modal string or a dispersive waveguide
returns the wire motion to the hammer. The shared [board](physical/board3.go)
radiates the bridge signal. The spectral weights affect calibration only.

These are isolated strikes starting from rest. The velocity mapping is an
assumption, the board uses eight fixed resonance frequencies and fitted
weights, and the stiffness trend is an empirical constraint. This experiment
cannot identify unique construction or felt properties. Scores normalize
the first 200 ms, so they do not establish native loudness accuracy.

## Reproduction

Use the [pinned recording array](README.md) and original INSPiano stereo
WAV directory with FFmpeg on PATH. From the repository root run

```sh
go run ./internal/study/prediction -combined "$META_WAV_DIR" "$work/raw.npy" > "$work/combined.csv"
go run ./internal/study/prediction -independent "$META_WAV_DIR" "$work/raw.npy" > "$work/controls.csv"
```

[Combined results](combined.csv) and [controls](independent.csv) share
the same columns. Average over six keys, four assigned velocities and two
solvers. Both solvers use the same 24 reference takes.

## Results

Lower is better. Brightness is mean absolute error in the 2–12 kHz share
of attack energy. The last column is the signed E♭2 minus E2 difference
in brightness errors, averaged across velocities and solvers.

| Fit | Mono spectral error | 56 and 80 | 32 and 127 | Brightness (dB) | Bass gap (dB) |
| --- | ---: | ---: | ---: | ---: | ---: |
| Joint control | 0.40023 | 0.36826 | 0.43221 | 7.26 | +14.93 |
| Balanced | 0.39161 | 0.36908 | 0.41415 | 6.62 | +11.34 |
| Bounded stiffness | 0.39295 | 0.37036 | 0.41554 | 5.92 | +7.45 |
| Combined | 0.38841 | 0.36791 | 0.40891 | 6.01 | +7.23 |

| Held velocity | Control | Combined | E♭2 error (dB) | E2 error (dB) | Combined gap (dB) |
| --- | ---: | ---: | ---: | ---: | ---: |
| 32 | 0.43978 | 0.39645 | +7.88 | −2.98 | +10.86 |
| 56 | 0.36199 | 0.36184 | +15.18 | +5.96 | +9.22 |
| 80 | 0.37454 | 0.37399 | +13.46 | +4.73 | +8.73 |
| 127 | 0.42463 | 0.42138 | +0.50 | +0.40 | +0.10 |

The combined fit reduces mean spectral error by 2.95% against the joint
control and 0.82% against balanced weighting. It beats balanced weighting
on exactly 24 of 48 predictions. Its advantage over the control comes
mostly from velocity 32. The 0.09% gain on interior velocities is too
small to establish better interpolation on this panel. Both Modal
(0.39948 to 0.38662) and DWG (0.40099 to 0.39021) improve on average.
Removing E6 leaves a smaller gain over the control (0.37731 to 0.37227)
and a slight loss against balanced weighting (0.37198). Mean errors on E2
and B♭4 increase relative to the control.

The smaller bass gap reflects a large reduction in E♭2 error (+16.25 to
+9.25 dB) and some worsening on E2 (+1.32 to +2.03 dB). The mean absolute
paired gap is 7.28 dB. The two estimated stiffnesses stay within a factor
of 1.42 of each other across all folds. The residual at intermediate
velocities makes a separate moderator felt model worth investigating.
It does not establish that the moderator caused the discrepancy.

Use the combined fit as an experimental reference. Retain the single-change
controls, especially stiffness alone for absolute brightness. With one take
per cell, there is no estimate of take-to-take variation or listening
preference.

## Verification

Two combined runs reproduced all 48 prediction rows byte for byte, including
after separating mechanical parameters from training data. Rerunning the
individual tests reproduced all 192 previous rows exactly. All combined
stiffness estimates obeyed their bounds. A regression test compares velocity
73 against the direct contact solver and checks that its output differs
from a linear blend of velocities 56 and 90 in both solvers.
