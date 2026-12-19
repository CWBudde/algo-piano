# Steinway G6 · Where does the 1575.5 Hz component go?

**Both microphones contain evidence of a short-lived component near
1575.5 Hz at all three dynamics.** It matters most at pp. At ff the
evidence is weaker, and summing the microphones suppresses this region.
By the 1–3 s window none of the six independent microphone fits selects
it. This makes a feature unique to the soft recording less likely.
We cannot assign it to a particular wire or establish an exact common
frequency from one take per dynamic.

## Why look at the microphones separately?

The [shared-mode forecast](shared-poles.md) found a component near
1575.5 Hz whenever pp was among the two training strikes. With only mf
and ff, the three-mode mono fit missed it and failed to predict the
soft swell. Here we inspect each recording directly. All errors are
on the analysed recording. This is a diagnostic of what the estimator
can see, with no withheld prediction.

## First second

Each microphone gets its own unconstrained choice of three damped
sinusoids within the [previous search limits](shared-poles.md#method-and-reproduction).
The search sees no preferred target. To check whether neighboring
tones can explain the signal, repeat the fit excluding frequencies
within 0.75 Hz of 1575.5 Hz. All three frequencies, decay rates,
amplitudes and phases can readjust. The last two columns give the
increase in relative RMS error on excluding the band. Larger increases
mean that the fit relies more heavily on this region.

| Dynamic | Left fit (Hz) | Right fit (Hz) | Left error increase | Right error increase |
|---|---:|---:|---:|---:|
| pp | 1575.49 | 1575.71 | 75.4% | 123.0% |
| mf | 1575.28 | 1575.77 | 16.9% | 22.2% |
| ff | 1575.69 | 1575.95 | 6.1% | 4.5% |

The six amplitude decay rates range from 4.08 to 6.57 per second,
corresponding to time constants of 152–245 ms. The fits support a
feature in this frequency region more strongly than they support a
single invariant frequency. The exclusion band is a diagnostic choice.
The percentage measures sensitivity to that choice, not a component's
fraction of the signal energy.

### What summing the microphones changes

| Dynamic | Right minus left phase at 1575.5 Hz | Change from in-phase sum | Mono fitted frequency in band | Mono error increase on exclusion |
|---|---:|---:|---:|---:|
| pp | −122° | −5.87 dB | 1575.49 Hz | 32.2% |
| mf | −140° | −6.85 dB | 1575.99 Hz | 1.6% |
| ff | +169° | −8.41 dB | None | 0.0% |

Cancellation is measured at exactly 1575.5 Hz as
`20 log10(|L + R| / (|L| + |R|))`, keeping the two channel magnitudes
fixed. This is the phase of the windowed signal at that frequency.
Nearby tones can contribute to it. In the loud take, the separate
fits both select the low component while the mono fit spends one of
its three modes on a fast decay at 1584.41 Hz. The high phase difference
and limited number of modes give a plausible explanation for the
earlier omission. These measurements do not isolate a single cause.

This cancellation concerns one narrow frequency region. The [soft
swell itself](soft-g6.md) is present in both microphones separately.

## After the attack

A separate Hann spectrum check looks for a strict local peak within
the same band. Entries show peak frequency and dB relative to the
strongest response between 1570 and 1585 Hz in that channel and window.
A dash means no local peak. The windows overlap.

| Dynamic | Channel | 0–1 s | 0.2–2 s | 1–3 s |
|---|---|---:|---:|---:|
| pp | Left | 1575.65 / 0.0 | 1575.45 / −7.2 | 1575.15 / −22.3 |
| pp | Right | 1575.80 / 0.0 | 1575.40 / −6.5 | — |
| mf | Left | 1575.05 / −3.5 | 1575.30 / −10.9 | 1574.80 / −29.5 |
| mf | Right | — | 1575.30 / −15.0 | — |
| ff | Left | — | — | — |
| ff | Right | — | 1575.10 / −14.4 | — |

The 0.2–2 s window reveals a nearby peak in five of six channels.
The response at exactly 1575.5 Hz sits 23–50 dB above the pre-strike
reference in these six measurements. A high level alone can include
leakage from stronger neighbors. In this window the three-mode fit
selects the band in both pp channels and only the left ff channel.
The latter has no resolved spectral peak and only a 5.0% exclusion
cost. At mf both spectra have a peak, yet the three fitted modes
focus on higher frequencies.

In the 1–3 s window only two weak local peaks remain and no fit
selects the band. On pp the response at 1575.5 Hz falls below the
pre-strike reference in both microphones. Evidence for a sustained
independent resonance is weak.

## Measurement checks

- Use the original stereo AIFFs resampled to 48 kHz. Keep the existing
  onset alignment, with the original high-pass chain used only to
  locate onset and check preprocessing. On this machine FFmpeg used
  16-bit intermediate audio for the two high-pass stages. The processed
  reading on pp left at 0.2–2 s was 2.52 dB lower at 1575.5 Hz.
  The main measurements omit both filters.
- Scan at 0.05 Hz intervals. This is sampling density, with frequency
  resolution limited by window length, damping and overlapping tones.
  Use the strongest of seven Hann projections spanning ±25 Hz around
  the target from 150 to 30 ms before onset as a background reference.
  Its shorter window has a wider bandwidth. This comparison provides
  a noise check without a statistical detection threshold.
- Fit the same complex fundamental as in the previous study, separately
  for each channel and the mono sum divided by √2. When all three fitted
  frequencies already lie outside the exclusion band, the solution is
  feasible unchanged. A zero cost says that the fit did not need the
  band. The numerical search has no global optimality guarantee.
- Gains are never compared across takes to infer hammer strength.
  Constant gain cancels in the relative levels and error ratios.
  The [synthetic checks](../../internal/study/prediction/g6_component_test.go)
  cover amplitude, phase, window leakage and exclusion with and without
  a target component.

## Decision and reproduction

We kept the physical reference and deferred the proposed three-mode
stereo forecast. The [shared convolution study](mic-fir.md) tests how
far a single pair of short recording filters can explain stereo
differences and the soft G6 swell with the mechanics frozen.

From the repository root, point `IOWA_DIR` at the original G6 AIFFs.

```sh
work=$(mktemp -d)
go run ./internal/study/prediction -g6-component -steinway "$IOWA_DIR" > "$work/g6-component.csv"
```

[Measurement code](../../internal/study/prediction/g6_component.go) ·
[All 27 measurements](../../internal/study/prediction/g6-component.csv).
The CSV includes decay rates, relative errors before and after exclusion,
their ratio in dB, background levels and the effect of preprocessing.
Phase and cancellation are reported on the mono rows.
