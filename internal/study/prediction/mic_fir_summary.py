"""Check the frozen reference and summarize the shared microphone study."""
import csv
import math
import sys
from itertools import product
from pathlib import Path
from statistics import mean

keys = (85, 87, 88, 89, 90, 91, 92)
velocities = (32, 80, 127)
solvers = ("modal", "dwg")
lengths = (0, 2, 5, 10, 20)
splits = ("velocity", "key_velocity")
metrics = ("train_proxy", "stereo", "mono", "attack", "sustain", "power",
           "power_attack", "power_sustain", "envelope_db")


def read(path):
    rows = {}
    with open(path) as f:
        for r in csv.DictReader(f):
            key = (r.pop("split"), int(r.pop("ms")), int(r.pop("midi")),
                   int(r.pop("velocity")), r.pop("solver"))
            assert key not in rows
            rows[key] = {k: float(v) for k, v in r.items()}
            assert all(map(math.isfinite, rows[key].values()))
    assert set(rows) == set(product(splits, lengths, keys, velocities, solvers))
    with Path(__file__).with_name("beat-envelope.csv").open() as f:
        baseline = {(int(r["midi"]), int(r["velocity"]), r["solver"]): r
                    for r in csv.DictReader(f) if r["stage"] in ("bounded", "mono")}
    for (split, ms, k, v, s), r in rows.items():
        old = baseline[k, v, s]
        assert abs(r["ref_swell_db"] - float(baseline[k, v, "recording"]["h1_swell_db"])) < 1e-5
        if ms == 0:
            for new, prev in (("mono", "spectrum"), ("attack", "attack"),
                              ("sustain", "sustain"), ("power", "stereo_error"),
                              ("power_sustain", "stereo_tail"), ("swell_db", "h1_swell_db"),
                              ("envelope_db", "envelope_rmse_db")):
                assert abs(r[new] - float(old[prev])) < 1e-5, (k, v, s, new, r[new], old[prev])
        group = k if split == "key_velocity" else keys[0]
        assert r["train_proxy"] == rows[split, ms, group, v, "modal"]["train_proxy"]
    return rows


def summary(rows):
    out = csv.writer(sys.stdout, lineterminator="\n")
    out.writerow(["split", "ms", *metrics, "stereo_wins", "mono_wins", "power_wins"])
    for split, ms in product(splits, lengths):
        panel = [rows[split, ms, k, v, s] for k, v, s in product(keys, velocities, solvers)]

        def wins(metric):
            def score(k, v, length):
                return mean(rows[split, length, k, v, s][metric] for s in solvers)
            return sum(score(k, v, ms) < score(k, v, 0) for k, v in product(keys, velocities))

        out.writerow([split, ms, *(f"{mean(r[m] for r in panel):.6f}" for m in metrics),
                      *(wins(m) for m in ("stereo", "mono", "power"))])


if __name__ == "__main__":
    summary(read(sys.argv[1]))
