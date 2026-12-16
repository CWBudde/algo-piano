# Revising the physical bridge

The [first version](README.md) transferred energy well near its eight
resonances but left large gaps elsewhere. The 263 Hz board mode also
disturbed the original C4 fit. The aim was to retain the isolated voice
while giving a silently held key a consistent response across registers.
Parallel remains the default. Choose DWG or Modal and **Physical · experimental**
to play this revision. Compact and the stored fits are unchanged.

## Energy exchange and calibration

Add a nonnegative real mobility R for unresolved board modes. Using the
original notation after board propagation, the midpoint equations become

    k = 8 + R
    motion = 2 (sum(q) + k u) / (1 + k N)
    force = 2 u − N motion
    q'ᵢ = qᵢ + force
    x' = x − w motion

The string energy change is −motion × force. The board gains
(motion − R × force) × force. The resulting loss R × force² is
nonnegative, including when a previously quiet string receives energy.
The same shared motion drives every open string. No interval detector
or playback of a recorded tail is involved.

* DWG uses a uniform transformer ratio 0.0006 × sqrt(48000/sampleRate)
  and a quarter of the original board decay times. R is 0.0035 divided
  by twice the squared ratio. The [local loss estimate](dwg-loss.md)
  accounts for the remaining part of the 0.004 termination and restores
  the relative unison damping after scattering. Fitted loop losses stay intact.
* Modal retains the original frequency taper. R at 48 kHz is 375 for
  Meta Upright and Yamaha C3 and 1500 for the other three banks. It scales
  with sample rate. Each private bank gets a one-time correction to its
  three hammer strikes. We project the estimated self-loading back onto
  the key's own damped complex exponentials, with a 0.5/s exponential
  window and 0.0001 relative diagonal regularization. This continuous-time
  approximation is weakest near Nyquist. It adds about 126 ms to full
  keyboard construction on the test machine and no per-sample solve.
  An 80-pole correction took about 37 ms with a small increase in late
  error. We kept the full solve for this accuracy experiment.

## Measurements

On the original 120 comparisons, adding broadband loading alone left
51 of 60 Modal attacks outside the 0.25 dB tolerance. With correction,
both cores passed all 120. Stronger alternatives with DWG ratios of
0.0012 and 0.0009 and Modal mobilities scaled by 2 and 1.47 raised mean
late errors to 0.548 and 0.480 dB for DWG and 0.197 and 0.194 dB for
Modal. The selected settings gave 0.416 and 0.191 dB respectively.

The following **240 further strikes** use MIDI 49, 54, 58, 62, 69, 74,
79 and 82, velocities 32, 80 and 127 and all five instruments at 48 kHz.
These notes were withheld from bridge tuning. Their recordings were used
in the underlying instrument fits. Following the original study, match the
first 200 ms RMS before comparing square-root STFT magnitudes and measuring
absolute level errors at 1–2 seconds and in the first 20 ms.

| Model | Bridge | Spectral error | Late error dB | Attack error dB |
|---|---|---:|---:|---:|
| DWG | First physical | 0.40893 | 2.226 | 1.847 |
| DWG | Revised physical | 0.39614 | 0.345 | 1.751 |
| DWG | Parallel | 0.39544 | 0.332 | 1.751 |
| Modal | First physical | 0.31008 | 0.276 | 0.068 |
| Modal | Revised physical | 0.30919 | 0.125 | 0.058 |
| Modal | Parallel | 0.30677 | 0.112 | 0.058 |

Separately compare **unmatched** first-200-ms RMS to Parallel over A0–C8,
three velocities, five instruments and 44.1/48 kHz. Of 5,280 comparisons,
1,414 exceeded 0.25 dB before and zero after. Worst shifts fell from
5.621 to 0.036 dB for DWG and from 1.963 to 0.135 dB for Modal.

Hold each Steinway key from MIDI 36 through 72 silently and tap its upper
octave for 100 ms at velocity 96. Sample the receiving string group every
127 frames for 130 observations starting 250 ms after release. Levels are
relative to the tap's RMS at 48 kHz.

| Model | Bridge | Minimum dB | Median dB | Maximum dB | Std dev dB |
|---|---|---:|---:|---:|---:|
| DWG | First | −84.94 | −54.20 | −30.84 | 10.88 |
| DWG | Revised | −46.98 | −39.96 | −33.99 | 3.21 |
| Modal | First | −93.24 | −59.33 | −36.37 | 11.76 |
| Modal | Revised | −52.41 | −42.75 | −34.49 | 4.51 |

Individual pairs can get quieter. In the longer C3/C4 test the DWG tail
fell from about −61 to −66 dBFS. The revised C♯4 tap gave −91 dBFS
on DWG and −84 dBFS on Modal, versus about −66 dBFS for C4 on both.
These are model diagnostics. Matched recordings with and without the
receiver held are still needed to establish acoustic accuracy. Both
models passed a 60-second pedal test with 88 open keys at both rates.

## Reproduce

Use the recording directories from the [original study](README.md).
Keep raw files for the two revisions in separate directories.

```sh
d=$(mktemp -d)
mkdir "$d/audio" "$d/fresh" "$d/original" "$d/src"
git archive 96ff263 | tar -x -C "$d/src"
cp piano/board_audit_test.go "$d/src/piano/"
(cd "$d/src" && PIANO_BOARD_LISTEN="$d/original" go test ./piano -run '^TestBoard(Examples|OctaveClips)$')
PIANO_BOARD_LISTEN="$d/audio" PIANO_BOARD_AUDIT="$d/fresh" \
PIANO_BOARD_OCTAVES=1 PIANO_BOARD_STRESS=1 \
  go test ./piano -parallel 3 -run '^TestBoard(Examples|OctaveClips|Audit|Octaves|Pedal)$' -v
python3 scripts/bridge-study/score.py "$d/fresh" "$steinway" "$c5" "$kawai" "$meta" "$c3"
python3 scripts/bridge-study/listen.py "$d/audio" out/bridge-study/revised "$d/original"
```

To measure the baseline, run the audit and octave sweep in the extracted
tree with a separate output directory. The new tolerance checks will fail
there by design. The listening page matches each row by RMS, using only
the first 100 ms for the single C4 tap. Switch players within a row to
compare at the same time position.
