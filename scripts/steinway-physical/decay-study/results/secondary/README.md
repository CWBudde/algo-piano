# Yamaha C3 DWG secondary loss and DC filtering

**Keep the extended SIMD path in the study.** It preserved stereo output and reduced average processing time in both run orders on both platforms. Web callbacks still exceeded their budget about 7% of the time. The native chord section also needs further investigation before deployment. No shipping assets or playback code changed.

## Two one-minute passes per build

| Platform | Build | Mean ms, first | Mean ms, reverse | Over budget, both passes |
|---|---|---:|---:|---:|
| Chromium | Combined control | 4.430 | 4.404 | 2,061 / 22,500 (9.16%) |
| Chromium | Secondary SIMD | 4.237 | 4.118 | 1,567 / 22,500 (6.96%) |
| Native | Combined control | 1.841 | 1.861 | 1,633 / 45,000 (3.63%) |
| Native | Secondary SIMD | 1.784 | 1.818 | 1,384 / 45,000 (3.08%) |

Mean processing time fell by 5.4% in Chromium and 2.7% natively. The browser budget was 5.333 ms. Both builds made 5,671,168 SIMD helper calls per browser pass. Browser sustained chords improved from 773 to 654 over-budget callbacks out of 6,750.

The native budget was 2.667 ms. The Prelude accounted for most of the native improvement. During sustained chords, mean time fell from 1.929 to 1.902 ms but over-budget blocks rose from 490 to 542 out of 13,500. The first pair improved from 273 to 253 and the reverse pair worsened from 217 to 289. Two passes do not establish whether the difference is systematic.

## Signal checks

All eight full-minute renders matched the previous [combined reference](../exact/hashes.json) within their platform, with [SHA-256 digests](hashes.json) over interleaved stereo on native and each channel separately on the web. All [270 isolated hold digests](../cpu/holds.csv) matched across 45 secondary keys, three velocities and two sample rates. All six mixed-note checks had zero peak difference at 44.1 and 48 kHz with pedal positions 0, 0.5 and 1. The F4 retirement and reactivation test passed. The 18 [release measurements](../cpu/release.csv) matched the earlier `both` rows at the reported precision.

## What changed

Both builds start from the [combined study](../exact/README.md) with the earlier strike response pinned as in the [CPU profile](../combined-profile/README.md). The only experimental change is in the batched secondary path. For eligible three-string groups the SIMD kernel applies the low-pass, optional shelf, reflection gain and DC blocker immediately after the six dispersion stages. The coupling calculation still runs in its original order, using the filtered secondary output. The primary path, quiet gate and sympathetic response stay the same.

The [overlay generator](../../secondary.cjs) uses the primary filter equations and state layout for the secondary axis. Native processing retains interleaved pairs and handles an odd last group. The browser uses the existing batch call with an extended WebAssembly loop. The fallback keeps scalar filtering. Each group owns its history, copied on retrigger and cleared on reset and retirement. Damper updates refresh the secondary reflection gain. The study assumes fixed filter calibration and routing while a note rings.

## Test setup

Each pass plays a minute at 48 kHz, with 39 seconds of the Prelude, 18 seconds of repeated chords under sustain and three seconds of release. The native engine covers 88 keys at 128 stereo frames per block. Muted headless Chromium uses the 36-key C3–B5 demo callback with 256 stereo frames. The first pass ran control then extended SIMD. The second reversed that order. All timed runs were sequential and unprofiled on the same host with Go 1.26.8 and Chromium 158.0.8127.18.

[Timing by section](timing.csv) and [one-second results](seconds.csv) count callbacks by their first frame. Over-budget counts compare processing time including MIDI dispatch to the buffer duration. Native late finishes also include wake-up delay and accumulated backlog. Timing does not count audible interruptions. Browser timing resolution is about 0.1 ms. The two platforms have different workloads.

## Reproduction

Run from the root with Go experimental SIMD, wat2wasm, Node, Playwright and Chromium. Set NODE_PATH and CHROME for the local browser as necessary. The two dynamics files come from the same commit used in the previous profile and are overlaid only in scratch builds.

```sh
set -e
export S=scripts/steinway-physical/decay-study
export D=$(mktemp -d "$HOME/.cache/dwg-secondary.XXXXXXXX")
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
for m in secondary combined_control; do
  GOEXPERIMENT=simd go test -c -tags asm -overlay="$D/$m.json" -o "$D/$m.test" ./piano
done
"$D/secondary.test" -test.run '^TestCPU(Compare|Held|Rearm)$' -test.parallel 3 -test.v > "$D/check.log"
ONLY=refined CPU_MODE=batch "$D/secondary.test" -test.run '^TestKeyboardRelease$' -test.v > "$D/release.log"
node "$S/live_browser.cjs" --stereo --exact combined
node "$S/live_browser.cjs" --stereo --exact secondary
run_native() {
  CPU_MODE=batch "$D/$1.test" -test.run '^TestLive$' -test.v > "$D/$2.native"
  grep stereo "$D/$2.native"
  awk -F, '/^[0-9]+,/{s+=$2;o+=$6}END{print FILENAME,s/60,o}' "$D/$2.native"
}
run_native combined_control combined
run_native secondary secondary
run_native secondary secondary.repeat
run_native combined_control combined.repeat
node "$S/live_browser.cjs" --repeat --stereo --exact secondary combined
node "$S/exact_report.cjs" --secondary
```

The report verifies audio and writes the summaries under `$D/secondary-results`.
