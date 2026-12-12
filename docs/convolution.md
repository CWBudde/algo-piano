# Body and room convolver extraction

The comparison uses commit `085a53e` and the extracted `internal/convolution`
package on Linux/amd64, Go 1.26.8, Ryzen 5 4600H. The package owns streaming,
partition scheduling and impulse response loading. The `piano` constructors
return aliases of the internal types, so calls to `Process` require no extra
dispatch. The defining package seen through reflection changes. Default
response selection, preset handling and signal routing remain in `piano`.

## Stereo comparison

Both builds produced the following SHA-256 digests of the entire interleaved
stereo stream, including the tail. Each render used `preset.LoadJSON`,
`piano.NewPiano(48000, 16, params)` and 2,250 calls to `Process(128)`.
Write each block to the hash with `binary.Write(h, binary.LittleEndian, block)`
before any conversion to PCM. Apply events before processing each zero-based
block.

| Preset | SHA-256 before and after |
| --- | --- |
| `assets/presets/fitted-c4-mayfly.json` | `a58d8b235056896ce68312a128293c75d95ff6f32a8626f4e610772b0785cdf6` |
| `assets/presets/default.json` | `e0135f028897c5e58022d92159e8bcf7d332429b3f0d021870620e6e92f8a78c` |

- Fitted C4 uses note 60 at velocity 118 in block 0 and note-off in block 1313.
- The dual-IR default uses sustain down and note 48 at velocity 92 in block 0,
  note 64 at 106 in block 100 and note 67 at 100 in block 200. Release keys
  in that order in block 400. Set sustain to 0.5 in block 700 and lift it in
  block 900.

## Cost per 128-frame callback

An initial seven-pair sweep pinned to one logical CPU was noisy. Room callback
times ranged from 90 to 354 µs in the original binary alone. The one-minute
load average reached 29 on 12 threads. The table uses ten fresh runs per
binary with identical work and alternating starting order. Each benchmark
iteration covers 32 callbacks, so divide the reported ns/op by 32.
CPU time includes process setup and uses user plus system time divided
by 5,120 callbacks. All times are medians in µs.

| Stage | CPU before | CPU after | Elapsed before | Elapsed after | Bytes / allocations before and after |
| --- | ---: | ---: | ---: | ---: | ---: |
| Mono body, 8,192 taps | 40.62 | 41.77 | 56.14 | 49.19 | 512 / 1 |
| Stereo room, 48,000 taps | 117.32 | 121.87 | 113.68 | 128.46 | 1,024 / 1 |

CPU medians differed by less than 4%. The elapsed room median rose by
about 15 µs, within the variation between runs. Both builds emitted identical
instruction sequences for the two `Process` methods and all compiled methods
of `blockStream`, `olaLane` and `lateConvolver` after normalizing package names,
addresses and whitespace in `go tool objdump`. These checks support unchanged
callback cost within measurement noise. This host load precludes a precise
latency estimate.

Build each binary in its corresponding checkout and run each stage separately.

```sh
go test -c -o /tmp/conv-before.test ./piano
go test -c -o /tmp/conv-after.test ./internal/convolution
for stage in Body Soundboard; do
  for binary in /tmp/conv-before.test /tmp/conv-after.test; do
    time "$binary" -test.run '^$' -test.cpu=1 -test.benchmem -test.benchtime=160x \
      -test.bench="${stage}ConvolverPartitionSize/nonuniform$"
  done
done
```

## Verification

Peak-relative error in `TestConvolverNonUniform` reached 2.097e-6 against
the existing 1e-5 limit. The convolver suite, engine allocation and IR tests,
host export contract and both WASM pedal cases passed. A separate caller
compiled against both public constructor signatures and all six methods
of each public convolver type.

```sh
go test -count=1 ./internal/convolution ./cmd/piano-wasm
go test -count=1 -run 'Alloc|Radiation|IR|Convolver' ./piano
GOOS=js GOARCH=wasm go test -count=1 -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" \
  -run TestWebNoteAndPedal ./cmd/piano-wasm
```
