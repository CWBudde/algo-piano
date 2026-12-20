# Steinway B · Hammer spectrum and first return near D7

**The simulated change with velocity is already visible in the hammer
force spectrum.** When loud strikes were withheld, going from medium
to loud increased the recorded D7 peak relative to the struck peak by
2.68 dB. The simulation lost 0.24 dB. The corresponding change in
hammer force energy around those two frequencies was −0.23 dB, with
a mean absolute difference from the simulated acoustic change of
0.020 dB across the six keys and two solvers.

This supports moving the investigation to joint identification of
excitation and string parameters. The force comes from a two-way
collision, so reflected motion can already influence the force.
The measurements cannot identify a fault in the felt law alone or
establish how much of the recorded peak belongs to an unstruck string.
The previous finding of [different absolute transfer between bridge
fits](d7-mobility.md) still stands. This study concerns **changes with
playing strength inside each fit**.

## Where the change occurs

Each number is a mean medium-to-loud change in dB. Force, launch,
first return and full port midpoint in the first table use the D7
band divided by net hammer work. The first return is read back under
the hammer. The full midpoint includes all reflections.

| Withheld | Force | Launch | First return | Full midpoint | Force D7/main | Model D7/main | Recorded D7/main |
|---|---:|---:|---:|---:|---:|---:|---:|
| Soft | +2.33 | +2.33 | +2.33 | +2.36 | +2.38 | +2.43 | +2.68 |
| Medium | −0.79 | −0.79 | −0.79 | −0.79 | −0.93 | −0.95 | +2.68 |
| Loud | −0.15 | −0.15 | −0.15 | −0.18 | −0.23 | −0.24 | +2.68 |

Across the 36 within-fit comparisons, launch differs from the force
change by at most 0.014 dB, the first reflected signal at the bridge
by 0.012 dB, the first return at contact by 0.025 dB and the full
midpoint by 0.223 dB. Within a fixed, linear propagation path a
similar change in a narrow frequency band is expected. Both solvers
show the same broad pattern. For the loud holdout the projected
midpoint changes by −0.11 dB in Modal and −0.24 dB in DWG.

Every simulated strike has one continuous force pulse. Holding out
loud strikes, contact shortens on average by 0.071 ms as playing
strength rises. D7-band force energy grows by 3.70 dB relative to
squared impulse, which itself grows by 3.92 dB. Net hammer work grows
by 7.77 dB. This gives 3.70 + 3.92 − 7.77 ≈ −0.15 dB. The main-band
force grows slightly faster than work (+0.08 dB relative to work).
Dividing D7 force energy by main-band force energy instead eliminates
the work normalization and yields nearly the same change as the
simulated acoustic ratio. MainDB uses a 49-bin band centered on the
nearest integer Hz to the calibrated struck string frequency.

## Six neighbors

Medium-to-loud changes in dB, averaged across solvers. The first four
measurements use the loud holdout. The last three model columns show
the acoustic D7/main change for each calibration.

| Key | Force/work | Launch/work | First return/work | Force D7/main | Model loud held | Model medium held | Model soft held | Recorded |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| B6 | +0.35 | +0.35 | +0.35 | +0.22 | +0.18 | −2.02 | +6.41 | +4.11 |
| C7 | +1.41 | +1.41 | +1.41 | +1.32 | +1.36 | +1.17 | +4.54 | +6.91 |
| D♭7 | +1.07 | +1.07 | +1.07 | +1.03 | +1.00 | +0.86 | +0.40 | +1.51 |
| E♭7 | −0.60 | −0.60 | −0.60 | −0.65 | −0.65 | −0.91 | −0.59 | +1.40 |
| E7 | −1.28 | −1.28 | −1.27 | −1.35 | −1.36 | −1.81 | −2.21 | +2.47 |
| F7 | −1.88 | −1.88 | −1.87 | −1.99 | −2.00 | −2.99 | +6.04 | −0.32 |

