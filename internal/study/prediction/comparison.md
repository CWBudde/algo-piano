# Independent decay and radiation experiments

Run `go run ./internal/study/prediction -compare "$work/raw.npy"` with the
[pinned Meta Upright input](README.md). Standard output contains
[144 predictions](comparison.csv). Standard error records the fitted settings
and [training probes](comparison.log.txt). No banks or audio files are written.

Each experiment compares against the [unregularized joint fit](joint.md).
The four folds withhold the same velocity across all six keys, giving 24
held-out strikes evaluated by both solvers. Neither experiment uses neighbor
priors, reserved keys or the other experiment's results. The same pilot has
informed previous decisions, so this is exploratory evidence.

## Multi-objective fit

[The decay objective](physical/decay5.go) repeats the joint search from its
sequential starting point. For both key and board updates the cost per strike
is spectral error plus 0.01 times the mean absolute slope error in dB/s for
H1–H4. Each partial contributes at most 12 dB/s before averaging to limit
the influence of weak or beating partials. This is a fixed exploratory weight.
The slope estimates use seven 200 ms windows centered at 300–900 ms after
radiation. The CSV retains uncapped signed deviations, and training_error
reports the spectral component alone for direct comparison.

## Soundboard investigation

The [radiation experiment](physical/radiation5.go) keeps the joint fit's
dry strikes fixed. First vary one parameter at a time in the original board,
including settings below the original lower bounds. Each point averages
36 training renders per fold, with no refitting of the remaining parameters.
These conditional probes do not establish the optimum after refitting.

In the original board, reducing T60 broadens each resonance while increasing
its numerator to preserve approximately the same peak gain. In the alternative,
the numerator stays independent of the damping rate. Each mode maps a bridge
force proxy to velocity using a prewarped bilinear discretization of

    2 αref w s / (s² + 2 α s + ω²)
    α = viscous + η ω / 2

Here w is a fitted mode weight, ω is angular frequency, and αref is the
original decay rate at T60 multiplier 0.25. The two loss terms approximate
viscous and structural damping near each resonance. Stronger damping can now
lower the resonance peak. The eight nominal frequencies, direct path and
high-pass remain fixed. One training-only coordinate pass searches viscous
loss, structural loss factor, low-pass cutoff and mode weights. Both the
damping law and the cutoff search range change, so the comparison alone
cannot isolate their separate effects. This is a radiation filter downstream
of bridge feedback. Its parameters may include microphone and room effects.

## Results

Lower is better. Spectral metrics and envelope error use the original
protocol. Decay is the median absolute error over 192 partial tracks.
The combined score applies the capped training formula to held-out data.

| Fit | Spectrum | Attack | Sustain | Envelope dB | Decay dB/s | Combined |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Joint | 0.40023 | 0.57256 | 0.38348 | 0.80734 | 4.55 | 0.45559 |
| Decay objective | 0.40446 | 0.57630 | 0.38789 | 0.80731 | 3.46 | 0.45502 |
| Alternative radiation | 0.39783 | 0.57166 | 0.38125 | 0.80868 | 4.55 | 0.45318 |

| Key | Joint | Decay objective | Alternative radiation |
| --- | ---: | ---: | ---: |
| A1 | 0.49808 | 0.49700 | 0.48845 |
| E♭2 | 0.36906 | 0.36655 | 0.35474 |
| E2 | 0.50982 | 0.50675 | 0.51037 |
| C4 | 0.28854 | 0.28957 | 0.29584 |
| B♭4 | 0.22104 | 0.24976 | 0.21276 |
| E6 | 0.51485 | 0.51711 | 0.52482 |

The decay objective reduced median slope error by 24%. The mean fell
from 7.81 to 7.47 dB/s. Median H1 error fell from 4.17 to 2.59 dB/s,
while H4 worsened from 7.78 to 8.54. Spectral error improved in 16 of 48
predictions, tied in two and worsened in 30. B♭4 accounts for most of the
regression. Excluding that key gives 0.43607 joint and 0.43540 with decay.

Alternative radiation reduced spectral error in 35 of 48 predictions.
The mean gain of 0.6% depends heavily on soft E♭2. Excluding velocity 32
on that one key gives 0.40049 joint and 0.40082 alternative. These exclusions
are sensitivity checks only. The table retains all strikes.

C4 at velocity 80 regressed in both experiments. Modal went from 0.20818 to
0.24582 with the decay objective and 0.22666 with alternative radiation.
DWG went from 0.21277 to 0.25026 and 0.23374 respectively. At this particular
strike the partial slopes barely changed.

## Why did the board search hit its limits?

Mean training error with one parameter varied on the original board:

| Low-pass Hz | Error | T60 multiplier | Error |
| ---: | ---: | ---: | ---: |
| 600 | 0.37722 | 0.125 | 0.37424 |
| 900 | 0.37679 | 0.1875 | 0.37601 |
| 1200 | 0.37855 | 0.25 | 0.37855 |
| 1800 | 0.38202 | 0.5 | 0.39307 |

A 900 Hz cutoff beat 1200 Hz in every training fold. Halving the T60
multiplier helped in the folds withholding 56 and 127 and slightly hurt
in the other two. The alternative selected 600 Hz twice and 900 Hz twice.
The old range constrained the cutoff search. Evidence for faster damping
depends on the training strikes. The data cannot distinguish actual board
losses from a filter compensating for excess brightness upstream.

Retain the joint fit as the reference. The decay objective warrants further
study for the physical model. Neither change establishes a general improvement
or a listening preference.
