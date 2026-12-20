# Steinway B · can the physical model reproduce its training strikes?

**20 December 2026 · Most of the error is already present in training.**
The joint reference averages **0.46972** on strikes used to calibrate it
and **0.50256** when the same recordings are withheld. Even matching
the training average on unseen strikes would leave 87% of the distance
to the provisional 0.25 target. That arithmetic describes these fits.
It sets no lower bound on what the physics can achieve.

[Score archive](../../internal/study/prediction/fit-gap/scores.csv) ·
[Register and partial breakdown](../../internal/study/prediction/fit-gap/bands.csv) ·
[Individual reference keys](../../internal/study/prediction/fit-gap/keys.csv)

## How much does seeing a strike help?

For each of 72 recordings, compare the prediction from the calibration
that omitted its dynamic with the average error from the other two
calibrations, which both used it. Do this separately for Modal and DWG.
A positive gap means the withheld prediction was worse. Lower scores
are better throughout.

| Joint reference | Training | Withheld | Gap |
|---|---:|---:|---:|
| All 24 keys | 0.46972 | 0.50256 | +0.03284 |
| Bass, MIDI 25–46 | 0.50372 | 0.52473 | +0.02100 |
| Middle, 50–76 | 0.36970 | 0.39014 | +0.02044 |
| Treble, 81–101 | 0.59108 | 0.66038 | +0.06930 |
| Soft, pp | 0.46438 | 0.50791 | +0.04353 |
| Medium, mf | 0.46555 | 0.46342 | −0.00213 |
| Loud, ff | 0.47923 | 0.53636 | +0.05713 |
| Modal | 0.46721 | 0.50173 | +0.03452 |
| DWG | 0.47223 | 0.50340 | +0.03117 |

* **Across keys.** Withholding raised error on 21 of 24 key means.
  The median increase was 0.02251. Leaving any single key out of the
  summary gives a gap between 0.02863 and 0.03527. G4 had the lowest
  training mean at 0.27345. The 0.25 goal applies to the overall mean.
* **Across dynamics.** The medium strike is the only interpolation
  test. Its mean gap is small, with cancellations across keys. On C7
  (MIDI 84), medium error increased from 0.448 to 0.616. On C♯5
  (MIDI 73), it fell from 0.358 to 0.184. The soft and loud endpoints
  still warrant attention, especially soft F7 (0.973 to 1.337).
* **Across objectives.** The original final refinement used a
  [balanced mono loss](../../internal/study/prediction/independent.go)
  combining full-resolution and compressed third-octave spectra. That
  loss also shows a modest gap, 0.39615 to 0.42542. Its absolute scale
  differs from the benchmark. The benchmark's mono component alone
  goes from 0.46459 to 0.50081 and microphone power from 0.47485 to
  0.50432.

## Which errors recur?

**71.7% of the withheld distance overlaps training errors in the same
time and frequency bins, with the same direction.** This compares each
training prediction separately with the withheld one, then averages.
It counts only the smaller contribution when both are too strong or
both too weak. This checks whether similar totals conceal different
mistakes. Reusing the same target also repeats any recording artefacts.

| Register and band | Training contribution | Withheld contribution | Share of withheld error in register | Share of reference spectral energy |
|---|---:|---:|---:|---:|
| Bass, partials 9 and higher | 0.20820 | 0.21547 | 41.1% | 22.8% |
| Bass, fundamental | 0.03092 | 0.02728 | 5.2% | 5.0% |
| Middle, first two partials | 0.23161 | 0.24706 | 63.3% | 83.3% |
| Treble, fundamental | 0.42373 | 0.50227 | 76.1% | 85.6% |
| Treble, outside partial bands | 0.15048 | 0.13861 | 21.0% | 13.0% |

