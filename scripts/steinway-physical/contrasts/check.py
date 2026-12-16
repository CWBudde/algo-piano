#!/usr/bin/env python3
"""Check reduced solutions and compare both warm starts at identical budgets."""

import cmath
import json
import math
import sys
from pathlib import Path
from statistics import mean


def verify(note):
    for name in ("Adjust", "Adjust44"):
        assert len(note[name]) == 128
        assert all(math.isfinite(x) and x > 0 for x in note[name][1:])
    # At 48 kHz, the raw force should already have the target anchor RMS.
    assert max(abs(note["Adjust"][v] - 1) for v in (32, 80, 127)) < 1e-4
    for layer, row in enumerate(note["Rotate"]):
        a, b = note["Force"][layer : layer + 2]
        for k, angle in enumerate(row):
            indices = [24 * j + 2 * k for j in range(3)]
            inner = sum(
                complex(*a[i : i + 2]).conjugate() * complex(*b[i : i + 2])
                for i in indices
            )
            assert abs(cmath.phase(inner * cmath.exp(-1j * angle))) < 1e-8


def compare(work):
    minimum = math.inf
    anchor = 0.0
    for stage, keys in [("refine", (36, 47)), ("attack", (84, 108))]:
        for key in keys:
            for repeat in range(2):
                start = None
                costs = []
                spectra = []
                for variant in ["legacy", "contrasts"]:
                    folder = work / variant / stage / f"key-{key}-{repeat}"
                    n, initial, best = (folder / "loss.log").read_text().split()
                    assert int(n) == key and float(best) <= float(initial)
                    if start is None:
                        start = float(initial)
                    assert float(initial) == start
                    costs.append(float(best))
                    rows = [
                        s.split()
                        for s in (folder / "metrics.csv").read_text().splitlines()
                    ]
                    assert sorted((int(r[0]), int(r[1])) for r in rows) == [
                        (key, l) for l in range(3)
                    ]
                    values = [list(map(float, r[2:])) for r in rows]
                    assert all(
                        len(m) == 14 and all(map(math.isfinite, m)) for m in values
                    )
                    spectra.append(mean(m[7] for m in values))
                    anchor = max(anchor, *(abs(m[-1]) for m in values))
                    assert anchor <= 0.25
                    sweeps = [
                        s.split()
                        for s in (folder / "sweep.log").read_text().splitlines()
                    ]
                    assert sorted((int(r[1]), int(r[2])) for r in sweeps) == [
                        (key, 44100),
                        (key, 48000),
                    ]
                    for row in sweeps:
                        rise = float(row[3])
                        assert math.isfinite(rise) and rise > 0
                        minimum = min(minimum, rise)
                    if variant == "contrasts":
                        verify(
                            json.loads((folder / "final.json").read_text())[str(key)]
                        )
                print(stage, key, repeat, start, *costs, *spectra)
    print("minimum rise, maximum absolute anchor error (dB)", minimum, anchor)


if __name__ == "__main__":
    compare(Path(sys.argv[1]))
