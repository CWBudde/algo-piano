# Steinway B – bridge range, joint refinement and six-key validation

## Protocol

Repeat the [zero-clearance study](tuned-bridge.md) on the original panel.
Hold each dynamic out across the keyboard. Use the same first-second
spectral objective, equally weighting the two remaining strikes, mono
and channel-power views, and both solvers. Apply a single mechanical fit
to all velocities within each fold. Dip timing is a diagnostic only.

* **Tuning** adjusts each string pitch independently.
* **Reference** refits the reciprocal bridge with strength 0.25, 1, 2
  or 4 and outer wire weights from 0.5 to 1.5 in 0.25 steps, relative
  to a middle weight of 1. The initial setting can also win.
* **Extended** adds strengths 6, 8 and 12 and weights 1.75 and 2, including
  all new combinations with the original grid. The pitches stay frozen.
* **Joint** starts from the extended winner. Alternate ordered string
  pitch changes (0.20, 0.10, 0.05 cents), bridge strength changes (25%
  of current strength with a minimum step of 0.5, scaled by 1, ½, ¼)
  and relative weight changes (0.25, 0.125, 0.0625). Try both directions
  per coordinate. Strength stays within 0–12 and weights within 0.5–2.

Each stage retains the incumbent on ties. The [bridge](physical/bridge3.go)
normalizes the weights and caps the feedback for passivity. The fitted
strength is an effective model parameter. Hammer gaps stay zero.

For validation use a separate six-key panel at four-semitone intervals
from C5 through C7, omitting the previously studied E6. Recalibrate the
shared board on these keys and require three modeled wires per key at
the unison selection before bounded refinement. This assumption tests
the three-wire model across the register. It does not establish how many
wires the recordings can independently identify. Compare stages within
each panel. Each dynamic has one recorded take per key.

## Reproduction

Run from the root with FFmpeg and [Iowa recordings](steinway.md).
Append the optional central cache path after the input directory if needed.

```sh
work=$(mktemp -d)
for study in bridge-range bridge-validation; do
  go run ./internal/study/prediction "-$study" -steinway "$IOWA_DIR" > "$work/$study.frames" 2> "$work/$study.log"
  python3 internal/study/prediction/treble_summary.py "$work/$study.frames" "$work/$study.log" > "$work/$study.csv"
done
```

[Original panel](bridge-range.csv) · [Settings](bridge-range.log.txt) ·
[Validation panel](bridge-validation.csv) · [Settings](bridge-validation.log.txt)

## Original panel

All 81 repeated rows match the [previous measurements](tuned-bridge.csv)
at saved precision. E6 held-out sustain errors below average the modal and
waveguide predictions. Each cell gives mono / channel-power error.

| Withheld | Reference | Extended | Joint |
|---|---:|---:|---:|
| pp | 0.3154 / 0.2587 | 0.3960 / 0.3833 | 0.3783 / 0.3744 |
| mf | 0.3192 / 0.2170 | 0.3199 / 0.2346 | 0.2537 / 0.2036 |
| ff | 0.2903 / 0.2354 | 0.2903 / 0.2354 | 0.2634 / 0.2122 |
| Mean | 0.3083 / 0.2370 | 0.3354 / 0.2844 | 0.2985 / 0.2634 |

The old ceiling constrained training. Extended strengths were 8, 6 and
0.25 respectively. Joint fitting settled at 7.5, 5.25 and 0.625. When
pp was withheld, training error dropped from 0.2811 to 0.1832, yet
held-out channel-power error rose 45%. Both solvers showed the same
direction of change in mean sustain errors. Joint fitting also raised
mean mono attack error from 0.2056 to 0.2174.

**Beating.** Mean first dip timing error fell from 43 to 28 ms, less
than one 42.7 ms hop of improvement. The second dip was detected in
all six reference predictions and only two of six for either wider
fit. In the soft and medium recordings the second fundamental minima
occur at 725 and 811 ms. Both wider fits give a single minimum at
256 ms and no further minimum even across the full two-second trace.
For ff the second dip moved from 555 to 597 ms versus 768 ms recorded.
Reporting timing only where a dip survived would hide this regression.

C4 was unchanged. B♭4 mean sustain errors moved from 0.5298 / 0.5379
to 0.5367 / 0.5397 with joint fitting.

## Six additional keys

Mean held-out sustain error across three dynamics and both solvers.
Each pair gives mono / channel-power error.

| Key | Reference | Extended | Joint |
|---|---:|---:|---:|
| C5 | 0.4522 / 0.3652 | 0.4522 / 0.3652 | 0.3918 / 0.3185 |
| E5 | 0.2218 / 0.2162 | 0.2168 / 0.2140 | 0.2145 / 0.2091 |
| A♭5 | 0.5337 / 0.4729 | 0.5322 / 0.4718 | 0.4313 / 0.3657 |
| C6 | 0.3981 / 0.3423 | 0.3966 / 0.3417 | 0.4054 / 0.3339 |
| A♭6 | 0.6489 / 0.6575 | 0.6489 / 0.6575 | 0.6303 / 0.6370 |
| C7 | 0.6070 / 0.6302 | 0.5950 / 0.6082 | 0.5969 / 0.6060 |
| Mean | 0.4770 / 0.4474 | 0.4736 / 0.4431 | 0.4450 / 0.4117 |

Joint fitting lowered the reference mean by 6.7% in mono and 8.0% against
channel power. Both solvers and all three dynamic averages improved on
both metrics. Most of the gain came from C5 and A♭5. Attack error changed
from 0.3547 to 0.3550. No joint fit hit the strength ceiling of 12.
The soft C6 pre-roll had only 3840 samples available for the noise check.
Its two noise-floor diagnostics are blank. All spectral scores are included.

The 18 recorded strikes have 18 first and 13 second fundamental minima
in the diagnostic window. Counting each source once per solver, the
reference reproduced a detectable first dip in 30/36 cases and a second
in 22/26 eligible cases. Joint fitting reached 28/36 and 20/26. Neither
wider fit produced a first dip on C7. Local minima alone cannot distinguish
beating from other fluctuations.

**Decision.** Keep the bounded reference for beating comparisons. Joint
refinement improves average spectral accuracy on the validation panel,
but missing dips and the soft E6 regression argue against adopting the
wider search unconditionally. The next comparison would apply the same
joint refinement within the original limits to isolate the effect of
alternating pitch and coupling from that of increasing the range.
