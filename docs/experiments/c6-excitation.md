# Why C6 responds differently to faster hammer strikes

**22 December 2026 · Steinway B, MIDI 84.** Hammer stiffness and
rate-dependent felt loss have the largest average effects on the
difference between the two [C6 fits](c6-dual.md). Changing the speed
mapping alone leaves the flatter collision response almost unchanged.
The fit that predicts the medium-to-loud brightness change most
closely also predicts a deep dip around MIDI velocity 65. We have
no recording there to establish its depth. The [first window](#do-the-recordings-support-a-dip)
does show a minimum at the medium strike.

**Decision.** Keep the previous joint calibration as the reference.
A good two-point brightness change is insufficient evidence of a
realistic hammer response. Protect fundamental accuracy on the
training strikes in future searches and test the intermediate
velocity curve against independent observations where possible.
Do not penalize the dip itself. The [follow-up](c6-contrast.md)
calibrates against the first-window ratios.

[Velocity sweep](../../internal/study/prediction/c6-excitation-study/levels.csv) ·
[Contact measurements](../../internal/study/prediction/c6-excitation-study/sweep.csv) ·
[Factor effects](../../internal/study/prediction/c6-excitation-study/effects.csv) ·
[Go experiment](../../internal/study/prediction/c6_excitation_test.go)

## What happens between the recordings?

Freeze each of the three two-partial calibration winners. Each
uses two recorded velocities and omits the third. Simulate all
127 integer commands with the existing controller. The table gives
the level of the second partial (H2) relative to the fundamental
(H1), in dB, averaged over 17 windows centred at 256–939 ms.
More negative numbers indicate less H2. The recorded values use
stereo power, so constant recording gain cancels.

| Velocity | Recorded | Soft omitted | Medium omitted | Loud omitted |
|---:|---:|---:|---:|---:|
| 1 | — | −26.82 | −11.85 | −27.07 |
| 16 | — | −17.74 | −10.23 | −29.78 |
| 32 | −21.43 | −18.94 | −19.71 | −23.38 |
| 48 | — | −22.91 | −22.80 | −23.42 |
| 64 | — | −24.80 | **−37.65** | −24.20 |
| 65 | — | −24.65 | −37.55 | −24.23 |
| 80 | −24.33 | −20.32 | −26.51 | −24.33 |
| 100 | — | −17.17 | −20.40 | −23.82 |
| 127 | −11.47 | −16.95 | −14.30 | −23.33 |
| **80 → 127** | **+12.86** | **+3.37** | **+12.21** | **+0.99** |

The medium-omitted fit predicts a fall of 17.94 dB from 32 to
64 followed by a rise of 23.35 dB to 127. Its prediction at 80
is already on the way back up. The loud-omitted fit stays within
a 1.17 dB range from 32 to 127. The late averages alone establish
neither behaviour. The recorded velocity labels denote pp,
mf and ff, with unknown impact speeds. The step checks in the
previous calibration measured H1 and broadband level. They allow
a broad dip in a quieter partial.

### Do the recordings support a dip?

*Added on 22 December 2026.* The late average mixes the excitation with
beating of both partials. The first window (0–85 ms) is closer to
the strike. There the recorded ratio has a clear minimum at medium.

| First-window H2/H1 in dB | 32 | 80 | 127 | 32 → 80 | 80 → 127 |
|---|---:|---:|---:|---:|---:|
| Recorded | −13.87 | −28.66 | −18.41 | **−14.78** | **+10.25** |
| Soft omitted | −18.85 | −24.20 | −17.51 | −5.35 | +6.69 |
| Medium omitted | −17.24 | −32.83 | −20.84 | **−15.59** | **+11.99** |
| Loud omitted | −20.75 | −25.21 | −23.63 | −4.46 | +1.58 |

Each microphone shows the minimum on its own. The fit with the deep dip
matches both recorded changes most closely without having heard the
medium strike. This supports a velocity region with strong
cancellation. It does not support the predicted depth of −50 dB in this
window at velocity 64, or its position between the recordings.

## What changes during contact?

For each wire, evaluate the force integral at its own fixed-end H1
and H2 frequencies. Sum the squared magnitudes across wires. Divide
each sum by the sum of squared wire impulses to separate spectral shape
from total impulse. The ratio of these normalized powers measures
relative excitation before acoustic radiation. It excludes phase
cancellation between different wires.

| Change from 80 to 127 | Medium omitted | Loud omitted |
|---|---:|---:|
| Speed in m/s | 2.52 → 4.00 | 2.81 → 5.00 |
| Contact span in samples at 48 kHz | 96 → 85 | 56 → 52 |
| Peak force in N | 38.17 → 63.25 | 55.41 → 101.95 |
| Normalized H1 force power | −1.97 dB | +1.58 dB |
| Normalized H2 force power | +9.20 dB | +1.53 dB |
| H2/H1 force ratio | **+11.18 dB** | **−0.05 dB** |
| H2/H1 string energy at release | +10.88 dB | −0.06 dB |

With loud omitted, both partials gain almost equally. With medium
omitted, the longer force pulse leaves little H2 near the middle
of the range. As the pulse shortens, H2 recovers while normalized
H1 declines. The direct mechanical solve confirms that this change
is already present when the hammer leaves the wires.

### Why does H2 dip around 65?

Split each solved pulse in time at half of the total impulse.
For each partial take the complex force integral before and after
that instant on each wire. Compare the power of their sum with the
sum of their powers. Add powers across wires only after forming
the within-wire cross term. Large negative values mean that the two
parts of the pulse oppose each other at that frequency.

| H2 cancellation in dB | Velocity 65 | Velocity 80 | Velocity 127 |
|---|---:|---:|---:|
| Medium omitted | −51.65 | −39.9 | −31.1 |
| Loud omitted | −16.0 | −16.4 | −16.1 |

For the medium-omitted fit at 65, H1 cancellation is only −18.56 dB.
Moving the impulse split to 40% or 60% still gives more than 51 dB
of H2 cancellation. The [pulse measurements](../../internal/study/prediction/c6-excitation-study/pulse.csv)
give 0.020 µJ of H2 energy at release at 65, 0.503 µJ at 80 and
9.99 µJ at 127. The cancellation number depends on the partition.
It measures interference in the force integral. Dissipation and
recorded level errors are separate quantities.

## Is the velocity mapping responsible?

Evaluate both collisions at both pairs of physical speeds. These
are changes in the H2/H1 **force** ratio, before radiation.

| Frozen mechanics | 2.52 → 4.00 m/s | 2.81 → 5.00 m/s |
|---|---:|---:|
| Loud omitted | −0.31 dB | −0.05 dB |
| Medium omitted | +11.18 dB | +14.30 dB |

The contrast persists at matched speeds. The 5 m/s probe exceeds
the normal maximum of the medium-omitted controller. The first
column stays within both controllers' speed ranges.

## Which physical inputs matter?

Use the loud-omitted collision as the starting point and the
medium-omitted collision as the endpoint. Switch eight groups
of inputs between their two frozen values, solving simultaneous
contact at both speeds for each of the 256 combinations. These
[diagnostic solves](../../internal/study/prediction/c6-excitation-study/probes.csv)
produce force measurements only. No hybrid instruments are fitted,
selected or exported.

The columns below give each group's contribution in dB to the
11.23 dB difference in force contrast. The average is the exact
Shapley value over all 40,320 orders. “First” changes only that
group from the starting point. “Last” holds every other group at
the endpoint. Only the average column is additive.

| Input group | Average | First | Last |
|---|---:|---:|---:|
| Deep felt stiffness and exponent | +6.67 | −0.19 | +11.52 |
| Rate loss, speed scale and gradient | +2.62 | +0.14 | +12.39 |
| Hammer mass | +1.20 | −4.17 | +3.94 |
| Strings, strike patch and coupled support | +0.90 | −2.69 | +1.35 |
| Wire height offsets | +0.20 | +0.83 | −0.42 |
| Shallow felt depth and profile | +0.18 | +0.06 | +0.45 |
| Relative face stiffness | +0.02 | −0.03 | +0.26 |
| Impact speed mapping | −0.56 | −0.26 | −3.12 |

Both deep felt laws have the same exponent. The stiffness coefficient
is about 22 times higher when loud is omitted. Simply exchanging
stiffness and rate loss together on that system yields −0.06 dB of
force contrast, still almost flat. Conversely, restoring either
original group alone on the medium-omitted system removes the rise.
Stiffness and rate loss work in combination with the rest of the
collision. These numbers depend on the chosen endpoints and grouping.
They cannot identify the real piano's stiffness from audio.

## Would protecting H1 have helped?

Apply a [retrospective check](../../internal/study/prediction/c6-excitation-study/fundamental.csv)
using only the two training recordings in each split. Require their
pooled late H1 RMS to stay at or below the previous joint fit.

| Omitted | Previous H1 RMS | Two-partial H1 RMS | Pass |
|---|---:|---:|---|
| Soft | 0.513 dB | 0.639 dB | No |
| Medium | 0.773 dB | 1.156 dB | No |
| Loud | 0.643 dB | 0.865 dB | No |

This rule would have rejected all three winners before inspecting
the omitted strikes. It cannot establish how well a constrained fit
would perform. No new optimization or playback change was made.

## Verification and reproduction

The [Go report](../../internal/study/prediction/calreport/excitation.go)
checks each recorded command against the previous numerical archive,
including both acoustic ratios and the original force powers.
The three full velocity sweeps use the coupled response kernels.
An independent direct solver replays velocities 32, 64, 65, 80 and
127 for each setting. All 15 checks passed with maximum energy
residual below 3.72 × 10⁻¹⁵ J and relative waveform discrepancy below
9.19 × 10⁻¹⁴. Unit tests distinguish cancellation within a wire from
power addition across wires and check the interaction attribution.

From the repository root, verify without recordings.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction c6-excitation-report c6-excitation-study
go test -count=1 -run '^(TestExcitationSplit|TestExcitationEffects|TestArchives|TestDamagedMeasurements)$' . ./calreport
```

For a local replay, use a fresh FIELD_RUN with the [two-partial
study inputs](c6-dual.md#reproduction) and its seed and 16 round
checkpoints. Run from the same directory.

```sh
set -e
export FIELD_RUN GOMAXPROCS=6
go test -count=1 -v -run '^TestC6Excitation$' .
go run ../../../cmd/studies prediction c6-excitation-report "${FIELD_RUN:?}/report" --export-from "$FIELD_RUN"
diff -qr c6-excitation-study "$FIELD_RUN/report"
```
