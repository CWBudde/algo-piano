"""Extend the e3c02ff Modal study to the keys outside the web demo.

Run once in the root of an extracted snapshot, before build.sh.
FIRST and LAST optionally restrict the outer keys in every study stage.
"""
from pathlib import Path


path = Path("scripts/steinway-physical/modal/main.go.in")
source = path.read_text()


def edit(old, new):
    global source
    if source.count(old) != 1:
        raise ValueError(f"Expected the unmodified e3c02ff Modal study at {old!r}")
    source = source.replace(old, new)


edit("p.MinNote, p.MaxNote = 48, 83", "p.MinNote, p.MaxNote = 21, 108")
edit(
    'for n := env("FIRST", 48); n <= env("LAST", 83); n++ {',
    '''first, last := env("FIRST", 21), env("LAST", 108)
	if first < 21 || last > 108 || first > last || (first >= 48 && last <= 83) {
		panic("expected at least one key in 21..47 or 84..108")
	}
	for n := first; n <= last; n++ {
		if n >= 48 && n <= 83 {
			continue
		}''',
)

# The previous 75 Hz minimum excludes A0 through D2. Retain the old
# rumble cutoff for treble keys. Allow stretched tuning at both ends.
edit("f < 75 ||", "f < min(75., .8*f0) ||")
edit("math.Abs(f-f0) > .02*f0", "math.Abs(f-f0) > .05*f0")
edit(")), 70, 15000)", ")), 20, 15000)")

# A missing or very weak bass fundamental need not have an FFT peak.
# Start that pole at equal temperament and solve against the actual audio.
edit(
    'panic("missing fundamental")',
    '''if len(note.Poles) != 0 {
				panic(fmt.Sprintf("no residual peaks for key %d", n))
			}
			fmt.Println("nominal fundamental seed", n)
			a = []pole{{Hz: f0, Rate: .65}}''',
)
path.write_text(source)
