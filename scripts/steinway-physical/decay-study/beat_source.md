# What needs to beat on the Yamaha C3?

Both note targets are pitch-shifted Headroom recordings. The [uncropped source reader](../../../internal/study/decay/focus.go) reproduces the original transposition and verifies the first five seconds against the prepared recordings. The velocities below mean 32, 80 and 127 in that order. References share the same preparation and sample mapping used to fit the instrument.

## F4

The second partial dips near the third partial's crest. At velocity 80 the second partial measures −42.86 dB at 3.00 s and the third measures −36.65 dB. The second then rises to −32.39 dB at 3.90 s. Matching the summed note level alone can obscure this change in tone.

| Partial | Feature | Soft | Middle | Loud |
|---|---|---:|---:|---:|
| Second | First measured dip, s | 2.95 | 3.00 | 3.10 |
| Third | Crest near that dip, s | 2.75 | 3.00 | 3.20 |
| Second | Recovery, dB | 9.36 | 10.47 | 11.15 |
| Second | Next dip, s | 4.65 | 4.65 | 4.80 |
| Second | Following crest, s | 5.45 | 5.50 | 5.70 |

In the second partial the dominant late spectral peak has a neighbor 0.25–0.26 Hz higher and another 0.38–0.41 Hz lower. In the third partial the two strongest peaks are separated by 0.36–0.38 Hz. These separations suggest several interfering components. They do not predict the entire time course individually.

## E5

The fundamental's two strongest late peaks are separated by about 0.28–0.30 Hz. A single sinusoidal envelope at that rate would miss the short, deep dip just before 3 s. Across 300 ms bracketing that minimum, the signal rotates by 111°, 145° and −177° relative to the strongest late carrier. Across the same interval around the following crest the shifts are −15°, −7° and −4°. These measurements support tracking the complex phase change alongside the level.

| Fundamental feature | Soft | Middle | Loud |
|---|---:|---:|---:|
| Dip near 3 s, s | 2.95 | 2.90 | 2.80 |
| Following crest, s | 3.50 | 3.50 | 3.45 |
| Recovery, dB | 13.63 | 25.10 | 23.38 |
| Dip near 5.3 s, s | 5.35 | 5.30 | 5.20 |
| Crest near 7.3 s, s | 7.45 | 7.35 | 7.15 |
| Recovery between these landmarks, dB | 21.65 | 14.77 | 7.35 |

## Method and limitations

[Measurements](beat_source.csv) use complex demodulation with 250 ms Hann windows stepped every 50 ms. Levels are partial RMS relative to the recording's first 100 ms broadband RMS. The [script](../../../internal/study/decay/beats.go) finds extrema in fixed windows chosen after inspecting the signals. These landmarks describe the source and exclude some intervening oscillations. Treat levels below −55 dB and phase changes at deep minima cautiously because of background noise. Residual phase uses the shortest signed angular difference across samples 150 ms either side of the event. The three peaks in descending level order come from a Hann-windowed spectrum of the demodulated signal from 2.05 through 10.70 s. Padding gives a 0.005 Hz frequency grid. The underlying resolution is about 0.12 Hz before window broadening. Peaks can also reflect modulation or drift.

From the repository root run `go run ./cmd/studies decay beat-source "$D"` with the same prepared and raw inputs used by the [focus study](results/focus.md). It prints the CSV to standard output.
