# Steinway B · low-frequency motion in the treble recordings

**20 December 2026 · A weak, slower response is worth testing below 450 Hz.**
The low-frequency waveform recurs across strikes. Its level relative to
the fundamental falls by about 25 dB from soft to loud on both D7 and F7.
Two decay rates predicted the **shape of low-band power** on omitted
development keys with 1.38 dB mean absolute error through 555 ms. One
rate gave 3.68 dB. The result provides clues for a physical model.
It does not identify a particular body mode or predict the improvement
in the [full spectral score](bridge-loop.md).

[Strikes](../../internal/study/prediction/treblebody/strikes.csv) ·
[Frequency bands](../../internal/study/prediction/treblebody/bands.csv) ·
[Waveform comparisons](../../internal/study/prediction/treblebody/pairs.csv) ·
[Analysis](../../internal/study/prediction/reports/treble.go)

## How does the low sound change with touch?

This study covers the six treble keys from the 24-key development panel,
at Iowa pp, mf and ff. All eight reserved keys remain closed.
The [earlier study](soft-treble.md) examined frequencies below 1.2 kHz.
Here the ceiling is 700 Hz, below even the A5 fundamental. H1 sums the
bins within 80 Hz of each nominal equal-tempered fundamental. The table
compares low-band power with H1 in the first two Hann frames.
A common gain on a recording cancels in the ratio.

| Key | pp, dB | mf, dB | ff, dB | Strongest low peak at pp / mf / ff, Hz |
|---|---:|---:|---:|---|
| A5 | −14.82 | −18.08 | −20.80 | 477 / 434 / 433 |
| C6 | −9.27 | −17.01 | −21.42 | 477 / 478 / 478 |
| E6 | −13.82 | −22.57 | −28.62 | 478 / 478 / 478 |
| A6 | −6.92 | −11.63 | −21.71 | 478 / 478 / 478 |
| D7 | +8.71 | −5.54 | −16.04 | 429 / 479 / 479 |
| F7 | +16.18 | −0.06 | −8.71 | 384 / 386 / 318 |

All six ratios fall as the playing gets louder. A velocity-independent
boost applied directly to H1 would miss this behavior. An impact-driven
body response could grow more slowly with hammer speed than the treble
fundamental. The recording ratios alone cannot tell whether the hammer,
the string response or the radiation needs to change.

The peak column uses a 128 ms Hann window zero-padded to a 1 Hz grid,
searching from 150 to below 700 Hz. Twelve of 18 peaks fall between
477 and 479 Hz. The finite window limits resolution. The 429 and 384 Hz
peaks on soft D7 and F7 are consistent with the earlier 422 and 387 Hz
bins from shorter windows.

## Which frequencies persist?

Each cell averages the corresponding share of 155–700 Hz power over
six keys at the indicated dynamic. Each key gets equal weight.
There is no background subtraction.

| Dynamic and window | 155–300 Hz | 300–450 Hz | 450–520 Hz | 520–700 Hz |
|---|---:|---:|---:|---:|
| pp attack | 9.8% | 50.3% | 21.9% | 18.0% |
| pp transition | 10.9% | 70.7% | 8.6% | 9.8% |
| pp middle | 31.3% | 42.7% | 10.9% | 15.1% |
| pp late | 38.3% | 38.5% | 8.6% | 14.6% |
| pp 2.5–3.5 s | 37.2% | 38.9% | 8.7% | 15.2% |
| ff attack | 13.5% | 37.6% | 23.2% | 25.7% |
| ff transition | 26.0% | 42.1% | 9.2% | 22.7% |
| ff middle | 58.6% | 21.2% | 4.9% | 15.2% |

A long ring at 478 Hz alone would put too much weight on the attack
peak. The middle shifts toward lower frequencies. Omitting both 155 Hz
high-pass stages still shows the shift. Across all 18 takes the 155–300 Hz
share rises from 16.8% to 57.3% between attack and middle in the raw
files, compared with 11.7% to 43.8% after filtering.

On soft D7 and F7, the attack below 700 Hz exceeds the preceding 85 ms by
38.9 and 43.2 dB. Relative to the 2.5–3.5 s comparison window, the middle
remains 7.5 and 8.1 dB higher. The late window is only 1.8 and 1.1 dB
higher. The late pp spectrum also resembles the comparison window in
the table. The comparison may include residual ringing or recording
noise. Fitting every late bin as sustained mechanical vibration risks
extending the decay too far.

## Does the low waveform repeat?

For each pair, align the stereo waveform in the 155–700 Hz band with one
delay of up to ±4 ms that maximizes the normalized dot product in the
first 85 ms. Freeze this delay for the following windows. The table
shows median normalized dot products. The attack value benefits from
searching alignment separately for every pair.

