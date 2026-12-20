# Coupled hammer and soundboard calibration

**20 December 2026 · Steinway B.** Does the
[low-frequency soundboard projection](bridge-geometry.md) still help
after connecting the strings to a moving bridge and adopting the
[quiet hammer calibration](hammer-felt.md)?

The best checkpoint scored **0.36648** on omitted velocities, a
**1.01%** improvement over the [Level reference](bridge-touch.md).
The main gain came during hammer recalibration. The projection
helped predict omitted positions on average but slightly worsened
the result at calibrated positions. A final acoustic refit improved
the training score while giving back part of the prediction gain.

[Predictions](../../internal/study/prediction/combined-study/summary.csv) ·
[Key means](../../internal/study/prediction/combined-study/keys.csv) ·
[Frequency contributions](../../internal/study/prediction/combined-study/bands.csv) ·
[Velocity checks](../../internal/study/prediction/combined-study/steps.csv)

## Which step improved prediction?

| Calibration | Training | Omitted | Soft | Medium | Loud |
|---|---:|---:|---:|---:|---:|
| [Level](../../internal/study/prediction/mobility-study/summary.csv), no gravity | 0.29999 | 0.37023 | 0.42368 | 0.30997 | 0.37703 |
| Earlier mechanics with gravity (base) | 0.30022 | 0.37088 | 0.42590 | 0.30974 | 0.37700 |
| Quiet hammer, unchanged acoustics (guard) | 0.30070 | 0.37141 | 0.42675 | 0.31042 | 0.37706 |
| Earlier mechanics, refit (control) | 0.29846 | 0.37003 | 0.42566 | 0.30905 | 0.37538 |
| Earlier mechanics, projection and refit (geometry) | 0.29894 | 0.37036 | 0.42609 | 0.30969 | 0.37531 |
| Quiet hammer, refit (hammer) | 0.29880 | 0.37073 | 0.42708 | 0.30964 | 0.37548 |
| Quiet hammer, projection and refit (combined) | 0.29929 | 0.37112 | 0.42765 | 0.31029 | 0.37542 |
| Then recalibrate hammer properties (contact) | 0.29635 | **0.36648** | **0.41563** | 0.30922 | 0.37460 |
| Then refit acoustics again (joint) | **0.29605** | 0.36702 | 0.41830 | 0.30911 | **0.37363** |

With the same acoustic fitting budget the projection increased
error by 0.00033 with the earlier mechanics and by 0.00038 with
the quiet hammer. The large change came next. Of 100,174 scored
hammer proposals, 10,240 advanced to the continuity screen and
7,187 improved the fit within the limits. The omitted soft strike
improved from 0.42765 to 0.41563. A further acoustic refit lost
0.00267 of that soft gain. There was no matching second hammer
search on ordinary radiation, so the results cannot establish
whether the projection is necessary for the best score.

The contact checkpoint improved 18 of 24 key means versus Level.
Omitting the largest gain, D7, still gives a 0.83% improvement.
Median pitch and decay errors were 2.250 cents and 1.053 dB.
E2 improved by 0.00216. C6 was the largest regression at +0.01957.
Its omitted soft strike went from 0.41146 on Level to 0.47569
on the guard and 0.47183 after hammer recalibration. Most of the
C6 problem was already present before introducing the projection.

## Did quiet control survive?

| Calibration | Largest nominal pitch step | Worst quiet pitch span | Worst quiet broadband span | Median nominal broadband rise 1→32 |
|---|---:|---:|---:|---:|
| Hammer | 2.505 dB | 2.617 dB | 2.379 dB | 21.49 dB |
| Combined | 2.503 dB | 2.617 dB | 2.375 dB | 21.81 dB |
| Contact | 2.830 dB | 2.968 dB | 2.420 dB | 21.63 dB |
| Joint | 2.830 dB | 2.966 dB | 2.408 dB | 21.73 dB |

All four passed the 3 dB check in both channels for 9,072 nominal
intervals from MIDI 1 to 127 and 20,088 quiet intervals from 1 to
32 at nine gaps from 0.794 to 1.588 mm. The two sets overlap.
At the contact checkpoint the worst nominal step was C6 at 24→25
with 80 omitted. The largest quiet change occurred on F7 at 7→8
with 32 omitted and a 1.488 mm gap, one of the six gaps excluded
from the contact search. It leaves only 0.032 dB of margin.
These simulated levels do not establish the loudness of a real
strike or guarantee smoothness between tested points.

We checked 432 attacks per sweep directly against the accelerated
simulation. The relative waveform differences were below 10⁻⁸.
The one-second direct solves reproduced the optimizer's training
scores within 10⁻⁷. The largest one-second mechanical energy
residual was below 8.74 × 10⁻¹³ J.

**Decision.** Retain the contact checkpoint for comparison. Its score
still exceeds the 0.25 target. These results use a single coupled
integrator and a repeatedly examined development set. The paired
Modal and DWG reference, playback and validation data remain unchanged.

## What is connected?

The hammer strikes moving wires. Their forces move the bridge, whose
motion acts back on all 24 development unisons, including the 23
damped neighbours. We kept the 104 passive body modes, gauge-based
wire masses, damping and tuning of [Level](bridge-touch.md).
Gravity acts during the strike and release. A single contact law
covers every velocity on a key within each calibration split.

