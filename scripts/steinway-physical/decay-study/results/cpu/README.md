# Yamaha C3 DWG CPU investigation

The baseline is the [54-key experimental revision](../followup/README.md) with 45 secondary polarizations. All changes below run through a Go overlay. The approved bank and the shipping engine are unchanged.

## Measurements

With full sustain, combining the changes reduced median time by 21% for two struck notes, 14% for 16 and 12% for 24. The 24-note case used 79% of the block budget. The main gain came from skipping weak secondary returns. SIMD alone added little over the fused scalar loop. For exact signal preservation, favor the fused implementation. Keep the gate experimental because it changes sympathetic motion.

Milliseconds per block

| Pedal | Notes | Original | Indexed | Fused | SIMD | Gate | Both |
|---|---:|---:|---:|---:|---:|---:|---:|
| Up | 2 | 0.696 | 0.657 | 0.620 | 0.654 | 0.473 | 0.473 |
| Up | 16 | 1.434 | 1.420 | 1.296 | 1.288 | 1.134 | 1.068 |
| Up | 24 | 1.896 | 1.899 | 1.727 | 1.731 | 1.523 | 1.523 |
| Down | 2 | 2.294 | 2.267 | 2.136 | 2.152 | 1.885 | 1.804 |
| Down | 16 | 2.319 | 2.358 | 2.218 | 2.148 | 2.016 | 1.993 |
| Down | 24 | 2.405 | 2.305 | 2.253 | 2.184 | 2.144 | 2.110 |

These are medians of three runs of 240 blocks of 128 stereo frames at 48 kHz on a Ryzen 5 4600H, using Go 1.26.8 with the SIMD experiment enabled. Each round measures the original in a separate binary and all five experiments in one binary. The local machine was under load. Variation between runs can exceed the differences between methods. [All 108 runs](timings.csv) report mean time per block, plus the number of active groups in the original or active secondary axes in the experiments at the end of the run. The counters have different meanings. There were no timed heap allocations. Setup, note-on, room mix and limiting are excluded. The real-time deadline is 2.667 ms. Run averages do not measure callback jitter.

* **Indexed** replaces integer remainder operations with bounded wraparound for the primary delay lines and resonance injection. Primary sympathetic vibration remains enabled on every receiving key.
* **Fused** also uses the primary delay cursor for the matching auxiliary line and eliminates redundant reductions and crossfeed calculations at zero coupling.
* **SIMD** adds a four-lane vector implementation of the six dispersion stages, using one lane for each of the three strings. 40 of 45 auxiliary groups qualify at 44.1 kHz and 41 at 48 kHz. The others use the scalar path.
* **Gate** adds a quiet-axis approximation to the fused scalar path. Before activation, a sympathetic string still loses its share of energy to the second axis. The return is omitted until the key is struck or one of its three newly written samples exceeds 0.00001 in magnitude. This is a threshold on internal signal amplitude. Once awake, the auxiliary group keeps processing until reset or retirement by the ordinary damper and quiet-block logic. The gate never switches off a held note during a beat minimum.
* **Both** combines SIMD and gating. The gate saves less after many keys have been struck under continuous pedal. With all secondary axes active, the ungated SIMD measurements are a better guide to expected cost.

## Signal checks

The [270 SHA-256 digests](holds.csv) matched between the original and combined builds for the left channel of every 12-second isolated hold. These cover all 45 secondary keys at MIDI velocities 32, 80 and 127 and both sample rates. Each hash covers little-endian float32 samples.

In the [mixed-note comparison](differences.csv), the fused and SIMD calculations matched the indexed version sample for sample across both channels. The two gated versions agreed with one another. Relative to the indexed version, their difference signal was 87.1–95.3 dB below the reference in RMS, with a maximum absolute sample deviation below 0.000009. This comparison uses two successive groups, repeated strikes and release, with zero, half and full pedal at both rates. No listening test was performed.

All [54 release tests](release.csv) passed for the original, SIMD and combined builds. SIMD matched the original at the reported precision. The combined build changed the held, released and repeated-strike levels by at most 0.10, 0.13 and 0.32 dB respectively. The additional retirement test checks that F4 wakes on both strikes and clears its auxiliary delay lines after damping.

## Reproduction

Run from the repository root on amd64 with Go 1.26 SIMD support, Python with NumPy and SciPy, and a fresh scratch directory. The study uses only the saved fit parameters.

```sh
set -e
export S=scripts/steinway-physical/decay-study
export D=$(mktemp -d "$HOME/.cache/dwg-cpu.XXXXXXXX")
export GOTMPDIR="$D" PYTHONDONTWRITEBYTECODE=1 OPENBLAS_NUM_THREADS=1 GOMAXPROCS=3
export GOFLAGS=-ldflags=-s GOEXPERIMENT=simd
PYTHONPATH="$S:${PYTHONPATH:-}" python3 -c 'from pathlib import Path; import os,axis; axis.build(Path(os.environ["D"]),variable=True)'
python3 "$S/cpu_overlay.py"
for mode in keyboard cpu; do
  go test -c -tags asm -overlay="$D/$mode.json" -o "$D/$mode.test" ./piano
  "$D/$mode.test" -test.run '^TestCPUHeld$' -test.parallel 3 -test.v > "$D/$mode-held.log"
done
"$D/cpu.test" -test.run '^TestCPURearm$'
"$D/cpu.test" -test.run '^TestCPUCompare$' -test.parallel 2 -test.v > "$D/compare.log"
ONLY=refined "$D/keyboard.test" -test.run '^TestKeyboardRelease$' -test.parallel 2 -test.v > "$D/original.pedal"
for mode in simd both; do
  ONLY=refined CPU_MODE="$mode" "$D/cpu.test" -test.run '^TestKeyboardRelease$' -test.parallel 2 -test.v > "$D/$mode.pedal"
done
bash "$S/cpu_bench.sh"
python3 "$S/cpu_report.py"
```

The report script compares the original and optimized hashes and writes the CSVs under the scratch metrics directory.
