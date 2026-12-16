# How small can the Compact Rhodes be?

**Keep 12 oscillators.** For the best balance in this study, retain 1,024
complex envelope points per strike and refit the diffuse sound with 32
bands. The result uses 352 KiB in the original JSON format or 118 KiB in
the selected binary format. At 68 KiB, the 512-point version still
beats the original on sustained spectral agreement, with a small attack
penalty. The [web bank](../../internal/compact/rhodes.bin.gz) now uses the
`joint32_half` fit with three velocity layers.

[All 34 configurations and metrics](compact-rhodes.csv) ·
[Original Compact fitting method](../../web/README.md#compact)

## Where to spend the space

All error columns are percentages and lower is better. “Held out” measures
intermediate velocities on recordings excluded from the three-layer fits.
It is a different task from matching the fitted strikes. No listening
preference is implied.

| Oscillators | Points per strike | Noise bands | Format | KiB | Spectrum | Attack | Held out |
|---:|---:|---:|---|---:|---:|---:|---:|
| 12 | 1,024 | 128 | JSON | 504.6 | 2.234 | 5.332 | 13.220 |
| 8 | 1,024 | 128 | JSON | 503.1 | 2.919 | 6.342 | 13.216 |
| 24 | 1,024 | 128 | JSON | 508.7 | 2.139 | 5.150 | 13.225 |
| 12 | 2,048 | 128 | JSON | 788.2 | 2.066 | 4.770 | 13.193 |
| 24 | 2,048 | 128 | JSON | 793.0 | 1.958 | 4.553 | 13.197 |
| 12 | 1,024 | 128 | Binary | 144.1 | 2.232 | 5.333 | 13.219 |
| 12 | 1,024 | 32 | JSON | 352.4 | 1.867 | 5.209 | 13.097 |
| 12 | 256 | 32 | Binary | 41.9 | 2.206 | 6.093 | 13.116 |
| 12 | 512 | 32 | Binary | 68.1 | 1.977 | 5.543 | 13.108 |
| 12 | 768 | 32 | Binary | 93.2 | 1.925 | 5.392 | 13.104 |
| 12 | 1,024 | 32 | Binary | 117.7 | 1.867 | 5.209 | 13.098 |
| 12 | 2,048 | 32 | Binary | 213.3 | 1.652 | 4.632 | 13.070 |

At a fixed point budget, each additional carrier adds little storage.
It does add per-sample work. A six-note native render took 40.8 ms per
second of audio at 12 oscillators and 59.7 ms at 24. Doubling just the
points took 41.4 ms. The 32-band, 1,024-point binary fit took 37.6 ms
after decoding. These are medians of nine runs after warm-up, one Go
worker, 48 kHz, 128-frame blocks, MIDI 50/55/59/65/71/81 at velocity
104, rotating run order. All used the same temporary build with capacity
for 24 oscillators. These figures exclude loading and note-on and do
not predict browser callback deadlines.

## Can a formula replace the points?

For harmonic h, the experiment fitted one or two terms of the form

    smoothstep(t / 0.016) × A × exp(−λt − μ max(t − 3.5, 0)) × cos(2πft + φ)

The rise saturates at one. Each term has its own frequency, phase and
decay. A second term can produce beating and two decay slopes. The
hybrid adds a sparse complex correction on the original 12 carriers,
refined with three least-squares passes. The noise stayed unchanged.

| Method | Voice data saved | Spectrum | Attack | Waveform |
|---|---:|---:|---:|---:|
| Original envelopes | 0% | 2.234 | 5.332 | 3.180 |
| One term per harmonic | 58% | 10.918 | 22.727 | 21.001 |
| Two terms per harmonic | 56% | 6.803 | 20.948 | 13.308 |
| Two terms + 128 points | 48% | 2.725 | 5.439 | 3.908 |
| Two terms + 256 points | 39% | 2.318 | 5.122 | 3.290 |
| Plain 256 points, original noise | — | 2.527 | 6.151 | 3.612 |

Formula sizes compare matching gzip JSON voice fields only, excluding
keyboard mapping. The offline hybrid needs up to 24 damped tones plus
12 correction carriers and a new playback path. The exponential fit
started from the existing interpolated envelopes. This tests that
specific approximation, leaving other parameterizations open.

## What else helped?

* **Noise.** Simple geometric pooling from 128 to 32 bands gave 1.903%
  spectrum error. Accounting for the power already supplied by the
  harmonics reduced it to 1.867%. The conditional fit estimates diffuse
  power with eight damped updates on log spectral error, projects it onto
  15 time knots by least squares and caps low-frequency onset energy
  using the old fit. With 64 bands the result was 1.854%, for 52 KiB
  more than 32 in the JSON format. An alternating pass subtracted a
  fixed noise realization, refined harmonic envelopes, then refitted
  noise. It reached 1.853% and 5.139% attack error. That small gain
  depends on the noise realization.
* **Multiple starts.** Picking the best rendered legacy score per strike
  across three CMA-ES seeds moved the mean from 0.154239 to 0.154207,
  about 0.02%. The search still optimized only the nine diffuse gains.
* **Velocity layers.** Fitting the 12 additional strikes directly brought
  spectral error on them from 13.50% to 2.17% in a separate six-second,
  2,048-sample FFT test. That is training error. The extra voices cost
  about 50% in the JSON format before adding new velocity mapping.
  A separate test withheld the middle recording on five roots with all
  five dynamics. Using source velocity centers and polarity-aligned blends,
  the two three-layer choices scored 18.48% and 23.49%, versus 16.34%
  with four layers. The original three-layer bank includes the withheld
  recording, so neither three-layer choice is the shipping bank. The
  sample is too small to promise a gain on every key.

## Measurement details

The inputs were 24 mono strikes from Jeff Learman’s
[jRhodes3d](https://github.com/sfzinstruments/jlearman.jRhodes3d)
([CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)), three
strengths at MIDI 50, 55, 59, 62, 65, 71, 76 and 81. Six-second,
48 kHz fits used a 128-sample hop, 0.55 tail weight, diffuse gain
0.85, low onset gain 0.05, three harmonic refinement sweeps and 150
generations of separable CMA-ES using the prior experimental solver.
Each point stores a time index and a complex amplitude. The point budget
is shared across all harmonics. The baseline repacked byte-for-byte.

After matching first-200-ms RMS, spectrum error is 100 times the
Euclidean norm of the magnitude difference divided by the reference
magnitude norm. Use Hann windows with 50% overlap below 12 kHz,
4,096 samples over the first five seconds or 512 over the first 100 ms
for attack. Average per-strike ratios equally. Five seconds avoids the
padded endings on E5. Waveform error uses the same ratio on samples.
Level error averages absolute frame-level differences in dB. The CSV
also gives the original six-second legacy score, which penalizes
near-silent tails heavily, and mean spectral dB error over the first
six legacy analysis positions. Held-out tests used calibrated playback
at velocity 60 on five roots and 104 on seven, against unused source
suffixes 4 and 2. These MIDI velocities approximate the recorded dynamics.

Storage includes all 36 keys' gains and polarity correlations. Binary
payloads use gzip, delta-coded time indices, 64-bit frequencies,
per-carrier scaled binary16 complex controls (binary32 for the full
precision control test) and one byte per noise value at 0.75 dB spacing.
A round-trip check recovered the quantized inputs. The decoded values
were rendered and scored through the existing float engine. Binary
sizes describe the coefficient file only. The [shared CPB1 loader](../../internal/compact/binary.go)
decodes the selected bank into the existing float engine. The file-size
savings do not translate directly to runtime memory savings. The 24-carrier
and formula experiments remain offline.
