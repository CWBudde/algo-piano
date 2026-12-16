# PianoNotesCollection fitting and chord analysis

This offline study fits three acoustic pianos using separate strikes. The chord
audio never enters the calibration or the candidate selection. The digital
pianos serve as reference comparisons only. The sparse banks have exactly
six keys each and cannot replace a production instrument.

## Recordings and attribution

Riccardo Simionato, [PianoNotesCollection v1](https://doi.org/10.5281/zenodo.7620389),
University of Oslo, 2023, [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
We trimmed, filtered and resampled the recordings, fitted numerical models
and made audio comparisons. [Simionato and Fasciani](https://zenodo.org/records/10061286)
describe the instruments, microphones and velocity estimates. Their
[companion code](https://github.com/RiccardoVib/piano-Modeling-Analysis/tree/cc58f313bafd01b30f7f34ac9f8189f2608d0789)
links the archive. This is an independent analysis of the available time
series. The counts in the paper and archive differ.

Archive names are one octave below scientific pitch notation. For example,
the Disk2 A3 fundamental is near 441 Hz. The YamahaMidi lower chord has strong
components near 175, 220 and 262 Hz, and the archive includes F2 in place of
E3 for that piano. Use these measured pitches in both the solo sum and model.

| Archive piano | Lower chord | Upper chord | Chord takes | All three solos within 5 velocity units |
|---|---|---|---:|---:|
| Disk2, Disklavier MX100A | A3 C4 E4 | A4 C5 E5 | 14 | 14 |
| Schimmel | A3 C4 E4 | A4 C5 E5 | 16 | 2 |
| YamahaMidi, Yamaha U3AS | F3 A3 C4 | A4 C5 E5 | 10 | 6 |
| Kont1–3 | A3 C4 E4 | A4 C5 E5 | 42 | 42 |
| Teq1–3 | A3 C4 E4 | A4 C5 E5 | 42 | 42 |

Disk2, Kont and Teq have matching velocities from 30 to 90 by tens. Treat
human velocities as estimates. The `Rep` sequences are excluded. The
repeatability analysis compares different isolated recordings on the same key.

## Run

Use Bash, Go 1.26, Python 3.12 with NumPy 2.3.5 and SciPy 1.18.1, a little-endian
machine and an empty cache on the system drive. Run from this directory.
The archive is about 898 MB. The published checksum is checked before decoding
the array data through restricted stand-ins. Only use the named release.

```bash
export D=$(mktemp -d "$HOME/.cache/pnc.XXXXXXXX")
export OPENBLAS_NUM_THREADS=1 PYTHONDONTWRITEBYTECODE=1
curl -fsSL 'https://zenodo.org/records/7620389/files/PianoNotesCollections.zip?download=1' -o "$D/collection.zip"
python3 extract.py "$D"
python3 prepare.py "$D"
python3 -m unittest test_alignment
python3 triads.py "$D"
python3 windows.py "$D"
python3 repeats.py "$D"
bash bootstrap.sh
nice bash fit.sh
bash playback.sh
python3 evaluate.py "$D"
python3 verify.py "$D"
python3 summarize.py "$D"
python3 listen.py "$D"
```

The bootstrap reconstructs the [full-range study](../steinway-physical/full-range/README.md)
from e3c02ff. It skips unrecorded keys, restricts all solver windows to 1.65 s
of available audio, and omits the treble-only rounds. Input is 44.1 kHz mono
converted to 48 kHz with polyphase filtering. A fourth-order 70 Hz high-pass
suppresses rumble below the lowest pitch. We retain 8 ms before the first
three contiguous 2 ms frames above 23% of peak frame RMS, where available.

For each key, take the minimum and maximum recorded velocity and the distinct
velocity nearest their midpoint, with ties resolved in archive order. Assign
these to the engine anchors 32, 80 and 127. The solver peak-scales the PCM
inputs, then calibrates levels over the first 200 ms. Each Modal calibration
uses 144 modes, 36 and 240 passes, and a final refinement. DWG uses the
three-loop fit, four loss rounds, joint optimization and force refinement.
Select per key with the existing mixed score, attack-level tolerance of 0.25 dB
and positive increments between all adjacent velocities at 44.1 and 48 kHz.
The two soft YamahaMidi targets on MIDI 57 and 60 have no remaining 16-bit
signal after 1 s. The ranking caps the late error term at 15 dB. The raw
late score can be very large for these keys.

## Reading the measurements

* **triads.csv** uses the nearest available solo velocity per key, taking the
  first match on ties. The raw sum already has coarse onset alignment.
  The timing comparison uses fractional delays from the joint fit and unit
  gains. The fitted sum estimates delays within ±60 ms and nonnegative gains
  on 0–300 ms, then freezes them for 400–1500 ms. Residual dB equals
  20 log10 of RMS difference divided by RMS of the reference in that window.
  Zero means the difference is as energetic as the reference. More negative
  means closer. Delays can absorb pitch and phase differences. Small margins
  indicate competing peaks. Six of fourteen Disk2 chords have a margin below
  1% for at least one key. No acoustic estimate hit the time limit.
* **fit_spec** compares magnitudes of the coherent sum to the recording.
  **power_spec** uses the square root of the sum of squared solo magnitudes
  to remove phase cancellation between keys. Each band delta is recorded
  energy relative to that power sum, in dB. The five bands have boundaries
  at 70, 150, 750, 2200, 5000 and 12000 Hz. All of these use the quiet tail.
* **windows.csv** fits the first 80 ms only and scores 150–300 ms separately.
  The 70 ms gap exceeds the permitted shifts. The drop time is the first
  30 ms continuously 20 dB below peak after the peak, in 10 ms frames.
  Level columns are relative to the first 80 ms. No matched key-release or
  pedal timestamps are available. Quiet tails can include room, noise and
  recording edits. Some digital examples reach silence.
* **repeats.csv** gives 139 isolated pairs, scored in both directions and
  averaged in dB. Disk2 pairs are adjacent velocities. Pairs share takes
  and the key distributions differ. These controls describe variability
  without an interacting chord. Subtracting them from a chord error would
  have no physical interpretation.
* **predictions.csv** compares simultaneous model output to recorded chords.
  The renderer uses engine 7075db1, 128-sample blocks, no pedal, limiter or
  reverb, and keeps keys down. Each chord uses one common relative velocity,
  mapping 30, 60 and 90 to 32, 80 and 127 with piecewise linear interpolation
  and clamping. Only Disk2 has that exact calibration at every key. Human
  comparisons probe the practical equalized keyboard response. Each signal
  is matched once by its first 200 ms RMS. Spectral distance is the Frobenius
  norm of the magnitude difference divided by the reference magnitude norm
  for 4096-sample Hann frames, 1024 hop, bins 6–1023, over 0–1.5 s. Attack
  uses 0–300 ms. Tail shape normalizes the late magnitudes separately.
  Signed tail level error is model minus recording over 400–1500 ms.
  The level-adjusted solo sum interpolates solo attack RMS from training
  notes alone to probe the cost of equalizing dynamics across keys.
* **singles.csv** separates the three training levels from four unseen
  velocities on each Disk2 key. **interaction.csv** compares each synthesized
  chord with the sum of isolated model notes and with the sum where the two
  other dampers lift silently. Inter-note coupling and resonance switch
  independently. Intra-unison behavior stays fixed. Unmeasured neighbours use
  damped generic groups. Active-note scaling and radiation can change when a
  silent key is held. A nonzero difference alone cannot identify transfer,
  and linear coupled systems can still obey superposition at fixed damping.
  See [Zambon, Lehtonen and Bank](https://home.mit.bme.hu/~bank/publist/dafx08ped.pdf)
  for a measurement approach with controlled damping.
