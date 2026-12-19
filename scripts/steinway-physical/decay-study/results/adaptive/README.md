# Adaptive sympathetic resonance on Yamaha C3 DWG

## What changed

This offline study uses the same [experimental revision](../followup/README.md) and [gated SIMD reference](../cpu/README.md) as the [fixed one-string study](../batch/README.md). It affects only generated sources in a temporary directory. The approved bank and playback defaults are unchanged.

A weak, unstruck three-string group starts on the middle string. It switches to all three strings if any of the following internal amplitudes exceeds the threshold in absolute value.

| Observation | Threshold | Switch timing |
|---|---:|---|
| Filtered resonance drive | 0.000002 | Before depositing the sample |
| Coupling force | 0.000001 | Before depositing the force |
| Middle-string output after gain adjustment | 0.000008 | Next sample |

These are experimental settings chosen from peak levels observed in the opening three seconds. They are internal sample values, independent of listening volume. All three strings remain active through quiet beat minima until normal retirement or reset. Direct strikes always use the full group. Earlier weak motion on the missing two strings cannot be recovered. The existing quiet gate on the secondary polarization still applies.

In the tables, `both` and `vector` denote the gated SIMD reference, `fixed` denotes the previous one-string approximation, `batch` denotes exact batching, and `cheap` denotes adaptive resonance with batching. The three native modes share one binary. The browser uses its own 36-key build. Only offline numerical comparisons were performed.

## Signal differences

Relative RMS error in dB against the gated reference. More negative values mean closer agreement. The working target is −80 dB. It measures numerical agreement and does not establish audibility.

| Native test | Fixed | Adaptive |
|---|---:|---:|
| Opening 12 s, stereo at 48 kHz | −75.20 | −87.30 |
| Full pedal, 44.1 kHz | −69.34 | −82.96 |
| Full pedal, 48 kHz | −69.61 | −84.00 |

All six [pedal comparisons](differences.csv) cleared the target. Batching alone gave zero sample difference. All [270 isolated hold hashes](../cpu/holds.csv) matched, covering 45 notes at three velocities and two sample rates. All [18 release tests](release.csv) passed. The largest differences in held, released and repeated-strike levels were 0.12, 0.13 and 0.38 dB respectively. The fixed pedal values come from the [prior measurements](../batch/differences.csv). Both opening errors were measured in the same rotating trial.

## Native timing

The [rotating test](matched.csv) compared 4,500 identical blocks per mode, changing processing order each block. Mean block times were 2.193 ms for the reference, 1.319 ms for fixed and 1.936 ms for adaptive. Adaptive saved 11.7% relative to the reference, retaining 29% of the fixed model's time saving. At twelve seconds the [active secondary counts](matched-seconds.csv) were 31, 17 and 30 respectively.

Each longer run processed two cycles of the Prelude, sustained repeated chords and release at 48 kHz without a reset. The budget was 2.667 ms for 128 stereo frames. [Processing overruns](native.csv) count calls exceeding the budget. Late finishes include scheduling delays and backlog. The test used a timer and no hardware audio device. [Per-second results](native-seconds.csv) include the second cycle after warm-up.

| Native processing | Mean ms | Over budget out of 45,000 | Late finishes | Over budget in second chord section out of 6,750 |
|---|---:|---:|---:|---:|
| Reference | 2.126 | 4,242 | 25,155 | 819 |
| Fixed | 1.555 | 907 | 7,474 | 98 |
| Adaptive | 1.944 | 2,727 | 18,124 | 212 |

Adaptive processing saved 8.6% of the reference time over two minutes and retained about 32% of the fixed model's saving. It reduced overruns by 36%, with 6.1% of blocks still over budget. Runs were sequential on a Ryzen 5 4600H, one per configuration. Mean system idle time was 77–79% during each native trial. The order was adaptive, reference, fixed. Treat small differences as provisional.

## Chromium