**Bass.** The combined ninth and higher partials form the largest
error group on seven of eight keys in both roles. They cover many
partials. About 76% of their withheld contribution comes from bins
where the simulation is weaker than the recording, rising to 82% in
the last window. This supports investigating upper-partial strength
alongside the [earlier pitch check](identification.md#does-the-bass-need-retuning).
It does not establish whether the loss occurs at impact, in the wires,
during radiation or in the observation.

**Treble.** The fundamental dominates the recorded energy too. Its
large absolute contribution alone cannot establish faulty tuning.
For frames starting 213–469 ms, this one band contributes 0.496 in
training and 0.621 withheld. Errors outside the partial bands are
concentrated on D7 and F7, which together account for 86% of that
treble contribution. This category includes legitimate components
outside the search windows, spectral leakage and recording noise.

| Frame starts, ms | Bass, train → held | Middle, train → held | Treble, train → held |
|---|---:|---:|---:|
| 0–43 | 0.586 → 0.596 | 0.360 → 0.367 | 0.558 → 0.570 |
| 85–171 | 0.531 → 0.544 | 0.320 → 0.333 | 0.536 → 0.604 |
| 213–469 | 0.487 → 0.509 | 0.354 → 0.380 | 0.625 → 0.733 |
| 512–896 | 0.491 → 0.516 | 0.397 → 0.419 | 0.590 → 0.644 |

The table includes both microphone views. The original mono-only
attack metric goes from 0.50647 to 0.51596, and mono sustain from
0.46060 to 0.50140. The windows overlap in signal time. Each frame
lasts 85.3 ms.

## Replay loop

The loop exhausted the saved settings from the [first](campaign.md)
and [second](identification.md) campaigns. Each row represents a
procedure across all keys and folds. The common reference runs once.
The two original campaigns each stopped at five rejected proposals.
No new calibration, promotion, listening test or playback change took
place in this diagnostic.

| Existing procedure | Training | Withheld | Gap | Same-direction overlap |
|---|---:|---:|---:|---:|
| Joint reference | 0.46972 | 0.50256 | +0.03284 | 71.7% |
| Launch | 0.46969 | 0.50150 | +0.03181 | 71.0% |
| Mass and stiffness | 0.46143 | 0.50162 | +0.04018 | 69.9% |
| Radiation | 0.46720 | 0.50547 | +0.03827 | 70.0% |
| Felt | 0.46686 | 0.50006 | +0.03319 | 71.9% |
| Damping | 0.46438 | 0.49879 | +0.03441 | 71.7% |
| Smooth excitation | 0.47779 | 0.50463 | +0.02684 | 72.7% |
| Loss | 0.48166 | 0.51450 | +0.03285 | 70.0% |
| Sequential | 0.48964 | 0.51452 | +0.02488 | 71.5% |
| Joint register | 0.46908 | 0.49910 | +0.03003 | 71.5% |
| Joint pooled | 0.46396 | 0.50444 | +0.04048 | 69.8% |

Mass and stiffness gave the lowest training error. Only 0.00095 of
its 0.00829 training improvement carried over to the withheld mean.
The sequential fit had the smallest gap and the highest training
error. Optimizing the gap itself would reward poor fits.

## Method and limitations

The [replay](../../internal/study/prediction/fit_gap_test.go) checks the
input and checkpoint digests, fold order and saved decisions. All
1,584 withheld predictions reproduced both microphone scores and both
mono windows exactly in memory. The 3,168 training renders use the
same signal path. Each fold excludes one nominal dynamic across the
keyboard. Changing folds also changes the companion training strike,
scale estimate and shared panel calibration. The gap cannot isolate a
causal effect of velocity. The two solvers share mechanics, and the
same 72 recordings recur throughout. Eight reserved keys remain closed.

Use the [original benchmark](../../internal/study/prediction/campaign.md#experimental-design)
with per-strike RMS normalization. No absolute gain is inferred. In
each view and frame let r be the reference magnitude vector, y the
simulation and d = y − r. Assign bin j a contribution of
`d[j]² / (‖d‖₂ × max(1, ‖r‖₂))`, zero on an exact match. These
contributions sum to the original distance. Their sizes depend on the
other bins. The archive's `above` column counts the withheld contribution
with positive d, and `energy` is the mean within-frame fraction of
recorded squared magnitude. Weight the four window means by 2, 3, 7
and 10 frames and the register means by 8, 10 and 6 keys.

Use the median fundamental f and median inharmonicity B of each key's
three fits for descriptive labels only. Center partial n at
`f × n × sqrt((1 + B × n²) / (1 + B))`, with half-width
`min(45 Hz, 0.45 × f)`. Group higher partials from H9 up to the
12 kHz analysis limit. Low bass neighbors can leak into one another
at 11.72 Hz bin spacing. Some high treble partials fall beyond the
analysis limit. The group assignments do not affect whole-note scores.

## Follow-up

The [longer multi-start search](multistart.md) reduced the training
mean to 0.41144 and withheld error to 0.47386. The optimizer still
made progress at the largest budget. Pitch accuracy regressed enough
to keep the original reference.

## Reproduce

Run the [archive checks](../../internal/study/prediction/reports/gap.go)
from the repository root without recordings.

```sh
study=internal/study/prediction
go run ./cmd/studies prediction fit-gap
go test -count=1 -run 'Test(FitGapLabels|FitGapDecomposition|CampaignArchive|IdentificationArchive)$' "./$study"
```

For a full replay, set IOWA_DIR and optionally IOWA_CENTRAL as in the
[first campaign](../../internal/study/prediction/campaign.md#reproduce-or-resume).
Set `base` and `second` to absolute paths to the two completed private
campaign directories, each containing rounds 00–05. The first must
also contain the twelve seed files. Use a fresh private output directory.

```sh
out=$(mktemp -d "$HOME/.cache/steinway-gap.XXXXXXXX")
GAP_BASE="$base" GAP_IDENTIFY="$second" FIT_GAP="$out" \
  go test -count=1 -v -run '^TestFitGapLoop$' "./$study"
go run ./cmd/studies prediction fit-gap "$out"
```
