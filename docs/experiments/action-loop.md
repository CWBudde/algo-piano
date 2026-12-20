# Steinway B · hammer, bridge and attack radiation

**20 December 2026 · Keep the fixed 248-step reference.** The private
loop stopped after five consecutive rejections. An additional resonance
driven by hammer force helped soft D7 and F7, mainly in Modal. The
overall gain was 0.124%, below the 1% required for promotion. The
development target of 0.25 remains open.

[Decision ledger](../../internal/study/prediction/action/campaign-ledger.csv) ·
[Per-strike scores](../../internal/study/prediction/action/campaign-scores.csv) ·
[Training totals](../../internal/study/prediction/action/training.csv) ·
[Attack traces](../../internal/study/prediction/action/attack.csv) ·
[Objective comparisons](../../internal/study/prediction/action/objectives.csv)

## What transferred to withheld velocities?

Lower error is better. The last two columns average Modal and DWG at
nominal velocity 32. The overall mean uses all three withheld velocities
and both solvers on every key.

| Round | Change | Mean error | Reduction | Keys improved | Soft D7 | Soft F7 |
|---|---|---:|---:|---:|---:|---:|
| 0 | Fixed 248 | 0.462916 | — | — | 1.002 | 1.048 |
| 1 | Hammer and bridge refit | 0.462942 | −0.006% | 14 | 0.990 | 1.054 |
| 2 | Force-driven resonance | 0.462342 | +0.124% | 17 | 0.945 | 0.975 |
| 3 | Attack normalization | 0.463244 | −0.071% | 13 | 0.999 | 0.940 |
| 4 | Late background weighting | 0.462885 | +0.007% | 14 | 0.990 | 1.054 |
| 5 | Both objective changes | 0.463244 | −0.071% | 13 | 0.999 | 0.940 |

All five improved their training objective. All five cleared the other
guards and missed the minimum mean improvement. The reference therefore
stayed the same for every round. The server used up to 64 workers for
201 seconds. There were 315,936 training output evaluations from 222,624
physical strikes. A local replay reproduced all 864 held predictions
exactly apart from timing, verified the parent and winning training
costs within 10⁻¹², and repeated the same stop decision.

The resonance reduced soft D7 error by 5.6% and soft F7 by 7.0%.
The reductions in Modal were 0.112 and 0.142, against 0.001 and
0.006 in DWG. Remove just those two soft strikes from the comparison
and mean error increases from 0.44685 to 0.44812. The largest losses
across dynamics were E6 (+0.0264) and A6 (+0.0097). Soft E6 in
DWG rose from 0.453 to 0.588. A single extra mode shared across a
panel does not reliably transfer to other keys.

## Where does the short DWG attack appear?

The hammer force pulses have similar durations across solvers. The
5–95% spans of squared force are 0.60 ms on D7 and 0.44 ms on F7
in both. By the time the signal reaches the input of the board,
the solvers differ markedly. Each percentage below is the largest
share of the first 200 ms of squared signal in any 10 ms window,
measured independently at each point. These are concentration
measures, not mechanical energy transfers.

| Soft note | Solver | Before board | After board | With extra resonance | Recorded stereo power |
|---|---|---:|---:|---:|---:|
| D7 | Modal | 59.6% | 67.7% | 74.8% | 40.0% |
| D7 | DWG | 94.1% | 91.2% | 87.3% | 40.0% |
| F7 | Modal | 38.9% | 47.1% | 45.2% | 37.4% |
| F7 | DWG | 88.7% | 83.3% | 66.5% | 37.4% |

The existing board already softens the DWG concentration. The extra
mode helps DWG timing, especially on F7, yet leaves a large gap.
Modal D7 gets a better spectral score even as its attack becomes
more concentrated. Timing needs its own diagnostic.

The [string outputs](../../internal/study/prediction/physical/bridge3.go)
use different observables. DWG takes the outgoing traveling wave at
the contact patch. Modal sums the mode velocities with alternating
signs. Both feed a mean across wires to the board. The early difference
could reflect this choice of signal or the underlying string dynamics.
The force spans alone cannot separate them. A useful next test would
compare equivalent bridge observables with mechanics frozen.

## How much does the objective matter?

Re-scoring the **unchanged reference** with Hann-based gain raises
the mean from 0.46292 to 0.47985. On soft D7 and F7, matching the
first three scored frames to stereo power requires an extra 11.1
and 8.5 dB in DWG, versus 4.6 and 2.2 dB in Modal. The short DWG
pulse strongly affects the conventional normalization. Refitting
under the new convention helps F7 but fails to improve the full panel.

