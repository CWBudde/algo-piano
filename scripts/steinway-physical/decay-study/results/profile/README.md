# Yamaha C3 DWG CPU profiles

**First recommendation** — reuse the secondary group's existing four-float input buffer in the experimental WebAssembly path. Then measure a fused primary reflection loop for the three strings, preserving operation order and filter state. Check both changes independently against the existing signal hashes and unprofiled deadline tests. Neither optimization was applied in this investigation.

## Where the processing time goes

The [exact batched study](../batch/README.md) uses the fitted primary strings and quiet-gated secondary polarization. These are sample shares within each engine and section, rounded to one decimal. Each stack is assigned to one phase.

| Phase | Web Prelude | Web chords | Native Prelude | Native chords |
|---|---:|---:|---:|---:|
| Read primary delay and incident wave | 6.5% | 6.3% | 9.0% | 7.1% |
| Reflect primary wave and update filters | 26.7% | 26.7% | 35.1% | 36.9% |
| Secondary exchange excluding allocation below | 22.6% | 22.1% | 17.4% | 15.1% |
| Allocation under secondary exchange | 7.9% | 7.3% | 0% | 0% |
| Drive and inject sympathetic resonance | 14.8% | 16.5% | 19.0% | 19.4% |
| Remaining bank loop | 14.1% | 14.2% | 7.8% | 8.1% |

The [complete phase breakdown](phase.csv) includes group dispatch, receiver processing, other work and the final release. [Leaf functions](leaf.csv) show where sampling stopped. [Functions by phase](detail.csv) separate callers sharing a filter. The short native release has only 66 samples and is too noisy to rank small costs.

* **Primary strings.** Reading and reflecting the wave together account for about 33% in Chromium and 44% natively. In the web Prelude, 8.68% of all samples were in primary dispersion, 7.47% in primary loop loss and 10.53% directly in reflection, including inlined work. The native dispersion function alone takes about 15%. Across all native paths, the inlined denormal check accounts for about 12.5%. These function shares overlap the phase totals.
* **Web allocation.** Go escape analysis reports that the local `input [4]float32` in `fastExchange` escapes through the fallback call to `disperseWASM`. The generated code calls `runtime.newobject` before the queue branch. Even the batched route reaches this allocation after the quiet gate. Native disassembly shows no such allocation call. The samples counted here have both `fastExchange` and an allocator frame. They exclude unrelated allocation and separate garbage collection work. The percentage is not a predicted speedup.
* **Batching.** The helper's WebAssembly batch function itself was the leaf for 0.85% of Prelude samples and 0.79% during chords. The surrounding exchange includes delay handling, state updates and output filtering. More call reduction alone looks less promising than reducing this work.

## Measurement

Go 1.26 on amd64 and Chromium 158.0.8127.18 ran sequentially at 48 kHz. Native used 88 keys and one unpaced minute with 128-frame stereo blocks. CPU labels delimit the 39-second Prelude, 18 seconds of sustained repeated chords and three seconds of release. The native run took 44.27 seconds. Go recorded 4,415 labeled samples.

Chromium used the demo's muted 36-key callback and 256-frame buffers on a blank page. The profiler requested 500 µs intervals. Only samples with a section wrapper on the stack count, excluding setup, idle time and work outside rendering. Each callback belongs to the section of its first sample. All 11,250 callbacks completed. The left-channel [SHA-256](../batch/left-sha256.json) matched the earlier exact batched render. The profiled pass spanned 69.60 seconds. Different keyboard sizes, inlining, and profiler overhead limit comparisons between engines. Use the [unprofiled timings](../adaptive/README.md) to assess deadlines.

## Reproduction

Run from the root with Go SIMD support, wat2wasm, Node, Playwright and Chromium. Set NODE_PATH and CHROME for the local browser installation as needed. Keep symbols enabled.

```sh
set -e
export S=scripts/steinway-physical/decay-study
export D=$(mktemp -d "$HOME/.cache/dwg-profile.XXXXXXXX")
export GOTMPDIR="$D" GOMAXPROCS=3 GOFLAGS=
go build -o "$D/studies" ./cmd/studies
"$D/studies" decay axis "$D" variable
for step in cpu-overlay live-native batch-overlay; do
  "$D/studies" decay "$step" "$D"
done
BATCH=1 "$D/studies" decay live-web "$D"
node -e 'const fs=require("fs"),p=require("path"),d=process.env.D,o=require(d+"/batch.json");o.Replace[p.resolve("piano/profile_dwg_test.go")]=p.resolve(process.env.S,"profile_native.go.in");fs.writeFileSync(d+"/profile.json",JSON.stringify(o))'
GOEXPERIMENT=simd go test -c -tags asm -overlay="$D/profile.json" -o "$D/profile.test" ./piano
CPU_MODE=batch "$D/profile.test" -test.run '^TestProfileDWG$' -test.v -test.cpuprofile="$D/native.pprof"
node "$S/live_browser.cjs" --profile
for part in prelude chords release; do
  go tool pprof -traces -sample_index=samples -tagfocus=section=$part "$D/profile.test" "$D/native.pprof" > "$D/$part.traces"
done
node "$S/profile_report.cjs"
GOOS=js GOARCH=wasm go build -tags pianoweb -overlay="$D/web_batch.json" -gcflags='github.com/cwbudde/algo-piano/piano=-m=2' -o "$D/diagnostic.wasm" ./cmd/piano-wasm 2>"$D/escape"
grep -A7 'input escapes to heap in fastExchange' "$D/escape"
```

The CSVs are in `$D/profile`. Inspect `fastExchange` in `wasm-objdump -d "$D/web/batch.wasm"` and compare with `go tool objdump -s 'piano\.fastExchange$' "$D/profile.test"`.
