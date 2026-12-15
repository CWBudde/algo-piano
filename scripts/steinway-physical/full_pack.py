"""Select one shared calibration per key, then merge with the existing middle range."""
import csv
import gzip
import json
import math
import sys
from pathlib import Path
from statistics import mean

outer = [*range(21, 48), *range(84, 109)]
keys = list(range(21, 109))


def load_run(folder):
    expected = outer if not folder.name.startswith(("t", "b", "attack", "resonance")) else list(range(84, 109))
    rows = {}
    for line in (folder / "metrics.csv").read_text().splitlines():
        note, layer, *values = line.split()
        row = tuple(map(float, values))
        if len(row) != 14 or not all(map(math.isfinite, row)):
            raise ValueError(f"{folder} invalid metric at {note} {layer}")
        key = (int(note), int(layer))
        if key in rows:
            raise ValueError(f"{folder} duplicate {key}")
        rows[key] = row
    if set(rows) != {(n, l) for n in expected for l in range(3)}:
        raise ValueError(f"{folder} incomplete evaluation")
    rise = {}
    for line in (folder / "sweep.log").read_text().splitlines():
        _, note, rate, delta, _ = line.split()
        rise[int(note), int(rate)] = float(delta)
    if set(rise) != {(n, r) for n in expected for r in (44100, 48000)}:
        raise ValueError(f"{folder} incomplete sweep")
    summary = {}
    for n in expected:
        data = [rows[n, l] for l in range(3)]
        if not all(math.isfinite(rise[n, r]) and rise[n, r] > 0 for r in (44100, 48000)):
            continue
        if max(abs(x[-1]) for x in data) > .25:
            continue
        # Balance transient shape, sustained spectrum and decay. Cap the
        # late error once a treble note is down to background noise.
        def score(x):
            return (x[6] + .7*x[7] + .02*x[8] + .18*x[9] + .12*x[10]
                    + .15*x[4] + .025*min(15., x[12]))
        summary[n] = (mean(map(score, data)), *(mean(x[i] for x in data) for i in (7, 10, 12)))
    return summary


def pack(bank, model, runs, report):
    name = model + ("-salamander" if bank == "S" else "") + ".json.gz"
    middle = Path("internal/physicalfit") / name
    result = json.loads(gzip.decompress(middle.read_bytes()))
    if set(result) != {str(k) for k in range(48, 84)}:
        raise ValueError(middle)
    filename = "aligned.json" if model == "modal" else "final.json"
    metrics = {r: load_run(Path(bank, r)) for r in runs}
    raw = {r: json.loads(Path(bank, r, filename).read_bytes()) for r in runs}
    selected = {}
    for n in outer:
        best = min((r for r in runs if n in metrics[r]), key=lambda r: metrics[r][n][0])
        selected[n] = metrics[best][n]
        for r in runs:
            if n in metrics[r]:
                report.writerow([bank, model, n, r, int(r == best), *metrics[r][n]])
        note = raw[best][str(n)]
        if model == "dwg":
            if note["Split"] != 1/3 or note["Contact"] != .72 or not note["Spatial"]:
                raise ValueError(f"Unexpected DWG parameters for {bank} {n}")
            fields = ("Hz", "Loops", "Rotate", "Adjust44", "Adjust", "Force")
        else:
            if len(note["Poles"]) != 144:
                raise ValueError(f"Unexpected mode count for {bank} {n}")
            fields = ("Poles", "Corr", "Shift")
        result[str(n)] = {f: note[f] for f in fields}
    for run, data in [*metrics.items(), ("selected", selected)]:
        for lo, hi in [(21, 47), (84, 108)]:
            group = [v for k, v in data.items() if lo <= k <= hi]
            if group:
                print(bank, model, run, lo, len(group), *[round(mean(a), 5) for a in zip(*group)])
    ordered = {str(n): result[str(n)] for n in keys}
    payload = json.dumps(ordered, allow_nan=False, separators=(",", ":")).encode()
    Path("banks", name).write_bytes(gzip.compress(payload, mtime=0))


loop_runs = ["d1", "d2", "d3", "d4", "j1"]


mode_runs = ["m36", "m240", "t144", "b144"]


def warm_start(bank, stage):
    if stage == "polish":
        runs, filename, dest = mode_runs, "aligned.json", "modal.json"
    elif stage == "resonance":
        runs, filename, dest = loop_runs + ["force", "attack"], "final.json", "dwg.json"
    elif stage == "attack":
        runs, filename, dest = loop_runs + ["force"], "final.json", "dwg.json"
    else:
        runs, filename, dest = loop_runs, "final.json", "start.json"
    metrics = {r: load_run(Path(bank, r)) for r in runs}
    banks = {r: json.loads(Path(bank, r, filename).read_bytes()) for r in runs}
    result = {}
    for n in outer:
        best = min((r for r in runs if n in metrics[r]), key=lambda r: metrics[r][n][0])
        result[str(n)] = banks[best][str(n)]
    Path(bank, stage, dest).write_text(json.dumps(result, allow_nan=False))


if __name__ == "__main__":
    if len(sys.argv) in (2, 3) and sys.argv[1] in ("I", "S"):
        warm_start(sys.argv[1], sys.argv[2] if len(sys.argv) == 3 else "force")
        sys.exit()
    Path("banks").mkdir(exist_ok=True)
    with open("selection.csv", "w", newline="") as stream:
        writer = csv.writer(stream, lineterminator="\n")
        writer.writerow(["bank", "model", "key", "run", "selected", "score", "spectrum", "attack", "late_db"])
        for bank in "IS":
            pack(bank, "modal", mode_runs + ["polish"], writer)
            pack(bank, "dwg", loop_runs + ["force", "attack", "resonance"], writer)
