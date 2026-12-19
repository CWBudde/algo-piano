# Steinway B – bounded joint fitting and beating

## Comparison

Repeat the [bridge study](bridge-range.md) on its original and validation
panels with zero hammer clearances. Refit the reference (`tuned_bridge`),
then give two independent searches a copy of that state. Both alternate
pitch, strength and relative wire weights using the previous joint step
sizes with strength limited to 0–4 and weights to 0.5–1.5.

* **Bounded** uses the original first-second spectral loss, averaged over
  mono and channel power, both training dynamics and both solvers.
* **Beats** adds [a penalty](beats.go) for the first two strict minima
  in the mono fundamental band within ±45 Hz of fitted pitch. Match dips
  in order using the [diagnostic windows](treble.md). Depth is relative
  to the first frame. Use 1.5 seconds of prediction to evaluate minima
  through frame 31. The spectral term still uses the first second.

For each dip, charge 0.05 times the absolute time difference divided by
five hops (213 ms), plus 0.05 times the absolute depth difference divided
by 12 dB. Cap each contribution at 0.05. A missing or extra dip costs
0.10. Two absences cost zero. These scales are experimental choices.
The logged training losses for Beats include the penalty. Compare held
spectral errors and dip measurements separately across searches.

The folds withhold an entire dynamic across the keyboard. Every search
uses a single set of physical parameters at both training velocities.
The [six additional keys](beats-validation.csv) use three modeled wires
each. This reuses the earlier evaluation recordings and is exploratory.

## Reproduction

Run from the root with FFmpeg and [Iowa recordings](steinway.md).
Append the optional central cache path after the input directory if needed.

```sh
work=$(mktemp -d)
for study in beats beats-validation; do
  go run ./internal/study/prediction "-$study" -steinway "$IOWA_DIR" > "$work/$study.frames" 2> "$work/$study.log"
  python3 internal/study/prediction/treble_summary.py "$work/$study.frames" "$work/$study.log" > "$work/$study.csv"
done
```

[Original panel](beats.csv) · [Settings](beats.log.txt) ·
[Validation panel](beats-validation.csv) · [Settings](beats-validation.log.txt)

## E6

Mean absolute timing and depth errors for the first two fundamental dips
across the six predictions. All six reproduced both dips with either
search. The earlier wide joint fit reproduced the second dip only twice.

| Search | First timing | Second timing | First depth | Second depth |
|---|---:|---:|---:|---:|
| Reference | 43 ms | 156 ms | 4.76 dB | 2.06 dB |
| Bounded | 14 ms | 100 ms | 3.90 dB | 1.27 dB |
| Beats | 28 ms | 100 ms | 2.67 dB | 1.24 dB |

Held-out sustain errors averaged over both solvers. Each pair is mono /
channel power. Lower is better.

| Withheld | Reference | Bounded | Beats |
|---|---:|---:|---:|
| pp | 0.3154 / 0.2587 | 0.3778 / 0.2946 | 0.4372 / 0.3179 |
| mf | 0.3192 / 0.2170 | 0.2259 / 0.1754 | 0.2140 / 0.1859 |
| ff | 0.2903 / 0.2354 | 0.2692 / 0.2168 | 0.2242 / 0.2200 |
| Mean | 0.3083 / 0.2370 | 0.2910 / 0.2289 | 0.2918 / 0.2413 |

Both solvers improved mean mono error under both searches. The penalty
helped dip depth most, but the cost at pp was substantial. Bounded
refinement aligned the soft second dip at 725 ms and still underestimated
the loud dip time by 171 ms. The analysis hop is 42.7 ms. C4 remained
unchanged and the two searches gave identical B♭4 results, slightly
worse than reference (0.5367 / 0.5397 versus 0.5298 / 0.5379).

## Six additional three-wire keys

Held-out sustain errors over all dynamics and both solvers.

| Key | Reference | Bounded | Beats |
|---|---:|---:|---:|
| C5 | 0.4522 / 0.3652 | 0.3918 / 0.3185 | 0.3743 / 0.3154 |
| E5 | 0.2218 / 0.2162 | 0.2202 / 0.2140 | 0.2192 / 0.2124 |
| A♭5 | 0.5337 / 0.4729 | 0.4313 / 0.3657 | 0.4675 / 0.4011 |
| C6 | 0.3981 / 0.3423 | 0.4078 / 0.3358 | 0.4161 / 0.3396 |
| A♭6 | 0.6489 / 0.6575 | 0.6303 / 0.6370 | 0.6336 / 0.6406 |
| C7 | 0.6070 / 0.6302 | 0.6018 / 0.6215 | 0.6033 / 0.6228 |
| Mean | 0.4770 / 0.4474 | 0.4472 / 0.4154 | 0.4523 / 0.4220 |

Bounded reduced reference errors by 6.2% and 7.1%. Both solvers and all
three dynamic averages improved on both metrics. Most of the gain came
from C5 and A♭5. The previous wide fit reached 0.4450 / 0.4117 but lost
more dips. Mean attack errors here were 0.3547, 0.3545 and 0.3547.

| Search | First dips present | Second dips present | Extra second dips | Mean held dip penalty |
|---|---:|---:|---:|---:|
| Reference | 30/36 | 22/26 | 4 | 0.0960 |
| Bounded | 30/36 | 22/26 | 2 | 0.0914 |
| Beats | 32/36 | 22/26 | 2 | 0.0894 |

Count each source once per solver. The extra first dips detected by Beats
on C7 were poorly aligned. Among detected first dips, mean timing error
increased from 87 ms for Bounded to 127 ms for Beats. A local minimum
can have causes other than beating. The capped penalty treats sufficiently
large timing and depth errors as equivalent to missing the dip.

All 243 shared recording and control rows matched the previous two panels
at saved precision. Noise diagnostics remain unavailable for soft C6 due
to short pre-roll. The spectral and dip measurements include that strike.

**Decision.** Prefer bounded joint refinement for the next physical study.
It preserves E6 beating while retaining most of the wider search's spectral
gain across the six additional keys. Keep the explicit dip penalty as a
diagnostic given the small average benefit and larger soft E6 error.
