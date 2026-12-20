# Steinway B · soft D7 and F7 over time

**20 December 2026 · Investigate the attack and fundamental decay first.**
On these two notes, frequencies below 1.2 kHz account for roughly
half the [reference](fixed-tuning.md) error. The largest change in the
[regularized search](regularization.md) came from the level of the
fundamental. Upper partials contributed less than 1% of the reference
error in the measured partial bands.

[Attack timing](../../internal/study/prediction/multistart/soft-treble/attack.csv) ·
[Recording measurements](../../internal/study/prediction/multistart/soft-treble/source.csv) ·
[Frame contributions](../../internal/study/prediction/multistart/soft-treble/scores.csv)

## Why the first few milliseconds matter

The benchmark matches RMS over the first 200 ms, then compares overlapping
Hann windows. The first window weights the first few milliseconds very
lightly. An intense initial pulse therefore influences the gain of the
entire prediction while contributing little directly to the spectral
score. The recorded crop also includes about 8 ms before the onset
threshold. To check timing independently of this lead-in, slide a
10 ms window anywhere in the first 200 ms and take its largest share
of the energy. The span column measures elapsed time from 5% to 95%
of cumulative energy.

| Soft note | Signal | Loudest 10 ms | Span | Energy below 1.2 kHz |
|---|---|---:|---:|---:|
| D7 | Recorded stereo power | 40.0% | 88 ms | 79.4% |
| D7 | Modal | 67.7% | 124 ms | 52.8% |
| D7 | DWG | 91.2% | 19 ms | 92.3% |
| F7 | Recorded stereo power | 37.4% | 73 ms | 82.8% |
| F7 | Modal | 47.1% | 127 ms | 26.8% |
| F7 | DWG | 83.3% | 42 ms | 82.6% |

For F7, DWG produces almost exactly the recorded **fraction** of
low-frequency energy over 200 ms. Its energy arrives much too abruptly.
In the first two Hann frames, low-band energy falls 12.3 dB short of
the stereo reference. Modal falls 19.5 dB short. For D7 the deficits
are 14.8 and 25.0 dB respectively. Simply raising the bass gain would
miss the timing problem.

The strongest recorded stereo-power bin in both attack frames is
422 Hz on D7 and 387 Hz on F7. The low band carries 78–93% of attack
energy in the individual microphone views. In stereo power the low band
is 39–40 dB above its level 2.5–3.5 seconds after the crop starts and
40–44 dB above the preceding 85 ms. This supports a strike-related
event. The recordings alone cannot distinguish action noise, body
radiation, sympathetic vibration or room response. The
[board](../../internal/study/prediction/physical/board3.go) already
includes a 387 Hz mode. Frequency coincidence alone cannot identify
the missing drive.

**Late sustain has a different interpretation.** For frames starting
at 512–896 ms, low-band stereo power is only 1.7 dB above the later
comparison window on D7 and 1.2 dB on F7. Each frame has equal weight,
so background can account for substantial distance as the note fades.
The fundamental remains 14.5 and 22.6 dB above its own later level.
The comparison window may still contain ringing.

## Where the score goes

Values are contributions to mean spectral distance, averaged over
both solvers and the mono and stereo-power views at fixed 248 steps.
Rows sum to the total up to rounding. H1 denotes the fundamental.
The two H1 columns distinguish its overall level from redistribution
across nearby frequency bins.

| Strike | Window | Below 1.2 kHz | H1 level | H1 distribution | Upper partials | Remaining bins | Total |
|---|---|---:|---:|---:|---:|---:|---:|
| D7 | Attack | 0.812 | 0.037 | 0.022 | 0.001 | 0.077 | 0.950 |
| D7 | Sustain | 0.552 | 0.185 | 0.042 | 0.004 | 0.249 | 1.032 |
| D7 | Whole | 0.570 | 0.178 | 0.043 | 0.004 | 0.208 | 1.002 |
| F7 | Attack | 0.786 | 0.251 | 0.009 | 0.003 | 0.078 | 1.128 |
| F7 | Sustain | 0.476 | 0.268 | 0.036 | 0.009 | 0.224 | 1.013 |
| F7 | Whole | 0.519 | 0.300 | 0.032 | 0.008 | 0.189 | 1.048 |

Even counting **every** bin above 1.5 times the fundamental as
possible overtone error gives only 9.6% of D7 and 7.8% of F7
whole-note distance. These shares describe this metric. Weak upper
partials can still matter to a listener.

## Do the solvers and microphones agree?

The benchmark scores favor DWG for both soft notes in both views.
For D7 the mono and stereo-power distances are 1.071 and 1.138 for
Modal versus 0.894 and 0.904 for DWG. For F7 they are 1.221 and
1.175 versus 0.915 and 0.882. DWG also scores lower when comparing
the same mono predictions with the left and right channels separately.
The solvers share the fitted mechanics.

To remove the effect of broadband gain, compare each signal's H1 band
with **its own** first two H1 frames. Values below are changes in dB
from that attack. The middle and late columns split the sustain window.

