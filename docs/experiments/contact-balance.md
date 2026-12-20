# Steinway B · Reciprocal hammer contact

**No contact created energy above the 10⁻¹⁰ J tolerance in 15,552
simulations.** This includes the DWG bass repeats that previously added
energy to both hammer and strings. The solver still allows a hammer to
rebound faster than it arrived.

The test replays the [original energy audit](restrike-energy.md) with
the same [18 frozen key and velocity calibrations](../../internal/study/prediction/physical/contact_reference.go).
It uses the original sample times and the original fitted stiffness,
wire tuning, loss, contact width, mass law, launch speed and board.
Only the research solver changed. No recording or playable asset was
replaced.

## Energy results

Each rate covers 5,184 repeats across six keys, nine ordered velocity
pairs, three timing groups, sixteen offsets and two solvers. Contact
gain is the hammer's kinetic energy change plus work into the wires
over compression and release. A positive value means the contact added
energy. Effective felt loss includes rate and relaxation terms.

| Rate | Previous contact gains | Corrected contact gains | Previous negative felt losses | Corrected negative felt losses | Faster rebounds explained by wire return |
|---|---:|---:|---:|---:|---:|
| 48 kHz | 1,220 | 0 | 15 | 0 | 299 / 299 |
| 96 kHz | 1,216 | 0 | 21 | 0 | 300 / 300 |
| 192 kHz | 1,232 | 0 | 45 | 0 | 301 / 301 |

The largest absolute elastic work over a complete repeat was below
4 × 10⁻¹⁶ J. The independently computed propagation and contact balances
closed within 6 × 10⁻¹³ J after CSV rounding. The largest previous
relative excess was 34.61% of second launch energy for DWG and 1.65%
for Modal at 48 kHz. Neither solver retained a measurable excess.

### The three unexplained rebounds

All three are loud → soft DWG repeats. The table shows the 48 kHz
results in mJ. The offset is measured in sixteenths of a nominal period.

| Key | Group and offset | Previous contact gain | Corrected hammer change | Corrected work into wires | Corrected contact balance |
|---|---|---:|---:|---:|---:|
| E♭2 | 125 ms + 6/16 | +1.343 | −0.320 | −2.049 | −2.369 |
| E2 | 125 ms + 13/16 | +1.133 | +0.598 | −0.598 | 0 |
| E2 | 250 ms + 6/16 | +0.960 | +0.163 | −0.163 | 0 |

E♭2 now loses hammer energy. The two E2 rebounds still gain kinetic
energy, supplied by the strings. Their calibration has zero felt loss.
Of the 287 previous faster rebounds, 286 stayed faster at all three
rates. A1 at 125 ms + 14/16 retained a speed ratio of about 1.80.

## Recording comparison

These are lower-is-better means over 18 held single strikes per solver.
The spectral score averages mono and combined microphone-power error,
using the [original measurement windows](hammer-feedback.md). The
Iowa data used here contain no repeated-strike references.

| Solver | Previous spectrum | Corrected spectrum | Change | Previous attack | Corrected attack |
|---|---:|---:|---:|---:|---:|
| Modal | 0.51324 | 0.51654 | +0.64% | 0.42725 | 0.42755 |
| DWG | 0.52329 | 0.52190 | −0.27% | 0.43834 | 0.43953 |
| Both | 0.51826 | 0.51922 | +0.18% | 0.43280 | 0.43354 |

DWG improved on ten of eighteen held strikes. Modal improved on two.
The largest spectral regression was soft E6 in Modal (+0.03147).
Modal now drives the bridge with the velocity quadrature, changing
phase relative to the old radiation calibration. This comparison
measures all three corrections together and cannot attribute individual
score changes. The recording comparison gives no evidence of an overall
audible improvement. The energy test measures a separate requirement.

## Implementation

- **DWG width.** The [footprint](../../internal/study/prediction/physical/footprint.go)
  distributes force simultaneously across a short section of both
  travelling-wave rails. The same symmetric weights read contact
  velocity. Their sum is one and their squared norm sets instantaneous
  mobility. Adjacent discrete boxes interpolate the requested spatial
  variance. The radius is limited by available delay, reverting to
  point contact when there is no room. Shortening both outer round
  trips by the added section length preserves tuning. Stored energy
  includes the waves inside that section.
- **Felt and hammer.** [The shared solve](../../internal/study/prediction/physical/contact_step.go)
  uses the change in elastic potential divided by the signed change in
  compression. This covers steps that cross the contact boundary.
  The rate term uses relative motion during the same step. A single
  hammer responds to the sum of all wire forces. A Newton update uses
  the diagonal wire mobilities and one shared hammer term, with
  bisection as a fallback. Only felt relaxation is substepped along
  the solved path. Trial evaluations never advance the instrument.
- **Modal.** Each [oscillator](../../internal/study/prediction/physical/bridge3.go)
  advances analytically under constant force during the sample.
  The velocity used for work is the actual projected displacement
  increment divided by the sample duration. Wire damping and bridge
  reflection act on velocity so neither changes the indentation
  instantaneously. Squaring the original amplitude decay factor on the
  velocity coordinate preserves the determinant of the free update.
- The ordinary dry and bridge-coupled paths now use the same contact
  update. The separate moderator strip study and explicit historical
  comparison laws retain their own contact equations. The audit covers
  the single-axis ordinary bridge. It gives no general proof for other
  loads, arbitrary felt parameters or the shipping playback engines.

## Reproduce

Use the [Iowa preparation](../../internal/study/prediction/steinway.md).
With a split cache, append the central directory after the AIFF directory.
The command writes energy measurements to stdout and the input hash
and held recording scores to stderr.

```sh
study=internal/study/prediction
work=$(mktemp -d)
go run ./$study -contact-audit -steinway "$IOWA_DIR" > "$work/energy.csv" 2> "$work/strikes.log"
go run ./cmd/studies prediction energy-summary "$work/energy.csv" --audit "$work/strikes.log"
go test ./$study/... -run 'TestContact|TestFootprint|TestEnergy|TestRestrike|TestFeedback'
```

The [recalibration study](contact-refit.md) checks both solvers and
the repeat sweep in one run. For additional matched impulse and
waveform checks, run the existing Steinway commands with
`-hammer-feedback`, `-restrike` and `-restrike-energy` into separate CSV
files. Supply those matching files when checking the new fit.

```sh
go run ./cmd/studies prediction feedback-summary "$work/feedback.csv" --current
go run ./cmd/studies prediction restrike-summary "$work/repeats.csv" "$work/feedback.csv"
go run ./cmd/studies prediction energy-summary "$work/energy.csv" --repeats "$work/repeats.csv" --feedback "$work/feedback.csv"
```

[Contact tests](../../internal/study/prediction/physical/contact_step_test.go) ·
[Footprint tests](../../internal/study/prediction/physical/footprint_test.go) ·
[Energy tests](../../internal/study/prediction/physical/energy_meter_test.go) ·
[Comparison script](../../internal/study/prediction/summary/energy.go)