The soundboard projection changes the pressure estimate. It does
not add another mechanical load. We retained the coupled model's
12 acoustic support points along the bass and treble bridges and
its existing resonance grid. For the 17 bridge resonances centred
below 200 Hz, multiply the spatially interpolated gain by the
[relative pressure estimate](bridge-geometry.md#does-phase-cancellation-help)
for that position. Use exactly the same multiplier in fitting and
rendering. The other 63 bridge resonances and 32 hammer-action
resonances retain their original basis. Six of those action resonances
also lie below 200 Hz. Treating them as bridge radiation would change
the experiment.

The pressure factors use 80 approximate mode shapes on a tapered
panel and two estimated microphone locations. They incorporate
cancellation within the pressure calculation, then retain only a
relative magnitude. The mechanical integration still uses its
original bridge coordinates. This tests a specific approximation
to radiation. We lack a measured velocity field for the Iowa piano.

## Calibration protocol

- Withhold each of 32, 80 and 127 in turn. Use the other two
  recordings for each key. These are assigned dynamic labels.
  The score averages the one-second normalized spectral distances
  against mono and stereo-power targets. Lower is better.
- [Fit the acoustic field](../../internal/study/prediction/combined_fit_test.go)
  for each combination of earlier or guard hammer and ordinary or
  projected radiation. Start all four fits at the same Level
  coefficients. Allow 192 projected Adam steps per split, with
  gain bound 3 and the existing 0.00002 penalty.
- With guard mechanics fixed, repeat the two acoustic fits leaving
  out every third position in turn. Clear **all** node gains for each
  omission. Train on 16 positions and evaluate the omitted dynamic
  at the other eight. Mechanical calibration and the common broadband
  response already used those positions. This measures transfer
  of the spatial field only. The eight reserved validation keys
  remain separate and untouched.
- [Recalibrate contact](../../internal/study/prediction/combined_contact_test.go)
  on the combined field. Allow 1,536 proposals per key and split
  for wire heights, stiffness, surface deformation and rate loss,
  including its dependence on indentation. Keep the 0.25 m/s
  starting release speed and tangent multiplier of 0.6 fixed.
  Accept a change only when it reduces error on the two training
  recordings, keeps the nominal 1→32 broadband rise within 1.5 dB
  of its starting value and limits adjacent steps in both measures
  to 2.85 dB. Check nominal MIDI 1–127 and MIDI 1–32 at the two
  extreme let-off gaps during search.
- Refit the projected field for 192 more steps starting from the
  first combined fit. [Replay from rest](../../internal/study/prediction/combined_verify_test.go)
  with the full integrator. Only the two training dynamics enter
  either optimizer. All measurements here are development results.

## What happens between calibrated positions?

Comparing the guard hammer with and without projection isolates
the acoustic change. For each frame, divide the change in summed
squared error in each frequency band by the sum of the two error
norms and by the reference normalization. This
[decomposition](../../internal/study/prediction/combined_band_test.go)
adds exactly to the reported distance change. A negative number
means lower error.

| Positions | Below 200 Hz | At and above 200 Hz | Total change | Key means improved |
|---|---:|---:|---:|---:|
| Included in acoustic fit | +0.000214 | +0.000171 | +0.000385 | 8/24 |
| Omitted from acoustic fit | −0.007042 | −0.001636 | −0.008678 | 12/24 |

Mean omitted-position error fell from 0.54953 to 0.54085 (1.58%).
About 81% of the mean omitted-position gain comes from the intended
band. Recalibration and attack normalization can change the higher
bins as well. E2, a regression in the earlier two-solver study,
improved by 0.01323 when omitted here. Its low-band gain of 0.03260
offset a 0.01937 loss higher up. When E2 was included in the fit
its error increased by 0.00029. C6 improved by 0.00463 when omitted
and worsened by 0.00010 when included.

The average hides substantial variation. The six keys on the bass
bridge improved by 0.03024 on average when omitted. The remaining
18 improved by 0.00149. The three omission groups changed by
−0.01372, −0.01334 and +0.00102. Excluding the largest gain, A1,
still gives a mean improvement of 0.00456. Excluding the three
largest gains together (A1, B♭2 and D♯2) gives a **loss of 0.00179**.
The median key change was +0.00007. These exclusions describe
sensitivity on the same recordings.

## Reproduction

From the repository root, verify the numerical archive without
recordings or fitted parameters.

```sh
cd internal/study/prediction
go run ../../../cmd/studies prediction combined-report combined-study
go test ./calreport
go test -count=1 -run '^TestCombined(Projection|Launch|BandIdentity)$' .
```

For a fresh calibration set FIELD_RUN to an empty private directory
with the three [launch inputs](hammer-launch.md#reproduction) and
the frozen `felt-guard.json` from the [felt search](hammer-felt.md#reproduction).
The runner pins both the Level and guard inputs by digest. From
the same source directory run the following.

```sh
set -e
export FIELD_RUN GOMAXPROCS=60 GOMEMLIMIT=60GiB
CGO_ENABLED=0 go test -c -o "${FIELD_RUN:?}/combined.test" .
for step in Fit Contact Recalibrate Scores Touch ContactTouch Bands; do
  "$FIELD_RUN/combined.test" -test.v -test.timeout=2h -test.run="^TestCombined${step}$"
done
go run ../../../cmd/studies prediction combined-report "$FIELD_RUN/archive" --export-from "$FIELD_RUN"
```

`Held` is the omitted recording label. Only rows with `Velocity`
equal to `Held` carry pitch and decay measurements. The `-omit`
rows use the position omission identified by `Fold`. The quiet
sweep counts the span of five samples per MIDI interval at nominal
gap 4 and integer endpoints elsewhere. The full range counts only
integer endpoints. Zero in `ReplayResidual` marks an attack without
a separate direct replay.