| Signal | D7 middle | D7 late | F7 middle | F7 late |
|---|---:|---:|---:|---:|
| Mono recording | −20.34 | −36.74 | −15.49 | −25.76 |
| Stereo power | −19.10 | −35.92 | −10.95 | −22.97 |
| Left microphone | −20.50 | −34.57 | −12.11 | −22.72 |
| Right microphone | −18.21 | −37.45 | −7.41 | −24.64 |
| Modal | −14.76 | −37.99 | −23.32 | −30.27 |
| DWG | −14.85 | −38.22 | −23.26 | −30.18 |

Both solvers retain too much D7 fundamental in the middle, then lose
it faster. For F7 they lose too much by the middle and remain low
relative to the attack. Microphone differences affect the magnitude,
especially on F7, but both channels agree on the direction. A single
change to treble damping would have to reconcile opposite errors.
D7 has [multiple closely spaced resonances](d7-modes.md), so a change
in band level can also reflect beating.

The distinction between absolute and relative errors matters here.
After broadband normalization the Modal F7 attack has a fundamental
15.7 dB above stereo power. It can therefore remain above the recording
during sustain even while dropping too rapidly relative to its own
attack. The two solvers agree within 0.23 dB on the relative changes
in the table, despite their very different attack energy distributions.

## Why did regularization lose ground?

| Strike | Procedure | Whole error | H1 level contribution | H1 distribution | Upper partials |
|---|---|---:|---:|---:|---:|
| D7 | Fixed 248 | 1.002 | 0.178 | 0.043 | 0.004 |
| D7 | Fixed 504 | 0.971 | 0.137 | 0.041 | 0.004 |
| D7 | Regularized 504 | 1.121 | 0.331 | 0.052 | 0.004 |
| F7 | Fixed 248 | 1.048 | 0.300 | 0.032 | 0.008 |
| F7 | Fixed 504 | 1.067 | 0.322 | 0.039 | 0.005 |
| F7 | Regularized 504 | 1.417 | 0.804 | 0.055 | 0.006 |

At equal 504-step budgets the H1 level contribution rose by 0.194
on D7 and 0.482 on F7. Other contributions partly offset the increase.
This attributes the score change to one part of the spectrum. It
does not identify the mechanical parameter responsible.

The existing fixed 248-step folds that **trained on** the soft
recordings still score 0.936 on D7 and 0.925–0.938 on F7. Their
low-band contributions remain above 0.56 on both notes. Sparse
velocity coverage alone cannot account for the persistent mismatch
in these fits.

## Method and verification

The [replay](../../internal/study/prediction/soft_treble_test.go)
uses Iowa pp at nominal velocity 32 on MIDI 98 and 101. It checks
the private input digest and both checkpoint chains. It renders
the existing fixed and regularized 248, 504 and 1,016 step fits,
plus the two training folds of the fixed 248 reference. No refit,
new model, listening test or reserved key was involved.

* Follow the [campaign](../../internal/study/prediction/campaign.md#experimental-design)
  preprocessing including the two 155 Hz high-pass stages on the recordings.
  The models have their own fitted output filters. This asymmetry can
  affect low-frequency comparisons. Below 155 Hz the first 200 ms
  contain 10.36% of DWG D7 energy and 2.29% of DWG F7 energy, against
  0.18% and 0.13% for recorded stereo power. The attack energy table
  uses the complete 200 ms with a rectangular window and a 16,384-point
  zero-padded transform.
* Scoring uses 22 overlapping 4,096-sample Hann frames at 48 kHz,
  below 12 kHz. Frame starts are 0–43 ms for attack, 85–171 ms
  for the transition, 213–469 ms for middle and 512–896 ms for late.
  Sustain combines middle and late. Whole includes all four windows.
  The left and right checks each use their own first 200 ms gain.
  Background comparisons retain the gain of the matching strike.
* Use the [fit-gap bands](../../internal/study/prediction/fit_gap_test.go)
  within 45 Hz of each predicted partial using median seed tuning and
  stretch across folds. For residual magnitude vector `d` and recording
  vector `r`, divide each band's squared residual norm by
  `norm(d) × max(1, norm(r))`. Exact matches contribute zero.
  The H1 level numerator is the squared difference of the two H1
  norms. The rest of the H1 error measures differences in spectral
  distribution. These terms share a denominator and describe the
  existing score. They cannot forecast the gain from fixing a band.
* Two replays produced identical numerical files. The
  [report](../../internal/study/prediction/multistart/soft_treble.py)
  verifies the mono and power means and mono attack and sustain of
  all 32 predictions against the archived scores within 10⁻¹⁰.

## Reproduce

From the repository root, verify the numerical results without audio.

```sh
study=internal/study/prediction
python3 -B "$study/multistart/soft_treble.py"
go test -count=1 -run '^TestSoftTreble' "./$study"
```

For a full replay use the original [source and seed paths](../../internal/study/prediction/campaign.md#reproduce-or-resume)
and the two private checkpoint directories. The command writes only
diagnostic CSVs to a fresh temporary directory.

```sh
out=$(mktemp -d "$HOME/.cache/steinway-soft.XXXXXXXX")
MULTI_BASE="$base" SOFT_FIXED="$fixed" SOFT_REGULARIZED="$regularized" SOFT_OUT="$out" \
  go test -count=1 -run '^TestSoftTrebleReplay$' "./$study"
python3 -B "$study/multistart/soft_treble.py" "$out"
```
