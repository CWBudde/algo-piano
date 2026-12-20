# Steinway B · Joint mechanics and stereo-aware fitting

**Joint refinement reduced held-out error by 12.19%. Stereo-aware
fitting reduced it by 7.46%.** Both removed the spurious late swell on
[loud B♭4](bb4-contact.md). B♭4 and E6 account for the entire net gain
of the joint search. The other four keys changed little as a group.

Use joint refinement as the stronger candidate for validation on fresh
keys. Keep stereo-aware fitting experimental. It improved the
microphone-power match but raised mono attack error, particularly on
C4. These experiments ran independently. The [follow-up
comparison](contact-validation.md) combines the changes and repeats
the comparison on six fresh keys.

## Held-out recordings

Lower error is better. Both solvers share the same fitted parameters
within each experiment. Each predicts the same 18 recordings. The
control reproduced all 36 [archived predictions](../../internal/study/prediction/contact-refit.log.txt)
at logged precision.

| Mean spectral error | Control | Joint refinement | Stereo-aware fit |
|---|---:|---:|---:|
| Modal | 0.51528 | 0.45095 | 0.47637 |
| DWG | 0.51999 | 0.45811 | 0.48167 |
| **Both solvers** | **0.51763** | **0.45453** | **0.47902** |
| pp · 32 | 0.50746 | 0.45470 | 0.49980 |
| mf · 80 | 0.51119 | 0.41474 | 0.46390 |
| ff · 127 | 0.53425 | 0.49415 | 0.47336 |
| Excluding loud B♭4 | 0.50135 | 0.44903 | 0.48440 |
| Excluding all B♭4 | 0.49946 | 0.45226 | 0.49899 |
| Excluding B♭4 and E6 | 0.46395 | 0.46428 | 0.46494 |

Joint refinement improved 11 recordings, tied one and worsened six.
Stereo-aware fitting improved 11 and worsened seven. Median changes
were −0.00858 and −0.00372 respectively. The full-panel mean includes
all 18 recordings. The exclusions above describe concentration of the
gain after inspecting the results.

| Change from control | Joint refinement | Stereo-aware fit |
|---|---:|---:|
| Mono spectrum | −15.50% | +0.92% |
| Combined microphone-power spectrum | −8.79% | −16.08% |
| Mono attack | −1.60% | +4.10% |
| Mono sustain | −14.94% | +0.43% |

### Where the changes matter

| Key | Control | Joint refinement | Stereo-aware fit |
|---|---:|---:|---:|
| A1 | 0.51325 | 0.51775 | 0.52690 |
| E♭2 | 0.47028 | 0.47392 | 0.46972 |
| E2 | 0.49051 | 0.48585 | 0.48916 |
| C4 | 0.38174 | 0.37959 | 0.37400 |
| B♭4 | 0.60849 | 0.46591 | 0.37916 |
| E6 | 0.64153 | 0.40416 | 0.63520 |

- **E6** supplied 62.7% of the joint search's net improvement. The soft
  and medium fits kept three wires, moved the outer offsets from ±0.85
  to ±1.65 cents and increased base loss by 0.875 s⁻¹. Both also
  increased the frequency-dependent loss weight by 0.375. Both base
  loss changes reached the largest increase the search permits in one
  pass. These are fitted combinations. The individual contributions
  were not isolated.
- **B♭4** supplied 99.0% of the stereo fit's net improvement. It helped
  all three dynamics. Joint refinement improved mf and ff but worsened
  pp by 0.03787.
- **C4** illustrates a tradeoff hidden by the overall spectral score.
  The stereo fit reduced combined error by 2.03% while mono attack
  error increased 29.06%. Joint refinement reduced mono attack error
  by 1.92%.

### The loud B♭4 swell

Both experiments selected one effective wire and bridge strength 2.
The control used two wires at ±1.65 cents and the same bridge strength.
The joint fit lowered base loss to its 0.15 s⁻¹ floor. The stereo fit
selected 1.10551 s⁻¹ and also changed the board. An effective wire count
cannot establish how many strings are in the recorded piano.

| Fundamental, relative to the first frame | 427 ms | 768 ms | 939 ms |
|---|---:|---:|---:|
| Recorded mono | −13.76 dB | −19.34 dB | −21.22 dB |
| Recorded microphone power | −14.65 dB | −24.76 dB | −28.75 dB |
| Control | −25.46 dB | −13.64 dB | −14.50 dB |
| Joint refinement | −9.48 dB | −17.90 dB | −22.11 dB |
| Stereo-aware fit | −12.67 dB | −23.92 dB | −29.55 dB |

