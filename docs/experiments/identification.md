# Physical piano · separating excitation, loss and radiation

**20 December 2026 · Keep the joint mechanical reference.** All five
proposals missed the [first campaign's acceptance criteria](../../internal/study/prediction/campaign.md#predeclared-decisions).
The best fit lowered whole-note error by 0.69% on the 24 development
keys. Omitting F7 from scoring turned that gain into a 0.36% loss.
The [first campaign](campaign.md) baseline remains at 0.50256 against
the provisional target of 0.25. No change went into playback.

[Ledger](../../internal/study/prediction/identification/campaign-ledger.csv) ·
[Predictions](../../internal/study/prediction/identification/campaign-scores.csv) ·
[Attack diagnostics](../../internal/study/prediction/identification/early.csv) ·
[Bass measurements](../../internal/study/prediction/identification/bass.csv)

## Steinway B

Each fold withholds an entire nominal dynamic across the keyboard.
All five training procedures use the same starting calibration, including
four shared six-key boards. Development scoring covers 72 recordings in
both Modal and DWG. Eight reserved keys remain excluded from this
campaign. Only the middle dynamic tests interpolation.

| Fit | Whole note | Change in error | Improved keys | Mono attack | Mono sustain | Median decay error |
|---|---:|---:|---:|---:|---:|---:|
| Original joint reference | 0.50256 | — | — | 0.51596 | 0.50140 | 1.56 dB |
| Smooth speed and felt from attack | 0.50463 | +0.41% | 8 | 0.51754 | 0.50833 | 1.65 dB |
| Loss from sustain alone | 0.51450 | +2.38% | 7 | 0.51604 | 0.52199 | 1.53 dB |
| Attack followed by loss | 0.51452 | +2.38% | 6 | 0.51757 | 0.52618 | 1.66 dB |
| Joint search with smooth excitation | **0.49910** | **−0.69%** | 9 | 0.51392 | 0.50535 | 1.48 dB |
| Joint search closer to original voicing | 0.50444 | +0.37% | 9 | 0.51706 | 0.50736 | 1.52 dB |

* **Excitation.** With the string and board parameters fixed, the
  continuous law worsened mono brightness error from 6.68 to 7.09 dB
  and normalized early spectral shape distance from 0.512 to 0.524.
  The law replaces several key-specific choices at once. The result
  cannot isolate the speed exponent or establish a real hammer speed.
* **Loss.** Fitting the relative fall of partials improved median
  broadband decay error slightly, while sustain spectral distance rose
  by 4.1%. Matching the trajectory of a few strong components can still
  leave the total spectrum wrong. The recording measures the combined
  effects of strings, bridge and body. The identified losses remain
  effective model parameters.
* **Joint fit.** The smooth version improved the microphone-power score
  from 0.50432 to 0.49592 but raised mono error from 0.50081 to 0.50229.
  Both solvers improved in aggregate. The withheld soft and loud scores
  fell, while the medium score rose from 0.46342 to 0.46576. F7 and
  B♭4 improved by 0.123 and 0.061 absolute distance respectively.
  The gain failed both the required 1% reduction and the 13-key minimum.

## Does the bass need retuning?

**The comparison gives little support for a wholesale tension change.**
For each of 48 bass predictions (eight keys, three dynamics, two solvers),
measure the signed simulated minus recorded frequency offset of each
spectral peak. Then take the median signed offset of partials 2–8 within
that prediction. The median absolute error over the panel is **0.53 cents**
by that measure and **7.47 cents** using only the fundamental. All 48
upper-partial medians fall within 3 cents. The median within-prediction
absolute deviation across upper partials is 0.61 cents.

For example, the soft A1 Modal prediction is 10.42 cents sharp at the
fundamental and 0.12 cents sharp by the upper-partial median. Retuning
the entire string group from that first measurement could move the
remaining components away from the recording.

The [diagnostic](../../internal/study/prediction/identify_audit_test.go)
uses the same one-second Hann window, zero padding and interpolated peaks
as the original pitch metric. A common inharmonicity coefficient from the
training fit locates the search windows for both signals. It cancels from
the signed difference. A weak peak, beating or a genuine difference in
one component can affect this measurement. It does not establish a
perceptual pitch or the cause of the fundamental mismatch. Tension,
tuning and the original promotion metric stayed fixed.

## Method

The sequence was fixed before measuring the challengers. The later
stages reuse training fits even when the corresponding standalone test
fails. They receive no held scores. Held scores only determine promotion
and stopping. The loop stopped at the fifth consecutive rejection.

1. [Fit excitation](../../internal/study/prediction/identify_attack_test.go)
   using the first two overlapping frames (128 ms). Compare unit-norm
   magnitudes and add 0.01 per dB of absolute error in power fraction
   above 2 kHz, floored at −60 dB. Give both solvers and both microphone
   views equal weight. Across each fold fit three quadratic Bernstein
   curves in normalized MIDI key position for log stiffness, speed
   exponent and rate loss. The launch speed in m/s is
   `4 × (velocity / 127)^exponent`.
   Fix the felt compression exponent at 2.5. Start with median log
   stiffness, linear speed and 0.25 rate loss. Take two coordinate passes
   with the second step halved. Keep all other mechanics and board fixed.
2. [Fit losses](../../internal/study/prediction/identify_decay_test.go)
   from four groups of four stereo-power frames starting 213–853 ms
   after the aligned start. Reject strikes falling more than 30 dB
   overall or 12 dB in any one step. Require at least one usable
   partial out of the first twelve at each training dynamic. All 72
   key-folds qualified. Compare each band's fall from its first group
   in dB, capping each discrepancy at 12 dB. Cross base loss changes
   of 0 and ±0.35 per second with quadratic changes of 0 and ±0.08
   per second per kHz². These are sustained portions by signal screen.
   No independent key-release timestamps are available.
3. Repeat the loss fit after replacing excitation with the smooth law.
4. [Fit mechanics and radiation together](../../internal/study/prediction/identify_joint_test.go).
   For every shared board option, choose the best string-loss setting
   from the original and sequential fits, crossed with local stiffness
   shifts of 0 or ±0.25 octaves. Choose the board minimizing the sum
   of those optimized costs over its six keys. Compare unchanged
   radiation, cutoff changes and two opposite tilts of the eight modal
   weights. Weight mono and stereo-power distance 40% each and mono
   attack 20%. Reuse the dry drives across all seven causal boards.
5. Repeat the joint search starting a quarter of the way from original
   to smooth excitation in log stiffness, rate loss and speed exponent.
   Retain the original compression exponent and halve the proposed
   string-loss changes.

The reference and all five stages passed 2,592 repeat energy checks
in total, at three sample rates with a loud first strike and 125 ms
between impacts. Maximum positive energy excess was below 1.46 × 10⁻¹⁶ J.
No listening tests were performed. The two solvers share mechanics, and
the development keys have already informed earlier studies.

## Independent Disklavier comparison

[Dense scores](../../internal/study/prediction/identification/dense.csv) ·
[Prior source audit](dense-calibration.md)

Refit the same excitation algorithm independently on the MX100A,
using six training levels on each of six keys. Hold MIDI 40 out across
the panel, then repeat for 80. The comparison uses the previous
six-level calibration as its control. Both arms share the same fixed
mechanical and board parameters outside the speed and felt law.
The control reproduced all 24 archived six-level predictions at
reported precision. The new excitation search used 5,328 short renders.
Both configurations passed the repeat screen.

| Held velocity | Brightness error, dB | Early shape distance | Mono attack error | Whole-note error |
|---|---:|---:|---:|---:|
| 40 | 4.46 → 3.85 | 0.298 → 0.298 | 0.367 → 0.364 | 0.843 → 0.848 |
| 80 | 6.44 → 5.06 | 0.364 → 0.373 | 0.385 → 0.390 | 0.812 → 0.825 |
| Both | 5.45 → 4.46 | 0.331 → 0.336 | 0.376 → 0.377 | 0.827 → 0.837 |

Four of six key means improved on brightness. A3 improved from 8.41 to
2.63 dB but A4 worsened from 0.80 to 5.07 dB. The improvement in the
fraction of energy above 2 kHz does not extend to the shape of the
attack as a whole. Rapid decay and unknown key releases limit the
interpretation of the one-second scores. Only the early fit was
tested on this instrument. The Steinway and Disklavier calibrations
share no fitted parameters.

## Decision and next question

Keep the original reference. Preserve upper-partial agreement as a
diagnostic alongside the existing pitch measure. Two campaigns now
show that isolated gains can disappear on the rest of the keyboard.

**[Training versus withheld comparison completed](fit-gap.md).**
All eleven saved procedures had mean training distance above 0.46.
For the reference, 71.7% of the withheld distance overlapped training
errors at the same time and frequency in the same direction. The
comparison leaves both optimization and the physical representation
open for investigation.

## Reproduce

From the repository root, set absolute paths to the Iowa AIFFs and
the extracted [PianoNotesCollection Disk2](dense-calibration.md#reproduce).
The central Iowa directory is optional for a unified source cache.
Use an existing [first campaign](../../internal/study/prediction/campaign.md)
work directory for `base` to reuse its private seeds, or start empty.

```sh
study=internal/study/prediction
export IOWA_DIR=/absolute/path/to/iowa
export IOWA_CENTRAL=/absolute/path/to/central
export PNC_DISK2=/absolute/path/to/Disk2
base=$(mktemp -d "$HOME/.cache/steinway-base.XXXXXXXX")
work=$(mktemp -d "$HOME/.cache/identification.XXXXXXXX")
sh "$study/identification/run.sh" "$base" "$work"
```

The [runner](../../internal/study/prediction/identification/run.sh)
checks the first campaign input and seed digest before running and
keeps separate checkpoints. Reuse both directories to resume. The
five stages including baseline measurement took about 66 seconds
using cached Steinway seeds. Rebuilding the two Disklavier controls
took about 384 seconds. Wall times are machine dependent.

The [summary](../../internal/study/prediction/identification/report.py)
and archive tests use only numerical scores. Run these checks without
source recordings.

```sh
python3 -B internal/study/prediction/identification/report.py
go test -count=1 -run 'Test(CampaignArchive|IdentificationArchive)$' ./internal/study/prediction
```
