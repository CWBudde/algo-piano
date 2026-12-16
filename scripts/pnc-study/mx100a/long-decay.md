# MX100A Modal · longer sustain

[Switch between A and B](../../../out/mx100a-decay/index.html) ·
[A · Previous](../../../out/mx100a-decay/original.mp3) ·
[B · Long decay](../../../out/mx100a-decay/revised.mp3) ·
[Coefficients](long-decay.json.gz) · [Measurements](long-decay.csv)

**Listen at 0:05 and 0:34.** The previous fit continued the relatively
fast initial decay after the reference notes had begun fading more slowly.
B fits both parts of the envelope independently. The final E5 at velocity
62, played alone and held for two seconds, ends up 30.5 dB below its
initial level in B versus 46.5 dB below in A.

A is byte-identical to B from the [preceding comparison](continuous.md).
Both tracks are dry 40-second renders of the same performance with fixed
gain and decoded loudness of −21.0 LUFS. True peaks are −3.3 and −3.2 dBTP.
No plugin or web defaults changed.

## What the fit uses

The Disklavier recordings still supply the six measured attacks. There
are no dependable held Disklavier recordings for the long decay. These
numbers measure agreement with the five reference pianos used for fitting.
They cannot establish authenticity or listener preference.

[The fitter](../../../internal/study/mx100a/decay.go) reads up to five seconds from each of 1,320
prepared strikes. It measures up to 24 stretched partials below 11.5 kHz
in 17 overlapping or spaced 200 ms Hann windows through 4.9 seconds.
It subtracts energy estimated on either side of each partial and requires
the band power to exceed five times that background. Two consecutive
misses end tracking. Frames with insufficient tonal energy are excluded.
At three seconds 985 of 1,320 recordings retained usable tone, and at
4.9 seconds 896 did.

For each partial, the fitter pools changes relative to 350 ms across
layers and then pianos. It requires three libraries, falls back to the
key's overall tonal decay for poorly resolved partials, and smooths
across adjacent keys. A grid search estimates the fast rate, slow rate
and slow component's share separately. The predicted power includes the
interference between the two slightly detuned modes at their existing
frequencies. The phase relationship is aligned at 350 ms. The amplitudes
are regularized across keys and the change is projected onto the existing
short-lived attack modes. A measured level correction around 100 ms and
a smoothed sustain correction compensate for residual errors.

All 12,672 pole frequencies are unchanged. The engine's original key
release and pedal behavior remains in use.

## Checks

[The validation script](../../../internal/study/mx100a/decay.go) renders each key at velocities
32, 80 and 127 and measures RMS in 100 ms windows **centered** at the
listed times relative to the first 100 ms. Its target for each key and
velocity is the median of at least three supported recordings. Blank
reference cells in the CSV indicate insufficient support. Medians use
the same supported strikes in both renders. These centered windows differ
slightly from the earlier diagnostic's windows ending on whole seconds.

| Time | C4–B4 reference | A | B | C5–B5 reference | A | B |
|---|---:|---:|---:|---:|---:|---:|
| 0.10 s | −0.34 | −0.18 | −0.03 | −0.99 | −2.37 | −1.53 |
| 0.35 s | −7.40 | −7.18 | −6.79 | −12.13 | −11.72 | −11.70 |
| 0.75 s | −17.43 | −18.74 | −16.88 | −21.00 | −21.49 | −21.42 |
| 1.50 s | −23.08 | −38.10 | −24.60 | −26.75 | −37.37 | −28.05 |
| 2.00 s | −25.35 | −49.55 | −26.56 | −28.87 | −47.40 | −30.38 |
| 3.00 s | −29.56 | −65.79 | −29.50 | −35.43 | −65.97 | −35.02 |

| Time | Supported strikes | A mean absolute error, dB | B mean absolute error, dB |
|---|---:|---:|---:|
| 0.10 s | 261 | 0.90 | 0.64 |
| 0.35 s | 258 | 1.11 | 0.92 |
| 0.75 s | 250 | 1.68 | 1.77 |
| 1.50 s | 227 | 6.22 | 1.84 |
| 2.00 s | 219 | 11.25 | 1.83 |
| 3.00 s | 199 | 19.31 | 1.73 |

The main regression is in C6–C8 at 750 ms, where mean absolute error
rises from 2.93 to 3.88 dB. Only 11 upper-register strikes have a reliable
three-second target. At velocity 60, median neighboring decay differences
at the twelve boundaries touching measured keys fell from 0.82 to 0.30 dB
using the [earlier metric](playback.md). The measured spectral-peak step
error changed from 0.23 to 0.27 cents.

The 22,352 single-key velocity checks passed at 44.1 and 48 kHz. Initial
200 ms levels stayed within 0.00028 dB of A and increased at every step.
The full keyboard, Prelude and all six key-release and pedal tests passed.

## Reproduce

Use the [previous source layout](README.md#playback-checks-and-reproduction)
with a fresh scratch directory D and a new output directory DEST.
Run from the repository root with Go and FFmpeg.

```bash
s=scripts/pnc-study/mx100a
export GOTMPDIR="$D"
. scripts/studies.sh "$D"
bash scripts/steinway-physical/globalfit/build.sh "$D"
"$STUDIES" mx100a long-decay "$D"
"$STUDIES" mx100a decay-check "$D" "$D/long-decay.json.gz"
printf '{"Replace":{"%s/piano/mxrelease_test.go":"%s/%s/release_test.go.in","%s/piano/mxlisten_test.go":"%s/%s/listen_test.go.in"}}' \
  "$PWD" "$PWD" "$s" "$PWD" "$PWD" "$s" > "$D/tests.json"
go test -overlay="$D/tests.json" -c -o "$D/tests" ./piano
export MX_BANK="$D/long-decay.json.gz"
old="$PWD/$s/continuous.json.gz"
(cd piano && MX_AUDIO="$D/old.f32" MX_BANK="$old" "$D/tests" -test.run '^TestMX100A$')
(cd piano && MX_AUDIO="$D/new.f32" "$D/tests" -test.run '^TestMX(Release|100A)$')
"$STUDIES" mx100a compare "$D" "$DEST" --decay
```

Adapted from Riccardo Simionato's [PianoNotesCollection v1](https://doi.org/10.5281/zenodo.7620389)
([CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)) with the
[five reference libraries](../../steinway-physical/full-range/README.md).