Between 427 and 768 ms the control rises 11.82 dB. Joint refinement
falls 8.42 dB and the stereo-aware fit falls 11.26 dB. The [same
fundamental band and frame centers](bb4-contact.md#when-does-the-prediction-fail)
are used throughout. Loud B♭4 combined error falls from 0.79451 to
0.54799 with joint refinement and 0.38765 with stereo-aware fitting.

## Verification

Joint refinement reduced mean training error from 0.39573 to 0.35083,
improving 17 fits and tying one. Its held-out mf score improved on all
six keys. At pp, only E6 improved, A1 tied and four keys regressed.
The stereo fit improved five of six pp recordings and two of six ff
recordings. This is a small panel and the average changes do not
establish an audible improvement across the keyboard.

Each experiment passed 5,184 repeated-strike checks at each of 48, 96
and 192 kHz. At every rate, the joint fit had 302 faster rebounds and
the stereo fit had 294. String return supplied the energy in every
case. Neither contact nor total energy increased beyond the 10⁻¹⁰ J
tolerance in any of the 31,104 simulations. The largest absolute
closure residual after CSV rounding was below 4.7 × 10⁻¹³ J.
There are no recorded repeated strikes in this test.

## Method

The [recalibration](contact-refit.md) is the control. Use its six Iowa
Steinway B keys, three nominal dynamics and two physical solvers. Each
fold withholds pp (32), mf (80) or ff (127) across the entire 81-key
stiffness scale and the six-key board. The nominal dynamics are labels.
The absolute hammer speeds and recording gains are unknown.

- **Joint refinement** starts from the complete control fit. With the
  soundboard, hammer, strike position and stiffness fixed, it revisits
  each key's effective wire count, symmetric detuning, bridge strength
  and base loss together. It crosses the existing 36 unison and bridge
  choices with base loss offsets of 0 and ±0.5 s⁻¹, clipped to
  0.15–12 s⁻¹. Two local passes refine base loss and filter weight with
  steps of 0.25 and 0.125. The lag stays fixed. Zero lag disables the
  filter. Only strictly lower training cost displaces the incumbent.
- **Stereo-aware fitting** runs the original search sequence independently.
  Whenever it compares frame spectra, it averages errors against two
  views of each training strike, the mono sum and the square root of
  mean left and right spectral power. Both views get the original
  compression and attack treatment. Pitch estimation, the stiffness
  scale, initial whole-spectrum board estimate and partial decay
  measurements still use mono. The two solvers still predict mono
  audio. This trial changes the training evidence, leaving the number
  of mechanical parameters unchanged.

Both fits use the same normalized first-second [evaluation metric](hammer-feedback.md#reading-velocity).
“Combined” means the mean of mono and microphone-power errors. Attack
and sustain are mono. Each recording gets equal weight after averaging
the two solvers. A smaller score is better. Only mf tests interpolation.
There is one recording per key and dynamic. The comparison excluding
loud B♭4 checks sensitivity to the note that motivated the study. It
does not replace the full result.

## Reproduce

For a split Iowa cache append the central directory after the AIFF
directory on both Go commands. The comparison script also works with
the archived logs alone. Supplying the two fresh energy CSVs adds the
full repeat checks.

```sh
study=internal/study/prediction
work=$(mktemp -d)
go run ./$study -contact-joint -steinway "$IOWA_DIR" > "$work/joint.csv" 2> "$work/joint.log"
go run ./$study -contact-stereo -steinway "$IOWA_DIR" > "$work/stereo.csv" 2> "$work/stereo.log"
go run ./cmd/studies prediction contact-experiments --joint "$work/joint.log" --stereo "$work/stereo.log" --energy "$work/joint.csv" "$work/stereo.csv"
go test -count=1 ./$study/...
```

[Joint search](../../internal/study/prediction/physical/recheck.go) ·
[Stereo training](../../internal/study/prediction/stereo_contact.go) ·
[Comparison](../../internal/study/prediction/summary/contact.go) ·
[Joint measurements](../../internal/study/prediction/contact-joint.log.txt) ·
[Stereo measurements](../../internal/study/prediction/contact-stereo.log.txt)
