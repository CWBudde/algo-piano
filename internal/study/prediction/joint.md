# Meta Upright joint fitting

Run `go run ./internal/study/prediction -joint "$work/raw.npy"` with the
[pinned recording array](README.md). Standard output contains the
[144 predictions](joint.csv). Standard error reports board settings by
held velocity. No listening clips or production banks are written.

## What was optimized

Each fold withholds the same velocity across the panel and its neighbors.
The [sequential fit](identification.md) supplies a common starting point.
The [joint search](physical/joint.go) alternates two blocks twice, with a
smaller second step. It minimizes mean training spectral error across
three recorded velocities, both solvers and six keys.

- Per key, vary base decay and the amplitude of the passive loss filter
  together, then hammer stiffness and strike position together. Scale the
  filter weight by 0, 0.5, 1 or 1.5, compensating the base for the weight
  change and trying offsets of ±1 then ±0.5 per second or zero. Try stiffness
  factors of ¼, 1 and 4, then ½, 1 and 2, and position shifts of zero or
  ±0.025 then ±0.0125 of speaking length. Retain the current values on ties.
- Recompute the dry training strikes and refit the shared causal board
  against short-time spectra after each key pass. The board affects the
  next pass of key fitting. Pitch, stretch, quadratic damping, filter lag,
  felt law, contact integration, wire count, detuning and bridge load stay
  fixed. This is a bounded local search.

The regularized arm starts independently at the same sequential solution.
It adds 0.005 times the sum of squared differences from fixed adjacent-key
estimates to each key's objective. A fourfold stiffness change, a strike
position change of 0.025, or a doubling of all four partial decay rates
each costs 0.005 per neighbor. Decay comparisons use log ratios of rates
at corresponding partials, before bridge loading. This weight is exploratory.

| Pilot MIDI | Training neighbors |
| ---: | --- |
| 33 | 32, 34 |
| 39 | 38, 40 |
| 40 | 39, 41 |
| 60 | 61 |
| 70 | 71 |
| 88 | 87, 89 |

Neighbor anchors use the initial string and hammer fit followed by the
partial-slope fit. Only their three training strikes enter these estimates.
The panel includes one adjacent pair, 39 and 40. Their anchors remain fixed
to avoid order dependence. Keys 36, 59, 69 and 86 remain reserved. The
regularized arm has extra training information from eight non-panel notes.
Lower contrast measures agreement with those anchors, without independently
establishing their physical accuracy.

## Results

Lower is better. The two solvers share the same 24 test strikes.
Training error excludes the penalty. Contrast sums the penalty terms per
key before multiplying by 0.005. The last column is median absolute error
over the first four partial decay rates, measured as in the
[previous study](identification.md).

| Fit | Training | Contrast | Held out | Attack | Sustain | Envelope dB | Decay dB/s |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Sequential | 0.42333 | 5.00 | 0.43395 | 0.57810 | 0.42428 | 0.80637 | 3.08 |
| Joint | 0.37855 | 5.96 | 0.40023 | 0.57256 | 0.38348 | 0.80734 | 4.55 |
| Regularized | 0.37852 | 3.36 | 0.39530 | 0.56940 | 0.38009 | 0.81034 | 4.74 |

| Key | Sequential | Joint | Regularized |
| --- | ---: | ---: | ---: |
| A1 | 0.51699 | 0.49808 | 0.49204 |
| E♭2 | 0.42043 | 0.36906 | 0.37082 |
| E2 | 0.58149 | 0.50982 | 0.51600 |
| C4 | 0.28419 | 0.28854 | 0.29133 |
| B♭4 | 0.31539 | 0.22104 | 0.23247 |
| E6 | 0.48522 | 0.51485 | 0.46913 |

Joint fitting improved 39 of 48 predictions versus sequential fitting.
Regularization improved 37 versus sequential and 21 versus joint, with two
ties versus joint. Both new searches ended at the 1200 Hz low-pass and
0.25 decay multiplier lower bounds in all four folds.

Almost the entire mean advantage of regularization over joint fitting
comes from one strike, E6 at velocity 32. Excluding that strike as a
sensitivity check gives 0.39109 joint and 0.39103 regularized. Excluding
all of E6 gives 0.37731 and 0.38053 respectively. The full panel remains
the primary comparison.

At C4 velocity 80, Modal and DWG went from 0.21420 and 0.22200 to 0.20818
and 0.21277 with joint fitting. Regularization regressed to 0.24262 and
0.24885. The damping parameters stayed the same. Joint fitting moved the
strike position from 0.115 to 0.1025, while regularization retained 0.115.
The two boards also differ at 796 Hz.

The stronger overall spectral fit comes with worse individual decay slopes.
Even median absolute fundamental decay error rose from 2.32 to 4.17 and
4.53 dB/s respectively. These matches cannot validate physical parameter
recovery or establish listening preference. Keep both searches experimental.
