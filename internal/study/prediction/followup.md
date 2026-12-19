# Meta Upright physical follow-up

The [192 scores](stages.csv) cover the [same pilot](README.md), four cumulative
stages and both solvers. Each fit sees three strikes of one key. The four target
velocities are rotated as before. Both solvers share the chosen parameters. They
are paired observations on 24 strikes, not 48 independent recordings. These
are exploratory results on the original panel. The reserved keys remain untouched.

From the repository root with the pinned raw.npy prepared as in the pilot, run

```sh
go run ./internal/study/prediction -stages "$work/raw.npy" > "$work/stages.csv"
go test ./internal/study/prediction/...
```

## Method

The [nested search](physical/stages.go) starts from the original six-parameter
fit. Each step retains the previous stage as a candidate and keeps earlier
choices fixed. There are no random starts, per-velocity adjustments or additional
residual envelopes. Minimize summed training spectral error across three velocities
and both solvers. For contact, add the attack error with equal weight. The order
matters. Each difference measures the extra benefit given preceding choices.

1. **Unison.** Compare one wire against pairs and trios with outer strings at
   ±0.35, ±0.85, ±1.65 or ±3 cents. A third wire stays at center pitch. Split
   the original effective mass and contact stiffness equally. At zero detuning
   this reproduces the single-string control. Each wire has its own motion and
   contact with one shared hammer. No energy is exchanged via the bridge yet.
   The selected counts describe a fit, not the actual stringing of this piano.
2. **Radiation.** Use the [dry signal or eight causal filters](physical/body.go)
   with fixed board resonances and different high-pass, low-pass and resonance
   strengths. The CSV stores the zero-based index in bodies(). Each key and
   fold chooses one response. This is a one-way approximation. It can absorb
   microphone coloration and the dataset's high-pass preprocessing. It does
   not identify a common physical board or validate sympathetic transfer.
3. **Contact.** Test [five felt laws](physical/felt.go). Index 0 is the elastic
   exponent 2.5 control. Indices 1–4 use (exponent, loss) of (2.5, 0.25),
   (2.5, 0.5), (2, 0.25), (3, 0.25). Match elastic force at 0.5 mm.
   The bounded velocity term increases resistance on compression and reduces
   restitution on unloading. Contact ends at zero compression.

## Results

Mean relative magnitude errors across both solvers. Lower is better. The last
column is RMS error in the shape of the volume envelope after removing a linear
decay in dB from each signal, measured from 200 ms to 1 s in 50 ms windows
with 25 ms hop. This diagnostic can include beating, noise and multiple decay
rates. Slow beats need longer recordings.

| Stage | Overall | Attack | Sustain | Soft | Interior | Hard | Envelope (dB) |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Single string | 0.49287 | 0.62275 | 0.48508 | 0.49672 | 0.48810 | 0.49858 | 0.814 |
| Add unison | 0.48987 | 0.62314 | 0.48116 | 0.48833 | 0.48615 | 0.49884 | 0.819 |
| Add radiation | 0.46168 | 0.59556 | 0.45377 | 0.45965 | 0.45781 | 0.47146 | 0.810 |
| Add felt loss and curvature | 0.44713 | 0.57662 | 0.43959 | 0.45490 | 0.44098 | 0.45167 | 0.810 |

| MIDI | Single | Unison | Radiation | Contact |
| ---: | ---: | ---: | ---: | ---: |
| 33 | 0.71352 | 0.70980 | 0.59349 | 0.56519 |
| 39 | 0.46557 | 0.46109 | 0.42998 | 0.39369 |
| 40 | 0.68070 | 0.67085 | 0.66751 | 0.66729 |
| 60 | 0.28610 | 0.28610 | 0.28573 | 0.27933 |
| 70 | 0.26575 | 0.26575 | 0.25032 | 0.23211 |
| 88 | 0.54560 | 0.54560 | 0.54306 | 0.54517 |

- All 48 controls match the prior CSV for overall, attack and sustain at eight
  decimals. The combined changes reduced overall error in 43 of 48 predictions.
  The largest regression was +0.00811 for Modal C4 at velocity 32.
- Twelve folds retained one wire, eleven used pairs and one used a trio.
  Of 24 changed predictions, 18 improved spectrally but 23 got worse on the
  envelope diagnostic. This does not establish a beating improvement.
- Radiation improved 43 of 48 predictions versus unison. Much of the gain came
  from MIDI 33. Contact improved 38 attacks, worsened six and tied four.
- Final overall errors were 0.44620 Modal and 0.44806 DWG. Their small difference
  offers little basis for picking one. The fitted Modal reference remains far
  ahead at 0.1195. These level-matched tests do not establish native loudness,
  perceptual preference, real-time cost or suitability for release.
