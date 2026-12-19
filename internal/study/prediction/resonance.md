# Steinway B – one shared resonant mode along the bridge

## Question

The [independent bridge fits](impedance.md) favored maximum strength
on F6 and weak coupling on G♭6. Can a passive resonance shared across
seven keys reproduce that contrast and predict the withheld velocities?

## Experiment

Repeat the bounded and smooth bridge fits. Keep the pitches, hammer,
wire participation, damping, board and smooth profile fixed. Mix the
smooth reflection with a [resonant reflection](physical/resonance.go)
driven by the same weighted sum of wire motion. Both solvers use the
same fitted parameters and zero hammer gaps.

* The mode shape at key k is sin(π(k − node)/spacing). Drive and return
  each project onto this shape. The local peak strength is four times
  its square. Key number approximates position along the bridge.
* The resonant branch uses a unit-peak bandpass B. Its reflection is
  a convex combination of the identity and the allpass 1 − 2B using
  the existing normalization and passivity cap. The final mix is also
  convex. At a node the resonant branch returns the identity.
* Test resonance centers at the eight equal-tempered semitones from
  D♭6 to A♭6, Q of 4, 12 or 24, node spacings of 3, 4, 6 or 8 semitones
  and all distinct integer node phases. Test 25%, 50%, 75% and 100%
  mixes plus the smooth control. This gives 2,017 profiles per fold.
  Cache repeated loads and skip the rest of a profile when its partial
  loss already reaches the incumbent. All loss terms are nonnegative.

As before, reserve D6 and withhold each dynamic across the keyboard.
Minimize the summed first-second mono and channel-power spectral errors
on the other two strikes per key with equal solver weights. Each fold
fits one common resonance. The study measures isolated strikes from
rest. It does not simulate simultaneous notes exchanging energy.

## Reproduction

Run from the root with FFmpeg and [Iowa recordings](steinway.md).
Append the optional central cache path after the input directory if needed.

```sh
work=$(mktemp -d)
go run ./internal/study/prediction -bridge-resonance -steinway "$IOWA_DIR" > "$work/frames.csv" 2> "$work/settings"
python3 internal/study/prediction/treble_summary.py "$work/frames.csv" "$work/settings" > "$work/resonance.csv"
```

[Held-out measurements](resonance.csv) · [Settings](resonance.log.txt).
The per-key strength field on resonant rows is the smooth branch setting
before mixing. The resonance line for each fold gives the shared parameters.

## Results

Held-out sustain errors averaged over both solvers and all dynamics.
Each pair gives mono / channel-power error. Lower is better.

| Key | Independent bounded | Smooth shared | Resonant shared |
|---|---:|---:|---:|
| D♭6 | 0.4104 / 0.4164 | 0.4030 / 0.4190 | 0.4176 / 0.4248 |
| E♭6 | 0.3926 / 0.3842 | 0.4468 / 0.4366 | 0.4420 / 0.4263 |
| E6 | 0.3143 / 0.2609 | 0.3056 / 0.2683 | 0.3157 / 0.2759 |
| F6 | 0.7255 / 0.5188 | 0.7899 / 0.5603 | 0.6959 / 0.5066 |
| G♭6 | 0.6572 / 0.4648 | 0.6865 / 0.4980 | 0.6856 / 0.4915 |
| G6 | 0.6790 / 0.6188 | 0.6384 / 0.6095 | 0.6339 / 0.6076 |
| A♭6 | 0.6294 / 0.6360 | 0.6287 / 0.6350 | 0.6274 / 0.6340 |
| Mean | 0.5440 / 0.4714 | 0.5570 / 0.4895 | 0.5454 / 0.4810 |

The resonance reduced mean errors by 2.1% and 1.8% versus the smooth
fit. It remained 0.3% and 2.0% above independent fitting. Both solvers
gave the same ranking. Attack error was 0.4247 versus 0.4232 independent.
All three fits detected each of the first and second dips in 38/42
predictions. Among matches the resonant mean timing errors were 46 and
148 ms versus 44 and 143 ms independent. All 147 previous measurement
rows matched at saved precision.

### Does the resonance explain the adjacent-key contrast?

| Withheld | Center | Q | Nodes (MIDI in panel range) | Mix |
|---|---:|---:|---|---:|
| pp | 1244.5 Hz | 4 | 87, 90 | 25% |
| mf | 1244.5 Hz | 4 | 87, 90 | 25% |
| ff | 1396.9 Hz | 24 | 85, 88, 91 | 50% |

All three folds increased the modeled F6 to G♭6 contrast. To compare
loads at each fitted fundamental, take the real part of each unit-peak
filter response, multiply by its local strength, then mix. This excludes
solver scaling. With pp withheld, the smooth values 1.25 / 0.78 became
1.32 / 0.59. With mf withheld, 1.47 / 1.17 became 1.49 / 0.88. G♭6
lies at a node in both cases. With ff withheld the two keys had equal
spatial weights, but the narrow resonance centered near F6 changed
0.46 / 0.28 to 1.68 / 0.28. In that fold F6 mono error fell from 1.1128
to 0.8374, accounting for most of its gain over the smooth fit.

A single shared mode can produce a sharp contrast, yet the inferred
mechanism changes across training subsets. G♭6 still favors independent
fitting. The resonant fit also has five extra search parameters beyond
the smooth profile. Keep the bounded independent reference. These
recordings alone do not establish a unique bridge mode.
