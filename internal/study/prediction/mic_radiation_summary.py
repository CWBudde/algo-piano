"""Verify the frozen 10 ms control and compare both bridge readouts."""
import csv
import math
import sys
from itertools import product
from pathlib import Path
from statistics import mean

from mic_fir_summary import keys, metrics, read, solvers, splits, velocities


def radiation_rows(path):
    reference = read(Path(__file__).with_name("mic-fir.csv"))
    rows = {}
    with open(path) as f:
        for r in csv.DictReader(f):
            n, split = int(r.pop("inputs")), r.pop("split")
            k, v, s = int(r.pop("midi")), int(r.pop("velocity")), r.pop("solver")
            assert int(r.pop("ms")) == 10
            key = split, n, k, v, s
            assert key not in rows
            rows[key] = {m: float(x) for m, x in r.items()}
            old = reference[split, 10, k, v, s]
            assert rows[key].keys() == old.keys()
            for m, x in rows[key].items():
                assert math.isfinite(x)
                if n == 1 or m.startswith("ref_"):
                    assert abs(old[m] - x) <= 1.1e-8, (key, m, x, old[m])
    assert set(rows) == set(product(splits, (1, 2), keys, velocities, solvers))
    for (split, n, k, v, s), r in rows.items():
        group = k if split == "key_velocity" else keys[0]
        assert r["train_proxy"] == rows[split, n, group, v, "modal"]["train_proxy"]
    return rows


def summary(rows):
    out = csv.writer(sys.stdout, lineterminator="\n")
    out.writerow(["split", "metric", "mean_only", "mean_plus_moment", "wins_of_21"])
    for split, m in product(splits, metrics):
        def panel(n):
            return [mean(rows[split, n, k, v, s][m] for s in solvers)
                    for k, v in product(keys, velocities)]
        a, b = panel(1), panel(2)
        wins = sum(y < x for x, y in zip(a, b)) if m != "train_proxy" else ""
        out.writerow([split, m, f"{mean(a):.6f}", f"{mean(b):.6f}", wins])
    out.writerow([])
    out.writerow(["G6_split", "velocity", "inputs", "stereo", "mono", "power",
                  "envelope_db", "ref_swell_db", "swell_db", "ref_power_swell_db",
                  "power_swell_db"])
    for split, v, n in product(splits, velocities, (1, 2)):
        values = [mean(rows[split, n, 91, v, s][m] for s in solvers)
                  for m in ("stereo", "mono", "power", "envelope_db", "ref_swell_db",
                            "swell_db", "ref_power_swell_db", "power_swell_db")]
        out.writerow([split, v, n, *(f"{x:.5f}" for x in values)])


if __name__ == "__main__":
    summary(radiation_rows(sys.argv[1]))
