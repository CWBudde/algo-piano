# Yamaha C3 DWG sympathetic injection and chord timing

**Stop here and keep secondary SIMD as the study baseline.** Caching the sympathetic tap preserved audio and saved about 0.03 ms per native block and 0.09 ms per browser callback. Browser over-budget counts improved in both passes. Native counts were mixed. The small mean savings and uncertain native benefit do not warrant changing playback defaults or pursuing more tuning in this study.

| Platform | Build | Mean ms, first | Mean ms, reverse | Over budget, both passes |
|---|---|---:|---:|---:|
| Native | Secondary SIMD | 1.811 | 1.788 | 939 / 45,000 (2.09%) |
| Native | Cached tap | 1.773 | 1.767 | 1,048 / 45,000 (2.33%) |
| Chromium | Secondary SIMD | 4.235 | 4.172 | 1,655 / 22,500 (7.36%) |
| Chromium | Cached tap | 4.129 | 4.096 | 1,299 / 22,500 (5.77%) |

Mean processing cost fell 1.6% natively and 2.2% in Chromium. All six native renders and all four browser renders matched the previous stereo hashes within each platform. See [control and cached tap digests](hashes.json). The cached build also matched all 270 isolated hold hashes, six mixed-note comparisons and 18 release measurements at the reported precision. F4 retired and reactivated correctly.

## Native chord timing

The [previous study](../secondary/README.md) saw over-budget chord blocks rise from 490 to 542 after secondary SIMD. That increase did not repeat here. In the first pass secondary SIMD reduced the count from 193 to 175 and in the reverse pass from 157 to 128. Across the four passes from both studies, the counts were 840 before and 845 after secondary SIMD out of 27,000 each. This gives little evidence of a consistent regression.

| Native build | Strike | Rest of first 40 ms | Later | All chord blocks |
|---|---:|---:|---:|---:|
| Combined, before secondary SIMD | 20 | 48 | 282 | 350 |
| Secondary SIMD | 22 | 34 | 247 | 303 |
| Secondary SIMD with cached tap | 22 | 28 | 311 | 361 |
| Blocks tested per build | 36 | 504 | 12,960 | 13,500 |

These are over-budget counts from the two new passes per build. The strike block includes handling eight note-on events. Across the three builds, 64 of 108 strike blocks exceeded budget (59.3%), compared with 840 of 38,880 later blocks (2.2%). The strike is the highest-risk moment. Most misses occurred later because those blocks dominate the workload.

The cached tap changed the chord count by −1 on the first pass and +59 on the reverse pass. Of the 59 extra misses, 58 occurred after the first 40 ms. The two builds had the same total number of strike misses. This variation cannot be attributed to strike handling alone. Two runs per build on a normally scheduled host do not establish that caching caused the extra misses.

## Scope and checks

This study changes only the sympathetic injection offset. Each waveguide caches the result of `injectionOffset(.82)` when the initial or fitted delay length is established. The per-sample write still uses the current cursor and the same gain, wrapping and filtering. Retrigger copies have the same delay length. The change exists in [temporary build overlays](../../injection.cjs) only.

The comparison uses the [secondary SIMD build](../secondary/README.md) as the control for the cached tap. The native runs also include the [preceding combined build](../exact/README.md) to check the earlier sustained-chord result. All use the experimental Yamaha C3 fit and the original strike settings from 19b74d9. They use the same local setup as the secondary study with Go 1.26.8, Chromium 158.0.8127.18 and 48 kHz stereo. No profiling or simultaneous timing runs.

One pass covers the 39-second Prelude, 18 seconds of repeated chords and three seconds of release. The second pass reverses the order. The native keyboard has 88 keys and a 128-frame budget of 2.667 ms. The muted browser demo callback has 36 keys and a 256-frame budget of 5.333 ms. Processing includes MIDI dispatch. Native late finishes also reflect schedule drift and wake-up delay. Neither metric measures audible interruptions.

The native chord section strikes eight notes on each whole second. The [block breakdown](chords.csv) separates the first block, the next 14 blocks through 40 ms, and the remaining 360 blocks per second. The 40 ms split is descriptive. All processing durations come from the existing timer. The test emits the individual block data after rendering. See also [section results](timing.csv) and [one-second results](seconds.csv).

## Reproduction

Use the prerequisites from the [secondary study](../secondary/README.md). Run from the repository root with NODE_PATH and CHROME set for the local browser as necessary.

```sh
set -e
export S=scripts/steinway-physical/decay-study
export D=$(mktemp -d "$HOME/.cache/dwg-inject.XXXXXXXX")
export GOTMPDIR="$D" GOMAXPROCS=3 GOFLAGS=
go build -o "$D/studies" ./cmd/studies
"$D/studies" decay axis "$D" variable
for step in cpu-overlay live-native batch-overlay; do
  "$D/studies" decay "$step" "$D"
done
BATCH=1 "$D/studies" decay live-web "$D"
node "$S/exact.cjs" combined
for f in data.go dynamics.go; do git show "19b74d9:dynamics/$f" > "$D/$f"; done
node "$S/profile_combined.cjs"
node "$S/secondary.cjs"
wat2wasm "$D/exact.wat" -o "$D/web/axis.wasm"
wat2wasm "$D/secondary.wat" -o "$D/web/filtered.wasm"
GOOS=js GOARCH=wasm go build -tags pianoweb -overlay="$D/web_profile_combined.json" -o "$D/web/combined.wasm" ./cmd/piano-wasm
GOOS=js GOARCH=wasm go build -tags pianoweb -overlay="$D/web_secondary.json" -o "$D/web/secondary.wasm" ./cmd/piano-wasm
node "$S/injection.cjs"
GOOS=js GOARCH=wasm go build -tags pianoweb -overlay="$D/web_injection_study.json" -o "$D/web/injection.wasm" ./cmd/piano-wasm
for m in combined secondary injection;do
  GOEXPERIMENT=simd go test -c -tags asm -overlay="$D/${m}_study.json" -o "$D/$m.test" ./piano
done
"$D/injection.test" -test.run '^TestCPU(Compare|Held|Rearm)$' -test.parallel 3 -test.v > "$D/check.log"
ONLY=refined CPU_MODE=batch "$D/injection.test" -test.run '^TestKeyboardRelease$' -test.v > "$D/release.log"
node "$S/live_browser.cjs" --stereo --exact secondary
node "$S/live_browser.cjs" --stereo --exact injection
for m in combined secondary injection injection.repeat secondary.repeat combined.repeat; do
  CPU_MODE=batch "$D/${m%%.*}.test" -test.run '^TestLive$' -test.v > "$D/$m.native"
  grep stereo "$D/$m.native"
  awk -F, '/^[0-9]+,/{s+=$2;o+=$6;if($1>=39&&$1<57)c+=$6}END{print FILENAME,s/60,o,c}' "$D/$m.native"
done
node "$S/live_browser.cjs" --repeat --stereo --exact injection secondary
node "$S/exact_report.cjs" --injection
```

The report checks the audio and writes summaries under `$D/injection-results`.
