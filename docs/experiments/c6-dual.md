# Calibrating C6 against the first two partials

**21 December 2026 · Steinway B, MIDI 84.** Giving the first two
partials equal weight and fitting the frequency-dependent damping
coefficient improved the second partial (H2) at all three omitted
velocities. The fundamental (H1) got worse at all three. Mean held
whole-note distance increased **7.59%**, from 0.28698 to 0.30876.

**Decision.** Retain the previous [joint fit](c6-joint.md) as the
research baseline. Keep playback unchanged. The new objective rewards
improvements in weak partials even when the strongest part of the note
deteriorates. The existing spectral guards apply to the training
strikes and use the original contact checkpoint as their reference.
They allow some of the previous joint fit's gains to be lost.

The [hammer excitation investigation](c6-excitation.md) checks
the velocity curve between these recordings and isolates the
effects of contact mechanics and impact speed. A later run
[limits the loss in the fundamental](c6-contrast.md).

[Results](../../internal/study/prediction/c6-dual-study/result.csv) ·
[Velocity contrast](../../internal/study/prediction/c6-dual-study/contrast.csv) ·
[Energy and radiation](../../internal/study/prediction/c6-dual-study/partials.csv) ·
[Calibration code](../../internal/study/prediction/c6_dual_test.go)

## Did the gains transfer?

Each row compares the previous joint fit with the new fit. Omit
the indicated recording and calibrate on the other two. Lower is
better. H1 and H2 are RMS errors in dB over the 17 later windows
centred at 256–939 ms. Whole-note distance uses all 22 windows
and averages mono and stereo-power spectral distances.

| Omitted | H1 late | H2 late | Whole-note distance |
|---|---:|---:|---:|
| Soft, 32 | 3.11 → 3.86 | 5.34 → 4.03 | 0.40815 → 0.43659 |
| Medium, 80 | 0.46 → 1.10 | 5.48 → 5.09 | 0.18538 → 0.22479 |
| Loud, 127 | 1.23 → 1.28 | 12.09 → 11.35 | 0.26741 → 0.26490 |

Across all frames and both partials, pooled training RMS fell from
4.00 to 3.62 dB and pooled held RMS from 5.49 to 5.20 dB. The
whole-note metric weights linear spectral errors, so a change of
1 dB in a strong fundamental can cost more than several dB in H2.
At 427 ms the soft fundamental deficit grew from 4.03 to 6.19 dB.
The medium strike had the largest whole-note regression. Its H2
error in the first window went from −0.82 to −4.57 dB even though
its later H2 RMS improved.

## Did loud H2 improve for the right reason?

