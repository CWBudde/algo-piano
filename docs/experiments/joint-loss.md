# Steinway B · can we separate string damping from bridge loss?

[Experiment index](README.md) · [Earlier bridge comparisons](steinway.md)

## Why reopen string damping?

A recorded partial can fade because the string dissipates energy or
because the bridge transfers it to the board. The earlier order of
operations fit string decay before optimizing the bridge. If the string
fit already accounts for most observed loss, a later search may assign
too little to the bridge. A second problem is identifiability. Two
different combinations of losses can predict similar recordings.

## Design

Repeat the [seven-key resonance study](../../internal/study/prediction/resonance.md).
Use MIDI 85 and 87–92. Withhold each of 32, 80 and 127 across the entire
keyboard in turn. For each key, both mechanical solvers and both remaining
strikes share the same parameters. Fit against first-second mono and
channel-power spectra. The level match uses the first 200 ms. Each strike
begins from rest. Keep the hammer, pitches, wire participation, radiation
and zero clearances fixed after the reference fit.

| Stage in the CSV | What is fitted |
|---|---|
| `bounded` | Independent per-key bridge strength and string pitches within the original limits. |
| `impedance` | Three strength anchors and one pole across the seven keys. |
| `resonant` | One additional spatial mode with a common center frequency, Q and mix. |
| `fixed_loss` | Reopen string damping on each key with the resonant bridge held fixed. |
| `joint_loss` | Separately restart from the resonant fit and alternate the same string updates with shared bridge updates. |

The [two searches](../../internal/study/prediction/physical/joint_loss.go)
use four string passes at scales 1, ½, ¼ and ⅛. Try paired offsets to
base amplitude loss and the coefficient of squared frequency in kHz.
The increments are the scale and one quarter of it respectively. Bound
the rates to 0.15–12 per second and the slope to 0–1.5. Where a shaped
loss filter exists, adjust its weight by half the scale within ±4,
keeping the delay fixed. The same effective loss law applies to all wires
of a key. These parameters need not equal intrinsic material properties.

Only the joint search adjusts the bridge after each of the first three
string passes. Vary the gain anchors by the scale within 0–4. Vary the
pole setting and Q by half an octave times the scale within 600–2400 Hz
and 4–24. Move the resonance center by half a semitone times the scale
and mix by a quarter of the scale within 0–1. Keep the original spatial
nodes and spacing. Try both directions, accepting strictly lower training
loss. The bridge update sums all keys. This is a local search with extra
bridge evaluations. Both arms have the same string search budget.

## Reproduction

