# Running the isolated-note campaign

[Results and decision](../../../docs/experiments/campaign.md) ·
[Ledger](campaign-ledger.csv) · [Per-strike scores](campaign-scores.csv)

## Reproduce or resume

From the repository root with Go, FFmpeg and Python 3 available, use
absolute source paths. Leave IOWA_CENTRAL unset if all recordings live
together. The split cache uses the same convention as the
[Steinway studies](steinway.md).

```sh
export IOWA_DIR=/absolute/path/to/iowa
export IOWA_CENTRAL=/absolute/path/to/central
work=$(mktemp -d "$HOME/.cache/steinway-campaign.XXXXXXXX")
sh internal/study/prediction/campaign.sh "$work"
```

Reuse the **same work directory** after interruption. Keep the private
seeds and checkpoints there. A completed run rechecks the saved rounds
without refitting. Use an empty directory for independent replication.
The script writes CSVs under the work directory. Timings depend on system
load. Check the numerical columns separately. Source recordings, waveforms
and calibration snapshots stay out of version control.

The [seed stage](campaign_test.go) checks the SHA256 of the prepared
77-key mono grid including zeros for skipped keys, serialized as
little-endian float64, 88 × 3 × 96000 samples. Expected value for this run
is `eacd56bec56b0f25507e92bf10951fb1d6924cc6fc9b93bb59dafb77d1e9bf9e`.
Each file represents one panel and fold. The joint fit checks equality
between captured and live mechanics and board before saving. Round
checkpoints include a digest of the development recordings, stereo targets
and seeds. The [loop](campaign_loop_test.go) checks the protocol, reference,
round contents and score summaries before continuing. Use a new work
directory and bump the protocol when changing the model or search.

## Experimental design

* **Development** uses four six-key panels in MIDI order within each panel.
  The first two retain the [joint study](../../../docs/experiments/contact-validation.md)
  panels. Each panel fits one causal board for both solvers and all training
  strikes. The campaign does not yet fit a global soundboard.

| Panel | Keys |
|---|---|
| Original | 33, 39, 40, 60, 70, 88 |
| Earlier validation | 28, 43, 57, 67, 81, 98 |
| Extension 1 | 25, 46, 53, 64, 76, 93 |
| Extension 2 | 31, 50, 62, 73, 84, 101 |

* **Reserved** keys 36, 59, 69 and 86 remain excluded. Additional keys
  30, 52, 78 and 94 were excluded before this run, even from the stiffness
  scale. Those four contributed to earlier historical scale fits. The
  24 development keys are reused to rank families. Independent validation
  remains outstanding.
* **Training** withholds a complete Iowa dynamic (pp, mf or ff assigned
  to 32, 80 and 127) across all keys. Only mf measures interpolation.
  The initial joint calibration uses the original balanced mono objective
  for its final refinement, with smoothed stiffness limits. Subsequent
  [searches](campaign_search_test.go) use the average normalized mono
  and microphone-power distance on both remaining recordings and both
  solvers. Improvements therefore test a refinement procedure including
  its objective. They do not identify the real piano's parameters.
* **Mechanics** retain nonlinear reciprocal contact, the effective unison,
  dispersive and lossy wires, local bridge loading and downstream board.
  Modal and DWG share all fitted parameters. The runtime input is a
  continuous speed law, with no interpolation of recorded spectra.
  The [snapshot](physical/campaign.go) includes no waveforms.
* **Search** starts with a keyboard-wide launch law per fold, testing
  3, 4 and 5 m/s at maximum velocity crossed with powers 0.75, 1 and
  1.25 of normalized MIDI. Joint identification crosses key-local hammer
  mass factors 0.8, 1 and 1.25 with stiffness factors 1/√2, 1 and √2,
  allowing the full 1–64 billion stiffness range. Radiation jointly varies
  the two board cutoffs by factors 0.65, 1 and 1.5, shared per panel.
  Subsequent searches prioritize pitch above 3 cents, then interleave
  sustain, excitation and board hypotheses according to the current
  reference's attack, sustain and decay errors. Each family runs at most
  once. A family always includes the unchanged reference, first on ties.
  This is a bounded search over implemented mechanisms.
* **Scoring** uses 72 withheld recordings, each predicted by both solvers.
  Match each strike's first 200 ms RMS and average relative magnitude
  distance over the first second using 4096-sample Hann frames with a
  2048-sample hop at 48 kHz, below 12 kHz. Give equal weight to mono
  and microphone power. Attack uses the first two mono frames, sustain
  uses mono frames starting at or after 200 ms. The pitch proxy compares
  interpolated peaks near the nominal fundamental (±70 cents rounded
  outward to FFT bins). It can follow different unison components or
  noise. Decay compares changes in broadband mono RMS from 200–400 to
  700–900 ms. Pitch and decay are medians of absolute errors over 144
  predictions. No absolute level score is inferred from normalized data.
* **Energy** checks 127 followed by the target dynamic after 125 ms,
  in both solvers at 48, 96 and 192 kHz. For 432 simulations per round,
  measure the maximum positive excess at the contact and in the combined
  hammer and wire states. The meter also checks conservation independently.
  This screen covers one delay and starting velocity. The full phase and
  delay sweep used for [contact validation](../../../docs/experiments/contact-validation.md)
  is more extensive. RenderUS measures wall time for one second of
  synthesis per strike under parallel load, excluding scoring and audits.
  It cannot establish real-time callback performance.

## Predeclared decisions

The [decision function](campaign_metrics_test.go) requires all of the following.

| Measure | Rule relative to the incumbent |
|---|---|
| Mean whole-note distance | At least 1% lower |
| Key means | At least 13 of 24 better, no increase above the larger of 0.05 absolute or 15% relative |
| Each dynamic and each solver | At most 3% higher |
| Mono, power, attack and sustain separately | At most 2% higher |
| Median pitch and decay errors | Increases at most 0.25 cents and 0.25 dB |
| Maximum artificial energy | At most 10⁻¹⁰ J |

These are provisional engineering limits. A single failure retains the
incumbent for the next round. Stop after five consecutive rejections, at
the development targets (0.25 distance, 3 cents, 3 dB and energy limit)
or at 18 challenger rounds. Two independent investigations use the other
two slots of the 20-investigation budget. Their results cannot promote
Steinway parameters. Reaching the numerical thresholds would trigger
independent validation, gain and continuity checks and listening review.
No playback defaults are changed by the runner.
