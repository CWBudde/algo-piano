# Kawai Grand DWG extended fit

The [extended 88-key bank](results/dwg-kawai-grand.json.gz) is the
[default Kawai Grand DWG fit](../steinway-physical/full-range/banks/dwg-kawai-grand.json.gz)
for native and web playback. The web instrument uses its C3–B5 keys.
The extended and original fits use the same [VCSL player sustains and transpositions](../steinway-physical/full-range/README.md#kawai-grand-and-meta-upright)
at velocities 32, 80 and 127. The source recordings are CC0. The bank
contains only synthesis coefficients.

## What changed

We started from the existing calibration and measured each change on
isolated notes. Increasing the number of independently controlled partials
gave the largest gain. Across A0–B2, mean spectral error was 0.2541 at
12 orders, 0.1761 at 24 and 0.1725 at 48 before combining the changes.
The selected bank uses 48 orders on 16 keys and 24 on 11. The remaining
61 keys retain 12, subject to the delay length and frequency limits.

The new fields are optional. Eighty notes use a fitted attack rise on at
least one velocity. Twenty use an additional damping shelf on the fastest
string. Six opt into a pair of first-order allpasses when the six-section
dispersion solver cannot fit a short delay. Measured Modal resonances
supply alternative starting points for the upper keys. Playback uses DWG
throughout.

The solver probes several spatial orders per render and fits each narrow
band with four phase starts and up to 384 alternating projections per
start. It compares mixed proposals in the full renderer. After refining
loop losses, it uses six rendered basis signals per strike to search
relative string gains and phases with two independent CMA-ES starts
of up to 240 generations each. F♯5–B5 also receive a tuning and loss
search on each string and extra decay weighting. The final bank keeps all
three layers from one run per key and recalibrates velocity gains at
both sample rates.

## Results

Lower is better. These are training measurements on the same recordings,
including resampled notes. They measure agreement with the source, not
listener preference. The [per-strike results](results/selection.csv)
include the original, isolated experiments and selected runs.

| Measure | Original | Extended |
|---|---:|---:|
| Combined score | 0.7140 | 0.6044 |
| Spectrum, 0–2 s | 0.2276 | 0.1966 |
| Attack, two 4096-sample frames | 0.3042 | 0.2576 |
| Attack, two 512-sample frames | 0.6605 | 0.5424 |
| Absolute 1–2 s level error | 0.4892 dB | 0.3012 dB |
| Absolute 2 s to usable end level error | 4.5873 dB | 2.7109 dB |

| Range | Original spectrum | Extended spectrum | Original attack | Extended attack |
|---|---:|---:|---:|---:|
| A0–B2 | 0.2541 | 0.1618 | 0.3188 | 0.2051 |
| C3–F5 | 0.1948 | 0.1903 | 0.1600 | 0.1495 |
| F♯5–B5 | 0.3807 | 0.3625 | 0.2772 | 0.2522 |
| C6–C8 | 0.2018 | 0.2018 | 0.4679 | 0.4453 |

All 88 keys improved on the mean combined score. Spectrum improved on
66 and attack on 77. F♯5–B5 still has conspicuous spectral mismatch,
and its 1–2 s level error increased from 1.4751 to 1.5381 dB.
C6–C8 has little spectral change and still has large attack errors.

The fitter recomputes both baselines with the current engine. It uses
the [original spectral and level score](../../internal/study/physical/pack.go)
plus 0.014 times the absolute extended level error capped at 18 dB.
The original two-second window includes the existing silence padding on
ten soft treble notes. Beyond two seconds, each additional half-second
must remain within 48 dB of the first 200 ms. This rejects quiet tails
but cannot distinguish noise above that threshold. The extended metric
uses only the 204 strikes with usable additional audio, 162 reaching five
seconds. For the other strikes the CSV records a zero contribution and
end_s of 2. The six notes below C6 may take a final balance pass if
adding 0.035 times the 1–2 s level error improves the selection.

## Validation and listening

Reloading the packed bank and rendering all 264 anchor strikes reproduced
every reported measure within the CSV rounding precision. The full plugin
voice passed all 22,352 single-note velocity checks at 44.1 and 48 kHz.
The minimum adjacent level increase was 0.0835 dB. Maximum absolute
anchor error was below 0.0001 dB, and the maximum sample was 0.583.

The performance comparison used a Ryzen 5 4600H, one Go worker and the
median of five 256-iteration runs. Sustaining six keys for 256 frames
allocated nothing on both banks. Reset plus an A0 strike and 128 frames
took about 0.48 ms originally and 1.25 ms with the extended bank. Both
allocated 49,728 bytes in nine allocations per strike. The wider bass
projection adds work at note-on. These measurements under varying host
load do not guarantee a callback deadline.

The three 40-second recordings use the same Rachmaninoff performance,
pedal events, 1.8 s post-render stereo room and −17.6 LUFS target.
The comparison harness reproduced both existing MP3s byte for byte.
The alternate decoded at −17.6 LUFS and −2.3 dBTP. The listener preferred the
alternate despite remaining imperfections, so we adopted it unchanged.

## Reproduce

From the repository root in Bash, set SRC to the prepared Kawai directory
containing I21-0.wav through I108-2.wav, canonical mono PCM16 at 48 kHz
with at least two seconds per file. Use the original processed inputs
from the Kawai/Meta study. They are outside the repository. The Go
overlay gives only the offline executable access to private calibration.
Use a fresh scratch directory for each experiment.

```bash
set -eu
S=scripts/kawai-dwg
D=$(mktemp -d "$HOME/.cache/kawai-long.XXXXXXXX")
. scripts/studies.sh "$D"
bash "$S/build.sh" "$D"
export GOMAXPROCS=8
STAGE=screen "$D/fit" "$SRC" "$D/screen" {21..108}
STAGE=bass "$D/fit" "$SRC" "$D/bass" {21..47}
STAGE=full "$D/fit" "$SRC" "$D/full" {21..108}
STAGE=polish "$D/fit" "$SRC" "$D/polish" {21..108}
STAGE=unison "$D/fit" "$SRC" "$D/unison" {78..83}
STAGE=balance "$D/fit" "$SRC" "$D/balance" {78..83}
"$STUDIES" physical pack-kawai "$D" "$D/results"
VERIFY_BANK="$D/results/dwg-kawai-grand.json.gz" "$D/fit" "$SRC" "$D/verify" {21..108}
```

For the original listening comparison and fitting baseline, use revision
`8f7b69f`. In the current checkout, `dwg` and `alternate` load identical
coefficients when using the supplied bank. The harness requires
a sibling vst3go-piano checkout using this module, a C compiler and
FFmpeg. VST3GO_PIANO can specify a different plugin checkout.
The script refuses to replace a previous output directory.

```bash
S=scripts/kawai-dwg
D=$(mktemp -d "$HOME/.cache/kawai-listen.XXXXXXXX")
bank="$S/results/dwg-kawai-grand.json.gz"
bash "$S/listen/run.sh" "$bank" "$D/listen" dwg alternate modal
BENCH_ONLY=1 GOMAXPROCS=1 bash "$S/listen/run.sh" "$bank" "$D/bench" dwg alternate
```
