# Yamaha C3 DWG buffer reuse and primary string SIMD

**Keep both optimizations in the study.** Together they reduced mean processing time by 15.2% on native and by 22.7% and 17.5% in two browser passes. Audio matched the control bit for bit within each engine. Browser performance still varies too much to recommend deploying this experimental fit. Production playback and banks are outside this study.

## Browser results

| Build | First mean ms | First over 5.333 ms | Repeat mean ms | Repeat over 5.333 ms |
|---|---:|---:|---:|---:|
| Batched control | 5.810 | 82.7% | 6.152 | 87.8% |
| Reuse | 5.205 | 62.5% | 5.260 | 71.7% |
| Primary | 4.765 | 13.6% | 5.240 | 47.2% |
| Combined | 4.493 | 11.3% | 5.077 | 34.2% |

Each pass had 11,250 callbacks. The first ran in table order and the repeat in reverse. The combined build was fastest in both. Its sustained chords averaged 4.665 and 5.135 ms. The Prelude reached 5.312 ms in the repeat, with 41% of those callbacks over budget. The work still needs more headroom. A useful next measurement would be a fresh CPU profile of the combined build during that passage.

All eight left-channel hashes matched the [previous batched hash](../batch/left-sha256.json). The repeat captured both channels. The right channel also matched across all four builds and was identical to the left on this workload. Channel copying and hashing were outside the timed render.

## Native results

| Build | Mean ms | Over 2.667 ms out of 22,500 | Late finishes |
|---|---:|---:|---:|
| Batched control | 2.186 | 3,135 | 14,013 |
| Reuse | 2.191 | 3,177 | 14,138 |
| Primary | 1.865 | 740 | 7,718 |
| Combined | 1.853 | 724 | 7,439 |

Primary SIMD accounted for almost all the native gain. The small differences between control and reuse, and between primary and combined, are inconclusive with one pass each. All builds produced the same [interleaved stereo hash](hashes.json). The combined build also matched all [270 isolated left-channel hashes](../cpu/holds.csv) at 44.1 and 48 kHz, across velocities 32, 80 and 127. Six mixed-note stereo tests with retriggers, resets and pedal positions 0, 0.5 and 1 had zero peak difference against the earlier unbatched SIMD reference. The 18 [release measurements](../cpu/release.csv) matched its `both` rows at the reported precision.

## Method

The [earlier profile](../profile/README.md) identified a secondary input allocation in Go WebAssembly and substantial work in primary reflection. All four builds start from the [exact batched study](../batch/README.md) using the experimental revised Yamaha fit. The control already uses SIMD for secondary dispersion. No simplified resonance or adaptive gating was added. These builds exist only as temporary overlays.

* **Reuse** writes the secondary input directly into the group's existing four-float buffer. In disassembly of WebAssembly `fastExchange`, the control and primary-only builds call `runtime.newobject`. Both reuse builds eliminate that call. The native control had no corresponding heap allocation.
* **Primary** puts the three strings of an eligible unison in adjacent SIMD lanes. One kernel computes the bridge reflection, six dispersion stages, low-pass and shelf loss, damper gain and DC blocking. The fourth lane is unused. It reads current reflection coefficients each sample and keeps filter history in the group. Retrigger tails copy that history and reset clears it. Groups without three compatible allpass strings retain the scalar path.
* **Combined** applies both changes. Native Go uses four-lane archsimd directly. WebAssembly queues independent primary groups, runs one SIMD helper per occupied sample and writes the delay lines before secondary exchange. This doubles helper calls on this passage, from 2,835,584 to 5,671,168 per minute.

The test uses fixed calibration and routing. Vector histories live separately from the scalar filters. Switching paths on a ringing note or changing filter coefficients during playback would need state synchronization. This experiment does neither.

## Verification and timing

Each 48 kHz cycle contains 39 seconds of the Prelude, 18 seconds of sustained repeated chords and three seconds of release. The native run covers 88 keys in 128-frame stereo blocks. Chromium runs the muted 36-key C3–B5 demo callback with 256 stereo frames on a blank page. The two platforms render different workloads. Compare modes within a platform. Timing runs were sequential on a Ryzen 5 4600H with Go 1.26.8 and Chromium 158.0.8127.18.

[Section results](timing.csv) and [one-second results](seconds.csv) count callbacks by their first frame. Over-budget counts use processing time including MIDI dispatch. Native late finishes also reflect wake-up delay and accumulated backlog. Browser callback timing uses performance.now() with approximately 0.1 ms resolution. These measurements do not count audible glitches.

## Reproduction

Run from the repository root with Node, Playwright, Chromium, Go with experimental SIMD support, wat2wasm and wasm-objdump. Set NODE_PATH and CHROME for the local browser as necessary. Use a fresh scratch directory.

```sh
set -e
export S=scripts/steinway-physical/decay-study
export D=$(mktemp -d "$HOME/.cache/dwg-opt.XXXXXXXX")
export GOTMPDIR="$D" GOMAXPROCS=3 GOFLAGS=
go build -o "$D/studies" ./cmd/studies
"$D/studies" decay axis "$D" variable
for step in cpu-overlay live-native batch-overlay; do
  "$D/studies" decay "$step" "$D"
done
BATCH=1 "$D/studies" decay live-web "$D"
node "$S/exact.cjs" reuse primary combined
wat2wasm "$D/exact.wat" -o "$D/web/axis.wasm"
for m in reuse primary combined; do
  GOOS=js GOARCH=wasm go build -tags pianoweb -overlay="$D/web_$m.json" -o "$D/web/$m.wasm" ./cmd/piano-wasm
done
for m in batch reuse primary combined; do
  GOEXPERIMENT=simd go test -c -tags asm -overlay="$D/${m}_live.json" -o "$D/$m.test" ./piano
  wasm-objdump -d "$D/web/$m.wasm" | awk '/^[a-f0-9]+ func\[/ {on=($0~/\.fastExchange>/)} on&&/call.*(newobject|mallocgc|disperse|finishExchange)/'
done
node "$S/live_browser.cjs" --exact batch reuse primary combined
for m in batch reuse primary combined; do
  CPU_MODE=batch "$D/$m.test" -test.run '^TestLive$' -test.v > "$D/$m.native"
done
"$D/combined.test" -test.run '^TestCPU(Compare|Held)$' -test.parallel 3 -test.v > "$D/check.log"
ONLY=refined CPU_MODE=batch "$D/combined.test" -test.run '^TestKeyboardRelease$' -test.v > "$D/release.log"
node "$S/live_browser.cjs" --stereo --exact combined primary reuse batch
node "$S/exact_report.cjs"
```

The report script checks the hashes and regression logs before writing summaries under `$D/exact`.