Run from the root with Go, Python 3, FFmpeg and the [Iowa AIFF inputs](../../internal/study/prediction/steinway.md#reproduction).
Append the central cache directory after the AIFF directory if applicable.

```sh
work=$(mktemp -d)
go run ./internal/study/prediction -joint-loss -steinway "$IOWA_DIR" > "$work/frames.csv" 2> "$work/settings"
python3 internal/study/prediction/treble_summary.py "$work/frames.csv" "$work/settings" > "$work/joint-loss.csv"
```

[Held-out scores](../../internal/study/prediction/joint-loss.csv) ·
[Fitted parameters](../../internal/study/prediction/joint-loss.log.txt) ·
[Tests](../../internal/study/prediction/physical/joint_loss_test.go)

## Results

Each method has 42 held predictions across 21 source recordings and two
solvers. The training column averages the joint mono and channel-power
objective over the first second. The other columns are held-out errors.
Compare down each column. Lower is better.

| Fit | Training | Mono attack | Mono sustain | Channel-power sustain |
|---|---:|---:|---:|---:|
| Independent bounded | 0.4243 | 0.4232 | 0.5440 | 0.4714 |
| Shared resonance | 0.4331 | 0.4247 | 0.5454 | 0.4810 |
| Refit damping, fixed bridge | 0.4147 | 0.4242 | 0.5560 | 0.4893 |
| Joint damping and bridge | 0.4113 | 0.4230 | 0.5561 | 0.4936 |

Joint updates lowered the training objective by 5.0% versus the original
resonant fit. Damping alone supplied most of that gain. Withheld sustain
errors **rose 1.9% in mono and 2.6% against channel power**. Both solvers
showed the regression. Relative to the damping-only control, adjusting
the bridge made almost no difference in mono and increased channel-power
error by 0.9%. On the full first-second scoring window the joint fit
also regressed from 0.5500 to 0.5572 mono and 0.4835 to 0.4924 against
channel power.

| Withheld | Resonant mono / power | Fixed mono / power | Joint mono / power |
|---|---:|---:|---:|
| pp | 0.6384 / 0.5895 | 0.6720 / 0.6203 | 0.6707 / 0.6214 |
| mf | 0.4616 / 0.4122 | 0.4376 / 0.4019 | 0.4398 / 0.4039 |
| ff | 0.5363 / 0.4412 | 0.5584 / 0.4457 | 0.5576 / 0.4555 |

Interpolation improved, but prediction beyond the training dynamics
worsened. Both first and second dips were detected in 38/42 predictions
per method. Mean second dip timing error among matches went from 148
to 154 ms, a small change relative to the 42.7 ms analysis hop.

## Where the losses moved

| Key | Resonant mono / power | Fixed mono / power | Joint mono / power |
|---|---:|---:|---:|
| D♭6 | 0.4176 / 0.4248 | 0.4023 / 0.4327 | 0.4007 / 0.4577 |
| E♭6 | 0.4420 / 0.4263 | 0.4192 / 0.4015 | 0.4237 / 0.4076 |
| E6 | 0.3157 / 0.2759 | 0.3387 / 0.2832 | 0.3293 / 0.2856 |
| F6 | 0.6959 / 0.5066 | 0.6736 / 0.5063 | 0.6731 / 0.4996 |
| G♭6 | 0.6856 / 0.4915 | 0.6523 / 0.4693 | 0.6558 / 0.4706 |
| G6 | 0.6339 / 0.6076 | 0.7602 / 0.6791 | 0.7541 / 0.6706 |
| A♭6 | 0.6274 / 0.6340 | 0.6457 / 0.6531 | 0.6558 / 0.6636 |

**F6 and G♭6** improved versus the original resonant fit. At G♭6 the
fixed control did slightly better than joint fitting. When mf was
withheld the G♭6 base loss fell from 3.61 to 2.11 per second in the
fixed fit and to 2.61 jointly. The slope rose from zero to 0.375 and
0.125 respectively. This illustrates redistribution within string loss
as well as between the string and bridge.

**G6** dominates the aggregate regression. With pp withheld, both
searches lowered base loss from 1.139 to 0.275 per second. Mono sustain
error increased from 0.885 to 1.110 in the joint fit. As a sensitivity
check only, excluding G6 moves mean mono error from 0.5307 to 0.5231
and channel-power error from 0.4598 to 0.4641. Keep all seven keys
in the primary comparison.

## Does the fit identify one physical response?

| Withheld | Original resonance | Joint resonance | Joint bridge anchor gains |
|---|---|---|---|
| pp | 1245 Hz, Q 4, 25% | 1272 Hz, Q 5.66, 25% | 3.25, 4, 0.25 |
| mf | 1245 Hz, Q 4, 25% | Disabled | 1.75, 4, 2 |
| ff | 1397 Hz, Q 24, 50% | 1397 Hz, Q 24, 56.25% | 2.75, 4, 0.75 |

The joint fit changed 11 of 21 base losses and 13 slopes relative to
the fixed control, while their mean held mono results were nearly equal.
One fold switched the resonance off. These parameter changes are
consistent with compensation between loss mechanisms. They cannot tell
us what fraction of energy the real bridge dissipates. The spatial
pattern was fixed within each fold and there was one take per dynamic.

**Decision.** Retain independent bounded fitting as the reference.
The [G6 follow-up](soft-g6.md) examines the largest regression. The earlier
189 rows reproduced at saved precision. The new comparison adds 84
predictions. No playback bank changed.
