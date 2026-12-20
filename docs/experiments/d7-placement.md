# Steinway B · Moving two bridge resonances with the strings held fixed

**Changing the frequencies alone did little for the missing loud
D7 response.** On unseen loud neighbors the D7 peak increased by
0.35 dB against the fixed reference. The struck peak fell by 0.84 dB.
On medium strikes D7 became too loud relative to every struck key.
Mean whole-note error rose 3.03% across all dynamics.

Keep the [uniform pair](d7-pair.md) as the coupled research reference
and leave playback unchanged. These results apply to the sampled
frequencies at fixed masses, Qs and shapes. They cannot establish
that the instrument needs a third resonance.

## Can the pair improve transfer and preserve decay?

Yes, on training strikes, but the improvement has a cost. Across
1,180 placements and 33,040 training simulations, 77 placements
reduced D7 transfer error while preserving or improving average
main-note decay. **All 77 increased training spectral error.**

Each row names the withheld dynamic. The first pair comes from
the [fixed-reference study](d7-level.md). The second minimizes
training transfer error under the decay constraint. Errors in
this table are mean absolute deviations in dB. The counts include
the archived pair in the number tested.

| Withheld | Pairs tested | Improved transfer within decay bound | Frequencies before → after, Hz | Transfer error | Main decay error |
|---|---:|---:|---|---:|---:|
| Soft | 386 | 26 | 2425, 2987.5 → 2256.25, 2356.25 | 3.46 → 2.55 | 4.16 → 4.04 |
| Medium | 406 | 42 | 2612.5, 2925 → 2787.5, 2425 | 8.76 → 1.48 | 5.15 → 4.72 |
| Loud | 388 | 9 | 2200, 1850 → 2212.5, 1862.5 | 8.48 → 8.14 | 2.97 → 2.88 |

### How much does the decay constraint matter?

With loud strikes withheld, only 10 of 388 placements meet the decay
bound, including the original pair. The table shows how the best
available training transfer would change if we accepted more decay
error. The looser bounds describe the same grid. Only the original
rule selected a placement for evaluation on withheld recordings.

| Additional mean decay error allowed | Best transfer error, dB |
|---|---:|
| 0 dB | 8.14 |
| 0.5 dB | 8.14 |
| 1 dB | 4.21 |
| 2 dB | 3.31 |
| 4 dB | 1.89 |
| Unrestricted | 1.82 |

The best transfer alone occurs at 2425 and 2800 Hz. It raises
main decay error from 2.97 to 9.37 dB and training spectral error
from 0.735 to 1.028. These are training results on the loud holdout
split, where only medium neighbors provide transfer targets.

## What carried over to unseen strikes?

Whole-note distance averages the normalized mono and stereo-power
distances over one second. Each dynamic has seven recordings in two
solvers, including direct D7. Lower is better.

| Withheld | Whole-note distance before → after | Main decay error, dB | Absolute pitch error, cents | Improved predictions |
|---|---:|---:|---:|---:|
| Soft | 1.08402 → 1.06722 | 6.34 → 6.19 | 3.77 → 5.74 | 7/14 |
| Medium | 0.71509 → 0.78736 | 6.37 → 5.91 | 3.77 → 8.16 | 4/14 |
| Loud | 0.64482 → 0.66340 | 2.67 → 3.03 | 3.43 → 3.66 | 6/14 |
| All | 0.81465 → 0.83933 | 5.13 → 5.05 | 3.66 → 5.85 | 17/42 |

Modal distance rose from 0.85421 to 0.87875 and DWG from 0.77508
to 0.79991. Average absolute change of the struck peak from
isolation increased from 2.91 to 3.85 dB.

### Loud strikes

Across six neighbors and both solvers, the shortfall in D7 relative
to the struck peak shrank from 11.95 to 10.75 dB. The fixed reference
and the mechanical measurement explain why that gain sounds more
promising than it is.

| Loud neighbors | Before | After | Change |
|---|---:|---:|---:|
| D7 peak error relative to isolated main, signed dB | −11.38 | −11.03 | +0.35 |
| Struck peak relative to isolation, dB | +0.57 | −0.27 | −0.84 |
| D7 net work relative to hammer work, dB | −40.19 | −39.79 | +0.40 |
| D7 decay error, dB | 3.33 | 3.66 | +0.33 |

