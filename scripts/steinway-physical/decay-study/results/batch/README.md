# Yamaha C3 DWG under lower system load

The reference here is the [experimental revised fit](../followup/README.md) with the [combined gate and SIMD optimization](../cpu/README.md). This is separate from the approved Yamaha C3 playback bank. All builds used temporary Go overlays. There was no listening test.

## Native results

The 88-key engine ran the [live study](../live/README.md) twice without a reset for each row, with 128 stereo frames at 48 kHz and a 2.667 ms budget. Native and browser runs were sequential. On the 12-thread Ryzen 5 4600H, system idle time averaged 75% during each native run, sampled at ten-second intervals. This was one run per configuration, with ordinary OS scheduling.

| Processing | Mean ms | Calls over budget out of 45,000 | Late finishes |
|---|---:|---:|---:|
| Reference | 2.020 | 2,972 | 21,119 |
| Batched | 2.131 | 5,310 | 25,584 |
| Batched with simplified resonance | 1.540 | 845 | 7,334 |

[Section summaries](native.csv) and [one-second measurements](native-seconds.csv) separate the time spent processing from completion relative to a scheduled deadline. Waking up late or falling behind can cause late finishes even when a block takes less than 2.667 ms. The timer simulation cannot count audible dropouts. The previous busy run averaged 3.65 ms on the reference path.

Batching queues independent secondary string groups, including retrigger tails, and finishes the exchange within the same sample. The native kernel interleaves two groups of three strings, with one spare lane per group. In a [rotating comparison](matched.csv) of 4,500 identical blocks, reference and batched processing took 2.060 and 2.071 ms. The simplified path took 1.251 ms. [Per-second results](matched-seconds.csv) show 17 auxiliary groups awake after twelve seconds with simplified resonance, versus 31 with the reference.

A separate [eight-lane experiment](avx.csv) packed and unpacked pairs of notes at each dispersion stage on a GOAMD64=v3 build. Batched processing averaged 11.60 ms against 2.10 ms for its own control. The slowdown [varied substantially](avx-seconds.csv). Its cause is unresolved. The longer trials used the four-lane implementation.

## Signal checks

For unstruck three-string groups the approximation drives only the middle string, scales its radiation to match the coherent sum of input and output weights, and omits the secondary return. A strike restores full processing through the release until the group retires. This simplifies both unison beating and sympathetic motion. The other strings do not acquire the sympathetic history that they would have had before a strike.

* Batching alone matched every stereo sample in the twelve-second passage and [six mixed-note checks](differences.csv) at 44.1 and 48 kHz. The relative RMS difference for the simplified path was −75.20 dB on the passage. It ranged from −92.20 to −85.47 dB with no or half pedal and rose to −69.34 and −69.61 dB with full pedal. The passage and full-pedal checks missed the earlier −80 dB target.
* All [270 isolated hold digests](../cpu/holds.csv) matched with simplified resonance. They cover the 45 secondary keys at velocities 32, 80 and 127 and both rates. F4 retired and reactivated correctly.
* All [18 release tests](release.csv) passed the peak and decay limits. Maximum level changes against the combined gate and SIMD reference were 0.15 dB held, 0.61 dB released and 0.38 dB after repeated strikes. The 0.61 dB change occurred in a tail already about 135 dB below its starting level.

## Browser results

Chromium 158.0.8127.18 ran one muted 60-second pass per mode using the demo's 36-key DWG engine and ScriptProcessor callback on a blank page. The 256 stereo frames per callback allow 5.333 ms at 48 kHz. The browser has 30 secondary groups and omits notes outside C3–B5. Each run includes 11,250 callbacks. The JavaScript counter measures calls to the SIMD helper only.

Batched dispersion passes a pointer table to the WebAssembly helper once per sample with pending work. This cut calls by 95.5% and preserved the [left-channel digest](left-sha256.json) from the earlier run. Mean callback cost fell only 5.4%. Most of the computation remains in the engine.

| Processing | Span for 60 s | Mean ms | 95th percentile ms | Over budget | SIMD calls |
|---|---:|---:|---:|---:|---:|
| Reference | 73.33 s | 6.457 | 8.5 | 10,327 | 63,287,155 |
| Batched | 69.41 s | 6.111 | 8.2 | 9,816 | 2,835,584 |
| Batched with simplified resonance | 60.02 s | 4.978 | 6.8 | 4,636 | 2,835,584 |

The simplified version finished in real time overall, yet 41.2% of callbacks exceeded budget. [Callback summaries](browser.csv) and [per-second results](browser-seconds.csv) show substantial variation. Callbacks can arrive in bursts. A 60-second span does not establish glitch-free playback.

The [left-channel difference](browser-residual.csv) relative to the reference was −76.25 dB RMS overall, −79.02 dB in the Prelude, −71.36 dB under repeated sustained chords and −63.74 dB during the final release. The release had the smallest absolute peak error, about 0.000016. The relative figure increases as the reference fades. These measurements do not establish audibility.

## Recommendation

Keep the approved bank unchanged. Retain the exact batch path for browser research. On native, the existing four-lane reference is preferable to the additional queue. The largest measured saving came from simplifying sympathetic strings, with the largest relative change under sustain and release. A next experiment could preserve all three strings for the strongest sympathetic responses and approximate only the weakest. Check the same full-pedal residuals and deadline counts before considering adoption.

## Reproduction

Use the [CPU setup](../cpu/README.md) through `decay cpu-overlay` in a fresh scratch directory, then run these commands from the repository root. Use the same Chromium, Playwright, wat2wasm and downloadable-bank API as the [live study](../live/README.md). Set NODE_PATH and CHROME as needed. Run each timing test on its own.

```sh
set -e
"$STUDIES" decay live-native "$D"
GOEXPERIMENT=simd go test -c -tags asm -overlay="$D/cpu-live.json" -o "$D/before.test" ./piano
CPU_MODE=both "$D/before.test" -test.run '^TestLive$' -test.v > "$D/before.log"

# Eight-lane diagnostic on AVX2 hardware
AVX=1 "$STUDIES" decay batch-overlay "$D"
GOEXPERIMENT=simd GOAMD64=v3 go test -c -tags asm -overlay="$D/batch.json" -o "$D/paired.test" ./piano
"$D/paired.test" -test.run '^TestMatchedLive$' -test.v > "$D/avx.log"

"$STUDIES" decay batch-overlay "$D"
GOEXPERIMENT=simd go test -c -tags asm -overlay="$D/batch.json" -o "$D/multi.test" ./piano
"$D/multi.test" -test.run '^TestMatchedLive$' -test.v > "$D/matched.log"
for mode in cheap batch; do
  CPU_MODE="$mode" "$D/multi.test" -test.run '^TestLive$' -test.v > "$D/$mode.log"
done
"$D/multi.test" -test.run '^TestCPU(Held|Rearm|Compare)$' -test.parallel 3 -test.v > "$D/check.log"
ONLY=refined CPU_MODE=cheap "$D/multi.test" -test.run '^TestKeyboardRelease$' -test.parallel 2 -test.v > "$D/release.log"

unset GOEXPERIMENT
export BATCH=1
"$STUDIES" decay batch-checks "$D"
"$STUDIES" decay live-web "$D"
node "$S/live_browser.cjs" --batch
"$STUDIES" decay live-report "$D"
```

The tables go into `$D/batch`. The two approximate comparisons record measured residuals. The previous −80 dB criterion is reported separately from the checks for finite output and exact agreement between the reference and batching.
