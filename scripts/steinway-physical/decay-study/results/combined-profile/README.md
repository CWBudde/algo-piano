# Yamaha C3 DWG after buffer reuse and primary SIMD

**The next browser experiment I recommend is fusing the secondary loss and DC filters with the existing SIMD dispersion pass.** Leave the exchange order, quiet gate and sympathetic response intact. Compare against the [combined build](../exact/README.md) with stereo hashes and unprofiled deadline tests. This profile does not implement that change.

## CPU sample shares

| Phase | Web Prelude | Web chords | Native Prelude | Native chords |
|---|---:|---:|---:|---:|
| Secondary exchange | 29.0% | 28.7% | 17.2% | 17.2% |
| Sympathetic drive and injection | 20.3% | 21.8% | 22.5% | 23.7% |
| Remaining bank loop | 18.9% | 19.1% | 10.1% | 8.9% |
| Primary reflection | 12.3% | 12.1% | 25.3% | 24.1% |
| Primary incident wave | 8.5% | 8.4% | 10.9% | 10.2% |

Compared with the [earlier batched profile](../profile/README.md), primary reflection fell from 26.7% in both web sections and from 35.1% and 36.9% natively. No allocation samples appeared under secondary exchange, previously 7.9% and 7.3% on the web. Shares use each section's own total. A larger share after the optimization can result from less time spent elsewhere.

* In Chromium, secondary filters and coupling used 16.9% of Prelude samples and 16.5% during chords. Input and queue handling used 9.4% and 9.7%. Batched dispersion and dispatch used 2.7% and 2.4%. The filter and coupling figure includes scalar fallback, writes and other work in `finishExchange`. Only 6.8% of Prelude samples ended specifically in secondary `processLoopLoss`. These shares are not predicted speedups.
* Natively, primary reflection remains the largest measured phase. During the Prelude its SIMD path and dispatch accounted for 18.3% and scalar fallback for 7.0%. Sympathetic processing was close behind, with delay writes at 10.3% and resonance filtering at 10.1%. Secondary filters and coupling were 9.3%.

See the [complete phase counts](phase.csv), [stage breakdown](stage.csv), [leaf functions](leaf.csv) and [leaf functions by phase](detail.csv). Each stack contributes once per table. When a primary write calls secondary exchange, the nested work belongs to the secondary phase. Compiler inlining can leave work in the caller.

## Checks and limitations

Both engines matched the [previous PCM hashes](../exact/hashes.json) for the full minute, interleaved stereo on native and each channel separately on the web. The study pins the earlier dynamics code to keep strikes comparable across the Balanced default change. The results describe the experimental revised fit and its original strike settings.

The 88-key native run used Go 1.26.8, 128-frame stereo blocks and an unpaced 48 kHz render. It took 38.99 seconds. Section labels captured 3,879 samples including 58 during release, too few for fine comparisons. PCM was copied during rendering and hashed outside the labeled sections. Chromium 158.0.8127.18 ran separately with 36 keys, 11,250 muted 256-frame callbacks and 5,671,168 SIMD helper calls. The requested sampling interval was 500 µs. The callback wrappers captured 84,810 samples. Both runs used the 39-second Prelude, 18 seconds of sustained chords and three seconds of release. Use the [unprofiled runs](../exact/timing.csv) for deadline performance.

## Reproduction

Run from the root with Go SIMD support, wat2wasm, Node, Playwright and Chromium. Set NODE_PATH and CHROME as needed. Keep symbols enabled.

```sh
set -e
export S=scripts/steinway-physical/decay-study
export D=$(mktemp -d "$HOME/.cache/dwg-reprofile.XXXXXXXX")
export GOTMPDIR="$D" GOMAXPROCS=3 GOFLAGS=
go build -o "$D/studies" ./cmd/studies
"$D/studies" decay axis "$D" variable
for step in cpu-overlay live-native batch-overlay; do
  "$D/studies" decay "$step" "$D"
done
BATCH=1 "$D/studies" decay live-web "$D"
node "$S/exact.cjs" combined
wat2wasm "$D/exact.wat" -o "$D/web/axis.wasm"
for f in data.go dynamics.go; do git show "19b74d9:dynamics/$f" > "$D/$f"; done
node "$S/profile_combined.cjs"
GOOS=js GOARCH=wasm go build -tags pianoweb -overlay="$D/web_profile_combined.json" -o "$D/web/combined.wasm" ./cmd/piano-wasm
GOEXPERIMENT=simd go test -c -tags asm -overlay="$D/profile_combined.json" -o "$D/profile.test" ./piano
CPU_MODE=batch PROFILE_STEREO=1 "$D/profile.test" -test.run '^TestProfileDWG$' -test.v -test.cpuprofile="$D/native.pprof" > "$D/native.log"
for part in prelude chords release; do
  go tool pprof -traces -sample_index=samples -tagfocus=section=$part "$D/profile.test" "$D/native.pprof" > "$D/$part.traces"
done
node "$S/live_browser.cjs" --profile --stereo --exact combined
node "$S/profile_report.cjs" --combined
```

The report verifies audio and writes CSVs under `$D/combined-profile`.
