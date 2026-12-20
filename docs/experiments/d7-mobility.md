# Steinway B · Can the bridge damp the struck strings and still excite D7?

**The fit that predicts loud strikes puts both resonances below D7.**
Across all six neighboring keys, it transfers less motion near D7 than
the fit that predicts medium strikes. Meanwhile it dissipates about
two thirds of the hammer work on loud C7 and D♭7. Increasing coupling
everywhere risks disturbing those keys.

None of the four existing two-resonance fits predicts both the loud
D7 ratio and the decay of the struck notes accurately. This replay
doesn't establish a limit on all possible two-resonance bridges.
Keep the [uniform pair](d7-pair.md) as the coupled research reference.
Playback is unchanged.

## Where the difference comes from

Replay the [fixed-reference fit](d7-level.md) for each training split
on the same six loud strikes, in both Modal and DWG. A row is named
for the dynamic omitted from fitting. **Only the last row predicts
unseen loud strikes.** The other rows help explain what changes when
the calibration had access to loud recordings.

| Omitted | Struck port | Direct gain to D7 | Other keys | D7 return | Endpoint | D7 drive | Net D7 work |
|---|---:|---:|---:|---:|---:|---:|---:|
| Soft | −13.26 | −34.67 | +0.17 | +1.25 | +0.01 | −46.51 | −33.30 |
| Medium | −13.45 | −38.28 | −0.01 | +0.76 | +0.004 | −50.97 | −34.65 |
| Loud | −13.17 | −44.19 | −0.05 | +0.29 | +0.07 | −57.05 | −40.19 |

All columns are means in dB over 12 simulations. The first five add
to the drive up to rounding. Net work is a separate measurement of
energy delivered to D7. Both use the 2351–2399 Hz band over one
second and the work of the hammer as reference.

Against the medium holdout, the loud holdout has **0.28 dB more**
normalized signal at the struck port. Its direct gain is **5.91 dB
lower**, and D7's own return adds 0.47 dB less. The resulting drive
falls 6.07 dB and net work falls 5.54 dB. The largest loss from phase
cancellation between the two direct modal contributions in any of
the 288 strikes is just 0.00265 dB. That loss is already included
in the direct gain. [Cancellation in the radiated sound](d7-energy.md)
is a different measurement.

The 5.91 dB comparison describes two simulations. It does **not**
attribute 5.91 dB of the 11.95 dB acoustic deficit to a measured
property of the piano. The microphones supply neither the actual
hammer work nor a measurement of bridge motion.

## Frequency response

For each fixed-reference fit, sweep the model from 1800 to 3000 Hz
in 0.5 Hz steps with unit input at each neighboring port. The table
shows the mean of the six paths and both solvers in dB. This removes
the weighting by the individual strike spectra.

| Omitted | Resonances, Hz | 2200 Hz | 2351 Hz | 2375 Hz | 2399 Hz | 2425 Hz | 2612.5 Hz |
|---|---|---:|---:|---:|---:|---:|---:|
| Soft | 2425, 2987.5 | −47.77 | −38.86 | −35.65 | −30.23 | −12.61 | −52.20 |
| Medium | 2612.5, 2925 | −43.11 | −39.13 | −38.31 | −37.40 | −36.31 | −12.08 |
| Loud | 2200, 1850 | −22.77 | −43.33 | −44.26 | −45.06 | −45.82 | −49.57 |

Every sampled path in the D7 band is weaker with loud strikes
withheld than with medium strikes withheld, by **3.32 to 8.29 dB**.
The resonance near 2425 Hz in the soft holdout produces a steep
rise across the band. That fit had both medium and loud examples.
Its response shows a possibility within the existing model, without
establishing that 2425 Hz is a resonance of the recorded instrument.

## Where the bridge dissipates energy

Each row averages the two solvers on an unseen strike. The real
diagonal of the response at the simulated main peak measures loading
for a unit input. The next two columns measure actual dissipation
through both shared modes as a percentage of hammer work, across
all frequencies and within 50 Hz of that peak. Local string losses
are separate. Decay bias compares the change in main-band energy
between two 400 ms windows with the recording. Negative means the
simulation decays faster.

| Strike | Real response × 1000 | All loss, % | Main loss, % | Decay bias, dB | Main peak vs isolation, dB |
|---|---:|---:|---:|---:|---:|
| Medium E♭7 | 2.730 | 35.47 | 28.96 | −15.54 | −5.92 |
| Medium E7 | 6.811 | 64.57 | 44.05 | −6.30 | −14.86 |
| Loud C7 | 1.004 | 66.49 | 62.83 | +2.60 | −0.52 |
| Loud D♭7 | 3.369 | 64.84 | 60.68 | +0.11 | −0.18 |
| Loud E♭7 | 0.067 | 2.71 | 1.94 | −4.68 | +0.47 |
| Loud E7 | 0.036 | 1.83 | 1.16 | −0.83 | +1.95 |
| Loud F7 | 0.026 | 1.61 | 0.85 | −7.07 | +3.15 |

A single damping number hides the redistribution. On the same loud
strikes, the medium and loud holdouts dissipate 23.22% and 24.65%
of hammer work on average. Their loading is concentrated at opposite
ends of this group of keys. Even the lightly loaded loud F7 decays
too fast. The bridge alone cannot be diagnosed from an acoustic
decay rate. The wire losses, beating and observation path also matter.

