# DWG review

Native SetDispersion uses a negative pole parameter in (z⁻¹−a)/(1−az⁻¹).
For negative a the phase delay grows with frequency, giving the opposite
sign to stiff-string stretch. The first physical study disabled dispersion.
Its scorer then used perfectly harmonic coordinates for synthesized DWG
notes even though they were stretched in recordings.

Estimate B from the median recording peaks at each order. Fit a straight
line to squared (frequency/order) versus order²−1 by the median of pair
slopes. Use orders 1 through round(3450/F1), constrained to 4–12. The
intercept smooths fundamental estimates quantized to 1.465 Hz bins. Map the
result to Fk = F1 k sqrt(1+B(k²−1)). The earlier study clipped stretch at
0.00055(k²−1) relative frequency, below measured treble stretch.

Use six real second-order allpasses with identical denominators 1+D u+C u²,
u=(1−z⁻¹)/(1+z⁻¹). Newton iteration sets relative delay at the middle and
upper orders to match stiff-string phase, accounting for DC and loss
filters. The fundamental sets absolute delay, including precise fractional
allpass phase. The DC corner drops from 2 Hz to 0.1 Hz. Isolated impulse
tests with reflection .9999 and zero treble damping at 48 and 44.1 kHz
measure phase advance on 36 notes × 12 modes. Ideal harmonic mean
absolute error against the regression target was 32.22 cents. New means
were 0.375 and 0.395 cents, respectively. Worst errors on orders 1–6 were
1.26 and 0.92 cents. Worst on all orders was 10.42 cents. These are isolated
pitch diagnostics, excluding unison, fitted loss, and errors in the target.

The original bridge coupling fed a correction through one extra sample and
a fractional delay. At high frequencies this can reverse the sign of
damping. The patch reads every incoming unison wave before applying the
weighted bridge and crossfeed terms, and only then propagates the state.
For nonnegative normalized gains g, relative damping subtracts a multiple
of diag(g)−g gᵀ, common damping subtracts a multiple of g gᵀ. Both matrices
are positive semidefinite and sum to diag(g), so with both multipliers in
[0,1] the scattering step cannot increase squared wave energy.

Twenty-second isolated unison impulses at two rates with B=0.0003×2^((MIDI−60)/8)
and bridge/crossfeed .004/.0001 used last-vs-first-second energy <0.2 and
peak <2 as checks. With weak damping (loss .12, treble .0001), 71/72
failed before immediate scattering, none after. With the first study's
damping both passed all 72. The new method also passed all 144 with
Split .7, Fast 8 and Skew 2.3.

The original excitation kernel set amplitudes at an integer harmonic grid
over a rounded period. With stretched treble modes the mapped frequencies
can land a full mode away. For example, at 48 kHz on B5 the sine coefficient
for order ten reaches the tenth stretched resonance at −47.4 dB while
the eleventh reaches it near 0 dB. The new projection uses the actual
stretched frequencies and solves even and odd Gram systems on the centered
sample grid, enforcing zero DC. Isolated unit kernel coefficients with
synthetic stretch and varied phase had maximum complex error 5.41e−8
over all 36 keys, 12 orders and both sample rates. This checks only the
short kernel before convolution with the felt pulse.
