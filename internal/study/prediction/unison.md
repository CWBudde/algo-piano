# Steinway B – three independent tests of string interaction

## Calibration and prediction

Use the [treble diagnosis](treble.md) and its three held-out dynamics.
Each fold starts by fitting the same [combined control](steinway.md).
Copy the fitted mechanics separately for each test. Freeze the shared board,
string damping, nominal pitch, stiffness, felt and wire count. Test the
following [parameter groups](physical/unison.go) independently.

* **Tuning.** Start with independent lower and upper distances from the
  fitted pitch of 0.35, 0.85, 1.30, 1.65, 2.10 or 2.60 cents. Then adjust
  each wire, including the center one, in steps of ±0.4, ±0.2 and ±0.1
  cents, preserving order. The centroid can move, so the test captures
  fine pitch adjustment as well as asymmetry.
* **Excitation.** Search per-wire hammer clearances of 0, 30, 80 and 160 µm.
  At least one wire is flush. Subtract the gap from indentation before
  computing contact force. The shared hammer reacts to the sum of those
  forces. Relative excitation can therefore change with strike speed even
  though the fitted clearances stay fixed.
* **Coupling.** Project endpoint motion onto a common bridge coordinate
  with relative weights from 0.5 to 1.5 in 0.25 steps, fixing the second
  wire at 1. Apply the same weights to the reflected motion. Normalize
  their squared sum over all endpoint coordinates to the original dimension,
  preserving the passive bound. Search bridge strengths 0.25, 1, 2 and 4.
  This changes how individual strings exchange energy through the existing
  bridge. It retains the original unweighted output and radiation path.
  It does not model other notes ringing through the board.

Each search includes the original state and retains it on ties. Use the
mean first-second spectral distance, equally weighting the mono sum and
the RMS channel magnitudes, both training dynamics and both physical
solvers. No held audio or dip times select the parameters. Each calibration
uses one set of mechanics at every velocity. The separate folds test
prediction and do not define runtime layers. The three searches have
different dimensions and grid sizes.

E6 uses three wires in every calibration. C4 uses three only when ff is
held out and B♭4 uses two only when mf is held out. The remaining four
key/dynamic combinations are single-wire controls. The fitted wire counts
are effective model choices, not observations of the instrument.

## Reproduction

Run from the root with the [Iowa AIFF directory](steinway.md) and FFmpeg.
Supply the optional central cache path after the directory if needed.

```sh
go run ./internal/study/prediction -unison -steinway "$IOWA_DIR" > "$work/frames.csv" 2> "$work/settings"
python3 internal/study/prediction/treble_summary.py "$work/frames.csv" "$work/settings" > "$work/unison.csv"
```

[Measurements](unison.csv) · [Calibration settings](unison.log.txt)

In the log, offsets are cents relative to the original key pitch. The
all-zero participation vector means equal weights. Ignore unused wire
slots. Timing and depth use the [same fundamental-band windows](treble.md)
as before. Each time is quantized to a 42.7 ms hop. A blank indicates
no local minimum in the search interval.

## Results

E6 means over three held velocities and two solvers. Smaller is better.
Sustain covers frames starting at or after 200 ms in the first second.
The timing columns give mean absolute errors relative to mono minima.

| Test | Mono attack | Mono sustain | Stereo-power sustain | First dip error | Second dip error | First depth error |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Combined control | 0.2141 | 0.8354 | 0.4813 | 128 ms | 199 ms | 6.15 dB |
| Independent tuning | 0.2055 | 0.4302 | 0.2710 | 43 ms | 100 ms | 5.29 dB |
| Unequal hammer contact | 0.2156 | 0.6053 | 0.4558 | 57 ms | 178 ms | 5.09 dB |
| Weighted bridge coupling | 0.2090 | 0.5025 | 0.3927 | 43 ms | 114 ms | 4.76 dB |

Independent tuning reduced E6 sustain error by 48.5% in mono and 43.7%
against stereo power. It improved both scores at all three velocities
for both solvers. Modal mono sustain fell from 0.8388 to 0.4315, DWG
from 0.8321 to 0.4288. Pooled mono sustain error fell from 0.7786 to
0.3920, so the improvement survives reducing the influence of quiet frames.
The coupling fit best captured the first dip's depth.

| Held strike | Fitted offsets (cents) | Recorded dips (ms) | Control (ms) | Independent tuning (ms) | Mono sustain, before → after |
| --- | --- | --- | --- | --- | --- |
| pp | −1.05, 0, +1.30 | 256, 725 | 469, 939 | 341, 725 | 1.266 → 0.625 |
| mf | −0.85, +0.20, +1.65 | 299, 811 | 469, 939 | 299, 683 | 0.835 → 0.346 |
| ff | −1.45, −0.10, +1.65 | 256, 768 | 256, 512 | 299, 597 | 0.406 → 0.319 |

The second dip still arrives early on mf and ff. On ff the first dip
also moves a frame late. The fits vary across folds, so the precise
offsets are uncertain. The tuning search also adjusts overall pitch and
spacing, and uses a finer grid than the control. These results cannot
assign the entire improvement to asymmetric spacing.

On E6 the pp and mf coupling fits chose the largest tested strength (4)
and weights (0.5, 1, 1.5). The ff fit chose 0.25 and the reverse weights.
The pp and mf excitation fits used the maximum tested gap of 160 µm on
one and two wires respectively. The ff fit retained simultaneous contact.
Boundary choices and varying solutions caution against interpreting these
settings as recovered construction measurements.

### Other keys and checks

In the two-wire B♭4 mf fold, tuning improved mono sustain from 0.4493
to 0.4227 and stereo sustain from 0.8452 to 0.2571. Both offsets converged
to about +0.35 cents, effectively eliminating beating. In the three-wire
C4 ff fold, tuning slightly worsened mono sustain from 0.3791 to 0.3858
while improving stereo sustain from 0.3870 to 0.3631. All four single-wire
cases reproduced the control exactly. Across the three keys, tuning lowered
mean mono sustain from 0.5947 to 0.4574 and stereo sustain from 0.5423 to
0.4042. Much of the gain is specific to E6.

The 18 control predictions and 27 recorded traces matched the earlier
[treble summary](treble.csv). [Tests](physical/unison_test.go) cover
parameter isolation, control retention on ties, partial contact, impulse,
bridge normalization and stability. The results are exploratory given
one take per layer and three keys.

The next discriminating test is to fit symmetric spacing and overall
pitch with the same objective and resolution as independent tuning.
That would quantify how much extra predictive value comes from unequal
intervals before adding more degrees of freedom.
