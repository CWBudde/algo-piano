"""Audit G6 training and held-out predictions, then summarize per fold."""
import csv
import math
import re
import sys
from itertools import product
from pathlib import Path
from statistics import mean

velocities = (32, 80, 127)
solvers = ("modal", "dwg")
stages = ("bounded", "gaps", "joint", "joint_mic")
settings = ("strength", "low_hz", "mid_hz", "high_hz", "gap1_um", "gap2_um", "gap3_um")


def read(path):
    rows = {}
    with open(path) as f:
        for r in csv.DictReader(f):
            key = int(r.pop("held")), r.pop("stage"), int(r.pop("velocity")), r.pop("solver")
            assert key not in rows
            row = {k: float(x) for k, x in r.items()}
            assert all(map(math.isfinite, row.values()))
            assert abs(row["objective"] - .5*(row["mono"] + row["power"])) < 2e-9
            row["mic"] = .5*(row["left_floor"] + row["right_floor"])
            row["combined"] = .5*(row["objective"] + row["mic"])
            row["swell_error"] = abs(row["board_swell_db"] - row["ref_swell_db"])
            rows[key] = row
    assert set(rows) == set(product(velocities, stages, velocities, solvers))
    return rows


def average(rows, held, stage, metric, training=False):
    return mean(rows[held, stage, v, s][metric] for v, s in product(velocities, solvers)
                if (v != held) == training)


def verify(rows, log):
    with Path(__file__).with_name("beat-envelope.csv").open() as f:
        controls = {(int(r["velocity"]), r["solver"]): r for r in csv.DictReader(f)
                    if r["midi"] == "91" and r["stage"] == "bounded"}
    for (held, solver), control in controls.items():
        row = rows[held, "bounded", held, solver]
        for new, old in (("mono", "spectrum"), ("power", "stereo_error"),
                         ("board_swell_db", "h1_swell_db")):
            assert abs(row[new] - float(control[old])) < 1e-5, (held, solver, new)
    assert len(controls) == 6
    compared = set()
    with Path(__file__).with_name("g6-mechanics.csv").open() as f:
        for r in csv.DictReader(f):
            if r["stage"].startswith("bridge") and float(r["strength"]) == 0:
                stage = "gaps" if r["stage"] == "bridge_gap" else "bounded"
                compared.add((stage, int(r["velocity"]), r["solver"]))
                row = rows[32, stage, int(r["velocity"]), r["solver"]]
                for k, x in row.items():
                    if k in r:
                        assert abs(x - float(r[k])) < 1e-6, (stage, k)
    assert compared == set(product(stages[:2], velocities, solvers))

    text = Path(log).read_text()
    centers = {int(h): float(c) for h, c in re.findall(r"^(\d+) HP=.*center=([\d.]+)", text, re.M)}
    pattern = (r"^(\d+) (\w+) offsets=\[([^\]]+)\] gaps_um=\[([^\]]+)\] "
               r"spectral=([\d.]+) microphones=([\d.]+)")
    fitted = {(int(h), stage): (list(map(float, tuning.split())), list(map(float, gap.split())),
                                (float(a), float(b)))
              for h, stage, tuning, gap, a, b in re.findall(pattern, text, re.M)}
    for held, stage in product(velocities, stages):
        sample = rows[held, stage, held, solvers[0]]
        for v, s in product(velocities, solvers):
            row = rows[held, stage, v, s]
            assert all(sample[k] == row[k] for k in settings)
            assert row["ref_swell_db"] == rows[held, "bounded", v, s]["ref_swell_db"]
        assert sample["strength"] == rows[held, "bounded", held, "modal"]["strength"]
        gaps = [sample[k] for k in settings[4:]]
        assert min(gaps) == 0 and set(gaps) <= {0, 30, 80, 160}
        offsets = [1200*math.log2(sample[k]/centers[held]) for k in settings[1:4]]
        tuning, geometry, scores = fitted[held, stage]
        assert geometry == gaps and len(tuning) == 3
        assert all(abs(a-b) < 1e-5 for a, b in zip(offsets, tuning))
        assert max(map(abs, offsets)) <= 6.00001
        assert min(b-a for a, b in zip(offsets, offsets[1:])) >= .24999
        if stage == "gaps":
            assert all(sample[k] == rows[held, "bounded", held, "modal"][k] for k in settings[1:4])
        for k, x in zip(("objective", "mic"), scores):
            assert abs(average(rows, held, stage, k, True) - x) < 1e-7, (held, stage, k)
        for winner, k in (("joint", "objective"), ("joint_mic", "combined")):
            assert average(rows, held, winner, k, True) <= average(rows, held, stage, k, True) + 1e-7


def summarize(rows):
    out = csv.writer(sys.stdout, lineterminator="\n")
    training = ("objective", "mic", "combined")
    test = ("objective", "mono", "power", "mic", "env_rmse_db", "board_swell_db",
            "ref_swell_db", "swell_error")
    out.writerow(["held", "stage", *("train_" + k for k in training), *test])
    for h, stage in product((*velocities, "all"), stages):
        folds = velocities if h == "all" else (h,)
        values = [mean(average(rows, v, stage, k, train) for v in folds)
                  for train, metrics in ((True, training), (False, test)) for k in metrics]
        out.writerow([h, stage, *(f"{x:.6f}" for x in values)])


if __name__ == "__main__":
    data = read(sys.argv[1])
    verify(data, sys.argv[2])
    summarize(data)
