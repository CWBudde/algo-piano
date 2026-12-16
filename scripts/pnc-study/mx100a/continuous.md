# MX100A Modal · continuous 88-key reconstruction

[Switch between A and B](../../../out/mx100a-comparison/index.html) ·
[A · Original](../../../out/mx100a-comparison/original.mp3) ·
[B · Revised](../../../out/mx100a-comparison/revised.mp3) ·
[Revised coefficients](continuous.json.gz)

**B starts selected.** Listen to the top A of the first chord, then compare
the mixed chords starting at 5.25 seconds. The offline page starts both
tracks on the same audio clock and changes gain when you switch.

The two dry renders use the same 40-second Prelude performance, the same
pedal events and the same 48 kHz Go engine. Gain is fixed for the duration
of each track (+5.2 dB on A and +5.1 dB on B). Both decoded 320 kb/s MP3s
measure −21.0 LUFS with true peaks of −3.2 and −3.3 dBTP respectively.
A uses the original coefficients. The older standalone demo used dynamic
normalization, so use the paired files for comparison.

## What changed

The [earlier investigation](investigation.md) found that all 42 Disklavier
recordings faded rapidly. Their release times are unknown. This revision
uses them primarily to estimate the attack and touch response. It predicts
the ringing part of **every** key from the other pianos, including the six
measured pitches. The result remains experimental. There is no independent
recording of the MX100A sustaining these pitches to validate the tail.

- **Scale.** Fit a [robust spline](scale.md) to the five reference pianos
  for tuning in cents and log₂ inharmonicity. Align each curve to the median
  residual of the six Disklavier keys. Above E5, where the stiffness
  measurements become unreliable, taper the final slope toward zero.
- **Attack.** Start with the earlier bank's retuned complex excitations.
  For inferred keys, combine the reference attack shape with the estimated
  Disklavier response. Use a stronger instrument-specific correction for
  velocity-dependent brightness. Recheck brightness in a rendered strike.
  Smooth both brightness and initial levels with a penalty on squared
  changes between semitones, weighting measured keys more heavily.
- **Ringing strings.** Measure up to 24 partials per key below 11.5 kHz
  in 100 ms windows centered at 50, 350 and 750 ms. Use the smoothed
  median across Steinway B, Yamaha C5, Yamaha C3, Kawai Grand and Meta
  Upright. Each ringing partial uses two slightly detuned poles with
  different decay rates. Their relative amplitudes reflect both the
  attack and the reference sustain spectrum. The unison spread is a
  modeling choice. No separate soundboard equalizer was fitted.
- **Handover.** Solve for the remaining short-lived poles by regularized
  least squares. The target follows the retuned attack through 55 ms and
  eases into the sustained response by 155 ms. The bank retains exactly
  144 poles per key. All poles play through the existing Modal engine,
  including its usual damper and pedal behavior.

## Checks on the packed bank

Isolated strikes at the actual score velocities compare RMS at 0–100 ms
and 300–400 ms. Every score event has at least 400 ms before release or
restrike when sustain is taken into account.

| Loss in dB | A | B |
|---|---:|---:|
| Opening A1, A2, A3 | 1.74, 3.81, 25.39 | 2.07, 3.15, 5.68 |
| Median of 72 strikes on measured pitches | 31.45 | 6.91 |
| Median of 149 nearby strikes in G♯3–F5 | 4.71 | 6.99 |
| Measured strikes losing at least 20 dB (count) | 72 | 0 |

At velocity 60, the twelve adjacent intervals touching measured keys show
the following median absolute changes. See [playback metrics](playback.md)
for window definitions. The pitch estimate uses a spectral peak and can
shift with beating and decay.

| Adjacent difference | A | B |
|---|---:|---:|
| Decay between 0–200 and 600–800 ms | 23.91 dB | 0.82 dB |
| Departure from a 100-cent semitone | 15.01 cents | 0.23 cents |
| Initial level | 1.46 dB | 0.95 dB |
| High-band fraction | 9.41 dB | 3.30 dB |

The smoothing costs some attack accuracy. Mean 100 ms high-band error on
the 18 fitted strikes rose from 0.14 to 0.34 dB. On the 24 withheld strikes
it fell from 0.51 to 0.44 dB. The corresponding shape distance increased
from 0.0160 to 0.0174 on those withheld strikes.

All 22,352 single-key velocity checks passed at 44.1 and 48 kHz. Minimum
level rise was 0.120 dB, maximum deviation from the designed level curve
was below 0.00018 dB and peak magnitude was below 0.310. The full-bank
test checked all 88 keys at velocity 127 and the Prelude peaked at 0.3814.
At velocity 60 on each measured key, releasing with sustain down kept
the level within 2 dB of holding. Releasing without sustain reduced the
level by at least 58 dB, and lifting the pedal after release by at least
93 dB relative to leaving it down.

## Reproduction

Use the [prepared libraries and software](README.md#playback-checks-and-reproduction)
from the earlier study. Run from the repository root with a fresh system
scratch directory D containing the source links from sources.json.
DISK2 contains extracted NPZs and I/src. DEST must be a new directory.
The comparison and pedal checks can also run on the supplied banks
without rerunning the fit.

```bash
s=scripts/pnc-study/mx100a
export PYTHONDONTWRITEBYTECODE=1 OPENBLAS_NUM_THREADS=1 GOTMPDIR="$D"
bash scripts/steinway-physical/globalfit/build.sh "$D"
python3 "$s/continuous.py" "$D"
python3 "$s/check_continuous.py" "$D" "$DISK2" "$D/continuous.json.gz"
printf '{"Replace":{"%s/piano/mxrelease_test.go":"%s/%s/release_test.go.in","%s/piano/mx100a_test.go":"%s/%s/listen_test.go.in"}}' \
  "$PWD" "$PWD" "$s" "$PWD" "$PWD" "$s" > "$D/check.json"
go test -overlay="$D/check.json" -c -o "$D/check" ./piano
export MX_BANK="$D/continuous.json.gz"
"$D/check" -test.run '^TestMXRelease$' -test.v
old="$PWD/$s/modal.json.gz"
(cd piano && MX_AUDIO="$D/old.f32" MX_BANK="$old" "$D/check" -test.run '^TestMX100A$')
(cd piano && MX_AUDIO="$D/new.f32" "$D/check" -test.run '^TestMX100A$')
python3 "$s/compare.py" "$D" "$DEST"
```

Adapted from Riccardo Simionato's [PianoNotesCollection v1](https://doi.org/10.5281/zenodo.7620389)
([CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)). See the
[reference library credits](../../steinway-physical/full-range/README.md)
for the five additional pianos and recording preparation.
