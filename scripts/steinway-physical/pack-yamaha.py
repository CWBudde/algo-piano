"""Select complete Yamaha keys from the measured runs. Run from the project root."""
from collections import Counter
import gzip
import json
import math
import os
from pathlib import Path
from statistics import mean

root = Path(os.environ["D"])
keys = range(48, 84)


def rows(path, count):
    data = [list(map(float, line.split())) for line in path.read_text().splitlines()]
    if any(len(row) != count or not all(map(math.isfinite, row)) for row in data):
        raise ValueError(f"Invalid measurements in {path}")
    return data


def measurements(run):
    metrics = rows(run / "metrics.csv", 16)
    if Counter((m[0], m[1]) for m in metrics) != Counter((n, l) for n in keys for l in range(3)):
        raise ValueError(f"Incomplete metrics in {run}")
    sweep = [line.split() for line in (run / "sweep.log").read_text().splitlines()]
    if Counter((int(s[1]), int(s[2])) for s in sweep) != Counter(
        (n, rate) for n in keys for rate in (44100, 48000)
    ):
        raise ValueError(f"Incomplete sweep in {run}")
    valid = {n for n in keys if all(float(s[3]) > 0 for s in sweep if int(s[1]) == n)}
    return {n: [m for m in metrics if m[0] == n] for n in valid}


def score(strikes):
    # Same terms as the DWG loss fit, evaluated on all overlapping long frames.
    return mean(m[8] + .7 * m[9] + .02 * m[10] + .045 * m[14] for m in strikes)


def pack(model, filename, runs):
    metrics = {r: measurements(root / r) for r in runs}
    banks = {r: json.loads((root / r / filename).read_bytes()) for r in runs}
    bank = {}
    selected = {}
    for key in keys:
        best = min((r for r in runs if key in metrics[r]), key=lambda r: score(metrics[r][key]))
        selected[key] = best
        note = banks[best][str(key)]
        if model == "dwg":
            if note["Split"] != 1 / 3 or note["Contact"] != .72 or not note["Spatial"]:
                raise ValueError(f"Unexpected DWG configuration for {key}")
            fields = ("Hz", "Loops", "Rotate", "Adjust44", "Adjust", "Force")
        else:
            if len(note["Poles"]) != 144:
                raise ValueError(f"Unexpected pole count for {key}")
            fields = ("Poles", "Corr", "Shift")
        bank[key] = {field: note[field] for field in fields}
    print(model, Counter(selected.values()))
    metrics["selected"] = {n: metrics[r][n] for n, r in selected.items()}
    for name, results in metrics.items():
        strikes = [m for group in results.values() for m in group]
        print(name, len(strikes), score(strikes), mean(m[9] for m in strikes), mean(m[14] for m in strikes))
    data = json.dumps(bank, separators=(",", ":"), allow_nan=False).encode()
    output = Path("internal/physicalfit") / f"{model}-salamander.json.gz"
    output.write_bytes(gzip.compress(data, mtime=0))


pack("modal", "aligned.json", ["m36", "m240"])
pack("dwg", "final.json", ["d1", "d2", "d3", "d4"])
