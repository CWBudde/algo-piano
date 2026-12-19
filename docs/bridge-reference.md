# Passive bridge and transverse polarization study

Keep the current production engine. The fitted bridge improved mean
distance but worsened late decay. A second polarization did not fix that
on held-out pitches. Both prototypes require the Go build tag `offline`
and an explicit call to `ObserveBridge`. With the probe off, both build
configurations reproduced both [stereo hashes](convolution.md).

## Reproduce

Run the [C4 attribution](c4-attribution.md) and [contact study](contact-reference.md)
first. Use the same [Salamander extracts](multinote-validation.md) by
Alexander Holm (CC BY 3.0). Run from the repository root.

```sh
mkdir -p out/bridge
go test -tags offline ./piano ./internal/study/c4/bridge -run 'Test(BoardScattering|OfflineBridge|BridgeTransverse|PartialDecay)' -v
go run -tags offline ./cmd/studies c4 bridge -samples "$samples" > out/bridge/comparison.csv
```

The CSV contains the recording and five renders for every take. The
command also writes 30 mono listening WAVs at velocity 118, matched to
0.03 RMS over 100–500 ms. For example, compare the C4v15 files in order
from forward to fixed, fitted, one and two. The last two isolate the
effect of adding the second axis after fitting string loss.

## Model and controls

[Chabassier, Chaigne and Joly](https://www.numdam.org/articles/10.1051/m2an/2013136/)
provide the physical motivation. This reduced model retains the engine's
waveguides and uses normalized wave units. It does not solve the full
soundboard equations. The same default preset, hammer, attack noise,
room and note timing drive all arms. The existing resonance and sparse
interval coupling networks are disabled in every arm to isolate transfer.
Only three keys are undamped, the struck note and two silently held keys
4 and 20 semitones above. The probe requires those groups to stay active.

The forward control uses the default body IR and scalar unison loading.
The experiment replaces the scalar loading with a shared board and the
body IR with identity. Room processing stays downstream. Eight damped
oscillators from 91 to 1589 Hz approximate the board. Their initial
frequencies and decay times are design assumptions. The incident wave
is the unit-length projection of the newly propagated string waves onto
the gain vector. For incident and reflected amplitudes u and v, modal
velocities q, and coupling vector k, the exchange satisfies

```text
F = u + v
q' = q + k F
u - v = k · (q + q')
```

Consequently the change in modal energy equals u² − v². The same
projection returns motion to the string boundary. Free modal evolution
rotates and attenuates the state. The motion also contributes to the
radiated signal under the existing onset envelope. The energy identity
applies to the junction, independently of radiation gain.

## Results

The fixed strength was 0.016. Searching 0.004, 0.008, 0.016 and 0.032
on C2, C4 and C5 at velocity 108 gave mean legacy-v1 distances of
0.51329, 0.55393, 0.56538 and 0.63249. We retained the smallest strength
for testing. The minimum falls on the grid boundary.

The following means use the other 15 takes. Error columns are mean
absolute differences from the corresponding recording. RTF is median
wall time per second of audio over all 18 renders, including construction
and excluding analysis. These timings under concurrent load are indicative.

| Model | Distance | Beat variation error dB | H1 / H2 / H3 slope error dB/s | Late H1 error dB/s | Near / far band error dB | RTF |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Forward IR | 0.54598 | 2.595 | 9.71 / 8.93 / 8.87 | 6.228 | 18.46 / 11.74 | 0.067 |
| Fixed board | 0.49837 | 2.509 | 8.18 / 8.23 / 7.44 | 8.486 | 22.93 / 28.79 | 0.064 |
| Fitted board | 0.48583 | 1.933 | 8.17 / 8.26 / 4.47 | 9.427 | 10.69 / 12.56 | 0.059 |
| One fitted axis | 0.44432 | 1.821 | 5.28 / 6.42 / 2.07 | 6.445 | 10.82 / 12.68 | 0.059 |
| Two fitted axes | 0.44604 | 1.800 | 5.26 / 6.41 / 2.06 | 6.546 | 10.98 / 12.80 | 0.071 |

The partial tracker uses 200 ms Hann projections every 50 ms, centered
at 0.2–3.4 s. It fits dB slopes at the nominal first three harmonics.
Late fits start at 2 s. The standard deviation around the fundamental's
trend is a beating proxy that also picks up curvature and tuning drift.

At velocity 118 the fitted board transferred the following integrated
string energy relative to the struck group in dB.

| Note | +4 | +20 |
| --- | ---: | ---: |
| C2 | −44.40 | −43.51 |
| C4 | −38.89 | −40.20 |
| A5 | −33.93 | −37.38 |

The forward control transferred zero through this isolated path (CSV
floor −200 dB). The near and far band columns project the recorded and
rendered output onto the two receiver frequencies relative to H1.
**Direct validation remains open.** These recordings lack paired takes
with the receiving keys silently held and damped. Leakage and room sound
can contribute at both frequencies. The band comparison cannot identify
the energy of a particular unstruck string.

## Second polarization

The fitted board's late C4 slopes were −21.18 to −21.23 dB/s across
the three velocities, against −1.19 to −1.27 dB/s recorded. This repeatable
error justified testing a second axis. Only the struck unison receives
a second waveguide per string. It starts silent, tuned 0.03% higher.
An orthogonal 0.004-radian rotation exchanges reflected waves at the
bridge. Only the primary direction is driven by the hammer.

Fit intrinsic losses on isolated C4 at velocity 108 by summing squared
errors in early and late fundamental slope and detrended amplitude
variation. The one-axis fit selected 1 dB/s and the two-axis fit selected
1 and 12 dB/s. The grid was 1, 3, 6, 12, 18 for the first axis and
0.5, 2, 6, 12 for the second. Both winners touched bounds, so these are
experimental settings with uncertain physical identification. Training
error increased from 41.62 to 98.42. Across nine takes on entirely
held-out pitches A2, C3 and A5, the late error rose from 8.607 to
8.671 dB/s and beat variation error from 2.417 to 2.420 dB. The matched
C4 and C3 listening excerpts gave no clear improvement in the tail.
Do not expand the prototype.

## Stability

The junction test checks 10,000 exchanges each with lossless and damped
modal rotations. The pedal test uses the largest grid strength (0.032),
stock string settings, velocity 118 and one second before releasing
all three keys with sustain held for the remaining 59 seconds. At both
44.1 and 48 kHz, no one-second outgoing string energy exceeded 1.1 times
the first second. The last-to-first ratios at 44.1 and 48 kHz were
6.03e−9 and 7.34e−9 for C2, 1.74e−13 and 2.12e−13 for C4 and zero
for A5. This checks the three-port prototype within those specific
conditions. The independently fitted second-axis study used held notes.
