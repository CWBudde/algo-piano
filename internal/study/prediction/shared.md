# Meta Upright shared soundboard experiment

The [192 scores](shared.csv) compare the [previous physical fit](followup.md)
with three successive changes. Training and scoring use the [pilot protocol](README.md).
The same dynamic is excluded across the entire six-key panel on each of four runs.
All 48 previous controls reproduce the prior overall, attack, sustain and envelope
scores at recorded precision. These are exploratory comparisons on the same
24 held-out strikes, each rendered twice. No reserved key entered training.

## Reproduce privately

Use the pinned raw.npy and a fresh directory. The CSV and fit log remain outside
the server root. The private site contains source audio and must stay local.

```sh
study=$(mktemp -d "$HOME/.cache/piano-joint.XXXXXXXX")
go run ./internal/study/prediction -shared "$study/listen" "$work/raw.npy" > "$study/run.csv" 2> "$study/run.log"
cp internal/study/prediction/listen.html "$study/listen/index.html"
python3 -m http.server 42796 --bind 127.0.0.1 --directory "$study/listen"
```

[Listening comparison](listen.html) uses two seconds of each strike. The first
200 ms RMS is matched, with common peak headroom within a comparison. Nine Web
Audio buffers share one start time. Gain changes switch between source and
the two solvers at each stage. The scores use the first second, before WAV
quantization. The clips demonstrate timbre rather than absolute dynamic range.

## What changed

1. [Bridge](physical/bridge3.go). A passive scattering update feeds common
   motion back into the wires on each key. The 1.2 kHz corner and solver
   normalizations are approximations. Select strength 0, 0.25, 1 or 2 jointly
   across both solvers and training velocities by mean spectral error. Eight
   of 24 fits chose 0.25. The others kept zero. An impulse test confirms
   cross-wire transfer and decay. This does not validate real bridge impedance
   or interaction between different keys.
2. [Soundboard](physical/board3.go). Replace the local response with a single
   causal filter for the six keys and both solvers in each fold. Fit eight
   resonance strengths, two rolloffs and a decay multiplier by two passes of
   bounded coordinate search. The training objective compares unit-normalized
   whole-second magnitude spectra below 12 kHz. Scoring uses short-time frames
   as before. Radiation remains downstream of the bridge load. The filter can
   absorb microphone response and preprocessing. Both the parameterization
   and objective changed, so the gain cannot be attributed to sharing alone.
3. [Hammer](physical/hammer3.go). Retain prior contact or try four substeps,
   then add a finite footprint, then felt relaxation at either width. The
   solver chooses one option per key on summed training attack and overall
   error. Width is a rectangular average for Modal and approximate force
   smoothing for DWG. String motion is held fixed within the substeps.
   Settings 0–4 were selected 15, 3, 4, 0 and 2 times. Zero means the previous
   contact law. The pilot already included instantaneous velocity-dependent loss.

[Training code](physical/panel.go) keeps earlier choices fixed. The board search
hit its lowest low-pass setting in all four folds. Mode gains are ordered by
frequency from 91 to 1589 Hz.

| Withheld | High-pass Hz | Low-pass Hz | T60 multiplier | Mode gains |
| ---: | ---: | ---: | ---: | --- |
| 32 | 160 | 1200 | 1 | 3, 0, 0.75, 0, 1.5, 1.5, 0, 1.5 |
| 56 | 240 | 1200 | 0.5 | 3, 0, 1.5, 0, 1.5, 1.5, 0, 1.5 |
| 80 | 160 | 1200 | 0.5 | 3, 0, 3, 0, 3, 3, 0.75, 1.5 |
| 127 | 240 | 1200 | 0.25 | 1.5, 0, 1.5, 0, 0.75, 0.75, 0, 0.75 |

## Results

Lower is better. Envelope error measures level modulation around a linear decay
in dB and includes more than beating.

| Stage | Overall | Attack | Sustain | Envelope dB | Modal | DWG |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Previous | 0.44713 | 0.57662 | 0.43959 | 0.80997 | 0.44620 | 0.44806 |
| Bridge | 0.44456 | 0.57741 | 0.43631 | 0.81050 | 0.44284 | 0.44628 |
| Shared board | 0.42895 | 0.57472 | 0.42135 | 0.81706 | 0.42693 | 0.43096 |
| Hammer | 0.42852 | 0.57465 | 0.42084 | 0.81677 | 0.42632 | 0.43073 |

Overall error improved on 33 of 48 predictions. E2 at velocity 127 had the
largest gain in Modal (0.67636 → 0.55831). C4 at 80 had the largest regression
in DWG (0.28420 → 0.35968). The shared board accounted for most of both changes.
Bridge feedback slightly worsened all 16 changed attacks. Additional hammer
processing improved 13 attacks, worsened five and left 30 unchanged. Mean
envelope error rose slightly. Keep the existing production instruments until
listening, independent validation and performance checks support a change.
