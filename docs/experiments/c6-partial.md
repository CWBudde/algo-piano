# Why loud C6 loses its second partial

**21 December 2026 · Steinway B, MIDI 84.** Two effects overlap.
The [joint fit](c6-joint.md) made an existing problem about 1 dB
worse by increasing string damping. The larger problem is that the
loud strike should sound much brighter than the medium strike. The
model calibrated without loud gives them almost identical ratios of
second partial (H2, about 2.11 kHz) to fundamental (H1) at release.

**Decision.** Keep playback and all fitted settings unchanged. The
measurements support testing a joint H1 and H2 objective with the
existing contact law and a separately adjustable frequency-dependent
loss term. They do not establish a need for another vibration direction,
an extra oscillator or a velocity-specific filter.

The [two-partial calibration](c6-dual.md) tested that proposal. It
improved the second partial during decay while losing accuracy in
the fundamental.

[Per-partial results](../../internal/study/prediction/c6-partial-study/summary.csv) ·
[H2 relative to H1](../../internal/study/prediction/c6-partial-study/balance.csv) ·
[Recording channels](../../internal/study/prediction/c6-partial-study/source.csv) ·
[Go replay](../../internal/study/prediction/c6_partial_test.go)

## Does the recording actually get brighter?

Yes. With loud omitted from calibration, compare medium (80) and loud
(127) on exactly the same simulated piano. The commands label the
Iowa mf and ff recordings. Their actual hammer speeds are unknown.
Each number below is H2 power divided by H1 power in dB. The ratio
cancels any constant recording gain.

| Measurement | Medium | Loud | Increase |
|---|---:|---:|---:|
| Recording, first frame | −28.66 | −18.41 | **10.25** |
| Simulation, first frame | −23.57 | −22.67 | **0.91** |
| Recording, later frames | −24.33 | −11.47 | **12.86** |
| Simulation, later frames | −25.67 | −23.88 | **1.78** |
| Simulated string energy at release | −13.50 | −13.53 | **−0.03** |

Later values average dB over 17 windows centred at 256–939 ms.
Pooling powers before taking their ratio gives a similar conclusion,
+11.33 dB recorded and +1.89 dB simulated. The recorded increase
is +12.62 dB on the left and +12.05 dB on the right. Stereo power
averages channel powers before forming each ratio. It can therefore
differ from the mean of the two channels' dB changes.

In the first window the model already overstates the medium ratio
by 5.08 dB and understates loud by 4.26 dB. Raising H2 for every
strike would push medium further from this recording.

## Where does the missing contrast go?

### 1. Hammer contact

The [contact measurements](../../internal/study/prediction/c6-partial-study/launch.csv)
show that the time from the first to last loaded step shrinks from
56 to 53 samples at 48 kHz as simulated speed increases from 2.81
to 5.00 m/s. Peak force rises from 56.21 to 103.52 N. The hammer
does excite H2 more strongly in absolute terms, from 0.239 to
0.989 mJ. H1 rises almost exactly in proportion, from 5.35 to 22.28 mJ.

Measure each contact force at its own wire's fixed-end H1 and H2
frequencies, then sum squared magnitudes over the wires. The H2/H1
force ratio changes from −18.74 to −18.77 dB. This near-constant
ratio is present before summing wire signals at the bridge.

A cross-check projects the same forces onto lossless fixed-end modes.
For a wire of mass M, the projected energy is the squared magnitude
of the discrete force integral times the squared strike-patch factor
and cos²(π f / 48000), divided by M. The cosine follows from the
midpoint update. The projected H2/H1 ratios are −13.51 and −13.54 dB.
The fully coupled release energies differ from their individual
projections by less than 0.18 dB across all 36 measurements. The
finite rectangular patch and strike location are fixed across speed.

### 2. String damping and mechanical exchange

The table accounts for the simulated H2/H1 balance from release
through the late acoustic output. Each row after release adds a
signed change in dB. Values are rounded independently.

| Contribution | Medium | Loud |
|---|---:|---:|
| Release energy ratio | −13.50 | −13.53 |
| Intrinsic string damping | −6.48 | −6.47 |
| Moving endpoint work | +1.12 | +1.07 |
| Common load work | +1.22 | +1.17 |
| Energy to individual bridge powers | −0.08 | −0.08 |
| Interference at the bridge | −0.79 | +1.11 |
| Radiation from bridge reaction | −7.15 | −7.15 |
| Action feed | <0.001 | <0.001 |
| **Resulting H2/H1** | **−25.67** | **−23.88** |

The frequency-squared term in the string loss law accounts for
6.23 dB of the 6.47 dB differential damping at loud. The moving
endpoint and common load take energy from both partials. H1 gives
up more, so their relative contributions above are positive. All
three mechanisms affect medium and loud very similarly.

### 3. Interference between the three strings

At 427 ms, summing the three H2 bridge reactions gives 8.52 dB
less power than summing their individual powers. The recorded
level is missed by 14.22 dB at that point. Over the later windows
interference averages −3.79 dB for H2 and −4.90 dB for H1. This
explains why the loud relative contribution above is positive.

How much could *phase alone* recover? Split the already solved
strike by actual wire, including its action feed, through the linear
radiation path. Verify that the three waveforms sum to the original.
The triangle inequality bounds the band power of any phase alignment
by the square of the sum of the three band norms. Keep the original
attack normalization and all three individual magnitudes fixed.

