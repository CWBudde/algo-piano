# Steinway B · Sympathetic D7 through a passive bridge

**An unstruck D7 rings in both solvers. The shared resistive load
removes too much energy to use in playback.** Its apparent success
at matching the relative level of D7 comes partly from weakening the
struck note. The [six observed components](d7-modes.md) do not emerge.
Keep the isolated joint calibration as the research reference.

## Level and decay

Strike each of the six neighboring keys separately. Measure the strongest
bin from 2,351 to 2,399 Hz relative to the strongest bin from 1,200 to
3,400 Hz in the first 400 ms. For the recording, sum powers from the two
microphones. The model measurement uses the total output of all seven
groups. The decay column compares integrated D7-band power in the next
400 ms with the first 400 ms. All entries average across neighbors and
both solvers, with one recording per key and dynamic.

| Held strike | Trained rate (/s) | D7 level, recorded / model | Mean absolute level error | D7 change, recorded / model |
|---|---:|---:|---:|---:|
| pp | 16 | −37.97 / −37.77 dB | 4.44 dB | −10.32 / −54.34 dB |
| mf | 32 | −37.24 / −34.43 dB | 4.35 dB | −16.80 / −30.61 dB |
| ff | 32 | −34.56 / −35.90 dB | 3.32 dB | −17.91 / −29.93 dB |

The mf and ff comparisons are the most informative. At pp the opening
D7 band on B6 is just 0.98 dB above the recording's late level. In
contrast, even the weakest mf and ff openings exceed that comparison
level by 21.5 and 40.2 dB respectively. The late comparison starts
2.5 seconds after the crop and can include remaining piano sound.

### Why the ratio improves

Use the main peak of the **uncoupled simulation** as a fixed reference.
Going from 8 to 32 per second weakens both the main peak and the
simulated D7 peak. The main peak falls much faster. These are spectral
peaks in a fixed window, with no inference about absolute microphone
sensitivity or hammer speed.

| Held | Rate (/s) | Main peak change | D7 vs uncoupled main | D7 vs current main |
|---|---:|---:|---:|---:|
| mf | 8 | −9.23 dB | −56.41 dB | −47.18 dB |
| mf | 32 | −25.06 dB | −59.49 dB | −34.43 dB |
| ff | 8 | −9.25 dB | −57.96 dB | −48.71 dB |
| ff | 32 | −25.14 dB | −61.04 dB | −35.90 dB |

For mf and ff the local bridge loads alone dissipate an average of
5.2% and 8.0% of work delivered to the wires over the simulated
second. With shared coupling at 32 per second, total bridge dissipation
rises to **84.6% and 85.4%**. The median fraction remaining in D7 or
lost to its internal wire damping is just 0.019% and 0.012%.
That fraction excludes energy D7 returns to the bridge. The
disconnected D7 group is exactly silent. A small off-band contribution
from other groups and window leakage remains in the total spectrum.

### Cost to the whole note

The first-second spectral error averages mono and microphone-power
comparisons after matching the first 200 ms level of each strike.
The regression therefore survives normalization. Each of the 12 mf
and ff neighboring strikes gets worse in each solver.

| Strikes | Local loads only | With coupling | Change |
|---|---:|---:|---:|
| Neighbors, pp | 0.99901 | 0.93889 | −6.02% |
| Neighbors, mf | 0.65412 | 0.94791 | +44.91% |
| Neighbors, ff | 0.60699 | 0.92635 | +52.61% |
| D7 struck directly, mf and ff | 0.70776 | 0.94503 | +33.52% |
| All seven keys, all dynamics | 0.76337 | 0.93878 | +22.98% |

## What actually rings?

The D7 mechanics came from ordinary direct-strike calibration. The
pp fold chose two effective wires at ±3 cents. The mf and ff folds
chose three at ±0.85 cents. No measured resonance was inserted.
The shared resistive link adds no oscillating state of its own.

| Case | D7-band frequencies in Hz |
|---|---|
| Other keys in the recording, mf and ff pooled | 2,366.98, 2,368.30, 2,374.69, 2,377.09, 2,389.68, 2,393.65 |
| Unstruck D7, mf, Modal | 2,375.93, 2,376.85, 2,377.29 |
| Unstruck D7, mf, DWG | 2,375.20, 2,376.06, 2,376.56 |
| Unstruck D7, ff, Modal | 2,375.93, 2,376.85, 2,377.29 |
| Unstruck D7, ff, DWG | 2,375.32, 2,376.17, 2,376.68 |

