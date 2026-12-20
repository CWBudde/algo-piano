# Disklavier MX100A · Can more strikes calibrate one mechanism?

**Doubling the number of training strikes lowered mean brightness
error by 1.85 dB but raised whole-note spectral error by 0.79%.**
Only 5 of 12 withheld recordings improved overall after averaging the
two solvers. Keep the current research reference. These short notes
are useful for studying attack colour. They offer little evidence
for the free decay of a held note.

## Held-out predictions

The [48 score rows](../../internal/study/prediction/dense/scores.csv)
cover the same twelve recordings under two training sets in both
physical solvers. All entries are mean errors. Lower is better.

| Withheld MIDI | Training levels | Whole note | Attack | Sustain | Decay, dB | Brightness, dB |
|---|---:|---:|---:|---:|---:|---:|
| 40 | 3 | 0.83779 | 0.37337 | 0.89986 | 21.20 | 6.43 |
| 40 | 6 | 0.84260 | 0.36687 | 0.90650 | 21.69 | 4.46 |
| 80 | 3 | 0.80404 | 0.37403 | 0.85171 | 16.10 | 8.17 |
| 80 | 6 | 0.81213 | 0.38454 | 0.85593 | 16.34 | 6.44 |
| Both | 3 | 0.82091 | 0.37370 | 0.87579 | 18.65 | 7.30 |
| Both | 6 | 0.82737 | 0.37570 | 0.88121 | 19.02 | 5.45 |

Whole-note error rose in Modal (0.82811 → 0.83497) and DWG
(0.81371 → 0.81976). Removing any one key from scoring left a
0.35–0.95% regression. Mean brightness error decreased on every key.
A4 illustrates the tradeoff. Its fitted felt stiffness increased
from 3.32 to 5.03 billion in the model's units. At MIDI 80, brightness
error fell from 3.39 to 1.24 dB averaged over solvers while attack
error rose from 0.348 to 0.410. The total energy above 2 kHz can match
more closely even while the spectrum as a whole gets worse.

The two three-level calibrations recovered identical board and
reported mechanical settings. All four fits passed 5,184 repeated-strike
energy checks each at 48, 96 and 192 kHz combined. Each sweep uses
the two lowest training velocities and the target as first strikes,
then the target as the second strike. No contact or total energy gain
exceeded 10⁻¹⁰ J. These simulated repeats only check numerical behaviour.

## Where the velocity data come from

The [PianoNotesCollection study](../../scripts/pnc-study/README.md)
identifies six isolated pitches on the acoustic Disklavier, each struck
at MIDI 30, 40, 50, 60, 70, 80 and 90. The [archive](https://doi.org/10.5281/zenodo.7620389)
is by Riccardo Simionato, University of Oslo, 2023, [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
[Simionato and Fasciani](https://zenodo.org/records/10061286) describe
the MIDI-controlled action and close microphone. Hammer speed was
not measured. The other two acoustic pianos in the same archive have
human strikes with pressure-derived velocity estimates. This test uses
Disk2 only, with no chords, repeated sequences or digital instruments.

The [source audit](../../internal/study/prediction/dense/report.py)
found 42 distinct two-second waveforms. The largest absolute correlation
of any of the 126 same-key pairs allowing ±50 ms of shift was 0.998289.
None matched a scaled or polarity-reversed copy at the 0.99999 threshold.
This check cannot exclude every form of editing. RMS over the full two
seconds rose at every step on all six keys, spanning 12.28–15.48 dB from
30 to 90. Relative dynamics survive in the files. There is no independent
gain calibration here, so the scores below exclude absolute loudness.

The local [Salamander C5 manifest](https://github.com/sfzinstruments/SalamanderGrandPiano/tree/3382bf9496bba2486f5ab0de55a264d1dfc38404)
lists 480 different FLAC blobs for 30 root pitches and 16 layer IDs.
Matching Git blob hashes against the two source caches for the existing
fit identified 90 unique FLACs covering layers 4, 10 and 15. A separate
check cache added layers 13 and 14 for six roots. Transposed keys in
the 88-key bank add no independent strikes. Those cache subsets lack
the complete grid, and the layer numbers alone do not measure launch speed.

## What these recordings can tell us

There are no release or pedal timestamps. The [earlier source audit](../../scripts/pnc-study/mx100a/resonance.md)
found that all 42 notes lost at least 15 dB by the 300–350 ms window
relative to 50–100 ms. Median loss at that point was 28.19 dB even
before the added high-pass. The solver holds the key down for the
entire second. The attack and brightness columns give the most direct
evidence about excitation. The remaining columns include possible
damper action, release noise and the recording floor. They quantify
match to these short strikes and cannot validate the decay of a held note.

## Protocol

Withhold velocity 40 across all six keys, then repeat with 80 withheld.
Both are interior predictions. Fit from 30, 60 and 90 in one arm and
all six non-held velocities in the other. The same 12 recordings are
scored in both arms. One recording per cell and repeated training data
limit the evidence. The two solvers share their fitted mechanical
parameters and a common six-key board within each fit.

The [harness](../../internal/study/prediction/dense_calibration_test.go)
uses the [joint mechanical procedure](contact-validation.md), with
the stiffness scale estimated solely from the six available keys in
each training set. Launch speed is fixed at 4 × MIDI / 127 m/s.
The extra observations change the training data available to pitch,
loss, unison, hammer and board identification. The search grid and
runtime parameter count stay the same. Training cost increases with
the number of strikes. Each predicted strike is simulated from rest,
with no per-strike synthesis correction.

Use the 48 kHz mono arrays from the archive extraction before PCM
peak scaling. High-pass at 70 Hz and retain up to 8 ms before onset
using the existing PNC detector. Zero padding keeps the two-second
input shape beyond the available tail. Every recording supplies a
full unpadded first second. Match the first 200 ms RMS for spectral
scoring. Average relative magnitude distance over 4096-sample Hann
frames at 2048-sample hops below 12 kHz. Attack uses frames 0–1 and
sustain starts at frame 5. Decay error measures the absolute mismatch
in RMS drop from 0–200 to 600–800 ms. Brightness measures absolute
error in the first two frames' power fraction above 2 kHz in dB.

## Reproduce

From the repository root, use `D` for the scratch directory containing
the original `collection.zip` from the [PNC setup](../../scripts/pnc-study/README.md#run).
Skip extraction for an already prepared directory. Leave the per-strike
PCM encoding and playback steps out. The Python check uses NumPy.

```sh
study=internal/study/prediction
go run ./cmd/studies pnc extract "$D"
work=$(mktemp -d)
PNC_DISK2="$D/Disk2" GOMAXPROCS=2 go test -timeout=40m -count=1 -v \
  -run '^TestDense' "./$study" > "$work/log"
python3 -B -W error "$study/dense/report.py" --disk2 "$D/Disk2" --log "$work/log"
```

The script also prints the archived comparison without arguments.
The audit fingerprints all 42 waveforms rounded to 10⁻⁵ amplitude
units in ascending key and velocity order. The study cache and a
fresh Go extraction from the pinned archive agreed within 2.84 × 10⁻¹¹
sample amplitude and had identical rounded fingerprints.
