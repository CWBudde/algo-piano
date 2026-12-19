# Steinway B · Where the sympathetic D7 energy goes

**The loud-strike calibration drives D7 weakly at its own frequencies.**
It also loses some of the resulting sound through cancellation.
In the [joint unison fit](d7-unison.md), D7 rings 15.71 dB below
the recorded relative level on loud neighboring strikes. Even perfect
phase alignment at the existing output weights would recover only
about 4 dB before the board filter. The remaining discrepancy is already
present in the string signals.

The strongest lead is the shared bridge response around D7. A single
resonance has to handle both the struck key and the unstruck strings.
These measurements locate a limitation of this fit. They do not measure
the real piano's mechanical energy, establish its bridge mass or rule
out additional soundboard and microphone contributions.

The [two-mode bridge study](d7-pair.md) tests whether adding a
second passive resonance delivers more in-band work to D7.

## Same strikes, different bridge settings

Play the same six ff neighboring strikes in both solvers with two
frozen calibrations. Each calibration was fitted with the named
dynamic withheld across all seven keys. The mf holdout therefore
includes ff in training. This comparison diagnoses the mechanism.
Only the ff holdout gives an out-of-sample ff score.

| Measure on ff strikes | mf withheld | ff withheld |
|---|---:|---:|
| Fitted bridge frequency | 2600 Hz | 2200 Hz |
| Effective mass | 0.64 kg | 2.56 kg |
| Q | 600 | 142.70 |
| D7 band drive, dB relative to hammer work | −51.39 | −60.78 |
| Net work entering the D7 ports in band, dB | −34.95 | −43.62 |
| Net work entering D7 wires in band, dB | −35.04 | −43.79 |
| D7 peak relative to struck key, dB | −43.65 | −50.26 |
| Recorded relative level, dB | −34.56 | −34.56 |

The squared drive drops **9.38 dB** and the work reaching the wires
drops **8.75 dB**. The D7 response per unit of squared drive actually
rises by 0.63 dB. The same comparison on medium strikes shows a
10.01 dB drop in drive. With the ff calibration fixed, going from mf
to ff changes the drive by only −0.17 dB. The model's relative peak
drops 0.24 dB while the recordings gain 2.68 dB.

The drive is the sum of squared bridge efforts on the two D7 axes
in the 2351–2399 Hz band. It measures forcing intensity. Work also
depends on the responding velocity and its phase. Mechanical dB
values average the per-strike energy ratios in dB. Acoustic dB values
compare the opening D7 peak with the struck key.

### How much does the fitted shared resonance explain?

For the [implicit midpoint bridge](d7-reactive.md), let f be the
analysis frequency, f₀ the resonance, M the effective mass and fs
48 kHz. Up to constants and the port interaction times, the magnitude
of the common response to a fixed weighted sum of port midpoints is

```text
t = 2 tan(π f₀ / fs)
u = 2 tan(π f / fs)
|H(f)| = 1 / (M sqrt((t/Q)² + (u − t²/u)²))
```

The ff calibration's response relative to the mf calibration is
−6.93 dB at 2351 Hz, **−9.09 dB at 2375 Hz** and −11.19 dB at
2399 Hz. The fourfold mass increase contributes −12.04 dB at fixed
frequency and Q. The changed resonance and Q together offset about
2.95 dB of that difference at the center. This accounts for a
plausible scale of the deficit. The actual closed-loop midpoint
signals, wire tuning and projections also differ between fits.
The 9.09 dB comparison cannot be subtracted directly from the
15.71 dB acoustic error.

## Does energy arrive and then disappear?

The table tracks cumulative energy on held ff neighboring strikes.
Each entry is a percentage of the total one-second work delivered by
the hammer, averaged in linear units over the twelve predictions.
The incoming and outgoing columns accumulate positive and negative
work separately after combining both D7 axes. Energy can cross the
bridge repeatedly.

| Time | Into D7 | Back to bridge | Local load loss | Wire loss | Still stored in D7 |
|---|---:|---:|---:|---:|---:|
| 5 ms | 0.13348 | 0.06070 | 0.00020 | 0.00221 | 0.07038 |
| 20 ms | 0.61513 | 0.57413 | 0.00121 | 0.01308 | 0.02671 |
| 100 ms | 1.28610 | 1.24734 | 0.00254 | 0.02923 | 0.00697 |
| 400 ms | 1.70692 | 1.66514 | 0.00329 | 0.03811 | 0.00038 |
| 1000 ms | 1.76757 | 1.72508 | 0.00339 | 0.03908 | 0.00002 |

Net D7 input is 0.04249% of hammer work across all frequencies.
Only 0.00705% enters in the D7 band, of which 0.00678% reaches the
wires. Averaging the fraction per strike gives **96.13%**. The local
load removes little of the in-band work. The wires subsequently
dissipate energy as the note rings. The D7 band falls 20.14 dB between
the first two 400 ms windows against 17.91 dB recorded. The extra
2.23 dB of decay is real, but the opening window is already too quiet.

