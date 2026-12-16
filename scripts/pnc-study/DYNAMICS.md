# Per-key dynamics and velocity-dependent timbre

[Open the listening comparison](../../out/pnc-dynamics/listen.html) in a browser.
Select Disklavier, the upper A-minor chord, and velocity 50. Use 1 for the
recording, 2 and 3 for Modal, or 4 and 5 for DWG. Each chord is matched over
the first 200 ms, preserving the relative levels of its notes.

## Chord results

The table shows median relative spectral error over 1.5 s on the 40 acoustic
chords excluded from fitting. Lower is closer. The middle column estimates
the effect of changing just the levels by summing original solo renders
scaled to their calibrated attack RMS. The outer columns use actual
simultaneous model strikes with the same coupling and resonance settings.

| Piano | Model | Original | Levels only, solo sum | Calibrated | Improved |
|---|---|---:|---:|---:|---:|
| Disklavier | Modal | 0.3175 | 0.1583 | 0.1576 | 14/14 |
| Disklavier | DWG | 0.4565 | 0.3277 | 0.3261 | 14/14 |
| Yamaha U3AS | Modal | 0.4313 | 0.2880 | 0.2853 | 10/10 |
| Yamaha U3AS | DWG | 0.4761 | 0.3582 | 0.3536 | 10/10 |
| Schimmel | Modal | 0.3390 | 0.3539 | 0.3535 | 7/16 |
| Schimmel | DWG | 0.3797 | 0.3914 | 0.3848 | 8/16 |

Most of the chord improvement came from restoring the balance between keys.
On the eight Disklavier chords at velocities 40, 50, 70 and 80, absent from
the calibration strikes, the median fell from 0.3108 to 0.1576 for Modal
and from 0.4438 to 0.3115 for DWG. Both improved on all eight.

The timbre adjustment had a more specific effect. On the 24 withheld
Disklavier single notes, after matching overall attack levels, DWG median
absolute error in 2.2–12 kHz attack energy fell from 5.46 to 1.93 dB.
Its median spectral error fell from 0.3050 to 0.2988. Modal was already
close in that band, moving from 0.45 to 0.35 dB, with overall spectral
error nearly unchanged at 0.0839 versus 0.0838.

**Keep the original Schimmel calibration.** Its attack balance and
brightness were worse in aggregate. The level-only estimate already shows
the regression. Just two of the sixteen Schimmel chords have isolated
strikes within five velocity units on all three keys. Additional controlled
recordings would help distinguish input uncertainty from key balance.
The experimental coefficients are included for inspection.

## Implementation and limits

The [original study](README.md) provides the recordings, anchor selection,
metrics and instrument mapping. These are exploratory comparisons on the
same evaluation set that motivated the method. No chord audio was used
to estimate the coefficients. Six measured keys per piano limit the
conclusions to the two tested voicings.

* Disklavier uses monotone cubic interpolation through the log RMS of three
  strikes per key at recorded velocities 30, 60 and 90. These map to
  engine velocities 32, 80 and 127. Human instruments use a shared median
  log-amplitude slope and per-key offsets weighted by velocity coverage
  and consistency. Below 32 the target level falls linearly toward silence.
* Each anchor supplies a distribution of attack energy across twelve
  harmonic bands below 12 kHz. Interpolated log power is compared to the
  original engine at every velocity. The correction applies 80% of the
  log-amplitude difference, with a −35 dB power floor and multipliers
  limited to 0.5–2. The last band includes higher orders.
* The Go overlay applies those multipliers when exciting the existing Modal
  poles or DWG spatial force components. A second offline pass measures the
  resulting attack RMS and sets the gain separately for 44.1 and 48 kHz.
  Each key uses a 128 × 12 float32 band table and two 128-entry gain
  tables, about 7 KiB per model. The correction adds no per-sample processing.
* Every one of 9,144 final strikes was checked over its first 200 ms.
  The smallest adjacent increase was 0.1154 dB, maximum absolute level
  error was below 0.00014 dB, and the maximum absolute sample was 0.419
  or less. These checks cover MIDI 1–127 at both sample rates.
* These sparse study banks require the overlay. The standard loader does
  not implement the extra Dynamics field. No shipped presets, engine code,
  plugin binaries or website assets were changed.

## Reproduction

From this directory, after running the original study with the same cache
directory and Python environment, run the following commands. The script
writes to a separate dynamics directory inside the cache. It reuses the
pinned engine, targets and original renders. The overlay and its test
renderer are built in the cache.

```bash
python3 -m unittest test_alignment test_dynamics
bash dynamics.sh
```

[Chord scores](../../out/pnc-dynamics/chords.csv) · [Single-note scores](../../out/pnc-dynamics/singles.csv) · [Velocity checks and banks](../../out/pnc-dynamics/)

Recordings adapted from Riccardo Simionato’s [PianoNotesCollection](https://doi.org/10.5281/zenodo.7620389)
under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). Excerpts were
filtered, trimmed, resampled, level-matched and used to fit synthesis parameters.