The D7 peak gained 0.35 dB in Modal and 0.36 dB in DWG. Loud D♭7
illustrates the denominator problem. Its D7 deficit relative to
the struck peak fell from 12.89 to 6.90 dB, but the struck peak
lost 5.63 dB. Loud C7's whole-note distance regressed from 0.530
to 0.687, undoing the [previous recovery](d7-level.md#why-loud-c7-got-worse).

### Medium strikes

The fixed-reference error fell from 5.11 to 2.96 dB and net D7 work
increased by 4.75 dB. However, the D7-to-main ratio overshot the
recording in all 12 predictions. Its mean absolute error rose from
4.23 to 8.73 dB. D7 decay error rose from 4.80 to 8.30 dB.

The large struck-peak loss shifted from E7 to F7. E7 recovered
10.94 dB of main peak level. F7 went from 1.69 to 17.77 dB below
isolation with the first resonance now at 2787.5 Hz. The recorded
F7 main peak is 2820.6 Hz. Its simulated D7-to-main ratio ended
21.13 dB above the recording. Preserving average decay left
substantial freedom to damage an individual key.

## Does the velocity response change?

Compare the same six neighbors from medium to loud within each
calibration. The recordings gain **2.68 dB** in D7-to-main ratio.
Each row includes at least one training dynamic. These differences
diagnose the model's response to playing strength.

| Withheld | D7-to-main change before → after, dB | Net work change before → after, dB |
|---|---:|---:|
| Soft | +2.431 → +2.432 | +2.356 → +2.351 |
| Medium | −0.950 → −0.933 | −0.791 → −0.792 |
| Loud | −0.243 → −0.245 | −0.152 → −0.155 |

Moving the resonances changed the predicted rise by less than
0.02 dB in every split. Only the split trained on both dynamics
comes close to the recorded mean rise.

**Proposed next investigation.** Trace the medium-to-loud change in
the hammer force spectrum, the wave launched toward the bridge and
the first returning wave with the existing calibrations. Compare
the six neighbors individually. This can locate where the velocity
dependence diverges across fits before changing the bridge model.

## Verification

The 252 isolated and fixed-reference control rows matched the
previous study within a scaled tolerance of 10⁻¹². The analysis
reconstructed the grid order, both refinement centers, the training
scores of the original and selected pairs and each selection.
It also checked the frozen mechanical settings on the 126 new
rows. Maximum absolute total and shared bridge energy residuals
were below 2.55 × 10⁻¹⁵ J and 7.50 × 10⁻¹⁶ J respectively.
No listening test was conducted.

## Method

The [mobility study](d7-mobility.md) found weak transfer near D7
with both fitted resonances below the receiver. This experiment
moves only the two resonance frequencies within each training split.
It keeps the [fixed-reference fit](d7-level.md) for all other
parameters, including modal masses, Q, spatial shapes, polarizations,
string tuning and losses, hammer and radiation. At fixed Q the
resonance bandwidth in Hz changes with frequency. The strings remain
coupled to the bridge throughout each strike.

Withhold one dynamic across all seven Iowa Steinway B keys B6–F7.
Modal and DWG share one resonance pair within each split. The search
uses 28 training simulations per pair, covering seven keys at two
dynamics in both solvers. Each withheld dynamic has 14 predictions
from seven distinct recordings. A split is named for the withheld
dynamic.

### Selection rule

1. Measure the main-band decay error and D7 transfer error of the
   archived pair on the training strikes.
2. Keep placements whose mean absolute main-band decay error is no
   larger than that of the archived pair. This constraint applies
   to the average across all 28 strikes. An individual key can regress.
3. Among those, minimize mean absolute D7 transfer error. Retain the
   first placement on a tie, starting with the archived pair.
4. Replay the archived and selected pairs on every dynamic. Score
   the withheld recordings only after choosing the pair. Report
   whole-note distance, pitch, peak change and mechanical work
   separately from selection.

Main decay measures the change in energy between the first two
400 ms windows within 50 Hz of each signal's opening main peak.
Transfer compares the simulated 2351–2399 Hz peak against the
isolated model's main peak, with the recorded D7-to-main ratio as
target. The [fixed denominator](d7-level.md#calibration) prevents
a reduction of the struck peak alone from improving the transfer
score. The recording ratio is insensitive to uniform gain changes
within a take. The band can include sound from other mechanisms.
In-band work measures actual energy delivered to the simulated D7
strings over one second.

Only medium and loud neighboring strikes supply transfer targets.
Direct D7 and soft neighbors near the recording floor still count
toward decay and whole-note scores. The soft holdout has 24 eligible
training simulations. Each of the other holdouts has 12. The search
uses the previous 65536-point FFT and evaluation uses the finer
0.1 Hz grid, both at 48 kHz.

### Frequency grid

Use the full ordered product of 1800–3000 Hz at 100 Hz intervals
plus 2325, 2350, 2375, 2425 and 2450 Hz. Include each mode's own
starting frequency on its axis. Assignments matter because the
masses, Qs and spatial shapes differ. Allow coincident frequencies.
Around the best eligible pair, evaluate a 5 × 5 grid with 25 Hz
spacing. Repeat around the updated choice at 6.25 Hz spacing.
Discard duplicates and points outside the original bounds.
The reported frontier includes sampled placements for which no
other sampled pair improves one training error without worsening
the other. This finite search can miss narrow optima.

## Reproduce

The first analysis uses NumPy and the archived CSV files. Full
replay also requires FFmpeg, the Iowa AIFFs and temporary storage
for the waveform stream. Append the central cache directory after
the Iowa directory if recordings are split.

```sh
study=internal/study/prediction
python3 -B "$study/d7_placement.py"
work=$(mktemp -d)
go build -o "$work/prediction" "./$study"
GOMAXPROCS=9 "$work/prediction" -d7-placement "$study/d7-level.csv" -steinway "$IOWA_DIR" > "$work/runs.jsonl" 2> "$work/log"
OPENBLAS_NUM_THREADS=1 python3 -B "$study/d7_placement.py" --work "$work" --iowa "$IOWA_DIR"
go test -count=1 "./$study/..."
(cd "$study" && python3 -B -m unittest discover -p 'test_d7_*.py')
```

[Frequency search](../../internal/study/prediction/physical/bridge_placement.go) ·
[Search tests](../../internal/study/prediction/physical/bridge_placement_test.go) ·
[Analysis](../../internal/study/prediction/d7_placement.py) ·
[Analysis tests](../../internal/study/prediction/test_d7_placement.py) ·
[Training grid](../../internal/study/prediction/d7-placement-grid.csv) ·
[Selected strikes](../../internal/study/prediction/d7-placement.csv) ·
[Reference strikes](../../internal/study/prediction/d7-level.csv)