The shared damper absorbs 22.42% of hammer work overall. On average,
83.39% of its dissipation falls within 50 Hz of the struck peak and
only 0.14% falls in the D7 band. The high broadband loss alone would
be misleading evidence for excessive damping at D7.

## How much is canceled at the output?

Use the original Hann-windowed 400 ms opening and 0.1 Hz bins. The
first four rows below use the original pre-board main peak as the
denominator. The last two use each output's own main peak.

| ff signal | D7 peak relative to main |
|---|---:|
| All D7 wires and remaining panel perfectly aligned, upper bound | −46.30 dB |
| D7 axes aligned, wire phases intact, D7 alone | −47.80 dB |
| D7 alone, original projection | −50.27 dB |
| Complete panel, before board | −50.28 dB |
| Complete panel, after board | −50.26 dB |
| Recording | −34.56 dB |

At each frequency bin, sum the absolute values of the individually
weighted D7 wire contributions and the magnitude of the rest of the
panel. The maximum is a deliberately optimistic triangle bound for
removing phase cancellation at fixed gains. The mean headroom is
3.98 dB and no held ff strike exceeds 4.03 dB. Aligning the two
axes alone recovers at most 2.47 dB on average. Summing D7 with
the rest of the panel changes the actual peak by −0.02 dB on average.

The board changes the relative level by +0.02 dB on average. The
effect ranges from −1.17 to +1.22 dB across keys. Both solvers show
the deficit on every held ff neighboring key.

| Struck key | Modal and DWG mean | Recording | Shortfall |
|---|---:|---:|---:|
| B6 | −60.44 | −46.57 | 13.87 dB |
| C7 | −61.73 | −44.78 | 16.95 dB |
| D♭7 | −44.77 | −28.76 | 16.01 dB |
| E♭7 | −41.18 | −25.58 | 15.60 dB |
| E7 | −46.32 | −30.68 | 15.64 dB |
| F7 | −47.15 | −30.97 | 16.18 dB |

## Method and verification

Restore stage 5 from the joint unison study using training rows only.
Rebuild the original isolated mechanics and board for each split.
Do no new parameter search. Observe each of six neighbors at three
velocities under three fixed calibrations with both solvers. The 108
renders include 36 held predictions. The other 72 help distinguish
the effects of changing velocity and changing calibration.

Record incident and outgoing waves x and y, and the shared midpoint
reaction on each D7 axis. With normalized port weight w, coupling g
and shared midpoint velocity p, the work entering the port per step
is −g w p (x + y). The net work entering the wire is y² − x². The
difference includes local filter dissipation and storage. Check these
balances separately for the struck unison, D7 and all other unisons
together, and independently check the shared oscillator.

Use a full unwindowed second and one-sided Parseval scaling for the
signed cross-spectrum of work. Sum bins from 2351 through 2399 Hz
inclusive. Finite-window spectral work includes endpoint effects.
The fractional spectrum of shared damper loss follows squared
midpoint velocity because its damping coefficient is constant.
For acoustic levels retain the previous peak and decay measurements
and the original pooled stereo recording powers. The recorded D7
band may contain other resonances, room contributions and noise.
The pp results remain particularly sensitive to the noise floor.

All 108 renders exactly match the previous archive on every shared
measurement. Across 756 checkpoints, the maximum absolute total energy
residual is below 2.46 × 10⁻¹⁵ J and the D7 residual below 1.48 × 10⁻¹⁷ J.
Unit tests also compare the observed and original samples directly,
verify the signed spectral calculation, exercise phase cancellation
and check the bridge response against time-domain integration.
No playback settings were changed and no listening test was conducted.

## Reproduce

The first command reads the measurement tables with NumPy. Repeating
the observations requires the original Iowa AIFFs, FFmpeg and about
900 MiB of scratch space. Append the central directory to the prediction
command if the AIFFs are split across caches.

```sh
study=internal/study/prediction
python3 -B "$study/d7_energy.py"
work=$(mktemp -d)
go build -o "$work/prediction" "./$study"
GOMAXPROCS=6 "$work/prediction" -d7-energy "$study/d7-unison.csv" -steinway "$IOWA_DIR" > "$work/runs.jsonl" 2> "$work/log"
OPENBLAS_NUM_THREADS=1 python3 -B "$study/d7_energy.py" --work "$work"
go test -count=1 "./$study/..."
(cd "$study" && python3 -B -m unittest discover -p 'test_d7_*.py')
```

[Observer](../../internal/study/prediction/physical/bridge_energy.go) ·
[Tests](../../internal/study/prediction/physical/bridge_energy_test.go) ·
[Analysis](../../internal/study/prediction/d7_energy.py) ·
[Analysis tests](../../internal/study/prediction/test_d7_energy.py) ·
[Strike measurements](../../internal/study/prediction/d7-energy.csv) ·
[Energy checkpoints](../../internal/study/prediction/d7-energy-windows.csv)
