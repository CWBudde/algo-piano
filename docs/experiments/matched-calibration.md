# Which changes survive a matched hammer search?

**20 December 2026 · Steinway B.** The
[combined calibration](combined-calibration.md) reached a lower error
after adjusting the hammers with the soundboard projection active.
We repeated that search with the ordinary acoustic field, tested a
rule to limit the final acoustic adjustment, and isolated the
regression on soft C6. The same 24 development keys and three
velocity splits were used throughout. The eight validation keys
remained closed.

**Decision.** The hammer search explains most of the improvement.
The low-frequency projection has no consistent advantage at
calibrated positions. Keep the existing projected checkpoint as
the comparison that passed all nine gaps. Use the ordinary field
as the simpler acoustic control. The transfer check retained the
pre-update field every time. Soft C6 still has a deep cancellation
of the fundamental during sustain. No playback settings changed.

[Paired comparisons](../../internal/study/prediction/matched-study/paired.csv) ·
[Acoustic decisions](../../internal/study/prediction/matched-study/selection.csv) ·
[Measured predictions](../../internal/study/prediction/matched-study/summary.csv) ·
[Continuity](../../internal/study/prediction/matched-study/steps.csv)

## Does the low-band projection account for the improvement?

Start with the same guard hammers and either of the two existing
192-step acoustic fits, called `hammer` and `combined` in the
previous study. The second uses a relative pressure calculation
on the 17 bridge resonances centred below 200 Hz. Both have the
same 12 spatial supports, fixed string properties, 104 passive
body modes and connected neighbours. The acoustic fits precede
hammer adjustment, so this compares whole calibration procedures.

Run the [same hammer search](../../internal/study/prediction/combined_contact_test.go)
for both. Each key has 1,536 proposals per split using identical
initial random streams. Proposals depend on accepted changes, so
the trajectories can diverge. Keep the 0.25 m/s initial release,
2.85 dB step screen and 1.5 dB range allowance unchanged. No
recorded gain or velocity below the softest recording is assumed.
Each error averages 72 omitted one-second predictions against mono
and stereo-power targets. Lower is better.

In the first pair, the projection reduced error by just 0.00022
and improved 15 of 24 key means. To check optimizer sensitivity,
[repeat the pair twice](../../internal/study/prediction/matched_repeat_test.go),
offsetting both streams by 1,000 then 2,000. The repetitions retain
measurements only. They are never used to choose settings. These are
repeated optimizations of the same observations, not independent
pianos or extra recordings.

| Paired run | Ordinary field | Projected field | Projected minus ordinary | Projected key wins |
|---|---:|---:|---:|---:|
| Original seeds | 0.36671 | 0.36648 | −0.00022 | 15/24 |
| Offset 1,000 | 0.36547 | 0.36622 | +0.00075 | 13/24 |
| Offset 2,000 | 0.36590 | 0.36633 | +0.00043 | 10/24 |
| Mean across searches | **0.36602** | 0.36635 | +0.00032 | 11/24 |

Across 432 key, velocity split and search combinations, 602,040
proposals were scored, including 100,174 from the previous study.
Of those, 62,298 reached the step test and 44,473 were accepted
during search. The largest one-second mechanical energy residual
was below 8.76 × 10⁻¹³ J.

