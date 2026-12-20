# Steinway B · Combining the fits and testing fresh keys

**Combining the changes reduced held-out error by 15.24% on the
original panel and 3.99% on six fresh keys.** Joint refinement alone
reduced it by 12.19% and 3.40% respectively. Both improvements over
the control survived removing any single validation key from scoring.
The combination's small lead over joint refinement disappeared when
E1 was omitted.

Use joint refinement as the reference for further physical modelling.
It gave the lowest mono attack and sustain errors of the three changes
on both panels. Keep the combination for comparisons that give equal
weight to both microphone views. These measurements do not establish
an audible preference or justify changing playback.

## What changed

The [independent experiments](contact-experiments.md) found large gains
on B♭4 and E6. Two questions remained. Does applying the joint mechanical
search to a stereo-aware fit improve on either change alone? Do the gains
extend beyond the six keys used to develop the method?

| Fit | Training spectra | Final mechanical search |
|---|---|---|
| Control | Mono | Original sequence |
| Joint | Mono | Revisit unison, bridge and damping together |
| Stereo | Mono and microphone power | Original sequence |
| Both | Mono and microphone power | Revisit unison, bridge and damping together |

The combined fit takes the stereo calibration through the same bounded
[joint search](../../internal/study/prediction/physical/recheck.go).
It keeps the soundboard, hammer, strike position, stiffness and filter
lag fixed. It uses both views of the two training recordings to choose
the mechanics. Each fit shares those mechanics between Modal and DWG.
All four predict mono audio. No recording residuals enter the synthesis.

## What was withheld

The original panel covers A1, E♭2, E2, C4, B♭4 and E6. The validation
panel was fixed before scoring at E1, G2, A3, G4, A5 and D7 (MIDI
28, 43, 57, 67, 81, 98). The four reserved keys remain excluded.
Each panel gets its own six-key soundboard calibration in each fold.
The validation keys are fresh for this comparison. Their training
recordings already contributed to the 81-key stiffness estimate in
the original study.

Each fold withholds one dynamic across all 81 keys and fits the other
two recordings per key. Only mf tests interpolation. The pp and ff
folds test extrapolation. This measures how well the **fitting method**
predicts another dynamic on a newly calibrated key. Predicting an
entirely unrecorded key would require a different experiment.

