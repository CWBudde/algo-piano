"""Initialize two fast DWG loops from the measured treble resonances."""
import json
import math
from pathlib import Path
import sys

bank = Path(sys.argv[1])
folder = bank / "resonance"
modes = json.loads((bank / "polish/aligned.json").read_bytes())
waveguides = json.loads((folder / "dwg.json").read_bytes())


def strength(pole):
    # Integrated energy after the fastest part of the hammer contact.
    rate = pole["Rate"]
    return sum(x*x for x in pole["X"] + pole["Y"]) * math.exp(-.024*rate) / (1 + rate)


for key in range(84, 109):
    note = waveguides[str(key)]
    pitch = note["Hz"][0]
    nearby = [p for p in modes[str(key)]["Poles"]
              if abs(p["Hz"] / pitch - 1) < .024 and p["Rate"] > 2]
    nearby.sort(key=strength, reverse=True)
    # Keep one slow component at the original tuning. The other two can
    # cover a wider transient than the initial six-cent unison search.
    loops = sorted(note["Loops"], key=lambda a: a[1])
    for loop in loops[1:]:
        if not nearby:
            break
        pole = nearby.pop(0)
        f = pole["Hz"]
        nearby = [p for p in nearby if abs(p["Hz"]-f) > 1.5]
        loop[0] = f
        loop[2] = min(loop[2], .002)
        damping = f * .5 * math.log1p(4 * loop[2] * math.sin(math.pi*f/48000)**2)
        loop[1] = max(.08, min(65., pole["Rate"] - damping - f*.00047))
(folder / "seed.json").write_text(json.dumps(waveguides, allow_nan=False))
