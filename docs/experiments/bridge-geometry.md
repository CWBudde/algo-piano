# Does a radiating soundboard predict the Steinway B recordings?

**20 December 2026.** A vibrating surface accounts for two effects
that a bridge coordinate alone misses. Different parts of the board
are at different distances from the two microphones, and motion in
opposite directions can cancel in the air. The model recovers a dip
near 116 Hz when given the geometry, resonances and nodal counts
of the instrument in that experiment.

On the Steinway B the clearest improvement came from using the
pressure estimate only **below 200 Hz**. Across three placements
of the resonances, the average error on omitted positions fell by
**1.20%** with the same number of fitted gains. Extending the same
calculation to 1,477 Hz worsened the original-grid result. This
remains an exploratory comparison. Playback stays unchanged.

[Acoustic model](../../internal/study/prediction/geometry_pressure_test.go) ·
[Fitting](../../internal/study/prediction/geometry_transfer_test.go) ·
[Measurements](../../internal/study/prediction/geometry_transfer.csv) ·
[Earlier controls](bridge-position.md)

## What can we infer about microphone position?

[University of Iowa recording notes](https://theremin.music.uiowa.edu/MISpiano.html)
place two Neumann KM 84 microphones eight inches above the middle
of the bass and treble strings. They identify a non-anechoic room.
The [Model B specification](https://www.steinway.com/pianos/steinway/grand/model-b)
gives the outer dimensions of 148 × 211 cm and a longest speaking
length of about 151 cm. Neither source fixes the shape of the
radiating surface, the directions of the microphones or their exact
positions above the board. The following explicit assumptions keep
the projection reproducible.

* Use a 136 cm wide, 165 cm long panel. Starting 75 cm from the
  front, taper the right side linearly to a width of 70 cm at
  the tail. The resulting area is 1.947 m².
* Scale the [concert grand bridge positions](bridge-evidence.md)
  laterally from 165 to 136 cm. Add the [Model B speaking-length
  estimate](steinway-scale.md) to a front termination 6 cm from
  the front. This neglects string angles. The E2–F2 bridge jump
  is 54 cm and all 88 positions are inside the assumed panel.
* Place a microphone above the midpoint of each of the strings
  represented by MIDI 31 and 75. Assume front pins spaced by
  14 mm per key and a 45 mm gap from strings to board. The resulting
  horizontal coordinates from the front left are (34.3, 70.2) and
  (81.0, 20.6) cm, both 24.82 cm above the panel. Use equal
  omnidirectional receivers. Ignore the lid and reflections.

## Comparison protocol

Repeat the [previous spatial holdout](bridge-position.md#what-is-held-out)
on the 144-proposal factory layout. The 24 development keys and the
Modal and DWG string outputs stay fixed across all comparisons.
For each of three held dynamics, reset the extra radiation gains to
zero. Fit only the remaining two dynamics with 92 projected Adam
steps, a ±3 limit and the same 0.00002 penalty on the mean squared
norm of the gain vectors. Use 80 logarithmically spaced resonances
with bandwidths of at least two local spacings.

**Full** predicts a new dynamic at all the positions used in that
fit. **Omitted** also withholds every third position from the gain
fit, rotating the offset to cover all positions. Each score averages
144 one-second predictions, with equal weight on mono and stereo-power
normalized spectral distances. Lower is better. Key wins count
improvements over the matching uniform control on the mean of six
omitted predictions for that key. The common eight-mode filter and
the prior mechanical calibration already used training strikes from
all 24 positions. These tests isolate the additional radiation gains.
They leave all eight reserved keys closed.

## How localized is the source?

Fit two signed coefficients per resonance, one for each receiver.
At each key take a convex combination, with weights proportional
to the estimated pressure amplitudes. Both synthesis and fitting
use the combined coefficients. This gives one signal and does not
attempt to resynthesize the stereo image.

The **point** control assumes pressure proportional to inverse
distance from the landing to the receiver. The **patch** control
distributes energy over the panel and adds contributions in power.
For landing b and receiver i the amplitude is proportional to

```
Aᵢ(b) = sqrt(∫ exp(−1.5 |q−b|) / rᵢ(q)² dS(q))
```

Here q is the position on the panel, rᵢ is three-dimensional distance
and all lengths are in metres. The energy falloff of 1.5 per metre
is a midpoint of the [high frequency estimates](bridge-evidence.md)
for a different grand. Applying this approximation at every frequency
is a control. The share of the bass receiver ranges from 26.0% to
68.0% in the point model and from 44.8% to 58.1% with the patch.
The integration itself therefore weakens the spatial contrast.

[Measured pressure maps](measured-board.md) suggest that position
matters more at high frequencies. To test that idea, retain the
mean coefficient and multiply the difference by
`tanh(ln(3) f / (2 f₀))` during both fitting and prediction.
The [two-point smoother](../../internal/study/prediction/radiation/flexural.go)
implements this exactly. The contrast reaches half strength at f₀.
Use either the 1,477 Hz predicted rib transition for the Model B
or 3 kHz where the measured falloff estimate becomes applicable.

| Response | Extra gains | Full | Omitted | Key wins | Omitted except F3 |
|---|---:|---:|---:|---:|---:|
| Uniform | 80 | 0.44749 | 0.50696 | — | 0.49381 |
| Point | 160 | 0.44465 | 0.51348 | 11 | 0.49975 |
| Patch | 160 | 0.44599 | 0.50636 | 12 | 0.49310 |
| Patch, half contrast at 1,477 Hz | 160 | 0.44736 | 0.50652 | 13 | 0.49334 |
| Patch, half contrast at 3 kHz | 160 | 0.44747 | 0.50671 | 15 | 0.49354 |

At the original frequency placement, the patch improves omitted
prediction over the point control. The small gain over a uniform
field depends on C♯5, which improves by 0.0274. Removing that key
leaves a 0.00056 mean penalty across the other 23. Making
the patch contrast frequency dependent at 1,477 Hz improves all
three offset means at this placement. Their values move from
0.56713, 0.50656 and 0.44721 to 0.56695, 0.50589 and 0.44671.
The improvement over uniform persists without C♯5 but averages
only 0.00025 on the remaining keys. The 3 kHz setting improves
more keys and has an even smaller mean effect. Neither result
establishes an audible difference.

Move the added resonance frequencies together by one third of
a log spacing and refit the patch. The comparison uses the matching
[uniform runs](bridge-spatial.md) with the same shift.

| Shift | Uniform full | Patch full | Uniform omitted | Patch omitted | Key wins |
|---|---:|---:|---:|---:|---:|
| −⅓ | 0.44635 | 0.44468 | 0.50453 | 0.50377 | 12 |
| 0 | 0.44749 | 0.44599 | 0.50696 | 0.50636 | 12 |
| +⅓ | 0.44747 | 0.44633 | 0.51143 | 0.51061 | 9 |
| Mean | 0.44710 | 0.44567 | 0.50764 | 0.50691 | 11 |

The patch beats uniform on mean error at each frequency placement.
Across the three placements the omitted improvement is only 0.14%.
The median per-key spread across grids increases from 0.01604 to
0.01697. C♯5 accounts for more than the entire gain on average,
improving by 0.02576. The other 23 keys regress by 0.00036.
These are sensitivity checks on the same recordings.

## Does phase cancellation help?

Keep the same 80 broad acoustic resonances. Introduce a separate
calculation of what each microphone would receive from a unit
bridge force on the panel. For the input admittance use the 80
low-frequency modes, damping and masses of the [passive
plate approximation](bridge-mobility.md). The transverse coordinate
now follows the tapered panel width B(y). The approximate shapes are

```
φⱼ(x,y) = 2 sin(mⱼ π x/B(y)) sin(nⱼ π y/1.65)
```

These functions vanish around the edge. They are trial shapes, with
no measurement of their nodes on the recorded instrument. The
taper also means that their orthogonality and mass normalization on
a rectangle are approximate here. Under a harmonic force with
positive exponential time convention use

```
Vⱼ(b) = φⱼ(b) iω / [Mⱼ (ωⱼ² − ω² + 2iσⱼω)]
Pᵢⱼ(b) ∝ iω Vⱼ(b) ∫ φⱼ(q) exp(−iω rᵢ(q)/343) / rᵢ(q) dS(q)
```

The [Rayleigh integral](https://www.frontiersin.org/journals/physics/articles/10.3389/fphy.2022.1072230/full)
assumes a planar source in a rigid baffle. Add the complex
pressures across modes before taking squared magnitude. Sum
over both receivers and nine log-spaced frequency samples spanning
one grid spacing either side of the resonance. Divide that energy by
its maximum over all 77 integer positions between MIDI 25 and 101.
Take the square root to form a fixed multiplier for one fitted
coefficient per resonance. No measurements at the 77 positions
are needed for this normalization. Use a multiplier of one at and
above 1,477 Hz where this plate approximation becomes unreliable.

This method preserves cancellations in the amplitude calculation.
It discards the resulting absolute phase and level. The multiplier
also changes the effective gain limits and gradient scales. These
calculations observe the simulated bridge force and never feed
motion back to the strings.

We tested three changes after constructing that projection.

* Replace the first, third and fifth frequency estimates by 76,
  106 and 149 Hz, the [tracked frequencies on Plath’s tuned
  concert grand](bridge-evidence.md). This changes 122.25 and
  155.62 Hz to 106 and 149 Hz, leaving 76 Hz unchanged. Keep 1.2%
  damping and the same masses. The assignment to mode indices is
  hypothetical.
* Add power across modes independently. This removes interference
  between modes while retaining cancellation within each mode.
* Restrict the coherent projection to resonances below 200 Hz, the
  band covered by the independent radiation measurements.

| Response | Full | Omitted | Key wins | Omitted except F3 |
|---|---:|---:|---:|---:|
| Uniform | 0.44749 | 0.50696 | — | 0.49381 |
| Conductance from earlier study | 0.45072 | 0.54768 | 5 | 0.53252 |
| Rayleigh pressure | 0.44359 | 0.51090 | 12 | 0.49827 |
| With tracked frequencies | 0.44265 | 0.51578 | 9 | 0.50102 |
| Independent mode powers | 0.44372 | 0.51108 | 14 | 0.49697 |
| Coherent below 200 Hz | 0.44601 | 0.50049 | 16 | 0.48906 |

The Rayleigh estimate moves closer to uniform than the previous
conductance test. Several things changed together, including panel
geometry and the high frequency cutoff. Replacing two frequencies
improves prediction at calibrated positions but raises omitted error
in every omission group relative to uniform. Keeping the
phase between modes improves the mean by only 0.00018 over the
independent-power calculation. Thirteen keys improve, with F3
gaining 0.0342. Across the 23 other keys, mean error rises by
0.00130.

### Limiting the geometry to the lowest resonances

At the original placement the coherent calculation below 200 Hz
reduces omitted error by 1.28% relative to uniform. It improves
16 key means and both solvers. Excluding the biggest improvement,
F3, still gives a 0.00476 mean gain. However, the last of the three
omission groups worsens by 0.00305 and E2 alone worsens by 0.0382.

Repeat the low-band comparison with the same two shifts as for
the patch. Apply the cutoff to the center of each resonance.
There are 17 affected coefficients for the lower and original
placements and 16 for the higher placement. The nine frequencies
used for averaging can straddle 200 Hz. This experiment retains
the original 80 fitted gains throughout.

| Shift | Uniform full | Low band full | Uniform omitted | Low band omitted | Key wins |
|---|---:|---:|---:|---:|---:|
| −⅓ | 0.44635 | 0.44413 | 0.50453 | 0.50049 | 15 |
| 0 | 0.44749 | 0.44601 | 0.50696 | 0.50049 | 16 |
| +⅓ | 0.44747 | 0.44416 | 0.51143 | 0.50372 | 17 |
| Mean | 0.44710 | 0.44477 | 0.50764 | 0.50157 | 16 |

The average improves at every placement. Across placements
the median per-key spread falls from 0.01604 to 0.00998. Modal
improves by 0.00618 and DWG by 0.00597. The gains at the three
dynamics are 0.00026, 0.00769 and 0.01028, so the softest strikes
benefit very little. Their mean actually worsens by 0.00497 at
the downward placement.

A1 and F3 improve by 0.04525 and 0.04148. Even after excluding A1,
the largest gain, mean error falls by 0.00437. E2, at the end of
the bass bridge, regresses at every placement, by 0.03632 on
average. The three omission groups change by −0.01255, −0.00692
and +0.00125. The final group contains E2.

These shifts were tested after seeing the original result. They
probe sensitivity to resonance placement on the same recordings.
The low-band projection merits further evaluation against the
uniform control. The evidence leaves open whether the advantage
comes from the pressure calculation, the implied restriction on
local gains or the particular bridge geometry. The true nodes
and the E2 crossover remain uncertain.

## Independent radiation check

Drive the approximate board at C♯4 with unit force. For equal-area
cells of area A, normal velocities v and acoustic wavenumber k,
integrate the squared far-field pressure over the upper hemisphere.
For pairs of cells on the plane the angular average of the relative
phase factor is sinc(kd), with d their separation and sinc(0) = 1.

```
β = |Σ vᵢ| / Σ |vᵢ|
R = k² A / (2π) × Σᵢⱼ Re(vᵢ conj(vⱼ)) sinc(k dᵢⱼ) / Σ |vᵢ|²
```

β measures how much net motion remains after summing the complex
velocities. R compares radiated power to the reference power at
the same mean squared velocity. Our peak-phasor factors of one
half cancel in the ratio. Compare trends with [Suzuki’s
measurements](measured-board.md), allowing for the ambiguity of
peak versus RMS normalization there. Suzuki measured another
instrument without the iron plate and strings. The frequencies and
drive positions cannot be assumed to correspond exactly.

| Hz | Measured β | Model β | Measured R | Model R | Model R with tracked frequencies |
|---:|---:|---:|---:|---:|---:|
| 107 | 0.58 | 0.73 | 0.24 | 0.34 | 0.13 |
| 116 | 0.14 | 0.69 | 0.01 | 0.35 | 0.39 |
| 128 | 0.47 | 0.55 | 0.14 | 0.25 | 0.28 |
| 136 | 0.23 | 0.38 | 0.06 | 0.09 | 0.08 |
| 147 | 0.59 | 0.08 | 0.17 | 0.07 | 0.07 |
| 168 | 0.79 | 0.33 | 0.58 | 0.24 | 0.23 |
| 192 | 0.62 | 0.13 | 0.40 | 0.08 | 0.08 |

The model can produce strong cancellation, but predicts it around
147 Hz where the measured board radiated more effectively than at
116 Hz. Replacing frequencies alone misses this reversal. This
comparison illustrates the uncertainty in transferring mode shapes
between instruments. It cannot establish the cancellation frequency
of the recorded Model B.

### What changes with the measured board’s own geometry?

The [second calculation](../../internal/study/prediction/geometry_suzuki_test.go)
uses Suzuki’s own 139 × 124 cm outline from Fig. 4, with a drive
at (62, 51) cm. Trace the left and right limits as linear segments
and scale the lateral sine across the local width. Use the seven
measured frequencies, plotted loss factors and nodal line counts
from [Figs. 6–12](measured-board.md). The first loss factor follows
the figure, 0.028. Divide by the integrated squared shape for uniform
mass per area. This assumes sinusoidal lobes and approximates the
mixed rim mode at 85.3 Hz by the same lobe counts as the 76.5 Hz
board mode. The measurements do not supply a complex velocity
matrix for the synthesis. We use this calculation only to test
the radiation estimate.

| Hz | Measured β | Predicted β | Measured R | Predicted R |
|---:|---:|---:|---:|---:|
| 107 | 0.58 | 0.46 | 0.24 | 0.11 |
| 116 | 0.14 | 0.09 | 0.01 | 0.06 |
| 128 | 0.47 | 0.50 | 0.14 | 0.15 |
| 136 | 0.23 | 0.35 | 0.06 | 0.05 |
| 147 | 0.59 | 0.07 | 0.17 | 0.02 |
| 168 | 0.79 | 0.12 | 0.58 | 0.10 |
| 192 | 0.62 | 0.07 | 0.40 | 0.07 |

At 116 Hz this calculation recovers the dip in both measures between
107 and 128 Hz. Omitting the mixed rim mode gives β = 0.085 and
R = 0.056 at 116 Hz, so the approximate duplication of that shape
does little to explain the result. The increase at 168 Hz is still
missing. Those seven shapes neglect asymmetric lobe amplitudes,
rim motion and the contribution of modes beyond the measured band.
The location and depth of a cancellation depend on how much the
drive excites each moving region. The comparison uses measurements
of the same board and gives no independent estimate
of transfer to the Steinway.

## Reproduction

The [geometry tests](../../internal/study/prediction/geometry_checks_test.go)
check the panel, agreement of the two orders of pressure integration,
single-mode interference and convergence. Doubling each dimension
of the 48 × 48 quadrature changed normalized factors by less than
0.0012 on the eight tested frequencies below the cutoff. The
[efficiency check](../../internal/study/prediction/geometry_efficiency_test.go)
compares in-phase and opposite-phase pairs against their analytical
solutions. The [archive test](../../internal/study/prediction/geometry_archive_test.go)
verifies all 1,728 pairs and computes the comparisons.

```sh
study=internal/study/prediction
go test -count=1 -v -run '^TestGeometry(Surface|Integration|Pressure|Efficiency|Suzuki|Archive)$' "./$study"
```

To repeat the fits, use the same three private inputs and fresh
directory as in the [previous study](bridge-position.md#reproduction).
Set `work` to that directory’s absolute path. The last command checks
all twelve numerical files against the combined archive.

```sh
CGO_ENABLED=0 go test -c -o "$work/geometry.test" "./$study"
FIELD_RUN="$work" GOMAXPROCS=36 GOMEMLIMIT=42GiB GOGC=120 \
    "$work/geometry.test" -test.v -test.timeout=1h -test.run='^TestGeometryTransfer$'
GEOMETRY_CHECK="$work" go test -count=1 -v -run '^TestGeometryArchive$' "./$study"
```
