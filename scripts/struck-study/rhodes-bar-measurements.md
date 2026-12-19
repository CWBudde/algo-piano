# Rhodes tonebar lengths and mounting springs

Follow-up to the [two-plane and support study](README.md#do-the-tonebars-and-two-mounts-explain-the-e3-to-f3-change).
The photographs support a step **up** in working length at F3. The
current model steps down. Neither the absolute lengths on the ETI
piano nor its installed spring rates have been measured.

## What changes at E3 and F3?

A 73-key Rhodes starting at E1 has E3 and F3 at positions 25 and
26. In the later 8–80 numbering those stamps read 32 and 33. MIDI
numbers are 52 and 53. Compare the last slot with the first early
twist, counting from the bass end where possible.

* [Skippy Studio](https://skippystudio.nl/2019/12/fender-rhodes-mark-ii/)
  describes a 1981 Mark II. Its [detail photograph](https://skippystudio.nl/wp-content/uploads/2020/01/FenderRhodes-Inside1.jpg)
  shows the older 25/26 numbering at the change. Treat this as a
  separate geometry reference of uncertain provenance.
* [Big Wrench Piano Care](https://www.bigwrench.com/ep-sales/rhodes-mark-ii-1982-stage-73)
  shows a rebuilt 1982 Stage 73. The [full harp photograph](https://images.squarespace-cdn.com/content/v1/569a4f3f7086d768fdec0e9d/1511156628124-7699D81NM6WN6MDB4BIG/20171115_190048.jpg)
  shows both the model and the complete row of bars. Count positions
  from the first screw pair. The screws and grommets were replaced.
* [Telik, appendix C, photos 5 and 10](https://www.dropbox.com/s/cwtgvlb3xu7hul6/2023_ET_Bachelorarbeit_V5.3_DIGI.pdf?dl=0)
  do not show both complete arms together at a useful angle. Photo 5
  confirms stamp 33 F with the early twist. Its tip is cropped.

### Projected working lengths

Measure the vertical image distance from the middle of the visible
hex head to the far end of the upper edge of the bar. Using the
vertical component avoids counting lateral spread across the image.
Divide each series by its own E3 reading. The units are image pixels
after enlarging for inspection. No scale in inches is assumed.

| Key | Position | Later stamp | Skippy px | Ratio | Big Wrench px | Ratio |
|---|---:|---:|---:|---:|---:|---:|
| D3 | 23 | 30 | 478 | 1.06 | 229 | 1.07 |
| D♯3 | 24 | 31 | 469 | 1.04 | 219 | 1.02 |
| E3 | 25 | 32 | 451 | 1.00 | 215 | 1.00 |
| F3 | 26 | 33 | 507 | 1.12 | 232 | 1.08 |
| F♯3 | 27 | 34 | 505 | 1.12 | 236 | 1.10 |
| G3 | 28 | 35 | 491 | 1.09 | 234 | 1.09 |
| G♯3 | 29 | 36 | 480 | 1.06 | 226 | 1.05 |

To reproduce the approximate readings, use top-left origins and
crop before scaling. For the 1024 × 768 image take 520 × 450 at
(486, 110) and enlarge 2×. The bolt rows read about 613, 607, 600,
599, 593, 585, 581 and the tips 135, 138, 149, 92, 88, 94, 101.
For the 2146 × 1406 image take 920 × 198 at (196, 130) and enlarge
2×. Bolt rows read 260, 260, 259, 258, 257, 257, 255 and tips
31, 41, 44, 26, 21, 23, 29.

Allowing ±5 and ±3 original pixels respectively on each entire
span in opposite directions gives F3/E3 ratios of 1.08–1.17
and 1.02–1.14. These are sensitivity checks on manual readings.
They exclude camera perspective, different heights, voicing angles
and instrument variation. Increasing depth can compress the longer
bar in projection. The direction agrees with [patent Fig. 3](https://patentimages.storage.googleapis.com/5b/1a/f6/13bfe158f6a3e8/US3644656.pdf#page=3).
The drawing's 1.22 and the model's 0.975 remain unverified. In
particular, the earlier 1.28 dB support prediction came from
imposing 1.22. It cannot be attributed to the recorded instrument.

## What the springs can explain

The [Mark II parts chart](https://www.vintagevibe.com/products/fender-rhodes-tone-bar-springs)
specifies two bass springs through stamp 32 and two middle springs
from 33 to 64. The [Rhodes kit](https://rhodesmusic.com/product/tonebar-spring-kit/)
uses black then gold. [Shadetree Keys](https://www.shadetreekeys.com/2011/11/22/tines-and-tone-bars/)
reports stiffer bass springs on the instruments inspected. These are
replacement guidance and qualitative observations. The [manual](https://www.fenderrhodes.com/org/manual/ch4.html)
specifies a factory bar-to-rail gap of 3/8 inch (9.525 mm) adjustable
from 3/16 to 1/2 inch. That is an installed gap. Preload also needs
the spring's free length and seat geometry.

**Scale check only.** The [Jupiter Vintage Pianos midrange photo](https://www.jupitervintagepianos.com/encyclopedia/tone-bar-spring/)
is of a 1972 Mark I. In the [photo](https://www.jupitervintagepianos.com/media/2025/02/img_2501-3-1.jpg)
displayed 600 pixels wide the central bar is roughly 180 pixels
wide, the spring about 110–120 pixels across and its wire about
13–15 pixels thick. Assuming [0.490 inch stock](https://patents.google.com/patent/US3644656A/en)
gives order-of-magnitude dimensions of 1 mm wire and 7 mm mean coil
diameter. The [loose replacement springs](https://rhodesmusic.com/wp-content/uploads/2023/06/tonebar-springs-scaled.jpg)
show several open turns. Assume four active turns for a scale check.
End seating, paint, wear and the change of instrument preclude
assigning a rate to either Mark II spring group from these photos.

Use the [round-wire compression spring equation](https://www.shincoil.com/Shincoil_compression.pdf#page=97)
k = G d⁴ / (8 N D³), with assumed steel shear modulus 79,000 N/mm²,
wire diameter d, mean diameter D and active turns N. The above
values give 7.2 N/mm per spring, or 14.4 N/mm together. The
existing fitted support has 396.4 N/mm translation stiffness.
Reaching that value with the coils alone at D = 7 mm and N = 4
would require 2.29 mm wire. Even a deliberately stiff sensitivity
check at d = 1.2 mm, D = 6 mm and N = 3 gives only 63.2 N/mm per
pair. This static calculation cannot isolate a dynamic rubber
stiffness by subtraction or determine any loss factor.

**Interpretation.** The two coils are unlikely to account for the
whole fitted support stiffness. Their preload could still alter
rubber contact substantially. A [service bulletin](https://www.fenderrhodes.com/service/upper-note-sustain.html)
also describes loss of isolation through screw contact. The two
changes at the same key cannot be separated from decay alone.

To establish actual values, measure bolt-center to tip, slot ends
and twist start/end against a scale in the bar plane on stamps
30–36. Record spring identities and installed heights at both
screws. Measure the incremental force per displacement around those
heights on each spring and on the complete mount separately. Relative
motion of the bar and rail at both screws near the fundamental
would distinguish rigid-body translation from rocking. No new
damping parameter follows from the present evidence.