## What changes with playing strength?

Compare the D7 peak with the struck peak within the first 400 ms
of each take. The ratio cancels any common recording gain. The
model uses the same mechanics at both velocities within each row.

| Source or omitted dynamic | Medium ratio, dB | Loud ratio, dB | Change, dB |
|---|---:|---:|---:|
| Iowa recordings | −37.24 | −34.56 | +2.68 |
| Soft | −38.74 | −36.31 | +2.43 |
| Medium | −36.81 | −37.76 | −0.95 |
| Loud | −46.27 | −46.51 | −0.24 |

The loud holdout already falls 9.03 dB short on the medium training
strikes. The missed 2.92 dB rise brings the deficit to 11.95 dB.
Within that fit the struck port signal relative to hammer work falls
0.18 dB from medium to loud and direct gain changes by less than
0.01 dB. The soft holdout captures the mean rise on its training
strikes, where the normalized struck port signal rises 2.36 dB.
These splits also differ in hammer, string and radiation settings.
They do not isolate the effect of moving one resonance.

The existing loud predictions show how little the tradeoff changed
with the fitting objective. Errors are mean absolute deviations in dB.

| Held loud neighbors | Direct gain | Main decay error | D7 ratio error |
|---|---:|---:|---:|
| Uniform pair | −44.80 | 2.94 | 12.26 |
| Spatial | −45.55 | 2.66 | 12.35 |
| Joint spatial | −43.84 | 2.75 | 10.20 |
| Fixed reference | −44.19 | 2.93 | 11.95 |

The [bridge frequency sweep](d7-placement.md) holds the hammer,
strings and radiation fixed within each split and tests the existing
pair's resonance placement against both transfer and main decay.

## Method and verification

Replay stages 3–6 from the [level study](d7-level.md) using only
training rows to restore parameters. Six neighbors × two dynamics
× two solvers × four fits × three splits gives 288 simulations.
96 are held predictions of 12 distinct recordings. All other
simulations are training controls. Exclude direct D7 and soft
strikes as in the earlier transfer analysis. No listening test
or new fit was performed.

The simulator uses energy-normalized ports. Its dimensionless
response describes the mechanical coupling in the model. An
absolute mobility in m/s per newton would require a calibrated
force and velocity measurement. Let u be the vector of seven
midpoints of incoming and outgoing waves projected along the
coupling direction. C contains the two signed couplings per key.
With normalized velocity p and displacement q, bars denote
midpoints and Δ denotes one time step.

```text
Δp = Cᵀu − d p̄ − t q̄       Δq = t p̄       e = C p̄
tᵢ = 2 tan(π fᵢ / fs)      dᵢ = tᵢ / Qᵢ    fs = 48000 Hz
s  = 2j tan(π f / fs)
Hᵢ = 1 / (s + dᵢ + tᵢ²/s)
Y  = C diag(H) Cᵀ
```

The same couplings enter excitation and reaction, so Y is reciprocal.
Its real part is positive semidefinite and has rank at most two.
The one-second DFT starts from rest and ends with residual vibration.
For positive frequencies below Nyquist the exact finite-record
velocity spectrum is

```text
P̄ᵢ = Hᵢ [(CᵀU)ᵢ − (1+s/2)(pᵢ,end − tᵢ qᵢ,end / s)]
```

Start with the struck port spectrum Uₖ. Apply Y to that port,
then add the five other unstruck neighbors, D7 itself and finally
the endpoint correction. Each gain is the change in summed squared
magnitude at that step. The attribution depends on this order.
All signals come from one closed-loop strike. Compare the direct
term with the sum of its two modal magnitudes to bound cancellation.

For one second at 48 kHz, the drive is 2 Σ|E₇|² / 48000 and net
work into D7 is −4 Re Σ(E₇* U₇) / 48000 over the positive D7 bins,
where subscript 7 denotes the D7 port. The time-domain loss per
mode per sample is 2 dᵢ p̄ᵢ². The replay matched the archived energy
and whole-note scores exactly. Maximum relative error was below
9.42 × 10⁻¹³ for the reconstructed velocity spectra and below
10⁻¹⁴ for drive and net work.

## Reproduce

The first command after setting the path uses only NumPy and the
archived tables. Full replay needs the Iowa files, FFmpeg and about
1.7 GiB of temporary space. Append the central cache directory after
the Iowa directory if the files are split.

```sh
study=internal/study/prediction
python3 -B "$study/d7_mobility.py"
work=$(mktemp -d)
go build -o "$work/prediction" "./$study"
GOMAXPROCS=9 "$work/prediction" -d7-mobility "$study/d7-level.csv" -steinway "$IOWA_DIR" > "$work/runs.jsonl" 2> "$work/log"
OPENBLAS_NUM_THREADS=1 python3 -B "$study/d7_mobility.py" --work "$work"
go test -count=1 "./$study/..."
(cd "$study" && python3 -B -m unittest discover -p 'test_d7_*.py')
```

[Probe](../../internal/study/prediction/physical/bridge_mobility.go) ·
[Projection tests](../../internal/study/prediction/physical/bridge_mobility_test.go) ·
[Analysis](../../internal/study/prediction/d7_mobility.py) ·
[Analysis tests](../../internal/study/prediction/test_d7_mobility.py) ·
[Measurements](../../internal/study/prediction/d7-mobility.csv)
