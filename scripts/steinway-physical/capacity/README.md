# How much does model size buy?

**Keep 144 Modal modes for fidelity.** The 96-mode refit used 29% less thread
CPU in a 12-note test and came close on withheld strikes. It could be useful
where CPU is scarce. **Favor 24 DWG excitation orders as the first bass
experiment.** More orders helped only some keys. These are separate studies
on different instruments, so their absolute scores cannot rank the engines.

## Modal on Meta Upright

I independently refitted 48, 96 and 144 modes from the same recordings with
12 coordinate sweeps per fit. Each size got its own pole search, amplitudes
and alignment. A smaller fit needs fewer operations per sweep. The comparison
holds sweep count constant, with no treble-specific passes, polishing or
selection across runs. These are experimental fits. Truncating a shipped
144-mode bank would yield different results.

The 14 MIDI notes span A0–C8. Each has three training recordings. Below C7,
layers 1, 3 and 4 map to velocities 32, 80 and 127. I set aside layer 2 and
tested the interpolated strike at **56**, assuming a midpoint between 32
and 80 because the layer number gives only an ordering. On MIDI 102 and 108
the normal training set uses layer 2 in place of the noisy layer 1. Those
two keys have training scores only. Each source pitch was recorded directly.
This tests unseen velocity layers on known keys.

| MIDI keys | Training spectrum 48 / 96 / 144 | Withheld spectrum 48 / 96 / 144 |
|---|---:|---:|
| 21, 30, 39, 47 | 0.0822 / 0.0482 / 0.0400 | 0.1167 / 0.0977 / 0.0950 |
| 48, 60, 72, 83 | 0.1071 / 0.0827 / 0.0692 | 0.1128 / 0.1068 / 0.1022 |
| 84, 88, 92, 95, 102, 108 | 0.1645 / 0.1472 / 0.1371 | 0.1138 / 0.1070 / 0.1047 |
| All 42 training and 12 withheld strikes | 0.1246 / 0.1005 / 0.0900 | 0.1145 / 0.1039 / 0.1006 |

| Modes | Withheld attack | Withheld 1–2 s error, dB | Median thread CPU ms per second |
|---:|---:|---:|---:|
| 48 | 0.1482 | 0.714 | 372 |
| 96 | 0.1045 | 0.690 | 535 |
| 144 | 0.0976 | 0.721 | 749 |

Going from 48 to 96 improved all 12 withheld spectra. Going from 96 to
144 improved 11, with the remaining difference below 0.0001 at MIDI 30.
All 12 attacks improved at each increase. Only four late levels improved
at the last increase. The training late-level errors averaged 3.96, 4.61
and 4.56 dB respectively. They include extreme treble outliers above 30 dB
on MIDI 102 and 108 where there is no held-out check. Extra poles alone
do not resolve this decay mismatch. Four withheld strikes per register
are too few to settle a mode budget for an entire piano.

The [scorer](score.py) matches the [original metric](../dwg/main.go.in).
It normalizes each strike to unit first-200-ms RMS, then averages relative
linear FFT magnitude errors below 12 kHz over two seconds at 48 kHz. It
uses 4096-sample Hann frames, 50% overlap and a 0.003 reference energy
floor. Attack uses just the first two frames. Late error is absolute dB
difference from 1 to 2 s after normalization. Lower is better throughout.
The measurement discards overall level differences.

The [native playback test](capacity_test.go.in) swept velocities 1–127 for
every fit on a single-key instrument at 44.1 and 48 kHz. All 10,668 strikes
passed with at least 0.083 dB between adjacent velocities and under 0.00004
dB anchor error at 48 kHz. For timing, the engine loaded all 88 keys at
each mode count. It replaced the 14 measured keys with their refits and
used the standard bank prefix elsewhere. It struck the same 12 keys below
C7 together at velocity 80, warmed up for 24 blocks, and processed one
second at 48 kHz in 128-frame blocks. The timings are Linux user plus
system time on the locked rendering thread, excluding note setup. The
test discards one warmup, rotates the order and reports the median of
nine trials. Host was an AMD Ryzen 5 4600H with AVX2. These figures
describe this machine under concurrent load. They do not measure plugin
deadline misses or end-to-end host load.

## DWG on Kawai Grand

I compared the existing [paired measurements](../../kawai-dwg/results/selection.csv)
for each of the 27 bass keys, A0–B2, averaging three velocities per key.
These are fits to training strikes, including transposed sources. The
[study](../../kawai-dwg/README.md) compares its original calibration to
the isolated order experiments. The 12-order baseline also has a different
optimization history, so a change in order count may not explain all of
the improvement.

| Stage | Spectrum | Attack | Late error, dB | Keys with better spectrum than preceding stage |
|---|---:|---:|---:|---:|
| Original 12 | 0.25415 | 0.31881 | 0.175 | — |
| Test 24 | 0.17613 | 0.25310 | 0.182 | 27/27 |
| Test 48 | 0.17247 | 0.23207 | 0.195 | 13/27 |

The 24-order pass also improved all 27 attacks. The 48-order pass improved
14 attacks and the median change in spectral error was a slight increase
of 0.00002. A lower mean hides how unevenly the extra orders help.
The DWG data lack independent withheld strikes and paired CPU timings.

## Reproduce

Use Linux with Go, GNU tools, FFmpeg and Python 3.10+ with NumPy. Set
`META` to the directory containing the extracted
[Meta Piano v1.0.0](https://github.com/facebookincubator/Meta-open-sound/releases/tag/meta-piano-v1.0.0)
CC0 files named like `INSPiano_Vel01_A0_01.wav`. From the repository root run

```sh
META=/path/to/meta/wavs bash scripts/steinway-physical/capacity/run.sh
```

[run.sh](run.sh) uses disposable archives of `e3c02ff` for the fitter and
`7075db1` for native playback. Set `PYTHON` for the NumPy interpreter.
The printed scratch directory under the home cache contains fits, render
logs and per-strike `errors.csv`. No production files are written. The
recorded run reused the prepared training WAVs and fitter from the original
Meta study. I checked the reproduction path against all 42 training WAVs,
the solver sources and the 144-mode A0 fit. Each comparison was byte exact.
