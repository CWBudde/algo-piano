# Measured grand piano soundboards and radiation

**Two observations constrain the physical model.** Strong board motion
can radiate weakly when parts of the board move in opposite directions.
The spatial pattern of the sound can also depend on which bridge pin
is driven. A readout based solely on local bridge speed misses both
effects. The tests below use independent published measurements, with
no access to piano-study recordings.

## How much can we specify for the Steinway B?

[Steinway's Model B specification](https://www.steinway.com/pianos/steinway/grand/model-b)
gives a Sitka spruce panel tapering from 9 mm centrally to 6 mm near
the perimeter. The [Model B calculation](https://arxiv.org/pdf/1210.3948#page=5)
uses a mean rib spacing of 12.2 cm and predicts a transition near 1.48 kHz.
The drawing in that paper's Fig. 2 depicts a Model D. I found
[photographs of laser tests on a B-211](https://saprenovation.com/en/badania-nad-wibracjami-plyty-rezonansowej/)
but no corresponding downloadable array of calibrated complex velocities
and positions. For the recorded B, the [stringing scale](steinway-scale.md)
constrains the bridge break. It leaves the precise two-dimensional
bridge path, modal signs and microphone transfer uncertain.

The two numerical checks below use other grands. Both test behavior
that a model should be able to express. Neither supplies parameters
specific to the recorded B.

## Does a mode with strong motion also radiate strongly?

Hideo Suzuki's [1984 CBS report, §§1.3–2.5](https://suzukihideo.cool.coocan.jp/suzuki_image/1984.6.18_Vibration%20%26%20Sound%20Radiation%20of%20Soundboard.pdf#page=9)
describes an unstrung six-foot grand with rim and bracing, without
the iron plate. A shaker drove the bridge at C♯4. [Figure 4](https://suzukihideo.cool.coocan.jp/suzuki_image/1984.6.18_Vibration%20%26%20Sound%20Radiation%20of%20Soundboard.pdf#page=28)
shows 150 measurement points over an irregular board within 139 × 124 cm.
The drive was approximately 62 cm from the left and 51 cm from the front.
Pressure and normal acceleration were measured relative to force.

| Resonance, Hz | Spatial structure in the report | Loss factor in Figs. 6–12 |
| ---: | --- | ---: |
| 49.7 | Single main lobe | 0.028* |
| ≈76.5 | One transverse nodal line | 0.022 |
| 85.3 | Similar division with rim motion | 0.022 |
| 116.1 | One longitudinal nodal line | 0.026 |
| 135.6 | Two transverse nodal lines | 0.020 |
| 161.1 | One line in each direction | 0.015 |
| 195.4 | Two transverse and one longitudinal line | 0.022 |

\* [Fig. 6](https://suzukihideo.cool.coocan.jp/suzuki_image/1984.6.18_Vibration%20%26%20Sound%20Radiation%20of%20Soundboard.pdf#page=30)
and the text disagree on the first loss factor. The text gives 0.064.
Leave this value unconstrained. On a [fully assembled 2.90 m grand,
Wogram's Figs. 13–16](https://www.speech.kth.se/music/5_lectures/wogram/modal.html)
show a first mode at 62 Hz strongest in the left front third, and
opposite-phase regions split by a transverse line at 90 Hz and a
longitudinal line at 105 Hz. The order and frequencies vary by instrument.

### Three different power and phase measures

* Suzuki's Eq. 3 divides power radiated from the upper face by mechanical
  input power. The reported average above 90 Hz within this 10–210 Hz
  sweep was roughly 15%. The lower side was not measured.
* Eq. 5 defines normalized radiation resistance
  `R = Re(W) / (ρ c ∫ |v|² dS)` with complex radiated power W, normal
  velocity v, air density ρ and sound speed c. Match peak or RMS
  conventions before comparing absolute values. Eq. 1 uses the factor
  one half for peak phasors. Eq. 5 leaves the denominator convention
  implicit. Here I use the plotted values directly.
* Eq. 6 gives `β = |∫ v dS| / ∫ |v| dS`. Regions moving together give
  β near one. Opposite phases can nearly cancel the signed sum.

I digitized [Figs. 22 and 23](https://suzukihideo.cool.coocan.jp/suzuki_image/1984.6.18_Vibration%20%26%20Sound%20Radiation%20of%20Soundboard.pdf#page=40).
These readings show approximate trends. The intensity measurements are
especially uncertain near the two minima and below 100 Hz.

| Hz | R | β |
| ---: | ---: | ---: |
| 107 | 0.24 | 0.58 |
| 116 | 0.01 | 0.14 |
| 128 | 0.14 | 0.47 |
| 136 | 0.06 | 0.23 |
| 147 | 0.17 | 0.59 |
| 168 | 0.58 | 0.79 |
| 192 | 0.40 | 0.62 |

Near the 116 and 136 Hz structural resonances, both measures dip.
Over 100–209 Hz at 1 Hz intervals the correlation between R and β²
is 0.81. To test whether frequency alone accounts for this, leave out
one contiguous band at a time and fit a slope and intercept on the
other bands. The table gives root mean square error in R over omitted bins.

| Withheld band width | Linear in frequency | Linear in β² |
| ---: | ---: | ---: |
| 10 Hz | 0.141 | 0.095 |
| 20 Hz | 0.150 | 0.106 |

The extraction follows the outer edge of the closely spaced calibrated
and uncalibrated curves with a line-width adjustment. Shifting the
β trace by ±1 Hz gave 0.097 error at 10 Hz width. The bins are correlated,
and both quantities use the same velocity field. This is a consistency
check within one sweep. It supports retaining signed motion through
radiation. It cannot identify a universal transfer curve.

## How far does one spatial pattern transfer along the bridge?

Plath's [D1 measurements, Table 4.2](https://ediss.sub.uni-hamburg.de/bitstream/ediss/6308/1/Dissertation.pdf#page=91)
locate the drive points on a concert grand. The [position table](bridge-evidence.md)
includes the 57 cm jump between MIDI 40 and 41. On the long bridge alone
I used positions 5–14, MIDI 41 to 94. Interpolating x and y linearly in
key number between the two endpoints misses the eight interior points
by a median **37.1 cm**, maximum 49.2 cm. Omitting each interior point
and interpolating between its two remaining neighbors reduces the median
to **2.2 cm**, maximum 5.4 cm. The result favors a curved trajectory with
several measured anchors.

[Figures 6.5 and 6.6](https://ediss.sub.uni-hamburg.de/bitstream/ediss/6308/1/Dissertation.pdf#page=119)
give ten spatial maps each. The 114 Hz board was glued into its rim
(stage 5). The 2 kHz board had an untreated bridge and was supported
outside the rim (stage 3). The microphone pitch was 4 cm. Average
height was about 11 and 7 cm respectively
([Fig. 4.5](https://ediss.sub.uni-hamburg.de/bitstream/ediss/6308/1/Dissertation.pdf#page=95)).
Although the captions describe operating deflection shapes, the
[measurement discussion](https://ediss.sub.uni-hamburg.de/bitstream/ediss/6308/1/Dissertation.pdf#page=150)
reports that back-propagation to the board failed. Treat these as
near-field pressure patterns. Neither signs nor absolute amplitudes
can be recovered from the colors.

I aligned the panels using the ten drive markers and sampled a common
interior grid of 1,059 points at 4 cm intervals. I excluded marker locations,
ranked color intensity within each map, and predicted each omitted map
using other drive positions. The table gives median Spearman correlations.

| Comparison | 114 Hz, in rim | 2 kHz, before rim |
| --- | ---: | ---: |
| All 45 pairs | 0.919 | 0.212 |
| Omitted map vs median ranks of other nine | 0.964 | 0.429 |
| Omitted map vs mean ranks of other nine | 0.967 | 0.444 |
| Omitted map vs mean ranks of nearest two drives | 0.984 | 0.558 |

At 2 kHz the local estimate beat both pooled estimates on **all ten**
omissions. At 114 Hz it beat the median six times and the mean seven times.
At 2 kHz a median 36% of the strongest tenth of grid points fell within
30 cm of the drive, against 16% of the grid overall. At 114 Hz the
corresponding fraction was only 1%. The nearest two drives here are
also the two nearest in key number, so this comparison alone cannot
establish an advantage for physical over key distance. Moving the grid
2 cm in each direction or using red minus blue alone to order the colors
kept all ten 2 kHz wins. The two plots differ in construction stage and
microphone height as well as frequency. They cannot establish a precise
frequency at which localization begins.

**Implication for the model.** Test the signed sum of board motion and its
spatial variation separately from local bridge mobility. A common low mode
may have almost the same spatial pattern yet a different amplitude at
different drive points. At higher frequencies several simultaneous modes
can produce a different pattern at each drive. The pressure measurements
provide an independent test of that behavior without copying a recorded
response into the instrument.

## Reproduce

The [analysis script](../../internal/study/prediction/measured_board.py)
uses Python 3.10+ and Poppler's pdftoppm and pdfimages (tested with
Poppler 26.01.0). It checks both report hashes and image dimensions.
The source PDFs stay outside the project. No note recordings are required.

```sh
work=$(mktemp -d)
curl -fsSL 'https://suzukihideo.cool.coocan.jp/suzuki_image/1984.6.18_Vibration%20%26%20Sound%20Radiation%20of%20Soundboard.pdf' -o "$work/suzuki.pdf"
curl -fsSL 'https://ediss.sub.uni-hamburg.de/bitstream/ediss/6308/1/Dissertation.pdf' -o "$work/plath.pdf"
python3 internal/study/prediction/measured_board.py "$work/suzuki.pdf" "$work/plath.pdf"
```
