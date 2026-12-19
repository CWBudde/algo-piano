# Steinway G6 · Hammer contact and the soft swell

Can the same hammer geometry produce different beating at different speeds?
The [soft G6 diagnostic](soft-g6.md) identified a fundamental that recovers
by 16.3 dB between 299 and 427 ms. We selected this question after inspecting
the soft take, so the result is exploratory. The fit itself only sees mf and ff.

## Controlled comparison

Reproduce the seven-key [bounded reference](joint-loss.md) with pp withheld
across the keyboard, then search only G6 hammer clearances. Freeze pitches,
damping, hammer law, bridge and board. Both solvers share one set of gaps.
The existing [contact search](../../internal/study/prediction/physical/unison.go)
tries 0, 30, 80 and 160 µm per wire with at least one zero, giving 37
distinct geometries. Felt compression depends on hammer displacement minus
wire motion and clearance. The same geometry applies at every speed.

The best training score fell from 0.495904 to 0.493790 (0.43%). Both
lower-pitched wires took the maximum 160 µm gap. The highest wire touches
first. This repeats the boundary choice observed in the earlier
[E6 experiment](../../internal/study/prediction/interaction.md), where the
soft prediction deteriorated. These values are search results, with no
direct measurements of hammer alignment. The bounded G6 fit also selected
zero bridge feedback, limiting conclusions about coupled motion.

## Within-strike prediction

| Soft G6 | First dip | Second dip | Fundamental change, 299–427 ms |
|---|---:|---:|---:|
| Recording, mono | 128 ms | 299 ms | +16.26 dB |
| Modal, bounded | 213 ms | 469 ms | −9.68 dB |
| Modal, fitted contact | 213 ms | 341 ms | +0.81 dB |
| Waveguide, bounded | 213 ms | 469 ms | −9.77 dB |
| Waveguide, fitted contact | 213 ms | 299 ms | +4.12 dB |

Both recover in the right direction. The waveguide matches the second dip
within the 42.7 ms analysis hop, but its dip is too shallow and the recovery
too weak. In attack-normalized spectral units it goes from 212 to 340
while the recording goes from 93 to 605. Both solvers miss the first dip.

| Error averaged across both solvers | Bounded | Fitted contact | Change |
|---|---:|---:|---:|
| Mono attack | 0.7524 | 0.6920 | −8.0% |
| Mono sustain, equal frame weight | 0.8774 | 0.8710 | −0.7% |
| Mono sustain, pooled | 0.7078 | 0.5185 | −26.7% |
| Mono sustain, 20 dB denominator floor | 0.5157 | 0.4734 | −8.2% |
| Sustain against channel power | 0.8039 | 0.8182 | +1.8% |

Pooled error emphasizes stronger frames. Equal frame weighting exposes
remaining errors during quiet dips. The two solvers predict the same single
recorded strike, so these are paired diagnostics.

## What changed physically?

The [wire force trace](../../internal/study/prediction/physical/g6.go)
integrates each force and evaluates its complex Fourier component at the
common fitted fundamental (1579.34 Hz) over the first second. For modal,
the first wire touched receives 58% of total impulse at pp, 47% at mf and
43% at ff. Yet at pp its fundamental force magnitude is only 52% of that
on the lowest wire, with a phase lead of 46°. The waveguide gives 51%
and 64°. At ff the phase differences shrink to about 4° in both solvers.
The pulse shape and timing matter as well as total impulse. These are
simulated forces, not estimates measured at the microphones.

## Recording levels and speed assumptions

The [Iowa collection notes](https://theremin.music.uiowa.edu/MIS.html)
describe fixed input levels during recording sessions. The
[Steinway record](https://theremin.music.uiowa.edu/MISpiano.html) lists
two dates in 2001 and separate bass and treble microphones. Neither page
establishes common gain across dates or rules out later per-file gain changes.

We map pp, mf and ff to nominal MIDI 32, 80 and 127 and use 4v/127 m/s.
Actual hammer speeds are unknown. The spectral objective divides each
strike by its own first 200 ms RMS, with one joint gain for the stereo
pair. Constant gain per take cancels in the swell measurement and the
[objective test](../../internal/study/prediction/g6_test.go). Compression,
time-varying gain and independent channel processing can still affect these
measurements. This comparison does not recover absolute dynamics.

## Decision and reproduction

Keep the bounded reference. The contact mechanism can shift the beating,
but the edge-of-grid solution and channel-power regression warrant caution.
The [hammer speed sweep](g6-speed.md) tests whether assumed speeds drive
the boundary choice on this split.

From the repository root, use the same Iowa inputs as the joint study.
Append the central cache directory after the AIFF directory if needed.

```sh
work=$(mktemp -d)
go run ./internal/study/prediction -g6-contact -steinway "$IOWA_DIR" > "$work/frames.csv" 2> "$work/settings"
python3 -B internal/study/prediction/treble_summary.py "$work/frames.csv" "$work/settings" > "$work/results.csv"
```

[Held-out scores](../../internal/study/prediction/g6-contact.csv) ·
[Settings and wire forces](../../internal/study/prediction/g6-contact.log.txt).
All 225 frames from the recording and bounded controls matched the prior
run at saved precision.