Reducing late low-band weights on the unchanged reference lowers
D7 from 1.002 to 0.907 and F7 from 1.048 to 1.005. Across the panel
the mean falls to 0.46044. These are differences in scoring alone.
When actually refitted, the background adjustment changes only two
of 72 choices relative to round 1. Combined with Hann normalization,
it selects exactly the same 72 mechanisms as round 3. Background
matters to the reported error on quiet treble notes, with little
influence on this search. See the [earlier recording analysis](soft-treble.md)
for individual microphone measurements.

## How the loop works

The [controller](../../internal/study/prediction/action_loop_test.go)
starts from the [fixed 248-step solution](fixed-tuning.md). For each of
24 development keys, withhold one Iowa dynamic across the panel and
fit the other two. Share the fitted mechanism across velocities and the
Modal and DWG solvers. This gives 72 fits and 144 withheld predictions
per round. All eight reserved keys remain outside the experiment.

Each [search](../../internal/study/prediction/action_search_test.go)
starts at the last accepted calibration. The schedule repeats with new
draws and shifted resonance frequencies if an improvement resets the
rejection count. The first cycle covers five comparisons.

1. For each key and fold, compare the parent with 192 distinct moves
   in hammer stiffness, mass, contact position, hammer geometry, felt
   law and bridge loading. Vary one to four coordinates per draw.
   Keep the strike speed curve, tuning, stretch, unison, string losses
   and existing board fixed.
2. Drive one additional damped velocity mode with the simulated total
   contact force. Apply the same high-pass and low-pass filters as the
   board, without a direct copy of the force. Select one setting per
   six-key panel and fold. Compare bypass with nine quarter-octave
   frequencies from 200 to 800 Hz, three decay times to −60 dB
   (80, 160 and 320 ms) and twelve signed gains with magnitudes
   from 1/4096 to 1/4 in factors of four. Each strike can be reused
   for all 325 settings. This tests a possible radiation path.
   The mode has no mechanical feedback. The energy check covers
   the hammer, wires and bridge interaction only.
3. Repeat the mechanical search using a gain that matches the pooled
   spectral energy of the first three overlapping Hann frames below
   12 kHz in each view. These frames cover 0–171 ms. This reduces
   the influence of a short pulse at the start of the 200 ms RMS window.
4. Instead use the original gain and reduce the weight of low-frequency
   residuals in frames starting at 512–896 ms. For each training take
   and view, measure power below 1.2 kHz in the 85 ms preceding the
   crop. Multiply the squared residual below 1.2 kHz by
   `max(0, 1 − preceding power / frame power)`, using the same band
   in both powers and leaving the frame denominator unchanged.
   This can affect lower fundamentals too. One take (MIDI 25 at
   velocity 80) lacks that window and retains full weight.
   The pre-strike level is an estimate of background and may differ
   from the noise during the note.
5. Apply both training changes together to the same mechanical search.

The [original metric and acceptance checks](../../internal/study/prediction/campaign_metrics_test.go)
always decide promotion. A candidate must improve the mean by at least
1% and improve at least 13 keys while passing the per-key, dynamic,
solver, view, time-window, tuning, decay and energy limits.
The loop stops when the accepted mean reaches 0.25 with median pitch
and decay errors at most 3 cents and 3 dB and energy excess at most
10⁻¹⁰ J, after five consecutive rejections, or after 18 challengers.
Repeated use of withheld dynamics makes this development evidence.
Independent validation and listening remain open.

## Reproduce

The numerical archive can be checked without recordings from the repository root.

```sh
study=internal/study/prediction
go test -count=1 -run '^Test(Action|Campaign)' "./$study" "./$study/physical"
```

For a new private run, use the [campaign source paths](../../internal/study/prediction/campaign.md#reproduce-or-resume),
the seed directory as `base` and the [fixed checkpoints](fixed-tuning.md#reproduce)
as `fixed`. Keep the working directory on a private local filesystem.

```sh
work=$(mktemp -d "$HOME/.cache/steinway-action.XXXXXXXX")
MULTI_BASE="$base" ACTION_FIXED="$fixed" ACTION_PREPARE="$work" \
  go test -count=1 -run '^TestActionPrepare$' "./$study"
CGO_ENABLED=0 go test -c -o "$work/loop.test" "./$study"
ACTION_RUN="$work" "$work/loop.test" -test.v -test.timeout=2h -test.run='^TestActionLoop$'
```

To resume, repeat only the last command. For a separate worker of the
same architecture, transfer only the binary and private `input.gob`
to a fresh restricted directory, run there and return all
`round-??.json` files. Verify transfer checksums before removing the
temporary worker files. Each checkpoint includes a digest, the input
identity and the identity of the accepted parent. A restart replays
the completed prefix before training. Run the following locally to
recheck held predictions, training costs and diagnostic tables.

```sh
ACTION_RUN="$work" ACTION_REPLAY=1 ACTION_AUDIT="$work" \
  go test -count=1 -timeout=30m -run '^TestAction(Loop|Audit)$' "./$study"
go run ./cmd/studies prediction campaign-report "$work"
```