Even this upper bound falls short in **17 of 17** loud decay windows,
by 0.86 to 8.32 dB, averaging 4.36 dB. Physically changing the
unison can also change the individual magnitudes and attack level.
The bound only rules out a phase-only explanation under fixed gain.

### 4. Soundboard radiation

The fitted bridge-to-output path gives H1 +5.67 dB and H2 −1.48 dB
at loud. Its relative response changes by less than 0.01 dB from
medium to loud during decay. The separate action path has negligible
effect in these bands. A fixed radiation response can contribute to
a persistent tonal bias. It cannot supply the missing velocity
contrast at the observed frequencies with these inputs.

The mechanical soundboard is already active during contact and decay.
This last measurement covers the downstream acoustic observation
model. There are no independent hammer, bridge or microphone transfer
measurements for these takes. The recordings alone cannot tell us
which physical parameters of the real piano produced the contrast.

## What changed in the joint fit?

Compare the two frozen fits with loud withheld. Here the quantity is
**H2 alone** against the attack-normalized stereo reference. Mean
signed error goes from −10.89 to −11.92 dB. RMS error goes from
11.12 to 12.09 dB. The following differences explain the signed mean.

| Change from hammer only to joint | H2 level change |
|---|---:|
| Energy at release | +0.103 dB |
| Intrinsic loss | −1.230 dB |
| Moving endpoint | +0.118 dB |
| Common load | +0.023 dB |
| Energy to individual bridge powers | +0.001 dB |
| Interference | −0.082 dB |
| Radiation and action | +0.001 dB |
| Attack normalization | +0.040 dB |
| **Total** | **−1.027 dB** |

The joint search multiplied each wire's full loss law. That also
scaled its frequency-squared component, which contributes −1.069 dB
of the extra −1.230 dB. The earlier fit already used the same
frequency dependence. These are measurements along two trajectories.
Removing a damping term would change the coupled motion as well.

## Does the existing model have enough freedom?

The other two splits show that the same equations can produce much
more contrast. Each row uses one fixed piano at both speeds.

| Omitted recording | Release H2/H1 increase | Late acoustic increase | Loud H2 RMS error |
|---|---:|---:|---:|
| Soft | +5.68 dB | +2.94 dB | 6.31 dB |
| Medium | +7.75 dB | +11.01 dB | 5.76 dB |
| Loud | −0.03 dB | +1.78 dB | 12.09 dB |

The medium-omitted fit predicts much of the observed 12.86 dB rise,
yet still misses individual decay windows. Its frequency-squared
loss term is zero and its contact lasts longer. The splits differ
in other respects too, including launch, hammer, wire tuning and
radiation. The comparison shows what these equations can reproduce.
It cannot isolate a single parameter. Three recordings cannot establish
the real hammer law or transfer to other keys.

## Verification and reproduction

The [observer](../../internal/study/prediction/coupling/partials.go)
tracks the energy of the first two relative sine coordinates summed
over the three struck wires. For each coordinate the energy is
½(mv² + kx²). The endpoint kinetic cross term lies outside this
subsystem. The observer separately accounts for hammer work,
midpoint viscous loss, inertial work from endpoint acceleration and
the kinetic change when the common load updates velocity. The largest
per-step work discrepancy was below 1.4 × 10⁻¹⁷ J.

After release, multiply each work increment by the divided difference
of 10 log₁₀(E) over that step. The three terms sum to the measured
energy change in dB within 10⁻⁸ dB. The conversion term compares the
energy at the window centre with the sum of individual bridge band
powers over the whole window. It includes the difference in time
resolution. Use the previous 4096-sample Hann windows, 2048-sample
hop and ±60 Hz bands. Using common masks across all splits changes
any frame error by less than 0.013 dB.

Case 1 is the hammer-only fit and case 2 is the joint fit. The
[Go report](../../internal/study/prediction/calreport/partial.go)
checks selection IDs, work, contact duration, level and all 396
fundamental errors against the joint archive. It verifies the
[frame measurements](../../internal/study/prediction/c6-partial-study/bands.csv)
and reconstructs stereo reference power from the
[channel measurements](../../internal/study/prediction/c6-partial-study/channels.csv)
for the loud-omitted split. All 18 strikes use the original 24-key
panel. No fitting, reserved keys or playback changes were involved.

Verify the numerical archive from the repository root without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction c6-partial-report c6-partial-study
go test -count=1 -run '^(TestPartialBalance|TestArchives|TestDamagedMeasurements)$' . ./calreport
```

For a private replay use the [joint fit inputs](c6-joint.md#reproduction)
and all 20 joint-c6-NN.json checkpoints in a fresh FIELD_RUN directory.
Set IOWA_DIR to the original three C6 recordings' directory. The
channel check requires FFmpeg and verifies the prepared spectra
against the original study before exporting.

```sh
set -e
export FIELD_RUN IOWA_DIR
go test -count=1 -v -run '^TestC6Partial(Channels)?$' .
go run ../../../cmd/studies prediction c6-partial-report "${FIELD_RUN:?}/report" --export-from "$FIELD_RUN"
diff -qr c6-partial-study "$FIELD_RUN/report"
```
