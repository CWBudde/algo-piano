# What reaches the listener in the MX100A Prelude?

**The measured keys fade much sooner than their neighbors.** The performance repeatedly combines the two sources. Separately, the existing MP3 comparison changes stereo space and gain over time. These observations identify plausible listening cues without assigning a cause to the listener's verdict.

## Where the sources meet

The [score](../../kawai-dwg/listen/prelude.txt) has 302 attacks on 43 pitches and 28 pedal depressions. All note-ons balance note-offs. At most 18 distinct keys are held or retained by pedal at once, excluding release tails. Of 59 groups separated by gaps over 50 ms between attacks, **40 mix both sources**, 19 use only extrapolated notes and none use only measured ones. Velocity quartiles are 49, 58.5 and 68. Only 22 attacks exceed 80.

The six measured pitches account for 72 strikes (24%) and 29.2% of summed isolated first-200-ms energy at the score velocities. The same six positions account for 13.5% in an isolated Meta replay. This weighting excludes interference, sustain and release. In the first octave stack at 0.10 s, MIDI 33/45/57 play at velocities 108/112/117. The measured A3 leads at −24.0 dBFS RMS against −27.1 and −26.0 dBFS, then fades rapidly. The next two stacks at 1.24 and 2.47 s use only extrapolated notes.

All 144 frequencies on each of 82 predicted keys match Meta at that MIDI number. Meta lists that key itself for every source layer. The other six match the sparse Disk2 bank in both pole frequency and decay rate. The [archive octave convention](../README.md) is intentional. The playback harness forwards MIDI numbers and velocities directly. Engine velocities 32/80/127 represent Disk2 strikes 30/60/90, so score velocity 60 interpolates between the first two layers.

## Adjacent notes in C3–B5

Each cell is a median absolute difference between neighboring **held** notes at a fixed velocity, in dB. Twelve semitone steps touch measured keys and 23 connect predicted keys. Meta uses identical positions for comparison. Level is 0–200 ms RMS. Loss is the drop from that window to 600–800 ms. High band is the 2–12 kHz share of 0–12 kHz attack energy with a Hann window.

| Metric and positions | 32 | 60 | 80 | 127 |
|---|---:|---:|---:|---:|
| MX loss, across sources | 18.62 | 23.91 | 23.94 | 27.81 |
| MX loss, other steps | 3.81 | 4.59 | 4.63 | 4.44 |
| Meta loss, same 12 | 3.19 | 3.25 | 3.12 | 2.44 |
| Meta loss, other steps | 4.07 | 4.08 | 3.31 | 2.67 |
| MX level, across sources | 1.99 | 1.46 | 1.52 | 1.42 |
| MX level, other steps | 0.06 | 0.06 | 0.06 | 0.06 |
| Meta level, same 12 | 5.41 | 1.97 | 1.78 | 1.63 |
| MX high band, across sources | 19.69 | 9.41 | 8.45 | 6.15 |
| MX high band, other steps | 5.80 | 6.42 | 6.62 | 4.45 |
| Meta high band, same 12 | 5.34 | 7.46 | 7.41 | 4.53 |

At velocity 60 the six keys in ascending order lose **27.7, 24.4, 19.2, 29.1, 22.0 and 19.3 dB more** than the average loss of their two neighbors. Initial level offsets have mixed signs (+3.1, −1.1, +1.4, +3.8, −2.1, −1.3 dB). The extrapolated level curve is unusually smooth. Median attack growth from 32 to 127 is 12.8 dB on measured keys and 14.0 elsewhere, versus 24.8 and 19.5 on Meta. A large relative high-band change may involve little absolute energy.

The strongest spectral peak within ±4% of nominal fundamental, measured over one second with a Hann window, gives a median absolute semitone error of 15.0 cents across sources at velocity 60 versus 1.2 on Meta. Rapid decay and beating can move that peak. Prefer the [multi-partial analysis](scale.md) for tuning estimates.

## Existing MP3s

| File | Integrated LUFS | LRA, LU | True peak, dBTP | L/R correlation |
|---|---:|---:|---:|---:|
| mx100a-modal.mp3 | −18.4 | 5.4 | −2.0 | 1.000 |
| algo-piano-meta-upright-modal-rachmaninoff.mp3 | −17.6 | 5.4 | −3.0 | 0.707 |

[MX playback](listen.sh) uses the engine directly, dry, limiter disabled, then single-pass loudnorm and 256 kb/s MP3. The raw sample peak was 0.379. In the 75 half-second blocks above −60 dBFS raw RMS, decoded minus raw RMS ranged from +5.38 to +11.92 dB. Median gain was +5.58 dB over 0–5 s and +8.31 dB over 5–15 s. This measures the combined export chain. The Meta file is 320 kb/s and its metadata documents stereo room reverb. The files therefore confound instrument, spatial presentation and level. The isolated decay differences already exist before encoding.

## Reproduction

Run from the repository root with Go. Keep the sparse Disk2 dynamics bank under out as for the [fit](README.md#playback-checks-and-reproduction). The optional `--demo` portion needs Linux, FFmpeg and both existing MP3s. It pipes the existing Go test's raw samples into memory via /dev/stdout. No audio files are created.

```bash
d=$(mktemp -d /tmp/mx-playback.XXXXXXXX)
trap 'rm -rf -- "$d"' EXIT
. scripts/studies.sh "$d"
bash scripts/steinway-physical/globalfit/build.sh "$d"
"$STUDIES" mx100a playback "$d" --demo
```