The model frequency estimator uses the fitted wire count. To check for
additional components independently, form the same 64-sample delay
matrix as in the [recording analysis](d7-modes.md#method-and-reproduction)
from the six narrow-band responses, each normalized separately.
Measure the norm of the singular values beyond the first three as a
fraction of the full norm. At mf and ff the entire simulated output
leaves **less than 0.07%** in both solvers, compared with **52.0% and
43.4%** in the mono recordings. These are matrix residuals. Noise and
leakage contribute. The simulated readout is mono and cannot reproduce
different peak balances in the two microphones.

The prominent fast component in the coupled simulations decays at
about 38 per second, compared with 5.7–10.4 per second for the six
components estimated from the recordings. A useful next test would
separate energy exchange from dissipation using a passive bridge with
mass and compliance. Both the struck-note decay and sympathetic
response should constrain that test. The present result leaves
polarization and frequency-dependent radiation unresolved.

## How the bridge works

The physical solver advances seven string groups together at 48 kHz,
from B6 through F7. Only one hammer moves. Every other group starts
at rest with no damper, hammer force or prescribed drive. All groups
can send energy back through the same bridge. The hammer feels the
return through the existing reciprocal contact solve.

The new link is a shared resistive load. Each key also retains its
fitted one-pole local bridge load. To handle unequal masses, pitches
and wire counts, scale each endpoint by the square root of its
energy coefficient. For modal velocities the coefficient is one
quarter of the wire mass. For a traveling wave it is twice the wire
mass times the detuned wire frequency divided by sample rate.
Project each group's scaled coordinates onto its unit common
direction, accounting for the alternating modal signs. The resulting
seven coordinates form a vector `x` whose squared norm is in joules.

For each key take `dt` equal to one nominal period in DWG or twice
the number of modal coordinates per wire divided by sample rate in
Modal. This approximates the different rates of interaction with
the bridge. Let `w` be the vector of square roots of these times,
normalized to unit length. For coupling rate `g`, a half step is

```text
a = 1 − exp(−g × sum(dt) / 2)
out = x − a × w × (wᵀ x)
energy removed = a × (2 − a) × (wᵀ x)²
```

The same half step before and after the local filters keeps the
scattering reciprocal. Project the correction back and undo the
energy scaling before each reflection. The zero-rate control retains
the local loads with this same normalization. The older isolated DWG
uses a nominal scale across detuned wires. The experiment compares
against its own zero-rate control.

The bridge has no shared resonant storage, travel delay or spatial
variation. The observation sums mean wire outputs across keys and
applies the fitted causal board filter. A separate tap records D7 alone
for diagnosis. The energy ledger ends before these observations.

## Calibration and checks

Use the [joint mechanical procedure](contact-validation.md) on this
seven-key panel. Withhold one dynamic everywhere, including the 81-key
stiffness calculation. Freeze the resulting mechanics and board before
adding the shared load. This isolates coupling but can double-count
loss already implicit in the isolated calibration.

Test rates of zero and powers of two from 0.25 to 64 per second.
Choose one rate across six neighboring keys and both solvers by the
mean absolute error in relative D7 level at the available mf and ff
training dynamics. D7 strikes calibrate its ordinary mechanics but
never select the coupling rate. The held dynamic is excluded. Soft
neighbor recordings can approach the background, so they contribute
only to the held coupling evaluation and the ordinary mechanical fit
when available for training. The recordings motivated this experiment.
There is one take per key and dynamic.

All 900 single strikes passed energy checks. The largest discrepancy
between wire work and final storage plus wire and bridge losses was
1.34 × 10⁻¹⁵ J. Maximum apparent gain from contact was 6.94 × 10⁻¹⁷ J.
Unit tests also cover the disconnected receiver, reciprocal impulse
responses, and sample-by-sample closure with unequal wire impedances,
different modal counts and filter memory. This checks passivity of the
implementation. It does not validate the physical size of the losses.

## Reproduce

The first command summarizes the archived tables with NumPy. The full
run needs FFmpeg, the original Iowa AIFFs and about 900 MiB of scratch
space for diagnostic traces. Append the central cache directory to the
prediction command if the AIFFs are split across caches.

```sh
study=internal/study/prediction
python3 -B "$study/d7_bridge.py"
work=$(mktemp -d)
go build -o "$work/prediction" "./$study"
"$work/prediction" -d7-bridge -steinway "$IOWA_DIR" > "$work/runs.jsonl" 2> "$work/log"
OPENBLAS_NUM_THREADS=1 python3 -B "$study/d7_bridge.py" --work "$work" --iowa "$IOWA_DIR"
go test -count=1 "./$study/..."
(cd "$study" && python3 -B -m unittest test_d7_bridge test_d7_modes)
```

[Bridge](../../internal/study/prediction/physical/sympathetic.go) ·
[Energy tests](../../internal/study/prediction/physical/sympathetic_test.go) ·
[Runner](../../internal/study/prediction/d7_bridge.go) ·
[Analysis](../../internal/study/prediction/d7_bridge.py) ·
[Analysis tests](../../internal/study/prediction/test_d7_bridge.py) ·
[Strike measurements](../../internal/study/prediction/d7-bridge.csv) ·
[Receiver modes](../../internal/study/prediction/d7-bridge-modes.csv)
