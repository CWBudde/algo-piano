# Hammer speed near the quiet limit

**There is evidence for a finite speed needed to escape and reach the string.
There is no measured universal minimum impact speed here.** A grand hammer
can arrive slowly after losing much of its speed in flight. A sensor can also
report a key depression that never produces contact. Distinguish the controller
value, key speed, peak hammer speed, release speed and impact speed when
testing the [very soft range](bridge-touch.md).

## What a recorded MIDI velocity predicts

Goebl and Bresin measured a Yamaha Disklavier Mark II grand with an
accelerometer on the hammer shank. They report the **maximum before contact**.
Their [workshop paper, methods and Fig. 3](https://www.ofai.at/papers/oefai-tr-2001-27.pdf#page=4)
fits the instrument's recorded MIDI number as
`57.96 + 71.3 log10(peak speed in m/s)`. This corresponds to about 3.28%
more speed per step. Their playback measurements diverge from the recording
curve, especially near the limits of the solenoids.

I extracted the open symbols from the vector figure and excluded all
playback marks. The paper describes 972 attacks. The figure yielded 951
original marks, with no attempt to infer which trials are absent. The
digitized regression has intercept 57.979 and slope 71.302. The following
minima describe what these two players produced and the apparatus detected.

| MIDI key | Marks | Recorded velocity range | Lowest peak, m/s |
| ---: | ---: | ---: | ---: |
| 24 | 139 | 20–114 | 0.234 |
| 43 | 159 | 17–112 | 0.290 |
| 60 | 322 | 16–116 | 0.210 |
| 72 | 185 | 17–119 | 0.223 |
| 91 | 146 | 31–119 | 0.417 |

For prediction I fit two coefficients to log speed on four keys and tested
on the omitted fifth, rotating through all five. Errors pool individual
marks and use `|20 log10(predicted speed / measured speed)|`. These dB
measure speed ratios only. They are independent of microphone level.

| Velocity | Marks | Exponential speed, dB MAE | Power law speed, dB MAE |
| --- | ---: | ---: | ---: |
| 16–31 | 93 | 1.46 | 3.05 |
| 32–79 | 513 | 0.45 | 1.27 |
| 80–119 | 345 | 0.40 | 1.28 |
| All | 951 | 0.53 | 1.45 |

All five keys favor the exponential. Whole-key mean errors range from
0.46 to 0.60 dB against 1.27 to 1.57 dB for the power law.
The power law underestimates soft peak speed by 2.98 dB on average.
This favors testing a logarithmic sensor mapping for this controller.
**No mark tests velocities 1–15.** All players and the piano are shared
between training and testing. This result cannot calibrate a second piano.

[Goebl and Bresin, JASA 2003, §I and note 11](https://iwk.mdw.ac.at/goebl/papers/Goebl-Bresin_JASA2003_reproAccuracy.pdf)
describe another grand, the Bösendorfer SE290, with a selectable mapping.
Their choice used `52 + 25 log2(speed in m/s)` and timed travel over the
last nominal 5 mm. An interval average differs from speed at contact.
The system could record silent key depressions separately. The Disklavier
used a per-key minimum for playback, limiting reproduction of very soft tones.

The distinction matters even with a common reference speed at MIDI 80.
The two published equations predict speed ratios of 0.212 and 0.264 at
MIDI 32 compared with 0.400 for speed proportional to MIDI. At 127 they
extrapolate to 4.56 and 3.68 times the reference against 1.59 for a
proportional law. Applying either directly would substantially change the
existing fitted anchors. Even the [MIDI-CI Piano Profile](https://midi.org/midi-ci-profile-for-piano)
describes equivalence through musical dynamics including silence. A speed
in metres per second still requires an instrument calibration.

[Goebl, Bresin and Galembo, JASA 2005, §V and notes 9–12](https://iwk.mdw.ac.at/goebl/papers/Goebl-Bresin-Galembo_JASA2005_PianoAction.pdf#page=10)
report peaks down to 0.18 m/s with a pressed touch and up to 6.8 m/s with
a struck touch across three grands. Detection missed silent attacks and
some very soft ones. Their correction from shank measurement to hammer head
increased reported speeds by 14%. They explicitly flag its absence in the
2003 study. Keep the older plot in its own published units.

## How much speed remains at contact?

[Fioretti et al., DAFx 2025, §3](https://dafx.de/paper-archive/2025/DAFx25_paper_38.pdf#page=3)
recorded one teaching action with 5 g accelerometers on key and hammer.
Their [raw runs](https://github.com/fiorettimichael/piano-dafx25/tree/dabe06a7d1891fa7e4f015a4c08d070cd48746c5/RawData)
support a separate check on what happens between maximum speed and contact.
My detector found 79 distinct impact pulses in the four files. The paper
analyzes 18 per run. I used every detected pulse because the files do not
identify the authors' subset. Each column gives the median of individual
estimates. Key speed is taken at the instant of peak hammer speed.

| Run | Pulses | Key, m/s | Peak, m/s | Contact, m/s | Speed lost, m/s | Peak to contact, ms |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 1 | 19 | 0.059 | 0.338 | 0.192 | 0.161 | 17.05 |
| 2 | 20 | 0.095 | 0.534 | 0.443 | 0.087 | 9.85 |
| 3 | 20 | 0.109 | 0.636 | 0.562 | 0.069 | 7.13 |
| 4 | 20 | 0.195 | 1.100 | 1.067 | 0.033 | 2.80 |

The median peak hammer to simultaneous key speed ratio varied from 5.71 to
5.86. [Askenfelt and Jansson's grand piano measurements](https://www.speech.kth.se/music/5_lectures/askenflt/motions.html)
also show substantial leverage and dependence on touch. The sensor location,
added mass and changing leverage matter. Peak speed only approximates let-off.
[Static adjustment of 1–3 mm](https://www.speech.kth.se/music/5_lectures/askenflt/timing.html)
does not determine the distance from peak speed to impact during a stroke.

I integrated negative Y acceleration at 20 kHz over the 325 ms before
contact after subtracting the preceding 75 ms mean. A pulse exceeds
150 m/s². Contact is the first 50 m/s² crossing of a five-sample average
within 5 ms before the pulse maximum. In run 1 a movement near 15.65 s
peaks at only 40.55 m/s² over 15.4–15.9 s. This could be a missed or
light contact. There is no independent event label to decide.

Varying the threshold to 30 or 100 m/s², the integration time to 275 or
380 ms, or omitting baseline subtraction gives run 1 median contact speeds
of 0.182–0.196 m/s. The smallest individual estimate changes from 0.039 to
−0.009 m/s with the higher threshold, consistent with detecting the impact
too late. Integrated median hammer travel varies from 28 to 35 mm between
runs, warning of drift or sensor response error. Use the trend in speed loss.
The smallest estimate cannot establish a physical cutoff.

## Reproduction

The [analysis script](../../internal/study/prediction/launch_evidence.py)
uses Python 3.10+ and Poppler's pdftocairo (tested with 26.01.0).
The SVG reader checks counts and alignment because path grouping can vary.
The source material stays outside the repository.

```sh
work=$(mktemp -d)
curl -fsSL https://www.ofai.at/papers/oefai-tr-2001-27.pdf -o "$work/disk2.pdf"
base=https://raw.githubusercontent.com/fiorettimichael/piano-dafx25/dabe06a7d1891fa7e4f015a4c08d070cd48746c5/RawData
for run in 1 2 3 4
do
    file="keystrokes_run$run.csv"
    curl -fsSL "$base/$file" -o "$work/$file"
done
python3 internal/study/prediction/launch_evidence.py "$work"
```

The [local Disklavier study](dense-calibration.md) has only MIDI commands
30–90 and audio. The [Steinway dynamics](g6-speed.md) are assigned labels.
Neither establishes the transfer from player input to hammer motion below
velocity 16. A playable mapping for that range remains a design choice.