Chromium 158.0.8127.18 used the demo's muted ScriptProcessor callback on a blank page. Each callback covers 256 stereo frames at 48 kHz, allowing 5.333 ms. One 60-second run per mode includes the Prelude, sustained chords and release. Browser signal measurements compare left-channel float32 samples. The browser has 30 secondary groups across 36 keys, compared with 45 across 88 keys in the native build.

| Browser processing | Span for 60 s | Mean callback ms | 95th percentile ms | Over 5.333 ms out of 11,250 |
|---|---:|---:|---:|---:|
| Reference | 70.44 s | 6.193 | 7.80 | 9,595 |
| Exact batching | 66.97 s | 5.897 | 7.10 | 9,613 |
| Adaptive | 68.52 s | 6.017 | 7.96 | 9,518 |

[Browser timing](browser.csv) and [per-second results](browser-seconds.csv) show 84.6% of adaptive callbacks exceeded budget. Adaptive processing averaged 2% longer than exact batching in this run. There is no demonstrated browser speed benefit over exact batching. The reference and exact batching [hashes](left-sha256.json) match each other and the previous study.

| Browser segment | [Previous fixed error](../batch/browser-residual.csv) | [Adaptive error](browser-residual.csv) |
|---|---:|---:|
| Full minute | −76.25 dB | −88.64 dB |
| Prelude | −79.02 dB | −89.75 dB |
| Sustained chords | −71.36 dB | −85.63 dB |
| Final three seconds | −63.74 dB | −77.37 dB |

The final release missed the target by 2.63 dB. Its absolute peak difference was only 0.00000265 full scale. The reference fades in this window, which raises the relative error for a given absolute difference.

## Decision

Keep the approved playback bank unchanged. The adaptive model substantially improves agreement under sustain but retains only about a third of the original native time saving. For the browser, exact batching is the stronger starting point. The secondary groups wake up quickly, so profiling the processing shared by all active strings would be more informative than tuning these thresholds further.

## Reproduction

Run from the root with Go 1.26 SIMD support on amd64 and the [browser prerequisites](../live/README.md). Set CHROME and NODE_PATH for the local Playwright installation if necessary. The generator relies on the Go live and batch study commands present in this working tree. Use an empty scratch directory. The report overlay changes the native mode labels to use the fixed comparison alongside the adaptive run.

```sh
set -e
export S=scripts/steinway-physical/decay-study
export D=$(mktemp -d "$HOME/.cache/dwg-adapt.XXXXXXXX")
export GOTMPDIR="$D" GOFLAGS=-ldflags=-s GOMAXPROCS=3
go build -o "$D/studies" ./cmd/studies
"$D/studies" decay axis "$D" variable
for step in cpu-overlay live-native batch-overlay; do
  "$D/studies" decay "$step" "$D"
done
"$D/studies" decay adaptive "$D"
GOEXPERIMENT=simd go test -c -tags asm -overlay="$D/batch.json" -o "$D/adapt.test" ./piano
"$D/adapt.test" -test.run '^TestAdaptiveResonance$' -test.v
"$D/adapt.test" -test.run '^TestMatchedLive$' -test.v > "$D/matched.log"
"$D/adapt.test" -test.run '^TestCPU(Held|Rearm|Compare)$' -test.parallel 3 -test.v > "$D/check.log"
ONLY=refined CPU_MODE=cheap "$D/adapt.test" -test.run '^TestKeyboardRelease$' -test.parallel 2 -test.v > "$D/release.log"
export BATCH=1
"$D/studies" decay batch-checks "$D"
"$D/studies" decay live-web "$D"
for mode in cheap both fixed; do
  CPU_MODE="$mode" "$D/adapt.test" -test.run '^TestLive$' -test.v > "$D/$mode.log"
done
node "$S/live_browser.cjs" --batch
go run -overlay="$D/report/overlay.json" ./cmd/studies decay live-report "$D"
```

Measurement tables are written to `$D/batch`. The two twelve-second residuals are printed at the end of `$D/matched.log`.