With loud withheld, the frequency-squared loss coefficient fell by
16.85%. The late H2 mean error improved from −11.92 to −11.09 dB.
The [work measurements](../../internal/study/prediction/c6-dual-study/bands.csv)
separate the contributions to that signed change using the
[previous method](c6-partial.md#verification-and-reproduction).

| Change in loud H2 | Contribution |
|---|---:|
| Energy at hammer release | −0.657 dB |
| Reduced intrinsic loss | +1.517 dB |
| Endpoint and common load | +0.136 dB |
| Conversion and wire interference | −0.085 dB |
| Radiation and action | −0.001 dB |
| Attack normalization | −0.083 dB |
| **Total** | **+0.827 dB** |

The frequency-squared component accounts for 1.498 dB of the
1.517 dB damping gain along these trajectories. The hammer launched
less H2 energy and its first-window error went from −4.73 to −5.70 dB.
The fixed-gain upper bound for perfectly aligned wires still fell
short in all 17 late windows. These contributions describe the
selected strikes. They cannot establish the effect of changing one
parameter in isolation.

## Can one piano reproduce the change from medium to loud?

Measure the increase in H2 relative to H1 on the **same** piano
at commands 80 and 127. The recording rises 10.25 dB in the first
window and 12.86 dB averaged over later windows. Constant gain
cancels. Release measurements refer to simulated string energies.

| Omitted | Release change, old → new | First window, old → new | Late change, old → new |
|---|---:|---:|---:|
| Soft | 5.68 → 5.80 | 6.81 → 6.69 | 2.94 → 3.37 |
| Medium | 7.75 → 10.88 | 4.81 → 11.99 | 11.01 → **12.21** |
| Loud | −0.03 → −0.06 | 0.91 → 1.58 | 1.78 → **0.99** |

When loud is omitted, the new fit reproduces the mean late medium
ratio to within 0.01 dB. It also raises that ratio at loud, but by
less. Almost all the remaining loudness-dependent change comes from
wire interference. The contact forces still have essentially the same
H2/H1 balance at both speeds.

When medium is omitted, the same equations come within 0.65 dB of
the recorded late change. Both levels are too low on average, and
the model misses some individual windows. That split has heard
the loud recording. It also starts from different launch, contact,
string and radiation settings. The evidence supports investigating
how to constrain the hammer response beyond the observed speeds.
It does not identify a unique cause or establish keyboard transfer.

## How the calibration works

Start each split from the [joint fit](c6-joint.md) that omitted the
same recording. Rescore that setting with the new objective and
keep it eligible throughout. Use one physical piano for all velocities
in that split. The original contact checkpoint supplies the unchanged
guards. Case 0 in the archive is that checkpoint, case 1 is the
previous joint fit and case 2 is the new fit.

For each of two training strikes, measure H1 and H2 in the same 22
Hann windows as the [partial diagnosis](c6-partial.md). Take the
signed dB error against recorded stereo power in each band after
matching each strike's own first 200 ms RMS. Minimize the RMS of all
88 errors with equal weight. The previous objective used 34 errors
from H1 in frames 5–21 alone. Constant recording gain cancels in
both objectives. Neither uses the omitted spectrum or its loudness.
The simulated level at the omitted command still has to stay close
to its original simulated level.

The new string coordinate is the coefficient of (frequency in kHz)²
in the intrinsic amplitude decay rate. It can move between 0 and 2,
including away from a zero start. The three per-wire multipliers still
act on the entire rate. Adjusting the shared slope changes the frequency
dependence separately from those multipliers. The previous unison
spacing, common load and passive hammer parameters remain adjustable.
Keep launch, masses, strike location, patch width, inharmonicity,
soundboard and radiation fixed within each split.

- Run 16 rounds with six proposals per split. Two vary the slope
  alone by ±0.12 × 2^(−round/4), subject to bounds. One varies the
  previous string parameters alone. Three vary both. Use the best
  parent for the first four proposals and the second and third best
  for the last two, falling back to the last available rank.
- Rebuild the 24-key, 104-mode system for each proposal. Try the
  inherited hammer and up to 95 changes to it. Recompute the passive
  collision on each strike using the coupled impulse responses.
  Counts include inherited and potentially repeated settings.
- Limit changes in simulated attack level to 1 dB on all three
  commands. On each training strike limit increases in whole-note,
  attack and aggregate upper-partial distance separately to 0.005.
  Screen up to four feasible acoustic ranks for touch, with the
  previous 2.85 dB step and ±1.5 dB quiet-range limits.
- Rank feasible results only by training RMS. Reconstruct the
  [parent history](../../internal/study/prediction/c6-dual-study/progress.csv)
  before direct replay. Select no settings by held results. The
  omitted recordings have informed earlier research on this key,
  so this is a development check. All eight reserved keys remain
  untouched.

### Which constraints limited the search?

Each split had 96 string trials. “Acoustic pass” counts trials in
which at least one tested hammer met the reversal, level and spectral
guards. “Touch pass” counts trials in which one of the screened
hammers also passed the velocity checks.

| Omitted | Hammer evaluations | Acoustic pass | Touch pass |
|---|---:|---:|---:|
| Soft | 8,984 | 83 | 34 |
| Medium | 9,052 | 76 | 60 |
| Loud | 9,013 | 54 | 40 |

The [search ledger](../../internal/study/prediction/c6-dual-study/search.csv)
contains 27,049 evaluations. Of these, 7,315 passed the acoustic
checks. There were 615 touch screens and 134 feasible outer trials.
With soft omitted the touch screen eliminated 49 of 83 acoustically
viable trials. With loud omitted, 42 of 96 trials found no acoustically
viable hammer. The budget limits these counts. An unsuccessful trial
cannot establish that its string system is infeasible.

All three training winners came from the final round. The search
had not established convergence. The local fitting run took 431 s
with nine Go workers.

## Verification

The [replay](../../internal/study/prediction/c6_dual_verify_test.go)
checked 27 direct strikes for unloading, rebound, momentum, energy
balance and agreement with the accelerated solver. Maximum residual
was below 3.72 × 10⁻¹⁵ J and relative waveform discrepancy below
1.05 × 10⁻¹³. Across nine let-off gaps including nominal quiet
quarter steps, the new fits' largest measured span was 2.838 dB.

The [report](../../internal/study/prediction/calreport/dual.go)
reconstructs both training objectives from independent direct
partial traces and checks the previous fit against the earlier
archive. A lossless fixed-end projection differed from the coupled
release by 0.20075 dB on medium H2 with medium omitted. The earlier
study's 0.20 dB check still applies to its original measurements.
For this experiment the report checks the projection per unit force
power against the unchanged strike geometry and the range allowed
by wire detuning. The projection omits physical coupling and loss.
Its deviation is separate from energy conservation.

## Reproduction

From the repository root, verify the numerical archive without audio.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction c6-dual-report c6-dual-study
go test -count=1 -run '^(TestC6DualObjective|TestC6InverseMetrics|TestPartialBalance|TestArchives|TestDamagedMeasurements)$' . ./calreport
```

For a local rerun, prepare the [joint study inputs](c6-joint.md#reproduction)
and all 20 joint-c6-NN.json checkpoints in a fresh absolute FIELD_RUN
directory. The previous partial study supplies the channel measurements.
Use the same source directory as above.

```sh
set -e
export FIELD_RUN GOMAXPROCS=9 GOMEMLIMIT=1450MiB
go test -c -o "${FIELD_RUN:?}/dual.test" .
for step in Fit Verify; do
  nice -n 8 "$FIELD_RUN/dual.test" -test.v -test.timeout=90m -test.run="^TestC6Dual${step}$"
done
go run ../../../cmd/studies prediction c6-dual-report "$FIELD_RUN/archive" --export-from "$FIELD_RUN"
```
