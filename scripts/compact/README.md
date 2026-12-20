# Compact acoustic banks

We kept the harmonic fits and envelope grids from the [native](../../compact/README.md)
and [web](../../web/README.md#compact) studies. For each of 817 recorded strikes
we tested the original 128-band residual, its binary encoding and three new
residuals fitted with 32, 64 or 128 bands. The [results](results.csv) include
each fixed-size experiment and the final per-strike selection.

| Piano | Strikes at 32 / 64 / 128 bands | Spectrum % before → after | Attack % | Decay dB | Render ms |
| --- | ---: | ---: | ---: | ---: | ---: |
| Steinway B | 127 / 59 / 78 | 28.02 → 26.71 | 28.03 → 27.69 | 1.39 → 1.24 | 52.43 → 48.86 |
| Yamaha C5 | 0 / 0 / 90 | 22.58 → 22.01 | 20.80 → 20.52 | 1.45 → 1.15 | 51.38 → 52.22 |
| Yamaha C3 | 39 / 7 / 44 | 18.97 → 17.75 | 20.32 → 19.90 | 0.35 → 0.29 | 50.25 → 47.95 |
| Kawai Grand | 33 / 15 / 61 | 18.41 → 17.73 | 21.23 → 20.96 | 0.62 → 0.54 | 49.29 → 50.33 |
| Meta Upright | 115 / 56 / 93 | 26.35 → 24.77 | 26.27 → 26.10 | 1.51 → 1.19 | 54.28 → 46.90 |

The 128-band column includes 109 strikes that kept the original residual
after binary quantization. Forcing 32 bands on the Yamaha C5 raised mean
decay error to 3.83 dB. The smaller grids worked well on many other strikes.

The five compressed web banks fell from 7,706,208 to 2,011,456 bytes.
Including native banks, storage fell from 21,996,448 to 4,832,685 bytes.
Sharing the web rows also removed duplicate middle keys from three native
banks. Binary encoding and sharing alone took 5,294,189 bytes. Selecting
residuals saved another 461,504 bytes. The renderer expands coefficients
on load, so these numbers measure file storage.

## Method

The refit estimates the diffuse power remaining alongside the harmonic
reconstruction in 2048-sample frames. Eight damped updates minimize log
power error, then least squares maps the result onto existing time knots.
The first five knots below approximately 2 kHz are capped at the original
grouped RMS to limit low attack energy.

Each root and velocity layer counts once. We compared Go renders with the
training recordings at 48 kHz, matching RMS over the first 200 ms. We used
up to five seconds, excluding the final 10 ms fade. Lower errors are better.

- Spectrum is the Euclidean magnitude error relative to reference magnitude
  below 12 kHz, using 4096-sample Hann windows with 50% overlap. Attack
  uses 512-sample windows over the first 100 ms.
- Log error is spectral RMS error in dB with a 0.0001 magnitude offset.
- Decay averages absolute RMS differences in dB in half-second windows
  starting at 0.5 s, stopping below 0.004 of the initial reference RMS.
  Strikes with no qualifying window contribute zero.

The selection heuristic allows at most 0.5 percentage points of regression
each in spectrum and attack, 0.3 dB in log error and 0.15 dB in decay
relative to the binary original. Among eligible fits it minimizes
`spectrum + 0.5×attack + log + 2×decay + 0.2×bands/128`. This favors
smaller fits in close cases. Individual strikes can regress. These are
training measurements and do not establish listener preference.
The final combination was recalibrated for level, polarity and adjacent
layer correlation at velocities 32, 80 and 127.

Render time measures one second of stereo at 48 kHz in 128-frame blocks
on one Go worker, playing MIDI 36, 48, 55, 60, 64 and 76 at velocity 104.
All variants used the same renderer. We rotated their order, skipped one
warmup and reported the fifth fastest of twelve runs, excluding loading
and note-on. Small differences may reflect timing noise.

## CPB1 layout

[The encoder](../../internal/study/compactbank/encode.go) and the [Go decoder](../../internal/compact/binary.go)
use gzip around little-endian fields. The CPB1 header counts strikes and
key rows. Each MIDI row has three strike indices with independent signed
scales and correlations. Each strike stores root, sample rate, duration in
samples, control hop, dimensions, gain and seed. Noise knots use 32-bit
frame indices. Strikes can have 1–128 oscillators, 2–65535 noise knots and
1–256 noise bands. Each oscillator has its own frequency and 2–65535
complex control points with unsigned varint time deltas and scaled binary16
components. Noise uses a float32 peak and one byte per value in 0.75 dB
steps. Code zero represents the floor. The engine reserves oscillator
storage when selecting a bank.

## Repeating the study

Use a fresh work directory outside the checkout for each piano. Supply
`anchors.json` mapping each MIDI key 21–108 to three recorded root numbers,
and one `ROOT-LAYER.json` original fitted voice and matching `.wav` per
distinct root and layer (0–2). WAVs are prepared mono PCM16 at 48 kHz
matching the strike length. These inputs are external to the checkout.
From the repository root with Go installed, run

```sh
. scripts/studies.sh "$WORK"
"$STUDIES" compact refit -workers 2 "$WORK"
"$STUDIES" compact banks "$WORK"
"$STUDIES" compact select -benchmark "$WORK"
```

The Go test overlays run the player for calibration and measurement.
The selector reads or creates `metrics.csv` and writes `selected/choices.csv`,
`selected/web.bin.gz` and `selected/outer.bin.gz`. The two banks cover
MIDI 48–83 and the remaining 52 keys respectively.

## Meta Upright upper register

The [upper-register comparison](meta-upper.csv) covers the 63 strikes
at MIDI 88–108 that originally had oscillators above 16 kHz. This range
is exclusive to native playback. Both measurements use the Meta playback
roll-off on the diffuse layer. The earlier results.csv predates that change.

The refit first filtered the 48 kHz mono inputs with a zero-phase cosine
taper from unity at 16 kHz to zero at 19 kHz. We zero-padded to the next
power of two above the input length plus 4096 samples, multiplied the real
FFT by the taper, transformed back and rounded to PCM16 at the original
length. Oscillator peak search used `-max-mode-hz 16000` in
`pianolab fit compact` before sparse point allocation. Zero retains the original
Nyquist limit. We kept each strike's 1024 complex points and residual
band count, with three least-squares sweeps and 150 CMA generations.
The refitted layers were calibrated after applying the playback roll-off.

We measured against the original recordings using the method above with
the spectral and attack comparisons extended to 16 kHz. Across all 63
strikes, 31,594 points originally tracked frequencies above the cutoff.
Reallocating them reduced the oscillator count from 600 to 441. Mean
relative spectral error changed from 56.67% to 56.96%, attack error from
58.04% to 58.00%, log error from 12.27 to 12.18 dB and decay error from
3.69 to 3.70 dB. The largest spectral regression was 11.27 percentage
points on soft MIDI 104. Compressed outer-bank size changed from 897,312
to 897,094 bytes.

The full refit took 31.47 ms versus 34.43 ms to render one second of MIDI
88, 92, 96, 100, 104 and 108 at velocity 104. This is the median of 18
alternating trials after warmup on one worker at 48 kHz in stereo with
128-frame blocks, excluding note-on and loading.

### Installed selection

The native bank uses the 54 refits within the four regression limits above
relative to previous playback. Nine strikes retain their earlier oscillator
and noise fits. At velocity 32 they are MIDI 95, 97, 102, 104 and 108.
At velocity 80 they are MIDI 98, 107 and 108. At velocity 127 it is MIDI
106. All 21 upper keys were recalibrated for level and layer blending.
The decoded keys below MIDI 88 are unchanged.

Remeasuring the packed selection gave 463 oscillators across the 63 strikes.
Mean spectral error was 56.68%, attack error 58.01%, log error 12.21 dB and
decay error 3.67 dB. The same six-note benchmark took 31.62 ms versus
34.57 ms for the previous bank in this run. The installed outer bank is
897,044 bytes.

### Optional Spectral compression

The engine reads original CPB1 banks and opt-in CPB2 banks. Both use the
same `compact` model ID. To pack a calibrated single-strike sweep, run

```sh
go run ./cmd/studies compact spectral baseline.bin.gz sweep/ output.bin.gz
```

Supply the 2048-point CPB1 bank as the baseline. Place each lower-budget
bank in the sweep directory as `N.bin.gz`, together with `N.csv` for every
budget including 2048. Each headerless row lists overall, attack and decay
errors in percent in bank key order. All inputs must share the same ordered
keys, credits and single-strike mapping. The packer retains each chosen
row's velocity calibration and prints the selected budget per MIDI note.

The default tolerance is 0.3 percentage points per metric before quantization.
Recheck the decoded output, especially quiet tails. CPB2 stores two signed
10-bit components per control with a separate scale per oscillator. Timing
deltas and the low eight and high two bits are grouped into separate streams.
The original Mark II bank remains CPB1.
