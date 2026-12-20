# Steinway G6 · Does staggered hammer contact restore the soft swell?

**Staggered contact changes the relative motion of the wires enough to
produce a soft swell and a loud fade together.** The medium strike
remains a problem. In both solvers a fixed gain and phase per wire
across the fundamental band must miss at least one of the three
recorded changes by more than 2 dB.

## What changed

Repeat the [wire study](g6-wires.md) with pp withheld across the
keyboard. Reproduce the [hammer clearance search](g6-contact.md)
using only mf and ff. It again selected 160 µm of clearance on the
two lower-pitched wires and zero on the highest. The two clearances
are at the search limit. They are hypotheses about hammer alignment,
not measurements of the instrument.

All three velocities use that one hammer geometry. Frequencies,
damping, board, bridge and contact law stay fixed. The nominal wire
frequencies remain 1577.20, 1579.25 and 1580.44 Hz. The trace again
shows zero bridge corrections. The hammer contacts the high wire first.
The last nonzero force on pp occurs at samples 76 and 77 in Modal and
DWG respectively, about 1.6 ms into the simulation.

## Relative motion

The maximum angular difference across strikes at matching frame times
from 128 to 939 ms is measured relative to the middle wire. At 299 ms
the high wire's fundamental band level is nearly 6 dB below the middle
wire on pp. On ff it is slightly higher.

| Solver | High wire phase spread, simultaneous | High wire phase spread, staggered | Low wire phase spread, staggered | High minus middle level at 299 ms, pp / ff |
|---|---:|---:|---:|---:|
| Modal | 0.040° | 42.54° | 0.20° | −5.77 / +0.94 dB |
| DWG | 0.020° | 60.03° | 0.18° | −5.95 / +0.53 dB |

Between 299 and 427 ms, the summed endpoint powers on pp fall by
4.69 dB in Modal and 4.70 dB in DWG. Yet the mean signal rises by
0.68 and 3.33 dB. Changing interference accounts for this recovery
without energy transfer between strings after contact. The first
predicted dip remains at 213 ms against 128 ms recorded. The second
moves from 469 ms to 341 ms in Modal and to 299 ms in DWG.

## Prediction and reconstruction

All entries are changes in fundamental amplitude from 299 to 427 ms
in dB. The physical output includes the original board. The diagnostic
mixes use the outgoing wire signals before the board, with one constant
complex weight per wire and no feedback into the simulation.

| Readout | Solver | pp | mf | ff |
|---|---|---:|---:|---:|
| Recording | Mono | +16.26 | +5.17 | −4.75 |
| Physical output, simultaneous | Modal | −9.68 | −9.74 | −9.76 |
| Physical output, simultaneous | DWG | −9.77 | −9.83 | −9.85 |
| Physical output, staggered | Modal | +0.81 | −10.90 | −11.72 |
| Physical output, staggered | DWG | +4.12 | −9.86 | −11.12 |
| Mix fitted to mf and ff envelopes | Modal | +0.81 | −5.45 | −5.98 |
| Mix fitted to mf and ff envelopes | DWG | +2.32 | −5.40 | −6.13 |
| Mix fitted to pp envelope | Modal | +8.46 | +6.02 | +5.61 |
| Mix fitted to pp envelope | DWG | +8.50 | +6.49 | +5.79 |

Only the physical and mf/ff rows predict pp without using the soft
recording. The two envelope searches use the [same 20 frames and
level-offset removal](g6-wires.md#full-envelope-check). On pp the
unweighted mean's envelope RMSE improves from 7.16 to 6.74 dB in
Modal and from 7.18 to 6.51 dB in DWG. Fitting the mix to mf and ff
gives 6.97 and 6.75 dB, respectively. Using pp itself gives 4.93
and 4.94 dB, but then predicts a rise at ff.

## Can one fixed mix match all three changes?

The [earlier upper bound](g6-wires.md#how-the-bound-works) on pp minus
ff was below 0.67 dB. With gaps the bound becomes loose, at 75.50 dB
in Modal and 78.14 dB in DWG. A large upper bound alone cannot show
that a particular combination is possible. Two further checks answer
that question for these same frozen signals.

1. Fit only the two measured frames at pp and ff. This intentionally
   uses the answers. A single mix per solver reproduces both changes
   within 0.001 dB. Those weights produce −3.88 dB at mf in Modal and
   −4.52 dB in DWG, against the recorded +5.17 dB. The [run log](../../internal/study/prediction/g6-gap-wires.log.txt)
   contains the weights and changes.
2. Check all possible constant complex weights, including those the
   numerical search missed. The three recorded changes cannot all be
   matched within 2 dB. This tolerance was chosen as an exploratory
   diagnostic. It is neither the exact minimum error nor an audibility
   threshold.

### Why the second check excludes every fixed mix

Let A and B be the three-wire spectral matrices at the earlier and later
frames, in the real six-column representation used by the wire study.
For any nonzero vector w of complex weights expressed as six real
numbers, the predicted power ratio is ‖Bw‖² / ‖Aw‖².

To be within 2 dB of every recording, pp must rise by at least 14.26 dB,
mf by at least 3.17 dB and ff must change by at most −2.75 dB.
These are three necessary conditions. Use the unrounded recordings
and let r equal 10 raised to the relevant dB limit divided by 10.

- For pp and mf, form Q = r AᵀA − BᵀB.
- For ff, form Q = BᵀB − r AᵀA.

Each condition requires wᵀQw ≤ 0. Divide each Q by the positive trace
of r AᵀA + BᵀB, which removes arbitrary per-strike gain. Add the three
matrices. Their sum has smallest eigenvalue **+0.002820 in Modal** and
**+0.003391 in DWG**. Its quadratic form is positive on every nonzero w,
contradicting simultaneous satisfaction of the three conditions.

This result applies to this G6 calibration and fixed weights across the
±45 Hz fundamental band. It leaves open filtering with memory, other
mechanical parameters and take-to-take differences. One recording per
dynamic cannot establish how repeatable the effect is. Keep the
staggered contact result experimental. Production voices are unchanged.

The [bridge and tuning profiles](g6-mechanics.md) test both hammer
settings while varying coupling and low-wire frequency independently.

## Reproduction

Use the [Iowa preparation](../../internal/study/prediction/steinway.md)
and append the central cache directory after the AIFF directory if needed.

```sh
study=internal/study/prediction
work=$(mktemp -d)
go run ./$study -g6-gap-wires -steinway "$IOWA_DIR" > "$work/frames.csv" 2> "$work/run.log"
go run ./cmd/studies prediction g6-wires-summary --gaps "$work/frames.csv"
go test ./$study/... -run 'TestWire'
```

[All 132 frames](../../internal/study/prediction/g6-gap-wires.csv) ·
[Feasibility calculation](../../internal/study/prediction/g6_gap_wires.go) ·
[Summary and control checks](../../internal/study/prediction/summary/wires.go) ·
[Synthetic tests](../../internal/study/prediction/g6_wires_test.go).

The summary compares every source frame and fitted frequency with the
simultaneous-contact study and checks both after-board pp changes against
the original clearance experiment. Independent calibration runs gave
identical frame tables.
