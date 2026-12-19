# Steinway B – does unequal string spacing help?

Repeat the [wire tuning study](unison.md) on the same recordings with
one additional constraint. For three wire offsets in cents, take their
mean **p** and half the outer distance **d**. Replace the three offsets
with **p − d, p, p + d** before evaluating the strike. This removes one
degree of freedom while preserving mean pitch in cents and outer span.
One and two wires need no adjustment.

Both searches start at the combined fit, use the same 36 coarse proposals
and refine each wire by ±0.4, ±0.2 and ±0.1 cents. Project each proposed
move in the constrained search, retaining the best ordered solution at
each step. For example, moving the middle wire by 0.1 cents shifts all
three by 0.0333 cents after projection. The searches can follow different
paths and the final solutions are local. Neither uses held-out dip times
or held-out spectra for fitting.

## Reproduction

Run from the repository root with FFmpeg and the [Iowa recordings](steinway.md).
Append the optional central cache path after the input directory if needed.

```sh
work=$(mktemp -d)
go run ./internal/study/prediction -symmetric -steinway "$IOWA_DIR" > "$work/frames.csv" 2> "$work/settings"
python3 internal/study/prediction/treble_summary.py "$work/frames.csv" "$work/settings" > "$work/symmetric.csv"
```

[Held-out measurements](symmetric.csv) · [Training scores and fitted offsets](symmetric.log.txt)

## Held-out predictions

E6 sustain spectral errors, averaged over both solvers. Each row withholds
one dynamic across the keyboard. Lower is better. Stereo compares the
model to the RMS magnitude of both channels. The model emits one signal.

| Held strike | Control mono | Equal mono | Free mono | Control stereo | Equal stereo | Free stereo |
|---|---:|---:|---:|---:|---:|---:|
| pp | 1.2660 | 0.7705 | 0.6250 | 0.4828 | 0.3514 | 0.2906 |
| mf | 0.8348 | 0.4563 | 0.3460 | 0.5982 | 0.3616 | 0.2888 |
| ff | 0.4055 | 0.3517 | 0.3195 | 0.3628 | 0.3338 | 0.2335 |
| Mean | 0.8354 | 0.5262 | 0.4302 | 0.4813 | 0.3490 | 0.2710 |

Fine equal spacing recovers 76% of the mono gain and 63% of the stereo
gain over the control. Independent tuning reduces the remaining errors
by 18% and 22% respectively, winning both metrics in all six solver/strike
pairs. The independently fitted upper interval exceeds the lower by
0.25, 0.40 and 0.40 cents respectively.

Equal spacing already captures much of the timing. First and second
dip mean absolute errors fall from 128/199 ms to 50/114 ms. Independent
tuning reaches 43/100 ms. These last differences are smaller than one
42.7 ms analysis hop. First dip depth errors average 6.15, 7.56 and
5.29 dB respectively. Pitch and span can settle at different values in
the two searches, so the scores measure the value of allowing unequal
spacing in this fitter. They cannot establish actual wire frequencies.

All 63 repeated measurement rows matched [the earlier run](unison.csv)
at saved precision. Both fits agreed on every one- and two-wire case.
For three-wire C4 ff, mono errors were 0.3857 equal and 0.3858 free,
both slightly worse than 0.3791 for the control. Stereo errors were
0.3631 for both versus 0.3870. Only E6 showed a clear advantage for
free spacing here. With one recorded take per dynamic, generalization
to other keys remains open.
