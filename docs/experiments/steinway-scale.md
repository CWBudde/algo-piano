# Steinway B · string counts and bridge position

**20 December 2026.** The standard 88-key Model B has **8 single-string
keys, 12 pairs and 68 triples**, giving 236 speaking strings. The change
from pairs to triples coincides with the bass to tenor crossover between
E2 and F2. These construction data give the [bridge study](bridge-loop.md)
a fixed starting point independent of the recorded dynamics.

## What the sources establish

| Piano keys | MIDI | Notes | Strings per key | Speaking strings | Region |
|---|---|---|---:|---:|---|
| 1–8 | 21–28 | A0–E1 | 1 | 8 | Wound bass |
| 9–20 | 29–40 | F1–E2 | 2 | 24 | Wound bass |
| 21–88 | 41–108 | F2–C8 | 3 | 204 | Plain wire, long bridge |

The Model B row in the [Steinway service manual, printed pp. 72–73](https://pianoage.ru/downloads/load/mattias.pdf#page=37)
numbers the bass wires individually through wire 8, then in pairs from
9/10 through 31/32. The manual mirror had an expired certificate at
the time of this check. The [Bolduc replacement agraffe set](https://shop.pianosbolduc.com/products/steinway-agraffes-complete-set)
independently lists eight singles, eight doubles and four wide doubles
for the bass. The 12 gauge groups in the [88-key Model B stringing
scale](https://www.steinwayreference.com/steinway-stringing-scales/)
account for the remaining 68 keys. The [technicians’ discussion of Model B
restringing](https://my.ptg.org/discussion/steinway-b-stringing)
identifies key 20 as the last bass position and key 21 as the first plain
trichord on the long bridge in the original layout.

Two discontinuities have different meanings. The single-to-pair transition
at MIDI 29 changes the number of strings within the bass region. At MIDI 41,
the strings change both construction and where they land on the board.
[Steinway’s Model B specification](https://www.steinway.com/pianos/steinway/grand/model-b)
describes an overstrung scale, a bass bridge continuous with the treble
bridge and a longest agraffe-to-bridge span of 59¼ inches (about 1.505 m).
The two regions can excite the same body at widely separated positions.
Bolduc lists 51 agraffes in all. A change of front termination after key
51 would give no evidence of another break in the soundboard bridge.

## Estimating a coordinate from speaking length

[Tremaine Parsons’ comparison](https://www.goptools.com/steinmod/steinmod.html)
plots a representative original B against a rebuild with a different scale.
The year of the original is unknown and Parsons cautions that the chart
is approximate. The [speaking-length graph](https://www.goptools.com/steinmod/bobn.jpg)
shows the original series in blue. Some points coincide with the red
series. The following rounded readings give the **shape** of that graph.
The positions are pixel rows counted down from the top of the 487 × 457
image, with the first row numbered zero. The horizontal axis labels
count keys starting at 1. Add 20 to obtain MIDI numbers.

| Region | MIDI numbers in order | Approximate pixel rows in the same order |
|---|---|---|
| Bass | 21, 25, 29, 33, 37, 40 | 125, 139, 157, 177, 199, 216 |
| Long bridge | 41, 45, 47, 50, 54, 60 | 131, 156, 169, 200, 239, 287 |
| Long bridge continued | 66, 72, 81, 93, 101, 108 | 323, 349, 371, 390, 398, 403 |

The graph has no numbered vertical ticks. Assuming a linear axis with
zero at row 412 and anchoring the first note to the published maximum
gives about 5.24 mm per pixel. The jump of 85 pixels from E2 to F2
corresponds to roughly **45 cm more speaking length**. The large change
is clear even allowing for a few pixels of uncertainty. The shortest
treble lengths are only a few pixels above the baseline, so their
relative uncertainty is large.

One possible approximation interpolates the rows within each region
separately. For a nominal transverse pitch of 14 mm per key, the distance
between successive points in this simplified plane is
`hypot(14 × ΔMIDI, 5.24 × Δrow)` in millimetres. Cumulative distance can
be normalized separately in each region. The pitch is an assumption.
The chart measures along the strings and omits their angles, the positions
of the front terminations and the curvature of the pin rows. It cannot
recover actual distances along the bridge or between the two regions.

## Applicability to the recordings

The [University of Iowa recording notes](https://theremin.music.uiowa.edu/MISpiano.html)
identify a Model B recorded in November 2001 with separate microphones
above the bass and treble strings. They give no serial number, rebuilding
history or bridge survey. Some rebuilds change the low tenor to wound
pairs, as the Parsons comparison illustrates. The standard counts are a
well-supported prior for this [recording set](../../internal/study/prediction/steinway.md).
The exact string map and bridge coordinates of that particular instrument
remain unknown.
