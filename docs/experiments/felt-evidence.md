# What do very soft strikes tell us about piano felt?

**20 December 2026.** The measurements support testing a force that
depends on both indentation and its history. They leave the shallowest
part of the force curve unresolved. In particular, we have no measured
minimum stiffness or minimum impact speed for the Iowa Steinway B.

[Launch study](hammer-launch.md) · [Calculation](../../internal/study/prediction/felt_evidence.py)

## What was measured near 0.1 m/s?

The [single-key action study](launch-evidence.md#how-much-speed-remains-at-contact)
gives us hammer acceleration at 20 kHz. Before estimating pulse widths,
check the measurement range. [Fioretti et al., §3](https://dafx.de/paper-archive/2025/DAFx25_paper_38.pdf#page=3)
identify a 5 g PCB 356A32. The [manufacturer's specification](https://www.pcb.com/contentstore/docs/pcb_corporate/vibration/products/manuals/356a32.pdf#page=11)
gives ±491 m/s² peak and 10.2 mV per m/s². The paper gives 10.2 mV per
g. The CSV headers give m/s². We kept the published data in those units.

**61 of 79 detected pulses exceed the nominal range** on the hammer Y
channel within 5 ms either side of the peak. This flags a calibration or
range question. It does not prove clipping. The earlier speed estimates
integrate motion *before* a 50 m/s² crossing and do not require the peak
amplitude to be accurate.

For the remaining 16 events in run 1 and two in run 2, split by estimated
impact speed at the median. Measure the time from 10% to 90% of integrated
positive acceleration in each window. Using the area includes multiple
peaks. All entries below are group medians.

| Events | Impact estimate, m/s | Peak, m/s² | Width ±4 ms | Width ±3 ms | Width ±5 ms |
|---:|---:|---:|---:|---:|---:|
| 9 slower | 0.087 | 244 | 2.49 ms | 2.33 ms | 2.80 ms |
| 9 faster | 0.208 | 422 | 2.26 ms | 2.17 ms | 2.51 ms |

Subtracting 9.81 m/s² before taking the positive part in the ±4 ms
window gives 2.26 and 2.13 ms. The slower group's pulse stays wider
across these tests. The absolute width is sensitive to the window.
The accelerometer adds mass, the mounting moves and the string
displacement is missing. **This width measures a part of the acceleration
pulse.** Equating it with total contact time or double-integrating it
to recover felt compression would be unreliable.

## Can the force law reproduce a measured collision?

[Stulov, Fig. 4 and pp. 9–11](https://www.ioc.ee/~stulov/actaa2005.pdf#page=10)
measured force and compression against a rigid target with a Renner B♭1
hammer. [Kartofelev and Stulov, Fig. 1](https://homes.ioc.ee/stulov/acta_mech2014.pdf#page=2)
report the durations. For positive indentation x, the fitted model is

```
τ dm/dt = x^p − m
F = K (x^p − ε m)
p = 3.95, ε = 0.992, τ = 2 µs
```

For changes slow compared with τ, substitute the first-order expansion
of m. This gives a simpler rate law with the same relaxed spring.

```
F = K (1 − ε) x^(p−1) max(0, x + p T dx/dt)
T = ε τ / (1 − ε) = 248 µs
```

The rate term opposes compression and reduces force during unloading.
Clipping during unloading prevents tension and cannot increase the returned
work above the spring energy. The 248 µs multiplies the derivative of
the **relaxed** spring force. The actual memory decays in 2 µs.

Compare with the [coupled study's rate law](../../internal/study/prediction/coupling/strike.go)
in continuous time, multiplying the elastic force by
`1 + 0.5 v / (1 + |v|)` for indentation speed v in m/s.
Use Stulov's rigid-target equation without gravity. Adjust only
stiffness divided by mass to match 2 ms at 1 m/s for each rate law
and for the memory law. Give the first-order approximation the exact
same parameters as the memory law without refitting.
Stop at first zero load on rebound. The published memory parameters
already use all three blows, so this checks consistency on the same
data. The lowest two speeds in the table are extrapolations.

| Law | 0.74 m/s | 1 m/s | 1.31 m/s | 0.10 m/s | 0.03 m/s |
|---|---:|---:|---:|---:|---:|
| Measured, ms | 2.5 | 2.0 | 1.7 | — | — |
| Current rate, p = 2 | 2.20 | 2.00 | 1.84 | 4.18 | 6.23 |
| Current rate, p = 2.5 | 2.26 | 2.00 | 1.80 | 5.17 | 8.63 |
| Current rate, p = 3 | 2.30 | 2.00 | 1.76 | 6.06 | 11.01 |
| Current rate, p = 3.95 | 2.37 | 2.00 | 1.72 | 7.51 | 15.29 |
| Exponential memory | 2.43 | 2.00 | 1.68 | 8.57 | 17.88 |
| First-order approximation | 2.44 | 2.01 | 1.69 | 8.57 | 17.88 |

At 0.1 m/s, p = 2.5 predicts 189 µm maximum compression and returns
97% of the incoming speed. The memory law predicts 338 µm and 79%.
Across all six test speeds the approximation reproduces the memory
law within 0.5% for duration and 0.05% for both peak indentation and
rebound speed. Even matching an ordinary
strike's duration leaves large uncertainty in light strikes. Increasing
the exponent here **lengthens** the quiet contact.

## Which results transfer to strings?

[Stulov, Fig. 5](https://www.ioc.ee/~stulov/actaa2005.pdf#page=12)
found similar force curves on a flat face and 1, 2 and 5 mm rigid
cylinders at 1.31 m/s after correcting for sensor loading. This does
not constrain the contact width or height differences between three
moving strings. [Giordano and Jiang, Fig. 1](https://doi.org/10.1155/S111086570440105X)
observed multiple compression cycles and approximately three times
longer contact on a vibrating string than on a fixed sensor. Their
qualitative C4 parameters imply T = 90 µs. [Birkett's direct imaging](https://pubmed.ncbi.nlm.nih.gov/23556611/)
covers 1.06–2.98 m/s on an upright.

The approximation merits evaluation under the actual string reflections.
Rapid reversals, loss of contact and recontact can invalidate the short
memory expansion. Neither its rigid-target timing nor the action data
identify a gap, force scale or exponent for the coupled instrument.

## Reproduction

The Python script checks the integrator against the elastic solution
and repeats the collisions with 0.5 and 0.25 µs Runge–Kutta steps.
All 36 durations agree within 0.51 µs. With no arguments it uses
only the published numbers. For the acceleration check supply the
same four CSVs as in the [launch study](launch-evidence.md#reproduction).

```sh
python3 -B internal/study/prediction/felt_evidence.py
python3 -B internal/study/prediction/felt_evidence.py "$work"
```