Only the soft holdout used both medium and loud recordings for
training. Its favorable mean hides a reversal at F7 and E7.
For instance, on F7 net work rises by 3.65 dB in that calibration
against 8.29 dB with loud withheld. Effective wire count also changes
from two to three. Several fitted properties vary together, so these
differences cannot establish causation.

## Verification

The 72 replays reproduce archived stage 6 energies and scores. The
maximum absolute residual in reconstructed wire velocity was below
6 × 10⁻¹⁵ m/s and in net hammer work below 1.5 × 10⁻¹⁷ J. Integrated
force agrees with the hammer momentum change. The full midpoint agrees
with the mobility archive within 10⁻¹⁰ dB. No listening test, new
calibration choice or playback change was made.

## What the probe measures

The [bridge sweep](d7-placement.md) left the medium-to-loud response
nearly unchanged. Here we replay the **original stage 6** settings from
the [fixed-reference fit](d7-level.md), never the sweep winners. The
six struck neighbors exclude D7. Three calibrations × six keys ×
two dynamics × two solvers give 72 simulations of 12 recorded strikes.
Only 24 simulations predict a withheld dynamic. Each medium-to-loud
difference uses at least one training strike. These are diagnostics.

The [probe](../../internal/study/prediction/physical/bridge_excitation.go)
reads the actual force on each wire from the running nonlinear simulation.
With that force history fixed, the remaining mechanical system is linear.
This permits separating propagation paths without modifying the strike.

1. Drive a copy of the active wires with the recorded force history.
   Set each wire's outgoing bridge coordinate to zero at every step.
   The incident signal now contains the direct launch and the short-end
   reflection, with no second trip through the bridge.
2. Scatter this incident signal through a fresh copy of the same
   two-resonance bridge with both polarizations and every local load.
   Keep the other incident signals at zero. The bridge has memory, so
   the first reflected signal can outlast the force pulse.
3. Feed the primary reflection into a second copy of the wires with
   no force and block subsequent passes at the same cut. Read velocity
   averaged over the hammer footprint and wires. This is the first
   return at contact. Repeat with the actual outgoing history for all
   returns. Sum direct and all-return velocities per wire and check
   against the original contact velocity at every sample.
4. Measure the actual projected port midpoint with all feedback active
   and check it against the earlier [mobility study](d7-mobility.md).

DWG exposes the bridgeward travelling wave and applies the sign change,
dispersion and propagation delay on the way back. Modal has no literal
travelling wave. Its cut zeros the alternating signed sum of modal
velocities on each wire, leaving orthogonal motion unchanged. Its first
return is the response to one pass through this projection. No arrival
time or physical path length is inferred for Modal.

For each signal we sum squared one-second DFT magnitudes over 2351–2399 Hz
and multiply by 2/48000. The force is summed across wires. Incident and
reflected coordinates use the bridge projection of the two axes.
FirstMidDB uses their coherent midpoint. FlowDB uses the actual midpoint
after all returns. Divide by the strike's net hammer work before taking
10 log₁₀. Absolute levels have different units, so compare only changes
in dB within the same signal. ShapeDB instead measures mean squared force
magnitude in the band relative to squared DC magnitude, separating pulse
shape from impulse. The recording comparison uses the D7-to-struck
acoustic peak ratio from the earlier study, a different observable.

## Reproduce

From the repository root with the Iowa Steinway B source. Omit the
central path for a single source directory. Use a fresh work directory.
The last analysis command without arguments rechecks the archived
[measurements](../../internal/study/prediction/d7-excitation.csv) alone.

```sh
study=internal/study/prediction
work=$(mktemp -d)
go build -o "$work/prediction" "./$study"
"$work/prediction" -d7-excitation "$study/d7-level.csv" -steinway "$IOWA_DIR" "$CENTRAL" > "$work/runs.jsonl" 2> "$work/log"
go run ./cmd/studies prediction d7-excitation --work "$work"
go run ./cmd/studies prediction d7-excitation
go test -count=1 -run 'TestExcitation|TestMobility' "./$study/physical"
go test ./internal/study/prediction/d7report
```
