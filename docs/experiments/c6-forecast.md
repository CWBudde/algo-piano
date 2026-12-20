# Can the first 200 ms predict the rest of C6?

**20 December 2026 · Steinway B, MIDI 84.** The three-component
estimator matched the start of the summed
microphone signal closely and missed the later beating on every strike.
Three frequencies and decay rates measured from the other two recordings
can describe most of that later signal if we already know how strongly
and at what phase each component vibrates. The corresponding three
components measured from the simulation leave a much larger error.

**Decision.** Keep the physical comparison checkpoint. A hammer-only
refit looks insufficient. The results also give little reason to add
more oscillators solely to match the summed microphones. The
[follow-up study](c6-response.md) checks the complete coupled response
and the work required of a passive hammer.
Nothing from these projections enters synthesis.

[Complex errors](../../internal/study/prediction/c6-forecast-study/projection.csv) ·
[Level errors](../../internal/study/prediction/c6-forecast-study/envelope.csv) ·
[Time course](../../internal/study/prediction/c6-forecast-study/levels.csv)

## What happens at the soft dip?

The [spacing study](c6-spacing.md) found the soft fundamental 13.04 dB
below the recorded stereo power at 427 ms. We can now ask how much of
the difference persists if we give the three components free amplitudes
and phases for each microphone. The frequencies and decay rates stay
fixed. Errors below compare stereo power with the soft recording.

| Frequencies and decay rates from | Amplitudes and phases from | 299 ms | 427 ms | 811 ms | RMS across 17 later windows |
|---|---|---:|---:|---:|---:|
| Medium and loud recordings | First 200 ms | +7.71 dB | +7.41 dB | +4.83 dB | 5.27 dB |
| Medium and loud recordings | Full second | −0.50 dB | +0.14 dB | +1.00 dB | 1.14 dB |
| Medium and loud simulations | First 200 ms | +10.74 dB | +14.53 dB | +21.71 dB | 17.46 dB |
| Medium and loud simulations | Full second | −7.64 dB | −6.13 dB | +0.01 dB | 5.53 dB |

Even with hindsight the simulation's three components miss the middle
of the decay. This comparison uses the [three effective components](../../internal/study/prediction/spacing-study/simulation.csv)
fitted to the control's sound. The actual solver includes the other
strings, the moving bridge and soundboard. Its full response may allow
a better reconstruction. These rows cannot establish a hard limit on
that solver or be read as improvements to playback.

## How much of the later signal can three components represent?

Use the summed microphones first. Each row holds out one recording
when estimating frequencies and decay rates. For each of the three
components, fit one complex coefficient representing its amplitude
and phase. Only the forecast uses the opening 200 ms alone.

| Omitted | Opening error | Forecast error on tail | Full-second fit error on tail | Minimum tail energy left unexplained |
|---|---:|---:|---:|---:|
| Soft | 0.086 | 1.007 | 0.254 | 4.19% |
| Medium | 0.044 | 2.273 | 0.138 | 0.87% |
| Loud | 0.045 | 3.060 | 0.210 | 1.23% |

The first three columns are the error norm divided by the recorded
norm in the indicated time range. They include phase. Predicting
silence scores 1. The last column is a separate lower bound. Fit the
coefficients directly to the later signal, then divide the residual
energy by the energy in that signal. A full-second fit also has to
match the onset, so it can have a larger tail error than this bound.

With the same three frequencies and rates, 95.9% of the soft forecast's
squared error lies in the part that changing the complex coefficients
can remove after seeing the future. For medium and loud this exceeds
99%. That is evidence of poor estimation from the short opening.
It does not assign that fraction of the physical piano error to the
hammer. For instance, the two adjacent frequency gaps in the soft
split are 1.40 and 1.34 Hz. Over the 140 ms between the first and last
opening window centres, either pair separates by less than a fifth of
a cycle. Different combinations can give similar early signals.

### Does the result survive changing the observation?

The first pair of columns gives the minimum unexplained tail energy
for the summed microphones. The second pair gives the full fit's RMS
error in stereo level over the later windows. The column labels
identify the source of the frequencies and decay rates.

| Omitted | Energy, recordings | Energy, simulation | Level, recordings | Level, simulation |
|---|---:|---:|---:|---:|
| Soft | 4.19% | 16.41% | 1.14 dB | 5.53 dB |
| Medium | 0.87% | 20.73% | 1.84 dB | 3.35 dB |
| Loud | 1.23% | 8.84% | 1.14 dB | 5.84 dB |

Fitting both microphones jointly exposes an important exception.
On the soft take the minimum unexplained energy with recording-derived
frequencies and rates is **2.32% left and 28.19% right**. With the
simulation frequencies and rates it is 31.70% left and 9.48% right.
A good combined power curve can conceal poor phase agreement on one
channel. These measurements alone cannot distinguish the influence of
string motion, soundboard radiation, microphone placement and the room.

## Method and checks

The [experiment](../../internal/study/prediction/c6_forecast_test.go)
uses the original Iowa recordings and [shared-pole method](shared-poles.md).
It verifies the saved mono and stereo targets and reproduces the onset
using data only through the cutoff. It re-estimates the two training
recordings' [frequencies and decay rates](../../internal/study/prediction/spacing-study/source.csv)
and checks them against the spacing study. For comparison use the
same split's simulation control, case 0. The held target is always
the recording. There is no selection between fits. Each split tests
one of three takes of one piano. The eight reserved keys remain unused.

- Demodulate the fundamental at 48 kHz with 40 ms Hann windows every
  5 ms. Fit the opening on 29 windows centred from 40 to 180 ms.
  The last sample precedes 200 ms. Test on 153 windows centred from
  220 to 980 ms. Only the full fit uses the seven crossing windows.
- Fit the summed microphones independently. For stereo, share the
  frequencies and decay rates across channels but give each channel
  its own complex coefficients. The simulation supplies one set of
  three components for both views. The original recording level can
  be unknown because an overall gain scales the prediction equally.
- For levels, reconstruct each fundamental and use the exact C6 band
  from the spacing study. Combine stereo powers before taking the
  ratio. Score all 17 complete 4,096-sample Hann windows after the
  cutoff, centred from 256 to 939 ms. Use no later gain or time
  adjustment. The complex least-squares fit minimizes signal error,
  so it need not give the lowest possible error in dB at any one time.
- The [energy ledger](../../internal/study/prediction/c6-forecast-study/energy.csv)
  normalizes each channel by its full signal energy. The checker uses
  orthogonality of least-squares residuals to verify the opening,
  full and tail fits separately. It also checks the soft reference
  against the earlier spacing measurements. A synthetic test reverses
  the sign after 200 ms and checks that only the hindsight fit changes
  its coefficients. Independent replay through real waveforms confirms
  the complex forecast errors.

## Reproduction

From the repository root, audit the results without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction c6-forecast-report c6-forecast-study
go test ./calreport
go test -count=1 -run '^Test(C6Projection|SharedPoles|SharedPolesSingular)$' .
```

For a private rerun, prepare the [same seven inputs and three original
recordings](c6-spacing.md#reproduction) in a fresh FIELD_RUN directory
and IOWA_DIR respectively. Use the same source directory as above with
both variables exported. The two measured CSVs contain no audio or
complex coefficients.

```sh
go test -count=1 -run '^TestC6Forecast$' -v .
go run ../../../cmd/studies prediction c6-forecast-report "${FIELD_RUN:?}/archive" --export-from "$FIELD_RUN"
```