The [same first-second metric](hammer-feedback.md#reading-velocity)
gives equal weight to the mono and microphone-power spectral errors,
then to the two solvers and the 18 held-out recordings per panel.
Lower scores are better. Attack and sustain use mono only. Normalizing
each strike to its first 200 ms removes absolute level as evidence.
There is one recording per key and nominal dynamic.

## Original six keys

The combined fit lowered mean error **15.24% against the control**,
3.48% against joint refinement and 8.41% against stereo fitting.
It retained most of the stereo improvement at B♭4 and most of the
joint improvement at E6. Together these two notes accounted for 95%
of the net reduction against the control.

| Held-out error | Control | Joint | Stereo | Both |
|---|---:|---:|---:|---:|
| All six keys | 0.51763 | 0.45453 | 0.47902 | **0.43873** |
| B♭4 | 0.60849 | 0.46591 | **0.37916** | 0.38082 |
| E6 | 0.64153 | **0.40416** | 0.63520 | 0.41961 |
| Other four keys | 0.46395 | 0.46428 | 0.46494 | **0.45798** |
| pp | 0.50746 | 0.45470 | 0.49980 | **0.43910** |
| mf | 0.51119 | **0.41474** | 0.46390 | 0.41518 |
| ff | 0.53425 | 0.49415 | 0.47336 | **0.46189** |
| Mono spectrum | 0.52498 | **0.44361** | 0.52983 | 0.46452 |
| Microphone power | 0.51029 | 0.46546 | 0.42822 | **0.41293** |
| Mono attack | 0.43249 | **0.42556** | 0.45022 | 0.44742 |
| Mono sustain | 0.53108 | **0.45175** | 0.53338 | 0.47464 |

On loud B♭4 the combined fit selected one effective wire and bridge
strength 2. Between 427 and 768 ms the fundamental fell 10.74 dB.
The [recorded microphone power](contact-experiments.md#the-loud-b4-swell)
fell 10.11 dB and recorded mono fell 5.58 dB. The control rose 11.82 dB.

The combined fit raised mono attack error by 3.45% overall and
28.11% at C4. A single score hides that tradeoff. The stronger
microphone-power match is what gives the combination its lead over
joint refinement on this panel.

## Fresh keys

| Held-out error | Control | Joint | Stereo | Both |
|---|---:|---:|---:|---:|
| All six keys | 0.55305 | 0.53427 | 0.54731 | **0.53098** |
| Change from control | — | −3.40% | −1.04% | **−3.99%** |
| Improved / tied / worse | — | 11 / 1 / 6 | 10 / 0 / 8 | 14 / 0 / 4 |
| Modal | 0.55770 | 0.53758 | 0.55384 | **0.53738** |
| DWG | 0.54840 | 0.53096 | 0.54078 | **0.52458** |
| pp | 0.55004 | 0.56033 | 0.55009 | **0.54485** |
| mf | 0.51649 | 0.49877 | 0.51364 | **0.48321** |
| ff | 0.59262 | **0.54372** | 0.57819 | 0.56490 |
| Mono spectrum | 0.56458 | **0.53726** | 0.58786 | 0.56324 |
| Microphone power | 0.54152 | 0.53128 | 0.50676 | **0.49873** |
| Mono attack | **0.55336** | 0.55439 | 0.55884 | 0.55958 |
| Mono sustain | 0.57883 | **0.54612** | 0.60486 | 0.57521 |

| Key | Control | Joint | Stereo | Both |
|---|---:|---:|---:|---:|
| E1 | 0.63546 | 0.63745 | 0.61286 | **0.59057** |
| G2 | 0.46178 | **0.42244** | 0.46081 | 0.45531 |
| A3 | 0.59279 | 0.54635 | 0.54398 | **0.53997** |
| G4 | 0.29499 | 0.27690 | **0.26651** | 0.26810 |
| A5 | 0.48024 | **0.45452** | 0.52564 | 0.47928 |
| D7 | 0.85303 | 0.86796 | 0.87403 | **0.85266** |

- **Mechanical refinement transferred.** Joint refinement reduced
  mono sustain error by 5.65% and mono spectral error by 4.84%.
  Its largest gain was on loud A3, where the effective unison changed
  from two wires to one and base loss fell to the search floor. Soft
  predictions worsened by 1.87% as a group.
- **The stereo advantage depended on the measurement.** The combined
  fit cut microphone-power error by 7.90%, mono error by just 0.24%
  and raised mono attack error by 1.12%. Its largest benefit over
  joint refinement came at medium E1 (0.63818 to 0.51323).
  It beat joint refinement on 10 of 18 recordings. Removing E1
  turned a 0.62% advantage into a 1.06% disadvantage.
- **D7 remains difficult.** The combined fit was effectively tied
  with the control over the three dynamics. Soft D7 worsened from
  1.09003 to 1.13199. Loud D7 improved from 0.72397 to 0.68412.
  At soft D7 the combined fit scored 1.23965 in Modal and 1.02432
  in DWG. The scores alone cannot identify the cause.

Omitting one key at a time from the reported mean, with all fits
unchanged, gave improvements of 2.92–5.36% for the combination and
2.43–5.18% for joint refinement. Stereo alone raised error by 0.53%
when A3 was omitted. This checks sensitivity to individual keys.
The six share a board and the two solvers share mechanics, so the
scores are correlated.

## Late contact on E1

The original energy audit stopped 30 ms after nominal impact and
required 10 ms of clearance. The first validation run stopped on E1
with a medium strike followed by a soft one, 125 ms plus 14/16 of a
period later. In a reproduction of that case the last hammer contact
occurred about 22.8 ms after nominal impact. The wire period was about
24.5 ms. The hammer had rebounded, but the audit ended too early to
verify clearance.

When one period exceeds 20 ms, the audit now observes the full
repeated-strike interval through 90 ms after nominal impact. On these
panels that affects only E1. The 10 ms clearance requirement, energy
tolerance, launch times, fitting and isolated-note scores remain
unchanged. A [regression test](../../internal/study/prediction/physical/energy_meter_test.go)
checks that the metered simulation captures the same contacts and
impulse as the full simulation at all three sample rates.

## Verification

On both panels, the independent stereo fit reproduced the combined
run's starting parameters, training scores, board reports and held-out
scores at logged precision. On the fresh panel, each final mechanical
search improved 17 training fits and tied one. All 234 fit and score
rows available before the E1 audit stopped matched the reruns.

The original combined fit and all three validation fits passed **62,208
repeated-strike simulations** in total. Each fit covered 5,184 cases
at each of 48, 96 and 192 kHz. Neither contact nor total energy rose
beyond the 10⁻¹⁰ J tolerance. The largest absolute balance residual
after rounding was below 5.1 × 10⁻¹³ J. Every faster rebound drew
energy from the wires. The new panel uses its own phase offsets,
checked across solvers, first strikes, delay groups, rates and fits.
These are simulation checks. The recorded reference strikes are isolated.

## Reproduce

Run from the repository root with the Iowa Steinway B AIFF directory.
For a split cache, append the central cache directory after the AIFF
directory in each prediction command. The first report command checks
the original controls against the corrected calibration. The second
uses the archived scores. The last one checks the new runs including
their repeated-strike energy balances.

```sh
study=internal/study/prediction
go run ./cmd/studies prediction contact-experiments
go run ./cmd/studies prediction contact-validation
work=$(mktemp -d)
go build -o "$work/prediction" "./$study"
"$work/prediction" -contact-both -steinway "$IOWA_DIR" > "$work/both.csv" 2> "$work/both.log"
for arm in joint stereo both
do
  "$work/prediction" "-contact-$arm" -contact-validation -steinway "$IOWA_DIR" > "$work/fresh-$arm.csv" 2> "$work/fresh-$arm.log"
done
go run ./cmd/studies prediction contact-validation --work "$work"
go test -count=1 "./$study/..."
```

[Comparison script](../../internal/study/prediction/summary/contact.go) ·
[Original combined fit](../../internal/study/prediction/contact-both.log.txt) ·
[Fresh control and joint](../../internal/study/prediction/contact-fresh-joint.log.txt) ·
[Fresh stereo](../../internal/study/prediction/contact-fresh-stereo.log.txt) ·
[Fresh combined fit](../../internal/study/prediction/contact-fresh-both.log.txt)
