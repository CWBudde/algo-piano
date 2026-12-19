# Does a separate felt strip improve the Meta Upright fit?

The [source audit](bass.md) found a felt-damped upright with a single
take per key and layer. The recordings do not establish whether a strip
was inserted, its placement, or the hammer speeds. This study tests a
specific physical hypothesis about the contact.

## Mechanics

Model a massless elastic strip in series with the existing nonlinear
hammer felt. For a wire carrying force F in a group of n wires, the strip
compresses by

    strip(F) = D × F / (F + 5 N / n)

D is the maximum available compression, distinct from the uncompressed
thickness. A total load of 5 N shared equally brings the strip to half
travel. This assumed load fixes the force scale so only D is fitted. The
strip becomes harder to compress as the available travel runs out.

For positive total indentation, solve for hammer compression x such that
x + strip(hammerForce(x)) equals that indentation. Use 24 bisections
between the indentation less D (clamped at zero) and the full indentation.
Use the same force for the wire and the reaction on the hammer. Advance
hammer history and relaxation only after solving. The existing hammer
handles dissipation. This first strip has no separate hysteresis, inertia,
lateral coupling or variation along the keyboard. Zero travel bypasses the
solve. See [series contact](physical/moderator.go) and [hammer](physical/hammer3.go).

## Matched calibration

Use the [combined protocol](combined.md), including balanced spectral
weighting and the 84-key stiffness constraint. Start both fits at the same
sequential solution. The control has hammer felt alone. For the other fit,
before each of the two key and board passes, choose D from 0.10, 0.25,
0.50 and 1.00 mm using mean training loss over six keys, three velocities
and both solvers. Require nonzero travel in this arm to measure the effect
of inserting the strip. Each calibration uses a single D for the entire
panel at every playing speed. Neither solver receives recorded audio at
prediction time.

Withhold each assigned velocity (32, 56, 80, 127) globally, leaving the
same four validation keys unused. Score the same 24 takes with both
physical solvers. Stratify by velocity and key to check E♭2 at 56 and 80
and to detect costs elsewhere. A change in the signed E♭2 minus E2 error
gap alone can hide a brightness error shared by both keys.

## Reproduction

Use the [pinned recording array](README.md), the original INSPiano WAVs
and FFmpeg. Run from the repository root.

```sh
go run ./internal/study/prediction -moderator "$META_WAV_DIR" "$work/raw.npy" > "$work/moderator.csv" 2> "$work/moderator.log"
```

[Prediction rows](moderator.csv) use the [same fields](independent.md) as
the controls. Standard error shows the training score for each travel in
each pass before the key and board updates.

## Results

The shared strip improved the target brightness on E♭2 at medium speeds,
but the rest of the comparison favors keeping the combined control.
Lower errors are better.

| Mean held-out error | Hammer alone | Hammer plus strip |
| --- | ---: | ---: |
| Mono spectrum | 0.38841 | 0.40207 |
| Modal | 0.38662 | 0.39920 |
| DWG | 0.39021 | 0.40494 |
| Interior velocities | 0.36791 | 0.36771 |
| Extreme velocities | 0.40891 | 0.43644 |
| Excluding E6 | 0.37227 | 0.37466 |
| Stereo power | 0.39930 | 0.41680 |
| Compressed bands | 0.30129 | 0.30603 |
| Absolute attack brightness (dB) | 6.01 | 8.04 |

The strip improved spectral error in 21 of 48 predictions. E6 accounts
for most of the regression, rising from 0.46915 to 0.53915. Excluding
E6 still leaves higher spectral and absolute brightness errors. On E♭2
itself the spectral error rose from 0.35444 to 0.37262 despite the
improvement in the upper band.

The following entries are signed errors in the 2–12 kHz share of attack
energy, relative to the mono recording. Positive means too bright. Both
training passes chose the same D within each fold. The four choices
belong to separate calibrations and do not define a velocity curve.

| Held velocity | D (mm) | E♭2 alone (dB) | E♭2 with strip | E2 alone (dB) | E2 with strip |
| --- | ---: | ---: | ---: | ---: | ---: |
| 32 | 0.10 | +7.88 | +1.91 | −2.98 | −13.39 |
| 56 | 0.25 | +15.18 | +5.55 | +5.96 | −5.20 |
| 80 | 0.10 | +13.46 | +11.58 | +4.73 | +2.58 |
| 127 | 0.25 | +0.50 | −0.04 | +0.40 | −2.75 |
| Mean | | +9.25 | +4.75 | +2.03 | −4.69 |

At 56 and 80, E♭2's average excess fell from 14.32 to 8.56 dB. The
E♭2 minus E2 error gap increased in every fold, averaging 9.44 dB
against 7.23 dB previously. The uniform layer darkens both adjacent
notes. It does not explain the selective loss of E♭2 overtones. The
estimate also includes the response of the refitted board and keys.
This test cannot rule out other felt arrangements or determine whether
the recording used a moderator.

All 48 control rows matched [combined.csv](combined.csv) byte for byte.
All 96 scores were finite and the stiffness bounds held. The [contact
tests](physical/moderator_test.go) cover series balance, equal wire load
sharing, impulse, separation and the response of both solvers.
