# Yamaha C3 DWG sustained playback

**Keep the combined optimization experimental.** The short [CPU benchmarks](../cpu/README.md) understated the timing risk on this busy machine. All comparisons use the [revised experimental fit](../followup/README.md). The approved playback bank was untouched. No listening files were produced.

## Native

A 48 kHz simulation scheduled 45,000 stereo blocks against a monotonic clock. Each 128-frame block has 2.667 ms. The two-minute sequence used the Prelude, repeated sustained chords and release twice without resetting. The chord section rotates three groups of eight notes while the sustain pedal remains down, then releases the pedal for the last three seconds. The 88-key engine used all 45 auxiliary axes where applicable. Each cycle includes 353 note-on events.

| Run | Total wall time | Mean block | Blocks over budget |
|---|---:|---:|---:|
| Original experimental engine | 148.67 s | 3.294 ms | 39,769 of 45,000 |
| Combined optimization | 164.79 s | 3.651 ms | 39,200 of 45,000 |

[Native summary](native.csv) and [per-second results](native-seconds.csv) separate individual over-budget calls from late completions. A late start can cause many consecutive late finishes. The scheduler does not skip audio to catch up. Times include event dispatch and engine work, and can include OS preemption. This measures a deadline risk without a hardware audio device.

The separate runs had different background workloads. Browser compilation and a smoke test overlapped the optimized run, and the browser trial overlapped the original run. Even in the second minute, mean block time was 3.417 ms optimized and 3.054 ms original. System load averages were around 38–50 on a 12-thread Ryzen 5 4600H. These measurements do not isolate the effect of the optimization.

### Matched native comparison

A [second test](matched.csv) rotated the execution order of five independent instruments on each of the same 4,500 blocks from the opening 12 seconds. This reduces bias from changing system load. It measures throughput with five instruments in memory. The reference here already includes bounded indexing, unlike the separate original binary above.

| Processing | Mean ms | Over 2.667 ms |
|---|---:|---:|
| Indexed reference | 3.275 | 4,180 |
| Fused | 3.131 | 3,743 |
| Fused with SIMD | 3.062 | 3,469 |
| Fused with gating | 2.923 | 2,968 |
| Fused with gating and SIMD | 2.813 | 2,414 |

Combining the changes saved 14.1% against the indexed reference, yet 53.6% of calls exceeded the budget. With the pedal down the [number of awake auxiliary groups](matched-seconds.csv) rose from 7 after one second to 31 after twelve. Gating therefore saved less as the passage continued. Fused and SIMD processing reproduced the indexed signal exactly. Both gated paths agreed sample for sample, with a difference signal 88.93 dB below the indexed reference in RMS.

## Browser

The Chromium 158.0.8127.18 test ran the current demo's ScriptProcessor callback with muted output, the project's Go WebAssembly engine, and the same 48 kHz sample rate. Each callback renders two 128-frame stereo chunks in 5.333 ms. The demo spans C3–B5, so the trial includes 30 auxiliary axes and 323 note-on events. Events outside the keyboard were omitted. The harness used an otherwise blank page, with no keyboard animation or user interaction. Tests measured callback computation after initialization, with monitoring and hashing outside the measured callback. All assets were served from scratch through Playwright request interception.

| Processing | Wall time for 60 s | Mean ms | 95th percentile ms | Over budget |
|---|---:|---:|---:|---:|
| Original | 100.91 s | 8.885 | 12.0 | 93.6% |
| Fused with gating and SIMD | 92.47 s | 8.142 | 11.7 | 93.8% |
| Fused with gating | 102.52 s | 9.031 | 13.0 | 94.3% |

Every callback during the repeated-chord segment exceeded the budget in all three runs. There was one run per configuration. Native measurements overlapped parts of these trials, including the matched check during the scalar run. Treat the observed order as provisional.

The [callback summary](browser.csv) and [per-second results](browser-seconds.csv) include the number of calls exceeding the budget. The browser span runs from the beginning of the first callback to the end of the last. The MIDI clock advances by generated samples, so slow callbacks can stretch this span. The number of late calls is not a count of audible glitches. Native and browser runs have different key ranges, clocks and processing paths.

The browser uses [a four-lane WebAssembly kernel](../../live_vector.wat) in place of the amd64 intrinsics. Go calls through a counted JavaScript import into a second WebAssembly module sharing Go memory. The scalar and vector runs both use fused exchange and gate quiet secondary motion. The original runs the full secondary path. The two optimized versions had identical [left-channel hashes](left-sha256.json). The vector run made 63,287,155 counted calls through JavaScript in one minute of music. That frequency makes batching worth investigating, though this timing does not isolate the cost of the calls. At the observed mean the fastest web version would need a further 35% reduction in callback cost just to meet the deadline on this machine.

## Reproduction

From the repository root, follow the [CPU setup](../cpu/README.md) through `decay cpu-overlay` in a fresh scratch directory. The web harness uses the working tree's downloadable-bank API including wasmLoadBank, wat2wasm, Node, Playwright and headless Chromium. Set NODE_PATH for Playwright and CHROME for the executable if needed. No web deployment is required. The commands below run the stages separately to reduce competition for CPU time.

```sh
set -e
"$STUDIES" decay live-native "$D"
for mode in cpu keyboard; do
  GOEXPERIMENT=simd go test -c -tags asm -overlay="$D/$mode-live.json" -o "$D/$mode.test" ./piano
done
unset GOEXPERIMENT
"$STUDIES" decay live-web "$D"
for mode in cpu keyboard; do
  CPU_MODE=both "$D/$mode.test" -test.run '^TestLive$' -test.v > "$D/$mode-live.log"
done
"$D/cpu.test" -test.run '^TestMatchedLive$' -test.v > "$D/matched.log"
node "$S/live_browser.cjs"
"$STUDIES" decay live-report "$D"
```

The report command writes the measurement tables to the live subdirectory in scratch. The study uses temporary Go overlays. Neither the production engine nor web assets are rewritten.