| Pair selection | Pairs | Attack | Transition | Middle | Late |
|---|---:|---:|---:|---:|---:|
| Same key, different dynamics | 18 | 0.880 | 0.469 | 0.317 | 0.070 |
| Same dynamic, 3–5 semitones apart | 15 | 0.834 | 0.707 | 0.489 | 0.182 |
| Same dynamic, 7–20 semitones apart | 30 | 0.492 | 0.282 | 0.239 | 0.084 |

On soft versus medium D7 the values were 0.884, 0.699, 0.450 and 0.060.
On F7 they were 0.845, 0.638, 0.404 and 0.110. Across nearby keys the
middle correlation remained 0.496 when starting with raw recordings.
This supports testing a shared spatial response. Each take appears in
multiple pairs, so the pair counts overstate the number of independent
observations. The correlations cannot separate instrument motion, room
response and microphone placement.

## How much decay time is needed?

Use low-band power below 700 Hz relative to the average of the two attack
frames. Let `E(T)` be the sequence `10^(-6 t / T)` normalized by its
first two frames, with `t` in seconds from the first frame start.
Fit a common profile across all training keys and all dynamics.

```
P = floor + (1 − floor) × ((1 − w) E(Tfast) + w E(Tslow))
```

The floor uses the normalized mean power from 2.5 to 3.5 s on the same
take. The no-floor control sets it to zero. All profiles use the
observed attack for normalization, including on an omitted key. This
tests the predictability of the decay shape given those levels.
It does not test blind synthesis of the strike.

| Frames and floor | Rates | T60 values, s | Slow attack share, dB | Omitted-key error, dB |
|---|---|---|---:|---:|
| First 12, measured | One | 0.53 | — | 3.675 |
| First 12, measured | Two, 850 ms cap | 0.29 / 0.85 | −10 | 1.668 |
| First 12, measured | Two | 0.36 / 1.30 | −17 | 1.377 |
| First 12, zero | One | 0.62 | — | 4.723 |
| First 12, zero | Two, 850 ms cap | 0.26 / 0.85 | −9 | 2.336 |
| First 12, zero | Two | 0.36 / 1.50 | −18 | 1.707 |
| All 22, measured | One | 0.56 | — | 4.415 |
| All 22, measured | Two, 850 ms cap | 0.26 / 0.85 | −9 | 3.038 |
| All 22, measured | Two | 0.42 / 3.15 | −27 | 1.684 |

Parameters in the table come from all six keys. Errors come from six
separate fits, each omitting all three takes of one key. The search
minimizes absolute error in dB averaged equally over frames, takes and
keys. One rate spans 0.10–6 s in 10 ms steps. Two rates use 0.20–0.65 s
in 10 ms steps and 0.70–6 s in 50 ms steps. The capped control ends at
0.85 s, matching the ceiling for added resonances in the bridge study.
The slow power fraction spans −40 to −1 dB in 1 dB steps.

Allowing the longer tail lowered error on every omitted key through
the first 12 frames. With the measured floor it lowered D7 error from
1.475 to 0.959 dB and F7 from 1.741 to 1.209 dB. Extending to late frames
more than doubles the best slow decay time and reduces its fitted weight
tenfold. That sensitivity and the low repeatability late in the note
make the shorter window a better guide for an initial physical test.
The two rates summarize band power. Coherent modes, multiple excitations
and room reflections can all yield a similar curve.

## Method and verification

The [analysis](../../internal/study/prediction/reports/treble.go)
repeats the campaign's onset detection at 48 kHz, stereo power pooling,
two 155 Hz high-pass stages and 4096-sample Hann frames with 2048-sample
hop. Spectral groups use frames 0–1, 2–4, 5–11 and 12–21. The extraction
cross-checks all 90 original below-1.2 kHz power measurements for soft D7
and F7 against the [Go archive](../../internal/study/prediction/multistart/soft-treble/source.csv)
to relative tolerance 10⁻⁹.

The separate waveform test applies a centered 2401-tap Blackman-windowed
sinc bandpass, then uses consecutive windows bounded by 0, 85.33, 213.33,
512 and 960 ms. Adjacent windows share filter support up to 25 ms on
each side of the boundary. The middle and late windows have no overlap
with the samples used to estimate delay. The raw controls omit both
high-pass stages and retain the onset of the filtered recording.

Run the tests and replay the numerical archive with Go.

```sh
go test ./internal/study/prediction/reports
go run ./cmd/studies prediction treble-body
```

To repeat extraction with FFmpeg, set the private [Iowa source paths](../../internal/study/prediction/campaign.md)
and use a fresh output directory. Omit the central argument if all files
use Iowa filenames. Only numerical summaries are written. The replay test
compares numeric fields within 10⁻¹⁰ to allow for FFT rounding.

```sh
out=$(mktemp -d)
go run ./cmd/studies prediction treble-body --iowa "$IOWA_DIR" --central "$IOWA_CENTRAL" --out "$out"
TREBLE_BODY_REPLAY="$out" go test -count=1 -run '^TestBodyReplay$' ./internal/study/prediction/reports
```