Both means improve on [Level](bridge-touch.md) at 0.37023.
The ordinary field's 0.09% advantage is small compared with the
spread between runs. On average, projection reduced loud error
by 0.00011 but increased medium error by 0.00060 and soft error
by 0.00048. This comparison concerns calibrated positions.
The [earlier gain at omitted positions](combined-calibration.md#what-happens-between-calibrated-positions)
was measured before hammer recalibration. We cannot assume that
the same gain survives it.

### Velocity continuity in the original pair

Both fits passed the 3 dB check for all 9,072 adjacent intervals
at nominal let-off from MIDI 1 to 127. The median broadband rise
from 1 to 32 was 21.70 dB for the ordinary field and 21.63 dB for
the projected field. On the [nine-gap check](combined-calibration.md#did-quiet-control-survive),
two of the ordinary field's 20,088 quiet pitch-band intervals
exceeded 3 dB. Both were F7 at 7→8 with the soft recording omitted,
at gaps of 1.389 and 1.488 mm. The worst step was 3.028 dB versus
2.968 dB with projection. All broadband intervals passed. This is
a narrow engineering margin and gives no evidence that the difference
is audible. The repeat searches use the same three-gap screen during
training. The nine-gap check applies to the original pair only.

## Can we decide when to stop without seeing the omitted velocity?

The [constrained refit](../../internal/study/prediction/matched_acoustic_test.go)
treats the final acoustic adjustment as a proposed change to all
1,344 gains together. In each split, fit the change for 192 steps
on one training dynamic, then evaluate its effect on the other.
Reverse the roles. Evaluate fractions 0, 1/16, …, 1 of the gain
change before normalization. The field is linear in its gains, so
these tests can use the two unnormalized simulated signals. The
resulting instrument has a single field for all velocities.

Average the two transfer losses per key. Starting at zero, take
the smallest fraction within one paired standard error of the
minimum across keys. Use that fraction of the final change fitted
on **both** training dynamics. Neither the fraction nor the fitted
change uses the omitted dynamic. The initial acoustics and hammer
parameters have already seen the two training dynamics, so this
checks only how a further adjustment transfers.

| Acoustic field | After hammer fit | After full acoustic update | With transfer check |
|---|---:|---:|---:|
| Ordinary | 0.36671 | 0.36747 | **0.36671** |
| Projected | 0.36648 | 0.36702 | **0.36648** |

All six comparisons selected zero. Even the unadjusted minimum
was at zero, before applying the standard error allowance. A 1/16
update increased the mean transfer error in each comparison.
The full update reduced training error from 0.29591 to 0.29573
and from 0.29635 to 0.29605 respectively. Omitted soft error
rose from 0.41657 to 0.41890 and from 0.41563 to 0.41830.
The constraint prevented these losses by keeping the existing
acoustics. It found no additional gain. The regenerated zero-update
sweeps matched the corresponding pre-update CSVs byte for byte.

## Why did soft C6 regress?

Hold out velocity 32 on MIDI 84. First compare the earlier mechanics
with gravity to the [guard hammer](hammer-felt.md) on the **same**
acoustic field. Four properties changed. For the [diagnostic](../../internal/study/prediction/matched_c6_test.go)
switch them independently in all 16 combinations. Average each
change's contribution over all 24 orders to share interaction effects.
This describes sensitivity within the simulation. The recording
does not measure the height of any particular wire.

| Property switched | Contribution to change in omitted soft error |
|---|---:|
| Left wire height | +0.03841 |
| Right wire height | +0.02087 |
| Rate loss coefficient | +0.00038 |
| Rate loss speed scale | +0.00158 |
| **Total** | **+0.06125** |

The two wire heights account for **96.8%** of the increase from
0.41444 to 0.47569. The hammer first loads the right wire. The
middle wire starts in sample 1 in the control and sample 4 with
the guard, about 63 µs later at 48 kHz. The left wire moves from
sample 5 to sample 6. The right wire's share of impulse rises
from 37.9% to 40.7%. The stiffness, tuning, decay constants and
shallow surface layer are unchanged in this comparison.

The [frequency breakdown](../../internal/study/prediction/matched-study/c6-parts.csv)
assigns +0.05821 of the +0.06125 error to bins within 60 Hz
of the fundamental. As in the previous study, divide each band's
change in squared error by the sum of the two error norms, then
apply the frame's reference normalization. This sums to the signed
distance change. Higher partials explain very little of it.

### The fundamental dips during sustain

| Frame centre | Earlier mechanics | Guard | After combined hammer calibration |
|---|---:|---:|---:|
| 43 ms | +0.39 dB | +0.22 dB | +0.72 dB |
| 427 ms | −5.05 dB | −11.95 dB | −13.04 dB |
| 811 ms | +1.08 dB | +3.05 dB | +3.08 dB |

These are [fundamental levels relative to recorded stereo power](../../internal/study/prediction/matched-study/c6-time.csv)
after attack normalization, in overlapping Hann windows of 4,096
samples. To separate cancellation from decay, propagate each of
the three simulated contact forces through its own response while
keeping the coupled system intact. Their summed waveform reproduces
the direct integration to within 10⁻⁸ relative error. Compare the
power of the sum with the sum of the individual powers.

At 427 ms the individual powers combined differ by only +0.29 dB
between guard and earlier mechanics. The interference term falls
from −5.11 dB to −12.07 dB. Attack normalization accounts for
another −0.25 dB. The signal recovers later as the contributions
move back into phase. A single level adjustment cannot follow
this pattern. The later combined calibration still shows strong
cancellation at the same time.

### Can we simply restore the old wire heights?

With guard damping, restoring both original heights brings soft
error back to 0.41866 but raises the largest screened velocity step
from 2.56 to 7.07 dB. Sweep a [33 by 33 grid](../../internal/study/prediction/matched-study/c6-map.csv)
between the two endpoints independently on each wire. Of the 1,089
points, 58 passed the 2.85 dB screen. All 58 passed the nine-gap
3 dB quiet check. Only 31 also matched or improved the guard's
training error. The lowest observed soft error among the 58 was
0.46248. Among the 31 it was 0.46478. These are descriptive minima.
No settings were selected using the soft recording. The results
cover this rectangle at fixed guard damping, leaving other wire
positions and contact mechanics open.


## Reproduction

The public archive contains numerical measurements, summaries and
checksums. Recording targets, fit coefficients and simulated audio
remain outside it. Run the public audit from the repository root.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction matched-report matched-study
go test ./calreport
go test -count=1 -run '^Test(CombinedProjection|CombinedLaunch|ShrinkChoice|C6Split)$' .
```

For a new private run prepare a fresh absolute FIELD_RUN directory
with the four [combined inputs](combined-calibration.md#reproduction),
`contacts.json` and the nine full-position field checkpoints
`combined-{hammer,combined,joint}-{32,80,127}--1.json` from that
experiment. Use the same architecture and Go and FFT versions as
the original fit for an exact replay. Run from the same directory
in the source tree as above.

```sh
set -e
export FIELD_RUN GOMAXPROCS=60 GOMEMLIMIT=60GiB
CGO_ENABLED=0 go test -c -o "${FIELD_RUN:?}/matched.test" .
for step in Contact Acoustics Replay Touch C6 C6Map C6Time Repeat; do
  "$FIELD_RUN/matched.test" -test.v -test.timeout=2h -test.run="^TestMatched${step}$"
done
go run ../../../cmd/studies prediction matched-report "$FIELD_RUN/archive" --export-from "$FIELD_RUN"
```

The [direct replay](../../internal/study/prediction/matched_replay_test.go)
checks the original projected results against the earlier archive
and recomputes the training scores from the full integration.
The [checker](../../internal/study/prediction/calreport/matched.go)
reconstructs the paired comparisons, 17 update fractions, velocity
steps, four-parameter contributions and frequency breakdown.
As in the earlier study, 32, 80 and 127 identify recording categories.
The normalized distances do not validate absolute dynamics.

In the numerical files, `matched` and `contact` refer to the ordinary
and projected fields after hammer fitting. `plain-refit` and `joint`
include the unrestricted final acoustic update. `limited-plain` and
`limited-projected` apply the transfer check. In `c6.csv`, the four
mask bits in ascending order switch the left gap, right gap, loss
coefficient and loss speed scale. The wire onset columns use zero-based
samples. In `c6-parts.csv`, views 0 and 1 are mono and stereo power,
and bin 0 covers frequencies outside the ten partial bands.
In `c6-map.csv`, 0 and 32 denote the original and guard wire
positions. Zero in the quiet column means the initial step test
failed and the extra gap sweep was skipped.

